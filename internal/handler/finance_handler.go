package handler

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// FinanceHandler 财务 HTTP 处理器（应收应付 + 收付款 + 报表导出）
type FinanceHandler struct {
	svc *service.FinanceService
}

// NewFinanceHandler 创建财务处理器
func NewFinanceHandler(svc *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{svc: svc}
}

func parseID(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return 0, false
	}
	return id, true
}

// ---------- 汇总 ----------

// Summary 财务汇总
// GET /api/v1/finance/summary
func (h *FinanceHandler) Summary(c *gin.Context) {
	sum, err := h.svc.Summary(c)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, sum)
}

// ---------- 应收账款 ----------

// CreateReceivable 创建应收账款
// POST /api/v1/finance/receivables
func (h *FinanceHandler) CreateReceivable(c *gin.Context) {
	var req model.CreateReceivableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	rec, err := h.svc.CreateReceivable(c, &req)
	if err != nil {
		logger.Error("创建应收账款失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "创建成功", rec)
}

// GetReceivable 应收账款详情
// GET /api/v1/finance/receivables/:id
func (h *FinanceHandler) GetReceivable(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	rec, err := h.svc.GetReceivable(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, rec)
}

// ListReceivables 应收账款列表
// GET /api/v1/finance/receivables
func (h *FinanceHandler) ListReceivables(c *gin.Context) {
	var q model.ReceivableListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.ListReceivables(c, &q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, q.Page, q.Size)
}

// UpdateReceivable 更新应收账款
// PUT /api/v1/finance/receivables/:id
func (h *FinanceHandler) UpdateReceivable(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req model.UpdateReceivableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	rec, err := h.svc.UpdateReceivable(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "更新成功", rec)
}

// DeleteReceivable 删除应收账款
// DELETE /api/v1/finance/receivables/:id
func (h *FinanceHandler) DeleteReceivable(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteReceivable(c, id); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "删除成功", nil)
}

// RecordReceivableReceipt 记录收款（冲销应收余额）
// POST /api/v1/finance/receivables/:id/receipt
func (h *FinanceHandler) RecordReceivableReceipt(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req model.RecordReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	receipt, err := h.svc.RecordReceipt(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "收款成功", receipt)
}

// MarkReceivablePaid 标记应收已结清
// POST /api/v1/finance/receivables/:id/mark-paid
func (h *FinanceHandler) MarkReceivablePaid(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	rec, err := h.svc.MarkReceivablePaid(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "已标记结清", rec)
}

// ---------- 应付账款 ----------

// CreatePayable 创建应付账款
// POST /api/v1/finance/payables
func (h *FinanceHandler) CreatePayable(c *gin.Context) {
	var req model.CreatePayableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	p, err := h.svc.CreatePayable(c, &req)
	if err != nil {
		logger.Error("创建应付账款失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "创建成功", p)
}

// GetPayable 应付账款详情
// GET /api/v1/finance/payables/:id
func (h *FinanceHandler) GetPayable(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	p, err := h.svc.GetPayable(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, p)
}

// ListPayables 应付账款列表
// GET /api/v1/finance/payables
func (h *FinanceHandler) ListPayables(c *gin.Context) {
	var q model.PayableListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.ListPayables(c, &q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, q.Page, q.Size)
}

// UpdatePayable 更新应付账款
// PUT /api/v1/finance/payables/:id
func (h *FinanceHandler) UpdatePayable(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req model.UpdatePayableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	p, err := h.svc.UpdatePayable(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "更新成功", p)
}

// DeletePayable 删除应付账款
// DELETE /api/v1/finance/payables/:id
func (h *FinanceHandler) DeletePayable(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeletePayable(c, id); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "删除成功", nil)
}

// RecordPayablePayment 记录付款（冲销应付余额）
// POST /api/v1/finance/payables/:id/payment
func (h *FinanceHandler) RecordPayablePayment(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req model.RecordPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	payment, err := h.svc.RecordPayment(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "付款成功", payment)
}

// MarkPayablePaid 标记应付已结清
// POST /api/v1/finance/payables/:id/mark-paid
func (h *FinanceHandler) MarkPayablePaid(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	p, err := h.svc.MarkPayablePaid(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "已标记结清", p)
}

// ---------- 收付款记录 ----------

// ListReceipts 收款记录列表
// GET /api/v1/finance/receipts
func (h *FinanceHandler) ListReceipts(c *gin.Context) {
	var q model.ReceiptListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.ListReceipts(c, &q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, q.Page, q.Size)
}

// ListPayments 付款记录列表
// GET /api/v1/finance/payments
func (h *FinanceHandler) ListPayments(c *gin.Context) {
	var q model.PaymentListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, total, err := h.svc.ListPayments(c, &q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKPage(c, list, total, q.Page, q.Size)
}

// ---------- 同步生成 ----------

// SyncReceivables 从销售订单同步生成应收账款
// POST /api/v1/finance/sync/receivables
func (h *FinanceHandler) SyncReceivables(c *gin.Context) {
	n, err := h.svc.SyncReceivables(c)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, fmt.Sprintf("已生成 %d 条应收账款", n), gin.H{"created": n})
}

// SyncPayables 从采购单同步生成应付账款
// POST /api/v1/finance/sync/payables
func (h *FinanceHandler) SyncPayables(c *gin.Context) {
	n, err := h.svc.SyncPayables(c)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, fmt.Sprintf("已生成 %d 条应付账款", n), gin.H{"created": n})
}

// ---------- 报表导出（CSV，UTF-8 BOM 保证 Excel 正确打开中文） ----------

// ExportReceivables 导出应收账款 CSV
// GET /api/v1/finance/receivables/export
func (h *FinanceHandler) ExportReceivables(c *gin.Context) {
	q := &model.ReceivableListQuery{ListQuery: model.ListQuery{Page: 1, Size: 100000}}
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, _, err := h.svc.ListReceivables(c, q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	headers := []string{"ID", "客户", "单据号", "应收总额", "已收", "待收", "到期日", "状态", "来源", "备注", "创建时间"}
	rows := make([][]string, 0, len(list))
	for _, r := range list {
		rows = append(rows, []string{
			strconv.FormatInt(r.ID, 10), r.CustomerName, r.InvoiceNo,
			fmt.Sprintf("%.2f", r.Amount), fmt.Sprintf("%.2f", r.PaidAmount), fmt.Sprintf("%.2f", r.Outstanding),
			r.DueDate, r.Status, r.SourceType, r.Remark, r.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	exportCSV(c, "receivables.csv", headers, rows)
}

// ExportPayables 导出应付账款 CSV
// GET /api/v1/finance/payables/export
func (h *FinanceHandler) ExportPayables(c *gin.Context) {
	q := &model.PayableListQuery{ListQuery: model.ListQuery{Page: 1, Size: 100000}}
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	list, _, err := h.svc.ListPayables(c, q)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	headers := []string{"ID", "供应商", "单据号", "应付总额", "已付", "待付", "到期日", "状态", "来源", "备注", "创建时间"}
	rows := make([][]string, 0, len(list))
	for _, p := range list {
		rows = append(rows, []string{
			strconv.FormatInt(p.ID, 10), p.SupplierName, p.InvoiceNo,
			fmt.Sprintf("%.2f", p.Amount), fmt.Sprintf("%.2f", p.PaidAmount), fmt.Sprintf("%.2f", p.Outstanding),
			p.DueDate, p.Status, p.SourceType, p.Remark, p.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	exportCSV(c, "payables.csv", headers, rows)
}

// exportCSV 以 UTF-8 BOM + CSV 写出文件下载响应。
func exportCSV(c *gin.Context, filename string, headers []string, rows [][]string) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Status(http.StatusOK)
	// 写入 BOM，确保 Excel 正确识别 UTF-8 中文
	c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(c.Writer)
	if err := w.Write(headers); err != nil {
		logger.Error("导出 CSV 写表头失败: %v", err)
		return
	}
	if err := w.WriteAll(rows); err != nil {
		logger.Error("导出 CSV 写数据失败: %v", err)
		return
	}
	w.Flush()
}
