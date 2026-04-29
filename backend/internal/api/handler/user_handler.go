package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// List 用户列表
// @Summary 用户列表
// @Description 获取用户列表
// @Tags 用户管理
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页条数"
// @Param keyword query string false "关键词"
// @Param dept_id query int false "部门ID"
// @Param status query int false "状态"
// @Success 200 {object} response.Response{data=response.PageData}
// @Router /users [get]
func (h *UserHandler) List(c *gin.Context) {
	var req request.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	users, total, err := h.userService.List(c.Request.Context(), req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.PageSuccess(c, users, req.Page, req.PageSize, total)
}

// Create 创建用户
// @Summary 创建用户
// @Description 创建新用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param req body dto.CreateUserRequest true "用户参数"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Router /users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	user, err := h.userService.Create(c.Request.Context(), &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "创建失败")
		return
	}

	response.Success(c, user)
}

// Get 获取用户详情
// @Summary 用户详情
// @Description 获取用户详情
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Router /users/{id} [get]
func (h *UserHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "用户ID格式错误")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.Success(c, user)
}

// Update 更新用户
// @Summary 更新用户
// @Description 更新用户信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param req body dto.UpdateUserRequest true "用户参数"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Router /users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "用户ID格式错误")
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	user, err := h.userService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "更新失败")
		return
	}

	response.Success(c, user)
}

// Delete 删除用户
// @Summary 删除用户
// @Description 删除用户
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response
// @Router /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "用户ID格式错误")
		return
	}

	if err := h.userService.Delete(c.Request.Context(), id); err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "删除失败")
		return
	}

	response.Success(c, nil)
}

// ResetPassword 重置密码
// @Summary 重置密码
// @Description 重置用户密码
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /users/{id}/reset-password [post]
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "用户ID格式错误")
		return
	}

	newPassword, err := h.userService.ResetPassword(c.Request.Context(), id)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "重置密码失败")
		return
	}

	response.Success(c, map[string]string{"new_password": newPassword})
}
