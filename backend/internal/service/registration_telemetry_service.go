package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const (
	RegTelemetrySourceClient = "client"
	RegTelemetrySourceServer = "server"

	RegTelemetryEventPageReady       = "page_ready"
	RegTelemetryEventVerifyEnter     = "verify_enter"
	RegTelemetryEventSubmitClick     = "submit_click"
	RegTelemetryEventSendVerifyCode  = "send_verify_code"
	RegTelemetryEventRegisterAttempt = "register_attempt"
	RegTelemetryEventRegisterSuccess = "register_success"
	RegTelemetryEventOAuthStart      = "oauth_start"
	RegTelemetryEventOAuthCallback   = "oauth_callback"
	RegTelemetryEventOAuthRegSuccess = "oauth_register_success"
)

var allowedClientRegTelemetryEvents = map[string]struct{}{
	RegTelemetryEventPageReady:   {},
	RegTelemetryEventVerifyEnter: {},
	RegTelemetryEventSubmitClick: {},
}

type RegistrationTelemetryEvent struct {
	ID              int64          `json:"id"`
	FlowID          string         `json:"flow_id"`
	EventName       string         `json:"event_name"`
	Source          string         `json:"source"`
	EntryType       string         `json:"entry_type"`
	UserID          *int64         `json:"user_id,omitempty"`
	EmailHash       *string        `json:"email_hash,omitempty"`
	InviteCode      *string        `json:"invite_code,omitempty"`
	BrowserFPHash   *string        `json:"browser_fp_hash,omitempty"`
	ClientIP        *string        `json:"client_ip,omitempty"`
	UserAgent       *string        `json:"user_agent,omitempty"`
	CaptchaVerified *bool          `json:"captcha_verified,omitempty"`
	EmailVerified   *bool          `json:"email_verified,omitempty"`
	Outcome         *string        `json:"outcome,omitempty"`
	Reason          *string        `json:"reason,omitempty"`
	Meta            map[string]any `json:"meta,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
}

type RegistrationTelemetryFilter struct {
	FlowID    string
	EventName string
	Source    string
	EntryType string
	ClientIP  string
	UserID    *int64
}

type RegistrationTelemetryRepository interface {
	Insert(ctx context.Context, ev *RegistrationTelemetryEvent) error
	List(ctx context.Context, filter RegistrationTelemetryFilter, params pagination.PaginationParams) ([]RegistrationTelemetryEvent, *pagination.PaginationResult, error)
}

type RegistrationTelemetryClientInput struct {
	FlowID        string
	EventName     string
	EntryType     string
	InviteCode    string
	BrowserFPHash string
	ClientIP      string
	UserAgent     string
}

type RegistrationTelemetryServerInput struct {
	FlowID          string
	EventName       string
	EntryType       string
	UserID          *int64
	Email           string
	InviteCode      string
	BrowserFPHash   string
	ClientIP        string
	UserAgent       string
	CaptchaVerified *bool
	EmailVerified   *bool
	Outcome         string
	Reason          string
	Meta            map[string]any
}

// RegistrationTelemetryService records privacy-preserving Phase 1 registration funnel
// observation events (observe-only: never blocks signup or stores passwords/verify codes).
type RegistrationTelemetryService struct {
	repo RegistrationTelemetryRepository
}

func NewRegistrationTelemetryService(repo RegistrationTelemetryRepository) *RegistrationTelemetryService {
	return &RegistrationTelemetryService{repo: repo}
}

func HashRegistrationEmail(email string) string {
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("reg-email:" + norm))
	return hex.EncodeToString(sum[:])
}

func NormalizeTelemetryHash(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if len(s) > 64 {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:])
	}
	return s
}

func truncateTelemetryString(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

// RecordClientEvent validates and stores an allowed web registration funnel event.
func (s *RegistrationTelemetryService) RecordClientEvent(ctx context.Context, in RegistrationTelemetryClientInput) bool {
	if s == nil || s.repo == nil {
		return false
	}
	flowID := truncateTelemetryString(in.FlowID, 64)
	eventName := strings.ToLower(strings.TrimSpace(in.EventName))
	if flowID == "" {
		return false
	}
	if _, ok := allowedClientRegTelemetryEvents[eventName]; !ok {
		return false
	}
	ev := &RegistrationTelemetryEvent{
		FlowID:        flowID,
		EventName:     eventName,
		Source:        RegTelemetrySourceClient,
		EntryType:     truncateTelemetryString(strings.ToLower(in.EntryType), 32),
		InviteCode:    optionalTruncatedStr(in.InviteCode, 64),
		BrowserFPHash: optionalTruncatedStr(NormalizeTelemetryHash(in.BrowserFPHash), 64),
		ClientIP:      optionalTruncatedStr(in.ClientIP, 64),
		UserAgent:     optionalTruncatedStr(in.UserAgent, 512),
	}
	if err := s.repo.Insert(ctx, ev); err != nil {
		logger.LegacyPrintf("service.reg_telemetry", "Warning: record client telemetry event failed: %v", err)
		return false
	}
	return true
}

// RecordServerEvent records a server-side registration verification or completion event (best-effort).
func (s *RegistrationTelemetryService) RecordServerEvent(ctx context.Context, in RegistrationTelemetryServerInput) {
	if s == nil || s.repo == nil {
		return
	}
	flowID := truncateTelemetryString(in.FlowID, 64)
	if flowID == "" {
		flowID = "srv-none"
	}
	eventName := truncateTelemetryString(strings.ToLower(in.EventName), 48)
	if eventName == "" {
		return
	}
	ev := &RegistrationTelemetryEvent{
		FlowID:          flowID,
		EventName:       eventName,
		Source:          RegTelemetrySourceServer,
		EntryType:       truncateTelemetryString(strings.ToLower(in.EntryType), 32),
		UserID:          in.UserID,
		EmailHash:       optionalTruncatedStr(HashRegistrationEmail(in.Email), 64),
		InviteCode:      optionalTruncatedStr(in.InviteCode, 64),
		BrowserFPHash:   optionalTruncatedStr(NormalizeTelemetryHash(in.BrowserFPHash), 64),
		ClientIP:        optionalTruncatedStr(in.ClientIP, 64),
		UserAgent:       optionalTruncatedStr(in.UserAgent, 512),
		CaptchaVerified: in.CaptchaVerified,
		EmailVerified:   in.EmailVerified,
		Outcome:         optionalTruncatedStr(in.Outcome, 32),
		Reason:          optionalTruncatedStr(in.Reason, 128),
		Meta:            in.Meta,
	}
	if err := s.repo.Insert(ctx, ev); err != nil {
		logger.LegacyPrintf("service.reg_telemetry", "Warning: record server telemetry event failed: %v", err)
	}
}

func (s *RegistrationTelemetryService) ListEvents(ctx context.Context, filter RegistrationTelemetryFilter, params pagination.PaginationParams) ([]RegistrationTelemetryEvent, *pagination.PaginationResult, error) {
	if s == nil || s.repo == nil {
		page := params.Page
		if page < 1 {
			page = 1
		}
		return []RegistrationTelemetryEvent{}, &pagination.PaginationResult{Page: page, PageSize: params.Limit()}, nil
	}
	return s.repo.List(ctx, filter, params)
}

func optionalTruncatedStr(s string, maxLen int) *string {
	t := truncateTelemetryString(s, maxLen)
	if t == "" {
		return nil
	}
	return &t
}
