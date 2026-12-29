package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestUpstreamBalanceHistoryFollowsWalletAfterPrimarySplit(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	now := time.Now().UTC()
	const site = "site:flow-node.com"
	// 1 号原为站点主账号，后来拆分独立；2 号接替。升级前的记录只有账号 ID。
	mock.ExpectQuery("FROM upstream_balance_snapshots").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), now.Add(-24*time.Hour)).
		WillReturnRows(sqlmock.NewRows([]string{"wallet_key", "account_id", "balance", "fetched_at"}).
			AddRow("", 2, 105.0, now.Add(-3*time.Hour)).
			AddRow(site, 1, 100.0, now.Add(-2*time.Hour)).
			AddRow("account:1", 1, 15.0, now.Add(-time.Hour)).
			AddRow(site, 2, 90.0, now))
	history, err := NewUpstreamBalanceOpsRepository(db).ListSnapshots(context.Background(),
		map[string]int64{site: 2, "account:1": 1}, now.Add(-24*time.Hour))
	require.NoError(t, err)
	require.Len(t, history[1], 1)
	require.Equal(t, 15.0, history[1][0].Balance)
	require.Len(t, history[2], 3)
	require.Equal(t, 105.0, history[2][0].Balance)
	require.Equal(t, 100.0, history[2][1].Balance)
	require.Equal(t, 90.0, history[2][2].Balance)
	require.NoError(t, mock.ExpectationsWereMet())
}
