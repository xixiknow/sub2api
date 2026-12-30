//go:build unit

package middleware

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsBatchImageGatewayRequest(t *testing.T) {
	require.True(t, isBatchImageGatewayRequest("/v1/images/batches"))
	require.True(t, isBatchImageGatewayRequest("/v1/images/batches/123"))
	require.True(t, isBatchImageGatewayRequest("/api/v1/images/batches"))
	require.False(t, isBatchImageGatewayRequest("/v1/images/generations"))
	require.False(t, isBatchImageGatewayRequest("/v1/messages"))
	require.False(t, isBatchImageGatewayRequest("/v1/responses"))
}
