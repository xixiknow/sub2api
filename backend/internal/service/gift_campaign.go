package service

import (
	"math"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	GiftCampaignTypeRegisterInvite = "register_invite"

	GiftCampaignStatusDraft  = "draft"
	GiftCampaignStatusActive = "active"
	GiftCampaignStatusPaused = "paused"
	GiftCampaignStatusEnded  = "ended"

	GiftRewardStatusNone     = "none"
	GiftRewardStatusReserved = "reserved"
	GiftRewardStatusGranted  = "granted"
	GiftRewardStatusRejected = "rejected"
	GiftRewardStatusExpired  = "expired"
	GiftRewardStatusSkipped  = "skipped"

	// GiftCampaignTotalQuotaSentinelDate is stored in gift_campaign_inviter_quotas.stat_date
	// to track lifetime (whole-campaign) inviter quota alongside daily YYYY-MM-DD rows.
	GiftCampaignTotalQuotaSentinelDate = "1970-01-01"
)

var (
	ErrGiftCampaignNotFound        = infraerrors.NotFound("GIFT_CAMPAIGN_NOT_FOUND", "活动不存在")
	ErrGiftCampaignActiveConflict  = infraerrors.Conflict("GIFT_CAMPAIGN_ACTIVE_CONFLICT", "同一时刻仅允许开启 1 个注册/邀请主活动，请先暂停或结束当前进行中的活动")
	ErrGiftCampaignKeyConflict     = infraerrors.Conflict("GIFT_CAMPAIGN_KEY_CONFLICT", "活动标识 (campaign_key) 已存在")
	ErrGiftCampaignInvalidConfig   = infraerrors.BadRequest("GIFT_CAMPAIGN_INVALID_CONFIG", "活动配置参数无效")
	ErrGiftCampaignReasonRequired  = infraerrors.BadRequest("GIFT_CAMPAIGN_REASON_REQUIRED", "请填写变更或操作理由")
	ErrGiftCampaignNotActive       = infraerrors.Forbidden("GIFT_CAMPAIGN_NOT_ACTIVE", "当前暂无进行中的新人活动")
	ErrGiftCampaignBudgetExhausted = infraerrors.Conflict("GIFT_CAMPAIGN_BUDGET_EXHAUSTED", "活动预算或当日发放上限已用完")
	ErrGiftCampaignInvalidState    = infraerrors.Conflict("GIFT_CAMPAIGN_INVALID_STATE", "当前状态不支持此操作")
)

// InviterQuotaOverride allows relaxing or customizing caps for a specific promoter.
// A nil pointer inherits the campaign default; <= 0 explicitly means unlimited.
type InviterQuotaOverride struct {
	DailyCap *int `json:"daily_cap,omitempty"`
	TotalCap *int `json:"total_cap,omitempty"`
}

// GiftCampaign models a register/invite marketing campaign.
type GiftCampaign struct {
	ID                   int64                           `json:"id"`
	CampaignKey          string                          `json:"campaign_key"`
	Name                 string                          `json:"name"`
	CampaignType         string                          `json:"campaign_type"`
	Status               string                          `json:"status"`
	StartsAt             time.Time                       `json:"starts_at"`
	EndsAt               *time.Time                      `json:"ends_at,omitempty"`
	RegisterBonusUSD     float64                         `json:"register_bonus_usd"`
	InviteeBonusUSD      float64                         `json:"invitee_bonus_usd"`
	InviterBonusUSD      float64                         `json:"inviter_bonus_usd"`
	InviteRewardEnabled  bool                            `json:"invite_reward_enabled"`
	ValidityDays         int                             `json:"validity_days"`
	TotalBudgetUSD       *float64                        `json:"total_budget_usd,omitempty"`
	DailyGrantCapUSD     *float64                        `json:"daily_grant_cap_usd,omitempty"`
	InviterDailyCap      *int                            `json:"inviter_daily_cap,omitempty"`
	InviterTotalCap      *int                            `json:"inviter_total_cap,omitempty"`
	InviterOverrides     map[string]InviterQuotaOverride `json:"inviter_overrides"`
	DailyGrantAlertUSD   *float64                        `json:"daily_grant_alert_usd,omitempty"`
	DailyConsumeAlertUSD *float64                        `json:"daily_consume_alert_usd,omitempty"`
	GrantedTotalUSD      float64                         `json:"granted_total_usd"`
	ReservedTotalUSD     float64                         `json:"reserved_total_usd"`
	CreatedBy            *int64                          `json:"created_by,omitempty"`
	UpdatedBy            *int64                          `json:"updated_by,omitempty"`
	CreatedAt            time.Time                       `json:"created_at"`
	UpdatedAt            time.Time                       `json:"updated_at"`
}

// EffectiveInviterCaps returns (dailyCap, totalCap) for inviterUserID where 0 means unlimited.
func (c GiftCampaign) EffectiveInviterCaps(inviterUserID int64) (dailyCap int, totalCap int) {
	if c.InviterDailyCap != nil && *c.InviterDailyCap > 0 {
		dailyCap = *c.InviterDailyCap
	}
	if c.InviterTotalCap != nil && *c.InviterTotalCap > 0 {
		totalCap = *c.InviterTotalCap
	}
	if inviterUserID > 0 && len(c.InviterOverrides) > 0 {
		if ov, ok := c.InviterOverrides[strconv.FormatInt(inviterUserID, 10)]; ok {
			if ov.DailyCap != nil {
				if *ov.DailyCap > 0 {
					dailyCap = *ov.DailyCap
				} else {
					dailyCap = 0
				}
			}
			if ov.TotalCap != nil {
				if *ov.TotalCap > 0 {
					totalCap = *ov.TotalCap
				} else {
					totalCap = 0
				}
			}
		}
	}
	return dailyCap, totalCap
}

// ContainsSignupTime checks whether a user signup timestamp falls inside [starts_at, ends_at).
func (c GiftCampaign) ContainsSignupTime(t time.Time) bool {
	if t.Before(c.StartsAt) {
		return false
	}
	if c.EndsAt != nil && !t.Before(*c.EndsAt) {
		return false
	}
	return true
}

func (c *GiftCampaign) Normalize() {
	c.CampaignKey = strings.TrimSpace(c.CampaignKey)
	c.Name = strings.TrimSpace(c.Name)
	if strings.TrimSpace(c.CampaignType) == "" {
		c.CampaignType = GiftCampaignTypeRegisterInvite
	}
	if c.InviterOverrides == nil {
		c.InviterOverrides = map[string]InviterQuotaOverride{}
	}
	if c.TotalBudgetUSD != nil && *c.TotalBudgetUSD <= 0 {
		c.TotalBudgetUSD = nil
	}
	if c.DailyGrantCapUSD != nil && *c.DailyGrantCapUSD <= 0 {
		c.DailyGrantCapUSD = nil
	}
	if c.InviterDailyCap != nil && *c.InviterDailyCap <= 0 {
		c.InviterDailyCap = nil
	}
	if c.InviterTotalCap != nil && *c.InviterTotalCap <= 0 {
		c.InviterTotalCap = nil
	}
	if c.DailyGrantAlertUSD != nil && *c.DailyGrantAlertUSD <= 0 {
		c.DailyGrantAlertUSD = nil
	}
	if c.DailyConsumeAlertUSD != nil && *c.DailyConsumeAlertUSD <= 0 {
		c.DailyConsumeAlertUSD = nil
	}
}

func (c GiftCampaign) Validate() error {
	if c.CampaignKey == "" || len(c.CampaignKey) > 64 {
		return ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "campaign_key"})
	}
	if c.Name == "" || len(c.Name) > 120 {
		return ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "name"})
	}
	if c.CampaignType != GiftCampaignTypeRegisterInvite {
		return ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "campaign_type"})
	}
	if c.StartsAt.IsZero() {
		return ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "starts_at"})
	}
	if c.EndsAt != nil && !c.EndsAt.After(c.StartsAt) {
		return ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "ends_at"})
	}
	for name, val := range map[string]float64{
		"register_bonus_usd": c.RegisterBonusUSD,
		"invitee_bonus_usd":  c.InviteeBonusUSD,
		"inviter_bonus_usd":  c.InviterBonusUSD,
	} {
		if math.IsNaN(val) || math.IsInf(val, 0) || val < 0 {
			return ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": name})
		}
	}
	if c.ValidityDays < 0 || c.ValidityDays > 3650 {
		return ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "validity_days"})
	}
	return nil
}

type GiftCampaignUpsertInput struct {
	CampaignKey          string                          `json:"campaign_key"`
	Name                 string                          `json:"name"`
	Status               string                          `json:"status,omitempty"`
	StartsAt             time.Time                       `json:"starts_at"`
	EndsAt               *time.Time                      `json:"ends_at,omitempty"`
	RegisterBonusUSD     float64                         `json:"register_bonus_usd"`
	InviteeBonusUSD      float64                         `json:"invitee_bonus_usd"`
	InviterBonusUSD      float64                         `json:"inviter_bonus_usd"`
	InviteRewardEnabled  bool                            `json:"invite_reward_enabled"`
	ValidityDays         int                             `json:"validity_days"`
	TotalBudgetUSD       *float64                        `json:"total_budget_usd,omitempty"`
	DailyGrantCapUSD     *float64                        `json:"daily_grant_cap_usd,omitempty"`
	InviterDailyCap      *int                            `json:"inviter_daily_cap,omitempty"`
	InviterTotalCap      *int                            `json:"inviter_total_cap,omitempty"`
	InviterOverrides     map[string]InviterQuotaOverride `json:"inviter_overrides,omitempty"`
	DailyGrantAlertUSD   *float64                        `json:"daily_grant_alert_usd,omitempty"`
	DailyConsumeAlertUSD *float64                        `json:"daily_consume_alert_usd,omitempty"`
	Reason               string                          `json:"reason"`
}

type GiftCampaignConfigAudit struct {
	ID             int64          `json:"id"`
	CampaignID     int64          `json:"campaign_id"`
	OperatorID     *int64         `json:"operator_id,omitempty"`
	OperatorEmail  string         `json:"operator_email,omitempty"`
	Action         string         `json:"action"`
	EffectiveAt    time.Time      `json:"effective_at"`
	Reason         string         `json:"reason"`
	BeforeSnapshot map[string]any `json:"before_snapshot"`
	AfterSnapshot  map[string]any `json:"after_snapshot"`
	CreatedAt      time.Time      `json:"created_at"`
}

// GiftCampaignSettlementResult reports exact state changes and user IDs needing balance cache invalidation.
type GiftCampaignSettlementResult struct {
	Activation      *GiftNewcomerActivation
	InvalidatedUIDs []int64
	AutoPaused      bool
}

// PublicActiveCampaign is served fail-open on the registration page.
type PublicActiveCampaign struct {
	Active              bool                     `json:"active"`
	CampaignID          int64                    `json:"campaign_id,omitempty"`
	CampaignKey         string                   `json:"campaign_key,omitempty"`
	Name                string                   `json:"name,omitempty"`
	StartsAt            *time.Time               `json:"starts_at,omitempty"`
	EndsAt              *time.Time               `json:"ends_at,omitempty"`
	RegisterBonusUSD    float64                  `json:"register_bonus_usd,omitempty"`
	InviteeBonusUSD     float64                  `json:"invitee_bonus_usd,omitempty"`
	InviterBonusUSD     float64                  `json:"inviter_bonus_usd,omitempty"`
	InviteRewardEnabled bool                     `json:"invite_reward_enabled,omitempty"`
	ValidityDays        int                      `json:"validity_days,omitempty"`
	RequireQQGroup      bool                     `json:"require_qq_group,omitempty"`
	WhitelistedGroups   []PublicQQWhitelistGroup `json:"whitelisted_groups,omitempty"`
	DefaultMultiplier   float64                  `json:"default_multiplier,omitempty"`
	EligibleGroupCount  int                      `json:"eligible_group_count,omitempty"`
}

// UserInviteProgressItem tracks one newcomer invited by the current user under the register/invite campaign.
type UserInviteProgressItem struct {
	ActivationID       int64      `json:"activation_id"`
	InviteeUserID      int64      `json:"invitee_user_id"`
	InviteeEmailMasked string     `json:"invitee_email_masked"`
	Status             string     `json:"status"`
	BaseRewardStatus   string     `json:"base_reward_status"`
	InviteRewardStatus string     `json:"invite_reward_status"`
	InviterRewardUSD   float64    `json:"inviter_reward_usd"`
	SignedUpAt         time.Time  `json:"signed_up_at"`
	ActivatedAt        *time.Time `json:"activated_at,omitempty"`
	WindowExpiresAt    time.Time  `json:"window_expires_at"`
}

// UserInviteProgressResponse is rendered on the user Affiliate / Welfare center page.
type UserInviteProgressResponse struct {
	Enabled             bool                     `json:"enabled"`
	CampaignID          int64                    `json:"campaign_id,omitempty"`
	CampaignName        string                   `json:"campaign_name,omitempty"`
	CampaignStatus      string                   `json:"campaign_status,omitempty"`
	RegisterBonusUSD    float64                  `json:"register_bonus_usd"`
	InviteeBonusUSD     float64                  `json:"invitee_bonus_usd"`
	InviterBonusUSD     float64                  `json:"inviter_bonus_usd"`
	InviteRewardEnabled bool                     `json:"invite_reward_enabled"`
	InviterDailyUsed    int                      `json:"inviter_daily_used"`
	InviterDailyCap     int                      `json:"inviter_daily_cap"` // 0 = unlimited
	InviterTotalUsed    int                      `json:"inviter_total_used"`
	InviterTotalCap     int                      `json:"inviter_total_cap"` // 0 = unlimited
	TotalEarnedUSD      float64                  `json:"total_earned_usd"`
	TotalPendingUSD     float64                  `json:"total_pending_usd"`
	Items               []UserInviteProgressItem `json:"items"`
}

// GiftCampaignDailyPoint represents one calendar day in the dual-perspective campaign chart/table.
type GiftCampaignDailyPoint struct {
	Date            string  `json:"date"`
	GrantedUSD      float64 `json:"granted_usd"`
	ConsumedGiftUSD float64 `json:"consumed_gift_usd"`
	GiftOffsetUSD   float64 `json:"gift_offset_usd"`
	UpstreamCostUSD float64 `json:"upstream_cost_usd"`
	Requests        int64   `json:"requests"`
}

// GiftCampaignReport is the core Phase 3 analytics & cost monitoring payload.
type GiftCampaignReport struct {
	Campaign  GiftCampaign `json:"campaign"`
	StartDate string       `json:"start_date"`
	EndDate   string       `json:"end_date"`

	// Lifecycle identity (campaign register + invite lots ONLY; admin_manual strictly excluded):
	// GrantedUSD == ConsumedUSD + ExpiredUSD + ReversedUSD + ActiveRemainingUSD
	GrantedUSD         float64 `json:"granted_usd"`
	RegisterGrantedUSD float64 `json:"register_granted_usd"`
	InviteGrantedUSD   float64 `json:"invite_granted_usd"`
	ReservedUSD        float64 `json:"reserved_usd"`
	ConsumedUSD        float64 `json:"consumed_usd"`
	ExpiredUSD         float64 `json:"expired_usd"`
	ReversedUSD        float64 `json:"reversed_usd"`
	ActiveRemainingUSD float64 `json:"active_remaining_usd"`
	IdentityDiffUSD    float64 `json:"identity_diff_usd"`
	IdentityBalanced   bool    `json:"identity_balanced"`

	// Dual time perspective inside [StartDate, EndDate]:
	GrantWindowFaceUSD           float64 `json:"grant_window_face_usd"`
	ConsumeWindowGiftDeductedUSD float64 `json:"consume_window_gift_deducted_usd"`
	ConsumeWindowGiftOffsetUSD   float64 `json:"consume_window_gift_offset_usd"`
	ConsumeWindowUpstreamCostUSD float64 `json:"consume_window_upstream_cost_usd"`
	ConsumeWindowRequests        int64   `json:"consume_window_requests"`

	// Today's real-time alert check (non-blocking warnings):
	TodayGrantedUSD            float64 `json:"today_granted_usd"`
	TodayConsumedGiftUSD       float64 `json:"today_consumed_gift_usd"`
	TodayConsumedUpstreamCost  float64 `json:"today_consumed_upstream_cost"`
	DailyGrantAlertTriggered   bool    `json:"daily_grant_alert_triggered"`
	DailyConsumeAlertTriggered bool    `json:"daily_consume_alert_triggered"`

	// Source-isolated admin_manual comparison (NEVER mixed into campaign totals):
	ManualGrantedUSD         float64 `json:"manual_granted_usd"`
	ManualConsumedUSD        float64 `json:"manual_consumed_usd"`
	ManualActiveRemainingUSD float64 `json:"manual_active_remaining_usd"`

	// Newcomer funnel & conversion:
	QualifiedNewcomers   int64   `json:"qualified_newcomers"`
	ActivatedCount       int64   `json:"activated_count"`
	ApprovedCount        int64   `json:"approved_count"`
	PendingReviewCount   int64   `json:"pending_review_count"`
	PendingCaptchaCount  int64   `json:"pending_captcha_count"`
	RejectedCount        int64   `json:"rejected_count"`
	ExpiredCount         int64   `json:"expired_count"`
	InvitedApprovedCount int64   `json:"invited_approved_count"`
	FirstCallUsers       int64   `json:"first_call_users"`
	PaidConvertedUsers   int64   `json:"paid_converted_users"`
	FirstCallRate        float64 `json:"first_call_rate"`
	PaidConversionRate   float64 `json:"paid_conversion_rate"`

	DailySeries []GiftCampaignDailyPoint `json:"daily_series"`
}

// RecomputeLifecycleIdentity populates IdentityDiffUSD, IdentityBalanced, conversion rates, and alert flags.
func (r *GiftCampaignReport) RecomputeDerivedMetrics() {
	granted := decimal.NewFromFloat(r.GrantedUSD)
	rhs := decimal.NewFromFloat(r.ConsumedUSD).
		Add(decimal.NewFromFloat(r.ExpiredUSD)).
		Add(decimal.NewFromFloat(r.ReversedUSD)).
		Add(decimal.NewFromFloat(r.ActiveRemainingUSD))
	diff := granted.Sub(rhs).Round(UsageBillingMonetaryScale)
	r.IdentityDiffUSD, _ = diff.Float64()
	r.IdentityBalanced = diff.Abs().LessThanOrEqual(decimal.NewFromFloat(1e-6))

	if r.ApprovedCount > 0 {
		r.FirstCallRate = float64(r.FirstCallUsers) / float64(r.ApprovedCount)
		r.PaidConversionRate = float64(r.PaidConvertedUsers) / float64(r.ApprovedCount)
	}
	if r.Campaign.DailyGrantAlertUSD != nil && *r.Campaign.DailyGrantAlertUSD > 0 {
		r.DailyGrantAlertTriggered = r.TodayGrantedUSD >= *r.Campaign.DailyGrantAlertUSD
	}
	if r.Campaign.DailyConsumeAlertUSD != nil && *r.Campaign.DailyConsumeAlertUSD > 0 {
		r.DailyConsumeAlertTriggered = r.TodayConsumedGiftUSD >= *r.Campaign.DailyConsumeAlertUSD
	}
}

// ConsumptionAbuseAlert flags clusters of zero-recharge newcomers draining gift balance.
type ConsumptionAbuseAlert struct {
	AlertType          string    `json:"alert_type"` // shared_ip_cluster | inviter_tree_cluster
	ClusterKey         string    `json:"cluster_key"`
	InviterUserID      *int64    `json:"inviter_user_id,omitempty"`
	InviterEmail       string    `json:"inviter_email,omitempty"`
	UserCount          int       `json:"user_count"`
	DistinctIPCount    int       `json:"distinct_ip_count"`
	UserIDs            []int64   `json:"user_ids"`
	UserEmails         []string  `json:"user_emails"`
	TotalGiftConsumed  float64   `json:"total_gift_consumed_usd"`
	TotalGiftOffset    float64   `json:"total_gift_offset_usd"`
	TotalUnusedGiftUSD float64   `json:"total_unused_gift_usd"`
	RequestCount       int64     `json:"request_count"`
	SampleUserAgents   []string  `json:"sample_user_agents,omitempty"`
	LastSeenAt         time.Time `json:"last_seen_at"`
}

type ReverseAbuseUnusedGiftInput struct {
	UserIDs []int64 `json:"user_ids"`
	Reason  string  `json:"reason"`
}

type ReverseAbuseUnusedGiftResult struct {
	ReversedLots      int     `json:"reversed_lots"`
	ReversedAmountUSD float64 `json:"reversed_amount_usd"`
	AffectedUsers     []int64 `json:"affected_users"`
}

func maskEmailForInviteProgress(email string) string {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return "***"
	}
	parts := strings.SplitN(trimmed, "@", 2)
	if len(parts) != 2 {
		return maskMiddle(trimmed)
	}
	local := []rune(parts[0])
	if len(local) <= 2 {
		return string(local[:1]) + "***@" + parts[1]
	}
	return string(local[:2]) + "***@" + parts[1]
}
