package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RoleHandler 角色处理器
type RoleHandler struct {
	roleService service.RoleService
}

// NewRoleHandler 创建角色处理器
func NewRoleHandler(roleService service.RoleService) *RoleHandler {
	return &RoleHandler{roleService: roleService}
}

// List 角色列表
func (h *RoleHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")

	roles, total, err := h.roleService.List(c.Request.Context(), page, pageSize, keyword)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.PageSuccess(c, roles, page, pageSize, total)
}

// Create 创建角色
func (h *RoleHandler) Create(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	role, err := h.roleService.Create(c.Request.Context(), &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "创建失败")
		return
	}

	response.Success(c, role)
}

// Get 获取角色详情
func (h *RoleHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "ID格式错误")
		return
	}

	role, err := h.roleService.GetByID(c.Request.Context(), id)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.Success(c, role)
}

// Update 更新角色
func (h *RoleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "ID格式错误")
		return
	}

	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	role, err := h.roleService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "更新失败")
		return
	}

	response.Success(c, role)
}

// Delete 删除角色
func (h *RoleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "ID格式错误")
		return
	}

	if err := h.roleService.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, errorx.ErrInternal, "删除失败")
		return
	}

	response.Success(c, nil)
}

// GetPermissionTree 获取权限树
func (h *RoleHandler) GetPermissionTree(c *gin.Context) {
	tree, err := h.roleService.GetPermissionTree(c.Request.Context())
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取权限树失败")
		return
	}

	response.Success(c, gin.H{"menus": tree})
}

// AssignPermissions 分配角色权限
func (h *RoleHandler) AssignPermissions(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var req struct {
		MenuIDs []uint64 `json:"menu_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.roleService.AssignPermissions(c.Request.Context(), id, req.MenuIDs); err != nil {
		response.Error(c, errorx.ErrInternal, "分配权限失败")
		return
	}

	response.Success(c, nil)
}
