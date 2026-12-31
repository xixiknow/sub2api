//go:build unit

package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"github.com/stretchr/testify/require"
)

type stubGiftActivationRepo struct {
	byUser     map[int64]*GiftNewcomerActivation
	redeemFn   func(ctx context.Context, params GiftActivationRedeemParams) (*GiftNewcomerActivation, error)
	captchaFn  func(ctx context.Context, userID int64, fp string, now time.Time) (*GiftNewcomerActivation, error)
	appealFn   func(ctx context.Context, userID int64, reason string, now time.Time) (*GiftNewcomerActivation, error)
	lastCode   string
	lastEvents []string
}

func (r *stubGiftActivationRepo) GetByUserID(_ context.Context, userID int64) (*GiftNewcomerActivation, error) {
	if r.byUser == nil {
		return nil, nil
	}
	return r.byUser[userID], nil
}
func (r *stubGiftActivationRepo) GetByID(_ context.Context, id int64) (*GiftNewcomerActivation, error) {
	for _, v := range r.byUser {
		if v.ID == id {
			return v, nil
		}
	}
	return nil, nil
}
func (r *stubGiftActivationRepo) EnsurePendingForUser(_ context.Context, user *User, _ *int64, winExp time.Time, ruleVer string, now time.Time) (*GiftNewcomerActivation, error) {
	if r.byUser == nil {
		r.byUser = map[int64]*GiftNewcomerActivation{}
	}
	if ex, ok := r.byUser[user.ID]; ok {
		return ex, nil
	}
	rec := &GiftNewcomerActivation{
		ID:              user.ID + 100,
		UserID:          user.ID,
		Status:          GiftActivationStatusPendingActivation,
		RuleVersion:     ruleVer,
		WindowExpiresAt: winExp,
		AppealStatus:    GiftAppealStatusNone,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	r.byUser[user.ID] = rec
	return rec, nil
}
func (r *stubGiftActivationRepo) BindCampaignIfUnset(_ context.Context, _, _ int64, _ string) error {
	return nil
}
func (r *stubGiftActivationRepo) ReplaceActivationCode(_ context.Context, _ string, _ int64, codeHash string, _, _ time.Time) error {
	r.lastCode = codeHash
	return nil
}
func (r *stubGiftActivationRepo) RedeemActivationCode(ctx context.Context, params GiftActivationRedeemParams) (*GiftNewcomerActivation, error) {
	if r.redeemFn != nil {
		return r.redeemFn(ctx, params)
	}
	return &GiftNewcomerActivation{ID: 1, UserID: 10, Status: GiftActivationStatusApproved}, nil
}
func (r *stubGiftActivationRepo) CompleteSecondaryCaptcha(ctx context.Context, userID int64, fp string, now time.Time) (*GiftNewcomerActivation, error) {
	if r.captchaFn != nil {
		return r.captchaFn(ctx, userID, fp, now)
	}
	return &GiftNewcomerActivation{ID: 1, UserID: userID, Status: GiftActivationStatusApproved, CaptchaFingerprint: fp}, nil
}
func (r *stubGiftActivationRepo) SubmitAppeal(ctx context.Context, userID int64, reason string, now time.Time) (*GiftNewcomerActivation, error) {
	if r.appealFn != nil {
		return r.appealFn(ctx, userID, reason, now)
	}
	return &GiftNewcomerActivation{ID: 1, UserID: userID, AppealStatus: GiftAppealStatusPending}, nil
}
func (r *stubGiftActivationRepo) AdminDecide(_ context.Context, _, _ int64, _, _ string, _ int, _ time.Time) (*GiftNewcomerActivation, error) {
	return nil, nil
}
func (r *stubGiftActivationRepo) AdminResolveAppeal(_ context.Context, _, _ int64, _, _ string, _ time.Time) (*GiftNewcomerActivation, error) {
	return nil, nil
}
func (r *stubGiftActivationRepo) ExpireTimedOut(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (r *stubGiftActivationRepo) ExpireTimedOutIDs(_ context.Context, _ time.Time) ([]int64, error) {
	return nil, nil
}
func (r *stubGiftActivationRepo) ExpireTimedOutForUser(_ context.Context, _ int64, _ time.Time) error {
	return nil
}
func (r *stubGiftActivationRepo) ExpireTimedOutForUserID(_ context.Context, _ int64, _ time.Time) (int64, error) {
	return 0, nil
}
func (r *stubGiftActivationRepo) ListActivations(_ context.Context, _ GiftActivationFilter, _ pagination.PaginationParams, _ time.Time) ([]GiftNewcomerActivation, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}
func (r *stubGiftActivationRepo) ListEvents(_ context.Context, _ int64) ([]GiftActivationEvent, error) {
	return nil, nil
}
func (r *stubGiftActivationRepo) AppendEvent(_ context.Context, _, _ int64, eventType, _ string, _ *int64, _ map[string]any) error {
	r.lastEvents = append(r.lastEvents, eventType)
	return nil
}
func (r *stubGiftActivationRepo) CollectRiskInput(_ context.Context, _ int64, _ *int64, _ CampaignActivationConfig, _ time.Time) (GiftActivationRiskInput, error) {
	return GiftActivationRiskInput{}, nil
}
func (r *stubGiftActivationRepo) GetUserInviterID(_ context.Context, _ int64) (*int64, error) {
	return nil, nil
}
func (r *stubGiftActivationRepo) ListQQBindingHistory(_ context.Context, _ QQBindingHistoryFilter, _ pagination.PaginationParams) ([]QQBindingHistoryEntry, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}

type stubActivationSettingRepo struct {
	SettingRepository
	values map[string]string
}

func (r *stubActivationSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	return r.values[key], nil
}
func (r *stubActivationSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		out[k] = r.values[k]
	}
	return out, nil
}
func (r *stubActivationSettingRepo) Set(_ context.Context, key, val string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	r.values[key] = val
	return nil
}
func (r *stubActivationSettingRepo) SetMultiple(_ context.Context, m map[string]string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	for k, v := range m {
		r.values[k] = v
	}
	return nil
}

type stubGiftCaptchaVerifier struct {
	fp  string
	err error
}

func (v *stubGiftCaptchaVerifier) VerifyCheckinCaptcha(_ context.Context, _ CaptchaProof, _ string) (string, error) {
	return v.fp, v.err
}

func TestEvaluateGiftActivationRisk_Matrix(t *testing.T) {
	cfg := DefaultCampaignActivationConfig()
	inviter := int64(99)

	// Normal web signup -> approved, risk none.
	d := EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:             "email",
		HasClientWebFlow:      true,
		BrowserFPHash:         "fp1",
		BrowserFPAccountCount: 1,
		ClientIP:              "1.2.3.4",
		IPAccountCount:        1,
	})
	require.Equal(t, GiftActivationStatusApproved, d.NextStatus)
	require.Equal(t, GiftRiskLevelNone, d.RiskLevel)
	require.Empty(t, d.Signals)

	// Only Signal A (missing client web flow) -> approved, low risk (cannot reject on telemetry alone).
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:        "email",
		HasClientWebFlow: false,
	})
	require.Equal(t, GiftActivationStatusApproved, d.NextStatus)
	require.Equal(t, GiftRiskLevelLow, d.RiskLevel)
	require.Equal(t, []string{GiftRiskSignalMissingWebFlow}, d.Signals)

	// OAuth registration skips Signal A.
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:        "google",
		HasClientWebFlow: false,
	})
	require.Equal(t, GiftActivationStatusApproved, d.NextStatus)
	require.Empty(t, d.Signals)

	// Only Signal C (same IP burst) -> approved, low risk.
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:        "email",
		HasClientWebFlow: true,
		ClientIP:         "10.0.0.1",
		IPAccountCount:   5,
	})
	require.Equal(t, GiftActivationStatusApproved, d.NextStatus)
	require.Equal(t, []string{GiftRiskSignalSameIPBurst}, d.Signals)

	// Only Signal B (same browser FP >= 3) -> pending_captcha.
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:             "email",
		HasClientWebFlow:      true,
		BrowserFPHash:         "fp-shared",
		BrowserFPAccountCount: 3,
	})
	require.Equal(t, GiftActivationStatusPendingCaptcha, d.NextStatus)
	require.Equal(t, GiftRiskLevelMedium, d.RiskLevel)
	require.Equal(t, []string{GiftRiskSignalSameBrowserFP}, d.Signals)

	// A + C without B -> pending_captcha.
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:        "email",
		HasClientWebFlow: false,
		ClientIP:         "10.0.0.1",
		IPAccountCount:   5,
	})
	require.Equal(t, GiftActivationStatusPendingCaptcha, d.NextStatus)
	require.Equal(t, []string{GiftRiskSignalMissingWebFlow, GiftRiskSignalSameIPBurst}, d.Signals)

	// B + A -> pending_review (high risk).
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:             "email",
		HasClientWebFlow:      false,
		BrowserFPHash:         "fp-shared",
		BrowserFPAccountCount: 3,
	})
	require.Equal(t, GiftActivationStatusPendingReview, d.NextStatus)
	require.Equal(t, GiftRiskLevelHigh, d.RiskLevel)

	// B + C -> pending_review (high risk).
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:             "email",
		HasClientWebFlow:      true,
		BrowserFPHash:         "fp-shared",
		BrowserFPAccountCount: 4,
		ClientIP:              "10.0.0.1",
		IPAccountCount:        6,
	})
	require.Equal(t, GiftActivationStatusPendingReview, d.NextStatus)
	require.Equal(t, GiftRiskLevelHigh, d.RiskLevel)

	// Only D -> pending_review with InviteOnlyReview=true.
	d = EvaluateGiftActivationRisk(cfg, GiftActivationRiskInput{
		EntryType:              "email",
		HasClientWebFlow:       true,
		InviterUserID:          &inviter,
		InviterSharesBrowserFP: true,
	})
	require.Equal(t, GiftActivationStatusPendingReview, d.NextStatus)
	require.True(t, d.InviteOnlyReview)
	require.Equal(t, []string{GiftRiskSignalRelationAnomaly}, d.Signals)
}

func TestHashNormalizedEmail_CanonicalizesAliases(t *testing.T) {
	h1 := HashNormalizedEmail("User.Name+promo1@gmail.com")
	h2 := HashNormalizedEmail("username@googlemail.com")
	h3 := HashNormalizedEmail("  USERNAME@GMAIL.COM ")
	require.NotEmpty(t, h1)
	require.Equal(t, h1, h2)
	require.Equal(t, h1, h3)

	h4 := HashNormalizedEmail("alice+tag@example.com")
	h5 := HashNormalizedEmail("alice@example.com")
	require.Equal(t, h4, h5)
}

func TestGiftActivationService_OldUserCutoffAndWhitelist(t *testing.T) {
	startAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	cfg := CampaignActivationConfig{
		Enabled:                  true,
		CampaignStartAt:          &startAt,
		RequireQQGroupActivation: true,
		WhitelistedGroups: []QQWhitelistGroup{
			{GroupOpenID: "OFFICIAL_G1", GroupNumber: "123456", Name: "官方1群", Active: true},
			{GroupOpenID: "DISABLED_G2", GroupNumber: "654321", Name: "已满群", Active: false},
		},
		ActivationWindowHours: 72,
	}
	rawCfg, _ := json.Marshal(cfg)
	settingRepo := &stubActivationSettingRepo{values: map[string]string{
		SettingKeyGiftActivationConfig: string(rawCfg),
		SettingKeyQQBotEnabled:         "true",
		SettingKeyQQBotAppID:           "11111111",
		SettingKeyQQBotAppSecret:       "secret",
	}}
	repo := &stubGiftActivationRepo{}
	svc := NewGiftActivationService(repo, settingRepo, nil, &config.Config{RunMode: config.RunModeStandard})
	svc.captchaVerifier = &stubGiftCaptchaVerifier{fp: "fp-123"}
	svc.now = func() time.Time { return now }

	// 1. Legacy user created before CampaignStartAt is completely blocked and hidden.
	legacyUser := &User{ID: 1, Email: "old@example.com", CreatedAt: startAt.Add(-time.Second)}
	st, err := svc.GetUserActivationStatus(context.Background(), legacyUser)
	require.NoError(t, err)
	require.True(t, st.IsLegacyUser)
	require.False(t, st.Eligible)
	require.False(t, st.CanGenerateCode)
	_, err = svc.CreateActivationCode(context.Background(), legacyUser)
	require.ErrorIs(t, err, ErrGiftActivationLegacyUser)

	// 2. Newcomer user created >= CampaignStartAt is eligible and can generate short code.
	newUser := &User{ID: 2, Email: "new@example.com", CreatedAt: startAt.Add(time.Hour)}
	st, err = svc.GetUserActivationStatus(context.Background(), newUser)
	require.NoError(t, err)
	require.False(t, st.IsLegacyUser)
	require.True(t, st.Eligible)
	require.True(t, st.CanGenerateCode)
	require.Len(t, st.WhitelistedGroups, 1)
	require.Equal(t, "123456", st.WhitelistedGroups[0].GroupNumber)

	code, err := svc.CreateActivationCode(context.Background(), newUser)
	require.NoError(t, err)
	require.Len(t, code.Code, 8)
	require.Equal(t, giftActivationCodeHash("11111111", code.Code), repo.lastCode)

	// 3. Private chat (C2C) activation rejected.
	_, err = svc.RedeemQQGroupActivation(context.Background(), "11111111", qqbot.SceneC2C, "", "U1", "", code.Code)
	require.ErrorIs(t, err, ErrGiftActivationGroupOnly)

	// 4. Stranger / disabled group rejected.
	_, err = svc.RedeemQQGroupActivation(context.Background(), "11111111", qqbot.SceneGroup, "STRANGER_G", "U1", "", code.Code)
	require.ErrorIs(t, err, ErrGiftActivationGroupNotWhitelisted)
	_, err = svc.RedeemQQGroupActivation(context.Background(), "11111111", qqbot.SceneGroup, "DISABLED_G2", "U1", "", code.Code)
	require.ErrorIs(t, err, ErrGiftActivationGroupNotWhitelisted)

	// 5. Active whitelisted group succeeds.
	rec, err := svc.RedeemQQGroupActivation(context.Background(), "11111111", qqbot.SceneGroup, "OFFICIAL_G1", "U1", "UNION1", code.Code)
	require.NoError(t, err)
	require.Equal(t, GiftActivationStatusApproved, rec.Status)

	// 6. Private-bot mode (empty WhitelistedGroups): UpdateConfig succeeds without
	// whitelist entries, accepts any group chat, and still rejects private DMs.
	savedCfg, err := svc.UpdateConfig(context.Background(), CampaignActivationConfig{
		Enabled:                  true,
		CampaignStartAt:          &startAt,
		RequireQQGroupActivation: true,
		WhitelistedGroups:        nil,
		ActivationWindowHours:    72,
	})
	require.NoError(t, err)
	require.Empty(t, savedCfg.WhitelistedGroups)
	_, err = svc.RedeemQQGroupActivation(context.Background(), "11111111", qqbot.SceneC2C, "", "U2", "", code.Code)
	require.ErrorIs(t, err, ErrGiftActivationGroupOnly)
	rec2, err := svc.RedeemQQGroupActivation(context.Background(), "11111111", qqbot.SceneGroup, "ANY_OWNER_GROUP", "U2", "UNION2", code.Code)
	require.NoError(t, err)
	require.Equal(t, GiftActivationStatusApproved, rec2.Status)
}

func TestQQBotService_AppIDChangeGuardAndCmdActivate(t *testing.T) {
	startAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	actCfg := CampaignActivationConfig{
		Enabled:                  true,
		CampaignStartAt:          &startAt,
		RequireQQGroupActivation: true,
		WhitelistedGroups: []QQWhitelistGroup{
			{GroupOpenID: "G1", GroupNumber: "10001", Name: "官方群", Active: true},
		},
	}
	rawCfg, _ := json.Marshal(actCfg)

	s, _ := newQQBotTestService(true)
	settingRepo := &stubActivationSettingRepo{values: map[string]string{
		SettingKeyQQBotEnabled:         "true",
		SettingKeyQQBotAppID:           "11111111",
		SettingKeyQQBotAppSecret:       "secret",
		SettingKeyGiftActivationConfig: string(rawCfg),
	}}
	s.settingRepo = settingRepo
	actSvc := NewGiftActivationService(&stubGiftActivationRepo{}, settingRepo, nil, &config.Config{RunMode: config.RunModeStandard})
	s.SetGiftActivationService(actSvc)

	// Changing AppID while newcomer activation is enabled must be rejected.
	_, err := s.UpdateConfig(context.Background(), QQBotConfigUpdate{
		Enabled: true,
		AppID:   "22222222",
	})
	require.ErrorIs(t, err, ErrQQBotAppIDChangeRequiresPause)

	// /激活 in C2C is rejected with neutral group-only guidance.
	cfg, _ := s.loadConfig(context.Background())
	c2cMsg := &qqbot.Message{Scene: qqbot.SceneC2C, MsgID: "m1", UserOpenID: "U1", Content: "/激活 ABCD2345", Addressed: true}
	reply := s.HandleCommand(context.Background(), cfg, c2cMsg)
	require.Contains(t, reply.Text, "官方指定 QQ 群")

	// /激活 in whitelisted group succeeds with neutral message reminding /绑定 is separate.
	grpMsg := qqbotGroupMsg("/激活 ABCD2345")
	reply = s.HandleCommand(context.Background(), cfg, grpMsg)
	require.Contains(t, reply.Text, "激活成功")
	require.Contains(t, reply.Text, "/绑定")
	require.False(t, strings.Contains(reply.Text, "$50"), "group reply must not leak bonus amounts")
}
