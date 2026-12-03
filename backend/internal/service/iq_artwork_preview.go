package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
)

// 测智作品预览令牌：作品 HTML 由公开路由 /api/v1/iq-preview/:token 提供，
// 令牌用 SecretEncryptor（AES-GCM）加密 {版本, 记录 id, 过期时间}，带用途前缀，
// 不含任何用户凭据，多实例之间都能校验。写法参照插件 UI 能力令牌（plugin_manager.go）。

const (
	iqArtworkTokenPrefix = "iq-artwork-preview:v1:"
	IQArtworkPreviewTTL  = 30 * time.Minute
	IQArtworkPreviewPath = "/api/v1/iq-preview/"
)

var ErrIQArtworkTokenInvalid = errors.New("iq artwork preview token invalid")

type iqArtworkClaims struct {
	Version  int   `json:"v"`
	ResultID int64 `json:"rid"`
	Expires  int64 `json:"exp"`
}

// CreateArtworkPreviewToken 为一条检测记录签发预览令牌。
func (s *IQGroupTestService) CreateArtworkPreviewToken(resultID int64, ttl time.Duration) (string, time.Time, error) {
	if s.encryptor == nil {
		return "", time.Time{}, errors.New("encryptor unavailable")
	}
	if resultID <= 0 || ttl <= 0 || ttl > 2*time.Hour {
		return "", time.Time{}, ErrIQArtworkTokenInvalid
	}
	expires := s.now().Add(ttl)
	raw, err := json.Marshal(iqArtworkClaims{Version: 1, ResultID: resultID, Expires: expires.Unix()})
	if err != nil {
		return "", time.Time{}, err
	}
	encrypted, err := s.encryptor.Encrypt(iqArtworkTokenPrefix + string(raw))
	if err != nil {
		return "", time.Time{}, err
	}
	return base64.RawURLEncoding.EncodeToString([]byte(encrypted)), expires, nil
}

// ResolveArtworkPreviewToken 校验令牌并返回记录 id。
func (s *IQGroupTestService) ResolveArtworkPreviewToken(token string) (int64, error) {
	if s.encryptor == nil || len(token) == 0 || len(token) > 4096 {
		return 0, ErrIQArtworkTokenInvalid
	}
	encrypted, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0, ErrIQArtworkTokenInvalid
	}
	plaintext, err := s.encryptor.Decrypt(string(encrypted))
	if err != nil {
		return 0, ErrIQArtworkTokenInvalid
	}
	plaintext, ok := strings.CutPrefix(plaintext, iqArtworkTokenPrefix)
	if !ok {
		return 0, ErrIQArtworkTokenInvalid
	}
	var claims iqArtworkClaims
	dec := json.NewDecoder(strings.NewReader(plaintext))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&claims); err != nil || claims.Version != 1 || claims.ResultID <= 0 {
		return 0, ErrIQArtworkTokenInvalid
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return 0, ErrIQArtworkTokenInvalid
	}
	now := s.now().Unix()
	if now >= claims.Expires || claims.Expires > now+int64((2*time.Hour)/time.Second) {
		return 0, ErrIQArtworkTokenInvalid
	}
	return claims.ResultID, nil
}

// artworkPreviewURL 返回作品预览的相对地址；签发失败时返回空串（前端显示占位）。
func (s *IQGroupTestService) artworkPreviewURL(resultID int64) string {
	token, _, err := s.CreateArtworkPreviewToken(resultID, IQArtworkPreviewTTL)
	if err != nil {
		return ""
	}
	return IQArtworkPreviewPath + token
}

// ArtworkHTMLByToken 校验令牌并返回作品源码。
func (s *IQGroupTestService) ArtworkHTMLByToken(ctx context.Context, token string) (string, error) {
	id, err := s.ResolveArtworkPreviewToken(token)
	if err != nil {
		return "", err
	}
	html, err := s.repo.GetGroupResultHTML(ctx, id)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(html) == "" {
		return "", ErrIQGroupResultNotFound
	}
	return html, nil
}
