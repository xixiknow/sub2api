package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot/render"
	"github.com/lib/pq"
)

const (
	SettingKeyQQBotEnabled   = "qqbot_enabled"
	SettingKeyQQBotAppID     = "qqbot_app_id"
	SettingKeyQQBotAppSecret = "qqbot_app_secret"

	SettingKeyQQBotPoster = "qqbot_poster"

	// Fast commands share qqbotFastSlots; a message waits up to qqbotFastWait for a slot.
	qqbotFastSlots     = 32
	qqbotActivateSlots = 64
	qqbotFastWait      = 20 * time.Second
	qqbotFastTimeout   = 45 * time.Second

	qqbotBindCodeTTL = 10 * time.Minute
	qqbotBindCodeLen = 8
)

var (
	ErrQQBotDisabled       = infraerrors.NotFound("QQBOT_DISABLED", "QQ bot is not enabled")
	ErrQQBotBadSignature   = infraerrors.Unauthorized("QQBOT_BAD_SIGNATURE", "invalid QQ bot signature")
	ErrQQBotBadPayload     = infraerrors.BadRequest("QQBOT_BAD_PAYLOAD", "invalid QQ bot payload")
	ErrQQBotBindingMissing = infraerrors.NotFound("QQBOT_BINDING_NOT_FOUND", "QQ binding not found")
	ErrQQBotAlreadyBound   = infraerrors.Conflict("QQBOT_ALREADY_BOUND", "account is already bound to a QQ; unbind first")
	ErrQQBotTooFrequent    = infraerrors.TooManyRequests("QQBOT_TOO_FREQUENT", "too many requests, please retry later")

	errQQBotBindCodeInvalid = errors.New("qqbot bind code invalid or expired")
	errQQBotBindConflict    = errors.New("qqbot binding conflict")
)

// QQBotConfig is the admin configuration. Secrets are never returned to clients.
type QQBotConfig struct {
	Enabled   bool
	AppID     string
	AppSecret string
}

// QQBotConfigView is the admin-facing view (secrets masked).
type QQBotConfigView struct {
	Enabled          bool   `json:"enabled"`
	AppID            string `json:"app_id"`
	SecretConfigured bool   `json:"secret_configured"`

	Poster PosterSettings `json:"poster"`
}

// QQBotConfigUpdate updates the config; empty secrets keep the stored values.
type QQBotConfigUpdate struct {
	Enabled   bool   `json:"enabled"`
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"`

	Poster *PosterSettings `json:"poster"`
}

// QQBotBinding is a user's QQ binding as shown on the profile page.
type QQBotBinding struct {
	Enabled   bool       `json:"enabled"` // bot configured and switched on
	Bound     bool       `json:"bound"`
	OpenID    string     `json:"openid,omitempty"` // masked
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

// QQBotService handles the QQ bot webhook and chat commands.
type QQBotService struct {
	db             *sql.DB
	settingRepo    SettingRepository
	settings       *SettingService
	userRepo       UserRepository
	groupRepo      GroupRepository
	checkin        *CheckinService
	monitor        *ChannelMonitorService
	affiliate      *AffiliateService
	giftActivation *GiftActivationService

	configMu  sync.Mutex
	clientMu  sync.Mutex
	clientKey string
	client    *qqbot.Client

	dedup       *ttlSet
	limiter     *ttlCounter
	images      *imageCache
	sem         chan struct{} // fast command slots
	activateSem chan struct{} // higher-priority slots dedicated to /激活
	poster      *posterPipeline
	now         func() time.Time

	// The hooks below are replaced in tests.
	send          func(ctx context.Context, cfg QQBotConfig, m *qqbot.Message, r botReply)
	invitePlanner func(ctx context.Context, cfg QQBotConfig, m *qqbot.Message, alias string) (*invitePlan, string)
	renderPoster  func(in render.PosterInput) ([]byte, error)
}

func NewQQBotService(
	db *sql.DB,
	settingRepo SettingRepository,
	settings *SettingService,
	userRepo UserRepository,
	groupRepo GroupRepository,
	checkin *CheckinService,
	monitor *ChannelMonitorService,
	affiliate *AffiliateService,
) *QQBotService {
	s := &QQBotService{
		db: db, settingRepo: settingRepo, settings: settings, userRepo: userRepo,
		groupRepo: groupRepo, checkin: checkin, monitor: monitor,
		affiliate:   affiliate,
		dedup:       newTTLSet(10 * time.Minute),
		limiter:     newTTLCounter(time.Minute),
		images:      &imageCache{},
		sem:         make(chan struct{}, qqbotFastSlots),
		activateSem: make(chan struct{}, qqbotActivateSlots),
		poster:      newPosterPipeline(),
		now:         time.Now,
	}
	s.send = s.sendReply
	s.invitePlanner = s.buildInvitePlan
	s.renderPoster = func(in render.PosterInput) ([]byte, error) { return render.RenderPosterJPEG(in, posterJPEGQuality) }
	return s
}

func (s *QQBotService) SetGiftActivationService(svc *GiftActivationService) {
	if s != nil {
		s.giftActivation = svc
	}
}

// ---- config ----

func (s *QQBotService) loadConfig(ctx context.Context) (QQBotConfig, error) {
	v, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyQQBotEnabled, SettingKeyQQBotAppID, SettingKeyQQBotAppSecret,
	})
	if err != nil {
		return QQBotConfig{}, err
	}
	cfg := QQBotConfig{
		Enabled:   v[SettingKeyQQBotEnabled] == "true",
		AppID:     strings.TrimSpace(v[SettingKeyQQBotAppID]),
		AppSecret: strings.TrimSpace(v[SettingKeyQQBotAppSecret]),
	}
	return cfg, nil
}

func (c QQBotConfig) ready() bool { return c.Enabled && c.AppID != "" && c.AppSecret != "" }

func (c QQBotConfig) view(p PosterSettings) *QQBotConfigView {
	return &QQBotConfigView{
		Enabled: c.Enabled, AppID: c.AppID, SecretConfigured: c.AppSecret != "",
		Poster: p,
	}
}

func (s *QQBotService) GetConfig(ctx context.Context) (*QQBotConfigView, error) {
	cfg, err := s.loadConfig(ctx)
	if err != nil {
		return nil, err
	}
	p, err := s.posterSettings(ctx)
	if err != nil {
		return nil, err
	}
	return cfg.view(p), nil
}

func (s *QQBotService) UpdateConfig(ctx context.Context, in QQBotConfigUpdate) (*QQBotConfigView, error) {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	appID := strings.TrimSpace(in.AppID)
	if len(appID) > 64 {
		return nil, infraerrors.BadRequest("QQBOT_BAD_APPID", "AppID is too long")
	}
	current, err := s.loadConfig(ctx)
	if err != nil {
		return nil, err
	}
	if current.AppID != "" && appID != current.AppID && s.giftActivation != nil && s.giftActivation.IsActivationEnabled(ctx) {
		return nil, ErrQQBotAppIDChangeRequiresPause
	}
	secret := strings.TrimSpace(in.AppSecret)
	if in.Enabled && (appID == "" || (secret == "" && current.AppSecret == "")) {
		return nil, infraerrors.BadRequest("QQBOT_INCOMPLETE", "AppID and AppSecret are required to enable the QQ bot")
	}
	updates := map[string]string{
		SettingKeyQQBotEnabled: strconv.FormatBool(in.Enabled),
		SettingKeyQQBotAppID:   appID,
	}
	if secret != "" {
		updates[SettingKeyQQBotAppSecret] = secret
	}
	if in.Poster != nil {
		raw, err := s.preparePosterSettings(ctx, *in.Poster)
		if err != nil {
			return nil, err
		}
		updates[SettingKeyQQBotPoster] = raw
	}
	if err := s.settingRepo.SetMultiple(ctx, updates); err != nil {
		return nil, err
	}
	return s.GetConfig(ctx)
}

// clientFor reuses one client (and its cached access token) per credential pair.
func (s *QQBotService) clientFor(cfg QQBotConfig) *qqbot.Client {
	key := cfg.AppID + "\x00" + cfg.AppSecret
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	if s.client == nil || s.clientKey != key {
		s.client, s.clientKey = qqbot.NewClient(cfg.AppID, cfg.AppSecret), key
	}
	return s.client
}

// ---- webhook ----

// HandleWebhook verifies and handles one callback. It returns the JSON body to
// write back: the validation answer for op=13, an ACK otherwise. Commands are
// processed asynchronously because QQ expects the callback to return quickly.
func (s *QQBotService) HandleWebhook(ctx context.Context, signature, timestamp string, body []byte) (any, error) {
	cfg, err := s.loadConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.ready() {
		return nil, ErrQQBotDisabled
	}
	signer, err := qqbot.NewSigner(cfg.AppSecret)
	if err != nil {
		return nil, ErrQQBotDisabled
	}
	var p qqbot.Payload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, ErrQQBotBadPayload
	}
	if p.Op == qqbot.OpValidation {
		var req qqbot.ValidationRequest
		if err := json.Unmarshal(p.D, &req); err != nil || req.PlainToken == "" {
			return nil, ErrQQBotBadPayload
		}
		return qqbot.ValidationResponse{PlainToken: req.PlainToken, Signature: signer.SignValidation(req.EventTs, req.PlainToken)}, nil
	}
	if err := signer.Verify(signature, timestamp, body); err != nil {
		return nil, ErrQQBotBadSignature
	}
	ack := map[string]int{"op": qqbot.OpHTTPCallbackAck, "d": 0}
	if p.Op != qqbot.OpDispatch {
		return ack, nil
	}
	if p.ID != "" && !s.dedup.add(p.ID) {
		return ack, nil // QQ re-delivery
	}
	msg, ok, err := qqbot.ParseMessage(&p)
	if err != nil || !ok || msg.FromBot || msg.UserOpenID == "" || msg.ReplyTarget() == "" {
		return ack, nil
	}
	if !msg.Addressed && !isSlashCommand(msg.Content) {
		return ack, nil // ordinary group chatter (full-message mode)
	}
	go s.dispatch(cfg, msg)
	return ack, nil
}

// dispatch runs one command off the webhook goroutine. /邀请 goes to the poster
// pipeline (its own limits); every other command waits for a fast slot instead
// of being dropped when the bot is busy.
func (s *QQBotService) dispatch(cfg QQBotConfig, msg *qqbot.Message) {
	defer func() {
		if r := recover(); r != nil {
			logger.LegacyPrintf("service.qqbot", "[QQBot] panic handling message: %v", r)
		}
	}()
	if cmd, arg := parseQQBotCommand(msg.Content); isInviteCommand(cmd) {
		s.handleInvite(cfg, msg, arg)
		return
	} else if isActivateCommand(cmd) {
		slotPool := s.activateSem
		if slotPool == nil {
			slotPool = s.sem
		}
		wait := time.NewTimer(qqbotFastWait)
		defer wait.Stop()
		select {
		case slotPool <- struct{}{}:
		case <-wait.C:
			logger.LegacyPrintf("service.qqbot", "[QQBot] no free activate slot after %s, dropping message %s", qqbotFastWait, msg.MsgID)
			return
		}
		defer func() { <-slotPool }()
		ctx, cancel := context.WithTimeout(context.Background(), qqbotFastTimeout)
		defer cancel()
		if r := s.HandleCommand(ctx, cfg, msg); r.Text != "" || len(r.Image) > 0 {
			s.send(ctx, cfg, msg, r)
		}
		return
	}
	wait := time.NewTimer(qqbotFastWait)
	defer wait.Stop()
	select {
	case s.sem <- struct{}{}:
	case <-wait.C:
		logger.LegacyPrintf("service.qqbot", "[QQBot] no free slot after %s, dropping message %s", qqbotFastWait, msg.MsgID)
		return
	}
	defer func() { <-s.sem }()
	ctx, cancel := context.WithTimeout(context.Background(), qqbotFastTimeout)
	defer cancel()
	if r := s.HandleCommand(ctx, cfg, msg); r.Text != "" || len(r.Image) > 0 {
		s.send(ctx, cfg, msg, r)
	}
}

// isSlashCommand reports whether a group message without @ is meant for the bot.
func isSlashCommand(content string) bool {
	return strings.HasPrefix(content, "/") || strings.HasPrefix(content, "／")
}

// botReply is either text, or an image whose Text is sent only when the image
// is missing or fails to send.
type botReply struct {
	Text  string
	Image []byte
}

// sendReply sends one passive reply; each send takes the message's next msg_seq.
func (s *QQBotService) sendReply(ctx context.Context, cfg QQBotConfig, m *qqbot.Message, r botReply) {
	client := s.clientFor(cfg)
	if len(r.Image) > 0 {
		fileInfo, err := client.UploadImage(ctx, m, r.Image)
		if err == nil {
			if err = client.SendReply(ctx, m, m.NextSeq(), qqbot.Reply{FileInfo: fileInfo}); err == nil {
				return
			}
		}
		logger.LegacyPrintf("service.qqbot", "[QQBot] image reply failed, falling back to text: %v", err)
	}
	if r.Text == "" {
		return
	}
	if err := client.SendReply(ctx, m, m.NextSeq(), qqbot.Reply{Text: r.Text}); err != nil {
		logger.LegacyPrintf("service.qqbot", "[QQBot] send reply failed: %v", err)
	}
}

// ---- bindings ----

func (s *QQBotService) bindingUser(ctx context.Context, appID, openid string) (int64, error) {
	var uid int64
	err := s.db.QueryRowContext(ctx, `SELECT user_id FROM qqbot_bindings WHERE app_id=$1 AND openid=$2`, appID, openid).Scan(&uid)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrQQBotBindingMissing
	}
	return uid, err
}

// GetUserBinding returns the binding of a site user (for the profile page).
func (s *QQBotService) GetUserBinding(ctx context.Context, userID int64) (*QQBotBinding, error) {
	cfg, err := s.loadConfig(ctx)
	if err != nil {
		return nil, err
	}
	var openid string
	var created time.Time
	err = s.db.QueryRowContext(ctx, `SELECT openid, created_at FROM qqbot_bindings WHERE app_id=$1 AND user_id=$2`, cfg.AppID, userID).Scan(&openid, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return &QQBotBinding{Enabled: cfg.ready()}, nil
	}
	if err != nil {
		return nil, err
	}
	return &QQBotBinding{Enabled: cfg.ready(), Bound: true, OpenID: maskMiddle(openid), CreatedAt: &created}, nil
}

// QQBotBindCode is a freshly generated one-time binding code.
type QQBotBindCode struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

// CreateBindCode issues a one-time code the logged-in user sends to the bot as
// "/绑定 <code>". Only the hash is stored; a new code replaces older ones.
func (s *QQBotService) CreateBindCode(ctx context.Context, userID int64) (*QQBotBindCode, error) {
	cfg, err := s.loadConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.ready() {
		return nil, ErrQQBotDisabled
	}
	if s.limiter.incr("code:"+strconv.FormatInt(userID, 10)) > qqbotBindLimitPerMinute {
		return nil, ErrQQBotTooFrequent
	}
	var existing int
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM qqbot_bindings WHERE app_id=$1 AND user_id=$2`, cfg.AppID, userID).Scan(&existing)
	if err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, ErrQQBotAlreadyBound
	}
	code, err := newQQBotBindCode()
	if err != nil {
		return nil, err
	}
	now := s.now()
	expires := now.Add(qqbotBindCodeTTL)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	// Drop this user's previous codes and any expired codes in one go.
	if _, err := tx.ExecContext(ctx, `DELETE FROM qqbot_bind_codes WHERE user_id=$1 OR expires_at<=$2`, userID, now); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO qqbot_bind_codes (app_id, user_id, code_hash, expires_at, created_at) VALUES ($1,$2,$3,$4,$5)`,
		cfg.AppID, userID, qqbotBindCodeHash(cfg.AppID, code), expires, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &QQBotBindCode{Code: code, ExpiresAt: expires}, nil
}

// consumeBindCode atomically redeems a code for openid and appends permanent history.
// It returns errQQBotBindCodeInvalid for unknown/expired/used codes and
// errQQBotBindConflict when the account is already bound to another QQ.
func (s *QQBotService) consumeBindCode(ctx context.Context, cfg QQBotConfig, code, openid, unionOpenID, groupOpenID string, scene qqbot.Scene) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	now := s.now()
	var uid int64
	err = tx.QueryRowContext(ctx,
		`DELETE FROM qqbot_bind_codes WHERE app_id=$1 AND code_hash=$2 AND expires_at>$3 RETURNING user_id`,
		cfg.AppID, qqbotBindCodeHash(cfg.AppID, code), now).Scan(&uid)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errQQBotBindCodeInvalid
	}
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO qqbot_bindings (app_id, openid, user_id, scene, created_at) VALUES ($1,$2,$3,$4,$5)`,
		cfg.AppID, openid, uid, string(scene), now); err != nil {
		if isUniqueViolation(err) {
			// Only reachable through a race (both sides are checked before);
			// the rollback leaves the code valid until it expires.
			return 0, errQQBotBindConflict
		}
		return 0, err
	}
	// Permanent binding history (never deleted on /unbind) for old-account QQ dedup.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO qqbot_binding_history (app_id, qq_openid, union_openid, user_id, user_created_at, scene, group_openid, bound_at)
		SELECT $1, $2, $3, u.id, u.created_at, $4, $5, $6
		FROM users u WHERE u.id = $7
	`, cfg.AppID, openid, strings.TrimSpace(unionOpenID), string(scene), strings.TrimSpace(groupOpenID), now, uid); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return uid, nil
}

// qqbotBindCodeAlphabet omits look-alike characters (0/O, 1/I/L).
const qqbotBindCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func newQQBotBindCode() (string, error) {
	buf := make([]byte, qqbotBindCodeLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, qqbotBindCodeLen)
	n := len(qqbotBindCodeAlphabet)
	limit := 256 - 256%n // reject values that would bias the modulo
	for i := 0; i < qqbotBindCodeLen; {
		if int(buf[i]) >= limit {
			if _, err := rand.Read(buf[i : i+1]); err != nil {
				return "", err
			}
			continue
		}
		out[i] = qqbotBindCodeAlphabet[int(buf[i])%n]
		i++
	}
	return string(out), nil
}

// normalizeQQBotBindCode accepts "abcd-2345", "ABCD 2345" etc.
func normalizeQQBotBindCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if r == '-' || r == ' ' || r == '　' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func validQQBotBindCode(code string) bool {
	if len(code) != qqbotBindCodeLen {
		return false
	}
	for i := 0; i < len(code); i++ {
		if !strings.ContainsRune(qqbotBindCodeAlphabet, rune(code[i])) {
			return false
		}
	}
	return true
}

func qqbotBindCodeHash(appID, code string) string {
	sum := sha256.Sum256([]byte("qqbot-bind:" + appID + ":" + code))
	return hex.EncodeToString(sum[:])
}

// UnbindUser removes a site user's QQ binding (profile page) without clearing binding history.
func (s *QQBotService) UnbindUser(ctx context.Context, userID int64) error {
	cfg, err := s.loadConfig(ctx)
	if err != nil {
		return err
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM qqbot_bindings WHERE app_id=$1 AND user_id=$2`, cfg.AppID, userID); err != nil {
		return err
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE qqbot_binding_history SET unbound_at=$3 WHERE app_id=$1 AND user_id=$2 AND unbound_at IS NULL`, cfg.AppID, userID, s.now())
	return nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}

// qqbotCheckinHash is the synthetic per-day fingerprint for bot check-ins:
// the QQ binding replaces the web captcha, and the daily (user, date) limit still applies.
func qqbotCheckinHash(userID int64, openid string, day time.Time) string {
	sum := sha256.Sum256([]byte("qqbot:" + day.Format("2006-01-02") + ":" + openid + ":" + strconv.FormatInt(userID, 10)))
	return hex.EncodeToString(sum[:])
}
