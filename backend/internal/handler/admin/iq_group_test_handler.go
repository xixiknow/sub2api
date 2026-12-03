package admin

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// 分组测智管理接口（fork 扩展，挂在 /admin/iq 下）：manxue 设置、可选 Key、计划、检测记录。

func (h *IQTestHandler) groupService(c *gin.Context) (*service.IQGroupTestService, bool) {
	if h.group == nil {
		response.Error(c, http.StatusServiceUnavailable, "分组测智不可用")
		return nil, false
	}
	return h.group, true
}

func iqAdminUserID(c *gin.Context) (int64, bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

func iqQueryInt64(c *gin.Context, name string) int64 {
	v, _ := strconv.ParseInt(strings.TrimSpace(c.Query(name)), 10, 64)
	if v < 0 {
		return 0
	}
	return v
}

func iqQueryBool(c *gin.Context, name string) bool {
	v, _ := strconv.ParseBool(strings.TrimSpace(c.Query(name)))
	return v
}

// GetManxueConfig GET /admin/iq/manxue-config
func (h *IQTestHandler) GetManxueConfig(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	cfg, err := svc.GetManxueConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// UpdateManxueConfig PUT /admin/iq/manxue-config
func (h *IQTestHandler) UpdateManxueConfig(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	var req service.IQManxueConfigUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cfg, err := svc.UpdateManxueConfig(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// ListGroupKeys GET /admin/iq/group-keys —— 当前管理员自己的 API Key。
func (h *IQTestHandler) ListGroupKeys(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	userID, ok := iqAdminUserID(c)
	if !ok {
		return
	}
	keys, err := svc.ListGroupKeyOptions(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, keys)
}

// ListGroupPlans GET /admin/iq/group-plans
func (h *IQTestHandler) ListGroupPlans(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	plans, err := svc.ListGroupPlans(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, plans)
}

// CreateGroupPlans POST /admin/iq/group-plans —— 每个选中的 Key 按所属分组各建一个计划。
func (h *IQTestHandler) CreateGroupPlans(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	userID, ok := iqAdminUserID(c)
	if !ok {
		return
	}
	var req service.IQGroupPlanInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	plans, err := svc.CreateGroupPlans(c.Request.Context(), userID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, plans)
}

// UpdateGroupPlan PUT /admin/iq/group-plans/:id
func (h *IQTestHandler) UpdateGroupPlan(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	userID, ok := iqAdminUserID(c)
	if !ok {
		return
	}
	id, ok := iqParamID(c, "id")
	if !ok {
		return
	}
	var req service.IQGroupPlanInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	plan, err := svc.UpdateGroupPlan(c.Request.Context(), userID, id, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, plan)
}

// DeleteGroupPlan DELETE /admin/iq/group-plans/:id
func (h *IQTestHandler) DeleteGroupPlan(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	id, ok := iqParamID(c, "id")
	if !ok {
		return
	}
	if err := svc.DeleteGroupPlan(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// RunGroupPlan POST /admin/iq/group-plans/:id/run —— 立即执行一轮（异步，返回本轮记录）。
func (h *IQTestHandler) RunGroupPlan(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	id, ok := iqParamID(c, "id")
	if !ok {
		return
	}
	results, err := svc.RunGroupPlanNow(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Accepted(c, results)
}

// ListGroupResults GET /admin/iq/group-results
func (h *IQTestHandler) ListGroupResults(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	filter := service.IQGroupResultFilter{
		GroupID:   iqQueryInt64(c, "group_id"),
		PlanID:    iqQueryInt64(c, "plan_id"),
		RoundID:   strings.TrimSpace(c.Query("round_id")),
		Benchmark: strings.TrimSpace(c.Query("benchmark")),
		Status:    strings.TrimSpace(c.Query("status")),
		Quality:   strings.TrimSpace(c.Query("quality")),
		HasHTML:   iqQueryBool(c, "has_html"),
		Page:      page,
		PageSize:  pageSize,
	}
	items, total, err := svc.ListGroupResults(c.Request.Context(), filter, iqQueryBool(c, "with_preview"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if pageSize > 100 {
		pageSize = 100
	}
	response.Paginated(c, items, total, page, pageSize)
}

// GetGroupResult GET /admin/iq/group-results/:id
func (h *IQTestHandler) GetGroupResult(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	id, ok := iqParamID(c, "id")
	if !ok {
		return
	}
	r, err := svc.GetGroupResult(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, r)
}

// CancelGroupResult POST /admin/iq/group-results/:id/cancel
func (h *IQTestHandler) CancelGroupResult(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	id, ok := iqParamID(c, "id")
	if !ok {
		return
	}
	r, err := svc.CancelGroupResult(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, r)
}

// DeleteGroupResult DELETE /admin/iq/group-results/:id
func (h *IQTestHandler) DeleteGroupResult(c *gin.Context) {
	svc, ok := h.groupService(c)
	if !ok {
		return
	}
	id, ok := iqParamID(c, "id")
	if !ok {
		return
	}
	if err := svc.DeleteGroupResult(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
