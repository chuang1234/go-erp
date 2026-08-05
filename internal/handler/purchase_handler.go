package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// PurchaseHandler 采购单 HTTP 处理器
type PurchaseHandler struct {
	svc *service.PurchaseService
}

// NewPurchaseHandler 创建采购单处理器
func NewPurchaseHandler(svc *service.PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{svc: svc}
}

// Create 创建采购单（待入库）
// POST /api/v1/purchase-orders
func (h *PurchaseHandler) Create(c *gin.Context) {
	var req model.CreatePurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	po, err := h.svc.Create(c, &req)
	if err != nil {
		logger.Error("创建采购单失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "创建成功", po)
}

// GetByID 获取采购单详情（含明细）
// GET /api/v1/purchase-orders/:id
func (h *PurchaseHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	po, err := h.svc.GetByID(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, po)
}

// List 获取采购单列表（分页，含明细）
// GET /api/v1/purchase-orders?page=1&size=10
func (h *PurchaseHandler) List(c *gin.Context) {
	var query model.PurchaseListQuery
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

// Confirm 确认入库（增加库存并写采购流水）
// POST /api/v1/purchase-orders/:id/confirm
func (h *PurchaseHandler) Confirm(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	po, err := h.svc.Confirm(c, id)
	if err != nil {
		logger.Error("确认采购入库失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "入库成功", po)
}

// UpdateStatus 更新采购单状态（如取消）
// PUT /api/v1/purchase-orders/:id/status
func (h *PurchaseHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	var req model.UpdatePurchaseStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	po, err := h.svc.UpdateStatus(c, id, req.Status)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "状态更新成功", po)
}

// Delete 删除采购单
// DELETE /api/v1/purchase-orders/:id
func (h *PurchaseHandler) Delete(c *gin.Context) {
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
