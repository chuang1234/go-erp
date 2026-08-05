package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// UserHandler 用户 HTTP 处理器
type UserHandler struct {
	svc *service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// Create 创建用户
// POST /api/v1/users
func (h *UserHandler) Create(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}

	user, err := h.svc.Create(c, &req)
	if err != nil {
		logger.Error("创建用户失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}

	response.OKWithMsg(c, "创建成功", user)
}

// GetByID 获取用户详情
// GET /api/v1/users/:id
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}

	user, err := h.svc.GetByID(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}

	response.OK(c, user)
}

// List 获取用户列表
// GET /api/v1/users?page=1&size=10
func (h *UserHandler) List(c *gin.Context) {
	var query model.UserListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}

	users, total, err := h.svc.List(c, &query)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}

	response.OKPage(c, users, total, query.Page, query.Size)
}

// Update 更新用户
// PUT /api/v1/users/:id
func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}

	user, err := h.svc.Update(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}

	response.OKWithMsg(c, "更新成功", user)
}

// Delete 删除用户
// DELETE /api/v1/users/:id
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}

	if err := h.svc.Delete(c, id); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}

	response.OKWithMsg(c, "删除成功", nil)
}
