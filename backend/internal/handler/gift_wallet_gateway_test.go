//go:build unit

package handler

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBillingErrorDetails_GiftWalletErrors(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		wantStatus   int
		wantErrType  string
		wantContains string
	}{
		{
			name:         "overdraft limit exceeded",
			err:          fmt.Errorf("wrapped: %w", service.ErrGiftWalletOverdraftLimitExceeded),
			wantStatus:   http.StatusForbidden,
			wantErrType:  "gift_wallet_recharge_overdraft_limit",
			wantContains: "欠费",
		},
		{
			name:         "group not eligible",
			err:          service.ErrGiftWalletGroupNotEligible,
			wantStatus:   http.StatusForbidden,
			wantErrType:  "gift_wallet_group_not_eligible",
			wantContains: "分组",
		},
		{
			name:         "residual insufficient",
			err:          service.ErrGiftWalletResidualInsufficient,
			wantStatus:   http.StatusForbidden,
			wantErrType:  "gift_wallet_residual_insufficient",
			wantContains: "活动赠金",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, errType, msg, retryAfter := billingErrorDetails(tc.err)
			require.Equal(t, tc.wantStatus, status)
			require.Equal(t, tc.wantErrType, errType)
			require.Equal(t, 0, retryAfter)
			require.NotEmpty(t, msg)
			require.Contains(t, msg, tc.wantContains)
		})
	}
}

func TestClassifyOAuthTelemetryRoute(t *testing.T) {
	ev, entry := classifyOAuthTelemetryRoute("/api/v1/auth/oauth/google/start")
	require.Equal(t, service.RegTelemetryEventOAuthStart, ev)
	require.Equal(t, "google", entry)

	ev, entry = classifyOAuthTelemetryRoute("/api/v1/auth/oauth/linuxdo/callback")
	require.Equal(t, service.RegTelemetryEventOAuthCallback, ev)
	require.Equal(t, "linuxdo", entry)

	ev, entry = classifyOAuthTelemetryRoute("/api/v1/auth/oauth/pending/send-verify-code")
	require.Equal(t, service.RegTelemetryEventSendVerifyCode, ev)
	require.Equal(t, "pending", entry)

	ev, entry = classifyOAuthTelemetryRoute("/api/v1/auth/oauth/pending/create-account")
	require.Equal(t, service.RegTelemetryEventOAuthRegSuccess, ev)
	require.Equal(t, "pending", entry)

	// Bind and payment OAuth routes must not be tracked as registration events.
	ev, _ = classifyOAuthTelemetryRoute("/api/v1/auth/oauth/wechat/bind/start")
	require.Empty(t, ev)
	ev, _ = classifyOAuthTelemetryRoute("/api/v1/auth/oauth/wechat/payment/callback")
	require.Empty(t, ev)
}
