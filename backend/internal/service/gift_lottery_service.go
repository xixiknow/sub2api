package service

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

type GiftLotteryDrawParams struct {
	LotteryID          int64
	UserID             int64
	UserCreatedAt      time.Time
	IdempotencyKey     string
	CaptchaFingerprint string
	GrantEnabled       bool
	Now                time.Time
	RandInt            func(n int64) (int64, error)
}

type GiftLotteryEnrollParams struct {
	LotteryID          int64
	UserID             int64
	UserCreatedAt      time.Time
	CaptchaFingerprint string
	Now                time.Time
}

type GiftLotteryRepository interface {
	ListAdminLotteries(ctx context.Context, status string, params pagination.PaginationParams, now time.Time) ([]GiftLotteryCampaign, *pagination.PaginationResult, error)
	GetAdminLottery(ctx context.Context, id int64, now time.Time) (*GiftLotteryCampaign, error)
	CreateLottery(ctx context.Context, c *GiftLotteryCampaign, operatorID int64, now time.Time) (*GiftLotteryCampaign, error)
	UpdateLottery(ctx context.Context, c *GiftLotteryCampaign, replacePrizes bool, operatorID int64, now time.Time) (*GiftLotteryCampaign, error)
	SetLotteryStatus(ctx context.Context, id int64, status string, operatorID int64, now time.Time) (*GiftLotteryCampaign, error)
	RestockPrize(ctx context.Context, lotteryID, prizeID int64, delta int, operatorID int64, now time.Time) (*GiftLotteryCampaign, error)
	ListPrizeItems(ctx context.Context, lotteryID, prizeID int64, status string, params pagination.PaginationParams) ([]GiftLotteryPrizeItem, *pagination.PaginationResult, error)
	ImportPrizeItems(ctx context.Context, lotteryID, prizeID int64, items []GiftLotteryPrizeItemInput, syncStock bool, operatorID int64, now time.Time) (*GiftLotteryImportItemsResult, error)
	DeletePrizeItem(ctx context.Context, lotteryID, prizeID, itemID int64, operatorID int64, now time.Time) error
	FulfillDraw(ctx context.Context, drawID, operatorID int64, input GiftLotteryFulfillDrawInput, now time.Time) (*GiftLotteryDrawRecord, error)
	ListDraws(ctx context.Context, lotteryID *int64, userID *int64, fulfillmentStatus string, params pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error)

	// Lifecycle auto-end & scheduled batch draw:
	ExpireEndedInstantLotteries(ctx context.Context, now time.Time) (int64, error)
	ListDueScheduledLotteryIDs(ctx context.Context, now time.Time) ([]int64, error)
	EnrollScheduledLotteryAtomic(ctx context.Context, params GiftLotteryEnrollParams) (*GiftLotteryEntry, error)
	SettleScheduledLotteryAtomic(ctx context.Context, lotteryID int64, grantEnabled bool, now time.Time, randInt func(n int64) (int64, error)) (*GiftLotterySettleResult, error)
	ListEntries(ctx context.Context, lotteryID int64, status string, params pagination.PaginationParams) ([]GiftLotteryEntry, *pagination.PaginationResult, error)
	GetUserEntryAndDraw(ctx context.Context, lotteryID, userID int64) (*GiftLotteryEntry, *GiftLotteryDrawRecord, error)
	ListPublicWinners(ctx context.Context, lotteryID int64, limit int) ([]PublicLotteryWinner, error)

	// User-facing lottery views, task evaluation, chance reservation, and atomic draw:
	HasActiveLottery(ctx context.Context, now time.Time, giftWalletEnabled bool) (bool, error)
	HasUserRecharged(ctx context.Context, userID int64) (bool, error)
	ListVisibleLotteriesForUser(ctx context.Context, userID int64, now time.Time) ([]GiftLotteryCampaign, error)
	GetUserLotteryCounters(ctx context.Context, lottery *GiftLotteryCampaign, userID int64, now time.Time) (drawsUsedInPeriod, availChances, claimedTotal int, err error)
	EvaluateTaskProgress(ctx context.Context, lottery *GiftLotteryCampaign, userID int64, now time.Time) (currentValue float64, err error)
	ClaimTaskChanceAtomic(ctx context.Context, lotteryID, userID int64, userCreatedAt time.Time, giftGrantEnabled bool, now time.Time) (*GiftLotteryChance, error)
	GetDrawByIdempotencyKey(ctx context.Context, lotteryID, userID int64, key string) (*GiftLotteryDrawRecord, error)
	ExecuteDrawAtomic(ctx context.Context, params GiftLotteryDrawParams) (*GiftLotteryDrawRecord, error)
	GetOperationsReviewReport(ctx context.Context, startTime, endTime, now time.Time) (*GiftOperationsReviewReport, error)
}

type lotterySubCacheInvalidator interface {
	InvalidateSubCache(userID, groupID int64)
}

type GiftLotteryService struct {
	repo              GiftLotteryRepository
	giftWalletService *GiftWalletService
	captchaVerifier   GiftActivationCaptchaVerifier
	billingCache      BillingCache
	authInvalidator   APIKeyAuthCacheInvalidator
	subInvalidator    lotterySubCacheInvalidator
	cfg               *config.Config
	now               func() time.Time
	randInt           func(n int64) (int64, error)
	onLotteryChanged  func()

	processMu sync.Mutex
	stopCh    chan struct{}
	startOnce sync.Once
	stopOnce  sync.Once
	wg        sync.WaitGroup
}

// SetCacheInvalidators attaches optional main-balance & subscription cache invalidators
// so instant main_balance / subscription wins reflect immediately in API billing & auth.
func (s *GiftLotteryService) SetCacheInvalidators(
	billingCache BillingCache,
	authInvalidator APIKeyAuthCacheInvalidator,
	subInvalidator lotterySubCacheInvalidator,
) {
	if s == nil {
		return
	}
	s.billingCache = billingCache
	s.authInvalidator = authInvalidator
	s.subInvalidator = subInvalidator
}

// SetOnLotteryChanged registers a callback invoked after any lottery campaign
// creation, update, or status transition (e.g. to invalidate HTMLCache so the
// user-facing "active lottery" flag reflects changes immediately).
func (s *GiftLotteryService) SetOnLotteryChanged(fn func()) {
	if s != nil {
		s.onLotteryChanged = fn
	}
}

func (s *GiftLotteryService) notifyLotteryChanged() {
	if s != nil && s.onLotteryChanged != nil {
		s.onLotteryChanged()
	}
}

// StartScheduler starts a periodic background loop that auto-ends expired instant lotteries
// and atomically settles due scheduled-draw lotteries right when ends_at is reached.
func (s *GiftLotteryService) StartScheduler(interval time.Duration) {
	if s == nil || s.repo == nil || s.isSimpleMode() || interval <= 0 {
		return
	}
	s.startOnce.Do(func() {
		s.stopCh = make(chan struct{})
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			s.runSchedulerTick()
			for {
				select {
				case <-ticker.C:
					s.runSchedulerTick()
				case <-s.stopCh:
					return
				}
			}
		}()
	})
}

// Stop halts the background lottery scheduler cleanly (idempotent).
func (s *GiftLotteryService) Stop() {
	if s == nil || s.stopCh == nil {
		return
	}
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
	s.wg.Wait()
}

func (s *GiftLotteryService) runSchedulerTick() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s.ProcessDueLotteries(ctx)
}

// ProcessDueLotteries auto-ends expired instant lotteries and atomically settles any
// scheduled-draw lotteries whose ends_at <= now. Safe to call concurrently & idempotently.
func (s *GiftLotteryService) ProcessDueLotteries(ctx context.Context) {
	if s == nil || s.repo == nil || s.isSimpleMode() {
		return
	}
	if !s.processMu.TryLock() {
		return
	}
	defer s.processMu.Unlock()

	now := s.now().UTC()
	changed := false

	if ended, err := s.repo.ExpireEndedInstantLotteries(ctx, now); err != nil {
		log.Printf("[GiftLottery] ExpireEndedInstantLotteries failed: %v", err)
	} else if ended > 0 {
		changed = true
		log.Printf("[GiftLottery] Auto-ended %d expired instant lotteries", ended)
	}

	dueIDs, err := s.repo.ListDueScheduledLotteryIDs(ctx, now)
	if err != nil {
		log.Printf("[GiftLottery] ListDueScheduledLotteryIDs failed: %v", err)
	} else if len(dueIDs) > 0 {
		grantEnabled := s.isGrantEnabled(ctx)
		for _, id := range dueIDs {
			res, settleErr := s.repo.SettleScheduledLotteryAtomic(ctx, id, grantEnabled, now, s.randInt)
			if settleErr != nil {
				log.Printf("[GiftLottery] Auto-settle scheduled lottery #%d failed: %v", id, settleErr)
				continue
			}
			if res != nil && !res.AlreadySettled {
				changed = true
				s.invalidateSettleCaches(ctx, res)
				log.Printf("[GiftLottery] Auto-settled scheduled lottery #%d: entries=%d winners=%d", id, res.TotalEntries, res.WinnerCount)
			}
		}
	}

	if changed {
		s.notifyLotteryChanged()
	}
}

// HasActiveLottery reports whether at least one playable lottery campaign is currently
// active within its [starts_at, ends_at) window (or a recently settled scheduled lottery).
func (s *GiftLotteryService) HasActiveLottery(ctx context.Context) bool {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return false
	}
	s.ProcessDueLotteries(ctx)
	ok, err := s.repo.HasActiveLottery(ctx, s.now().UTC(), s.isGrantEnabled(ctx))
	if err != nil {
		return false
	}
	return ok
}

func NewGiftLotteryService(
	repo GiftLotteryRepository,
	giftWalletService *GiftWalletService,
	authService *AuthService,
	cfg *config.Config,
) *GiftLotteryService {
	var verifier GiftActivationCaptchaVerifier
	if authService != nil {
		verifier = authService
	}
	return &GiftLotteryService{
		repo:              repo,
		giftWalletService: giftWalletService,
		captchaVerifier:   verifier,
		cfg:               cfg,
		now:               time.Now,
		randInt:           cryptoRandInt64,
	}
}

func (s *GiftLotteryService) isSimpleMode() bool {
	return s != nil && s.cfg != nil && s.cfg.RunMode == config.RunModeSimple
}

func (s *GiftLotteryService) isGrantEnabled(ctx context.Context) bool {
	if s == nil || s.giftWalletService == nil {
		return true
	}
	cfg, err := s.giftWalletService.GetConfig(ctx)
	if err != nil {
		return false
	}
	return cfg.Enabled && cfg.GrantEnabled
}

func buildLotteryPrizesFromInputs(inputs []GiftLotteryPrizeInput) []GiftLotteryPrize {
	prizes := make([]GiftLotteryPrize, 0, len(inputs))
	for i, p := range inputs {
		order := p.SortOrder
		if order == 0 {
			order = i + 1
		}
		items := make([]GiftLotteryPrizeItemInput, 0, len(p.InitialItems))
		for _, it := range p.InitialItems {
			payload := strings.TrimSpace(it.ItemPayload)
			if payload == "" {
				continue
			}
			items = append(items, GiftLotteryPrizeItemInput{
				ItemLabel:   strings.TrimSpace(it.ItemLabel),
				ItemPayload: payload,
			})
		}
		if strings.TrimSpace(p.RawPoolLines) != "" {
			items = append(items, ParsePrizePoolLines(p.RawPoolLines)...)
		}
		prize := GiftLotteryPrize{
			ID:           p.ID,
			Name:         strings.TrimSpace(p.Name),
			PrizeType:    strings.TrimSpace(p.PrizeType),
			AmountUSD:    QuantizeUsageBillingAmount(p.AmountUSD),
			InitialStock: p.InitialStock,
			SortOrder:    order,
			PrizeConfig:  p.PrizeConfig,
			InitialItems: items,
		}
		prize.Normalize()
		if prize.UsesItemPool() && prize.InitialStock <= 0 && len(items) > 0 {
			perWin := max(1, prize.ItemsNeededPerWin())
			if derived := len(items) / perWin; derived > 0 {
				prize.InitialStock = derived
			}
		}
		prizes = append(prizes, prize)
	}
	return prizes
}

// ---- Admin APIs ----

func (s *GiftLotteryService) ListAdminLotteries(ctx context.Context, status string, params pagination.PaginationParams) ([]GiftLotteryCampaign, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() {
		return []GiftLotteryCampaign{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	if s.repo == nil {
		return nil, nil, ErrServiceUnavailable
	}
	s.ProcessDueLotteries(ctx)
	return s.repo.ListAdminLotteries(ctx, strings.TrimSpace(status), params, s.now().UTC())
}

func (s *GiftLotteryService) GetAdminLottery(ctx context.Context, id int64) (*GiftLotteryCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftLotteryNotFound
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	s.ProcessDueLotteries(ctx)
	c, err := s.repo.GetAdminLottery(ctx, id, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrGiftLotteryNotFound
	}
	return c, nil
}

func (s *GiftLotteryService) CreateLottery(ctx context.Context, operatorID int64, in GiftLotteryUpsertInput) (*GiftLotteryCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = GiftCampaignStatusDraft
	}
	if status != GiftCampaignStatusDraft && status != GiftCampaignStatusActive {
		return nil, ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "status"})
	}
	prizes := buildLotteryPrizesFromInputs(in.Prizes)
	c := &GiftLotteryCampaign{
		CampaignKey:       in.CampaignKey,
		Name:              in.Name,
		Description:       in.Description,
		LotteryMode:       in.LotteryMode,
		DrawMode:          in.DrawMode,
		Status:            status,
		StartsAt:          in.StartsAt.UTC(),
		EndsAt:            in.EndsAt.UTC(),
		DrawLimitMode:     in.DrawLimitMode,
		MaxDrawsPerPeriod: in.MaxDrawsPerPeriod,
		PoolMode:          in.PoolMode,
		TaskType:          in.TaskType,
		TaskThreshold:     QuantizeUsageBillingAmount(in.TaskThreshold),
		TaskGrantMode:     in.TaskGrantMode,
		VisualStyle:       in.VisualStyle,
		AudienceFilter:    in.AudienceFilter,
		ChanceBufferHours: in.ChanceBufferHours,
		ValidityDays:      in.ValidityDays,
		TotalBudgetUSD:    quantizeOptionalPositive(in.TotalBudgetUSD),
		Prizes:            prizes,
	}
	c.Normalize()
	if err := c.Validate(true); err != nil {
		return nil, err
	}
	if status == GiftCampaignStatusActive && c.HasGiftWalletPrizes() && !s.isGrantEnabled(ctx) {
		return nil, ErrGiftLotteryGiftWalletRequired
	}
	if status == GiftCampaignStatusActive {
		for _, p := range c.Prizes {
			if p.UsesItemPool() && len(p.InitialItems) < p.ItemsNeededPerWin() {
				return nil, ErrGiftLotteryPrizeItemPoolEmpty
			}
		}
	}
	created, err := s.repo.CreateLottery(ctx, c, operatorID, s.now().UTC())
	if err != nil {
		return nil, err
	}
	s.notifyLotteryChanged()
	return created, nil
}

func (s *GiftLotteryService) UpdateLottery(ctx context.Context, id, operatorID int64, in GiftLotteryUpsertInput) (*GiftLotteryCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	now := s.now().UTC()
	existing, err := s.repo.GetAdminLottery(ctx, id, now)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrGiftLotteryNotFound
	}
	updated := *existing
	if strings.TrimSpace(in.Name) != "" {
		updated.Name = in.Name
	}
	updated.Description = in.Description
	if !in.StartsAt.IsZero() {
		updated.StartsAt = in.StartsAt.UTC()
	}
	if !in.EndsAt.IsZero() {
		updated.EndsAt = in.EndsAt.UTC()
	}
	if strings.TrimSpace(in.DrawLimitMode) != "" {
		updated.DrawLimitMode = in.DrawLimitMode
	}
	if in.MaxDrawsPerPeriod > 0 {
		updated.MaxDrawsPerPeriod = in.MaxDrawsPerPeriod
	}
	if strings.TrimSpace(in.PoolMode) != "" {
		updated.PoolMode = in.PoolMode
	}
	if strings.TrimSpace(in.LotteryMode) != "" {
		updated.LotteryMode = in.LotteryMode
	}
	if strings.TrimSpace(in.DrawMode) != "" && existing.Status == GiftCampaignStatusDraft {
		updated.DrawMode = in.DrawMode
	}
	if strings.TrimSpace(in.TaskGrantMode) != "" {
		updated.TaskGrantMode = in.TaskGrantMode
	}
	if strings.TrimSpace(in.VisualStyle) != "" {
		updated.VisualStyle = in.VisualStyle
	}
	if strings.TrimSpace(in.AudienceFilter) != "" {
		updated.AudienceFilter = in.AudienceFilter
	}
	updated.TaskType = in.TaskType
	updated.TaskThreshold = QuantizeUsageBillingAmount(in.TaskThreshold)
	updated.ChanceBufferHours = in.ChanceBufferHours
	updated.ValidityDays = in.ValidityDays
	updated.TotalBudgetUSD = quantizeOptionalPositive(in.TotalBudgetUSD)

	replacePrizes := false
	if len(in.Prizes) > 0 && existing.Status == GiftCampaignStatusDraft {
		replacePrizes = true
		updated.Prizes = buildLotteryPrizesFromInputs(in.Prizes)
	}
	updated.Normalize()
	if err := updated.Validate(replacePrizes); err != nil {
		return nil, err
	}
	saved, err := s.repo.UpdateLottery(ctx, &updated, replacePrizes, operatorID, now)
	if err != nil {
		return nil, err
	}
	s.notifyLotteryChanged()
	return saved, nil
}

func (s *GiftLotteryService) SetLotteryStatus(ctx context.Context, id, operatorID int64, status string) (*GiftLotteryCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	status = strings.TrimSpace(status)
	switch status {
	case GiftCampaignStatusActive, GiftCampaignStatusPaused, GiftCampaignStatusEnded:
	default:
		return nil, ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "status"})
	}
	now := s.now().UTC()
	if status == GiftCampaignStatusActive {
		existing, err := s.repo.GetAdminLottery(ctx, id, now)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, ErrGiftLotteryNotFound
		}
		if existing.HasGiftWalletPrizes() && !s.isGrantEnabled(ctx) {
			return nil, ErrGiftLotteryGiftWalletRequired
		}
		for _, p := range existing.Prizes {
			if p.UsesItemPool() && p.RemainingStock > 0 && p.AvailablePoolItems < p.ItemsNeededPerWin() {
				return nil, ErrGiftLotteryPrizeItemPoolEmpty
			}
		}
	}
	updated, err := s.repo.SetLotteryStatus(ctx, id, status, operatorID, now)
	if err != nil {
		return nil, err
	}
	s.notifyLotteryChanged()
	return updated, nil
}

func (s *GiftLotteryService) RestockPrize(ctx context.Context, lotteryID, prizeID, operatorID int64, delta int) (*GiftLotteryCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if lotteryID <= 0 || prizeID <= 0 || delta <= 0 || delta > 1000000 {
		return nil, ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "delta"})
	}
	updated, err := s.repo.RestockPrize(ctx, lotteryID, prizeID, delta, operatorID, s.now().UTC())
	if err != nil {
		return nil, err
	}
	s.notifyLotteryChanged()
	return updated, nil
}

func (s *GiftLotteryService) ListPrizeItems(ctx context.Context, lotteryID, prizeID int64, status string, params pagination.PaginationParams) ([]GiftLotteryPrizeItem, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return []GiftLotteryPrizeItem{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	return s.repo.ListPrizeItems(ctx, lotteryID, prizeID, strings.TrimSpace(status), params)
}

func (s *GiftLotteryService) ImportPrizeItems(ctx context.Context, lotteryID, prizeID, operatorID int64, in GiftLotteryImportItemsInput) (*GiftLotteryImportItemsResult, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	items := make([]GiftLotteryPrizeItemInput, 0, len(in.Items))
	for _, it := range in.Items {
		payload := strings.TrimSpace(it.ItemPayload)
		if payload == "" {
			continue
		}
		items = append(items, GiftLotteryPrizeItemInput{
			ItemLabel:   strings.TrimSpace(it.ItemLabel),
			ItemPayload: payload,
		})
	}
	if strings.TrimSpace(in.RawLines) != "" {
		items = append(items, ParsePrizePoolLines(in.RawLines)...)
	}
	if len(items) == 0 {
		return nil, ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "items"})
	}
	if len(items) > 10000 {
		return nil, ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "items"})
	}
	res, err := s.repo.ImportPrizeItems(ctx, lotteryID, prizeID, items, in.SyncStock, operatorID, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if in.SyncStock {
		s.notifyLotteryChanged()
	}
	return res, nil
}

func (s *GiftLotteryService) DeletePrizeItem(ctx context.Context, lotteryID, prizeID, itemID, operatorID int64) error {
	if s == nil || s.isSimpleMode() {
		return ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return ErrServiceUnavailable
	}
	return s.repo.DeletePrizeItem(ctx, lotteryID, prizeID, itemID, operatorID, s.now().UTC())
}

func (s *GiftLotteryService) FulfillDraw(ctx context.Context, drawID, operatorID int64, in GiftLotteryFulfillDrawInput) (*GiftLotteryDrawRecord, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	st := strings.TrimSpace(in.Status)
	if st == "" {
		st = GiftLotteryFulfillmentDelivered
	}
	if st != GiftLotteryFulfillmentDelivered && st != GiftLotteryFulfillmentCancelled {
		return nil, ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "status"})
	}
	in.Status = st
	in.Note = strings.TrimSpace(in.Note)
	in.DeliveredPayload = strings.TrimSpace(in.DeliveredPayload)
	return s.repo.FulfillDraw(ctx, drawID, operatorID, in, s.now().UTC())
}

func (s *GiftLotteryService) ListAdminDraws(ctx context.Context, lotteryID *int64, userID *int64, fulfillmentStatus string, params pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return []GiftLotteryDrawRecord{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	return s.repo.ListDraws(ctx, lotteryID, userID, strings.TrimSpace(fulfillmentStatus), params)
}

func (s *GiftLotteryService) ListAdminEntries(ctx context.Context, lotteryID int64, status string, params pagination.PaginationParams) ([]GiftLotteryEntry, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return []GiftLotteryEntry{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	s.ProcessDueLotteries(ctx)
	return s.repo.ListEntries(ctx, lotteryID, strings.TrimSpace(status), params)
}

// SettleScheduledLotteryNow allows an admin to manually trigger (or early-settle) a scheduled lottery.
func (s *GiftLotteryService) SettleScheduledLotteryNow(ctx context.Context, lotteryID, _ int64) (*GiftLotterySettleResult, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	res, err := s.repo.SettleScheduledLotteryAtomic(ctx, lotteryID, s.isGrantEnabled(ctx), s.now().UTC(), s.randInt)
	if err != nil {
		return nil, err
	}
	if res != nil && !res.AlreadySettled {
		s.invalidateSettleCaches(ctx, res)
		s.notifyLotteryChanged()
	}
	return res, nil
}

// ---- User APIs (Anti-Snipe, Task-Threshold, Scheduled Raffle & Idempotent Captcha-Verified Draw) ----

func (s *GiftLotteryService) ListUserLotteries(ctx context.Context, user *User) ([]UserLotteryView, error) {
	if s == nil || user == nil || s.isSimpleMode() || s.repo == nil {
		return []UserLotteryView{}, nil
	}
	s.ProcessDueLotteries(ctx)
	now := s.now().UTC()
	giftGrantEnabled := s.isGrantEnabled(ctx)
	campaigns, err := s.repo.ListVisibleLotteriesForUser(ctx, user.ID, now)
	if err != nil {
		return nil, err
	}

	needRechargeCheck := false
	for i := range campaigns {
		if campaigns[i].AudienceFilter == GiftLotteryAudiencePaidUsers {
			needRechargeCheck = true
			break
		}
	}
	hasRecharged := false
	if needRechargeCheck {
		hasRecharged, err = s.repo.HasUserRecharged(ctx, user.ID)
		if err != nil {
			return nil, err
		}
	}

	out := make([]UserLotteryView, 0, len(campaigns))
	for i := range campaigns {
		c := &campaigns[i]
		isScheduled := c.DrawMode == GiftLotteryDrawModeScheduled

		var used, availChances, claimedTotal int
		if !isScheduled {
			used, availChances, claimedTotal, err = s.repo.GetUserLotteryCounters(ctx, c, user.ID, now)
			if err != nil {
				return nil, err
			}
		}

		giftBlocked := c.HasGiftWalletPrizes() && !giftGrantEnabled
		if giftBlocked && availChances == 0 && !(isScheduled && c.SettledAt != nil) {
			continue
		}

		audienceEligible := c.IsUserEligibleForAudience(user, hasRecharged)

		var taskVal float64
		taskEarned := 0
		taskNextThreshold := 0.0
		taskQualified := true
		if c.LotteryMode == GiftLotteryModeTaskThreshold {
			taskVal, err = s.repo.EvaluateTaskProgress(ctx, c, user.ID, now)
			if err != nil {
				return nil, err
			}
			taskEarned = c.ComputeTaskEarnedChances(taskVal)
			taskNextThreshold = c.NextTaskThreshold(claimedTotal)
			if isScheduled {
				taskQualified = taskVal+1e-9 >= c.TaskThreshold
			} else {
				taskQualified = taskEarned > claimedTotal
			}
		}
		publicPrizes := BuildPublicLotteryPrizesForMode(c.Prizes, c.DrawMode)
		poolHasStock := false
		for _, pp := range publicPrizes {
			if pp.Availability == GiftLotteryAvailabilityAvailable {
				poolHasStock = true
				break
			}
		}
		isActiveNow := c.Status == GiftCampaignStatusActive && !now.Before(c.StartsAt) && now.Before(c.EndsAt)

		drawsRemaining := max(0, c.MaxDrawsPerPeriod-used)
		canClaim := false
		canDraw := false
		canEnroll := false
		var (
			userEntry      *GiftLotteryEntry
			userDrawRecord *GiftLotteryDrawRecord
			winners        []PublicLotteryWinner
		)

		if isScheduled {
			userEntry, userDrawRecord, err = s.repo.GetUserEntryAndDraw(ctx, c.ID, user.ID)
			if err != nil {
				return nil, err
			}
			if c.SettledAt != nil {
				winners, err = s.repo.ListPublicWinners(ctx, c.ID, 100)
				if err != nil {
					return nil, err
				}
			} else {
				canEnroll = isActiveNow && !giftBlocked && audienceEligible && userEntry == nil && taskQualified
			}
		} else if c.LotteryMode == GiftLotteryModeTaskThreshold {
			// New chances require active window, eligible audience, newly unlocked step, under cap, and unreserved stock > 0.
			canClaim = isActiveNow && !giftBlocked && audienceEligible && taskQualified && claimedTotal < c.MaxDrawsPerPeriod && c.TotalRemainingStock > c.ReservedChances && poolHasStock
			// Already-promised chances remain drawable through their buffer expiry even if campaign ended/paused.
			canDraw = !giftBlocked && availChances > 0 && poolHasStock
		} else {
			canDraw = isActiveNow && !giftBlocked && audienceEligible && drawsRemaining > 0 && poolHasStock
		}

		out = append(out, UserLotteryView{
			ID:                     c.ID,
			CampaignKey:            c.CampaignKey,
			Name:                   c.Name,
			Description:            c.Description,
			LotteryMode:            c.LotteryMode,
			DrawMode:               c.DrawMode,
			Status:                 c.Status,
			StartsAt:               c.StartsAt,
			EndsAt:                 c.EndsAt,
			SettledAt:              c.SettledAt,
			DrawLimitMode:          c.DrawLimitMode,
			MaxDrawsPerPeriod:      c.MaxDrawsPerPeriod,
			PoolMode:               c.PoolMode,
			TaskType:               c.TaskType,
			TaskThreshold:          c.TaskThreshold,
			TaskGrantMode:          c.TaskGrantMode,
			VisualStyle:            c.VisualStyle,
			AudienceFilter:         c.AudienceFilter,
			AudienceEligible:       audienceEligible,
			ChanceBufferHours:      c.ChanceBufferHours,
			ValidityDays:           c.ValidityDays,
			Prizes:                 publicPrizes,
			DrawsUsedInPeriod:      used,
			DrawsRemainingInPeriod: drawsRemaining,
			AvailableChances:       availChances,
			ClaimedChancesTotal:    claimedTotal,
			TaskCurrentValue:       taskVal,
			TaskEarnedChances:      taskEarned,
			TaskNextThreshold:      taskNextThreshold,
			TaskQualified:          taskQualified,
			PoolHasStock:           poolHasStock,
			CanClaimChance:         canClaim,
			CanDraw:                canDraw,
			EntryCount:             c.EntryCount,
			WinnerCount:            c.WinnerCount,
			UserEnrolled:           userEntry != nil,
			UserEntry:              userEntry,
			UserDrawRecord:         userDrawRecord,
			CanEnroll:              canEnroll,
			Winners:                winners,
		})
	}
	return out, nil
}

// EnrollScheduledLottery verifies human captcha and registers the user in a scheduled-draw lottery.
func (s *GiftLotteryService) EnrollScheduledLottery(
	ctx context.Context,
	user *User,
	lotteryID int64,
	proof CaptchaProof,
	remoteIP string,
) (*GiftLotteryEntry, error) {
	if s == nil || user == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if user.Status != StatusActive {
		return nil, ErrUserNotActive
	}
	if s.captchaVerifier == nil {
		return nil, ErrServiceUnavailable
	}
	captchaFP, err := s.captchaVerifier.VerifyCheckinCaptcha(ctx, proof, remoteIP)
	if err != nil {
		return nil, err
	}
	return s.repo.EnrollScheduledLotteryAtomic(ctx, GiftLotteryEnrollParams{
		LotteryID:          lotteryID,
		UserID:             user.ID,
		UserCreatedAt:      user.CreatedAt,
		CaptchaFingerprint: captchaFP,
		Now:                s.now().UTC(),
	})
}

func (s *GiftLotteryService) ClaimTaskChance(ctx context.Context, user *User, lotteryID int64) (*GiftLotteryChance, error) {
	if s == nil || user == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if user.Status != StatusActive {
		return nil, ErrUserNotActive
	}
	return s.repo.ClaimTaskChanceAtomic(ctx, lotteryID, user.ID, user.CreatedAt, s.isGrantEnabled(ctx), s.now().UTC())
}

// ExecuteDraw enforces idempotency replay before captcha check, mandatory captcha + fingerprint dedup,
// pre-draw policy checks, and atomic stock decrement + draw record + multi-type fulfillment in one DB TX.
func (s *GiftLotteryService) ExecuteDraw(
	ctx context.Context,
	user *User,
	lotteryID int64,
	idempotencyKey string,
	proof CaptchaProof,
	remoteIP string,
) (*GiftLotteryDrawRecord, error) {
	if s == nil || user == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if user.Status != StatusActive {
		return nil, ErrUserNotActive
	}
	key := strings.TrimSpace(idempotencyKey)
	if key == "" || len(key) > 128 {
		return nil, ErrGiftLotteryIdempotencyRequired
	}

	// 1. Idempotent retry returns the exact original draw result without re-drawing or double-granting.
	if existing, err := s.repo.GetDrawByIdempotencyKey(ctx, lotteryID, user.ID, key); err == nil && existing != nil {
		existing.Replayed = true
		return existing, nil
	}

	// 2. Mandatory human verification with anti-replay fingerprint (PRD §4).
	if s.captchaVerifier == nil {
		return nil, ErrServiceUnavailable
	}
	captchaFP, err := s.captchaVerifier.VerifyCheckinCaptcha(ctx, proof, remoteIP)
	if err != nil {
		return nil, err
	}

	// 3. Atomic draw, stock decrement, and type-dispatched fulfillment inside one DB TX.
	rec, err := s.repo.ExecuteDrawAtomic(ctx, GiftLotteryDrawParams{
		LotteryID:          lotteryID,
		UserID:             user.ID,
		UserCreatedAt:      user.CreatedAt,
		IdempotencyKey:     key,
		CaptchaFingerprint: captchaFP,
		GrantEnabled:       s.isGrantEnabled(ctx),
		Now:                s.now().UTC(),
		RandInt:            s.randInt,
	})
	if err != nil {
		return nil, err
	}

	// 4. Post-commit cache invalidation for instant-credit reward types.
	if rec != nil && rec.Won && !rec.Replayed {
		s.invalidateRewardCaches(ctx, user.ID, rec)
	}
	return rec, nil
}

func (s *GiftLotteryService) invalidateRewardCaches(ctx context.Context, userID int64, rec *GiftLotteryDrawRecord) {
	if s == nil || rec == nil || userID <= 0 {
		return
	}
	switch rec.PrizeType {
	case "", GiftLotteryPrizeTypeGiftWallet:
		if rec.AmountUSD > 0 && s.giftWalletService != nil {
			s.giftWalletService.InvalidateUserBalance(ctx, userID)
		}
	case GiftLotteryPrizeTypeMainBalance:
		if s.authInvalidator != nil {
			s.authInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if s.billingCache != nil {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.billingCache.InvalidateUserBalance(cacheCtx, userID)
		}
	case GiftLotteryPrizeTypeSubscription:
		if s.authInvalidator != nil {
			s.authInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if rec.FulfillmentPayload.GroupID != nil && *rec.FulfillmentPayload.GroupID > 0 {
			gid := *rec.FulfillmentPayload.GroupID
			if s.subInvalidator != nil {
				s.subInvalidator.InvalidateSubCache(userID, gid)
			}
			if s.billingCache != nil {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = s.billingCache.InvalidateSubscriptionCache(cacheCtx, userID, gid)
			}
		}
	}
}

func (s *GiftLotteryService) invalidateSettleCaches(ctx context.Context, res *GiftLotterySettleResult) {
	if s == nil || res == nil {
		return
	}
	for i := range res.Draws {
		d := &res.Draws[i]
		s.invalidateRewardCaches(ctx, d.UserID, d)
	}
}

func (s *GiftLotteryService) ListUserDraws(ctx context.Context, userID int64, params pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil || userID <= 0 {
		return []GiftLotteryDrawRecord{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	uid := userID
	return s.repo.ListDraws(ctx, nil, &uid, "", params)
}
