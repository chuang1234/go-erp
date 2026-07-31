package handler

import (
	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// AuthHandler 认证与个人信息处理器
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// Register 注册（公开）：一步创建租户 + 管理员
// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	resp, err := h.svc.Register(c, &req)
	if err != nil {
		logger.Error("注册失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "注册成功", resp)
}

// Login 登录（公开）
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	resp, err := h.svc.Login(c, &req)
	if err != nil {
		logger.Error("登录失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "登录成功", resp)
}

// Refresh 用刷新令牌换取新令牌对（公开）
// POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req model.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	resp, err := h.svc.Refresh(c, req.RefreshToken)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, resp)
}

// Logout 登出（需认证）
// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	if err := h.svc.Logout(c); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "登出成功", nil)
}

// Me 获取当前用户信息（需认证）
// GET /api/v1/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	user, err := h.svc.GetProfile(c)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, user)
}

// Profile 维护个人信息（需认证）
// PUT /api/v1/auth/profile
func (h *AuthHandler) Profile(c *gin.Context) {
	var req model.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	user, err := h.svc.UpdateProfile(c, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "更新成功", user)
}

// ChangePassword 修改密码（需认证）
// PUT /api/v1/auth/password
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.ChangePassword(c, &req); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "密码修改成功，请重新登录", nil)
}
