package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// IQGalleryHandler 用户侧测智画廊（fork 扩展）：可见分组的测智状态、公开作品与作品预览。
type IQGalleryHandler struct {
	svc *service.IQGroupTestService
}

func NewIQGalleryHandler(svc *service.IQGroupTestService) *IQGalleryHandler {
	return &IQGalleryHandler{svc: svc}
}

// iqArtworkCSP 让作品里的脚本能跑，但文档处于不透明来源（sandbox 不含 allow-same-origin），
// 读不到站点 Cookie / localStorage，也不能联网；在新标签页直接打开同样生效。
const iqArtworkCSP = "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; " +
	"img-src data: blob:; font-src data:; media-src data: blob:; connect-src 'none'; form-action 'none'; " +
	"base-uri 'none'; frame-ancestors 'self'"

func (h *IQGalleryHandler) userID(c *gin.Context) (int64, bool) {
	if h.svc == nil {
		response.Error(c, http.StatusServiceUnavailable, "测智画廊不可用")
		return 0, false
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

// ListGroups GET /api/v1/iq-gallery/groups —— 可选分组及测智状态（渠道状态页也用它）。
func (h *IQGalleryHandler) ListGroups(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok {
		return
	}
	groups, err := h.svc.ListGalleryGroups(c.Request.Context(), userID, c.GetHeader("Accept-Language"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, groups)
}

// ListItems GET /api/v1/iq-gallery/items?group_id=&benchmark=&page=&page_size=
func (h *IQGalleryHandler) ListItems(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	if pageSize > 100 {
		pageSize = 100
	}
	groupID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("group_id")), 10, 64)
	items, total, err := h.svc.ListGalleryItems(c.Request.Context(), userID, c.GetHeader("Accept-Language"), service.IQGalleryFilter{
		GroupID:   groupID,
		Benchmark: strings.TrimSpace(c.Query("benchmark")),
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

// GetItem GET /api/v1/iq-gallery/items/:id —— 单件作品（含源码）。
func (h *IQGalleryHandler) GetItem(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "invalid id")
		return
	}
	item, err := h.svc.GetGalleryItem(c.Request.Context(), userID, c.GetHeader("Accept-Language"), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

// ServePreview GET /api/v1/iq-preview/:token —— 凭短时能力令牌提供作品 HTML（无需登录）。
func (h *IQGalleryHandler) ServePreview(c *gin.Context) {
	if h.svc == nil {
		c.Status(http.StatusNotFound)
		return
	}
	html, err := h.svc.ArtworkHTMLByToken(c.Request.Context(), strings.TrimSpace(c.Param("token")))
	if err != nil {
		if errors.Is(err, service.ErrIQArtworkTokenInvalid) {
			c.Status(http.StatusGone)
			return
		}
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("Cross-Origin-Resource-Policy", "same-origin")
	c.Header("Content-Security-Policy", iqArtworkCSP)
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}
