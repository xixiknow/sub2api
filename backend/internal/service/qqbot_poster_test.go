package service

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot/render"
)

type posterRecorder struct {
	mu      sync.Mutex
	replies map[string][]botReply // by msg id
}

func (r *posterRecorder) send(_ context.Context, _ QQBotConfig, m *qqbot.Message, rep botReply) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.replies[m.MsgID] = append(r.replies[m.MsgID], rep)
}

func (r *posterRecorder) get(id string) []botReply {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]botReply(nil), r.replies[id]...)
}

func newPosterTestService() (*QQBotService, *posterRecorder) {
	s, _ := newQQBotTestService(true)
	rec := &posterRecorder{replies: map[string][]botReply{}}
	s.send = rec.send
	s.invitePlanner = func(_ context.Context, _ QQBotConfig, m *qqbot.Message, alias string) (*invitePlan, string) {
		return &invitePlan{poster: render.PosterInput{Code: m.UserOpenID, Headline: alias}, after: "stats", fallback: "fallback"}, ""
	}
	s.renderPoster = func(in render.PosterInput) ([]byte, error) { return []byte(in.Code + ":" + in.Headline), nil }
	return s, rec
}

var posterTestCfg = QQBotConfig{Enabled: true, AppID: "a", AppSecret: "b"}

func posterMsg(user, id string) *qqbot.Message {
	return &qqbot.Message{Scene: qqbot.SceneGroup, MsgID: id, GroupOpenID: "G", UserOpenID: user, Content: "/邀请"}
}

func hasImage(reps []botReply) bool {
	for _, r := range reps {
		if len(r.Image) > 0 {
			return true
		}
	}
	return false
}

func TestQQBotInviteConcurrentBurst(t *testing.T) {
	s, rec := newPosterTestService()
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := fmt.Sprintf("U%d", i)
			s.handleInvite(posterTestCfg, posterMsg(id, id), "新春")
		}()
	}
	wg.Wait()
	for i := range 100 {
		id := fmt.Sprintf("U%d", i)
		if got := rec.get(id); len(got) != 2 || string(got[0].Image) != id+":新春" {
			t.Fatalf("bad result for %s: %+v", id, got)
		}
	}
	if s.poster.depth() != 0 {
		t.Fatal("queue not drained")
	}
}

func TestQQBotInviteDuplicateAndRefresh(t *testing.T) {
	s, rec := newPosterTestService()
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	orig := s.renderPoster
	s.renderPoster = func(in render.PosterInput) ([]byte, error) {
		close(started)
		<-release
		return orig(in)
	}
	go func() { defer close(done); s.handleInvite(posterTestCfg, posterMsg("U", "A"), "") }()
	<-started
	s.handleInvite(posterTestCfg, posterMsg("U", "B"), "")
	close(release)
	<-done
	if !hasImage(rec.get("A")) || !strings.Contains(rec.get("B")[0].Text, "正在生成") {
		t.Fatal("duplicate not suppressed")
	}
	s.renderPoster = orig
	m := posterMsg("U", "C")
	m.Content = "/邀请 新春"
	s.dispatch(posterTestCfg, m)
	if string(rec.get("C")[0].Image) != "U:新春" {
		t.Fatal("explicit command must not reuse the last image")
	}
	s.renderPoster = func(render.PosterInput) ([]byte, error) { return nil, fmt.Errorf("render failed") }
	s.handleInvite(posterTestCfg, posterMsg("U", "D"), "")
	if r := rec.get("D"); len(r) != 1 || r[0].Text != "fallback" {
		t.Fatal("missing failure reply")
	}
}

func TestUserInviteRules(t *testing.T) {
	d := &AffiliateDetail{EffectiveLevelRates: []AffiliateLevelRateRule{
		{Level: 1, RatePercent: 10, Unlocked: true},
		{Level: 2, RatePercent: 3, Unlocked: true},
		{Level: 3, RatePercent: 0, Unlocked: false, UnlockInviteCount: 10},
	}}
	got := userInviteRules(d, []float64{10, 3, 1.5})
	want := []string{"好友充值消费，你得 10% 返利", "二级好友消费，你再得 3%", "有效邀请满 10 人，解锁三级返利 1.5%"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("rules = %q", got)
	}
	if got := userInviteRules(&AffiliateDetail{}, nil); len(got) != 1 {
		t.Fatalf("empty rules should still have the balance hint: %q", got)
	}
}

func TestQQBotPosterSchedule(t *testing.T) {
	p := PosterSettings{Promotions: true, Decorations: true,
		Campaigns: []PosterCampaign{
			{PosterWindow: PosterWindow{"A", 10, 20}, Alias: "春", State: "live", Scope: "all"},
			{PosterWindow: PosterWindow{"B", 10, 30}, Alias: "好友", State: "live", Scope: "personal"},
			{PosterWindow: PosterWindow{"C", 10, 30}, Alias: "官网", State: "live", Scope: "site"},
		},
		Holidays: []PosterHoliday{
			{PosterWindow: PosterWindow{"D", 10, 23}, Enabled: true, Theme: render.Spring, Intensity: 1},
			{PosterWindow: PosterWindow{"E", 20, 25}, Enabled: true, Theme: render.Lantern, Intensity: 2},
		},
	}
	for _, tc := range []struct {
		at                       int64
		code, alias, id, holiday string
		ok                       bool
	}{
		{9, "A", "", "", "", true},
		{10, "A", "", "A", render.Spring, true},
		{19, "A", "好友", "B", render.Spring, true},
		{19, "", "好友", "", render.Spring, false},
		{20, "A", "春", "", render.Spring, false},
		{20, "A", "", "B", render.Spring, true},
		{20, "", "", "C", render.Spring, true},
		{23, "A", "常规", "", render.Lantern, true},
		{25, "A", "", "B", "", true},
		{30, "A", "", "", "", true},
	} {
		in := render.PosterInput{Code: tc.code}
		id, ok := p.selectFor(&in, tc.at, tc.alias)
		if ok != tc.ok || id != tc.id || in.Holiday != tc.holiday {
			t.Errorf("case %+v: got %s %v %s", tc, id, ok, in.Holiday)
		}
	}
}

func (s *qqbotSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	return s.values[key], nil
}

func (s *qqbotSettingRepoStub) SetMultiple(_ context.Context, values map[string]string) error {
	for k, v := range values {
		s.values[k] = v
	}
	return nil
}

func TestQQBotPosterRoundTrip(t *testing.T) {
	s, _ := newQQBotTestService(true)
	p := PosterSettings{Promotions: true, Campaigns: []PosterCampaign{{PosterWindow: PosterWindow{"1", 100, 200}, Name: "新春", Alias: "春", Title: "新春专享", Subtitle: "充值满 ¥100", Scope: "all", State: "live"}}}
	ctx := context.Background()
	if _, err := s.UpdateConfig(ctx, QQBotConfigUpdate{Poster: &p}); err != nil {
		t.Fatal(err)
	}
	view, err := s.UpdateConfig(ctx, QQBotConfigUpdate{})
	if err != nil || len(view.Poster.Campaigns) != 1 || view.Poster.Holidays == nil {
		t.Fatalf("lost schedule: %v %+v", err, view)
	}
	p.Campaigns[0].ID = "2"
	if _, err := s.UpdateConfig(ctx, QQBotConfigUpdate{Poster: &p}); err == nil {
		t.Fatal("alias reassigned")
	}
	p.Campaigns[0].Alias = "常规"
	if err := p.validate(); err == nil {
		t.Fatal("reserved alias accepted")
	}
}

func TestQQBotPreviewIsolatedFromLiveSettings(t *testing.T) {
	s, _ := newQQBotTestService(true)
	repo := s.settingRepo.(*qqbotSettingRepoStub)
	repo.values[SettingKeyFrontendURL] = "https://example.invalid"
	s.settings = &SettingService{settingRepo: repo}
	ctx := context.Background()
	req := PosterPreview{Sample: 32, At: 150, CampaignID: "sale", Poster: PosterSettings{
		Campaigns: []PosterCampaign{{
			PosterWindow: PosterWindow{"sale", 100, 200}, Name: "新春", Alias: "春", Title: "新春专享",
			Subtitle: "充值满 ¥100", Scope: "personal", State: "draft",
		}},
		Decorations: true,
		Holidays:    []PosterHoliday{{PosterWindow: PosterWindow{"festival", 100, 200}, Enabled: true, Theme: render.Spring, Intensity: 2}},
	}}
	preview, err := s.PreviewPoster(ctx, req)
	if err != nil || preview.CampaignID != "sale" || preview.Theme != render.Spring {
		t.Fatalf("preview did not combine draft and decoration: %v", err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(preview.Image))
	if err != nil || cfg.Width != 1080 || cfg.Height != 1620 {
		t.Fatalf("invalid preview image: %v", err)
	}
	req.CampaignID = ""
	req.At = 200
	current, err := s.PreviewPoster(ctx, req)
	if err != nil || current.CampaignID != "" || current.Theme != "" || bytes.Equal(current.Image, preview.Image) {
		t.Fatalf("scheduled preview did not reset: %v", err)
	}
	if _, ok := repo.values[SettingKeyQQBotPoster]; ok {
		t.Fatal("preview changed live settings")
	}
}
