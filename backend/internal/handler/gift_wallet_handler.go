package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GiftWalletHandler serves user-facing gift wallet read, Phase 2 activation, Phase 3 campaign, and Phase 4 lottery endpoints.
type GiftWalletHandler struct {
	giftWalletService     *service.GiftWalletService
	giftActivationService *service.GiftActivationService
	giftCampaignService   *service.GiftCampaignService
	giftLotteryService    *service.GiftLotteryService
	userService           *service.UserService
}

func NewGiftWalletHandler(
	giftWalletService *service.GiftWalletService,
	giftActivationService *service.GiftActivationService,
	giftCampaignService *service.GiftCampaignService,
	giftLotteryService *service.GiftLotteryService,
	userService *service.UserService,
) *GiftWalletHandler {
	return &GiftWalletHandler{
		giftWalletService:     giftWalletService,
		giftActivationService: giftActivationService,
		giftCampaignService:   giftCampaignService,
		giftLotteryService:    giftLotteryService,
		userService:           userService,
	}
}

// GetSummary GET /api/v1/user/gift-wallet/summary
func (h *GiftWalletHandler) GetSummary(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	summary, err := h.giftWalletService.GetUserSummary(c.Request.Context(), user)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, summary)
}

// ListLots GET /api/v1/user/gift-wallet/lots
func (h *GiftWalletHandler) ListLots(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	uid := subject.UserID
	items, pag, err := h.giftWalletService.ListLots(c.Request.Context(), service.GiftWalletLotFilter{
		UserID:     &uid,
		SourceType: c.Query("source_type"),
		Status:     c.Query("status"),
	}, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// ListLedger GET /api/v1/user/gift-wallet/ledger
func (h *GiftWalletHandler) ListLedger(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	uid := subject.UserID
	items, pag, err := h.giftWalletService.ListLedger(c.Request.Context(), service.GiftWalletLedgerFilter{
		UserID:     &uid,
		EntryType:  c.Query("entry_type"),
		SourceType: c.Query("source_type"),
		RequestID:  c.Query("request_id"),
	}, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}

// GetActivationStatus GET /api/v1/user/gift-wallet/activation/status
func (h *GiftWalletHandler) GetActivationStatus(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out, err := h.giftActivationService.GetUserActivationStatus(c.Request.Context(), user)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// CreateActivationCode POST /api/v1/user/gift-wallet/activation/code
func (h *GiftWalletHandler) CreateActivationCode(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	code, err := h.giftActivationService.CreateActivationCode(c.Request.Context(), user)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, code)
}

type giftActivationVerifyCaptchaRequest struct {
	TurnstileToken        string `json:"turnstile_token"`
	TencentCaptchaTicket  string `json:"tencent_captcha_ticket"`
	TencentCaptchaRandstr string `json:"tencent_captcha_randstr"`
}

// VerifyActivationCaptcha POST /api/v1/user/gift-wallet/activation/verify-captcha
func (h *GiftWalletHandler) VerifyActivationCaptcha(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req giftActivationVerifyCaptchaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out, err := h.giftActivationService.VerifySecondaryCaptcha(c.Request.Context(), user, service.CaptchaProof{
		TurnstileToken: req.TurnstileToken,
		TencentTicket:  req.TencentCaptchaTicket,
		TencentRandstr: req.TencentCaptchaRandstr,
	}, ip.GetClientIP(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

type giftActivationAppealRequest struct {
	Reason string `json:"reason"`
}

// SubmitActivationAppeal POST /api/v1/user/gift-wallet/activation/appeal
func (h *GiftWalletHandler) SubmitActivationAppeal(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req giftActivationAppealRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out, err := h.giftActivationService.SubmitAppeal(c.Request.Context(), user, req.Reason)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// GetPublicActiveCampaign GET /api/v1/auth/active-campaign
func (h *GiftWalletHandler) GetPublicActiveCampaign(c *gin.Context) {
	if h.giftCampaignService == nil {
		response.Success(c, &service.PublicActiveCampaign{Active: false})
		return
	}
	out, err := h.giftCampaignService.GetPublicActiveCampaign(c.Request.Context())
	if err != nil {
		response.Success(c, &service.PublicActiveCampaign{Active: false})
		return
	}
	response.Success(c, out)
}

// GetUserInviteProgress GET /api/v1/user/gift-wallet/invite-progress
func (h *GiftWalletHandler) GetUserInviteProgress(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	if h.giftCampaignService == nil {
		response.Success(c, &service.UserInviteProgressResponse{Enabled: false, Items: []service.UserInviteProgressItem{}})
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out, err := h.giftCampaignService.GetUserInviteProgress(c.Request.Context(), user)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// ---- Phase 4: Occasional Lotteries ----

// ListUserLotteries GET /api/v1/user/gift-wallet/lotteries
func (h *GiftWalletHandler) ListUserLotteries(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	if h.giftLotteryService == nil {
		response.Success(c, []service.UserLotteryView{})
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items, err := h.giftLotteryService.ListUserLotteries(c.Request.Context(), user)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// ClaimLotteryChance POST /api/v1/user/gift-wallet/lotteries/:id/claim-chance
func (h *GiftWalletHandler) ClaimLotteryChance(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	chance, err := h.giftLotteryService.ClaimTaskChance(c.Request.Context(), user, id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, chance)
}

type giftLotteryDrawRequest struct {
	IdempotencyKey        string `json:"idempotency_key"`
	TurnstileToken        string `json:"turnstile_token"`
	TencentCaptchaTicket  string `json:"tencent_captcha_ticket"`
	TencentCaptchaRandstr string `json:"tencent_captcha_randstr"`
}

// DrawLottery POST /api/v1/user/gift-wallet/lotteries/:id/draw
func (h *GiftWalletHandler) DrawLottery(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	var req giftLotteryDrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	rec, err := h.giftLotteryService.ExecuteDraw(
		c.Request.Context(),
		user,
		id,
		req.IdempotencyKey,
		service.CaptchaProof{
			TurnstileToken: req.TurnstileToken,
			TencentTicket:  req.TencentCaptchaTicket,
			TencentRandstr: req.TencentCaptchaRandstr,
		},
		ip.GetClientIP(c),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, rec)
}

type giftLotteryEnrollRequest struct {
	TurnstileToken        string `json:"turnstile_token"`
	TencentCaptchaTicket  string `json:"tencent_captcha_ticket"`
	TencentCaptchaRandstr string `json:"tencent_captcha_randstr"`
}

// EnrollLottery POST /api/v1/user/gift-wallet/lotteries/:id/enroll
func (h *GiftWalletHandler) EnrollLottery(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid lottery ID")
		return
	}
	var req giftLotteryEnrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	entry, err := h.giftLotteryService.EnrollScheduledLottery(
		c.Request.Context(),
		user,
		id,
		service.CaptchaProof{
			TurnstileToken: req.TurnstileToken,
			TencentTicket:  req.TencentCaptchaTicket,
			TencentRandstr: req.TencentCaptchaRandstr,
		},
		ip.GetClientIP(c),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, entry)
}

// ListUserLotteryDraws GET /api/v1/user/gift-wallet/lotteries/draws
func (h *GiftWalletHandler) ListUserLotteryDraws(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, pag, err := h.giftLotteryService.ListUserDraws(c.Request.Context(), subject.UserID, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, pag.Total, pag.Page, pag.PageSize)
}
