package handler

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// StocktakeHandler 库存盘点 HTTP 处理器
type StocktakeHandler struct {
	svc *service.StocktakeService
}

// NewStocktakeHandler 创建盘点处理器
func NewStocktakeHandler(svc *service.StocktakeService) *StocktakeHandler {
	return &StocktakeHandler{svc: svc}
}

// Create 创建盘点单（自动生成账面快照明细）
// POST /api/v1/stocktakes
func (h *StocktakeHandler) Create(c *gin.Context) {
	var req model.CreateStocktakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	detail, err := h.svc.Create(c, &req)
	if err != nil {
		logger.Error("创建盘点单失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "创建成功", detail)
}

// Get 盘点单详情（含明细）
// GET /api/v1/stocktakes/:id
func (h *StocktakeHandler) Get(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	detail, err := h.svc.Get(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	if detail == nil {
		response.Fail(c, response.CodeNotFound, "盘点单不存在")
		return
	}
	response.OK(c, detail)
}

// List 盘点单列表
// GET /api/v1/stocktakes
func (h *StocktakeHandler) List(c *gin.Context) {
	var q model.StocktakeListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.List(c, &q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, q.Page, q.Size)
}

// Summary 盘点概览
// GET /api/v1/stocktakes/summary
func (h *StocktakeHandler) Summary(c *gin.Context) {
	sum, err := h.svc.Summary(c)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, sum)
}

// ListItems 盘点明细列表
// GET /api/v1/stocktakes/:id/items
func (h *StocktakeHandler) ListItems(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var q model.StocktakeItemListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	q.StocktakeID = id
	list, total, err := h.svc.ListItems(c, &q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, q.Page, q.Size)
}

// AddItem 手动补一条盘点明细
// POST /api/v1/stocktakes/:id/items
func (h *StocktakeHandler) AddItem(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req model.AddStocktakeItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	item, err := h.svc.AddItem(c, id, &req)
	if err != nil {
		logger.Error("新增盘点明细失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "添加成功", item)
}

// RecordItem 录入某条明细的实盘数量
// PUT /api/v1/stocktakes/:id/items/:itemId
func (h *StocktakeHandler) RecordItem(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	itemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的明细 ID")
		return
	}
	var req model.RecordStocktakeItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	item, err := h.svc.RecordItem(c, id, itemID, &req)
	if err != nil {
		logger.Error("录入实盘数失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "录入成功", item)
}

// BatchRecord 批量录入实盘数量
// PUT /api/v1/stocktakes/:id/items
func (h *StocktakeHandler) BatchRecord(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req model.BatchRecordStocktakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.BatchRecord(c, id, &req); err != nil {
		logger.Error("批量录入实盘数失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "录入成功", nil)
}

// Complete 完成盘点（按差异校正库存）
// POST /api/v1/stocktakes/:id/complete
func (h *StocktakeHandler) Complete(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	detail, err := h.svc.Complete(c, id)
	if err != nil {
		logger.Error("完成盘点失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "盘点已完成，库存已按差异校正", detail)
}

// Cancel 取消盘点单
// POST /api/v1/stocktakes/:id/cancel
func (h *StocktakeHandler) Cancel(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	st, err := h.svc.Cancel(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "已取消", st)
}

// Delete 删除盘点单
// DELETE /api/v1/stocktakes/:id
func (h *StocktakeHandler) Delete(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c, id); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "删除成功", nil)
}

// Export 导出盘点差异表（CSV，UTF-8 BOM 保证 Excel 中文正常）
// GET /api/v1/stocktakes/:id/export
func (h *StocktakeHandler) Export(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	detail, err := h.svc.Get(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	if detail == nil {
		response.Fail(c, response.CodeNotFound, "盘点单不存在")
		return
	}
	headers := []string{"盘点单号", "仓库", "商品SKU", "商品名称", "单位", "账面数量", "实盘数量", "差异", "是否已盘", "备注"}
	rows := make([][]string, 0, len(detail.Items))
	for _, it := range detail.Items {
		counted := "否"
		if it.Counted {
			counted = "是"
		}
		rows = append(rows, []string{
			detail.Code,
			detail.WarehouseName,
			it.ProductSKU,
			it.ProductName,
			it.Unit,
			strconv.FormatInt(it.BookQty, 10),
			strconv.FormatInt(it.PhysicalQty, 10),
			strconv.FormatInt(it.DiffQty, 10),
			counted,
			it.Remark,
		})
	}
	filename := fmt.Sprintf("stocktake_%s_%s.csv", detail.Code, time.Now().Format("20060102"))
	exportCSV(c, filename, headers, rows)
}
