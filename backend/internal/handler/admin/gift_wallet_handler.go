package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GiftWalletHandler serves admin gift wallet configuration, manual operations,
// Phase 1 registration telemetry logs, Phase 2 campaign risk & QQ activation review,
// Phase 3 register/invite campaign management, analytics & consumption abuse,
// and Phase 4 occasional lotteries & complete operations review report endpoints.
type GiftWalletHandler struct {
	giftWalletService     *service.GiftWalletService
	giftActivationService *service.GiftActivationService
	giftCampaignService   *service.GiftCampaignService
	giftLotteryService    *service.GiftLotteryService
	regTelemetryService   *service.RegistrationTelemetryService
}

func NewGiftWalletHandler(
	giftWalletService *service.GiftWalletService,
	giftActivationService *service.GiftActivationService,
	giftCampaignService *service.GiftCampaignService,
	giftLotteryService *service.GiftLotteryService,
	regTelemetryService *service.RegistrationTelemetryService,
) *GiftWalletHandler {
	return &GiftWalletHandler{
		giftWalletService:     giftWalletService,
		giftActivationService: giftActivationService,
		giftCampaignService:   giftCampaignService,
		giftLotteryService:    giftLotteryService,
		regTelemetryService:   regTelemetryService,
	}
}

// GetConfig GET /api/v1/admin/gift-wallet/config
func (h *GiftWalletHandler) GetConfig(c *gin.Context) {
	out, err := h.giftWalletService.GetAdminConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// UpdateConfig PUT /api/v1/admin/gift-wallet/config
func (h *GiftWalletHandler) UpdateConfig(c *gin.Context) {
	var req service.GiftWalletConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftWalletService.UpdateConfig(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ListLots GET /api/v1/admin/gift-wallet/lots
func (h *GiftWalletHandler) ListLots(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter := service.GiftWalletLotFilter{
		SourceType: c.Query("source_type"),
		Status:     c.Query("status"),
	}
	if raw := c.Query("user_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			filter.UserID = &id
		}
	}
	if raw := c.Query("campaign_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			filter.CampaignID = &id
		}
	}
	items, pag, err := h.giftWalletService.ListLots(c.Request.Context(), filter, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// ListLedger GET /api/v1/admin/gift-wallet/ledger
func (h *GiftWalletHandler) ListLedger(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter := service.GiftWalletLedgerFilter{
		EntryType:  c.Query("entry_type"),
		SourceType: c.Query("source_type"),
		RequestID:  c.Query("request_id"),
	}
	if raw := c.Query("user_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			filter.UserID = &id
		}
	}
	if raw := c.Query("lot_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			filter.LotID = &id
		}
	}
	items, pag, err := h.giftWalletService.ListLedger(c.Request.Context(), filter, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// ManualGrant POST /api/v1/admin/gift-wallet/grant
func (h *GiftWalletHandler) ManualGrant(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	var req service.GiftWalletManualGrantInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	lot, err := h.giftWalletService.ManualGrant(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, lot)
}

// ReverseLot POST /api/v1/admin/gift-wallet/reverse
func (h *GiftWalletHandler) ReverseLot(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	var req service.GiftWalletReverseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	lot, err := h.giftWalletService.ReverseLot(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, lot)
}

// BatchExtendExpiry POST /api/v1/admin/gift-wallet/batch-extend
func (h *GiftWalletHandler) BatchExtendExpiry(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	var req service.GiftWalletBatchExtendInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	res, err := h.giftWalletService.BatchExtendExpiry(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// ListRegistrationTelemetry GET /api/v1/admin/gift-wallet/registration-telemetry
func (h *GiftWalletHandler) ListRegistrationTelemetry(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	filter := service.RegistrationTelemetryFilter{
		FlowID:    c.Query("flow_id"),
		EventName: c.Query("event_name"),
		Source:    c.Query("source"),
		EntryType: c.Query("entry_type"),
		ClientIP:  c.Query("client_ip"),
	}
	if raw := c.Query("user_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			filter.UserID = &id
		}
	}
	items, pag, err := h.regTelemetryService.ListEvents(c.Request.Context(), filter, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// ---- Phase 2: Campaign Risk & QQ Group Activation ----

// GetActivationConfig GET /api/v1/admin/campaign-risk/config
func (h *GiftWalletHandler) GetActivationConfig(c *gin.Context) {
	cfg := h.giftActivationService.GetConfig(c.Request.Context())
	response.Success(c, cfg)
}

// UpdateActivationConfig PUT /api/v1/admin/campaign-risk/config
func (h *GiftWalletHandler) UpdateActivationConfig(c *gin.Context) {
	var req service.CampaignActivationConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftActivationService.UpdateConfig(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ListActivations GET /api/v1/admin/campaign-risk/activations
func (h *GiftWalletHandler) ListActivations(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter := service.GiftActivationFilter{
		Status:       c.Query("status"),
		AppealStatus: c.Query("appeal_status"),
		RiskLevel:    c.Query("risk_level"),
		Signal:       c.Query("signal"),
		QQOpenID:     c.Query("qq_openid"),
		OverdueOnly:  c.Query("overdue_only") == "true" || c.Query("overdue_only") == "1",
	}
	if raw := c.Query("user_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			filter.UserID = &id
		}
	}
	items, pag, err := h.giftActivationService.ListActivations(c.Request.Context(), filter, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// GetActivationDetail GET /api/v1/admin/campaign-risk/activations/:id
func (h *GiftWalletHandler) GetActivationDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activation ID")
		return
	}
	detail, err := h.giftActivationService.GetActivationDetail(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

type adminActivationDecideRequest struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
}

// DecideActivation POST /api/v1/admin/campaign-risk/activations/:id/decide
func (h *GiftWalletHandler) DecideActivation(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activation ID")
		return
	}
	var req adminActivationDecideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftActivationService.AdminDecide(c.Request.Context(), id, subject.UserID, req.Decision, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ResolveActivationAppeal POST /api/v1/admin/campaign-risk/activations/:id/resolve-appeal
func (h *GiftWalletHandler) ResolveActivationAppeal(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activation ID")
		return
	}
	var req adminActivationDecideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftActivationService.AdminResolveAppeal(c.Request.Context(), id, subject.UserID, req.Decision, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ExpireTimedOutActivations POST /api/v1/admin/campaign-risk/activations/expire-sweep
func (h *GiftWalletHandler) ExpireTimedOutActivations(c *gin.Context) {
	count, err := h.giftActivationService.ExpireTimedOutActivations(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"expired_count": count})
}

// ListQQBindingHistory GET /api/v1/admin/campaign-risk/qq-binding-history
func (h *GiftWalletHandler) ListQQBindingHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter := service.QQBindingHistoryFilter{
		AppID:    c.Query("app_id"),
		QQOpenID: c.Query("qq_openid"),
	}
	if raw := c.Query("user_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			filter.UserID = &id
		}
	}
	items, pag, err := h.giftActivationService.ListQQBindingHistory(c.Request.Context(), filter, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// ---- Phase 3: Register/Invite Gift Campaigns, Analytics & Consumption Abuse ----

// ListCampaigns GET /api/v1/admin/gift-campaigns
func (h *GiftWalletHandler) ListCampaigns(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, pag, err := h.giftCampaignService.ListCampaigns(c.Request.Context(), c.Query("status"), pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// GetCampaign GET /api/v1/admin/gift-campaigns/:id
func (h *GiftWalletHandler) GetCampaign(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid campaign ID")
		return
	}
	out, err := h.giftCampaignService.GetCampaign(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// CreateCampaign POST /api/v1/admin/gift-campaigns
func (h *GiftWalletHandler) CreateCampaign(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	var req service.GiftCampaignUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftCampaignService.CreateCampaign(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// UpdateCampaign PUT /api/v1/admin/gift-campaigns/:id
func (h *GiftWalletHandler) UpdateCampaign(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid campaign ID")
		return
	}
	var req service.GiftCampaignUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftCampaignService.UpdateCampaign(c.Request.Context(), id, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

type adminCampaignStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// SetCampaignStatus POST /api/v1/admin/gift-campaigns/:id/status
func (h *GiftWalletHandler) SetCampaignStatus(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid campaign ID")
		return
	}
	var req adminCampaignStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftCampaignService.SetCampaignStatus(c.Request.Context(), id, subject.UserID, req.Status, req.Reason)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ListCampaignAudit GET /api/v1/admin/gift-campaigns/:id/audit
func (h *GiftWalletHandler) ListCampaignAudit(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid campaign ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, pag, err := h.giftCampaignService.ListConfigAudit(c.Request.Context(), id, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// GetCampaignReport GET /api/v1/admin/gift-campaigns/:id/report
func (h *GiftWalletHandler) GetCampaignReport(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid campaign ID")
		return
	}
	out, err := h.giftCampaignService.GetCampaignReport(c.Request.Context(), id, c.Query("start_date"), c.Query("end_date"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

type adminDecideInviteRequest struct {
	Approve bool   `json:"approve"`
	Note    string `json:"note"`
}

// DecideInviteReward POST /api/v1/admin/gift-campaigns/activations/:id/decide-invite
func (h *GiftWalletHandler) DecideInviteReward(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activation ID")
		return
	}
	var req adminDecideInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftCampaignService.DecideInviteReward(c.Request.Context(), id, subject.UserID, req.Approve, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ListConsumptionAbuseAlerts GET /api/v1/admin/gift-campaigns/abuse-alerts
func (h *GiftWalletHandler) ListConsumptionAbuseAlerts(c *gin.Context) {
	lookbackHours, _ := strconv.Atoi(c.DefaultQuery("lookback_hours", "24"))
	minUsers, _ := strconv.Atoi(c.DefaultQuery("min_users", "3"))
	items, err := h.giftCampaignService.ListConsumptionAbuseAlerts(c.Request.Context(), lookbackHours, minUsers)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// ReverseAbuseUnusedGift POST /api/v1/admin/gift-campaigns/abuse-alerts/reverse-unused
func (h *GiftWalletHandler) ReverseAbuseUnusedGift(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	var req service.ReverseAbuseUnusedGiftInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftCampaignService.ReverseAbuseUsersUnusedGift(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ---- Phase 4: Occasional Lotteries & Complete Operations Review Report ----

// ListLotteries GET /api/v1/admin/gift-lotteries
func (h *GiftWalletHandler) ListLotteries(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, pag, err := h.giftLotteryService.ListAdminLotteries(c.Request.Context(), c.Query("status"), pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// GetLottery GET /api/v1/admin/gift-lotteries/:id
func (h *GiftWalletHandler) GetLottery(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	out, err := h.giftLotteryService.GetAdminLottery(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// CreateLottery POST /api/v1/admin/gift-lotteries
func (h *GiftWalletHandler) CreateLottery(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	var req service.GiftLotteryUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftLotteryService.CreateLottery(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// UpdateLottery PUT /api/v1/admin/gift-lotteries/:id
func (h *GiftWalletHandler) UpdateLottery(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	var req service.GiftLotteryUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftLotteryService.UpdateLottery(c.Request.Context(), id, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

type adminLotteryStatusRequest struct {
	Status string `json:"status"`
}

// SetLotteryStatus POST /api/v1/admin/gift-lotteries/:id/status
func (h *GiftWalletHandler) SetLotteryStatus(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	var req adminLotteryStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftLotteryService.SetLotteryStatus(c.Request.Context(), id, subject.UserID, req.Status)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ListLotteryDraws GET /api/v1/admin/gift-lotteries/draws
func (h *GiftWalletHandler) ListLotteryDraws(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	var lotteryID, userID *int64
	if raw := c.Query("lottery_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			lotteryID = &id
		}
	}
	if raw := c.Query("user_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			userID = &id
		}
	}
	fulfillmentStatus := c.Query("fulfillment_status")
	items, pag, err := h.giftLotteryService.ListAdminDraws(c.Request.Context(), lotteryID, userID, fulfillmentStatus, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// RestockLotteryPrize POST /api/v1/admin/gift-lotteries/:id/prizes/:prizeId/restock
func (h *GiftWalletHandler) RestockLotteryPrize(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	lotteryID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || lotteryID <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	prizeID, err := strconv.ParseInt(c.Param("prizeId"), 10, 64)
	if err != nil || prizeID <= 0 {
		response.BadRequest(c, "Invalid prize ID")
		return
	}
	var req service.GiftLotteryRestockInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftLotteryService.RestockPrize(c.Request.Context(), lotteryID, prizeID, subject.UserID, req.Delta)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ListLotteryPrizeItems GET /api/v1/admin/gift-lotteries/:id/prizes/:prizeId/items
func (h *GiftWalletHandler) ListLotteryPrizeItems(c *gin.Context) {
	lotteryID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || lotteryID <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	prizeID, err := strconv.ParseInt(c.Param("prizeId"), 10, 64)
	if err != nil || prizeID <= 0 {
		response.BadRequest(c, "Invalid prize ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	items, pag, err := h.giftLotteryService.ListPrizeItems(c.Request.Context(), lotteryID, prizeID, c.Query("status"), pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// ImportLotteryPrizeItems POST /api/v1/admin/gift-lotteries/:id/prizes/:prizeId/items
func (h *GiftWalletHandler) ImportLotteryPrizeItems(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	lotteryID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || lotteryID <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	prizeID, err := strconv.ParseInt(c.Param("prizeId"), 10, 64)
	if err != nil || prizeID <= 0 {
		response.BadRequest(c, "Invalid prize ID")
		return
	}
	var req service.GiftLotteryImportItemsInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftLotteryService.ImportPrizeItems(c.Request.Context(), lotteryID, prizeID, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// DeleteLotteryPrizeItem DELETE /api/v1/admin/gift-lotteries/:id/prizes/:prizeId/items/:itemId
func (h *GiftWalletHandler) DeleteLotteryPrizeItem(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	lotteryID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || lotteryID <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	prizeID, err := strconv.ParseInt(c.Param("prizeId"), 10, 64)
	if err != nil || prizeID <= 0 {
		response.BadRequest(c, "Invalid prize ID")
		return
	}
	itemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
	if err != nil || itemID <= 0 {
		response.BadRequest(c, "Invalid item ID")
		return
	}
	if err := h.giftLotteryService.DeletePrizeItem(c.Request.Context(), lotteryID, prizeID, itemID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, map[string]any{"deleted": true})
}

// FulfillLotteryDraw POST /api/v1/admin/gift-lotteries/draws/:drawId/fulfill
func (h *GiftWalletHandler) FulfillLotteryDraw(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	drawID, err := strconv.ParseInt(c.Param("drawId"), 10, 64)
	if err != nil || drawID <= 0 {
		response.BadRequest(c, "Invalid draw ID")
		return
	}
	var req service.GiftLotteryFulfillDrawInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	out, err := h.giftLotteryService.FulfillDraw(c.Request.Context(), drawID, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ListLotteryEntries GET /api/v1/admin/gift-lotteries/:id/entries
func (h *GiftWalletHandler) ListLotteryEntries(c *gin.Context) {
	lotteryID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || lotteryID <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	items, pag, err := h.giftLotteryService.ListAdminEntries(c.Request.Context(), lotteryID, c.Query("status"), pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// SettleLottery POST /api/v1/admin/gift-lotteries/:id/settle
func (h *GiftWalletHandler) SettleLottery(c *gin.Context) {
	subject, _ := middleware2.GetAuthSubjectFromContext(c)
	lotteryID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || lotteryID <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	out, err := h.giftLotteryService.SettleScheduledLotteryNow(c.Request.Context(), lotteryID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// GetOperationsReviewReport GET /api/v1/admin/gift-campaigns/review-report
func (h *GiftWalletHandler) GetOperationsReviewReport(c *gin.Context) {
	out, err := h.giftLotteryService.GetOperationsReviewReport(c.Request.Context(), c.Query("start_date"), c.Query("end_date"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}
