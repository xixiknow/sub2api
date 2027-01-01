//go:build unit

package migrations

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGiftLotteryCampaignsMigrationPresent(t *testing.T) {
	raw, err := fs.ReadFile(FS, "268_gift_lottery_campaigns.sql")
	require.NoError(t, err)
	sqlText := string(raw)

	for _, token := range []string{
		"CREATE TABLE IF NOT EXISTS gift_lottery_campaigns",
		"CREATE TABLE IF NOT EXISTS gift_lottery_prizes",
		"CREATE TABLE IF NOT EXISTS gift_lottery_prize_stock",
		"remaining_stock INT NOT NULL CHECK (remaining_stock >= 0)",
		"CREATE TABLE IF NOT EXISTS gift_lottery_chances",
		"uq_gift_lottery_chances_user_source",
		"CREATE TABLE IF NOT EXISTS gift_lottery_draws",
		"uq_gift_lottery_draws_idempotency",
		"uq_gift_lottery_draws_captcha_fp",
	} {
		require.True(t, strings.Contains(sqlText, token), "missing token %q in 268_gift_lottery_campaigns.sql", token)
	}
}

func TestLotteryMultiPrizesMigrationPresent(t *testing.T) {
	raw, err := fs.ReadFile(FS, "269_lottery_multi_prizes_and_pool.sql")
	require.NoError(t, err)
	sqlText := string(raw)

	for _, token := range []string{
		"ADD COLUMN IF NOT EXISTS task_grant_mode",
		"ADD COLUMN IF NOT EXISTS visual_style",
		"ADD COLUMN IF NOT EXISTS audience_filter",
		"ADD COLUMN IF NOT EXISTS prize_type",
		"ADD COLUMN IF NOT EXISTS prize_config",
		"CREATE TABLE IF NOT EXISTS gift_lottery_prize_items",
		"ADD COLUMN IF NOT EXISTS fulfillment_status",
		"ADD COLUMN IF NOT EXISTS fulfillment_payload",
		"idx_gift_lottery_prize_items_avail",
		"idx_gift_lottery_draws_pending_fulfillment",
	} {
		require.True(t, strings.Contains(sqlText, token), "missing token %q in 269_lottery_multi_prizes_and_pool.sql", token)
	}
}

func TestLotteryScheduledDrawMigrationPresent(t *testing.T) {
	raw, err := fs.ReadFile(FS, "270_lottery_scheduled_draw.sql")
	require.NoError(t, err)
	sqlText := string(raw)

	for _, token := range []string{
		"ADD COLUMN IF NOT EXISTS draw_mode",
		"ADD COLUMN IF NOT EXISTS settled_at",
		"idx_gift_lottery_campaigns_scheduled_due",
		"CREATE TABLE IF NOT EXISTS gift_lottery_entries",
		"uq_gift_lottery_entries_user",
		"uq_gift_lottery_entries_captcha_fp",
	} {
		require.True(t, strings.Contains(sqlText, token), "missing token %q in 270_lottery_scheduled_draw.sql", token)
	}
}
