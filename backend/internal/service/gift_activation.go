package service

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SettingKeyGiftActivationConfig = "gift_wallet_activation_config"

	GiftActivationStatusPendingActivation = "pending_activation"
	GiftActivationStatusPendingCaptcha    = "pending_captcha"
	GiftActivationStatusPendingReview     = "pending_review"
	GiftActivationStatusApproved          = "approved"
	GiftActivationStatusRejected          = "rejected"
	GiftActivationStatusExpired           = "expired"

	GiftAppealStatusNone     = "none"
	GiftAppealStatusPending  = "pending"
	GiftAppealStatusApproved = "approved"
	GiftAppealStatusRejected = "rejected"

	GiftRiskLevelNone   = "none"
	GiftRiskLevelLow    = "low"
	GiftRiskLevelMedium = "medium"
	GiftRiskLevelHigh   = "high"

	GiftRiskSignalMissingWebFlow  = "A" // Missing expected client web funnel events
	GiftRiskSignalSameBrowserFP   = "B" // >= N new accounts sharing browser_fp_hash within rolling window
	GiftRiskSignalSameIPBurst     = "C" // >= N new accounts sharing client_ip within rolling window
	GiftRiskSignalRelationAnomaly = "D" // Inviter/invitee overlap or relation anomaly

	GiftActivationDecisionApprove        = "approve"
	GiftActivationDecisionReject         = "reject"
	GiftActivationDecisionRequireCaptcha = "require_captcha"

	giftActivationCodeTTL = 10 * time.Minute
)

var (
	ErrGiftActivationDisabled            = infraerrors.Forbidden("GIFT_ACTIVATION_DISABLED", "新人活动激活暂未开启")
	ErrGiftActivationLegacyUser          = infraerrors.Forbidden("GIFT_ACTIVATION_LEGACY_USER", "当前账号早于活动开始时间，不参与新人礼激活")
	ErrGiftActivationGroupOnly           = infraerrors.BadRequest("GIFT_ACTIVATION_GROUP_ONLY", "活动激活仅限在官方指定 QQ 群内发送，请进群后发送：/激活 激活码")
	ErrGiftActivationGroupNotWhitelisted = infraerrors.Forbidden("GIFT_ACTIVATION_GROUP_NOT_WHITELISTED", "当前群不在官方活动群白名单内，请加入官方活动群后再发送 /激活")
	ErrGiftActivationCodeInvalid         = infraerrors.BadRequest("GIFT_ACTIVATION_CODE_INVALID", "激活码无效或已过期，请在网站重新获取")
	ErrGiftActivationOldQQBlocked        = infraerrors.Forbidden("GIFT_ACTIVATION_OLD_QQ_BLOCKED", "当前 QQ 历史上曾绑定过活动开始前的老账号，不可用于激活新人礼")
	ErrGiftActivationQQAlreadyUsed       = infraerrors.Conflict("GIFT_ACTIVATION_QQ_ALREADY_USED", "当前 QQ 已参与过新人激活，每个 QQ 终身仅可激活 1 个账号")
	ErrGiftActivationDifferentBoundQQ    = infraerrors.Forbidden("GIFT_ACTIVATION_DIFFERENT_BOUND_QQ", "该站内账号已绑定其他 QQ，请使用已绑定的 QQ 激活")
	ErrGiftActivationDuplicateIdentity   = infraerrors.Conflict("GIFT_ACTIVATION_DUPLICATE_IDENTITY", "该邮箱或第三方身份已参与过新人激活，不可重复领取")
	ErrGiftActivationWindowExpired       = infraerrors.Forbidden("GIFT_ACTIVATION_WINDOW_EXPIRED", "激活或验证窗口已超时（超过 72 小时），资格已自动关闭")
	ErrGiftActivationInvalidState        = infraerrors.Conflict("GIFT_ACTIVATION_INVALID_STATE", "当前激活状态不支持此操作")
	ErrGiftActivationCaptchaReplayed     = infraerrors.Conflict("GIFT_ACTIVATION_CAPTCHA_REPLAYED", "该人机验证凭据已使用，请重新完成验证")
	ErrGiftActivationAppealLimitReached  = infraerrors.Conflict("GIFT_ACTIVATION_APPEAL_LIMIT", "每笔奖励仅限申诉 1 次，不可重复提交")
	ErrGiftActivationNotFound            = infraerrors.NotFound("GIFT_ACTIVATION_NOT_FOUND", "激活记录不存在")
	ErrGiftActivationNoteRequired        = infraerrors.BadRequest("GIFT_ACTIVATION_NOTE_REQUIRED", "请填写操作理由")
	ErrGiftActivationInvalidConfig       = infraerrors.BadRequest("GIFT_ACTIVATION_INVALID_CONFIG", "活动风控与激活配置无效")
	ErrQQBotAppIDChangeRequiresPause     = infraerrors.Conflict("QQBOT_APPID_CHANGE_REQUIRES_PAUSE", "更换 QQ 机器人 AppID 会导致历史 QQ 去重失效，请先在「营销活动」暂停新人活动后再修改 AppID")
)

type QQWhitelistGroup struct {
	GroupOpenID string `json:"group_openid"`
	GroupNumber string `json:"group_number"`
	Name        string `json:"name"`
	JoinURL     string `json:"join_url,omitempty"`
	QRCodeURL   string `json:"qr_code_url,omitempty"`
	Active      bool   `json:"active"`
}

// PublicQQWhitelistGroup omits internal group_openid when returned to regular users.
type PublicQQWhitelistGroup struct {
	GroupNumber string `json:"group_number"`
	Name        string `json:"name"`
	JoinURL     string `json:"join_url,omitempty"`
	QRCodeURL   string `json:"qr_code_url,omitempty"`
}

type CampaignActivationConfig struct {
	Enabled                    bool               `json:"enabled"`
	CampaignStartAt            *time.Time         `json:"campaign_start_at"`
	RequireQQGroupActivation   bool               `json:"require_qq_group_activation"`
	WhitelistedGroups          []QQWhitelistGroup `json:"whitelisted_groups"`
	ActivationWindowHours      int                `json:"activation_window_hours"`
	CaptchaWindowHours         int                `json:"captcha_window_hours"`
	ReviewSLAHours             int                `json:"review_sla_hours"`
	RuleVersion                string             `json:"rule_version"`
	BrowserFPWindowHours       int                `json:"browser_fp_window_hours"`
	BrowserFPMaxAccounts       int                `json:"browser_fp_max_accounts"`
	IPWindowMinutes            int                `json:"ip_window_minutes"`
	IPMaxAccounts              int                `json:"ip_max_accounts"`
	EnableMissingWebFlowSignal bool               `json:"enable_missing_web_flow_signal"`
	EnableInviteRelationSignal bool               `json:"enable_invite_relation_signal"`
}

func DefaultCampaignActivationConfig() CampaignActivationConfig {
	return CampaignActivationConfig{
		Enabled:                    false,
		CampaignStartAt:            nil,
		RequireQQGroupActivation:   true,
		WhitelistedGroups:          []QQWhitelistGroup{},
		ActivationWindowHours:      72,
		CaptchaWindowHours:         72,
		ReviewSLAHours:             24,
		RuleVersion:                "v1",
		BrowserFPWindowHours:       24,
		BrowserFPMaxAccounts:       3,
		IPWindowMinutes:            10,
		IPMaxAccounts:              5,
		EnableMissingWebFlowSignal: true,
		EnableInviteRelationSignal: true,
	}
}

func (c *CampaignActivationConfig) Normalize() {
	if c.ActivationWindowHours <= 0 {
		c.ActivationWindowHours = 72
	}
	if c.CaptchaWindowHours <= 0 {
		c.CaptchaWindowHours = 72
	}
	if c.ReviewSLAHours <= 0 {
		c.ReviewSLAHours = 24
	}
	if strings.TrimSpace(c.RuleVersion) == "" {
		c.RuleVersion = "v1"
	} else {
		c.RuleVersion = strings.TrimSpace(c.RuleVersion)
	}
	if c.BrowserFPWindowHours <= 0 {
		c.BrowserFPWindowHours = 24
	}
	if c.BrowserFPMaxAccounts <= 0 {
		c.BrowserFPMaxAccounts = 3
	}
	if c.IPWindowMinutes <= 0 {
		c.IPWindowMinutes = 10
	}
	if c.IPMaxAccounts <= 0 {
		c.IPMaxAccounts = 5
	}
	cleaned := make([]QQWhitelistGroup, 0, len(c.WhitelistedGroups))
	seen := make(map[string]struct{}, len(c.WhitelistedGroups))
	for _, g := range c.WhitelistedGroups {
		g.GroupOpenID = strings.TrimSpace(g.GroupOpenID)
		g.GroupNumber = strings.TrimSpace(g.GroupNumber)
		g.Name = strings.TrimSpace(g.Name)
		g.JoinURL = strings.TrimSpace(g.JoinURL)
		g.QRCodeURL = strings.TrimSpace(g.QRCodeURL)
		if g.GroupOpenID == "" {
			continue
		}
		if _, dup := seen[g.GroupOpenID]; dup {
			continue
		}
		seen[g.GroupOpenID] = struct{}{}
		cleaned = append(cleaned, g)
	}
	c.WhitelistedGroups = cleaned
}

func (c CampaignActivationConfig) ActiveWhitelistedGroups() []QQWhitelistGroup {
	out := make([]QQWhitelistGroup, 0, len(c.WhitelistedGroups))
	for _, g := range c.WhitelistedGroups {
		if g.Active && strings.TrimSpace(g.GroupOpenID) != "" {
			out = append(out, g)
		}
	}
	return out
}

func (c CampaignActivationConfig) IsGroupWhitelisted(groupOpenID string) bool {
	target := strings.TrimSpace(groupOpenID)
	if target == "" {
		return false
	}
	// Private-bot default: when no explicit whitelist is configured, any group
	// receiving bot events is treated as an official owner-controlled group
	// (DMs / non-group scenes are still rejected upstream).
	if len(c.WhitelistedGroups) == 0 {
		return true
	}
	for _, g := range c.WhitelistedGroups {
		if g.Active && strings.TrimSpace(g.GroupOpenID) == target {
			return true
		}
	}
	return false
}

func (c CampaignActivationConfig) PublicGroups() []PublicQQWhitelistGroup {
	active := c.ActiveWhitelistedGroups()
	out := make([]PublicQQWhitelistGroup, 0, len(active))
	for _, g := range active {
		out = append(out, PublicQQWhitelistGroup{
			GroupNumber: g.GroupNumber,
			Name:        g.Name,
			JoinURL:     g.JoinURL,
			QRCodeURL:   g.QRCodeURL,
		})
	}
	return out
}

// IsLegacyUser returns true when userCreatedAt is strictly before the configured CampaignStartAt.
// If CampaignStartAt is nil, no user is eligible until an explicit cutoff time is configured.
func (c CampaignActivationConfig) IsLegacyUser(userCreatedAt time.Time) bool {
	if c.CampaignStartAt == nil {
		return true
	}
	return userCreatedAt.Before(*c.CampaignStartAt)
}

type GiftNewcomerActivation struct {
	ID                   int64          `json:"id"`
	CampaignID           *int64         `json:"campaign_id,omitempty"`
	CampaignKey          string         `json:"campaign_key"`
	UserID               int64          `json:"user_id"`
	UserEmail            string         `json:"user_email,omitempty"`
	Username             string         `json:"username,omitempty"`
	UserCreatedAt        *time.Time     `json:"user_created_at,omitempty"`
	EmailHash            string         `json:"email_hash,omitempty"`
	OAuthIdentityHash    string         `json:"oauth_identity_hash,omitempty"`
	AppID                string         `json:"app_id,omitempty"`
	QQOpenID             string         `json:"qq_openid,omitempty"`
	QQOpenIDMasked       string         `json:"qq_openid_masked,omitempty"`
	UnionOpenID          string         `json:"union_openid,omitempty"`
	GroupOpenID          string         `json:"group_openid,omitempty"`
	InviterUserID        *int64         `json:"inviter_user_id,omitempty"`
	Status               string         `json:"status"`
	BaseRewardUSD        float64        `json:"base_reward_usd"`
	InviteeRewardUSD     float64        `json:"invitee_reward_usd"`
	InviterRewardUSD     float64        `json:"inviter_reward_usd"`
	BaseRewardStatus     string         `json:"base_reward_status"`
	InviteRewardStatus   string         `json:"invite_reward_status"`
	ReservedStatDate     *string        `json:"reserved_stat_date,omitempty"`
	BaseLotID            *int64         `json:"base_lot_id,omitempty"`
	InviteeLotID         *int64         `json:"invitee_lot_id,omitempty"`
	InviterLotID         *int64         `json:"inviter_lot_id,omitempty"`
	RiskLevel            string         `json:"risk_level"`
	RiskSignals          []string       `json:"risk_signals"`
	RiskFacts            map[string]any `json:"risk_facts"`
	RuleVersion          string         `json:"rule_version"`
	CaptchaFingerprint   string         `json:"-"`
	CaptchaVerifiedAt    *time.Time     `json:"captcha_verified_at,omitempty"`
	ActivatedAt          *time.Time     `json:"activated_at,omitempty"`
	WindowExpiresAt      time.Time      `json:"window_expires_at"`
	ReviewedBy           *int64         `json:"reviewed_by,omitempty"`
	ReviewedAt           *time.Time     `json:"reviewed_at,omitempty"`
	ReviewNote           *string        `json:"review_note,omitempty"`
	AppealStatus         string         `json:"appeal_status"`
	AppealReason         *string        `json:"appeal_reason,omitempty"`
	AppealedAt           *time.Time     `json:"appealed_at,omitempty"`
	AppealResolvedBy     *int64         `json:"appeal_resolved_by,omitempty"`
	AppealResolvedAt     *time.Time     `json:"appeal_resolved_at,omitempty"`
	AppealResolutionNote *string        `json:"appeal_resolution_note,omitempty"`
	Overdue              bool           `json:"overdue"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}

type GiftActivationEvent struct {
	ID           int64          `json:"id"`
	ActivationID int64          `json:"activation_id"`
	UserID       int64          `json:"user_id"`
	EventType    string         `json:"event_type"`
	ActorType    string         `json:"actor_type"`
	ActorID      *int64         `json:"actor_id,omitempty"`
	Detail       map[string]any `json:"detail"`
	CreatedAt    time.Time      `json:"created_at"`
}

type GiftActivationDetail struct {
	Activation GiftNewcomerActivation `json:"activation"`
	Events     []GiftActivationEvent  `json:"events"`
}

type QQBindingHistoryEntry struct {
	ID            int64      `json:"id"`
	AppID         string     `json:"app_id"`
	QQOpenID      string     `json:"qq_openid"`
	UnionOpenID   string     `json:"union_openid,omitempty"`
	UserID        int64      `json:"user_id"`
	UserEmail     string     `json:"user_email,omitempty"`
	UserCreatedAt time.Time  `json:"user_created_at"`
	Scene         string     `json:"scene"`
	GroupOpenID   string     `json:"group_openid,omitempty"`
	BoundAt       time.Time  `json:"bound_at"`
	UnboundAt     *time.Time `json:"unbound_at,omitempty"`
}

type UserGiftActivationStatus struct {
	Enabled             bool                     `json:"enabled"`
	Eligible            bool                     `json:"eligible"`
	IsLegacyUser        bool                     `json:"is_legacy_user"`
	CampaignStartAt     *time.Time               `json:"campaign_start_at,omitempty"`
	CampaignID          *int64                   `json:"campaign_id,omitempty"`
	CampaignName        string                   `json:"campaign_name,omitempty"`
	CampaignStatus      string                   `json:"campaign_status,omitempty"`
	RegisterBonusUSD    float64                  `json:"register_bonus_usd,omitempty"`
	InviteeBonusUSD     float64                  `json:"invitee_bonus_usd,omitempty"`
	InviterBonusUSD     float64                  `json:"inviter_bonus_usd,omitempty"`
	InviteRewardEnabled bool                     `json:"invite_reward_enabled,omitempty"`
	HasInviter          bool                     `json:"has_inviter,omitempty"`
	WhitelistedGroups   []PublicQQWhitelistGroup `json:"whitelisted_groups"`
	Activation          *GiftNewcomerActivation  `json:"activation,omitempty"`
	CanGenerateCode     bool                     `json:"can_generate_code"`
	CanVerifyCaptcha    bool                     `json:"can_verify_captcha"`
	CanAppeal           bool                     `json:"can_appeal"`
}

type GiftActivationCode struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type GiftActivationRiskInput struct {
	EntryType              string
	HasClientWebFlow       bool
	BrowserFPHash          string
	BrowserFPAccountCount  int
	ClientIP               string
	IPAccountCount         int
	InviterUserID          *int64
	InviterSharesBrowserFP bool
	InviterSharesClientIP  bool
	InviterAbuseCount      int
}

type GiftActivationRiskDecision struct {
	NextStatus       string
	RiskLevel        string
	Signals          []string
	InviteOnlyReview bool
	Facts            map[string]any
}

// EvaluateGiftActivationRisk implements the Phase 2 risk rule matrix (PRD Section 3):
//   - Normal, or only A, or only C -> approved (unless D triggers invite-relation review)
//   - Only B, or (A + C without B) -> pending_captcha (secondary human verification)
//   - B + (A or C)                 -> pending_review (full manual review)
//   - Only D                       -> pending_review (invite_only_review=true so base gift can still pass)
func EvaluateGiftActivationRisk(cfg CampaignActivationConfig, in GiftActivationRiskInput) GiftActivationRiskDecision {
	cfg.Normalize()
	signals := make([]string, 0, 4)

	isOAuth := in.EntryType != "" && !strings.EqualFold(in.EntryType, "email")
	sigA := cfg.EnableMissingWebFlowSignal && !isOAuth && !in.HasClientWebFlow
	sigB := strings.TrimSpace(in.BrowserFPHash) != "" && in.BrowserFPAccountCount >= cfg.BrowserFPMaxAccounts
	sigC := strings.TrimSpace(in.ClientIP) != "" && in.IPAccountCount >= cfg.IPMaxAccounts
	sigD := cfg.EnableInviteRelationSignal && in.InviterUserID != nil && *in.InviterUserID > 0 &&
		(in.InviterSharesBrowserFP || in.InviterSharesClientIP || in.InviterAbuseCount > 0)

	if sigA {
		signals = append(signals, GiftRiskSignalMissingWebFlow)
	}
	if sigB {
		signals = append(signals, GiftRiskSignalSameBrowserFP)
	}
	if sigC {
		signals = append(signals, GiftRiskSignalSameIPBurst)
	}
	if sigD {
		signals = append(signals, GiftRiskSignalRelationAnomaly)
	}

	decision := GiftActivationRiskDecision{
		NextStatus: GiftActivationStatusApproved,
		RiskLevel:  GiftRiskLevelNone,
		Signals:    signals,
		Facts: map[string]any{
			"entry_type":               in.EntryType,
			"has_client_web_flow":      in.HasClientWebFlow,
			"browser_fp_account_count": in.BrowserFPAccountCount,
			"ip_account_count":         in.IPAccountCount,
			"has_inviter":              in.InviterUserID != nil && *in.InviterUserID > 0,
			"inviter_shares_fp":        in.InviterSharesBrowserFP,
			"inviter_shares_ip":        in.InviterSharesClientIP,
			"inviter_abuse_count":      in.InviterAbuseCount,
		},
	}

	switch {
	case sigB && (sigA || sigC):
		decision.NextStatus = GiftActivationStatusPendingReview
		decision.RiskLevel = GiftRiskLevelHigh
	case sigB || (sigA && sigC):
		decision.NextStatus = GiftActivationStatusPendingCaptcha
		decision.RiskLevel = GiftRiskLevelMedium
		if sigD {
			decision.Facts["invite_relation_review_after_captcha"] = true
		}
	case sigD:
		decision.NextStatus = GiftActivationStatusPendingReview
		decision.RiskLevel = GiftRiskLevelMedium
		decision.InviteOnlyReview = true
		decision.Facts["invite_only_review"] = true
	case sigA || sigC:
		decision.NextStatus = GiftActivationStatusApproved
		decision.RiskLevel = GiftRiskLevelLow
	default:
		decision.NextStatus = GiftActivationStatusApproved
		decision.RiskLevel = GiftRiskLevelNone
	}

	return decision
}

func giftActivationCodeHash(appID, code string) string {
	sum := sha256.Sum256([]byte("gift-activate:" + appID + ":" + code))
	return hex.EncodeToString(sum[:])
}

func hashOAuthIdentity(providerKey, providerSubject string) string {
	pk := strings.ToLower(strings.TrimSpace(providerKey))
	ps := strings.TrimSpace(providerSubject)
	if pk == "" || ps == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("oauth:" + pk + ":" + ps))
	return hex.EncodeToString(sum[:])
}

// HashNormalizedEmail canonicalizes an email address (trim, lowercase, strip "+alias",
// normalize gmail/googlemail dots) and returns its SHA-256 hex digest for permanent dedup.
func HashNormalizedEmail(raw string) string {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if norm == "" {
		return ""
	}
	if at := strings.LastIndex(norm, "@"); at > 0 && at < len(norm)-1 {
		local := norm[:at]
		domain := norm[at+1:]
		if domain == "googlemail.com" {
			domain = "gmail.com"
		}
		if plus := strings.Index(local, "+"); plus > 0 {
			local = local[:plus]
		}
		if domain == "gmail.com" {
			local = strings.ReplaceAll(local, ".", "")
		}
		norm = local + "@" + domain
	}
	sum := sha256.Sum256([]byte("gift-email:" + norm))
	return hex.EncodeToString(sum[:])
}
