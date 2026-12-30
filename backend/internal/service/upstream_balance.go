package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"
)

const (
	// 账号级余额快照存放在 accounts.extra，无需迁移。
	UpstreamBalanceExtraKey       = "upstream_balance"
	UpstreamBalanceSourceExtraKey = "upstream_balance_source"

	UpstreamBalanceSourceSub2API   = "sub2api"    // GET {base}/v1/usage
	UpstreamBalanceSourceNewAPIKey = "newapi_key" // GET {base}/dashboard/billing/subscription + usage

	UpstreamBalanceStatusOK          = "ok"
	UpstreamBalanceStatusUnsupported = "unsupported"
	UpstreamBalanceStatusFailed      = "failed"

	upstreamBalanceRequestTimeout = 10 * time.Second
	upstreamBalanceMaxBodyBytes   = 256 * 1024
	upstreamBalanceMaxBatchSize   = 50
	upstreamBalanceConcurrency    = 4
	// new-api 对无限额令牌把 hard_limit_usd 写成 1e8。
	upstreamBalanceUnlimitedThreshold = 100000000.0

	upstreamBalanceRunnerInterval    = 30 * time.Minute
	upstreamBalanceRunnerMaxAccounts = 200
	// 上游不支持余额端点的账号，24 小时内不再自动重试。
	upstreamBalanceUnsupportedRetry    = 24 * time.Hour
	upstreamBalanceRunnerLeaderLockKey = "upstream:balance:runner:leader"
	upstreamBalanceRunnerLeaderLockTTL = 10 * time.Minute
)

// UpstreamBalanceMaxBatchSize 限制一次手动批量查询的账号数。
const UpstreamBalanceMaxBatchSize = upstreamBalanceMaxBatchSize

var (
	ErrUpstreamBalanceUnavailable    = infraerrors.ServiceUnavailable("UPSTREAM_BALANCE_UNAVAILABLE", "upstream balance query is unavailable")
	ErrUpstreamBalanceAccountInvalid = infraerrors.BadRequest("UPSTREAM_BALANCE_ACCOUNT_INVALID", "only API key accounts with a relay base_url support upstream balance query")
)

// UpstreamBalanceResult 统一的上游余额结果。金额单位为上游额度的 USD。
type UpstreamBalanceResult struct {
	WalletKey  string    `json:"wallet_key,omitempty"`
	Status     string    `json:"status"`
	Source     string    `json:"source,omitempty"`
	Balance    *float64  `json:"balance,omitempty"`
	Used       *float64  `json:"used,omitempty"`
	Limit      *float64  `json:"limit,omitempty"`
	Unlimited  bool      `json:"unlimited,omitempty"`
	Currency   string    `json:"currency,omitempty"`
	FetchedAt  time.Time `json:"fetched_at"`
	HTTPStatus int       `json:"http_status,omitempty"`
	Error      string    `json:"error,omitempty"`
}

// UpstreamBalanceAccountResult 批量查询中单个账号的结果。
type UpstreamBalanceAccountResult struct {
	AccountID int64                  `json:"account_id"`
	Result    *UpstreamBalanceResult `json:"result,omitempty"`
	Error     string                 `json:"error,omitempty"`
}

// DecodeUpstreamBalanceSnapshot 从 accounts.extra 读取账号级余额快照。
func DecodeUpstreamBalanceSnapshot(extra map[string]any) *UpstreamBalanceResult {
	if extra == nil {
		return nil
	}
	raw, ok := extra[UpstreamBalanceExtraKey]
	if !ok || raw == nil {
		return nil
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var out UpstreamBalanceResult
	if err := json.Unmarshal(data, &out); err != nil || out.Status == "" {
		return nil
	}
	return &out
}

// UpstreamBalanceService 查询中转上游（sub2api、new-api/one-api）的余额。
type UpstreamBalanceService struct {
	accountRepo        AccountRepository
	accountTestService *AccountTestService

	group      singleflight.Group
	walletMu   sync.RWMutex
	slots      chan struct{}
	now        func() time.Time
	instanceID string
	lockCache  LeaderLockCache
	db         *sql.DB
	stopCh     chan struct{}
	// ops 记录余额历史、执行提醒与停调度；由 UpstreamBalanceOpsService 注入。
	ops *UpstreamBalanceOpsService
}

func NewUpstreamBalanceService(
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
) *UpstreamBalanceService {
	return &UpstreamBalanceService{
		accountRepo:        accountRepo,
		accountTestService: accountTestService,
		slots:              make(chan struct{}, upstreamBalanceConcurrency),
		now:                time.Now,
		instanceID:         uuid.NewString(),
		stopCh:             make(chan struct{}),
	}
}

// ProvideUpstreamBalanceService 构造服务并启动周期刷新（所有中转 API Key 账号）。
func ProvideUpstreamBalanceService(
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
	lockCache LeaderLockCache,
	db *sql.DB,
) *UpstreamBalanceService {
	svc := NewUpstreamBalanceService(accountRepo, accountTestService)
	svc.lockCache = lockCache
	svc.db = db
	go svc.runLoop()
	return svc
}

func (s *UpstreamBalanceService) Stop() {
	if s == nil {
		return
	}
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
}

// IsUpstreamBalanceAccount 判断账号是否可以按 key 查询中转上游余额。
func IsUpstreamBalanceAccount(account *Account) bool {
	if account == nil || account.Type != AccountTypeAPIKey || account.ParentAccountID != nil {
		return false
	}
	baseURL := account.GetCredential("base_url")
	return baseURL != "" && !upstreamBillingProbeTargetIsOfficialAPI(baseURL)
}

// 以账号 ID 索引钱包，手动查询非启用账号时仅刷新自身，避免它影响正在使用的钱包。
type upstreamBalanceWallets map[int64][]*Account

func indexUpstreamBalanceWallets(accounts []Account) upstreamBalanceWallets {
	byKey := make(map[string][]*Account)
	index := make(upstreamBalanceWallets)
	for i := range accounts {
		a := &accounts[i]
		if !IsUpstreamBalanceAccount(a) {
			continue
		}
		if !balanceActive(a, time.Now()) {
			index[a.ID] = []*Account{a}
			continue
		}
		key := upstreamWalletKey(a)
		byKey[key] = append(byKey[key], a)
	}
	for _, members := range byKey {
		sort.Slice(members, func(i, j int) bool { return members[i].ID < members[j].ID })
		for _, a := range members {
			index[a.ID] = members
		}
	}
	return index
}

func (s *UpstreamBalanceService) loadWallets(ctx context.Context) (upstreamBalanceWallets, error) {
	if s == nil || s.accountRepo == nil {
		return nil, ErrUpstreamBalanceUnavailable
	}
	// active 过滤会排除余额耗尽而暂停的账号，它们仍需随钱包刷新和恢复。
	accounts, err := s.accountRepo.ListAllWithFilters(ctx, "", AccountTypeAPIKey, "", "", 0, "")
	if err != nil {
		return nil, err
	}
	return indexUpstreamBalanceWallets(accounts), nil
}

// QueryAccount 从账号页和钱包页发起的查询共用同一份余额。
func (s *UpstreamBalanceService) QueryAccount(ctx context.Context, accountID int64) (*UpstreamBalanceResult, error) {
	wallets, err := s.loadWallets(ctx)
	if err != nil {
		return nil, err
	}
	if len(wallets[accountID]) == 0 {
		if _, err := s.accountRepo.GetByID(ctx, accountID); err != nil {
			return nil, err
		}
		return nil, ErrUpstreamBalanceAccountInvalid
	}
	return s.queryWallet(ctx, wallets[accountID])
}

func (s *UpstreamBalanceService) queryWallet(ctx context.Context, members []*Account) (*UpstreamBalanceResult, error) {
	primary := members[0]
	walletKey := upstreamWalletKey(primary)
	key := fmt.Sprintf("%s:%v", walletKey, upstreamMemberIDs(members))
	value, err, _ := s.group.Do(key, func() (any, error) {
		select {
		case s.slots <- struct{}{}:
			defer func() { <-s.slots }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		var result *UpstreamBalanceResult
		for i, member := range members {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			result = s.queryAccountBalance(ctx, member)
			if result.Status == UpstreamBalanceStatusOK {
				// Sub2API 有总额度的 key 只返回自身限额；优先找能读取钱包的成员。
				if len(members) > 1 && (result.Source == UpstreamBalanceSourceNewAPIKey || result.Limit != nil) {
					result = upstreamBalanceFailure(result.FetchedAt, result.Source, result.HTTPStatus, "key_quota_only")
					continue
				}
				break
			}
			// 账号失效时继续尝试其他 key；站点故障只重试一次。
			if i > 0 && result.HTTPStatus != http.StatusUnauthorized && result.HTTPStatus != http.StatusForbidden && result.Error != "missing_api_key" {
				break
			}
		}
		result.WalletKey = walletKey
		// 不在网络请求期间阻塞拆分；落库前复核成员，丢弃已过期的查询。
		s.walletMu.RLock()
		defer s.walletMu.RUnlock()
		current, err := s.accountRepo.GetByIDs(ctx, upstreamMemberIDs(members))
		if err != nil {
			return nil, err
		}
		if len(current) != len(members) {
			return nil, ErrUpstreamBalanceAccountInvalid
		}
		for _, a := range current {
			if !IsUpstreamBalanceAccount(a) || a.Status != primary.Status || upstreamWalletKey(a) != walletKey {
				return nil, ErrUpstreamBalanceAccountInvalid
			}
		}
		updates := map[string]any{UpstreamBalanceExtraKey: result}
		if result.Status != UpstreamBalanceStatusOK {
			if old := DecodeUpstreamBalanceSnapshot(primary.Extra); old != nil && old.Status == "ok" && old.WalletKey == walletKey {
				updates["upstream_balance_success"] = old
			}
		}
		if result.Status == UpstreamBalanceStatusOK && result.Source != "" {
			updates[UpstreamBalanceSourceExtraKey] = result.Source
			updates["upstream_balance_success"] = result
		}
		if len(members) == 1 {
			if err := s.accountRepo.UpdateExtra(ctx, primary.ID, updates); err != nil {
				return nil, err
			}
		} else {
			if _, err := s.accountRepo.BulkUpdate(ctx, upstreamMemberIDs(members), AccountBulkUpdate{Extra: updates}); err != nil {
				return nil, err
			}
		}
		if s.ops != nil {
			s.ops.recordSnapshot(ctx, members, result)
		}
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return value.(*UpstreamBalanceResult), nil
}

func upstreamMemberIDs(members []*Account) []int64 {
	ids := make([]int64, len(members))
	for i, a := range members {
		ids[i] = a.ID
	}
	return ids
}

// QueryAccounts 按钱包去重，返回值仍与请求中的账号一一对应。
func (s *UpstreamBalanceService) QueryAccounts(ctx context.Context, accountIDs []int64) []UpstreamBalanceAccountResult {
	if len(accountIDs) > upstreamBalanceMaxBatchSize {
		accountIDs = accountIDs[:upstreamBalanceMaxBatchSize]
	}
	wallets, err := s.loadWallets(ctx)
	results := make([]UpstreamBalanceAccountResult, len(accountIDs))
	indices := make(map[int64][]int)
	for i, id := range accountIDs {
		results[i].AccountID = id
		switch {
		case err != nil:
			results[i].Error = safeUpstreamBalanceError(err)
		case len(wallets[id]) == 0:
			results[i].Error = safeUpstreamBalanceError(ErrUpstreamBalanceAccountInvalid)
		default:
			primaryID := wallets[id][0].ID
			indices[primaryID] = append(indices[primaryID], i)
		}
	}
	var group errgroup.Group
	for id, positions := range indices {
		group.Go(func() error {
			result, err := s.queryWallet(ctx, wallets[id])
			for _, i := range positions {
				if err != nil {
					results[i].Error = safeUpstreamBalanceError(err)
				} else {
					results[i].Result = result
				}
			}
			return nil
		})
	}
	_ = group.Wait()
	return results
}

func (s *UpstreamBalanceService) queryAccountBalance(ctx context.Context, account *Account) *UpstreamBalanceResult {
	now := s.now().UTC()
	if s.accountTestService == nil || s.accountTestService.httpUpstream == nil {
		return upstreamBalanceFailure(now, "", 0, "transport_unavailable")
	}
	apiKey := account.GetCredential("api_key")
	if apiKey == "" {
		return upstreamBalanceFailure(now, "", 0, "missing_api_key")
	}
	baseURL, err := s.accountTestService.validateUpstreamBaseURL(account.GetCredential("base_url"))
	if err != nil {
		return upstreamBalanceFailure(now, "", 0, "invalid_base_url")
	}
	proxyURL := ""
	if account.ProxyID != nil {
		if account.Proxy == nil {
			return upstreamBalanceFailure(now, "", 0, "proxy_unavailable")
		}
		proxyURL = account.Proxy.URL()
	}
	// 上次成功的来源优先，避免每次都先撞一遍不支持的端点。
	sources := []string{UpstreamBalanceSourceSub2API, UpstreamBalanceSourceNewAPIKey}
	if preferred, _ := account.Extra[UpstreamBalanceSourceExtraKey].(string); preferred == UpstreamBalanceSourceNewAPIKey {
		sources = []string{UpstreamBalanceSourceNewAPIKey, UpstreamBalanceSourceSub2API}
	}
	var last *UpstreamBalanceResult
	for _, source := range sources {
		var result *UpstreamBalanceResult
		switch source {
		case UpstreamBalanceSourceSub2API:
			result = s.querySub2API(ctx, account, baseURL, apiKey, proxyURL)
		case UpstreamBalanceSourceNewAPIKey:
			result = s.queryNewAPIKey(ctx, account, baseURL, apiKey, proxyURL)
		}
		if result.Status == UpstreamBalanceStatusOK || result.Error == "subscription_remaining" {
			return result
		}
		// 鉴权失败对两种来源一致，没必要继续试。
		if result.HTTPStatus == http.StatusUnauthorized || result.HTTPStatus == http.StatusForbidden {
			return result
		}
		last = result
	}
	if last != nil && last.Status == UpstreamBalanceStatusFailed {
		return last
	}
	return &UpstreamBalanceResult{Status: UpstreamBalanceStatusUnsupported, FetchedAt: now, Error: "unsupported"}
}

func (s *UpstreamBalanceService) querySub2API(ctx context.Context, account *Account, baseURL, apiKey, proxyURL string) *UpstreamBalanceResult {
	now := s.now().UTC()
	body, status, err := s.doAccountGet(ctx, account, buildOpenAIEndpointURL(baseURL, "/v1/usage"), apiKey, proxyURL)
	if err != nil {
		return upstreamBalanceFailure(now, UpstreamBalanceSourceSub2API, status, err.Error())
	}
	result, err := parseSub2APIUsageBalance(body)
	if err != nil {
		return &UpstreamBalanceResult{Status: UpstreamBalanceStatusUnsupported, Source: UpstreamBalanceSourceSub2API, FetchedAt: now, HTTPStatus: status, Error: "unsupported"}
	}
	result.FetchedAt = now
	result.HTTPStatus = status
	return result
}

func (s *UpstreamBalanceService) queryNewAPIKey(ctx context.Context, account *Account, baseURL, apiKey, proxyURL string) *UpstreamBalanceResult {
	now := s.now().UTC()
	subBody, status, err := s.doAccountGet(ctx, account, upstreamBalanceJoinURL(baseURL, "/dashboard/billing/subscription"), apiKey, proxyURL)
	if err != nil {
		return upstreamBalanceFailure(now, UpstreamBalanceSourceNewAPIKey, status, err.Error())
	}
	usageBody, usageStatus, err := s.doAccountGet(ctx, account, upstreamBalanceJoinURL(baseURL, "/dashboard/billing/usage"), apiKey, proxyURL)
	if err != nil {
		return upstreamBalanceFailure(now, UpstreamBalanceSourceNewAPIKey, usageStatus, err.Error())
	}
	result, err := parseNewAPIKeyBalance(subBody, usageBody)
	if err != nil {
		return &UpstreamBalanceResult{Status: UpstreamBalanceStatusUnsupported, Source: UpstreamBalanceSourceNewAPIKey, FetchedAt: now, HTTPStatus: status, Error: "unsupported"}
	}
	result.FetchedAt = now
	result.HTTPStatus = status
	return result
}

func (s *UpstreamBalanceService) doAccountGet(ctx context.Context, account *Account, url, apiKey, proxyURL string) ([]byte, int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, upstreamBalanceRequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, errors.New("request_build_failed")
	}
	profile := HTTPUpstreamProfileDefault
	if account.Platform == PlatformOpenAI {
		profile = HTTPUpstreamProfileOpenAI
	}
	req = req.WithContext(WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(req.Context(), profile)))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	account.ApplyHeaderOverrides(req.Context(), req.Header)
	var tlsProfile *tlsfingerprint.Profile
	if s.accountTestService.tlsFPProfileService != nil {
		tlsProfile = s.accountTestService.tlsFPProfileService.ResolveTLSProfile(account)
	}
	return s.readResponse(s.accountTestService.httpUpstream.DoWithTLS(req, proxyURL, account.ID, account.Concurrency, tlsProfile))
}

func (s *UpstreamBalanceService) readResponse(resp *http.Response, err error) ([]byte, int, error) {
	if err != nil {
		return nil, 0, errors.New("request_failed")
	}
	if resp == nil || resp.Body == nil {
		return nil, 0, errors.New("empty_response")
	}
	defer func() { _ = resp.Body.Close() }()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, upstreamBalanceMaxBodyBytes+1))
	if readErr != nil {
		return nil, resp.StatusCode, errors.New("response_read_failed")
	}
	if len(body) > upstreamBalanceMaxBodyBytes {
		return nil, resp.StatusCode, errors.New("response_too_large")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("http_%d", resp.StatusCode)
	}
	return body, resp.StatusCode, nil
}

// parseSub2APIUsageBalance 解析 sub2api 网关 GET /v1/usage 的响应。
func parseSub2APIUsageBalance(body []byte) (*UpstreamBalanceResult, error) {
	var payload struct {
		Mode      string   `json:"mode"`
		IsValid   *bool    `json:"isValid"`
		Remaining *float64 `json:"remaining"`
		Balance   *float64 `json:"balance"`
		Unit      string   `json:"unit"`
		Quota     *struct {
			Limit     *float64 `json:"limit"`
			Used      *float64 `json:"used"`
			Remaining *float64 `json:"remaining"`
		} `json:"quota"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if payload.Mode == "" || payload.IsValid == nil || !*payload.IsValid {
		return nil, errors.New("not a sub2api usage response")
	}
	result := &UpstreamBalanceResult{Status: UpstreamBalanceStatusOK, Source: UpstreamBalanceSourceSub2API}
	result.Currency = strings.ToUpper(strings.TrimSpace(payload.Unit))
	switch {
	case payload.Quota != nil && payload.Quota.Remaining != nil:
		result.Balance = payload.Quota.Remaining
		result.Used = payload.Quota.Used
		result.Limit = payload.Quota.Limit
	case payload.Balance != nil:
		result.Balance = payload.Balance
	case payload.Remaining != nil:
		// Subscription remaining is not a wallet balance.
		result.Status = UpstreamBalanceStatusUnsupported
		result.Error = "subscription_remaining"
	default:
		// 无总额度限制的 key：上游没有可读余额。
		result.Unlimited = true
	}
	return result, nil
}

// parseNewAPIKeyBalance 解析 new-api/one-api 的 OpenAI 兼容账单端点。
// subscription.hard_limit_usd = 剩余 + 已用；usage.total_usage 单位为美分。
func parseNewAPIKeyBalance(subscriptionBody, usageBody []byte) (*UpstreamBalanceResult, error) {
	var sub struct {
		Object       string   `json:"object"`
		HardLimitUSD *float64 `json:"hard_limit_usd"`
	}
	if err := json.Unmarshal(subscriptionBody, &sub); err != nil {
		return nil, err
	}
	if sub.HardLimitUSD == nil {
		return nil, errors.New("missing hard_limit_usd")
	}
	var usage struct {
		TotalUsage *float64 `json:"total_usage"`
	}
	if err := json.Unmarshal(usageBody, &usage); err != nil {
		return nil, err
	}
	if usage.TotalUsage == nil {
		return nil, errors.New("missing total_usage")
	}
	used := roundUpstreamBalance(*usage.TotalUsage / 100)
	result := &UpstreamBalanceResult{Status: UpstreamBalanceStatusOK, Source: UpstreamBalanceSourceNewAPIKey, Currency: "USD", Used: &used}
	if *sub.HardLimitUSD >= upstreamBalanceUnlimitedThreshold {
		result.Unlimited = true
		return result, nil
	}
	limit := roundUpstreamBalance(*sub.HardLimitUSD)
	balance := roundUpstreamBalance(limit - used)
	result.Limit = &limit
	result.Balance = &balance
	return result, nil
}

func (s *UpstreamBalanceService) runLoop() {
	timer := time.NewTimer(2 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-timer.C:
			if s.ops == nil {
				s.runOnce(context.Background())
			} else if cfg, err := s.ops.loadConfig(context.Background()); err == nil && !cfg.CollectionDisabled {
				s.runOnce(context.Background())
			}
			timer.Reset(s.interval())
		}
	}
}

func (s *UpstreamBalanceService) interval() time.Duration {
	if s.ops == nil {
		return upstreamBalanceRunnerInterval
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.ops.refreshInterval(ctx)
}

// runOnce 刷新全部中转账号余额并执行提醒评估；未拿到 leader 锁时返回 false。
func (s *UpstreamBalanceService) runOnce(ctx context.Context) bool {
	if s.accountRepo == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, upstreamBalanceRunnerLeaderLockTTL)
	defer cancel()
	release, ok := s.acquireLeader(ctx)
	if !ok {
		return false
	}
	defer release()

	if _, err := s.refresh(ctx, true, false); err != nil {
		slog.Warn("upstream_balance_runner_list_accounts_failed", "error", err)
		return false
	}
	if s.ops != nil {
		s.ops.evaluate(ctx)
	}
	return true
}

type UpstreamRefreshReport struct {
	OK          int `json:"ok"`
	Failed      int `json:"failed"`
	Skipped     int `json:"skipped"`
	Unsupported int `json:"unsupported"`
}

func (s *UpstreamBalanceOpsService) RefreshAll(ctx context.Context, retry bool) (*UpstreamRefreshReport, error) {
	if s.balance == nil {
		return nil, ErrUpstreamBalanceUnavailable
	}
	release, ok := s.balance.acquireLeader(ctx)
	if !ok {
		return nil, ErrUpstreamBalanceRunnerBusy
	}
	defer release()
	return s.balance.refresh(ctx, false, retry)
}
func (s *UpstreamBalanceService) refresh(ctx context.Context, auto, retry bool) (*UpstreamRefreshReport, error) {
	wallets, err := s.loadWallets(ctx)
	if err != nil {
		return nil, err
	}
	report := &UpstreamRefreshReport{}
	ids := []int64{}
	for id, members := range wallets {
		a := members[0]
		if id != a.ID {
			continue
		}
		report.Skipped++
		if auto || !balanceActive(a, s.now()) {
			continue
		}
		snap := DecodeUpstreamBalanceSnapshot(a.Extra)
		if retry && (snap == nil || snap.Status != UpstreamBalanceStatusFailed) {
			continue
		}
		ids = append(ids, id)
	}
	if auto {
		ids = selectUpstreamBalanceRunnerAccounts(wallets, s.now(), upstreamBalanceRunnerMaxAccounts)
	}
	var group errgroup.Group
	var mu sync.Mutex
	group.SetLimit(upstreamBalanceConcurrency)
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		group.Go(func() error {
			r, err := s.queryWallet(ctx, wallets[id])
			mu.Lock()
			defer mu.Unlock()
			report.Skipped--
			switch {
			case err != nil || r == nil:
				report.Failed++
			case r.Status == UpstreamBalanceStatusOK:
				report.OK++
			case r.Status == UpstreamBalanceStatusUnsupported:
				report.Unsupported++
			default:
				report.Failed++
			}
			return nil
		})
	}
	_ = group.Wait()
	return report, nil
}

func selectUpstreamBalanceRunnerAccounts(wallets upstreamBalanceWallets, now time.Time, limit int) []int64 {
	type candidate struct {
		id        int64
		fetchedAt time.Time
	}
	candidates := make([]candidate, 0, len(wallets))
	for id, members := range wallets {
		if id != members[0].ID || !balanceActive(members[0], now) {
			continue
		}
		var fetchedAt time.Time
		eligible := false
		for _, member := range members {
			var at time.Time
			if snap := DecodeUpstreamBalanceSnapshot(member.Extra); snap != nil {
				if snap.Status == UpstreamBalanceStatusUnsupported && now.Sub(snap.FetchedAt) < upstreamBalanceUnsupportedRetry {
					continue
				}
				at = snap.FetchedAt
			}
			if !eligible || at.Before(fetchedAt) {
				fetchedAt = at
			}
			eligible = true
		}
		if eligible {
			candidates = append(candidates, candidate{id: id, fetchedAt: fetchedAt})
		}
	}
	sort.Slice(candidates, func(a, b int) bool {
		if !candidates[a].fetchedAt.Equal(candidates[b].fetchedAt) {
			return candidates[a].fetchedAt.Before(candidates[b].fetchedAt)
		}
		return candidates[a].id < candidates[b].id
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	ids := make([]int64, len(candidates))
	for i, c := range candidates {
		ids[i] = c.id
	}
	return ids
}

func (s *UpstreamBalanceService) acquireLeader(ctx context.Context) (func(), bool) {
	if s.lockCache != nil {
		acquired, err := s.lockCache.TryAcquireLeaderLock(ctx, upstreamBalanceRunnerLeaderLockKey, s.instanceID, upstreamBalanceRunnerLeaderLockTTL)
		if err != nil || !acquired {
			return nil, false
		}
		return func() {
			releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = s.lockCache.ReleaseLeaderLock(releaseCtx, upstreamBalanceRunnerLeaderLockKey, s.instanceID)
		}, true
	}
	if s.db != nil {
		release, ok, err := tryAcquireDBAdvisoryLockWithError(ctx, s.db, hashAdvisoryLockID(upstreamBalanceRunnerLeaderLockKey))
		if err != nil || !ok {
			return nil, false
		}
		return release, true
	}
	return func() {}, true
}

func upstreamBalanceFailure(now time.Time, source string, status int, reason string) *UpstreamBalanceResult {
	return &UpstreamBalanceResult{Status: UpstreamBalanceStatusFailed, Source: source, FetchedAt: now, HTTPStatus: status, Error: reason}
}

func upstreamBalanceJoinURL(baseURL, path string) string {
	base := strings.TrimRight(baseURL, "/")
	// 用户常把 base_url 填成 https://host/v1，账单端点挂在根路径。
	base = strings.TrimSuffix(base, "/v1")
	return base + path
}

func roundUpstreamBalance(v float64) float64 {
	const scale = 1e6
	if v >= 0 {
		return float64(int64(v*scale+0.5)) / scale
	}
	return float64(int64(v*scale-0.5)) / scale
}

func safeUpstreamBalanceError(err error) string {
	var appErr *infraerrors.ApplicationError
	if errors.As(err, &appErr) {
		return appErr.Message
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "query_failed"
}
