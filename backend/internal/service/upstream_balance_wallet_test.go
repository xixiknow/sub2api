//go:build unit

package service

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestUpstreamBalanceSiteWalletLifecycle(t *testing.T) {
	ctx := context.Background()
	a := relayAccount(12, "standard", "https://FLOW-node.com:443/v1/", nil)
	b := relayAccount(15, "premium", "https://flow-node.com", sub2apiSnap(90))
	c := relayAccount(22, "unrelated", "https://flow-node.com:8443", nil)
	a.Extra[UpstreamWalletExtraKey] = "flow"
	b.Extra[UpstreamWalletExtraKey] = "flow"
	a.RateMultiplier, b.RateMultiplier = fptr(0.5), fptr(2)
	ops, history, accounts, _ := newTestOpsService(t, []Account{*b, *c, *a})
	history.cost24h = map[int64]float64{12: 2, 15: 3}
	history.snapshots = map[int64][]UpstreamBalancePoint{12: points(forecastNow, time.Hour, 100)}
	transport := &queuedHTTPUpstream{responses: []*http.Response{
		newJSONResponse(200, `{"mode":"unrestricted","isValid":true,"unit":"USD","balance":100}`),
		newJSONResponse(401, "{}"),
		newJSONResponse(200, `{"mode":"unrestricted","isValid":true,"unit":"USD","balance":99}`),
	}}
	s := NewUpstreamBalanceService(accounts, &AccountTestService{cfg: &config.Config{}, httpUpstream: transport})
	s.ops, s.now = ops, ops.now

	results := s.QueryAccounts(ctx, []int64{15, 12, 15})
	require.Len(t, transport.requests, 1)
	require.Equal(t, 1, history.inserted)
	require.Len(t, results, 3)
	for _, row := range results {
		require.Equal(t, 100.0, *row.Result.Balance)
	}
	require.NotContains(t, accounts.extraUpdates, int64(22))
	overview, err := ops.Overview(ctx, UpstreamBalanceOverviewFilter{Search: "premium"})
	require.NoError(t, err)
	require.Len(t, overview.Wallets, 1)
	require.Equal(t, 100.0, overview.Summary.TotalBalance)
	require.Equal(t, 5.0, overview.Summary.DailyBurn)
	require.Equal(t, 0.5, overview.Wallets[0].Members[0].RateMultiplier)
	require.Equal(t, 2.0, overview.Wallets[0].Members[1].RateMultiplier)
	h, err := ops.History(ctx, 15, 7, "UTC")
	require.NoError(t, err)
	require.Equal(t, history.snapshots[12], h.Points)
	require.Equal(t, []int64{12, 15}, history.dailyIDs)

	result, err := s.QueryAccount(ctx, 15)
	require.NoError(t, err)
	require.Equal(t, 99.0, *result.Balance)
	require.Len(t, transport.requests, 3)
	require.Equal(t, 2, history.inserted)
	require.Equal(t, 99.0, *DecodeUpstreamBalanceSnapshot(a.Extra).Balance)
	require.Equal(t, 99.0, *DecodeUpstreamBalanceSnapshot(b.Extra).Balance)

	require.NoError(t, ops.SetWalletLabel(ctx, []int64{15}, "", true))
	require.NotEqual(t, upstreamWalletKey(a), upstreamWalletKey(b))
	require.Nil(t, DecodeUpstreamBalanceSnapshot(b.Extra))
	require.NoError(t, ops.SetWalletLabel(ctx, []int64{15}, "flow", false))
	require.Equal(t, upstreamWalletKey(a), upstreamWalletKey(b))
}

func TestUpstreamBalanceWalletQuotaAndConcurrentSplit(t *testing.T) {
	ctx := context.Background()
	site := "https://flow-node.com"
	a, b := relayAccount(1, "A", site, nil), relayAccount(2, "B", site, nil)
	a.Extra[UpstreamWalletExtraKey] = "flow"
	b.Extra[UpstreamWalletExtraKey] = "flow"
	ops, history, repo, _ := newTestOpsService(t, []Account{*a, *b})
	const quota = `{"mode":"quota_limited","isValid":true,"quota":{"limit":10,"used":10,"remaining":0}}`
	const wallet = `{"mode":"unrestricted","isValid":true,"unit":"USD","balance":42}`
	transport := &queuedHTTPUpstream{responses: []*http.Response{
		newJSONResponse(200, quota), newJSONResponse(200, quota),
		newJSONResponse(200, quota), newJSONResponse(200, wallet),
		newJSONResponse(200, wallet),
	}}
	s := NewUpstreamBalanceService(repo, &AccountTestService{cfg: &config.Config{}, httpUpstream: transport})
	s.ops, s.now, ops.balance = ops, ops.now, s
	result, err := s.QueryAccount(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, "key_quota_only", result.Error)
	ops.evaluate(ctx)
	require.Empty(t, repo.paused)
	require.Zero(t, history.inserted)

	result, err = s.QueryAccount(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, 42.0, *result.Balance)
	require.Equal(t, 1, history.inserted)

	// 复现本轮定时刷新已选好成员、写入前管理员拆分账号的情况。
	wallets, err := s.loadWallets(ctx)
	require.NoError(t, err)
	oldMembers := []*Account{new(*wallets[1][0]), new(*wallets[1][1])}
	require.NoError(t, ops.SetWalletLabel(ctx, []int64{2}, "", true))
	_, err = s.queryWallet(ctx, oldMembers)
	require.ErrorIs(t, err, ErrUpstreamBalanceAccountInvalid)
	require.Nil(t, DecodeUpstreamBalanceSnapshot(b.Extra))
	require.Equal(t, 1, history.inserted)
}
