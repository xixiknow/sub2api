package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/httpclient"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/robfig/cron/v3"
)

// 分组测智（fork 扩展，属于「智力测试」模块）：
// 选一个绑定分组的站点 API Key，把「本站网关地址 + Key」交给 manxue.ai，
// 由它做鹈鹕骑行 / 自由创作检测；作品源码与判定拉回本地，供测试画廊、渠道状态展示。
// 与账号测智（iq_test_service.go）互不影响：账号测智对单个上游账号本地出题判分，
// 分组测智测的是分组整体（落到组内哪个账号由调度决定）。

const (
	IQGroupBenchmarkPelican  = "pelican"
	IQGroupBenchmarkCreative = "creative"

	IQGroupStatusPending   = "pending"
	IQGroupStatusRunning   = "running"
	IQGroupStatusSucceeded = "succeeded"
	IQGroupStatusFailed    = "failed"
	IQGroupStatusCancelled = "cancelled"
	IQGroupStatusExpired   = "expired"
	IQGroupStatusError     = "error"

	IQGroupQualityNormal     = "normal"
	IQGroupQualityDegraded   = "degraded"
	IQGroupQualityUnknown    = "unknown"
	IQGroupQualitySuspicious = "suspicious"

	IQGroupVerdictPassed  = "passed"
	IQGroupVerdictFailed  = "failed"
	IQGroupVerdictUnknown = "unknown"

	SettingKeyIQManxueBaseURL     = "iq_manxue_base_url"
	SettingKeyIQManxueProxyID     = "iq_manxue_proxy_id"
	SettingKeyIQManxueSiteBaseURL = "iq_manxue_site_base_url"

	IQManxueDefaultBaseURL = "https://manxue.ai"
	IQGroupDefaultModel    = "gpt-6-astra"

	iqGroupDefaultMaxRounds  = 50
	iqGroupMaxRoundsLimit    = 500
	iqGroupMaxKeysPerCreate  = 50
	iqGroupMinCronInterval   = 5 * time.Minute
	iqGroupPollInterval      = 5 * time.Second
	iqGroupTaskTimeout       = 15 * time.Minute
	iqGroupSubmitSpacing     = 2 * time.Second
	iqGroupMaxSubmitAttempts = 6
	iqGroupStaleAfter        = 90 * time.Second
	iqGroupStepTimeout       = 45 * time.Second
	iqGroupAdoptBatch        = 50
	iqGroupMaxPageSize       = 100
)

var (
	ErrIQGroupPlanNotFound   = infraerrors.NotFound("IQ_GROUP_PLAN_NOT_FOUND", "分组测智计划不存在")
	ErrIQGroupResultNotFound = infraerrors.NotFound("IQ_GROUP_RESULT_NOT_FOUND", "检测记录不存在")
)

var iqGroupBenchmarks = []string{IQGroupBenchmarkPelican, IQGroupBenchmarkCreative}

// IQGroupPlan 是一个分组的测智计划（每个分组至多一个）。
type IQGroupPlan struct {
	ID              int64      `json:"id"`
	GroupID         int64      `json:"group_id"`
	GroupName       string     `json:"group_name"`
	GroupPlatform   string     `json:"group_platform"`
	APIKeyID        int64      `json:"api_key_id"`
	APIKeyName      string     `json:"api_key_name"`
	Benchmarks      []string   `json:"benchmarks"`
	Model           string     `json:"model"`
	ReasoningEffort string     `json:"reasoning_effort"`
	ServiceTier     string     `json:"service_tier"`
	BaseURL         string     `json:"base_url"`
	CronExpression  string     `json:"cron_expression"`
	Enabled         bool       `json:"enabled"`
	Public          bool       `json:"public"`
	MaxRounds       int        `json:"max_rounds"`
	CreatedBy       int64      `json:"created_by"`
	LastRunAt       *time.Time `json:"last_run_at,omitempty"`
	NextRunAt       *time.Time `json:"next_run_at,omitempty"`
	LastVerdict     string     `json:"last_verdict"`
	LastRoundID     string     `json:"last_round_id"`
	LastTestedAt    *time.Time `json:"last_tested_at,omitempty"`
	RunsPerDay      int        `json:"runs_per_day"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// IQGroupPlanInput 是创建 / 更新计划的参数。创建时用 APIKeyIDs（每个 Key 按所属分组各建一个计划）；
// 更新时可用 APIKeyID 换成同一分组的另一个 Key。
type IQGroupPlanInput struct {
	APIKeyIDs       []int64  `json:"api_key_ids"`
	APIKeyID        int64    `json:"api_key_id"`
	Benchmarks      []string `json:"benchmarks"`
	Model           string   `json:"model"`
	ReasoningEffort string   `json:"reasoning_effort"`
	ServiceTier     string   `json:"service_tier"`
	BaseURL         string   `json:"base_url"`
	CronExpression  string   `json:"cron_expression"`
	Enabled         *bool    `json:"enabled"`
	Public          *bool    `json:"public"`
	MaxRounds       int      `json:"max_rounds"`
}

// IQGroupResult 是一次检测（一个检测类型）的记录。同一轮共用 RoundID。
type IQGroupResult struct {
	ID               int64           `json:"id"`
	PlanID           *int64          `json:"plan_id,omitempty"`
	RoundID          string          `json:"round_id"`
	GroupID          int64           `json:"group_id"`
	GroupName        string          `json:"group_name"`
	APIKeyID         int64           `json:"api_key_id"`
	APIKeyName       string          `json:"api_key_name"`
	BaseURL          string          `json:"base_url"`
	Benchmark        string          `json:"benchmark"`
	Model            string          `json:"model"`
	ReasoningEffort  string          `json:"reasoning_effort"`
	ServiceTier      string          `json:"service_tier"`
	IdempotencyKey   string          `json:"-"`
	RemoteID         string          `json:"remote_id,omitempty"`
	Status           string          `json:"status"`
	Phase            string          `json:"phase"`
	Quality          string          `json:"quality"`
	Label            string          `json:"label"`
	Reason           string          `json:"reason"`
	AssessmentSource string          `json:"assessment_source"`
	Prompt           string          `json:"prompt"`
	ErrorMessage     string          `json:"error_message"`
	InputTokens      int64           `json:"input_tokens"`
	OutputTokens     int64           `json:"output_tokens"`
	DurationMs       int64           `json:"duration_ms"`
	HTML             string          `json:"html,omitempty"`
	HasHTML          bool            `json:"has_html"`
	RawResult        json.RawMessage `json:"raw_result,omitempty"`
	Attempts         int             `json:"attempts"`
	NextPollAt       *time.Time      `json:"-"`
	RemoteExpiresAt  *time.Time      `json:"remote_expires_at,omitempty"`
	SubmittedAt      *time.Time      `json:"submitted_at,omitempty"`
	FinishedAt       *time.Time      `json:"finished_at,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	PreviewURL       string          `json:"preview_url,omitempty"`
}

// IQGroupResultFilter 是检测记录列表的过滤条件。
type IQGroupResultFilter struct {
	GroupID   int64
	PlanID    int64
	RoundID   string
	Benchmark string
	Status    string
	Quality   string
	HasHTML   bool
	// PublicOnly 只返回启用且公开的计划产生的记录（用户画廊）。
	PublicOnly bool
	// GroupIDs 非 nil 时只返回这些分组（用户可见分组）；空切片表示没有可见分组。
	GroupIDs []int64
	Page     int
	PageSize int
}

// IQGroupKeyOption 是创建计划时可选的站点 API Key（当前管理员自己的 Key）。
type IQGroupKeyOption struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	MaskedKey      string `json:"masked_key"`
	Status         string `json:"status"`
	Usable         bool   `json:"usable"`
	Problem        string `json:"problem,omitempty"`
	GroupID        int64  `json:"group_id"`
	GroupName      string `json:"group_name"`
	GroupPlatform  string `json:"group_platform"`
	HasIPWhitelist bool   `json:"has_ip_whitelist"`
	PlanID         int64  `json:"plan_id,omitempty"`
}

// IQManxueConfig 是分组测智的全局设置。
type IQManxueConfig struct {
	BaseURL              string `json:"base_url"`
	ProxyID              int64  `json:"proxy_id"`
	SiteBaseURL          string `json:"site_base_url"`
	EffectiveSiteBaseURL string `json:"effective_site_base_url"`
	SiteBaseURLError     string `json:"site_base_url_error,omitempty"`
}

// IQManxueConfigUpdate 是更新设置的参数。
type IQManxueConfigUpdate struct {
	BaseURL     string `json:"base_url"`
	ProxyID     int64  `json:"proxy_id"`
	SiteBaseURL string `json:"site_base_url"`
}

// IQGalleryGroup 是用户画廊里可选的分组（启用且公开了测智、且用户可见）。
type IQGalleryGroup struct {
	GroupID      int64      `json:"group_id"`
	GroupName    string     `json:"group_name"`
	Platform     string     `json:"platform"`
	Verdict      string     `json:"verdict"`
	Model        string     `json:"model"`
	Benchmarks   []string   `json:"benchmarks"`
	LastTestedAt *time.Time `json:"last_tested_at,omitempty"`
	ArtworkCount int64      `json:"artwork_count"`
}

// IQGalleryItem 是用户画廊里的一件作品，不含 Key、上游等内部信息。
type IQGalleryItem struct {
	ID              int64      `json:"id"`
	GroupID         int64      `json:"group_id"`
	GroupName       string     `json:"group_name"`
	Benchmark       string     `json:"benchmark"`
	Model           string     `json:"model"`
	ReasoningEffort string     `json:"reasoning_effort"`
	Quality         string     `json:"quality"`
	Label           string     `json:"label"`
	Reason          string     `json:"reason"`
	Prompt          string     `json:"prompt"`
	DurationMs      int64      `json:"duration_ms"`
	InputTokens     int64      `json:"input_tokens"`
	OutputTokens    int64      `json:"output_tokens"`
	CreatedAt       time.Time  `json:"created_at"`
	FinishedAt      *time.Time `json:"finished_at,omitempty"`
	PreviewURL      string     `json:"preview_url,omitempty"`
	HTML            string     `json:"html,omitempty"`
}

// IQGalleryFilter 是用户画廊的过滤条件。
type IQGalleryFilter struct {
	GroupID   int64
	Benchmark string
	Page      int
	PageSize  int
}

// IQGroupTestRepository 是分组测智的数据访问接口。
type IQGroupTestRepository interface {
	CreateGroupPlan(ctx context.Context, p *IQGroupPlan) (*IQGroupPlan, error)
	UpdateGroupPlan(ctx context.Context, p *IQGroupPlan) (*IQGroupPlan, error)
	GetGroupPlan(ctx context.Context, id int64) (*IQGroupPlan, error)
	GetGroupPlanByGroup(ctx context.Context, groupID int64) (*IQGroupPlan, error)
	DeleteGroupPlan(ctx context.Context, id int64) error
	ListGroupPlans(ctx context.Context) ([]*IQGroupPlan, error)
	ListPublicGroupPlans(ctx context.Context) ([]*IQGroupPlan, error)
	ListDueGroupPlans(ctx context.Context, now time.Time) ([]*IQGroupPlan, error)
	// ClaimGroupPlanRun 用条件更新抢占本次运行：next_run_at 仍等于 expected 才成功，多实例下只有一台能抢到。
	ClaimGroupPlanRun(ctx context.Context, id int64, expected *time.Time, next *time.Time, now time.Time) (bool, error)
	TouchGroupPlanRun(ctx context.Context, id int64, now time.Time) error
	// UpdateGroupPlanVerdict 只在这一轮不早于已记录的那轮时写入，防止旧轮次覆盖新结果。
	UpdateGroupPlanVerdict(ctx context.Context, id int64, roundID, verdict string, testedAt time.Time) error

	CreateGroupResults(ctx context.Context, results []*IQGroupResult) error
	GetGroupResult(ctx context.Context, id int64, withHTML bool) (*IQGroupResult, error)
	GetGroupResultHTML(ctx context.Context, id int64) (string, error)
	ListGroupResults(ctx context.Context, f IQGroupResultFilter) ([]*IQGroupResult, int64, error)
	ListRoundResults(ctx context.Context, roundID string) ([]*IQGroupResult, error)
	// UpdateGroupResult 只更新仍在进行中（pending/running）的记录，返回是否更新到了行。
	UpdateGroupResult(ctx context.Context, r *IQGroupResult) (bool, error)
	DeleteGroupResult(ctx context.Context, id int64) error
	HasActiveGroupRound(ctx context.Context, planID int64) (bool, error)
	// ClaimStaleGroupResults 原子地认领超过 staleBefore 未被推进的进行中记录（实例崩溃、重启后接管）。
	ClaimStaleGroupResults(ctx context.Context, staleBefore, now time.Time, limit int) ([]int64, error)
	PruneGroupRounds(ctx context.Context, planID int64, keepRounds int) error
	CountGroupArtworks(ctx context.Context, groupIDs []int64) (map[int64]int64, error)
}

// IQGroupTestService 分组测智服务。
type IQGroupTestService struct {
	repo        IQGroupTestRepository
	apiKeyRepo  APIKeyRepository
	apiKeySvc   *APIKeyService
	settingRepo SettingRepository
	proxyRepo   ProxyRepository
	encryptor   SecretEncryptor
	cfg         *config.Config
	loc         *time.Location

	now           func() time.Time
	httpClientFor func(proxyURL string) (*http.Client, error)
	// availableGroups 返回用户可见的分组；测试里可替换。
	availableGroups func(ctx context.Context, userID int64) ([]Group, error)

	ctx    context.Context
	cancel context.CancelFunc

	mu        sync.Mutex
	tracking  map[int64]struct{}
	stopped   bool
	cron      *cron.Cron
	wg        sync.WaitGroup
	startOnce sync.Once
	stopOnce  sync.Once
}

// NewIQGroupTestService 创建服务（不启动后台）。
func NewIQGroupTestService(
	repo IQGroupTestRepository,
	apiKeyRepo APIKeyRepository,
	apiKeySvc *APIKeyService,
	settingRepo SettingRepository,
	proxyRepo ProxyRepository,
	encryptor SecretEncryptor,
	cfg *config.Config,
) *IQGroupTestService {
	ctx, cancel := context.WithCancel(context.Background())
	s := &IQGroupTestService{
		repo:        repo,
		apiKeyRepo:  apiKeyRepo,
		apiKeySvc:   apiKeySvc,
		settingRepo: settingRepo,
		proxyRepo:   proxyRepo,
		encryptor:   encryptor,
		cfg:         cfg,
		loc:         time.Local,
		now:         time.Now,
		ctx:         ctx,
		cancel:      cancel,
		tracking:    map[int64]struct{}{},
	}
	if cfg != nil {
		if parsed, err := time.LoadLocation(cfg.Timezone); err == nil && parsed != nil {
			s.loc = parsed
		}
	}
	s.httpClientFor = s.defaultHTTPClient
	s.availableGroups = func(ctx context.Context, userID int64) ([]Group, error) {
		if s.apiKeySvc == nil {
			return nil, nil
		}
		return s.apiKeySvc.GetAvailableGroups(ctx, userID)
	}
	return s
}

func (s *IQGroupTestService) defaultHTTPClient(proxyURL string) (*http.Client, error) {
	opts := httpclient.Options{Timeout: iqManxueHTTPTimeout, ProxyURL: proxyURL}
	if s.cfg != nil {
		opts.ValidateResolvedIP = s.cfg.Security.URLAllowlist.Enabled
		opts.AllowPrivateHosts = s.cfg.Security.URLAllowlist.AllowPrivateHosts
	}
	return httpclient.GetClient(opts)
}

// ---------------- 设置 ----------------

type iqManxueSettings struct {
	BaseURL     string
	ProxyID     int64
	SiteBaseURL string
}

func (s *IQGroupTestService) loadManxueSettings(ctx context.Context) (iqManxueSettings, error) {
	out := iqManxueSettings{BaseURL: IQManxueDefaultBaseURL}
	if s.settingRepo == nil {
		return out, nil
	}
	v, err := s.settingRepo.GetMultiple(ctx, []string{SettingKeyIQManxueBaseURL, SettingKeyIQManxueProxyID, SettingKeyIQManxueSiteBaseURL})
	if err != nil {
		return out, err
	}
	if raw := strings.TrimSpace(v[SettingKeyIQManxueBaseURL]); raw != "" {
		out.BaseURL = raw
	}
	if raw := strings.TrimSpace(v[SettingKeyIQManxueProxyID]); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			out.ProxyID = id
		}
	}
	out.SiteBaseURL = strings.TrimSpace(v[SettingKeyIQManxueSiteBaseURL])
	return out, nil
}

// GetManxueConfig 返回设置，并给出当前实际生效的默认检测地址。
func (s *IQGroupTestService) GetManxueConfig(ctx context.Context) (*IQManxueConfig, error) {
	st, err := s.loadManxueSettings(ctx)
	if err != nil {
		return nil, err
	}
	out := &IQManxueConfig{BaseURL: st.BaseURL, ProxyID: st.ProxyID, SiteBaseURL: st.SiteBaseURL}
	if eff, err := s.resolveTargetBaseURL(ctx, ""); err != nil {
		out.SiteBaseURLError = err.Error()
	} else {
		out.EffectiveSiteBaseURL = eff
	}
	return out, nil
}

// UpdateManxueConfig 校验并保存设置。
func (s *IQGroupTestService) UpdateManxueConfig(ctx context.Context, in IQManxueConfigUpdate) (*IQManxueConfig, error) {
	if s.settingRepo == nil {
		return nil, infraerrors.ServiceUnavailable("IQ_GROUP_UNAVAILABLE", "设置存储不可用")
	}
	baseURL, err := normalizeIQManxueBaseURL(in.BaseURL)
	if err != nil {
		return nil, infraerrors.BadRequest("IQ_MANXUE_BAD_BASE_URL", err.Error())
	}
	if in.ProxyID < 0 {
		return nil, infraerrors.BadRequest("IQ_MANXUE_BAD_PROXY", "出站代理无效")
	}
	if in.ProxyID > 0 {
		if s.proxyRepo == nil {
			return nil, infraerrors.BadRequest("IQ_MANXUE_BAD_PROXY", "出站代理不可用")
		}
		if _, err := s.proxyRepo.GetByID(ctx, in.ProxyID); err != nil {
			return nil, infraerrors.BadRequest("IQ_MANXUE_BAD_PROXY", "出站代理不存在")
		}
	}
	site := strings.TrimSpace(in.SiteBaseURL)
	if site != "" {
		normalized, err := normalizeIQGatewayBaseURL(site)
		if err != nil {
			return nil, infraerrors.BadRequest("IQ_MANXUE_BAD_SITE_URL", err.Error())
		}
		site = normalized
	}
	updates := map[string]string{
		SettingKeyIQManxueBaseURL:     baseURL,
		SettingKeyIQManxueProxyID:     strconv.FormatInt(in.ProxyID, 10),
		SettingKeyIQManxueSiteBaseURL: site,
	}
	if err := s.settingRepo.SetMultiple(ctx, updates); err != nil {
		return nil, err
	}
	return s.GetManxueConfig(ctx)
}

// resolveTargetBaseURL 计算交给 manxue 的 base_url：计划自填 → 测智设置 → api_base_url → frontend_url。
func (s *IQGroupTestService) resolveTargetBaseURL(ctx context.Context, planBaseURL string) (string, error) {
	if raw := strings.TrimSpace(planBaseURL); raw != "" {
		return normalizeIQGatewayBaseURL(raw)
	}
	candidates := make([]string, 0, 4)
	if s.settingRepo != nil {
		v, err := s.settingRepo.GetMultiple(ctx, []string{SettingKeyIQManxueSiteBaseURL, SettingKeyAPIBaseURL, SettingKeyFrontendURL})
		if err != nil {
			return "", err
		}
		candidates = append(candidates, v[SettingKeyIQManxueSiteBaseURL], v[SettingKeyAPIBaseURL], v[SettingKeyFrontendURL])
	}
	if s.cfg != nil {
		candidates = append(candidates, s.cfg.Server.FrontendURL)
	}
	for _, c := range candidates {
		if strings.TrimSpace(c) != "" {
			return normalizeIQGatewayBaseURL(c)
		}
	}
	return "", errors.New("未配置站点地址：请在测智设置里填写默认检测地址，或在系统设置中配置 API 端点地址")
}

// normalizeIQGatewayBaseURL 把站点地址规范成 https://host[/path]/v1（manxue 会再拼 /responses）。
func normalizeIQGatewayBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("检测地址为空")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("检测地址无效：%s", raw)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return "", fmt.Errorf("检测地址必须是 https 公网地址（manxue 只接受 https）：%s", raw)
	}
	if iqIsPrivateHost(u.Hostname()) {
		return "", fmt.Errorf("检测地址是内网或本机地址，manxue 无法访问：%s", raw)
	}
	path := strings.TrimRight(u.Path, "/")
	path = strings.TrimSuffix(path, "/responses")
	path = strings.TrimSuffix(strings.TrimRight(path, "/"), "/v1")
	u.Scheme = "https"
	u.Path = strings.TrimRight(path, "/") + "/v1"
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	u.User = nil
	return u.String(), nil
}

func iqIsPrivateHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsLinkLocalMulticast()
	}
	return false
}

// normalizeIQManxueBaseURL 规范 manxue 地址（站点根地址，不带 /api）。
func normalizeIQManxueBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return IQManxueDefaultBaseURL, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", fmt.Errorf("manxue 地址无效：%s", raw)
	}
	path := strings.TrimRight(u.Path, "/")
	path = strings.TrimSuffix(path, "/api/v1/tests")
	path = strings.TrimSuffix(path, "/api/v1")
	path = strings.TrimSuffix(path, "/api")
	u.Path = strings.TrimRight(path, "/")
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	u.User = nil
	return strings.TrimRight(u.String(), "/"), nil
}

// manxueClient 按当前设置构建客户端（可选出站代理）。
func (s *IQGroupTestService) manxueClient(ctx context.Context) (*iqManxueClient, error) {
	st, err := s.loadManxueSettings(ctx)
	if err != nil {
		return nil, err
	}
	baseURL, err := normalizeIQManxueBaseURL(st.BaseURL)
	if err != nil {
		return nil, err
	}
	proxyURL := ""
	if st.ProxyID > 0 && s.proxyRepo != nil {
		p, err := s.proxyRepo.GetByID(ctx, st.ProxyID)
		if err != nil || p == nil {
			return nil, fmt.Errorf("出站代理 #%d 不可用", st.ProxyID)
		}
		proxyURL = p.URL()
	}
	hc, err := s.httpClientFor(proxyURL)
	if err != nil {
		return nil, err
	}
	return newIQManxueClient(baseURL, hc), nil
}

// ---------------- 计划 ----------------

func iqGroupBadInput(msg string) error {
	return infraerrors.BadRequest("IQ_GROUP_INVALID_INPUT", msg)
}

// applyIQGroupPlanInput 校验并写入计划的可编辑字段（Key、分组除外）。
func (s *IQGroupTestService) applyIQGroupPlanInput(p *IQGroupPlan, in IQGroupPlanInput, creating bool) error {
	benchmarks := make([]string, 0, len(in.Benchmarks))
	for _, b := range in.Benchmarks {
		b = strings.ToLower(strings.TrimSpace(b))
		if !slices.Contains(iqGroupBenchmarks, b) {
			return iqGroupBadInput("检测类型只支持 pelican（鹈鹕骑行）和 creative（自由创作）")
		}
		if !slices.Contains(benchmarks, b) {
			benchmarks = append(benchmarks, b)
		}
	}
	if len(benchmarks) == 0 {
		return iqGroupBadInput("至少选择一种检测类型")
	}
	sort.SliceStable(benchmarks, func(i, j int) bool {
		return slices.Index(iqGroupBenchmarks, benchmarks[i]) < slices.Index(iqGroupBenchmarks, benchmarks[j])
	})
	model := strings.TrimSpace(in.Model)
	if model == "" {
		model = IQGroupDefaultModel
	}
	if len(model) > 128 {
		return iqGroupBadInput("模型名过长")
	}
	effort := strings.ToLower(strings.TrimSpace(in.ReasoningEffort))
	if effort == "" {
		effort = "low"
	}
	if !slices.Contains([]string{"low", "medium", "high"}, effort) {
		return iqGroupBadInput("推理程度只支持 low、medium、high")
	}
	tier := strings.ToLower(strings.TrimSpace(in.ServiceTier))
	if tier == "default" {
		tier = ""
	}
	if !slices.Contains([]string{"", "priority", "ultrafast"}, tier) {
		return iqGroupBadInput("服务档位只支持默认、priority、ultrafast")
	}
	baseURL := strings.TrimSpace(in.BaseURL)
	if baseURL != "" {
		normalized, err := normalizeIQGatewayBaseURL(baseURL)
		if err != nil {
			return iqGroupBadInput(err.Error())
		}
		baseURL = normalized
	}
	cronExpr := strings.Join(strings.Fields(in.CronExpression), " ")
	if cronExpr != "" {
		if err := validateIQGroupCron(cronExpr, s.now().In(s.loc)); err != nil {
			return iqGroupBadInput(err.Error())
		}
	}
	maxRounds := in.MaxRounds
	if maxRounds == 0 {
		maxRounds = iqGroupDefaultMaxRounds
	}
	if maxRounds < 1 || maxRounds > iqGroupMaxRoundsLimit {
		return iqGroupBadInput(fmt.Sprintf("保留轮数需在 1–%d 之间", iqGroupMaxRoundsLimit))
	}

	p.Benchmarks = benchmarks
	p.Model = model
	p.ReasoningEffort = effort
	p.ServiceTier = tier
	p.BaseURL = baseURL
	p.CronExpression = cronExpr
	p.MaxRounds = maxRounds
	if in.Enabled != nil {
		p.Enabled = *in.Enabled
	} else if creating {
		p.Enabled = true
	}
	if in.Public != nil {
		p.Public = *in.Public
	} else if creating {
		p.Public = true
	}
	p.NextRunAt = s.nextRunFor(p)
	return nil
}

// validateIQGroupCron 校验 cron，并要求相邻两次运行至少间隔 5 分钟。
func validateIQGroupCron(expr string, from time.Time) error {
	prev, err := computeNextRun(expr, from)
	if err != nil {
		return fmt.Errorf("cron 表达式无效：%s", expr)
	}
	for i := 0; i < 48; i++ {
		next, err := computeNextRun(expr, prev)
		if err != nil {
			return fmt.Errorf("cron 表达式无效：%s", expr)
		}
		if next.Sub(prev) < iqGroupMinCronInterval {
			return fmt.Errorf("两次检测至少间隔 %d 分钟", int(iqGroupMinCronInterval/time.Minute))
		}
		prev = next
	}
	return nil
}

// iqGroupRunsPerDay 估算 cron 每天触发次数（用于界面展示消耗）。
func iqGroupRunsPerDay(expr string, from time.Time) int {
	if strings.TrimSpace(expr) == "" {
		return 0
	}
	end := from.Add(24 * time.Hour)
	cur := from
	n := 0
	for n < 24*60 {
		next, err := computeNextRun(expr, cur)
		if err != nil || next.After(end) {
			break
		}
		n++
		cur = next
	}
	return n
}

func (s *IQGroupTestService) nextRunFor(p *IQGroupPlan) *time.Time {
	if !p.Enabled || p.CronExpression == "" {
		return nil
	}
	next, err := computeNextRun(p.CronExpression, s.now().In(s.loc))
	if err != nil {
		return nil
	}
	return &next
}

func (s *IQGroupTestService) decoratePlan(p *IQGroupPlan) *IQGroupPlan {
	if p == nil {
		return nil
	}
	if p.Benchmarks == nil {
		p.Benchmarks = []string{}
	}
	p.RunsPerDay = iqGroupRunsPerDay(p.CronExpression, s.now().In(s.loc))
	return p
}

// iqGroupKeyProblem 返回 Key 不能用于检测的原因；可用时返回空串。
func iqGroupKeyProblem(key *APIKey, err error, groupID int64) string {
	if err != nil || key == nil {
		return "API Key 不存在或已删除"
	}
	if !key.IsActive() {
		return "API Key 已停用"
	}
	if key.IsExpired() {
		return "API Key 已过期"
	}
	if key.IsQuotaExhausted() {
		return "API Key 额度已用尽"
	}
	if key.GroupID == nil || *key.GroupID <= 0 {
		return "API Key 没有绑定分组"
	}
	if groupID > 0 && *key.GroupID != groupID {
		return "API Key 已不再绑定该分组"
	}
	return ""
}

func maskIQGroupKey(key string) string {
	key = strings.TrimSpace(key)
	if len(key) <= 10 {
		return strings.Repeat("*", len(key))
	}
	return key[:6] + "…" + key[len(key)-4:]
}

// ListGroupKeyOptions 列出当前管理员自己的 API Key，标注分组和是否已有测智计划。
func (s *IQGroupTestService) ListGroupKeyOptions(ctx context.Context, adminUserID int64) ([]IQGroupKeyOption, error) {
	if s.apiKeyRepo == nil {
		return []IQGroupKeyOption{}, nil
	}
	keys, _, err := s.apiKeyRepo.ListByUserID(ctx, adminUserID, pagination.PaginationParams{Page: 1, PageSize: 1000}, APIKeyListFilters{})
	if err != nil {
		return nil, err
	}
	plans, err := s.repo.ListGroupPlans(ctx)
	if err != nil {
		return nil, err
	}
	planByGroup := make(map[int64]int64, len(plans))
	for _, p := range plans {
		planByGroup[p.GroupID] = p.ID
	}
	out := make([]IQGroupKeyOption, 0, len(keys))
	for i := range keys {
		k := &keys[i]
		opt := IQGroupKeyOption{
			ID:             k.ID,
			Name:           k.Name,
			MaskedKey:      maskIQGroupKey(k.Key),
			Status:         k.Status,
			HasIPWhitelist: len(k.IPWhitelist) > 0,
		}
		if k.GroupID != nil {
			opt.GroupID = *k.GroupID
			opt.PlanID = planByGroup[*k.GroupID]
		}
		if k.Group != nil {
			opt.GroupName = k.Group.Name
			opt.GroupPlatform = k.Group.Platform
		}
		opt.Problem = iqGroupKeyProblem(k, nil, 0)
		opt.Usable = opt.Problem == ""
		out = append(out, opt)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].GroupName != out[j].GroupName {
			return out[i].GroupName < out[j].GroupName
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// ListGroupPlans 列出全部分组测智计划。
func (s *IQGroupTestService) ListGroupPlans(ctx context.Context) ([]*IQGroupPlan, error) {
	plans, err := s.repo.ListGroupPlans(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range plans {
		s.decoratePlan(p)
	}
	return plans, nil
}

// GetGroupPlan 返回单个计划。
func (s *IQGroupTestService) GetGroupPlan(ctx context.Context, id int64) (*IQGroupPlan, error) {
	p, err := s.repo.GetGroupPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.decoratePlan(p), nil
}

// CreateGroupPlans 为选中的每个 Key 所属分组各建一个计划。
func (s *IQGroupTestService) CreateGroupPlans(ctx context.Context, adminUserID int64, in IQGroupPlanInput) ([]*IQGroupPlan, error) {
	ids := make([]int64, 0, len(in.APIKeyIDs))
	for _, id := range in.APIKeyIDs {
		if id > 0 && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, iqGroupBadInput("至少选择一个 API Key")
	}
	if len(ids) > iqGroupMaxKeysPerCreate {
		return nil, iqGroupBadInput(fmt.Sprintf("一次最多选择 %d 个 API Key", iqGroupMaxKeysPerCreate))
	}
	template := &IQGroupPlan{}
	if err := s.applyIQGroupPlanInput(template, in, true); err != nil {
		return nil, err
	}
	owned, err := s.apiKeyRepo.VerifyOwnership(ctx, adminUserID, ids)
	if err != nil {
		return nil, err
	}
	if len(owned) != len(ids) {
		return nil, infraerrors.Forbidden("IQ_GROUP_KEY_NOT_OWNED", "只能选择你自己的 API Key")
	}

	type pick struct {
		key   *APIKey
		group int64
	}
	picks := make([]pick, 0, len(ids))
	seen := map[int64]string{}
	conflicts := make([]string, 0)
	for _, id := range ids {
		key, err := s.apiKeyRepo.GetByID(ctx, id)
		if problem := iqGroupKeyProblem(key, err, 0); problem != "" {
			name := fmt.Sprintf("#%d", id)
			if key != nil {
				name = key.Name
			}
			return nil, iqGroupBadInput(fmt.Sprintf("API Key「%s」不可用：%s", name, problem))
		}
		gid := *key.GroupID
		groupName := fmt.Sprintf("#%d", gid)
		if key.Group != nil && key.Group.Name != "" {
			groupName = key.Group.Name
		}
		if prev, ok := seen[gid]; ok {
			return nil, iqGroupBadInput(fmt.Sprintf("「%s」和「%s」属于同一分组「%s」，每个分组只能建一个计划", prev, key.Name, groupName))
		}
		seen[gid] = key.Name
		if existing, err := s.repo.GetGroupPlanByGroup(ctx, gid); err == nil && existing != nil {
			conflicts = append(conflicts, groupName)
			continue
		} else if err != nil && !errors.Is(err, ErrIQGroupPlanNotFound) {
			return nil, err
		}
		picks = append(picks, pick{key: key, group: gid})
	}
	if len(conflicts) > 0 {
		return nil, infraerrors.Conflict("IQ_GROUP_PLAN_EXISTS", "以下分组已有测智计划，请直接编辑："+strings.Join(conflicts, "、"))
	}

	created := make([]*IQGroupPlan, 0, len(picks))
	for _, pk := range picks {
		p := *template
		p.Benchmarks = slices.Clone(template.Benchmarks)
		p.GroupID = pk.group
		p.APIKeyID = pk.key.ID
		p.CreatedBy = adminUserID
		saved, err := s.repo.CreateGroupPlan(ctx, &p)
		if err != nil {
			return created, err
		}
		created = append(created, s.decoratePlan(saved))
	}
	return created, nil
}

// UpdateGroupPlan 更新计划；换 Key 时新 Key 必须属于当前管理员且绑定同一分组。
func (s *IQGroupTestService) UpdateGroupPlan(ctx context.Context, adminUserID, id int64, in IQGroupPlanInput) (*IQGroupPlan, error) {
	p, err := s.repo.GetGroupPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.APIKeyID > 0 && in.APIKeyID != p.APIKeyID {
		owned, err := s.apiKeyRepo.VerifyOwnership(ctx, adminUserID, []int64{in.APIKeyID})
		if err != nil {
			return nil, err
		}
		if len(owned) != 1 {
			return nil, infraerrors.Forbidden("IQ_GROUP_KEY_NOT_OWNED", "只能选择你自己的 API Key")
		}
		key, err := s.apiKeyRepo.GetByID(ctx, in.APIKeyID)
		if problem := iqGroupKeyProblem(key, err, p.GroupID); problem != "" {
			return nil, iqGroupBadInput("新的 API Key 不可用：" + problem)
		}
		p.APIKeyID = key.ID
	}
	if err := s.applyIQGroupPlanInput(p, in, false); err != nil {
		return nil, err
	}
	saved, err := s.repo.UpdateGroupPlan(ctx, p)
	if err != nil {
		return nil, err
	}
	return s.decoratePlan(saved), nil
}

// DeleteGroupPlan 删除计划；已有记录保留（plan_id 置空），用户侧不再展示。
func (s *IQGroupTestService) DeleteGroupPlan(ctx context.Context, id int64) error {
	if _, err := s.repo.GetGroupPlan(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteGroupPlan(ctx, id)
}

// RunGroupPlanNow 立即执行一轮；上一轮还没结束时拒绝。
func (s *IQGroupTestService) RunGroupPlanNow(ctx context.Context, id int64) ([]*IQGroupResult, error) {
	p, err := s.repo.GetGroupPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	active, err := s.repo.HasActiveGroupRound(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, infraerrors.Conflict("IQ_GROUP_ROUND_RUNNING", "上一轮检测还没结束，请稍后再试")
	}
	return s.startRound(ctx, p, 0)
}

// ---------------- 记录（管理员） ----------------

func clampIQGroupPage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > iqGroupMaxPageSize {
		size = iqGroupMaxPageSize
	}
	return page, size
}

// ListGroupResults 分页列出检测记录；withPreview 时给带作品的记录签发预览地址。
func (s *IQGroupTestService) ListGroupResults(ctx context.Context, f IQGroupResultFilter, withPreview bool) ([]*IQGroupResult, int64, error) {
	f.Page, f.PageSize = clampIQGroupPage(f.Page, f.PageSize)
	items, total, err := s.repo.ListGroupResults(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	if withPreview {
		for _, it := range items {
			if it.HasHTML {
				it.PreviewURL = s.artworkPreviewURL(it.ID)
			}
		}
	}
	return items, total, nil
}

// GetGroupResult 返回单条记录（含作品源码和预览地址）。
func (s *IQGroupTestService) GetGroupResult(ctx context.Context, id int64) (*IQGroupResult, error) {
	r, err := s.repo.GetGroupResult(ctx, id, true)
	if err != nil {
		return nil, err
	}
	if r.HasHTML {
		r.PreviewURL = s.artworkPreviewURL(r.ID)
	}
	return r, nil
}

// CancelGroupResult 取消进行中的检测。
func (s *IQGroupTestService) CancelGroupResult(ctx context.Context, id int64) (*IQGroupResult, error) {
	r, err := s.repo.GetGroupResult(ctx, id, false)
	if err != nil {
		return nil, err
	}
	if iqGroupTerminal(r.Status) {
		return nil, infraerrors.Conflict("IQ_GROUP_RESULT_FINISHED", "这次检测已经结束")
	}
	if r.Status == IQGroupStatusRunning && r.RemoteID != "" {
		if client, err := s.manxueClient(ctx); err == nil {
			_ = client.Cancel(ctx, r.RemoteID)
		}
	}
	now := s.now()
	r.Status = IQGroupStatusCancelled
	r.ErrorMessage = "已由管理员取消"
	r.FinishedAt = &now
	r.NextPollAt = nil
	if _, err := s.repo.UpdateGroupResult(ctx, r); err != nil {
		return nil, err
	}
	s.finalizeRound(ctx, r)
	return s.repo.GetGroupResult(ctx, id, false)
}

// DeleteGroupResult 删除一条记录（进行中的会先停止跟踪）。
func (s *IQGroupTestService) DeleteGroupResult(ctx context.Context, id int64) error {
	if _, err := s.repo.GetGroupResult(ctx, id, false); err != nil {
		return err
	}
	return s.repo.DeleteGroupResult(ctx, id)
}

// ---------------- 用户画廊 ----------------

func (s *IQGroupTestService) visibleGroups(ctx context.Context, userID int64) (map[int64]Group, error) {
	groups, err := s.availableGroups(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Group, len(groups))
	for _, g := range groups {
		out[g.ID] = g
	}
	return out, nil
}

// publicVisiblePlans 返回用户可见分组里启用且公开的计划。
func (s *IQGroupTestService) publicVisiblePlans(ctx context.Context, userID int64) ([]*IQGroupPlan, map[int64]Group, error) {
	visible, err := s.visibleGroups(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	plans, err := s.repo.ListPublicGroupPlans(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := make([]*IQGroupPlan, 0, len(plans))
	for _, p := range plans {
		if _, ok := visible[p.GroupID]; ok {
			out = append(out, p)
		}
	}
	return out, visible, nil
}

func iqLocalizedGroupName(g Group, lang string) string {
	return g.I18n.LocalizeName(lang, g.Name)
}

// ListGalleryGroups 返回用户能在画廊里选择的分组及其测智状态（渠道状态页也用它）。
func (s *IQGroupTestService) ListGalleryGroups(ctx context.Context, userID int64, lang string) ([]IQGalleryGroup, error) {
	plans, visible, err := s.publicVisiblePlans(ctx, userID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(plans))
	for _, p := range plans {
		ids = append(ids, p.GroupID)
	}
	counts := map[int64]int64{}
	if len(ids) > 0 {
		if counts, err = s.repo.CountGroupArtworks(ctx, ids); err != nil {
			return nil, err
		}
	}
	out := make([]IQGalleryGroup, 0, len(plans))
	for _, p := range plans {
		g := visible[p.GroupID]
		out = append(out, IQGalleryGroup{
			GroupID:      p.GroupID,
			GroupName:    iqLocalizedGroupName(g, lang),
			Platform:     g.Platform,
			Verdict:      p.LastVerdict,
			Model:        p.Model,
			Benchmarks:   append([]string{}, p.Benchmarks...),
			LastTestedAt: p.LastTestedAt,
			ArtworkCount: counts[p.GroupID],
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].GroupName < out[j].GroupName })
	return out, nil
}

func (s *IQGroupTestService) toGalleryItem(r *IQGroupResult, visible map[int64]Group, lang string) IQGalleryItem {
	name := r.GroupName
	if g, ok := visible[r.GroupID]; ok {
		name = iqLocalizedGroupName(g, lang)
	}
	return IQGalleryItem{
		ID:              r.ID,
		GroupID:         r.GroupID,
		GroupName:       name,
		Benchmark:       r.Benchmark,
		Model:           r.Model,
		ReasoningEffort: r.ReasoningEffort,
		Quality:         r.Quality,
		Label:           r.Label,
		Reason:          r.Reason,
		Prompt:          r.Prompt,
		DurationMs:      r.DurationMs,
		InputTokens:     r.InputTokens,
		OutputTokens:    r.OutputTokens,
		CreatedAt:       r.CreatedAt,
		FinishedAt:      r.FinishedAt,
		PreviewURL:      s.artworkPreviewURL(r.ID),
	}
}

// ListGalleryItems 分页列出用户可见的作品。
func (s *IQGroupTestService) ListGalleryItems(ctx context.Context, userID int64, lang string, f IQGalleryFilter) ([]IQGalleryItem, int64, error) {
	plans, visible, err := s.publicVisiblePlans(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	groupIDs := make([]int64, 0, len(plans))
	for _, p := range plans {
		if f.GroupID <= 0 || f.GroupID == p.GroupID {
			groupIDs = append(groupIDs, p.GroupID)
		}
	}
	page, size := clampIQGroupPage(f.Page, f.PageSize)
	if len(groupIDs) == 0 {
		return []IQGalleryItem{}, 0, nil
	}
	benchmark := strings.ToLower(strings.TrimSpace(f.Benchmark))
	if benchmark != "" && !slices.Contains(iqGroupBenchmarks, benchmark) {
		benchmark = ""
	}
	results, total, err := s.repo.ListGroupResults(ctx, IQGroupResultFilter{
		Benchmark:  benchmark,
		Status:     IQGroupStatusSucceeded,
		HasHTML:    true,
		PublicOnly: true,
		GroupIDs:   groupIDs,
		Page:       page,
		PageSize:   size,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]IQGalleryItem, 0, len(results))
	for _, r := range results {
		out = append(out, s.toGalleryItem(r, visible, lang))
	}
	return out, total, nil
}

// GetGalleryItem 返回用户可见的单件作品（含源码）。
func (s *IQGroupTestService) GetGalleryItem(ctx context.Context, userID int64, lang string, id int64) (*IQGalleryItem, error) {
	r, err := s.repo.GetGroupResult(ctx, id, true)
	if err != nil {
		return nil, err
	}
	plans, visible, err := s.publicVisiblePlans(ctx, userID)
	if err != nil {
		return nil, err
	}
	allowed := false
	for _, p := range plans {
		if r.PlanID != nil && p.ID == *r.PlanID && p.GroupID == r.GroupID {
			allowed = true
			break
		}
	}
	if !allowed || r.Status != IQGroupStatusSucceeded || !r.HasHTML {
		return nil, ErrIQGroupResultNotFound
	}
	item := s.toGalleryItem(r, visible, lang)
	item.HTML = r.HTML
	return &item, nil
}

// ---------------- 工具 ----------------

func iqGroupTerminal(status string) bool {
	switch status {
	case IQGroupStatusSucceeded, IQGroupStatusFailed, IQGroupStatusCancelled, IQGroupStatusExpired, IQGroupStatusError:
		return true
	}
	return false
}

func normalizeIQGroupQuality(q string) string {
	switch strings.ToLower(strings.TrimSpace(q)) {
	case IQGroupQualityNormal:
		return IQGroupQualityNormal
	case IQGroupQualityDegraded:
		return IQGroupQualityDegraded
	case IQGroupQualitySuspicious:
		return IQGroupQualitySuspicious
	case "":
		return ""
	default:
		return IQGroupQualityUnknown
	}
}

// AggregateIQGroupVerdict 汇总一轮结果：全部 normal → 通过；任一 degraded/suspicious → 未通过；其余 → 未知。
func AggregateIQGroupVerdict(results []*IQGroupResult) string {
	if len(results) == 0 {
		return IQGroupVerdictUnknown
	}
	allNormal := true
	for _, r := range results {
		if r.Status == IQGroupStatusSucceeded && (r.Quality == IQGroupQualityDegraded || r.Quality == IQGroupQualitySuspicious) {
			return IQGroupVerdictFailed
		}
		if r.Status != IQGroupStatusSucceeded || r.Quality != IQGroupQualityNormal {
			allNormal = false
		}
	}
	if allNormal {
		return IQGroupVerdictPassed
	}
	return IQGroupVerdictUnknown
}

func newIQGroupRandomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newIQGroupRoundID(now time.Time) string {
	return "g" + now.UTC().Format("20060102T150405") + "-" + newIQGroupRandomHex(6)
}
