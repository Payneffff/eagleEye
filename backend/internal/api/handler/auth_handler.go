package handler

import (
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService service.UserService
}

func NewAuthHandler(userService service.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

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

func (h *AuthHandler) Logout(c *gin.Context) {
	userID, _ := c.Get("user_id")
	if uid, ok := userID.(uint64); ok {
		_ = uid
	}
	response.Success(c, nil)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, errorx.ErrUnauthorized, "未登录")
		return
	}

	uid, ok := userID.(uint64)
	if !ok {
		response.Error(c, errorx.ErrTokenInvalid, "Token信息异常")
		return
	}

	resp, err := h.userService.RefreshToken(c.Request.Context(), uid)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "刷新Token失败")
		return
	}

	response.Success(c, resp)
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, errorx.ErrUnauthorized, "未登录")
		return
	}

	uid, ok := userID.(uint64)
	if !ok {
		response.Error(c, errorx.ErrTokenInvalid, "Token信息异常")
		return
	}

	user, err := h.userService.GetCurrentUser(c.Request.Context(), uid)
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

func (h *AuthHandler) UpdatePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, errorx.ErrUnauthorized, "未登录")
		return
	}

	uid, ok := userID.(uint64)
	if !ok {
		response.Error(c, errorx.ErrTokenInvalid, "Token信息异常")
		return
	}

	var req request.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	if err := h.userService.UpdatePassword(c.Request.Context(), uid, req.OldPassword, req.NewPassword); err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "修改密码失败")
		return
	}

	response.Success(c, nil)
}
