package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// CustomerHandler 客户 HTTP 处理器
type CustomerHandler struct {
	svc *service.CustomerService
}

// NewCustomerHandler 创建客户处理器
func NewCustomerHandler(svc *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{svc: svc}
}

// Create 创建客户
// POST /api/v1/customers
func (h *CustomerHandler) Create(c *gin.Context) {
	var req model.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	cu, err := h.svc.Create(c, &req)
	if err != nil {
		logger.Error("创建客户失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "创建成功", cu)
}

// GetByID 获取客户详情
// GET /api/v1/customers/:id
func (h *CustomerHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	cu, err := h.svc.GetByID(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, cu)
}

// List 获取客户列表（分页）
// GET /api/v1/customers?page=1&size=10
func (h *CustomerHandler) List(c *gin.Context) {
	var query model.CustomerListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.List(c, &query)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, query.Page, query.Size)
}

// Update 更新客户
// PUT /api/v1/customers/:id
func (h *CustomerHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	var req model.UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	cu, err := h.svc.Update(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "更新成功", cu)
}

// Delete 删除客户
// DELETE /api/v1/customers/:id
func (h *CustomerHandler) Delete(c *gin.Context) {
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
