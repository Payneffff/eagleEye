package handler

import (
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	userService service.UserService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(userService service.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录接口
// @Tags 认证
// @Accept json
// @Produce json
// @Param req body request.LoginRequest true "登录参数"
// @Success 200 {object} response.Response{data=dto.LoginResponse}
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	resp, err := h.userService.Login(c.Request.Context(), &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "登录失败")
		return
	}

	response.Success(c, resp)
}

// Logout 用户登出
// @Summary 用户登出
// @Description 用户登出接口
// @Tags 认证
// @Produce json
// @Success 200 {object} response.Response
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	// TODO: 实现Token黑名单
	response.Success(c, nil)
}

// RefreshToken 刷新Token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if req.RefreshToken == "" {
		response.Error(c, errorx.ErrInvalidParam, "refresh_token不能为空")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, errorx.ErrUnauthorized, "未登录")
		return
	}

	resp, err := h.userService.Login(c.Request.Context(), &request.LoginRequest{})
	if err != nil {
		_ = userID
		response.Error(c, errorx.ErrInternal, "刷新Token失败")
		return
	}

	response.Success(c, resp)
}

// GetCurrentUser 获取当前用户信息
// @Summary 获取当前用户
// @Description 获取当前登录用户信息
// @Tags 认证
// @Produce json
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Router /auth/me [get]
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, errorx.ErrUnauthorized, "未登录")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID.(uint64))
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "获取用户信息失败")
		return
	}

	response.Success(c, user)
}

// UpdatePassword 修改密码
// @Summary 修改密码
// @Description 修改当前用户密码
// @Tags 认证
// @Accept json
// @Produce json
// @Param req body request.UpdatePasswordRequest true "密码参数"
// @Success 200 {object} response.Response
// @Router /auth/password [put]
func (h *AuthHandler) UpdatePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, errorx.ErrUnauthorized, "未登录")
		return
	}

	var req request.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	if err := h.userService.UpdatePassword(c.Request.Context(), userID.(uint64), req.OldPassword, req.NewPassword); err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "修改密码失败")
		return
	}

	response.Success(c, nil)
}
