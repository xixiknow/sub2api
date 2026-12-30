package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/serverchan"
	"github.com/Wei-Shaw/sub2api/internal/pkg/sms"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

type WalletReceipt struct {
	Recipient string `json:"recipient"`
	Failure   string `json:"failure,omitempty"`
}
type WalletDelivery struct {
	Receipts []WalletReceipt `json:"receipts"`
	Failed   []string        `json:"failed,omitempty"`
	Title    string          `json:"title,omitempty"`
	Body     string          `json:"body,omitempty"`
	Params   []sms.Param     `json:"params,omitempty"`
}

func recipientID(key string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(key))) }

func (s *UpstreamBalanceOpsService) dispatch(ctx context.Context, cfg UpstreamBalanceAlertConfig, a *UpstreamBalanceAlert, only []string) error {
	d := a.Delivery
	var targets []string
	var provider sms.Provider
	var err error
	if cfg.Channel == UpstreamBalanceChannelServerChan {
		targets, err = s.serverChanKeys(cfg)
		a.Provider = cfg.Channel
		a.Content = truncateRunes(d.Title+"\n"+d.Body, 1000)
	} else {
		targets = cfg.Phones
		provider, err = s.smsProvider(cfg)
		if err == nil {
			a.Provider = provider.Name()
		}
		a.Content = renderUpstreamAlertContent(d.Params)
	}
	if err != nil {
		return err
	}
	var masked, failed []string
	for i, target := range targets {
		if len(only) > 0 {
			match := false
			for _, id := range only {
				if id == recipientID(target) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}
		var who string
		if provider == nil {
			who = fmt.Sprintf("#%d %s", i+1, serverchan.MaskKey(target))
			err = s.sendServerChan(ctx, target, d.Title, d.Body)
		} else {
			who = maskPhones([]string{target})
			err = provider.Send(ctx, sms.Message{Phones: []string{target}, TemplateID: cfg.SMS.TemplateID, Params: d.Params})
		}
		masked = append(masked, who)
		receipt := WalletReceipt{Recipient: who}
		if err != nil {
			receipt.Failure = truncateRunes(strings.ReplaceAll(err.Error(), target, "***"), 200)
			d.Failed = append(d.Failed, recipientID(target))
			failed = append(failed, who+": "+receipt.Failure)
		}
		d.Receipts = append(d.Receipts, receipt)
	}
	if len(masked) == 0 {
		return ErrUpstreamBalanceAlertConfigInvalid
	}
	a.Status = UpstreamBalanceAlertStatusSent
	a.Phones = strings.Join(masked, ",")
	a.Error = truncateRunes(strings.Join(failed, "; "), 500)
	if len(failed) == len(masked) {
		a.Status = UpstreamBalanceAlertStatusFailed
	}
	a.Receipts = d.Receipts
	if err = s.repo.InsertAlert(ctx, a); err != nil {
		slog.Warn("upstream_balance_alert_record_failed", "error", err)
	}
	if a.Status == UpstreamBalanceAlertStatusFailed {
		return fmt.Errorf("delivery failed: %s", a.Error)
	}
	return nil
}

func (s *UpstreamBalanceOpsService) TestDelivery(ctx context.Context, input *UpstreamBalanceAlertConfig, only []string) (*UpstreamBalanceAlert, error) {
	var cfg UpstreamBalanceAlertConfig
	var err error
	if input == nil {
		cfg, err = s.loadConfig(ctx)
	} else {
		cfg, err = s.prepareConfig(ctx, *input)
	}
	if err != nil {
		return nil, err
	}
	a := &UpstreamBalanceAlert{Level: "test", AccountLevels: map[string]string{}, Delivery: &WalletDelivery{Title: "上游余额提醒 · 测试", Body: "通知通道测试，本次测试没有修改正式配置。", Params: []sms.Param{{Name: "count", Value: "1"}, {Name: "name", Value: "测试上游"}, {Name: "balance", Value: "9.99"}, {Name: "days", Value: "0.5"}}}}
	err = s.dispatch(ctx, cfg, a, only)
	if len(a.Delivery.Receipts) == 0 {
		return nil, err
	}
	return a, nil
}

func (s *UpstreamBalanceOpsService) RetryAlert(ctx context.Context, id int64, input *UpstreamBalanceAlertConfig) (*UpstreamBalanceAlert, error) {
	alerts, err := s.ListAlerts(ctx, 90)
	if err != nil {
		return nil, err
	}
	for _, old := range alerts {
		if old.ID != id || old.Delivery == nil || len(old.Delivery.Failed) == 0 {
			continue
		}
		if old.Level == "test" {
			return s.TestDelivery(ctx, input, old.Delivery.Failed)
		}
		cfg, err := s.loadConfig(ctx)
		if err != nil {
			return nil, err
		}
		if (cfg.Channel == "serverchan") != (old.Provider == "serverchan") {
			return nil, ErrUpstreamBalanceAlertConfigInvalid
		}
		a := &UpstreamBalanceAlert{Level: old.Level, AccountLevels: old.AccountLevels, Delivery: &WalletDelivery{Title: old.Delivery.Title, Body: old.Delivery.Body, Params: old.Delivery.Params}}
		err = s.dispatch(ctx, cfg, a, old.Delivery.Failed)
		if len(a.Delivery.Receipts) == 0 {
			return nil, err
		}
		return a, nil
	}
	return nil, ErrUpstreamBalanceAlertConfigInvalid
}

func (s *UpstreamBalanceOpsService) weekly(ctx context.Context, cfg UpstreamBalanceAlertConfig, ws []UpstreamWallet) {
	if !cfg.Weekly || !cfg.Enabled || cfg.Channel != "serverchan" {
		return
	}
	now := s.now()
	if inUpstreamQuietHours(now.In(timezone.Location()), cfg.QuietStart, cfg.QuietEnd) {
		return
	}
	const key = "upstream_wallet_weekly"
	prev, err := s.settingRepo.GetValue(ctx, key)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return
	}
	var state struct {
		At          time.Time
		Fingerprint string
		Keys        map[string]bool
	}
	if prev != "" {
		if json.Unmarshal([]byte(prev), &state) != nil {
			return
		}
	}
	if now.Before(state.At.Add(7 * 24 * time.Hour)) {
		return
	}
	current := map[string]bool{}
	var signature []string
	added := 0
	for _, w := range ws {
		if w.Category == "dormant" {
			if !state.Keys[w.Key] {
				added++
			}
			current[w.Key] = true
			signature = append(signature, fmt.Sprintf("%s:%s:%.2f", w.Key, w.Currency, *w.Balance))
		}
		if w.Due || w.Category == "verify" || w.Category == "observe" {
			signature = append(signature, "review:"+w.Key)
		}
	}
	sort.Strings(signature)
	fingerprint := recipientID(strings.Join(signature, "\n"))
	if state.Fingerprint == fingerprint || (len(signature) == 0 && state.At.IsZero()) {
		return
	}
	funds, _ := inventoryPage(ws, UpstreamBalanceOverviewFilter{Dashboard: true})
	var b strings.Builder
	fmt.Fprintf(&b, "近 30 天未用 %d 个，本期新增 %d 个，待核实 %d 个，备用到期 %d 个。\n", len(current), added, funds.Unverified, funds.Due)
	for _, code := range funds.Currencies {
		f, _ := inventoryPage(ws, UpstreamBalanceOverviewFilter{Dashboard: true, Currency: code})
		fmt.Fprintf(&b, "\n**%s 待盘活 %.2f**\n", code, f.Dormant)
		for _, w := range f.IdleTop {
			fmt.Fprintf(&b, "- %s %.2f\n", upstreamWalletDisplayName(w), *w.Balance)
		}
	}
	base, _ := s.settingRepo.GetValue(ctx, SettingKeyFrontendURL)
	if strings.HasPrefix(base, "https://") {
		fmt.Fprintf(&b, "\n[查看闲置资金](%s/admin/upstream-balance?scope=dormant&days=30)", strings.TrimRight(base, "/"))
	}
	if s.deliverServerChan(ctx, cfg, "weekly", map[string]string{}, "上游余额 · 闲置资金周报", b.String()) != nil {
		return
	}
	state.At = now
	state.Fingerprint = fingerprint
	state.Keys = current
	data, _ := json.Marshal(state)
	if err := s.settingRepo.Set(ctx, key, string(data)); err != nil {
		slog.Warn("upstream_weekly_state", "error", err)
	}
}
