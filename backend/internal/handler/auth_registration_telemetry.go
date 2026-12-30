package handler

import (
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	regTelemetryFlowHeader      = "X-Reg-Flow-ID"
	regTelemetryBrowserFPHeader = "X-Reg-Browser-FP"
	regTelemetryFlowCookie      = "reg_flow_id"
	regTelemetryBrowserFPCookie = "reg_browser_fp"
)

type RegistrationTelemetryRequest struct {
	FlowID        string `json:"flow_id" binding:"required"`
	EventName     string `json:"event_name" binding:"required"`
	EntryType     string `json:"entry_type"`
	InviteCode    string `json:"invite_code"`
	BrowserFPHash string `json:"browser_fp_hash"`
}

func (h *AuthHandler) SetRegistrationTelemetryService(svc *service.RegistrationTelemetryService) {
	if h != nil {
		h.regTelemetryService = svc
	}
}

func (h *AuthHandler) SetGiftWalletService(svc *service.GiftWalletService) {
	if h != nil {
		h.giftWalletService = svc
	}
}

// RecordRegistrationTelemetry ingests privacy-preserving web registration funnel events (Phase 1 baseline).
// POST /api/v1/auth/telemetry
func (h *AuthHandler) RecordRegistrationTelemetry(c *gin.Context) {
	var req RegistrationTelemetryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid telemetry payload")
		return
	}
	if h.regTelemetryService != nil {
		h.regTelemetryService.RecordClientEvent(c.Request.Context(), service.RegistrationTelemetryClientInput{
			FlowID:        req.FlowID,
			EventName:     req.EventName,
			EntryType:     req.EntryType,
			InviteCode:    req.InviteCode,
			BrowserFPHash: req.BrowserFPHash,
			ClientIP:      ip.GetClientIP(c),
			UserAgent:     c.GetHeader("User-Agent"),
		})
	}
	if flowID := strings.TrimSpace(req.FlowID); flowID != "" {
		c.SetCookie(regTelemetryFlowCookie, flowID, 1800, "/", "", false, true)
	}
	if fp := strings.TrimSpace(req.BrowserFPHash); fp != "" {
		c.SetCookie(regTelemetryBrowserFPCookie, fp, 1800, "/", "", false, true)
	}
	response.Success(c, gin.H{"recorded": true})
}

func extractRegFlowAndFP(c *gin.Context) (flowID, browserFP string) {
	if c == nil {
		return "", ""
	}
	flowID = strings.TrimSpace(c.GetHeader(regTelemetryFlowHeader))
	if flowID == "" {
		flowID = strings.TrimSpace(c.Query("reg_flow_id"))
	}
	if flowID == "" {
		if v, err := c.Cookie(regTelemetryFlowCookie); err == nil {
			flowID = strings.TrimSpace(v)
		}
	}
	browserFP = strings.TrimSpace(c.GetHeader(regTelemetryBrowserFPHeader))
	if browserFP == "" {
		browserFP = strings.TrimSpace(c.Query("reg_browser_fp"))
	}
	if browserFP == "" {
		if v, err := c.Cookie(regTelemetryBrowserFPCookie); err == nil {
			browserFP = strings.TrimSpace(v)
		}
	}
	return flowID, browserFP
}

// RegistrationTelemetryObserverMiddleware observes OAuth registration start/callback/completion routes
// without modifying or blocking any existing OAuth flow.
func (h *AuthHandler) RegistrationTelemetryObserverMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if h == nil || h.regTelemetryService == nil {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		eventName, entryType := classifyOAuthTelemetryRoute(path)
		if eventName == "" {
			c.Next()
			return
		}

		flowID, browserFP := extractRegFlowAndFP(c)
		inviteCode := strings.TrimSpace(c.Query("aff_code"))
		if inviteCode == "" {
			inviteCode = strings.TrimSpace(c.Query("invitation_code"))
		}

		// Preserve flow_id & browser_fp across OAuth redirect hops via short-lived cookie.
		if eventName == service.RegTelemetryEventOAuthStart && flowID != "" {
			c.SetCookie(regTelemetryFlowCookie, flowID, 1800, "/", "", false, true)
			if browserFP != "" {
				c.SetCookie(regTelemetryBrowserFPCookie, browserFP, 1800, "/", "", false, true)
			}
		}

		c.Next()

		status := c.Writer.Status()
		outcome := "ok"
		if status >= http.StatusBadRequest {
			outcome = "rejected"
		}
		h.regTelemetryService.RecordServerEvent(c.Request.Context(), service.RegistrationTelemetryServerInput{
			FlowID:        flowID,
			EventName:     eventName,
			EntryType:     entryType,
			InviteCode:    inviteCode,
			BrowserFPHash: browserFP,
			ClientIP:      ip.GetClientIP(c),
			UserAgent:     c.GetHeader("User-Agent"),
			Outcome:       outcome,
			Meta: map[string]any{
				"http_status": status,
				"method":      c.Request.Method,
			},
		})
	}
}

func classifyOAuthTelemetryRoute(path string) (eventName, entryType string) {
	p := strings.ToLower(strings.TrimSpace(path))
	if !strings.Contains(p, "/auth/oauth/") {
		return "", ""
	}
	if strings.Contains(p, "/bind/") || strings.Contains(p, "/payment/") {
		return "", ""
	}
	for _, provider := range []string{"github", "google", "linuxdo", "wechat", "oidc", "dingtalk", "pending"} {
		if strings.Contains(p, "/oauth/"+provider+"/") {
			entryType = provider
			break
		}
	}
	switch {
	case strings.HasSuffix(p, "/start"):
		return service.RegTelemetryEventOAuthStart, entryType
	case strings.HasSuffix(p, "/callback"):
		return service.RegTelemetryEventOAuthCallback, entryType
	case strings.HasSuffix(p, "/send-verify-code"):
		return service.RegTelemetryEventSendVerifyCode, entryType
	case strings.HasSuffix(p, "/complete-registration"), strings.HasSuffix(p, "/create-account"):
		return service.RegTelemetryEventOAuthRegSuccess, entryType
	default:
		return "", ""
	}
}
