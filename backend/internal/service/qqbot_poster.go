package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot/render"
)

const (
	posterQueueMax    = 200
	posterTimeout     = 180 * time.Second
	posterJPEGQuality = 88
)

func isInviteCommand(cmd string) bool {
	switch cmd {
	case "邀请", "invite", "海报", "邀请海报":
		return true
	}
	return false
}

type posterPipeline struct {
	mu          sync.Mutex
	inflight    map[string]struct{}
	renderSlots chan struct{}
}

func newPosterPipeline() *posterPipeline {
	return &posterPipeline{
		inflight:    map[string]struct{}{},
		renderSlots: make(chan struct{}, min(4, runtime.GOMAXPROCS(0))),
	}
}

type posterAdmission int

const (
	posterAdmitted posterAdmission = iota
	posterDuplicate
	posterQueueFull
)

func (p *posterPipeline) begin(key string) posterAdmission {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.inflight[key]; ok {
		return posterDuplicate
	}
	if len(p.inflight) >= posterQueueMax {
		return posterQueueFull
	}
	p.inflight[key] = struct{}{}
	return posterAdmitted
}

func (p *posterPipeline) end(key string) {
	p.mu.Lock()
	delete(p.inflight, key)
	p.mu.Unlock()
}

func (p *posterPipeline) depth() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.inflight)
}

type invitePlan struct {
	poster   render.PosterInput
	after    string
	fallback string
}

func (s *QQBotService) handleInvite(cfg QQBotConfig, msg *qqbot.Message, alias string) {
	ctx, cancel := context.WithTimeout(context.Background(), posterTimeout)
	defer cancel()
	key := cfg.AppID + ":" + msg.UserOpenID
	switch s.poster.begin(key) {
	case posterDuplicate:
		s.send(ctx, cfg, msg, botReply{Text: "你的海报正在生成，请稍候～"})
		return
	case posterQueueFull:
		s.send(ctx, cfg, msg, botReply{Text: "请求太多，请稍后再试"})
		return
	}
	defer s.poster.end(key)
	plan, jpg, text := s.composeInvite(ctx, cfg, msg, alias)
	if plan == nil {
		s.send(ctx, cfg, msg, botReply{Text: text})
		return
	}
	s.send(ctx, cfg, msg, botReply{Image: jpg, Text: plan.fallback})
	if plan.after != "" {
		s.send(ctx, cfg, msg, botReply{Text: plan.after})
	}
}

func (s *QQBotService) composeInvite(ctx context.Context, cfg QQBotConfig, msg *qqbot.Message, alias string) (*invitePlan, []byte, string) {
	select {
	case s.poster.renderSlots <- struct{}{}:
		defer func() { <-s.poster.renderSlots }()
	case <-ctx.Done():
		return nil, nil, "请求超时，请稍后再试"
	}
	plan, text := s.invitePlanner(ctx, cfg, msg, alias)
	if plan == nil {
		return nil, nil, text
	}
	jpg, err := s.renderPoster(plan.poster)
	if err != nil {
		logger.LegacyPrintf("service.qqbot", "[QQBot] render poster failed: %v", err)
		return nil, nil, plan.fallback
	}
	return plan, jpg, ""
}

func (s *QQBotService) posterIdentity(ctx context.Context, cfg QQBotConfig, msg *qqbot.Message) (int64, bool, string) {
	uid, err := s.bindingUser(ctx, cfg.AppID, msg.UserOpenID)
	if errors.Is(err, ErrQQBotBindingMissing) {
		return 0, false, qqbotNeedBind
	}
	if err != nil {
		return 0, false, s.internalError("invite lookup", err)
	}
	user, err := s.userRepo.GetByID(ctx, uid)
	if err != nil || user == nil || !user.IsActive() {
		return 0, false, "绑定的账号不可用（可能已被禁用），请联系管理员"
	}
	if !user.IsAdmin() && (s.affiliate == nil || !s.affiliate.IsEnabled(ctx)) {
		return 0, false, "邀请返利暂未开启"
	}
	return uid, user.IsAdmin(), ""
}

func (s *QQBotService) buildInvitePlan(ctx context.Context, cfg QQBotConfig, msg *qqbot.Message, alias string) (*invitePlan, string) {
	uid, site, text := s.posterIdentity(ctx, cfg, msg)
	if text != "" {
		return nil, text
	}
	frontend := strings.TrimRight(strings.TrimSpace(s.settings.GetFrontendURL(ctx)), "/")
	if frontend == "" {
		return nil, "管理员尚未配置站点地址，暂时无法生成邀请海报"
	}
	rec, err := s.posterRecord(ctx)
	if err != nil {
		logger.LegacyPrintf("service.qqbot", "[QQBot] poster schedule unavailable: %v", err)
		rec = posterRecord{}
	}
	in, _ := s.posterBrand(ctx, rec, uid, site, frontend)
	plan := &invitePlan{poster: in}
	group := msg.Scene == qqbot.SceneGroup
	if site {
		plan.poster.Link = frontend
		plan.fallback = "海报发送失败了，可以稍后再试一次"
		if !group {
			plan.after = "这是站点推广海报（管理员），可直接转发到群里～"
		}
	} else {
		detail, err := s.affiliate.GetAffiliateDetail(ctx, uid)
		if err != nil || detail == nil || detail.AffCode == "" {
			return nil, s.internalError("invite detail", err)
		}
		plan.poster.Link = frontend + "/register?aff=" + url.QueryEscape(detail.AffCode)
		plan.poster.Code = detail.AffCode
		plan.fallback = "海报发送失败了，可以稍后再试一次。你的邀请码：" + detail.AffCode
		if group {
			plan.after = "返利明细请私聊我发送 /邀请 查看"
		} else {
			rules := userInviteRules(detail, s.settings.GetAffiliateLevelRates(ctx))
			plan.after = fmt.Sprintf("你的注册邀请码：%s\n已邀请 %d 人（有效 %d 人）\n累计返利 %s · 可用 %s · 冻结 %s\n%s",
				detail.AffCode, detail.AffCount, detail.QualifiedAffCount,
				formatUSD(detail.AffHistoryQuota), formatUSD(detail.AffQuota), formatUSD(detail.AffFrozenQuota), strings.Join(rules, "\n"))
		}
	}
	if _, ok := rec.selectFor(&plan.poster, s.now().Unix(), alias); !ok {
		return nil, "当前无法分享该活动，请发送 /活动 查看可选活动"
	}
	return plan, ""
}

var levelNames = []string{"", "一", "二", "三", "四", "五"}

func levelName(level int) string {
	if level > 0 && level < len(levelNames) {
		return levelNames[level]
	}
	return strconv.Itoa(level)
}

func formatPercent(v float64) string {
	return strconv.FormatFloat(float64(int64(v*100+0.5))/100, 'f', -1, 64)
}

func formatUSD(v float64) string { return fmt.Sprintf("$%.2f", v) }

// userInviteRules describes the user's effective rebate rates (max 3 lines).
func userInviteRules(d *AffiliateDetail, globalLevels []float64) []string {
	var rules []string
	for _, r := range d.EffectiveLevelRates {
		switch {
		case r.Level == 1:
			if r.RatePercent > 0 {
				rules = append(rules, fmt.Sprintf("好友充值消费，你得 %s%% 返利", formatPercent(r.RatePercent)))
			}
		case r.Unlocked && r.RatePercent > 0:
			rules = append(rules, fmt.Sprintf("%s级好友消费，你再得 %s%%", levelName(r.Level), formatPercent(r.RatePercent)))
		case !r.Unlocked && r.Level-1 < len(globalLevels) && globalLevels[r.Level-1] > 0:
			rules = append(rules, fmt.Sprintf("有效邀请满 %d 人，解锁%s级返利 %s%%", r.UnlockInviteCount, levelName(r.Level), formatPercent(globalLevels[r.Level-1])))
		}
	}
	if len(rules) < 3 {
		rules = append(rules, "返利可转入账户余额使用")
	}
	if len(rules) > 3 {
		rules = rules[:3]
	}
	return rules
}
