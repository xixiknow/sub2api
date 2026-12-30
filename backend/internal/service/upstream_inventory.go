package service

import (
	"context"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"
)

type WalletUsageDay struct {
	First, Last time.Time
	Requests    int64
	Cost        float64
}
type WalletActivity struct {
	Usage []WalletUsageDay
	Gap   time.Time
	Drops map[string]time.Time
}
type WalletTest struct {
	AccountID int64     `json:"account_id"`
	Model     string    `json:"model"`
	At        time.Time `json:"at"`
}
type WalletNotes struct {
	Star    bool   `json:"star"`
	Reserve bool   `json:"reserve"`
	Note    string `json:"note"`
	Review  string `json:"review"`
	Link    string `json:"link"`
}
type InventoryUpdate struct {
	Keys    []string `json:"keys"`
	Star    *bool    `json:"star"`
	Reserve *bool    `json:"reserve"`
	Note    *string  `json:"note"`
	Review  *string  `json:"review"`
	Link    *string  `json:"link"`
}

type WalletInventory struct {
	WalletNotes
	Category    string                 `json:"category"`
	Reason      string                 `json:"reason,omitempty"`
	LastUsed    *time.Time             `json:"last_used,omitempty"`
	LastSuccess *UpstreamBalanceResult `json:"last_success,omitempty"`
	ObserveDays int                    `json:"observe_days,omitempty"`
	ReusedAt    *time.Time             `json:"reused_at,omitempty"`
	ReusedCost  float64                `json:"reused_cost"`
	Restricted  bool                   `json:"restricted"`
	Inactive    bool                   `json:"inactive"`
	Due         bool                   `json:"due"`
	Ambiguous   bool                   `json:"ambiguous"`
	Urgent      bool                   `json:"urgent"`
	Refill      bool                   `json:"refill"`
}
type FundsOverview struct {
	Labels       []string         `json:"labels,omitempty"`
	Currency     string           `json:"currency"`
	Currencies   []string         `json:"currencies"`
	Total        int              `json:"total"`
	Count        int              `json:"count"`
	Due          int              `json:"due"`
	Urgent       int              `json:"urgent"`
	Unverified   int              `json:"unverified"`
	DormantCount int              `json:"dormant_count"`
	StarCount    int              `json:"star_count"`
	Verified     float64          `json:"verified"`
	RefillAmount float64          `json:"refill_amount"`
	Active       float64          `json:"active"`
	Dormant      float64          `json:"dormant"`
	Reserve      float64          `json:"reserve"`
	Watching     float64          `json:"watching"`
	ReusedCost   float64          `json:"reused_cost"`
	Tasks        []UpstreamWallet `json:"tasks,omitempty"`
	IdleTop      []UpstreamWallet `json:"idle_top,omitempty"`
	Pinned       []UpstreamWallet `json:"pinned,omitempty"`
}

func (s *UpstreamBalanceOpsService) UpdateInventory(ctx context.Context, u InventoryUpdate) error {
	if len(u.Keys) == 0 || len(u.Keys) > 100 {
		return ErrUpstreamBalanceAlertConfigInvalid
	}
	if u.Note != nil && len([]rune(*u.Note)) > 250 {
		return ErrUpstreamBalanceAlertConfigInvalid
	}
	if u.Review != nil && *u.Review != "" {
		if _, err := time.Parse("2006-01-02", *u.Review); err != nil {
			return ErrUpstreamBalanceAlertConfigInvalid
		}
	}
	if u.Link != nil && *u.Link != "" {
		parsed, err := url.Parse(*u.Link)
		if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || len(*u.Link) > 1500 {
			return ErrUpstreamBalanceAlertConfigInvalid
		}
	}
	if s.balance != nil {
		s.balance.walletMu.Lock()
		defer s.balance.walletMu.Unlock()
	}
	accounts, err := s.accountRepo.ListAllWithFilters(ctx, "", AccountTypeAPIKey, "", "", 0, "")
	if err != nil {
		return err
	}
	groups := map[string][]*Account{}
	for i := range accounts {
		a := &accounts[i]
		if IsUpstreamBalanceAccount(a) {
			k := upstreamWalletKey(a)
			groups[k] = append(groups[k], a)
		}
	}
	for _, k := range u.Keys {
		if len(groups[k]) == 0 {
			return ErrUpstreamBalanceAccountInvalid
		}
	}
	for _, k := range u.Keys {
		var n WalletNotes
		for _, a := range groups[k] {
			if decodeExtraJSON(a.Extra, "upstream_inventory", &n) {
				break
			}
		}
		if u.Star != nil {
			n.Star = *u.Star
		}
		if u.Reserve != nil {
			n.Reserve = *u.Reserve
		}
		if u.Note != nil {
			n.Note = *u.Note
		}
		if u.Link != nil {
			n.Link = *u.Link
		}
		if u.Review != nil {
			n.Review = *u.Review
		}
		if !n.Reserve {
			n.Review = ""
		}
		if _, err = s.accountRepo.BulkUpdate(ctx, upstreamMemberIDs(groups[k]), AccountBulkUpdate{Extra: map[string]any{"upstream_inventory": n}}); err != nil {
			return err
		}
	}
	return nil
}

func activityWindow(days int) int {
	if days == 7 || days == 14 {
		return days
	}
	return 30
}
func laterTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
func memberSince(a *Account) time.Time {
	var since time.Time
	decodeExtraJSON(a.Extra, "upstream_wallet_since", &since)
	return laterTime(since, a.CreatedAt)
}

// Do not infer inactivity from a zero cost. Group overlapping days so a
// second member's traffic can't falsely start a new recovery period.
func classifyWallet(w *UpstreamWallet, accounts map[int64]*Account, sites map[string]int, activity map[int64]*WalletActivity, now time.Time, days int) {
	window := time.Duration(days) * 24 * time.Hour
	since := now.Add(-window)
	var start, last, hint, drop time.Time
	var usage []WalletUsageDay
	w.Restricted = true
	w.Inactive = true
	for _, m := range w.Members {
		a := accounts[m.AccountID]
		if a == nil {
			continue
		}
		decodeExtraJSON(a.Extra, "upstream_inventory", &w.WalletNotes)
		w.Restricted = w.Restricted && (!balanceActive(a, now) || !a.IsSchedulable())
		w.Inactive = w.Inactive && !balanceActive(a, now)
		if !w.Independent && w.Label == "" && sites[m.Site] > 1 {
			w.Ambiguous = true
		}
		var old UpstreamBalanceResult
		if decodeExtraJSON(a.Extra, "upstream_balance_success", &old) && old.WalletKey == w.Key && newerUpstreamSnapshot(&old, w.LastSuccess) {
			w.LastSuccess = &old
		}
		start = laterTime(start, memberSince(a))
		if a.LastUsedAt != nil {
			hint = laterTime(hint, *a.LastUsedAt)
		}
		if act := activity[m.AccountID]; act != nil {
			start = laterTime(start, act.Gap)
			drop = laterTime(drop, laterTime(act.Drops[w.Key], act.Drops[""]))
			for _, d := range act.Usage {
				if !d.Last.Before(memberSince(a)) {
					usage = append(usage, d)
				}
			}
		} else {
			start = now
		}
	}
	w.Due = w.Reserve && w.Review != "" && w.Review <= now.Format("2006-01-02")
	sort.Slice(usage, func(i, j int) bool { return usage[i].First.Before(usage[j].First) })
	for _, d := range usage {
		if (last.IsZero() || d.First.Sub(last) >= window) && !d.First.Before(since) && !start.After(d.First.Add(-window)) && (drop.Before(last) || !drop.Before(d.First)) {
			t := d.First
			w.ReusedAt = &t
			w.ReusedCost = 0
		}
		last = laterTime(last, d.Last)
		if w.ReusedAt != nil {
			w.ReusedCost += d.Cost
		}
	}
	if !last.IsZero() {
		w.LastUsed = &last
	}
	w.Currency = strings.ToUpper(strings.TrimSpace(w.Currency))
	if w.LastUsed == nil && !hint.IsZero() && hint.Before(since) {
		w.LastUsed = &hint
	}
	switch {
	case w.Ambiguous:
		w.Category = "verify"
		w.Reason = "ownership"
	case w.FetchError == "subscription_remaining":
		w.Category = "excluded"
		w.Reason = "subscription"
	case w.FetchStatus != "ok" || w.Stale:
		w.Category = "verify"
		w.Reason = "fetch"
	case w.Unlimited:
		w.Category = "excluded"
		w.Reason = "unlimited"
	case w.Source == UpstreamBalanceSourceNewAPIKey || w.Limit != nil:
		w.Category = "excluded"
		w.Reason = "quota"
	case w.Balance == nil || w.Source != UpstreamBalanceSourceSub2API || w.Currency == "":
		w.Category = "verify"
		w.Reason = "source"
	case *w.Balance <= 0:
		w.Category = "excluded"
		w.Reason = "empty"
	case w.Reserve:
		w.Category = "reserve"
	case !last.Before(since):
		w.Category = "active"
	case !hint.Before(since) || !drop.Before(since):
		w.Category = "observe"
		w.Reason = "movement"
	case start.After(since):
		w.Category = "observe"
		w.Reason = "coverage"
		w.ObserveDays = int(math.Ceil(start.Sub(since).Hours() / 24))
	default:
		w.Category = "dormant"
	}
	if w.Reason == "quota" {
		w.SuggestRecharge = nil
	}
	if w.Category == "verify" {
		w.SuggestRecharge = nil
		w.DaysLeft = nil
		w.ExhaustAt = nil
		w.Status = UpstreamWalletStatusUnknown
	}
	if !w.Inactive && w.Category != "verify" && w.Reason != "quota" && (!w.Idle || !last.Before(since) || w.Star) {
		w.Urgent = w.Status == UpstreamWalletStatusExhausted || w.DaysLeft != nil && *w.DaysLeft <= 1
		w.Refill = w.SuggestRecharge != nil && *w.SuggestRecharge > 0
	}
}

func balanceActive(a *Account, now time.Time) bool {
	return a.Status == StatusActive && (a.ExpiresAt == nil || a.ExpiresAt.After(now))
}
func walletAmount(w UpstreamWallet) float64 {
	if w.Balance != nil {
		return *w.Balance
	}
	return 0
}
func walletScope(w UpstreamWallet, k string) bool {
	switch k {
	case "":
		return true
	case "urgent":
		return w.Urgent
	case "refill":
		return w.Refill
	case "tasks":
		return w.Urgent || w.Refill
	case "inactive":
		return w.Inactive
	case "restricted":
		return w.Restricted
	case "due":
		return w.Due
	case "star":
		return w.Star
	case "verify":
		return w.Category == "verify" || w.Category == "observe"
	case "reused":
		return w.ReusedAt != nil
	}
	return k == w.Category
}

func inventoryPage(ws []UpstreamWallet, f UpstreamBalanceOverviewFilter) (FundsOverview, []UpstreamWallet) {
	var o FundsOverview
	currencies := map[string]bool{}
	for _, w := range ws {
		if w.Currency != "" {
			currencies[w.Currency] = true
		}
	}
	for code := range currencies {
		o.Currencies = append(o.Currencies, code)
	}
	sort.Strings(o.Currencies)
	o.Currency = f.Currency
	if !currencies[o.Currency] {
		o.Currency = "USD"
		if len(o.Currencies) > 0 && !currencies["USD"] {
			o.Currency = o.Currencies[0]
		}
	}
	if len(o.Currencies) == 0 {
		o.Currencies = []string{o.Currency}
	}
	list := make([]UpstreamWallet, 0)
	var ranked []UpstreamWallet
	for _, w := range ws {
		if w.Currency != "" && w.Currency != o.Currency {
			continue
		}
		o.Count++
		if w.Due {
			o.Due++
		}
		if w.Star {
			o.Pinned = append(o.Pinned, w)
			o.StarCount++
		}
		if w.Urgent {
			o.Urgent++
		}
		if w.Refill {
			o.RefillAmount += *w.SuggestRecharge
		}
		if w.Refill || w.Urgent {
			o.Tasks = append(o.Tasks, w)
		}
		if w.TrafficShare > 0 {
			ranked = append(ranked, w)
		}
		o.ReusedCost += w.ReusedCost
		switch w.Category {
		case "active":
			o.Active += walletAmount(w)
		case "reserve":
			o.Reserve += walletAmount(w)
		case "observe":
			o.Watching += walletAmount(w)
			o.Unverified++
		case "verify":
			o.Unverified++
		case "dormant":
			o.Dormant += walletAmount(w)
			o.DormantCount++
			o.IdleTop = append(o.IdleTop, w)
		}
		if w.Label != "" && !f.Dashboard {
			o.Labels = append(o.Labels, w.Label)
		}
		if walletScope(w, f.Scope) && upstreamWalletMatches(w, f) {
			list = append(list, w)
		}
	}
	o.Verified = roundUpstreamBalance(o.Active + o.Reserve + o.Watching + o.Dormant)
	o.Total = len(list)
	if f.Dashboard {
		sort.SliceStable(o.IdleTop, func(i, j int) bool { return walletAmount(o.IdleTop[i]) > walletAmount(o.IdleTop[j]) })
		sort.SliceStable(o.Tasks, func(i, j int) bool { return o.Tasks[i].Urgent && !o.Tasks[j].Urgent })
		if o.StarCount == 0 {
			sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].TrafficShare > ranked[j].TrafficShare })
			o.Pinned = ranked
		}
		o.Tasks = o.Tasks[:min(len(o.Tasks), 3)]
		o.IdleTop = o.IdleTop[:min(len(o.IdleTop), 3)]
		o.Pinned = o.Pinned[:min(len(o.Pinned), 5)]
		return o, []UpstreamWallet{}
	}
	o.Tasks = nil
	o.IdleTop = nil
	o.Pinned = nil
	before := func(a, b *time.Time) bool { return b != nil && (a == nil || a.Before(*b)) }
	sort.SliceStable(list, func(i, j int) bool {
		switch f.Sort {
		case "amount":
			return walletAmount(list[i]) > walletAmount(list[j])
		case "unused":
			return before(list[i].LastUsed, list[j].LastUsed)
		case "checked":
			return before(list[j].FetchedAt, list[i].FetchedAt)
		case "traffic":
			return list[i].TrafficShare > list[j].TrafficShare
		}
		return false
	})
	if f.Size <= 0 || f.Size > 100 {
		f.Size = 25
	}
	page := min(max(f.Page, 1), len(list)/f.Size+1)
	offset := min(len(list), (page-1)*f.Size)
	return o, list[offset:min(offset+f.Size, len(list))]
}

func (s *UpstreamBalanceOpsService) inventory(ctx context.Context, cfg UpstreamBalanceAlertConfig, days int) ([]UpstreamWallet, map[int64]*Account, error) {
	rows, err := s.accountRepo.ListAllWithFilters(ctx, "", AccountTypeAPIKey, "", "", 0, "")
	if err != nil {
		return nil, nil, err
	}
	var accounts []*Account
	byID := map[int64]*Account{}
	sites := map[string]int{}
	for i := range rows {
		a := &rows[i]
		if !IsUpstreamBalanceAccount(a) {
			continue
		}
		accounts = append(accounts, a)
		byID[a.ID] = a
		sites[upstreamBalanceSite(a.GetCredential("base_url"))]++
	}
	wallets, err := s.buildWallets(ctx, accounts, cfg)
	if err != nil {
		return nil, nil, err
	}
	now := s.now()
	events, err := s.repo.Activity(ctx, upstreamMemberIDs(accounts), now)
	if err != nil {
		return nil, nil, err
	}
	for i := range wallets {
		classifyWallet(&wallets[i], byID, sites, events, now, activityWindow(days))
	}
	sortUpstreamWallets(wallets)
	return wallets, byID, nil
}

type Substitute struct {
	WalletTest
	Name         string  `json:"name"`
	Key          string  `json:"key"`
	GroupID      int64   `json:"group_id"`
	Balance      float64 `json:"balance"`
	Rate         float64 `json:"rate"`
	OriginalRate float64 `json:"original_rate"`
	Limit        float64 `json:"limit"`
}

func (s *UpstreamBalanceOpsService) Substitutes(ctx context.Context, key string, days int) ([]Substitute, error) {
	cfg, err := s.loadConfig(ctx)
	if err != nil {
		return nil, err
	}
	ws, accounts, err := s.inventory(ctx, cfg, days)
	if err != nil {
		return nil, err
	}
	tests, err := s.repo.TestedModels(ctx, s.now().Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	var target UpstreamWallet
	idle := map[int64]*UpstreamWallet{}
	for i, w := range ws {
		if w.Key == key {
			target = w
		}
		if w.Category == "dormant" && !w.Restricted {
			for _, m := range w.Members {
				idle[m.AccountID] = &ws[i]
			}
		}
	}
	if target.Key == "" {
		return nil, ErrUpstreamBalanceAccountInvalid
	}
	out := []Substitute{}
	for _, t := range tests {
		w := idle[t.AccountID]
		a := accounts[t.AccountID]
		if w == nil || w.Currency != target.Currency || w.Key == key || a == nil || !balanceActive(a, s.now()) || !a.IsSchedulable() || !a.IsModelSupported(t.Model) || t.At.Before(memberSince(a)) {
			continue
		}
		for _, m := range target.Members {
			if a.Platform != m.Platform || !accounts[m.AccountID].IsModelSupported(t.Model) {
				continue
			}
			for _, gid := range m.GroupIDs {
				if containsInt64(a.GroupIDs, gid) {
					out = append(out, Substitute{t, a.Name, w.Key, gid, *w.Balance, a.BillingRateMultiplier(), m.RateMultiplier, a.GetQuotaLimit()})
					break
				}
			}
		}
	}
	return out, nil
}
