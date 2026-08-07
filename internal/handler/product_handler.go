package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// ProductHandler 商品 HTTP 处理器
type ProductHandler struct {
	svc *service.ProductService
}

// NewProductHandler 创建商品处理器
func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// Create 创建商品
// POST /api/v1/products
func (h *ProductHandler) Create(c *gin.Context) {
	var req model.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	p, err := h.svc.Create(c, &req)
	if err != nil {
		logger.Error("创建商品失败: %v", err)
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "创建成功", p)
}

// GetByID 获取商品详情
// GET /api/v1/products/:id
func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	p, err := h.svc.GetByID(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, p)
}

// List 获取商品列表（分页）
// GET /api/v1/products?page=1&size=10
func (h *ProductHandler) List(c *gin.Context) {
	var query model.ProductListQuery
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

// Update 更新商品
// PUT /api/v1/products/:id
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	var req model.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	p, err := h.svc.Update(c, id, &req)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "更新成功", p)
}

// Delete 删除商品
// DELETE /api/v1/products/:id
func (h *ProductHandler) Delete(c *gin.Context) {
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

// GetDetail 获取商品详情（含规格维度与 SKU 列表）
// GET /api/v1/products/:id/detail
func (h *ProductHandler) GetDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	d, err := h.svc.GetDetail(c, id)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, d)
}

// AddSku 为商品新增一个 SKU
// POST /api/v1/products/:id/skus
func (h *ProductHandler) AddSku(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	var in model.AddSkuInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	sku, err := h.svc.AddSku(c, productID, &in)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "新增 SKU 成功", sku)
}

// UpdateSku 更新指定 SKU
// PUT /api/v1/products/skus/:skuId
func (h *ProductHandler) UpdateSku(c *gin.Context) {
	skuID, err := strconv.ParseInt(c.Param("skuId"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 SKU ID")
		return
	}
	var in model.UpdateSkuInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	sku, err := h.svc.UpdateSku(c, skuID, &in)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "更新 SKU 成功", sku)
}

// DeleteSku 删除指定 SKU
// DELETE /api/v1/products/skus/:skuId
func (h *ProductHandler) DeleteSku(c *gin.Context) {
	skuID, err := strconv.ParseInt(c.Param("skuId"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 SKU ID")
		return
	}
	if err := h.svc.DeleteSku(c, skuID); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "删除 SKU 成功", nil)
}

// AddSpec 为商品新增一个规格维度（含取值）
// POST /api/v1/products/:id/specs
func (h *ProductHandler) AddSpec(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	var in model.AddSpecInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}
	spec, err := h.svc.AddSpec(c, productID, &in)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "新增规格成功", spec)
}

// DeleteSpec 删除 SPU 的某个规格维度（含取值）。
func (h *ProductHandler) DeleteSpec(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的 ID")
		return
	}
	specID, err := strconv.ParseInt(c.Param("specId"), 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "无效的规格 ID")
		return
	}
	if err := h.svc.DeleteSpec(c, productID, specID); err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OKWithMsg(c, "删除规格成功", nil)
}
