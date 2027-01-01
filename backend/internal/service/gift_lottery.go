package service

import (
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	GiftLotteryModeNoThreshold   = "no_threshold"
	GiftLotteryModeTaskThreshold = "task_threshold"

	GiftLotteryDrawModeInstant   = "instant"   // draw immediately against finite pool stock
	GiftLotteryDrawModeScheduled = "scheduled" // enroll during [starts_at, ends_at), batch draw fairly at ends_at

	GiftLotteryEntryStatusEnrolled = "enrolled"
	GiftLotteryEntryStatusWon      = "won"
	GiftLotteryEntryStatusLost     = "lost"

	GiftLotteryDrawLimitCampaignTotal = "campaign_total"
	GiftLotteryDrawLimitDaily         = "daily"

	GiftLotteryPoolModeCampaignTotal = "campaign_total"
	GiftLotteryPoolModeDailyReset    = "daily_reset"

	GiftLotteryTaskInviteActivated = "invite_activated"
	GiftLotteryTaskFirstAPICall    = "first_api_call"
	GiftLotteryTaskActiveDays      = "active_days"
	GiftLotteryTaskRechargeSpend   = "recharge_spend"

	GiftLotteryTaskGrantStep = "step" // each multiple of task_threshold earns 1 chance up to max_draws_per_period
	GiftLotteryTaskGrantOnce = "once" // reaching task_threshold once unlocks max_draws_per_period chances

	GiftLotteryVisualWheel = "wheel"
	GiftLotteryVisualCards = "cards"
	GiftLotteryVisualTable = "table"

	GiftLotteryAudienceAll       = "all"
	GiftLotteryAudiencePaidUsers = "paid_users"
	GiftLotteryAudienceNewUsers  = "new_users"

	GiftLotteryPrizeTypeGiftWallet   = "gift_wallet"
	GiftLotteryPrizeTypeMainBalance  = "main_balance"
	GiftLotteryPrizeTypeRedeemCode   = "redeem_code"
	GiftLotteryPrizeTypeExternalPool = "external_item_pool"
	GiftLotteryPrizeTypeSubscription = "subscription"
	GiftLotteryPrizeTypeManual       = "manual_fulfill"
	GiftLotteryPrizeTypeNone         = "none"

	GiftLotteryRedeemModeAutoGenerate = "auto_generate"
	GiftLotteryRedeemModePool         = "pool"

	GiftLotteryPrizeItemAvailable = "available"
	GiftLotteryPrizeItemAssigned  = "assigned"
	GiftLotteryPrizeItemVoided    = "voided"

	GiftLotteryFulfillmentDelivered = "delivered"
	GiftLotteryFulfillmentPending   = "pending"
	GiftLotteryFulfillmentCancelled = "cancelled"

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
	ErrGiftLotteryTaskNotMet          = infraerrors.Forbidden("GIFT_LOTTERY_TASK_NOT_MET", "尚未满足下一次抽奖机会的任务达标条件")
	ErrGiftLotteryNoAvailableChance   = infraerrors.Conflict("GIFT_LOTTERY_NO_AVAILABLE_CHANCE", "当前暂无可用抽奖机会，请先完成任务并领取机会")
	ErrGiftLotteryChanceLimitReached  = infraerrors.Conflict("GIFT_LOTTERY_CHANCE_LIMIT_REACHED", "本场任务抽奖机会已全部领取")
	ErrGiftLotteryCaptchaReplayed     = infraerrors.Conflict("GIFT_LOTTERY_CAPTCHA_REPLAYED", "人机验证凭据已使用，请重新完成验证")
	ErrGiftLotteryBudgetExhausted     = infraerrors.Conflict("GIFT_LOTTERY_BUDGET_EXHAUSTED", "本场抽奖预算已用完")
	ErrGiftLotteryIdempotencyRequired = infraerrors.BadRequest("GIFT_LOTTERY_IDEMPOTENCY_REQUIRED", "缺少抽奖幂等请求编号 (idempotency_key)")
	ErrGiftLotteryGiftWalletRequired  = infraerrors.Forbidden("GIFT_LOTTERY_GIFT_WALLET_REQUIRED", "本场抽奖包含活动赠金奖项，请先在「系统设置」中开启赠送钱包并允许发放")
	ErrGiftLotteryPrizeNotFound       = infraerrors.NotFound("GIFT_LOTTERY_PRIZE_NOT_FOUND", "抽奖奖项不存在")
	ErrGiftLotteryPrizeItemPoolEmpty  = infraerrors.Conflict("GIFT_LOTTERY_PRIZE_ITEM_POOL_EMPTY", "该奖项卡密/兑换码库存池余量不足，请先导入库存条目")
	ErrGiftLotteryDrawNotFound        = infraerrors.NotFound("GIFT_LOTTERY_DRAW_NOT_FOUND", "抽奖记录不存在")
	ErrGiftLotteryAudienceNotEligible = infraerrors.Forbidden("GIFT_LOTTERY_AUDIENCE_NOT_ELIGIBLE", "当前账号不符合本场抽奖活动的参与人群条件")
	ErrGiftLotteryRestockEnded        = infraerrors.Conflict("GIFT_LOTTERY_RESTOCK_ENDED", "已结束的抽奖活动不支持追加库存")
	ErrGiftLotteryAlreadyEnrolled     = infraerrors.Conflict("GIFT_LOTTERY_ALREADY_ENROLLED", "你已报名参与本场抽奖，请等待开奖时间统一开奖")
	ErrGiftLotteryNotScheduled        = infraerrors.BadRequest("GIFT_LOTTERY_NOT_SCHEDULED", "该抽奖不是定时开奖模式")
	ErrGiftLotteryAlreadySettled      = infraerrors.Conflict("GIFT_LOTTERY_ALREADY_SETTLED", "本场定时抽奖已完成开奖")
	ErrGiftLotteryUseEnroll           = infraerrors.BadRequest("GIFT_LOTTERY_USE_ENROLL", "本场为定时开奖活动，请先点击报名参与并等待到点统一开奖")
)

// GiftLotteryPrizeConfig stores type-specific configuration for a lottery prize.
type GiftLotteryPrizeConfig struct {
	RedeemMode      string  `json:"redeem_mode,omitempty"`       // auto_generate | pool
	RedeemType      string  `json:"redeem_type,omitempty"`       // balance | subscription | concurrency | invitation
	RedeemValue     float64 `json:"redeem_value,omitempty"`      // balance USD or concurrency delta
	GroupID         *int64  `json:"group_id,omitempty"`          // subscription group ID
	GroupName       string  `json:"group_name,omitempty"`        // optional display name
	ValidityDays    int     `json:"validity_days,omitempty"`     // subscription validity days
	CodeCount       int     `json:"code_count,omitempty"`        // number of codes issued per win (>=1)
	CodeExpiresDays int     `json:"code_expires_days,omitempty"` // generated redeem code expiry days (0=never)
	ItemsPerWin     int     `json:"items_per_win,omitempty"`     // items issued per win from item pool (>=1)
	Instructions    string  `json:"instructions,omitempty"`      // manual fulfillment instructions
}

// GiftLotteryDeliveredItem represents one delivered code/account/CDKey item from the prize pool.
type GiftLotteryDeliveredItem struct {
	ItemID  int64  `json:"item_id,omitempty"`
	Label   string `json:"label,omitempty"`
	Payload string `json:"payload"`
}

// GiftLotteryFulfillmentPayload stores the concrete reward artifacts issued to the winner.
type GiftLotteryFulfillmentPayload struct {
	LotID            *int64                     `json:"lot_id,omitempty"`
	AmountUSD        float64                    `json:"amount_usd,omitempty"`
	ValidityDays     int                        `json:"validity_days,omitempty"`
	Codes            []string                   `json:"codes,omitempty"`
	RedeemType       string                     `json:"redeem_type,omitempty"`
	RedeemValue      float64                    `json:"redeem_value,omitempty"`
	AutoGenerated    bool                       `json:"auto_generated,omitempty"`
	Items            []GiftLotteryDeliveredItem `json:"items,omitempty"`
	GroupID          *int64                     `json:"group_id,omitempty"`
	GroupName        string                     `json:"group_name,omitempty"`
	ExpiresAt        *time.Time                 `json:"expires_at,omitempty"`
	Instructions     string                     `json:"instructions,omitempty"`
	DeliveredPayload string                     `json:"delivered_payload,omitempty"`
}

// GiftLotteryPrize is the admin-facing prize model (includes exact initial & remaining stock).
type GiftLotteryPrize struct {
	ID                 int64                       `json:"id"`
	LotteryID          int64                       `json:"lottery_id"`
	Name               string                      `json:"name"`
	PrizeType          string                      `json:"prize_type"`
	AmountUSD          float64                     `json:"amount_usd"`
	InitialStock       int                         `json:"initial_stock"`
	RemainingStock     int                         `json:"remaining_stock"`
	AvailablePoolItems int                         `json:"available_pool_items"`
	InitialProbability float64                     `json:"initial_probability"`
	SortOrder          int                         `json:"sort_order"`
	PrizeConfig        GiftLotteryPrizeConfig      `json:"prize_config"`
	InitialItems       []GiftLotteryPrizeItemInput `json:"-"`
}

// NormalizePrizeType normalizes prize_type and nested config defaults (preserving backward compatibility).
func (p *GiftLotteryPrize) Normalize() {
	p.Name = strings.TrimSpace(p.Name)
	pt := strings.TrimSpace(p.PrizeType)
	if pt == "" {
		if p.AmountUSD > 0 {
			pt = GiftLotteryPrizeTypeGiftWallet
		} else {
			pt = GiftLotteryPrizeTypeNone
		}
	}
	p.PrizeType = pt
	p.PrizeConfig.RedeemMode = strings.TrimSpace(p.PrizeConfig.RedeemMode)
	p.PrizeConfig.RedeemType = strings.TrimSpace(p.PrizeConfig.RedeemType)
	p.PrizeConfig.GroupName = strings.TrimSpace(p.PrizeConfig.GroupName)
	p.PrizeConfig.Instructions = strings.TrimSpace(p.PrizeConfig.Instructions)

	switch p.PrizeType {
	case GiftLotteryPrizeTypeNone:
		p.AmountUSD = 0
		p.PrizeConfig = GiftLotteryPrizeConfig{}
	case GiftLotteryPrizeTypeGiftWallet, GiftLotteryPrizeTypeMainBalance:
		p.AmountUSD = QuantizeUsageBillingAmount(p.AmountUSD)
	case GiftLotteryPrizeTypeRedeemCode:
		if p.PrizeConfig.RedeemMode == "" {
			p.PrizeConfig.RedeemMode = GiftLotteryRedeemModeAutoGenerate
		}
		if p.PrizeConfig.RedeemMode == GiftLotteryRedeemModeAutoGenerate {
			if p.PrizeConfig.RedeemType == "" {
				p.PrizeConfig.RedeemType = RedeemTypeBalance
			}
			if p.PrizeConfig.CodeCount <= 0 {
				p.PrizeConfig.CodeCount = 1
			}
			if p.PrizeConfig.RedeemType == RedeemTypeSubscription && p.PrizeConfig.ValidityDays <= 0 {
				p.PrizeConfig.ValidityDays = 30
			}
			if p.PrizeConfig.RedeemType == RedeemTypeBalance {
				p.PrizeConfig.RedeemValue = QuantizeUsageBillingAmount(p.PrizeConfig.RedeemValue)
				p.AmountUSD = QuantizeUsageBillingAmount(p.PrizeConfig.RedeemValue * float64(p.PrizeConfig.CodeCount))
			} else {
				p.AmountUSD = 0
			}
		} else {
			if p.PrizeConfig.ItemsPerWin <= 0 {
				p.PrizeConfig.ItemsPerWin = 1
			}
			p.AmountUSD = 0
		}
	case GiftLotteryPrizeTypeExternalPool:
		if p.PrizeConfig.ItemsPerWin <= 0 {
			p.PrizeConfig.ItemsPerWin = 1
		}
		p.AmountUSD = 0
	case GiftLotteryPrizeTypeSubscription:
		if p.PrizeConfig.ValidityDays <= 0 {
			p.PrizeConfig.ValidityDays = 30
		}
		p.AmountUSD = 0
	case GiftLotteryPrizeTypeManual:
		p.AmountUSD = 0
	}
}

func (p GiftLotteryPrize) IsWinning() bool {
	pt := strings.TrimSpace(p.PrizeType)
	if pt == "" {
		return p.AmountUSD > 0
	}
	return pt != GiftLotteryPrizeTypeNone
}

func (p GiftLotteryPrize) UsesGiftWallet() bool {
	pt := strings.TrimSpace(p.PrizeType)
	if pt == "" {
		return p.AmountUSD > 0
	}
	return pt == GiftLotteryPrizeTypeGiftWallet && p.AmountUSD > 0
}

func (p GiftLotteryPrize) UsesItemPool() bool {
	return p.PrizeType == GiftLotteryPrizeTypeExternalPool ||
		(p.PrizeType == GiftLotteryPrizeTypeRedeemCode && p.PrizeConfig.RedeemMode == GiftLotteryRedeemModePool)
}

func (p GiftLotteryPrize) ItemsNeededPerWin() int {
	if !p.UsesItemPool() {
		return 0
	}
	if p.PrizeConfig.ItemsPerWin > 0 {
		return p.PrizeConfig.ItemsPerWin
	}
	return 1
}

// BudgetCostUSD returns the monetary USD cost tracked against total_budget_usd.
func (p GiftLotteryPrize) BudgetCostUSD() float64 {
	switch p.PrizeType {
	case "", GiftLotteryPrizeTypeGiftWallet, GiftLotteryPrizeTypeMainBalance:
		if p.AmountUSD > 0 {
			return p.AmountUSD
		}
	case GiftLotteryPrizeTypeRedeemCode:
		if p.PrizeConfig.RedeemMode == GiftLotteryRedeemModeAutoGenerate &&
			p.PrizeConfig.RedeemType == RedeemTypeBalance &&
			p.PrizeConfig.RedeemValue > 0 {
			cnt := p.PrizeConfig.CodeCount
			if cnt <= 0 {
				cnt = 1
			}
			return QuantizeUsageBillingAmount(p.PrizeConfig.RedeemValue * float64(cnt))
		}
	}
	return 0
}

func (p GiftLotteryPrize) SummaryHint() string {
	switch p.PrizeType {
	case GiftLotteryPrizeTypeGiftWallet:
		return fmt.Sprintf("$%s 活动赠金", formatCompactMoney(p.AmountUSD))
	case GiftLotteryPrizeTypeMainBalance:
		return fmt.Sprintf("$%s 主余额", formatCompactMoney(p.AmountUSD))
	case GiftLotteryPrizeTypeRedeemCode:
		if p.PrizeConfig.RedeemMode == GiftLotteryRedeemModePool {
			n := p.ItemsNeededPerWin()
			if n > 1 {
				return fmt.Sprintf("兑换码 ×%d", n)
			}
			return "兑换码"
		}
		cnt := max(1, p.PrizeConfig.CodeCount)
		switch p.PrizeConfig.RedeemType {
		case RedeemTypeSubscription:
			return fmt.Sprintf("%d 天订阅兑换码 ×%d", max(1, p.PrizeConfig.ValidityDays), cnt)
		case RedeemTypeConcurrency:
			return fmt.Sprintf("+%d 并发兑换码 ×%d", int(p.PrizeConfig.RedeemValue), cnt)
		case RedeemTypeInvitation:
			return fmt.Sprintf("邀请码 ×%d", cnt)
		default:
			return fmt.Sprintf("$%s 余额兑换码 ×%d", formatCompactMoney(p.PrizeConfig.RedeemValue), cnt)
		}
	case GiftLotteryPrizeTypeExternalPool:
		n := p.ItemsNeededPerWin()
		if n > 1 {
			return fmt.Sprintf("账号/卡密 ×%d", n)
		}
		return "账号/卡密"
	case GiftLotteryPrizeTypeSubscription:
		if p.PrizeConfig.GroupName != "" {
			return fmt.Sprintf("%s · %d 天订阅", p.PrizeConfig.GroupName, max(1, p.PrizeConfig.ValidityDays))
		}
		return fmt.Sprintf("%d 天订阅套餐", max(1, p.PrizeConfig.ValidityDays))
	case GiftLotteryPrizeTypeManual:
		return "人工核销/实物"
	case GiftLotteryPrizeTypeNone:
		return "谢谢参与"
	default:
		if p.AmountUSD > 0 {
			return fmt.Sprintf("$%s", formatCompactMoney(p.AmountUSD))
		}
		return ""
	}
}

func formatCompactMoney(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	s = strings.TrimSuffix(s, ".00")
	return s
}

func (p GiftLotteryPrize) Validate() error {
	if strings.TrimSpace(p.Name) == "" || len(p.Name) > 120 {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.name"})
	}
	if p.InitialStock <= 0 {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.initial_stock"})
	}
	switch p.PrizeType {
	case GiftLotteryPrizeTypeNone:
		return nil
	case GiftLotteryPrizeTypeGiftWallet, GiftLotteryPrizeTypeMainBalance:
		if math.IsNaN(p.AmountUSD) || math.IsInf(p.AmountUSD, 0) || p.AmountUSD <= 0 {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.amount_usd"})
		}
		return nil
	case GiftLotteryPrizeTypeRedeemCode:
		switch p.PrizeConfig.RedeemMode {
		case GiftLotteryRedeemModeAutoGenerate:
			if p.PrizeConfig.CodeCount <= 0 || p.PrizeConfig.CodeCount > 50 {
				return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.code_count"})
			}
			if p.PrizeConfig.CodeExpiresDays < 0 || p.PrizeConfig.CodeExpiresDays > 3650 {
				return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.code_expires_days"})
			}
			switch p.PrizeConfig.RedeemType {
			case RedeemTypeBalance:
				if math.IsNaN(p.PrizeConfig.RedeemValue) || math.IsInf(p.PrizeConfig.RedeemValue, 0) || p.PrizeConfig.RedeemValue <= 0 {
					return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.redeem_value"})
				}
			case RedeemTypeConcurrency:
				if math.IsNaN(p.PrizeConfig.RedeemValue) || math.IsInf(p.PrizeConfig.RedeemValue, 0) || p.PrizeConfig.RedeemValue < 1 {
					return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.redeem_value"})
				}
			case RedeemTypeSubscription:
				if p.PrizeConfig.GroupID == nil || *p.PrizeConfig.GroupID <= 0 {
					return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.group_id"})
				}
				if p.PrizeConfig.ValidityDays <= 0 || p.PrizeConfig.ValidityDays > 3650 {
					return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.validity_days"})
				}
			case RedeemTypeInvitation:
				// invitation codes require no value
			default:
				return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.redeem_type"})
			}
			return nil
		case GiftLotteryRedeemModePool:
			if p.PrizeConfig.ItemsPerWin <= 0 || p.PrizeConfig.ItemsPerWin > 50 {
				return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.items_per_win"})
			}
			return nil
		default:
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.redeem_mode"})
		}
	case GiftLotteryPrizeTypeExternalPool:
		if p.PrizeConfig.ItemsPerWin <= 0 || p.PrizeConfig.ItemsPerWin > 50 {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.items_per_win"})
		}
		return nil
	case GiftLotteryPrizeTypeSubscription:
		if p.PrizeConfig.GroupID == nil || *p.PrizeConfig.GroupID <= 0 {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.group_id"})
		}
		if p.PrizeConfig.ValidityDays <= 0 || p.PrizeConfig.ValidityDays > 3650 {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.validity_days"})
		}
		return nil
	case GiftLotteryPrizeTypeManual:
		return nil
	default:
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes.prize_type"})
	}
}

// PublicLotteryPrize is the anti-snipe user-facing prize view (PRD §4):
// strictly exposes ONLY fixed initial probability and coarse "available"/"sold_out" status;
// exact remaining stock counts and dynamic surging tail probabilities are NEVER exposed.
type PublicLotteryPrize struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	PrizeType          string  `json:"prize_type"`
	AmountUSD          float64 `json:"amount_usd"`
	SummaryHint        string  `json:"summary_hint,omitempty"`
	InitialStock       int     `json:"initial_stock,omitempty"` // exposed in scheduled mode only (exact raffle prize counts)
	InitialProbability float64 `json:"initial_probability"`
	Availability       string  `json:"availability"` // available | sold_out
	SortOrder          int     `json:"sort_order"`
}

// PublicLotteryWinner is a masked winner announcement entry shown after a scheduled draw settles.
type PublicLotteryWinner struct {
	MaskedUser  string  `json:"masked_user"`
	PrizeName   string  `json:"prize_name"`
	PrizeType   string  `json:"prize_type"`
	AmountUSD   float64 `json:"amount_usd,omitempty"`
	SummaryHint string  `json:"summary_hint,omitempty"`
}

// GiftLotteryEntry represents one user's enrollment in a scheduled-draw lottery.
type GiftLotteryEntry struct {
	ID                 int64      `json:"id"`
	LotteryID          int64      `json:"lottery_id"`
	UserID             int64      `json:"user_id"`
	UserEmail          string     `json:"user_email,omitempty"`
	Status             string     `json:"status"` // enrolled | won | lost
	DrawID             *int64     `json:"draw_id,omitempty"`
	PrizeID            *int64     `json:"prize_id,omitempty"`
	PrizeName          string     `json:"prize_name,omitempty"`
	PrizeType          string     `json:"prize_type,omitempty"`
	CaptchaFingerprint string     `json:"-"`
	CreatedAt          time.Time  `json:"created_at"`
	SettledAt          *time.Time `json:"settled_at,omitempty"`
}

// GiftLotterySettleResult summarizes an atomic scheduled-draw batch settlement.
type GiftLotterySettleResult struct {
	LotteryID         int64                   `json:"lottery_id"`
	AlreadySettled    bool                    `json:"already_settled"`
	TotalEntries      int                     `json:"total_entries"`
	WinnerCount       int                     `json:"winner_count"`
	SettledAt         time.Time               `json:"settled_at"`
	AffectedUserIDs   []int64                 `json:"-"`
	SubscriptionPairs [][2]int64              `json:"-"`
	Draws             []GiftLotteryDrawRecord `json:"-"`
}

type GiftLotteryCampaign struct {
	ID                  int64              `json:"id"`
	CampaignKey         string             `json:"campaign_key"`
	Name                string             `json:"name"`
	Description         string             `json:"description"`
	LotteryMode         string             `json:"lottery_mode"`
	DrawMode            string             `json:"draw_mode"`
	Status              string             `json:"status"`
	StartsAt            time.Time          `json:"starts_at"`
	EndsAt              time.Time          `json:"ends_at"`
	SettledAt           *time.Time         `json:"settled_at,omitempty"`
	DrawLimitMode       string             `json:"draw_limit_mode"`
	MaxDrawsPerPeriod   int                `json:"max_draws_per_period"`
	PoolMode            string             `json:"pool_mode"`
	TaskType            string             `json:"task_type"`
	TaskThreshold       float64            `json:"task_threshold"`
	TaskGrantMode       string             `json:"task_grant_mode"`
	VisualStyle         string             `json:"visual_style"`
	AudienceFilter      string             `json:"audience_filter"`
	ChanceBufferHours   int                `json:"chance_buffer_hours"`
	ValidityDays        int                `json:"validity_days"`
	TotalBudgetUSD      *float64           `json:"total_budget_usd,omitempty"`
	GrantedTotalUSD     float64            `json:"granted_total_usd"`
	ReservedChances     int                `json:"reserved_chances"`
	TotalInitialStock   int                `json:"total_initial_stock"`
	TotalRemainingStock int                `json:"total_remaining_stock"`
	EntryCount          int                `json:"entry_count"`
	WinnerCount         int                `json:"winner_count"`
	PendingFulfillments int                `json:"pending_fulfillments"`
	Prizes              []GiftLotteryPrize `json:"prizes"`
	CreatedBy           *int64             `json:"created_by,omitempty"`
	UpdatedBy           *int64             `json:"updated_by,omitempty"`
	CreatedAt           time.Time          `json:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"`
}

type GiftLotteryPrizeItemInput struct {
	ItemLabel   string `json:"item_label"`
	ItemPayload string `json:"item_payload"`
}

type GiftLotteryPrizeInput struct {
	ID           int64                       `json:"id,omitempty"`
	Name         string                      `json:"name"`
	PrizeType    string                      `json:"prize_type,omitempty"`
	AmountUSD    float64                     `json:"amount_usd"`
	InitialStock int                         `json:"initial_stock"`
	SortOrder    int                         `json:"sort_order"`
	PrizeConfig  GiftLotteryPrizeConfig      `json:"prize_config,omitempty"`
	InitialItems []GiftLotteryPrizeItemInput `json:"initial_items,omitempty"`
	RawPoolLines string                      `json:"raw_pool_lines,omitempty"`
}

type GiftLotteryUpsertInput struct {
	CampaignKey       string                  `json:"campaign_key"`
	Name              string                  `json:"name"`
	Description       string                  `json:"description"`
	LotteryMode       string                  `json:"lottery_mode"`
	DrawMode          string                  `json:"draw_mode,omitempty"`
	Status            string                  `json:"status,omitempty"`
	StartsAt          time.Time               `json:"starts_at"`
	EndsAt            time.Time               `json:"ends_at"`
	DrawLimitMode     string                  `json:"draw_limit_mode"`
	MaxDrawsPerPeriod int                     `json:"max_draws_per_period"`
	PoolMode          string                  `json:"pool_mode"`
	TaskType          string                  `json:"task_type"`
	TaskThreshold     float64                 `json:"task_threshold"`
	TaskGrantMode     string                  `json:"task_grant_mode,omitempty"`
	VisualStyle       string                  `json:"visual_style,omitempty"`
	AudienceFilter    string                  `json:"audience_filter,omitempty"`
	ChanceBufferHours int                     `json:"chance_buffer_hours"`
	ValidityDays      int                     `json:"validity_days"`
	TotalBudgetUSD    *float64                `json:"total_budget_usd,omitempty"`
	Prizes            []GiftLotteryPrizeInput `json:"prizes"`
}

type GiftLotteryPrizeItem struct {
	ID                int64      `json:"id"`
	LotteryID         int64      `json:"lottery_id"`
	PrizeID           int64      `json:"prize_id"`
	ItemLabel         string     `json:"item_label"`
	ItemPayload       string     `json:"item_payload"`
	Status            string     `json:"status"`
	AssignedUserID    *int64     `json:"assigned_user_id,omitempty"`
	AssignedUserEmail string     `json:"assigned_user_email,omitempty"`
	DrawID            *int64     `json:"draw_id,omitempty"`
	AssignedAt        *time.Time `json:"assigned_at,omitempty"`
	CreatedBy         *int64     `json:"created_by,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type GiftLotteryImportItemsInput struct {
	Items     []GiftLotteryPrizeItemInput `json:"items,omitempty"`
	RawLines  string                      `json:"raw_lines,omitempty"`
	SyncStock bool                        `json:"sync_stock"`
}

type GiftLotteryImportItemsResult struct {
	ImportedCount int `json:"imported_count"`
	StockAdded    int `json:"stock_added"`
}

type GiftLotteryRestockInput struct {
	Delta int `json:"delta"`
}

type GiftLotteryFulfillDrawInput struct {
	Status           string `json:"status"` // delivered | cancelled
	Note             string `json:"note"`
	DeliveredPayload string `json:"delivered_payload"`
}

// ParsePrizePoolLines parses newline-delimited codes/accounts into structured items.
// Lines may optionally use "label | payload" or plain "payload".
func ParsePrizePoolLines(raw string) []GiftLotteryPrizeItemInput {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	out := make([]GiftLotteryPrizeItemInput, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if idx := strings.Index(trimmed, " | "); idx > 0 {
			lbl := strings.TrimSpace(trimmed[:idx])
			payload := strings.TrimSpace(trimmed[idx+3:])
			if payload != "" {
				out = append(out, GiftLotteryPrizeItemInput{ItemLabel: lbl, ItemPayload: payload})
				continue
			}
		}
		out = append(out, GiftLotteryPrizeItemInput{ItemPayload: trimmed})
	}
	return out
}

// UserLotteryView is the safe user-facing view of a lottery campaign (anti-snipe compliant).
type UserLotteryView struct {
	ID                     int64                  `json:"id"`
	CampaignKey            string                 `json:"campaign_key"`
	Name                   string                 `json:"name"`
	Description            string                 `json:"description"`
	LotteryMode            string                 `json:"lottery_mode"`
	DrawMode               string                 `json:"draw_mode"`
	Status                 string                 `json:"status"`
	StartsAt               time.Time              `json:"starts_at"`
	EndsAt                 time.Time              `json:"ends_at"`
	SettledAt              *time.Time             `json:"settled_at,omitempty"`
	DrawLimitMode          string                 `json:"draw_limit_mode"`
	MaxDrawsPerPeriod      int                    `json:"max_draws_per_period"`
	PoolMode               string                 `json:"pool_mode"`
	TaskType               string                 `json:"task_type"`
	TaskThreshold          float64                `json:"task_threshold"`
	TaskGrantMode          string                 `json:"task_grant_mode"`
	VisualStyle            string                 `json:"visual_style"`
	AudienceFilter         string                 `json:"audience_filter"`
	AudienceEligible       bool                   `json:"audience_eligible"`
	ChanceBufferHours      int                    `json:"chance_buffer_hours"`
	ValidityDays           int                    `json:"validity_days"`
	Prizes                 []PublicLotteryPrize   `json:"prizes"`
	DrawsUsedInPeriod      int                    `json:"draws_used_in_period"`
	DrawsRemainingInPeriod int                    `json:"draws_remaining_in_period"`
	AvailableChances       int                    `json:"available_chances"`
	ClaimedChancesTotal    int                    `json:"claimed_chances_total"`
	TaskCurrentValue       float64                `json:"task_current_value"`
	TaskEarnedChances      int                    `json:"task_earned_chances"`
	TaskNextThreshold      float64                `json:"task_next_threshold"`
	TaskQualified          bool                   `json:"task_qualified"`
	PoolHasStock           bool                   `json:"pool_has_stock"`
	CanClaimChance         bool                   `json:"can_claim_chance"`
	CanDraw                bool                   `json:"can_draw"`
	EntryCount             int                    `json:"entry_count"`
	WinnerCount            int                    `json:"winner_count"`
	UserEnrolled           bool                   `json:"user_enrolled"`
	UserEntry              *GiftLotteryEntry      `json:"user_entry,omitempty"`
	UserDrawRecord         *GiftLotteryDrawRecord `json:"user_draw_record,omitempty"`
	CanEnroll              bool                   `json:"can_enroll"`
	Winners                []PublicLotteryWinner  `json:"winners,omitempty"`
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
	ID                 int64                         `json:"id"`
	LotteryID          int64                         `json:"lottery_id"`
	LotteryName        string                        `json:"lottery_name,omitempty"`
	UserID             int64                         `json:"user_id"`
	UserEmail          string                        `json:"user_email,omitempty"`
	PeriodDate         string                        `json:"period_date"`
	PoolDate           string                        `json:"pool_date"`
	PrizeID            int64                         `json:"prize_id"`
	PrizeName          string                        `json:"prize_name"`
	PrizeType          string                        `json:"prize_type"`
	AmountUSD          float64                       `json:"amount_usd"`
	Won                bool                          `json:"won"`
	LotID              *int64                        `json:"lot_id,omitempty"`
	ChanceID           *int64                        `json:"chance_id,omitempty"`
	FulfillmentStatus  string                        `json:"fulfillment_status"`
	FulfillmentPayload GiftLotteryFulfillmentPayload `json:"fulfillment_payload"`
	FulfilledBy        *int64                        `json:"fulfilled_by,omitempty"`
	FulfilledAt        *time.Time                    `json:"fulfilled_at,omitempty"`
	FulfillmentNote    string                        `json:"fulfillment_note,omitempty"`
	IdempotencyKey     string                        `json:"idempotency_key"`
	Replayed           bool                          `json:"replayed"`
	CreatedAt          time.Time                     `json:"created_at"`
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

func (c GiftLotteryCampaign) HasGiftWalletPrizes() bool {
	for _, p := range c.Prizes {
		if p.UsesGiftWallet() {
			return true
		}
	}
	return false
}

// ComputeTaskEarnedChances calculates how many total draw chances a user has unlocked
// from their current task progress, enforcing step-wise vs once semantics cleanly.
func (c GiftLotteryCampaign) ComputeTaskEarnedChances(progress float64) int {
	if c.LotteryMode != GiftLotteryModeTaskThreshold || c.TaskThreshold <= 0 || progress <= 0 {
		return 0
	}
	if c.TaskGrantMode == GiftLotteryTaskGrantOnce {
		if progress+1e-9 >= c.TaskThreshold {
			return c.MaxDrawsPerPeriod
		}
		return 0
	}
	steps := int(math.Floor((progress + 1e-9) / c.TaskThreshold))
	if steps < 0 {
		return 0
	}
	if steps > c.MaxDrawsPerPeriod {
		return c.MaxDrawsPerPeriod
	}
	return steps
}

// NextTaskThreshold returns the cumulative task progress required to claim the next chance.
func (c GiftLotteryCampaign) NextTaskThreshold(claimedTotal int) float64 {
	if c.LotteryMode != GiftLotteryModeTaskThreshold || c.TaskThreshold <= 0 {
		return 0
	}
	if c.TaskGrantMode == GiftLotteryTaskGrantOnce {
		return c.TaskThreshold
	}
	nextIdx := claimedTotal + 1
	if nextIdx > c.MaxDrawsPerPeriod {
		nextIdx = c.MaxDrawsPerPeriod
	}
	return QuantizeUsageBillingAmount(float64(nextIdx) * c.TaskThreshold)
}

// IsUserEligibleForAudience checks campaign audience targeting against user attributes.
func (c GiftLotteryCampaign) IsUserEligibleForAudience(user *User, hasRecharged bool) bool {
	if user == nil {
		return false
	}
	switch c.AudienceFilter {
	case "", GiftLotteryAudienceAll:
		return true
	case GiftLotteryAudiencePaidUsers:
		return hasRecharged
	case GiftLotteryAudienceNewUsers:
		return !user.CreatedAt.Before(c.StartsAt)
	default:
		return true
	}
}

// BuildPublicLotteryPrizes strips all exact inventory numbers and returns fixed initial probabilities
// alongside binary "available" / "sold_out" availability to prevent tail-end sniping (PRD §4).
func BuildPublicLotteryPrizes(prizes []GiftLotteryPrize) []PublicLotteryPrize {
	return BuildPublicLotteryPrizesForMode(prizes, GiftLotteryDrawModeInstant)
}

// BuildPublicLotteryPrizesForMode builds user-facing prizes respecting draw_mode:
//   - instant: strips exact stock counts (anti-snipe) and shows initial probabilities + available/sold_out.
//   - scheduled: omits non-winning filler rows and exposes exact raffle prize quantities (InitialStock).
func BuildPublicLotteryPrizesForMode(prizes []GiftLotteryPrize, drawMode string) []PublicLotteryPrize {
	isScheduled := drawMode == GiftLotteryDrawModeScheduled
	totalInit := 0
	for _, p := range prizes {
		if isScheduled && !p.IsWinning() {
			continue
		}
		if p.InitialStock > 0 {
			totalInit += p.InitialStock
		}
	}
	out := make([]PublicLotteryPrize, 0, len(prizes))
	for _, p := range prizes {
		norm := p
		norm.Normalize()
		if isScheduled && !norm.IsWinning() {
			continue
		}
		prob := 0.0
		if totalInit > 0 && p.InitialStock > 0 {
			prob = float64(p.InitialStock) / float64(totalInit)
		}
		avail := GiftLotteryAvailabilitySoldOut
		if p.RemainingStock > 0 && (!norm.UsesItemPool() || p.AvailablePoolItems >= norm.ItemsNeededPerWin()) {
			avail = GiftLotteryAvailabilityAvailable
		}
		pub := PublicLotteryPrize{
			ID:                 p.ID,
			Name:               norm.Name,
			PrizeType:          norm.PrizeType,
			AmountUSD:          norm.AmountUSD,
			SummaryHint:        norm.SummaryHint(),
			InitialProbability: prob,
			Availability:       avail,
			SortOrder:          p.SortOrder,
		}
		if isScheduled {
			pub.InitialStock = p.InitialStock
		}
		out = append(out, pub)
	}
	return out
}

// ShuffleLotterySlice performs an unbiased Fisher-Yates shuffle using crypto/rand (or injected randInt).
func ShuffleLotterySlice[T any](items []T, randInt func(n int64) (int64, error)) error {
	if len(items) <= 1 {
		return nil
	}
	if randInt == nil {
		randInt = cryptoRandInt64
	}
	for i := len(items) - 1; i > 0; i-- {
		j, err := randInt(int64(i + 1))
		if err != nil {
			return err
		}
		if j < 0 {
			j = 0
		}
		if j > int64(i) {
			j = int64(i)
		}
		items[i], items[int(j)] = items[int(j)], items[i]
	}
	return nil
}

// MaskEmailForPublicWinner masks a user's email for transparent public winner announcements.
func MaskEmailForPublicWinner(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return "User"
	}
	parts := strings.SplitN(email, "@", 2)
	local := []rune(parts[0])
	var maskedLocal string
	switch {
	case len(local) <= 1:
		maskedLocal = string(local) + "***"
	case len(local) == 2:
		maskedLocal = string(local[:1]) + "***"
	case len(local) <= 4:
		maskedLocal = string(local[:2]) + "***"
	default:
		maskedLocal = string(local[:2]) + "***" + string(local[len(local)-1:])
	}
	if len(parts) == 2 && parts[1] != "" {
		return maskedLocal + "@" + parts[1]
	}
	return maskedLocal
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
	if strings.TrimSpace(c.DrawMode) == "" {
		c.DrawMode = GiftLotteryDrawModeInstant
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
	if strings.TrimSpace(c.TaskGrantMode) == "" {
		c.TaskGrantMode = GiftLotteryTaskGrantStep
	}
	if strings.TrimSpace(c.VisualStyle) == "" {
		c.VisualStyle = GiftLotteryVisualWheel
	}
	if strings.TrimSpace(c.AudienceFilter) == "" {
		c.AudienceFilter = GiftLotteryAudienceAll
	}
	if c.DrawMode == GiftLotteryDrawModeScheduled {
		// Scheduled batch draw: 1 fair ticket per user, shared whole-campaign prize pool, settled at ends_at.
		c.DrawLimitMode = GiftLotteryDrawLimitCampaignTotal
		c.PoolMode = GiftLotteryPoolModeCampaignTotal
		c.MaxDrawsPerPeriod = 1
		c.ChanceBufferHours = 0
		if c.VisualStyle == GiftLotteryVisualWheel {
			c.VisualStyle = GiftLotteryVisualCards
		}
	}
	if c.LotteryMode == GiftLotteryModeTaskThreshold {
		// Task-threshold lotteries use whole-campaign shared pool with reserved promised chances (PRD §4).
		c.PoolMode = GiftLotteryPoolModeCampaignTotal
		c.DrawLimitMode = GiftLotteryDrawLimitCampaignTotal
		if c.DrawMode == GiftLotteryDrawModeScheduled {
			c.TaskGrantMode = GiftLotteryTaskGrantOnce
		}
	} else {
		c.TaskType = ""
		c.TaskThreshold = 0
		c.TaskGrantMode = GiftLotteryTaskGrantStep
	}
	if c.TotalBudgetUSD != nil && *c.TotalBudgetUSD <= 0 {
		c.TotalBudgetUSD = nil
	}
	for i := range c.Prizes {
		c.Prizes[i].Normalize()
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
	if c.DrawMode != GiftLotteryDrawModeInstant && c.DrawMode != GiftLotteryDrawModeScheduled {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "draw_mode"})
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
	if c.TaskGrantMode != GiftLotteryTaskGrantStep && c.TaskGrantMode != GiftLotteryTaskGrantOnce {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "task_grant_mode"})
	}
	if c.VisualStyle != GiftLotteryVisualWheel && c.VisualStyle != GiftLotteryVisualCards && c.VisualStyle != GiftLotteryVisualTable {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "visual_style"})
	}
	if c.AudienceFilter != GiftLotteryAudienceAll && c.AudienceFilter != GiftLotteryAudiencePaidUsers && c.AudienceFilter != GiftLotteryAudienceNewUsers {
		return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "audience_filter"})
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
		minPositiveCost := math.Inf(1)
		winningPrizes := 0
		for _, p := range c.Prizes {
			if err := p.Validate(); err != nil {
				return err
			}
			if p.IsWinning() {
				winningPrizes++
			}
			if cost := p.BudgetCostUSD(); cost > 0 && cost < minPositiveCost {
				minPositiveCost = cost
			}
		}
		if c.DrawMode == GiftLotteryDrawModeScheduled && winningPrizes == 0 {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prizes"})
		}
		// Prevent misconfiguration where total_budget_usd cannot even cover the smallest monetary prize.
		if c.TotalBudgetUSD != nil && !math.IsInf(minPositiveCost, 1) && *c.TotalBudgetUSD < minPositiveCost {
			return ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "total_budget_usd"})
		}
	}
	return nil
}
