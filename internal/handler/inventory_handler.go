package handler

import (
	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// InventoryHandler 库存 HTTP 处理器
type InventoryHandler struct {
	svc *service.InventoryService
}

func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

// StockIn 入库（增加库存并写流水）
// POST /api/v1/inventories/stock-in
func (h *InventoryHandler) StockIn(c *gin.Context) {
	var req model.CreateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	if req.ChangeType != "" && req.ChangeType != model.InvChangeIn && req.ChangeType != model.InvChangeAdjust {
		response.Fail(c, response.CodeBadRequest, "changeType 仅支持 stock_in / adjust")
		return
	}
	ct := req.ChangeType
	if ct == "" {
		ct = model.InvChangeIn
	}
	if ct == model.InvChangeIn {
		if err := h.svc.StockIn(c, req.WarehouseID, req.SkuID, req.ProductID, req.Quantity, req.Remark); err != nil {
			logger.Error("入库失败: %v", err)
			response.FailWithMsg(c, err.Error())
			return
		}
	} else {
		if err := h.svc.Adjust(c, req.WarehouseID, req.SkuID, req.ProductID, req.Quantity, req.Remark); err != nil {
			logger.Error("调整库存失败: %v", err)
			response.FailWithMsg(c, err.Error())
			return
		}
	}
	response.OKWithMsg(c, "操作成功", nil)
}

// List 库存列表（可按仓库/商品过滤）
// GET /api/v1/inventories?page=1&size=10&warehouseId=&productId=
func (h *InventoryHandler) List(c *gin.Context) {
	var query model.ListInventoryQuery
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

// History 库存流水列表（可按仓库/商品过滤）
// GET /api/v1/inventories/history?page=1&size=10&warehouseId=&productId=
func (h *InventoryHandler) History(c *gin.Context) {
	var query model.ListHistoryQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.ListHistory(c, &query)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, query.Page, query.Size)
}

// Transfer 库存调拨（跨仓库转移，原子操作）
// POST /api/v1/inventories/transfer
func (h *InventoryHandler) Transfer(c *gin.Context) {
	var req model.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.Transfer(c, &req); err != nil {
		logger.Error("库存调拨失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "调拨成功", nil)
}

// TransferHistory 调拨历史列表（可按源仓/目标仓/商品过滤）
// GET /api/v1/inventories/transfers?page=1&size=10&fromWarehouseId=&toWarehouseId=&productId=
func (h *InventoryHandler) TransferHistory(c *gin.Context) {
	var query model.ListTransferQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.ListTransfers(c, &query)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, query.Page, query.Size)
}
