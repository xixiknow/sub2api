package service

import (
	"context"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

type GiftLotteryDrawParams struct {
	LotteryID          int64
	UserID             int64
	IdempotencyKey     string
	CaptchaFingerprint string
	GrantEnabled       bool
	Now                time.Time
	RandInt            func(n int64) (int64, error)
}

type GiftLotteryRepository interface {
	ListAdminLotteries(ctx context.Context, status string, params pagination.PaginationParams, now time.Time) ([]GiftLotteryCampaign, *pagination.PaginationResult, error)
	GetAdminLottery(ctx context.Context, id int64, now time.Time) (*GiftLotteryCampaign, error)
	CreateLottery(ctx context.Context, c *GiftLotteryCampaign, operatorID int64, now time.Time) (*GiftLotteryCampaign, error)
	UpdateLottery(ctx context.Context, c *GiftLotteryCampaign, replacePrizes bool, operatorID int64, now time.Time) (*GiftLotteryCampaign, error)
	SetLotteryStatus(ctx context.Context, id int64, status string, operatorID int64, now time.Time) (*GiftLotteryCampaign, error)
	ListDraws(ctx context.Context, lotteryID *int64, userID *int64, params pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error)

	// User-facing lottery views, task evaluation, chance reservation, and atomic draw:
	HasActiveLottery(ctx context.Context, now time.Time) (bool, error)
	ListVisibleLotteriesForUser(ctx context.Context, userID int64, now time.Time) ([]GiftLotteryCampaign, error)
	GetUserLotteryCounters(ctx context.Context, lottery *GiftLotteryCampaign, userID int64, now time.Time) (drawsUsedInPeriod, availChances, claimedTotal int, err error)
	EvaluateTaskProgress(ctx context.Context, lottery *GiftLotteryCampaign, userID int64, now time.Time) (currentValue float64, err error)
	ClaimTaskChanceAtomic(ctx context.Context, lotteryID, userID int64, now time.Time) (*GiftLotteryChance, error)
	GetDrawByIdempotencyKey(ctx context.Context, lotteryID, userID int64, key string) (*GiftLotteryDrawRecord, error)
	ExecuteDrawAtomic(ctx context.Context, params GiftLotteryDrawParams) (*GiftLotteryDrawRecord, error)
	GetOperationsReviewReport(ctx context.Context, startTime, endTime, now time.Time) (*GiftOperationsReviewReport, error)
}

type GiftLotteryService struct {
	repo              GiftLotteryRepository
	giftWalletService *GiftWalletService
	captchaVerifier   GiftActivationCaptchaVerifier
	cfg               *config.Config
	now               func() time.Time
	randInt           func(n int64) (int64, error)
	onLotteryChanged  func()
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

// HasActiveLottery reports whether at least one lottery campaign is currently
// active within its [starts_at, ends_at) window.
func (s *GiftLotteryService) HasActiveLottery(ctx context.Context) bool {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return false
	}
	if s.giftWalletService != nil && !s.giftWalletService.IsEnabled(ctx) {
		return false
	}
	ok, err := s.repo.HasActiveLottery(ctx, s.now().UTC())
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

// ---- Admin APIs ----

func (s *GiftLotteryService) ListAdminLotteries(ctx context.Context, status string, params pagination.PaginationParams) ([]GiftLotteryCampaign, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() {
		return []GiftLotteryCampaign{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	if s.repo == nil {
		return nil, nil, ErrServiceUnavailable
	}
	return s.repo.ListAdminLotteries(ctx, strings.TrimSpace(status), params, s.now().UTC())
}

func (s *GiftLotteryService) GetAdminLottery(ctx context.Context, id int64) (*GiftLotteryCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftLotteryNotFound
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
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
	prizes := make([]GiftLotteryPrize, 0, len(in.Prizes))
	for i, p := range in.Prizes {
		order := p.SortOrder
		if order == 0 {
			order = i + 1
		}
		prizes = append(prizes, GiftLotteryPrize{
			Name:         strings.TrimSpace(p.Name),
			AmountUSD:    QuantizeUsageBillingAmount(p.AmountUSD),
			InitialStock: p.InitialStock,
			SortOrder:    order,
		})
	}
	c := &GiftLotteryCampaign{
		CampaignKey:       in.CampaignKey,
		Name:              in.Name,
		Description:       in.Description,
		LotteryMode:       in.LotteryMode,
		Status:            status,
		StartsAt:          in.StartsAt.UTC(),
		EndsAt:            in.EndsAt.UTC(),
		DrawLimitMode:     in.DrawLimitMode,
		MaxDrawsPerPeriod: in.MaxDrawsPerPeriod,
		PoolMode:          in.PoolMode,
		TaskType:          in.TaskType,
		TaskThreshold:     QuantizeUsageBillingAmount(in.TaskThreshold),
		ChanceBufferHours: in.ChanceBufferHours,
		ValidityDays:      in.ValidityDays,
		TotalBudgetUSD:    quantizeOptionalPositive(in.TotalBudgetUSD),
		Prizes:            prizes,
	}
	c.Normalize()
	if err := c.Validate(true); err != nil {
		return nil, err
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
	updated.TaskType = in.TaskType
	updated.TaskThreshold = QuantizeUsageBillingAmount(in.TaskThreshold)
	updated.ChanceBufferHours = in.ChanceBufferHours
	updated.ValidityDays = in.ValidityDays
	updated.TotalBudgetUSD = quantizeOptionalPositive(in.TotalBudgetUSD)

	replacePrizes := false
	if len(in.Prizes) > 0 && existing.Status == GiftCampaignStatusDraft {
		replacePrizes = true
		prizes := make([]GiftLotteryPrize, 0, len(in.Prizes))
		for i, p := range in.Prizes {
			order := p.SortOrder
			if order == 0 {
				order = i + 1
			}
			prizes = append(prizes, GiftLotteryPrize{
				Name:         strings.TrimSpace(p.Name),
				AmountUSD:    QuantizeUsageBillingAmount(p.AmountUSD),
				InitialStock: p.InitialStock,
				SortOrder:    order,
			})
		}
		updated.Prizes = prizes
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
	updated, err := s.repo.SetLotteryStatus(ctx, id, status, operatorID, s.now().UTC())
	if err != nil {
		return nil, err
	}
	s.notifyLotteryChanged()
	return updated, nil
}

func (s *GiftLotteryService) ListAdminDraws(ctx context.Context, lotteryID *int64, userID *int64, params pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return []GiftLotteryDrawRecord{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	return s.repo.ListDraws(ctx, lotteryID, userID, params)
}

// ---- User APIs (Anti-Snipe, Task-Threshold & Idempotent Captcha-Verified Draw) ----

func (s *GiftLotteryService) ListUserLotteries(ctx context.Context, user *User) ([]UserLotteryView, error) {
	if s == nil || user == nil || s.isSimpleMode() || s.repo == nil {
		return []UserLotteryView{}, nil
	}
	if s.giftWalletService != nil && !s.giftWalletService.IsEnabled(ctx) {
		return []UserLotteryView{}, nil
	}
	now := s.now().UTC()
	campaigns, err := s.repo.ListVisibleLotteriesForUser(ctx, user.ID, now)
	if err != nil {
		return nil, err
	}
	out := make([]UserLotteryView, 0, len(campaigns))
	for i := range campaigns {
		c := &campaigns[i]
		used, availChances, claimedTotal, err := s.repo.GetUserLotteryCounters(ctx, c, user.ID, now)
		if err != nil {
			return nil, err
		}
		var taskVal float64
		taskQualified := true
		if c.LotteryMode == GiftLotteryModeTaskThreshold {
			taskVal, err = s.repo.EvaluateTaskProgress(ctx, c, user.ID, now)
			if err != nil {
				return nil, err
			}
			taskQualified = taskVal >= c.TaskThreshold
		}
		publicPrizes := BuildPublicLotteryPrizes(c.Prizes)
		poolHasStock := c.TotalRemainingStock > 0
		isActiveNow := c.Status == GiftCampaignStatusActive && !now.Before(c.StartsAt) && now.Before(c.EndsAt)

		drawsRemaining := max(0, c.MaxDrawsPerPeriod-used)
		canClaim := false
		canDraw := false
		if c.LotteryMode == GiftLotteryModeTaskThreshold {
			// New chances require active window, met task, under user cap, and unreserved stock > 0.
			canClaim = isActiveNow && taskQualified && claimedTotal < c.MaxDrawsPerPeriod && c.TotalRemainingStock > c.ReservedChances
			// Already-promised chances remain drawable through their buffer expiry even if campaign ended/paused.
			canDraw = availChances > 0 && poolHasStock
		} else {
			canDraw = isActiveNow && drawsRemaining > 0 && poolHasStock
		}

		out = append(out, UserLotteryView{
			ID:                     c.ID,
			CampaignKey:            c.CampaignKey,
			Name:                   c.Name,
			Description:            c.Description,
			LotteryMode:            c.LotteryMode,
			Status:                 c.Status,
			StartsAt:               c.StartsAt,
			EndsAt:                 c.EndsAt,
			DrawLimitMode:          c.DrawLimitMode,
			MaxDrawsPerPeriod:      c.MaxDrawsPerPeriod,
			PoolMode:               c.PoolMode,
			TaskType:               c.TaskType,
			TaskThreshold:          c.TaskThreshold,
			ChanceBufferHours:      c.ChanceBufferHours,
			ValidityDays:           c.ValidityDays,
			Prizes:                 publicPrizes,
			DrawsUsedInPeriod:      used,
			DrawsRemainingInPeriod: drawsRemaining,
			AvailableChances:       availChances,
			ClaimedChancesTotal:    claimedTotal,
			TaskCurrentValue:       taskVal,
			TaskQualified:          taskQualified,
			PoolHasStock:           poolHasStock,
			CanClaimChance:         canClaim,
			CanDraw:                canDraw,
		})
	}
	return out, nil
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
	return s.repo.ClaimTaskChanceAtomic(ctx, lotteryID, user.ID, s.now().UTC())
}

// ExecuteDraw enforces idempotency replay before captcha check, mandatory captcha + fingerprint dedup,
// and atomic stock decrement + draw record + gift wallet credit in one DB transaction.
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

	// 3. Atomic draw, stock decrement, and idempotent gift wallet grant inside one DB TX.
	rec, err := s.repo.ExecuteDrawAtomic(ctx, GiftLotteryDrawParams{
		LotteryID:          lotteryID,
		UserID:             user.ID,
		IdempotencyKey:     key,
		CaptchaFingerprint: captchaFP,
		GrantEnabled:       s.isGrantEnabled(ctx),
		Now:                s.now().UTC(),
		RandInt:            s.randInt,
	})
	if err != nil {
		return nil, err
	}
	if rec != nil && rec.Won && rec.AmountUSD > 0 && !rec.Replayed && s.giftWalletService != nil {
		s.giftWalletService.InvalidateUserBalance(ctx, user.ID)
	}
	return rec, nil
}

func (s *GiftLotteryService) ListUserDraws(ctx context.Context, userID int64, params pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil || userID <= 0 {
		return []GiftLotteryDrawRecord{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	uid := userID
	return s.repo.ListDraws(ctx, nil, &uid, params)
}
