//go:build unit

package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGiftCampaignsAndGrantsMigrationPresent(t *testing.T) {
	data, err := FS.ReadFile("267_gift_campaigns_and_grants.sql")
	require.NoError(t, err)
	sql := string(data)

	for _, fragment := range []string{
		"CREATE TABLE IF NOT EXISTS gift_campaigns",
		"uq_gift_campaigns_single_active_main",
		"CREATE TABLE IF NOT EXISTS gift_campaign_config_audit",
		"CREATE TABLE IF NOT EXISTS gift_campaign_daily_counters",
		"CREATE TABLE IF NOT EXISTS gift_campaign_inviter_quotas",
		"ALTER TABLE gift_newcomer_activations",
		"base_reward_status",
		"invite_reward_status",
		"uq_gift_wallet_lots_source_ref",
	} {
		require.True(t, strings.Contains(sql, fragment), "migration 267 missing %q", fragment)
	}
}
