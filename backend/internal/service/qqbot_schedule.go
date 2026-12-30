package service

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot/render"
)

// Order is editorial priority. Schedule times are Unix seconds, independent
// of the server's time zone. An absent poster update preserves all settings.
type PosterSettings struct {
	Promotions  bool             `json:"promotions"`
	Decorations bool             `json:"decorations"`
	Campaigns   []PosterCampaign `json:"campaigns"`
	Holidays    []PosterHoliday  `json:"holidays"`
	LogoPNG     string           `json:"logo_png,omitempty"`
}
type PosterWindow struct {
	ID    string `json:"id"`
	Start int64  `json:"start"`
	End   int64  `json:"end"`
}
type PosterCampaign struct {
	PosterWindow
	Name        string `json:"name"`
	Alias       string `json:"alias"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	Scope       string `json:"scope"`
	State       string `json:"state"`
}
type PosterHoliday struct {
	PosterWindow
	Theme     string `json:"theme"`
	Enabled   bool   `json:"enabled"`
	Intensity int    `json:"intensity"`
}
type posterRecord struct {
	PosterSettings
	// Never silently redirect a command copied from an old chat to a new campaign.
	Aliases    map[string]string `json:"aliases"`
	LogoSource string            `json:"logo_source,omitempty"`
}

func (w PosterWindow) active(at int64) bool { return w.Start <= at && at < w.End }
func (a PosterCampaign) caption() string {
	return a.Name + "  /  截至 " + time.Unix(a.End, 0).In(checkinZone).Format("2006.01.02 15:04")
}
func (a PosterCampaign) eligible(at int64, site bool) bool {
	return a.State == "live" && a.active(at) && (a.Scope == "all" || site && a.Scope == "site" || !site && a.Scope == "personal")
}

var posterAlias = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9_-]{1,12}$`)

func posterError(msg string) error { return infraerrors.BadRequest("QQBOT_POSTER_INVALID", msg) }

func (p PosterSettings) validate() error {
	if len(p.Campaigns) > 50 || len(p.Holidays) > 50 {
		return posterError("活动或节日排期最多各 50 条")
	}
	if p.LogoPNG != "" && (len(p.LogoPNG) > 256<<10 || !strings.HasPrefix(p.LogoPNG, "data:image/png;base64,") || render.DecodeImage([]byte(p.LogoPNG)) == nil) {
		return posterError("海报 Logo 无法读取")
	}
	ids := map[string]bool{}
	valid := func(w PosterWindow) bool {
		if w.ID == "" || len(w.ID) > 64 || ids[w.ID] || w.Start <= 0 || w.End <= w.Start || w.End > 253402300799 {
			return false
		}
		ids[w.ID] = true
		return true
	}
	aliases := map[string]bool{"常规": true}
	for i, a := range p.Campaigns {
		prefix := fmt.Sprintf("活动 %d：", i+1)
		if !valid(a.PosterWindow) {
			return posterError(prefix + "请检查时间范围和编号")
		}
		if a.Scope != "all" && a.Scope != "personal" && a.Scope != "site" {
			return posterError(prefix + "请选择展示范围")
		}
		if a.State != "draft" && a.State != "live" && a.State != "paused" {
			return posterError(prefix + "发布状态无效")
		}
		alias := strings.ToLower(a.Alias)
		if !posterAlias.MatchString(alias) || aliases[alias] {
			return posterError(prefix + "指令别名需唯一，限 1–12 个中英文、数字、横线或下划线，保留「常规」")
		}
		aliases[alias] = true
		for _, v := range []string{a.Name, a.Title, a.Subtitle, a.Description} {
			if strings.TrimSpace(v) != v || strings.IndexFunc(v, unicode.IsControl) >= 0 || utf8.RuneCountInString(v) > 100 {
				return posterError(prefix + "请输入不超过 100 字的单行文案")
			}
		}
		if a.Name == "" || a.Title == "" || a.Subtitle == "" {
			return posterError(prefix + "请填写活动名和两行海报文案")
		}
		if err := render.ValidatePosterCopy(a.Title, a.Subtitle, a.caption()); err != nil {
			return posterError(prefix + err.Error())
		}
	}
	for i, h := range p.Holidays {
		if !valid(h.PosterWindow) || !render.KnownHoliday(h.Theme) || h.Intensity < 1 || h.Intensity > 3 {
			return posterError(fmt.Sprintf("节日 %d：请检查主题、强度和时间范围", i+1))
		}
	}
	return nil
}

// Fetch only for poster operations, after any wait for a render slot.
func (s *QQBotService) posterRecord(ctx context.Context) (posterRecord, error) {
	v, err := s.settingRepo.GetMultiple(ctx, []string{SettingKeyQQBotPoster})
	if err != nil {
		return posterRecord{}, err
	}
	var p posterRecord
	if raw := v[SettingKeyQQBotPoster]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			return posterRecord{}, err
		}
	}
	if p.Campaigns == nil {
		p.Campaigns = []PosterCampaign{}
	}
	if p.Holidays == nil {
		p.Holidays = []PosterHoliday{}
	}
	return p, nil
}

func (s *QQBotService) posterSettings(ctx context.Context) (PosterSettings, error) {
	p, err := s.posterRecord(ctx)
	p.LogoPNG = ""
	return p.PosterSettings, err
}
func logoSource(raw string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(raw))) }

func (s *QQBotService) preparePosterSettings(ctx context.Context, in PosterSettings) (string, error) {
	if err := in.validate(); err != nil {
		return "", err
	}
	prev, err := s.posterRecord(ctx)
	if err != nil {
		return "", err
	}
	p := posterRecord{PosterSettings: in, Aliases: prev.Aliases}
	if p.Aliases == nil {
		p.Aliases = map[string]string{}
	}
	for _, a := range in.Campaigns {
		alias := strings.ToLower(a.Alias)
		if id := p.Aliases[alias]; id != "" && id != a.ID {
			return "", posterError("该活动别名已经发布过，请使用新别名：" + a.Alias)
		}
		if p.Aliases[alias] != "" && a.State == "draft" {
			return "", posterError("已发布的活动只能暂停，请复制为新草稿")
		}
		for old, id := range p.Aliases {
			if id == a.ID && old != alias {
				return "", posterError("已发布的活动不能修改别名，请复制成新活动")
			}
		}
		if a.State != "draft" {
			p.Aliases[alias] = a.ID
		}
	}
	if in.LogoPNG != "" {
		logo, err := s.settingRepo.GetValue(ctx, SettingKeySiteLogo)
		if err != nil {
			return "", err
		}
		p.LogoSource = logoSource(logo)
	} else {
		p.LogoPNG, p.LogoSource = prev.LogoPNG, prev.LogoSource
	}
	b, err := json.Marshal(p)
	return string(b), err
}

func (p PosterSettings) available(at int64, site bool) []PosterCampaign {
	var list []PosterCampaign
	if p.Promotions {
		for _, a := range p.Campaigns {
			if a.eligible(at, site) {
				list = append(list, a)
			}
		}
	}
	return list
}

func (p PosterSettings) selectFor(in *render.PosterInput, at int64, alias string) (string, bool) {
	if p.Decorations {
		for _, h := range p.Holidays {
			if h.Enabled && h.active(at) && render.KnownHoliday(h.Theme) {
				in.Holiday, in.Intensity = h.Theme, h.Intensity
				break
			}
		}
	}
	if alias == "常规" {
		return "", true
	}
	for _, a := range p.available(at, in.Code == "") {
		if alias == "" || strings.EqualFold(alias, a.Alias) {
			in.Headline, in.Subline, in.Caption = a.Title, a.Subtitle, a.caption()
			return a.ID, true
		}
	}
	return "", alias == ""
}

func (s *QQBotService) posterActivities(ctx context.Context, cfg QQBotConfig, m *qqbot.Message, arg string) string {
	_, site, msg := s.posterIdentity(ctx, cfg, m)
	if msg != "" {
		return msg
	}
	p, err := s.posterSettings(ctx)
	if err != nil {
		return s.internalError("poster activities", err)
	}
	list := p.available(s.now().Unix(), site)
	if len(list) == 0 {
		return "暂无可分享的活动，发送 /邀请 获取常规海报"
	}
	page, _ := strconv.Atoi(arg)
	const perPage = 4
	last := (len(list) + perPage - 1) / perPage
	page = max(1, min(last, page))
	var b strings.Builder
	fmt.Fprintf(&b, "当前可分享的活动（%d/%d，北京时间）", page, last)
	for i := (page - 1) * perPage; i < min(page*perPage, len(list)); i++ {
		a := list[i]
		b.WriteString("\n\n")
		if i == 0 {
			b.WriteString("【主推】")
		}
		b.WriteString(a.caption() + "\n" + a.Title + " · " + a.Subtitle)
		if a.Description != "" {
			b.WriteString("\n" + a.Description)
		}
		b.WriteString("\n/邀请 " + a.Alias)
	}
	if page < last {
		fmt.Fprintf(&b, "\n\n下一页：/活动 %d", page+1)
	}
	return b.String()
}

func (s *QQBotService) posterBrand(ctx context.Context, p posterRecord, uid int64, site bool, frontend string) (render.PosterInput, bool) {
	name := strings.TrimSpace(s.settings.GetSiteName(ctx))
	if name == "" || name == "Sub2API" {
		name = "Stable AI"
	}
	domain := frontend
	if u, err := url.Parse(frontend); err == nil && u.Host != "" {
		domain = u.Host
	}
	identity := "user:" + strconv.FormatInt(uid, 10)
	if site {
		identity = "site"
	}
	sum := sha256.Sum256([]byte("qq-poster:v1:" + domain + ":" + identity))
	logo, _ := s.settingRepo.GetValue(ctx, SettingKeySiteLogo)
	in := render.PosterInput{SiteName: name, Domain: domain, Logo: render.DecodeImage([]byte(logo)), Seed: binary.BigEndian.Uint64(sum[:8])}
	if in.Logo == nil && logo != "" && p.LogoPNG != "" && p.LogoSource == logoSource(logo) {
		in.Logo = render.DecodeImage([]byte(p.LogoPNG))
	}
	if name != "Stable AI" {
		subtitle, _ := s.settingRepo.GetValue(ctx, SettingKeySiteSubtitle)
		in.Headline = "欢迎加入"
		in.Subline = name
		in.Caption = firstNonEmpty(strings.TrimSpace(subtitle), "主流 AI 模型一站直连，按量计费")
	}
	return in, logo != "" && in.Logo == nil
}

type PosterPreview struct {
	Poster     PosterSettings `json:"poster"`
	Site       bool           `json:"site"`
	At         int64          `json:"at"`
	Sample     int            `json:"sample"`
	CampaignID string         `json:"campaign_id"`
	HolidayID  string         `json:"holiday_id"`
}
type PosterPreviewResult struct {
	Image        []byte `json:"image"`
	CampaignID   string `json:"campaign_id"`
	Theme        string `json:"theme"`
	LogoFallback bool   `json:"logo_fallback"`
}

func (s *QQBotService) PreviewPoster(ctx context.Context, req PosterPreview) (*PosterPreviewResult, error) {
	if err := req.Poster.validate(); err != nil {
		return nil, err
	}
	select {
	case s.poster.renderSlots <- struct{}{}:
		defer func() { <-s.poster.renderSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	rec, err := s.posterRecord(ctx)
	if err != nil {
		return nil, err
	}
	if req.Poster.LogoPNG != "" {
		raw, _ := s.settingRepo.GetValue(ctx, SettingKeySiteLogo)
		rec.LogoSource, rec.LogoPNG = logoSource(raw), req.Poster.LogoPNG
	}
	in, warn := s.posterBrand(ctx, rec, 0, req.Site, s.settings.GetFrontendURL(ctx))
	in.Link = "https://example.invalid"
	if !req.Site {
		in.Code = "K7Q2XM"
		in.Link += "/register?aff=" + in.Code
	}
	in.Seed = uint64(max(0, req.Sample))
	if in.Domain == "" {
		in.Domain = "example.invalid"
	}
	if req.At == 0 {
		req.At = s.now().Unix()
	}
	// Explicit single-item previews may include drafts and out-of-window dates.
	id, _ := req.Poster.selectFor(&in, req.At, "")
	if req.CampaignID != "" {
		for _, a := range req.Poster.Campaigns {
			if a.ID == req.CampaignID {
				id = a.ID
				in.Headline, in.Subline, in.Caption = a.Title, a.Subtitle, a.caption()
			}
		}
	}
	if req.HolidayID != "" {
		for _, h := range req.Poster.Holidays {
			if h.ID == req.HolidayID {
				in.Holiday, in.Intensity = h.Theme, h.Intensity
			}
		}
	}
	jpg, err := s.renderPoster(in)
	if err != nil {
		return nil, err
	}
	return &PosterPreviewResult{Image: jpg, CampaignID: id, Theme: in.Holiday, LogoFallback: warn}, nil
}
