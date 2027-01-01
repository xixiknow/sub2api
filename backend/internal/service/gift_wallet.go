package service

import (
	"context"
	"math"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	SettingKeyGiftWalletConfig = "gift_wallet_config"

	GiftSourceRegister    = "register"
	GiftSourceInvite      = "invite"
	GiftSourceLottery     = "lottery"
	GiftSourceAdminManual = "admin_manual"

	GiftLotStatusActive    = "active"
	GiftLotStatusExhausted = "exhausted"
	GiftLotStatusExpired   = "expired"
	GiftLotStatusReversed  = "reversed"

	GiftLedgerEntryGrant   = "grant"
	GiftLedgerEntryConsume = "consume"
	GiftLedgerEntryRefund  = "refund"
	GiftLedgerEntryReverse = "reverse"
	GiftLedgerEntryExpire  = "expire"
	GiftLedgerEntryExtend  = "extend"

	DefaultGiftWalletMaxOverdraftUSD = 2.0
	DefaultGiftWalletMultiplier      = 1.0
	DefaultGiftWalletValidityDays    = 30
)

var (
	ErrGiftWalletDisabled               = infraerrors.Forbidden("GIFT_WALLET_DISABLED", "gift wallet is disabled")
	ErrGiftWalletInvalidConfig          = infraerrors.BadRequest("GIFT_WALLET_INVALID_CONFIG", "invalid gift wallet configuration")
	ErrGiftWalletInvalidGroup           = infraerrors.BadRequest("GIFT_WALLET_INVALID_GROUP", "gift wallet only allows active standard single-platform groups (composite and subscription groups are not allowed)")
	ErrGiftWalletGrantDisabled          = infraerrors.Forbidden("GIFT_WALLET_GRANT_DISABLED", "gift wallet grants are currently disabled")
	ErrGiftWalletReasonRequired         = infraerrors.BadRequest("GIFT_WALLET_REASON_REQUIRED", "reason is required for gift wallet manual operations")
	ErrGiftWalletLotNotFound            = infraerrors.NotFound("GIFT_WALLET_LOT_NOT_FOUND", "gift wallet lot not found")
	ErrGiftWalletInsufficientLotBalance = infraerrors.BadRequest("GIFT_WALLET_INSUFFICIENT_LOT_BALANCE", "gift wallet lot has insufficient remaining balance")

	// Three explicit gateway rejection errors when user has available gift balance
	ErrGiftWalletOverdraftLimitExceeded = infraerrors.New(
		http.StatusForbidden,
		"GIFT_WALLET_RECHARGE_OVERDRAFT_LIMIT",
		"充值钱包欠费已超过 $2.00，当前暂停使用活动赠金，请先充值补平欠费后再继续调用 (Recharge wallet overdraft exceeds $2.00; please top up to clear arrears before using gift balance)",
	)
	ErrGiftWalletGroupNotEligible = infraerrors.New(
		http.StatusForbidden,
		"GIFT_WALLET_GROUP_NOT_ELIGIBLE",
		"当前分组不支持活动赠金抵扣，且充值余额不足，请将 API Key 切换至支持赠金的分组或充值后使用 (Current group does not support gift balance and recharge balance is insufficient; please switch your API key to a gift-eligible group or top up)",
	)
	ErrGiftWalletResidualInsufficient = infraerrors.New(
		http.StatusForbidden,
		"GIFT_WALLET_RESIDUAL_INSUFFICIENT",
		"剩余活动赠金不足以单独覆盖本次预估费用，充值后可自动与充值余额混合抵扣用完剩余赠金 (Remaining gift balance cannot cover this request alone; top up your recharge wallet to automatically mix and use up the remaining gift balance)",
	)
)

// GiftWalletConfig stores real-time gift wallet policy (persisted as JSON in settings).
type GiftWalletConfig struct {
	Enabled             bool               `json:"enabled"`
	GrantEnabled        bool               `json:"grant_enabled"`
	ConsumeEnabled      bool               `json:"consume_enabled"`
	DefaultMultiplier   float64            `json:"default_multiplier"`
	PlatformMultipliers map[string]float64 `json:"platform_multipliers"`
	GroupMultipliers    map[int64]float64  `json:"group_multipliers"`
	AllowedGroupIDs     []int64            `json:"allowed_group_ids"`
	DefaultValidityDays int                `json:"default_validity_days"`
	MaxOverdraftUSD     float64            `json:"max_overdraft_usd"`
}

func DefaultGiftWalletConfig() GiftWalletConfig {
	return GiftWalletConfig{
		Enabled:             false,
		GrantEnabled:        true,
		ConsumeEnabled:      true,
		DefaultMultiplier:   DefaultGiftWalletMultiplier,
		PlatformMultipliers: map[string]float64{},
		GroupMultipliers:    map[int64]float64{},
		AllowedGroupIDs:     []int64{},
		DefaultValidityDays: DefaultGiftWalletValidityDays,
		MaxOverdraftUSD:     DefaultGiftWalletMaxOverdraftUSD,
	}
}

func (c GiftWalletConfig) Normalized() GiftWalletConfig {
	out := c
	if out.PlatformMultipliers == nil {
		out.PlatformMultipliers = map[string]float64{}
	} else {
		cleaned := make(map[string]float64, len(out.PlatformMultipliers))
		for k, v := range out.PlatformMultipliers {
			pk := strings.ToLower(strings.TrimSpace(k))
			if pk != "" && pk != PlatformComposite && v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
				cleaned[pk] = v
			}
		}
		out.PlatformMultipliers = cleaned
	}
	if out.GroupMultipliers == nil {
		out.GroupMultipliers = map[int64]float64{}
	} else {
		cleaned := make(map[int64]float64, len(out.GroupMultipliers))
		for k, v := range out.GroupMultipliers {
			if k > 0 && v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
				cleaned[k] = v
			}
		}
		out.GroupMultipliers = cleaned
	}
	if len(out.AllowedGroupIDs) > 0 {
		seen := make(map[int64]struct{}, len(out.AllowedGroupIDs))
		ids := make([]int64, 0, len(out.AllowedGroupIDs))
		for _, id := range out.AllowedGroupIDs {
			if id <= 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		out.AllowedGroupIDs = ids
	} else {
		out.AllowedGroupIDs = []int64{}
	}
	if out.MaxOverdraftUSD < 0 || math.IsNaN(out.MaxOverdraftUSD) || math.IsInf(out.MaxOverdraftUSD, 0) {
		out.MaxOverdraftUSD = DefaultGiftWalletMaxOverdraftUSD
	}
	if out.DefaultValidityDays < 0 {
		out.DefaultValidityDays = 0
	}
	if math.IsNaN(out.DefaultMultiplier) || math.IsInf(out.DefaultMultiplier, 0) || out.DefaultMultiplier < 0 {
		out.DefaultMultiplier = 0
	}
	return out
}

// ResolveMultiplier returns the first positive configured multiplier in priority order:
// group -> platform -> wallet default (non-compounding).
func (c GiftWalletConfig) ResolveMultiplier(groupID int64, platform string) float64 {
	if groupID > 0 && c.GroupMultipliers != nil {
		if m := c.GroupMultipliers[groupID]; m > 0 {
			return m
		}
	}
	pk := strings.ToLower(strings.TrimSpace(platform))
	if pk != "" && c.PlatformMultipliers != nil {
		if m := c.PlatformMultipliers[pk]; m > 0 {
			return m
		}
	}
	if c.DefaultMultiplier > 0 {
		return c.DefaultMultiplier
	}
	return 0
}

// IsGroupEligible checks real-time eligibility for a concrete billing group.
func (c GiftWalletConfig) IsGroupEligible(group *Group) (bool, float64) {
	if !c.Enabled || !c.ConsumeEnabled || group == nil {
		return false, 0
	}
	if group.Status != "" && group.Status != StatusActive {
		return false, 0
	}
	if group.IsSubscriptionType() || strings.EqualFold(strings.TrimSpace(group.Platform), PlatformComposite) {
		return false, 0
	}
	if !slices.Contains(c.AllowedGroupIDs, group.ID) {
		return false, 0
	}
	m := c.ResolveMultiplier(group.ID, group.Platform)
	if m <= 0 {
		return false, 0
	}
	return true, m
}

// GiftWalletLot represents one granted batch of gift credits.
type GiftWalletLot struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	UserEmail       string     `json:"user_email,omitempty"`
	SourceType      string     `json:"source_type"`
	CampaignID      *int64     `json:"campaign_id,omitempty"`
	SourceRefID     *string    `json:"source_ref_id,omitempty"`
	InitialAmount   float64    `json:"initial_amount"`
	RemainingAmount float64    `json:"remaining_amount"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	ExpiredAmount   float64    `json:"expired_amount"`
	ReversedAmount  float64    `json:"reversed_amount"`
	Status          string     `json:"status"`
	Reason          *string    `json:"reason,omitempty"`
	OperatorID      *int64     `json:"operator_id,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// GiftWalletLedgerEntry is one auditable movement against a lot.
type GiftWalletLedgerEntry struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"user_id"`
	UserEmail       string    `json:"user_email,omitempty"`
	LotID           int64     `json:"lot_id"`
	EntryType       string    `json:"entry_type"`
	Amount          float64   `json:"amount"`
	BalanceAfterLot float64   `json:"balance_after_lot"`
	RequestID       *string   `json:"request_id,omitempty"`
	APIKeyID        *int64    `json:"api_key_id,omitempty"`
	UsageLogID      *int64    `json:"usage_log_id,omitempty"`
	GiftMultiplier  *float64  `json:"gift_multiplier,omitempty"`
	GiftOffsetCost  *float64  `json:"gift_offset_cost,omitempty"`
	SourceType      string    `json:"source_type"`
	CampaignID      *int64    `json:"campaign_id,omitempty"`
	Reason          *string   `json:"reason,omitempty"`
	OperatorID      *int64    `json:"operator_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// GiftLotAllocation records how much one lot contributed to a single usage request.
type GiftLotAllocation struct {
	LotID          int64   `json:"lot_id"`
	SourceType     string  `json:"source_type"`
	CampaignID     *int64  `json:"campaign_id,omitempty"`
	GiftDeducted   float64 `json:"gift_deducted"`
	GiftOffsetCost float64 `json:"gift_offset_cost"`
}

// GiftWalletSummary summarizes a user's gift wallet state.
type GiftWalletSummary struct {
	Enabled          bool                    `json:"enabled"`
	ConsumeEnabled   bool                    `json:"consume_enabled"`
	AvailableBalance float64                 `json:"available_balance"`
	PendingBalance   float64                 `json:"pending_balance"`
	ActiveLotCount   int                     `json:"active_lot_count"`
	ExpiringSoon     float64                 `json:"expiring_soon"`
	TotalGranted     float64                 `json:"total_granted"`
	TotalConsumed    float64                 `json:"total_consumed"`
	TotalExpired     float64                 `json:"total_expired"`
	TotalReversed    float64                 `json:"total_reversed"`
	EligibleGroups   []GiftEligibleGroupInfo `json:"eligible_groups"`
}

// GiftEligibleGroupInfo describes one eligible group visible to a user.
type GiftEligibleGroupInfo struct {
	GroupID        int64   `json:"group_id"`
	GroupName      string  `json:"group_name"`
	Platform       string  `json:"platform"`
	GiftMultiplier float64 `json:"gift_multiplier"`
}

// GiftWalletHoldersSummary reports current active holders for admin safety warnings.
type GiftWalletHoldersSummary struct {
	ActiveUserCount int64   `json:"active_user_count"`
	ActiveLotCount  int64   `json:"active_lot_count"`
	TotalAvailable  float64 `json:"total_available"`
}

// GiftBillingSnapshot locks real-time gift wallet eligibility and multiplier at request start
// so streaming requests are settled against the policy active when the request started.
type GiftBillingSnapshot struct {
	Eligible            bool
	GroupID             int64
	Platform            string
	GiftMultiplier      float64 // absolute multiplier against raw official cost (TotalCost)
	GroupRateMultiplier float64 // group normal billing rate multiplier (used to convert gift cover into group-rate USD)
	LockedAt            time.Time
	MaxOverdraft        float64
}

type giftBillingSnapshotCtxKey struct{}

func WithGiftBillingSnapshot(ctx context.Context, snap *GiftBillingSnapshot) context.Context {
	if snap == nil {
		return ctx
	}
	return context.WithValue(ctx, giftBillingSnapshotCtxKey{}, snap)
}

func GiftBillingSnapshotFromContext(ctx context.Context) *GiftBillingSnapshot {
	if ctx == nil {
		return nil
	}
	snap, _ := ctx.Value(giftBillingSnapshotCtxKey{}).(*GiftBillingSnapshot)
	return snap
}

// GiftSplitInput holds all inputs for computing an exact 8-decimal dual-wallet split.
type GiftSplitInput struct {
	GiftBaseCost        float64 // raw official cost (TotalCost); falls back to StandardPayableCost when <= 0
	StandardPayableCost float64 // group standard payable cost (no user exclusive discount)
	UserPayableCost     float64 // normal user payable cost (may include user exclusive discount)
	AvailableGift       float64 // sum of remaining_amount across active non-expired lots
	GiftMultiplier      float64 // positive real-time absolute gift multiplier against GiftBaseCost
}

// GiftSplitOutcome is the exact 8-decimal split output.
type GiftSplitOutcome struct {
	GiftDeducted    decimal.Decimal // amount deducted from gift wallet lots (<= AvailableGift)
	GiftOffsetCost  decimal.Decimal // standard payable cost offset by gift (used for upstream subsidy apportionment)
	BalanceDeducted decimal.Decimal // amount to deduct from recharge wallet
	FinalActualCost decimal.Decimal // total real wallet deduction: GiftDeducted + BalanceDeducted
}

// ceilDecimalScale rounds d upward (toward +Inf) to scale decimal places.
func ceilDecimalScale(d decimal.Decimal, scale int32) decimal.Decimal {
	trunc := d.Truncate(scale)
	if d.GreaterThan(trunc) {
		return trunc.Add(decimal.New(1, -scale))
	}
	return trunc
}

// ComputeGiftWalletSplit computes exact 8-decimal gift + recharge wallet deductions.
//
// GiftMultiplier is an absolute multiplier against raw official cost (GiftBaseCost / TotalCost),
// independent of Group.RateMultiplier (not compounded on StandardPayableCost):
//   - Full gift cost needed to cover 100% of the request: ceil_8(GiftBaseCost * GiftMultiplier)
//   - When AvailableGift >= fullGiftNeeded: pure gift covers 100% of StandardPayableCost
//   - When 0 < AvailableGift < fullGiftNeeded: gift covers fraction (AvailableGift / (GiftBaseCost * GiftMultiplier))
//     of StandardPayableCost, and recharge covers the remaining fraction at UserPayableCost rate.
//
// Invariants guaranteed:
//   - GiftDeducted >= 0 and GiftDeducted <= AvailableGift (never negative, never over-deducts)
//   - GiftOffsetCost <= StandardPayableCost
//   - Gift deduction NEVER stacks user exclusive discounts (uses StandardPayableCost)
//   - For mixed payment when UserPayableCost != StandardPayableCost, the uncovered fraction
//     (1 - GiftOffsetCost / StandardPayableCost) is charged at UserPayableCost rate.
//   - FinalActualCost == GiftDeducted + BalanceDeducted (total real wallet deduction, exact to 8 decimals)
func ComputeGiftWalletSplit(in GiftSplitInput) GiftSplitOutcome {
	stdPayable := decimal.NewFromFloat(in.StandardPayableCost).Round(UsageBillingMonetaryScale)
	userPayable := decimal.NewFromFloat(in.UserPayableCost).Round(UsageBillingMonetaryScale)
	if stdPayable.LessThanOrEqual(decimal.Zero) {
		if userPayable.GreaterThan(decimal.Zero) {
			return GiftSplitOutcome{
				BalanceDeducted: userPayable,
				FinalActualCost: userPayable,
			}
		}
		return GiftSplitOutcome{}
	}
	if userPayable.LessThan(decimal.Zero) {
		userPayable = decimal.Zero
	}

	availGift := decimal.NewFromFloat(in.AvailableGift).Round(UsageBillingMonetaryScale)
	mult := decimal.NewFromFloat(in.GiftMultiplier)
	if availGift.LessThanOrEqual(decimal.Zero) || mult.LessThanOrEqual(decimal.Zero) {
		return GiftSplitOutcome{
			BalanceDeducted: userPayable,
			FinalActualCost: userPayable,
		}
	}

	giftBase := decimal.NewFromFloat(in.GiftBaseCost)
	if giftBase.LessThanOrEqual(decimal.Zero) {
		giftBase = stdPayable
	}

	rawFullGift := giftBase.Mul(mult)
	fullGiftNeeded := ceilDecimalScale(rawFullGift, UsageBillingMonetaryScale)

	var giftOffset, giftDeducted, balanceDeducted decimal.Decimal
	if availGift.GreaterThanOrEqual(fullGiftNeeded) {
		// Pure gift covers 100% of standard payable cost.
		giftOffset = stdPayable
		giftDeducted = fullGiftNeeded
		if giftDeducted.GreaterThan(availGift) {
			giftDeducted = availGift
		}
		balanceDeducted = decimal.Zero
	} else {
		// Mixed payment: gift covers (availGift / rawFullGift) fraction of stdPayable.
		giftOffset = stdPayable.Mul(availGift).Div(rawFullGift).Truncate(UsageBillingMonetaryScale)
		if giftOffset.LessThanOrEqual(decimal.Zero) {
			// Sub-unit dust cannot offset even 1e-8 of stdPayable; keep pure recharge.
			return GiftSplitOutcome{
				BalanceDeducted: userPayable,
				FinalActualCost: userPayable,
			}
		}
		if giftOffset.GreaterThanOrEqual(stdPayable) {
			// Defensive guard against division-precision edge rounding.
			giftOffset = stdPayable
			giftDeducted = availGift
			balanceDeducted = decimal.Zero
		} else {
			giftDeducted = availGift
			if userPayable.Equal(stdPayable) {
				balanceDeducted = stdPayable.Sub(giftOffset).Round(UsageBillingMonetaryScale)
			} else {
				uncoveredRatio := stdPayable.Sub(giftOffset).Div(stdPayable)
				balanceDeducted = userPayable.Mul(uncoveredRatio).Round(UsageBillingMonetaryScale)
			}
			if balanceDeducted.LessThan(decimal.Zero) {
				balanceDeducted = decimal.Zero
			}
		}
	}

	return GiftSplitOutcome{
		GiftDeducted:    giftDeducted,
		GiftOffsetCost:  giftOffset,
		BalanceDeducted: balanceDeducted,
		FinalActualCost: giftDeducted.Add(balanceDeducted).Round(UsageBillingMonetaryScale),
	}
}

// AllocateGiftOffsetAcrossLots distributes totalGiftOffset proportionally across FIFO lot
// deductions, adjusting the final lot so SUM(lot.GiftOffsetCost) == totalGiftOffset exactly.
func AllocateGiftOffsetAcrossLots(allocs []GiftLotAllocation, totalGiftDeducted, totalGiftOffset decimal.Decimal) []GiftLotAllocation {
	if len(allocs) == 0 || totalGiftDeducted.LessThanOrEqual(decimal.Zero) || totalGiftOffset.LessThanOrEqual(decimal.Zero) {
		return allocs
	}
	remainingOffset := totalGiftOffset
	for i := range allocs {
		if i == len(allocs)-1 {
			v, _ := remainingOffset.Round(UsageBillingMonetaryScale).Float64()
			allocs[i].GiftOffsetCost = v
			break
		}
		lotDed := decimal.NewFromFloat(allocs[i].GiftDeducted)
		share := totalGiftOffset.Mul(lotDed).Div(totalGiftDeducted).Truncate(UsageBillingMonetaryScale)
		if share.GreaterThan(remainingOffset) {
			share = remainingOffset
		}
		remainingOffset = remainingOffset.Sub(share)
		v, _ := share.Float64()
		allocs[i].GiftOffsetCost = v
	}
	return allocs
}
