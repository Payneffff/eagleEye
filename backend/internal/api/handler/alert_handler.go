package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AlertHandler 告警处理器
type AlertHandler struct {
	alertService    service.AlertService
	alertRuleService service.AlertRuleService
}

// NewAlertHandler 创建告警处理器
func NewAlertHandler(alertService service.AlertService, alertRuleService service.AlertRuleService) *AlertHandler {
	return &AlertHandler{
		alertService:    alertService,
		alertRuleService: alertRuleService,
	}
}

// List 告警列表
func (h *AlertHandler) List(c *gin.Context) {
	var req request.AlertListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	result, err := h.alertService.List(c.Request.Context(), req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.PageSuccess(c, result.List, result.Page, result.PageSize, result.Total)
}

// Get 告警详情
func (h *AlertHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	alert, err := h.alertService.GetByID(c.Request.Context(), id)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.Success(c, alert)
}

// Ack 确认告警
func (h *AlertHandler) Ack(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	if err := h.alertService.Acknowledge(c.Request.Context(), id); err != nil {
		response.Error(c, errorx.ErrInternal, "确认失败")
		return
	}

	response.Success(c, nil)
}

// Handle 处理告警
func (h *AlertHandler) Handle(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	var req dto.HandleAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.alertService.Handle(c.Request.Context(), id, &req); err != nil {
		response.Error(c, errorx.ErrInternal, "处理失败")
		return
	}

	response.Success(c, nil)
}

// BatchHandle 批量处理告警
func (h *AlertHandler) BatchHandle(c *gin.Context) {
	var req struct {
		AlertIDs []uint64 `json:"alert_ids"`
		Status   int      `json:"status"`
		Remark   string   `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	h.alertService.BatchHandle(c.Request.Context(), req.AlertIDs, req.Status, req.Remark)
	response.Success(c, nil)
}

// Statistics 告警统计
func (h *AlertHandler) Statistics(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	stats, err := h.alertService.GetStatistics(c.Request.Context(), startDate, endDate)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取统计失败")
		return
	}

	response.Success(c, stats)
}

// ListRules 规则列表
func (h *AlertHandler) ListRules(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	rules, total, err := h.alertRuleService.List(c.Request.Context(), page, pageSize)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.PageSuccess(c, rules, page, pageSize, total)
}

// CreateRule 创建规则
func (h *AlertHandler) CreateRule(c *gin.Context) {
	var req dto.CreateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if len(req.DetectTypes) > 0 {
		b, _ := json.Marshal(req.DetectTypes)
		req.DetectTypesStr = string(b)
	}
	if len(req.ChannelIDs) > 0 {
		b, _ := json.Marshal(req.ChannelIDs)
		req.ChannelIDsStr = string(b)
	}

	rule, err := h.alertRuleService.Create(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "创建失败")
		return
	}

	response.Success(c, rule)
}

// UpdateRule 更新规则
func (h *AlertHandler) UpdateRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	var req dto.UpdateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if len(req.DetectTypes) > 0 {
		b, _ := json.Marshal(req.DetectTypes)
		req.DetectTypesStr = string(b)
	}
	if len(req.ChannelIDs) > 0 {
		b, _ := json.Marshal(req.ChannelIDs)
		req.ChannelIDsStr = string(b)
	}

	rule, err := h.alertRuleService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "更新失败")
		return
	}

	response.Success(c, rule)
}

// DeleteRule 删除规则
func (h *AlertHandler) DeleteRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	if err := h.alertRuleService.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, errorx.ErrInternal, "删除失败")
		return
	}

	response.Success(c, nil)
}

// ToggleRuleStatus 切换规则状态
func (h *AlertHandler) ToggleRuleStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	var req struct {
		Status int `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.alertRuleService.ToggleStatus(c.Request.Context(), id, req.Status); err != nil {
		response.Error(c, errorx.ErrInternal, "切换状态失败")
		return
	}

	response.Success(c, nil)
}
