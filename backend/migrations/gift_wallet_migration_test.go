package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGiftWalletAndRegTelemetryMigration(t *testing.T) {
	content, err := FS.ReadFile("265_gift_wallet_and_reg_telemetry.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS gift_wallet_lots")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS gift_wallet_ledger")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS registration_telemetry_events")
	require.Contains(t, sql, "ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_wallet_split_recorded BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, sql, "ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_multiplier NUMERIC(10,4) NULL")
	require.Contains(t, sql, "ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_deducted NUMERIC(20,8) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_offset_cost NUMERIC(20,8) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS balance_deducted NUMERIC(20,8) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS standard_payable_cost NUMERIC(20,10) NULL")
	require.Contains(t, sql, "ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_lot_allocations JSONB NULL")
}
