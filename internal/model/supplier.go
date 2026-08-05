package model

import (
	"time"

	"gorm.io/gorm"
)

// Supplier 供应商（采购来源，按租户隔离）
type Supplier struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	Name      string         `json:"name" gorm:"size:128;not null;comment:供应商名称"`
	Code      string         `json:"code" gorm:"size:64;comment:供应商编码"`
	Contact   string         `json:"contact" gorm:"size:64;comment:联系人"`
	Phone     string         `json:"phone" gorm:"size:32;comment:联系电话"`
	Email     string         `json:"email" gorm:"size:128;comment:邮箱"`
	Address   string         `json:"address" gorm:"size:255;comment:地址"`
	Remark    string         `json:"remark" gorm:"size:500;comment:备注"`
	Status    int            `json:"status"` // 1:正常 0:停用（默认值由 service 层处理，不依赖 DB default 以便显式停用）
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// SupplierListQuery 供应商列表查询条件（name/code 模糊，status 精确，createdAt/updatedAt 区间）
type SupplierListQuery struct {
	ListQuery
	Name           string `form:"name"`
	Code           string `form:"code"`
	Status         *int   `form:"status"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
}

// CreateSupplierRequest 创建供应商请求
type CreateSupplierRequest struct {
	Name    string `json:"name" binding:"required"`
	Code    string `json:"code"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
	Remark  string `json:"remark"`
	Status  *int   `json:"status"` // 传 0=停用，1=正常；不传默认 1
}

// UpdateSupplierRequest 更新供应商请求
type UpdateSupplierRequest struct {
	Name    *string `json:"name"`
	Code    *string `json:"code"`
	Contact *string `json:"contact"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`
	Remark  *string `json:"remark"`
	Status  *int    `json:"status"`
}
