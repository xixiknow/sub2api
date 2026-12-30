package service

import (
	"crypto/rand"
	"math"
	"math/big"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	GiftLotteryModeNoThreshold   = "no_threshold"
	GiftLotteryModeTaskThreshold = "task_threshold"

	GiftLotteryDrawLimitCampaignTotal = "campaign_total"
	GiftLotteryDrawLimitDaily         = "daily"

	GiftLotteryPoolModeCampaignTotal = "campaign_total"
	GiftLotteryPoolModeDailyReset    = "daily_reset"

	GiftLotteryTaskInviteActivated = "invite_activated"
	GiftLotteryTaskFirstAPICall    = "first_api_call"
	GiftLotteryTaskActiveDays      = "active_days"
	GiftLotteryTaskRechargeSpend   = "recharge_spend"

	GiftLotteryChanceStatusAvailable = "available"
	GiftLotteryChanceStatusUsed      = "used"
	GiftLotteryChanceStatusExpired   = "expired"

	GiftLotteryAvailabilityAvailable = "available"
	GiftLotteryAvailabilitySoldOut   = "sold_out"

	// GiftLotterySentinelDate represents whole-campaign pool/period buckets in DATE columns.
	GiftLotterySentinelDate = "1970-01-01"
)

var (
	ErrGiftLotteryNotFound            = infraerrors.NotFound("GIFT_LOTTERY_NOT_FOUND", "抽奖活动不存在")
	ErrGiftLotteryNotActive           = infraerrors.Forbidden("GIFT_LOTTERY_NOT_ACTIVE", "当前抽奖活动未在进行中")
	ErrGiftLotteryInvalidConfig       = infraerrors.BadRequest("GIFT_LOTTERY_INVALID_CONFIG", "抽奖活动配置无效")
	ErrGiftLotteryKeyConflict         = infraerrors.Conflict("GIFT_LOTTERY_KEY_CONFLICT", "抽奖活动标识 (campaign_key) 已存在")
	ErrGiftLotteryDrawLimitReached    = infraerrors.Conflict("GIFT_LOTTERY_DRAW_LIMIT_REACHED", "你已用完本周期抽奖次数")
	ErrGiftLotteryOutOfStock          = infraerrors.Conflict("GIFT_LOTTERY_OUT_OF_STOCK", "当前奖池已抽完")
	ErrGiftLotteryTaskNotMet          = infraerrors.Forbidden("GIFT_LOTTERY_TASK_NOT_MET", "尚未满足本次抽奖活动的任务达标条件")
	ErrGiftLotteryNoAvailableChance   = infraerrors.Conflict("GIFT_LOTTERY_NO_AVAILABLE_CHANCE", "当前暂无可用抽奖机会，请先完成任务并领取机会")
	ErrGiftLotteryChanceLimitReached  = infraerrors.Conflict("GIFT_LOTTERY_CHANCE_LIMIT_REACHED", "本场任务抽奖机会已全部领取")
	ErrGiftLotteryCaptchaReplayed     = infraerrors.Conflict("GIFT_LOTTERY_CAPTCHA_REPLAYED", "人机验证凭据已使用，请重新完成验证")
	ErrGiftLotteryBudgetExhausted     = infraerrors.Conflict("GIFT_LOTTERY_BUDGET_EXHAUSTED", "本场抽奖预算已用完")
	ErrGiftLotteryIdempotencyRequired = infraerrors.BadRequest("GIFT_LOTTERY_IDEMPOTENCY_REQUIRED", "缺少抽奖幂等请求编号 (idempotency_key)")
)

// GiftLotteryPrize is the admin-facing prize model (includes exact initial & remaining stock).
type GiftLotteryPrize struct {
	ID                 int64   `json:"id"`
	LotteryID          int64   `json:"lottery_id"`
	Name               string  `json:"name"`
	AmountUSD          float64 `json:"amount_usd"`
	InitialStock       int     `json:"initial_stock"`
	RemainingStock     int     `json:"remaining_stock"`
	InitialProbability float64 `json:"initial_probability"`
	SortOrder          int     `json:"sort_order"`
}

// PublicLotteryPrize is the anti-snipe user-facing prize view (PRD §4):
// strictly exposes ONLY fixed initial probability and coarse "available"/"sold_out" status;
// exact remaining stock counts and dynamic surging tail probabilities are NEVER exposed.
type PublicLotteryPrize struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	AmountUSD          float64 `json:"amount_usd"`
	InitialProbability float64 `json:"initial_probability"`
	Availability       string  `json:"availability"` // available | sold_out
	SortOrder          int     `json:"sort_order"`
}

type GiftLotteryCampaign struct {
	ID                  int64              `json:"id"`
	CampaignKey         string             `json:"campaign_key"`
	Name                string             `json:"name"`
	Description         string             `json:"description"`
	LotteryMode         string             `json:"lottery_mode"`
	Status              string             `json:"status"`
	StartsAt            time.Time          `json:"starts_at"`
	EndsAt              time.Time          `json:"ends_at"`
	DrawLimitMode       string             `json:"draw_limit_mode"`
	MaxDrawsPerPeriod   int                `json:"max_draws_per_period"`
	PoolMode            string             `json:"pool_mode"`
	TaskType            string             `json:"task_type"`
	TaskThreshold       float64            `json:"task_threshold"`
	ChanceBufferHours   int                `json:"chance_buffer_hours"`
	ValidityDays        int                `json:"validity_days"`
	TotalBudgetUSD      *float64           `json:"total_budget_usd,omitempty"`
	GrantedTotalUSD     float64            `json:"granted_total_usd"`
	ReservedChances     int                `json:"reserved_chances"`
	TotalInitialStock   int                `json:"total_initial_stock"`
	TotalRemainingStock int                `json:"total_remaining_stock"`
	Prizes              []GiftLotteryPrize `json:"prizes"`
	CreatedBy           *int64             `json:"created_by,omitempty"`
	UpdatedBy           *int64             `json:"updated_by,omitempty"`
	CreatedAt           time.Time          `json:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"`
}

type GiftLotteryPrizeInput struct {
	Name         string  `json:"name"`
	AmountUSD    float64 `json:"amount_usd"`
	InitialStock int     `json:"initial_stock"`
	SortOrder    int     `json:"sort_order"`
}

type GiftLotteryUpsertInput struct {
	CampaignKey       string                  `json:"campaign_key"`
	Name              string                  `json:"name"`
	Description       string                  `json:"description"`
	LotteryMode       string                  `json:"lottery_mode"`
	Status            string                  `json:"status,omitempty"`
	StartsAt          time.Time               `json:"starts_at"`
	EndsAt            time.Time               `json:"ends_at"`
	DrawLimitMode     string                  `json:"draw_limit_mode"`
	MaxDrawsPerPeriod int                     `json:"max_draws_per_period"`
	PoolMode          string                  `json:"pool_mode"`
	TaskType          string                  `json:"task_type"`
	TaskThreshold     float64                 `json:"task_threshold"`
	ChanceBufferHours int                     `json:"chance_buffer_hours"`
	ValidityDays      int                     `json:"validity_days"`
	TotalBudgetUSD    *float64                `json:"total_budget_usd,omitempty"`
	Prizes            []GiftLotteryPrizeInput `json:"prizes"`
}

// UserLotteryView is the safe user-facing view of a lottery campaign (anti-snipe compliant).
type UserLotteryView struct {
	ID                     int64                `json:"id"`
	CampaignKey            string               `json:"campaign_key"`
	Name                   string               `json:"name"`
	Description            string               `json:"description"`
	LotteryMode            string               `json:"lottery_mode"`
	Status                 string               `json:"status"`
	StartsAt               time.Time            `json:"starts_at"`
	EndsAt                 time.Time            `json:"ends_at"`
	DrawLimitMode          string               `json:"draw_limit_mode"`
	MaxDrawsPerPeriod      int                  `json:"max_draws_per_period"`
	PoolMode               string               `json:"pool_mode"`
	TaskType               string               `json:"task_type"`
	TaskThreshold          float64              `json:"task_threshold"`
	ChanceBufferHours      int                  `json:"chance_buffer_hours"`
	ValidityDays           int                  `json:"validity_days"`
	Prizes                 []PublicLotteryPrize `json:"prizes"`
	DrawsUsedInPeriod      int                  `json:"draws_used_in_period"`
	DrawsRemainingInPeriod int                  `json:"draws_remaining_in_period"`
	AvailableChances       int                  `json:"available_chances"`
	ClaimedChancesTotal    int                  `json:"claimed_chances_total"`
	TaskCurrentValue       float64              `json:"task_current_value"`
	TaskQualified          bool                 `json:"task_qualified"`
	PoolHasStock           bool                 `json:"pool_has_stock"`
	CanClaimChance         bool                 `json:"can_claim_chance"`
	CanDraw                bool                 `json:"can_draw"`
}

type GiftLotteryChance struct {
	ID        int64      `json:"id"`
	LotteryID int64      `json:"lottery_id"`
	UserID    int64      `json:"user_id"`
	SourceKey string     `json:"source_key"`
	Status    string     `json:"status"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	DrawID    *int64     `json:"draw_id,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type GiftLotteryDrawRecord struct {
	ID             int64     `json:"id"`
	LotteryID      int64     `json:"lottery_id"`
	LotteryName    string    `json:"lottery_name,omitempty"`
	UserID         int64     `json:"user_id"`
	UserEmail      string    `json:"user_email,omitempty"`
	PeriodDate     string    `json:"period_date"`
	PoolDate       string    `json:"pool_date"`
	PrizeID        int64     `json:"prize_id"`
	PrizeName      string    `json:"prize_name"`
	AmountUSD      float64   `json:"amount_usd"`
	Won            bool      `json:"won"`
	LotID          *int64    `json:"lot_id,omitempty"`
	ChanceID       *int64    `json:"chance_id,omitempty"`
	IdempotencyKey string    `json:"idempotency_key"`
	Replayed       bool      `json:"replayed"`
	CreatedAt      time.Time `json:"created_at"`
}

// LotterySiteDate returns YYYY-MM-DD in the site timezone (Asia/Shanghai, aligned with daily checkin).
func LotterySiteDate(now time.Time) string {
	return now.In(checkinZone).Format("2006-01-02")
}

func (c GiftLotteryCampaign) PeriodDateFor(now time.Time) string {
	if c.DrawLimitMode == GiftLotteryDrawLimitDaily {
		return LotterySiteDate(now)
	}
	return GiftLotterySentinelDate
}

func (c GiftLotteryCampaign) PoolDateFor(now time.Time) string {
	if c.PoolMode == GiftLotteryPoolModeDailyReset {
		return LotterySiteDate(now)
	}
	return GiftLotterySentinelDate
}

// BuildPublicLotteryPrizes strips all exact inventory numbers and returns fixed initial probabilities
// alongside binary "available" / "sold_out" availability to prevent tail-end sniping (PRD §4).
func BuildPublicLotteryPrizes(prizes []GiftLotteryPrize) []PublicLotteryPrize {
	totalInit := 0
	for _, p := range prizes {
		if p.InitialStock > 0 {
			totalInit += p.InitialStock
		}
	}
	out := make([]PublicLotteryPrize, 0, len(prizes))
	for _, p := range prizes {
		prob := 0.0
		if totalInit > 0 && p.InitialStock > 0 {
			prob = float64(p.InitialStock) / float64(totalInit)
		}
		avail := GiftLotteryAvailabilitySoldOut
		if p.RemainingStock > 0 {
			avail = GiftLotteryAvailabilityAvailable
		}
		out = append(out, PublicLotteryPrize{
			ID:                 p.ID,
			Name:               p.Name,
			AmountUSD:          p.AmountUSD,
			InitialProbability: prob,
			Availability:       avail,
			SortOrder:          p.SortOrder,
		})
	}
	return out
}

// SelectWeightedLotteryPrizeIndex picks an index weighted proportionally by positive stocks.
func SelectWeightedLotteryPrizeIndex(stocks []int, randInt func(n int64) (int64, error)) (int, error) {
	var total int64
	for _, s := range stocks {
		if s > 0 {
			total += int64(s)
		}
	}
	if total <= 0 {
		return -1, ErrGiftLotteryOutOfStock
	}
	if randInt == nil {
		randInt = cryptoRandInt64
	}
	roll, err := randInt(total)
	if err != nil {
		return -1, err
	}
	if roll < 0 {
		roll = 0
	}
	if roll >= total {
		roll = total - 1
	}
	var acc int64
	for i, s := range stocks {
		if s <= 0 {
			continue
		}
		acc += int64(s)
		if roll < acc {
			return i, nil
		}
	}
	return -1, ErrGiftLotteryOutOfStock
}

func cryptoRandInt64(n int64) (int64, error) {
	v, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		return 0, err
	}
	return v.Int64(), nil
}

func (c *GiftLotteryCampaign) Normalize() {
	c.CampaignKey = strings.TrimSpace(c.CampaignKey)
	c.Name = strings.TrimSpace(c.Name)
	c.Description = strings.TrimSpace(c.Description)
	if strings.TrimSpace(c.LotteryMode) == "" {
		c.LotteryMode = GiftLotteryModeNoThreshold
	}
	if strings.TrimSpace(c.DrawLimitMode) == "" {
		c.DrawLimitMode = GiftLotteryDrawLimitCampaignTotal
	}
	if c.MaxDrawsPerPeriod <= 0 {
		c.MaxDrawsPerPeriod = 1
	}
	if strings.TrimSpace(c.PoolMode) == "" {
		c.PoolMode = GiftLotteryPoolModeCampaignTotal
	}
	if c.LotteryMode == GiftLotteryModeTaskThreshold {
		// Task-threshold lotteries use whole-campaign shared pool with reserved promised chances (PRD §4).
		c.PoolMode = GiftLotteryPoolModeCampaignTotal
		c.DrawLimitMode = GiftLotteryDrawLimitCampaignTotal
	} else {
		c.TaskType = ""
		c.TaskThreshold = 0
	}
	if c.TotalBudgetUSD != nil && *c.TotalBudgetUSD <= 0 {
		c.TotalBudgetUSD = nil
	}
}

func (c GiftLotteryCampaign) Validate(requirePrizes bool) error {
	if c.CampaignKey == "" || len(c.CampaignKey) > 64 {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "campaign_key"})
	}
	if c.Name == "" || len(c.Name) > 120 {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "name"})
	}
	if c.LotteryMode != GiftLotteryModeNoThreshold && c.LotteryMode != GiftLotteryModeTaskThreshold {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "lottery_mode"})
	}
	if c.StartsAt.IsZero() || c.EndsAt.IsZero() || !c.EndsAt.After(c.StartsAt) {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "time_range"})
	}
	if c.DrawLimitMode != GiftLotteryDrawLimitCampaignTotal && c.DrawLimitMode != GiftLotteryDrawLimitDaily {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "draw_limit_mode"})
	}
	if c.MaxDrawsPerPeriod <= 0 || c.MaxDrawsPerPeriod > 1000 {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "max_draws_per_period"})
	}
	if c.PoolMode != GiftLotteryPoolModeCampaignTotal && c.PoolMode != GiftLotteryPoolModeDailyReset {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "pool_mode"})
	}
	if c.LotteryMode == GiftLotteryModeTaskThreshold {
		switch c.TaskType {
		case GiftLotteryTaskInviteActivated, GiftLotteryTaskFirstAPICall, GiftLotteryTaskActiveDays, GiftLotteryTaskRechargeSpend:
		default:
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "task_type"})
		}
		if math.IsNaN(c.TaskThreshold) || math.IsInf(c.TaskThreshold, 0) || c.TaskThreshold <= 0 {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "task_threshold"})
		}
	}
	if c.ChanceBufferHours < 0 || c.ChanceBufferHours > 720 {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "chance_buffer_hours"})
	}
	if c.ValidityDays < 0 || c.ValidityDays > 3650 {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "validity_days"})
	}
	if requirePrizes {
		if len(c.Prizes) == 0 {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes"})
		}
		for _, p := range c.Prizes {
			if strings.TrimSpace(p.Name) == "" || p.InitialStock <= 0 || math.IsNaN(p.AmountUSD) || math.IsInf(p.AmountUSD, 0) || p.AmountUSD < 0 {
				return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes"})
			}
		}
	}
	return nil
}
