//go:build unit

package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGiftActivationAndCampaignRiskMigrationPresent(t *testing.T) {
	data, err := FS.ReadFile("266_qq_activation_and_campaign_risk.sql")
	require.NoError(t, err)
	sql := string(data)

	for _, fragment := range []string{
		"CREATE TABLE IF NOT EXISTS qqbot_binding_history",
		"INSERT INTO qqbot_binding_history",
		"CREATE TABLE IF NOT EXISTS gift_activation_codes",
		"CREATE TABLE IF NOT EXISTS gift_newcomer_activations",
		"uq_gift_newcomer_activations_app_qq",
		"uq_gift_newcomer_activations_app_union",
		"uq_gift_newcomer_activations_email_hash",
		"uq_gift_newcomer_activations_oauth_hash",
		"uq_gift_newcomer_activations_captcha_fp",
		"CREATE TABLE IF NOT EXISTS gift_activation_events",
	} {
		require.True(t, strings.Contains(sql, fragment), "migration 266 missing %q", fragment)
	}
}
