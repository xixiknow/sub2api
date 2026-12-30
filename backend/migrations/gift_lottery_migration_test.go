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
