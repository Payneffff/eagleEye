package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DeptHandler 部门处理器
type DeptHandler struct {
	deptService service.DeptService
}

// NewDeptHandler 创建部门处理器
func NewDeptHandler(deptService service.DeptService) *DeptHandler {
	return &DeptHandler{deptService: deptService}
}

// GetTree 获取部门树
func (h *DeptHandler) GetTree(c *gin.Context) {
	tree, err := h.deptService.GetTree(c.Request.Context())
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取部门树失败")
		return
	}
	response.Success(c, tree)
}

// Get 获取部门详情
func (h *DeptHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}
	dept, err := h.deptService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取部门详情失败")
		return
	}
	response.Success(c, dept)
}

// GetMembers 获取部门成员
func (h *DeptHandler) GetMembers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}
	members, err := h.deptService.GetMembers(c.Request.Context(), id)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取部门成员失败")
		return
	}
	response.Success(c, members)
}

// Create 创建部门
func (h *DeptHandler) Create(c *gin.Context) {
	var req dto.CreateDeptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	dept, err := h.deptService.Create(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "创建部门失败")
		return
	}
	response.Success(c, dept)
}

// Update 更新部门
func (h *DeptHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	var req dto.UpdateDeptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	dept, err := h.deptService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "更新部门失败")
		return
	}
	response.Success(c, dept)
}

// Delete 删除部门
func (h *DeptHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}
	if err := h.deptService.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, errorx.ErrInternal, "删除部门失败")
		return
	}
	response.Success(c, nil)
}
