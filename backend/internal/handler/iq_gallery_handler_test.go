//go:build unit

package handler

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type iqPreviewRepoStub struct {
	service.IQGroupTestRepository
	html map[int64]string
}

func (s *iqPreviewRepoStub) GetGroupResultHTML(_ context.Context, id int64) (string, error) {
	h, ok := s.html[id]
	if !ok {
		return "", service.ErrIQGroupResultNotFound
	}
	return h, nil
}

type iqPreviewEncryptor struct{}

func (iqPreviewEncryptor) Encrypt(p string) (string, error) {
	return "enc:" + base64.StdEncoding.EncodeToString([]byte(p)), nil
}

func (iqPreviewEncryptor) Decrypt(c string) (string, error) {
	raw, ok := strings.CutPrefix(c, "enc:")
	if !ok {
		return "", errors.New("bad ciphertext")
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	return string(b), err
}

func TestIQGalleryServePreviewHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &iqPreviewRepoStub{html: map[int64]string{5: "<html><script>animate()</script></html>"}}
	svc := service.NewIQGroupTestService(repo, nil, nil, nil, nil, iqPreviewEncryptor{}, nil)
	h := NewIQGalleryHandler(svc)
	router := gin.New()
	router.GET("/api/v1/iq-preview/:token", h.ServePreview)

	token, _, err := svc.CreateArtworkPreviewToken(5, time.Minute)
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/iq-preview/"+token, nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "animate()")
	require.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	csp := rec.Header().Get("Content-Security-Policy")
	require.Contains(t, csp, "sandbox allow-scripts")
	require.NotContains(t, csp, "allow-same-origin")
	require.Contains(t, csp, "connect-src 'none'")
	require.Contains(t, csp, "frame-ancestors 'self'")
	require.Equal(t, "SAMEORIGIN", rec.Header().Get("X-Frame-Options"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/iq-preview/not-a-token", nil))
	require.Equal(t, http.StatusGone, rec.Code)

	missing, _, err := svc.CreateArtworkPreviewToken(6, time.Minute)
	require.NoError(t, err)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/iq-preview/"+missing, nil))
	require.Equal(t, http.StatusNotFound, rec.Code)
}
