package service

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestWalletInventoryBoundedDashboard(t *testing.T) {
	var wallets []UpstreamWallet
	for i := 1; i <= 1000; i++ {
		w := UpstreamWallet{Key: fmt.Sprint(i), Balance: fptr(float64(i)), Currency: "USD"}
		w.Category = "dormant"
		if i <= 10 {
			w.Category = "active"
			w.Urgent = true
			w.Star = true
		}
		wallets = append(wallets, w)
	}
	o, list := inventoryPage(wallets, UpstreamBalanceOverviewFilter{Dashboard: true})
	require.Empty(t, list)
	require.Len(t, o.IdleTop, 3)
	require.Len(t, o.Tasks, 3)
	require.Len(t, o.Pinned, 5)
	require.Equal(t, 500500.0, o.Verified)
	require.Equal(t, "1000", o.IdleTop[0].Key)
	p, list := inventoryPage(wallets, UpstreamBalanceOverviewFilter{Scope: "dormant", Sort: "amount", Page: 2, Size: 25})
	require.Equal(t, 990, p.Total)
	require.Len(t, list, 25)
	require.Equal(t, "975", list[0].Key)
}

func TestWalletInventoryEvidence(t *testing.T) {
	a := relayAccount(1, "one", "https://one.test", sub2apiSnap(350))
	a.CreatedAt = forecastNow.AddDate(0, 0, -90)
	b := relayAccount(2, "two", "https://one.test", sub2apiSnap(350))
	b.CreatedAt = a.CreatedAt
	members := map[int64]*Account{1: a, 2: b}
	events := map[int64]*WalletActivity{1: {}, 2: {}}
	read := func() UpstreamWallet {
		w := buildUpstreamWallets(upstreamForecastInput{Accounts: []*Account{a, b}, Now: forecastNow})[0]
		classifyWallet(&w, members, map[string]int{"one.test": 2}, events, forecastNow, 30)
		return w
	}
	require.Equal(t, "verify", read().Category)
	a.Extra[UpstreamWalletExtraKey] = "shared"
	b.Extra[UpstreamWalletExtraKey] = "shared"
	require.Equal(t, "dormant", read().Category)
	a.Extra["upstream_inventory"] = WalletNotes{Reserve: true}
	require.Equal(t, "reserve", read().Category)
	delete(a.Extra, "upstream_inventory")
	daysAgo := func(n int) time.Time { return forecastNow.AddDate(0, 0, -n) }
	events[2].Gap = daysAgo(5)
	require.Equal(t, 25, read().ObserveDays)
	events[2].Gap = time.Time{}
	events[1].Usage = []WalletUsageDay{{First: daysAgo(42), Last: daysAgo(42), Cost: 5, Requests: 1}}
	events[2].Usage = []WalletUsageDay{{First: daysAgo(2), Last: daysAgo(2), Cost: 0, Requests: 1}, {First: daysAgo(1), Last: daysAgo(1), Cost: 10, Requests: 1}}
	w := read()
	require.Equal(t, "active", w.Category)
	require.Equal(t, 10.0, w.ReusedCost)
	require.Equal(t, daysAgo(2), *w.ReusedAt)
	a.Status = StatusDisabled
	a.Extra[UpstreamBalanceExtraKey] = &UpstreamBalanceResult{Status: "failed", FetchedAt: forecastNow}
	w = read()
	require.Equal(t, int64(2), w.PrimaryAccountID)
	require.Equal(t, 350.0, *w.Balance)
}

func TestWalletInventoryDraftAndPartialRetry(t *testing.T) {
	ctx := context.Background()
	s, _, _, _ := newTestOpsService(t, nil)
	fake := useServerChan(t, s, "SCT111aaa")
	cfg, err := s.GetConfig(ctx)
	require.NoError(t, err)
	cfg.MinBalance = 1024
	cfg.ServerChan.SendKeys = []string{"scx-72-MiXeD", "sctp22tAbc"}
	fake.fail["sctp22tAbc"] = fmt.Errorf("test failure")
	a, err := s.TestDelivery(ctx, cfg, nil)
	require.NoError(t, err)
	require.Len(t, a.Receipts, 2)
	require.NotEmpty(t, a.Error)
	actual, err := s.GetConfig(ctx)
	require.NoError(t, err)
	require.NotEqual(t, cfg.MinBalance, actual.MinBalance)
	require.Equal(t, 1, actual.ServerChan.SendKeysCount)
	delete(fake.fail, "sctp22tAbc")
	retry, err := s.RetryAlert(ctx, a.ID, cfg)
	require.NoError(t, err)
	require.Len(t, retry.Receipts, 1)
	require.Len(t, fake.sent, 3)
	require.Contains(t, fake.sent[2], "sctp22tAbc|")
}
func TestWalletInventoryRenameAndSplit(t *testing.T) {
	ctx := context.Background()
	a := relayAccount(1, "one", "https://one.test", sub2apiSnap(350))
	b := relayAccount(2, "two", "https://two.test", sub2apiSnap(300))
	svc, _, _, _ := newTestOpsService(t, []Account{*a, *b})
	key := upstreamWalletKey(a)
	star := true
	require.NoError(t, svc.UpdateInventory(ctx, InventoryUpdate{Keys: []string{key}, Star: &star}))
	require.NoError(t, svc.SetWalletLabel(ctx, []int64{1}, "A", false))
	require.Equal(t, key, upstreamWalletKey(a))
	require.NotNil(t, DecodeUpstreamBalanceSnapshot(a.Extra))
	require.NotNil(t, a.Extra["upstream_inventory"])
	require.NoError(t, svc.SetWalletLabel(ctx, []int64{2}, "A", false))
	require.Equal(t, key, upstreamWalletKey(b))
	require.NoError(t, svc.SetWalletLabel(ctx, []int64{1}, "", true))
	require.NotEqual(t, upstreamWalletKey(a), upstreamWalletKey(b))
	require.Nil(t, DecodeUpstreamBalanceSnapshot(a.Extra))
	require.False(t, defaultUpstreamBalanceAlertConfig().AutoPauseExhausted)
}
