package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// CategoryHandler 商品目录 HTTP 处理器
type CategoryHandler struct {
	svc *service.CategoryService
}

func NewCategoryHandler(svc *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

// Create 创建目录
// POST /api/v1/categories
func (h *CategoryHandler) Create(c *gin.Context) {
	var req model.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	cat, err := h.svc.Create(c, &req)
	if err != nil {
		logger.Error("创建目录失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "创建成功", cat)
}

// GetByID 获取目录详情
// GET /api/v1/categories/:id
func (h *CategoryHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	cat, err := h.svc.GetByID(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, cat)
}

// List 获取目录列表（分页）
// GET /api/v1/categories?page=1&size=10
func (h *CategoryHandler) List(c *gin.Context) {
	var query model.CategoryListQuery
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

// Update 更新目录
// PUT /api/v1/categories/:id
func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	var req model.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	cat, err := h.svc.Update(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "更新成功", cat)
}

// Delete 删除目录
// DELETE /api/v1/categories/:id
func (h *CategoryHandler) Delete(c *gin.Context) {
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
