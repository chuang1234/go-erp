package model

import (
	"time"

	"gorm.io/gorm"
)

// Customer 客户（销售对象，按租户隔离）
type Customer struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	Name      string         `json:"name" gorm:"size:128;not null;comment:客户名称"`
	Code      string         `json:"code" gorm:"size:64;comment:客户编码"`
	Contact   string         `json:"contact" gorm:"size:64;comment:联系人"`
	Phone     string         `json:"phone" gorm:"size:32;comment:联系电话"`
	Email     string         `json:"email" gorm:"size:128;comment:邮箱"`
	Address   string         `json:"address" gorm:"size:255;comment:地址"`
	Region    string         `json:"region" gorm:"size:32;comment:所属销售区域"`
	Remark    string         `json:"remark" gorm:"size:500;comment:备注"`
	Status    int            `json:"status"` // 1:正常 0:停用（默认值由 service 层处理，不依赖 DB default 以便显式停用）
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// CreateCustomerRequest 创建客户请求
type CreateCustomerRequest struct {
	Name    string `json:"name" binding:"required"`
	Code    string `json:"code"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
	Region  string `json:"region"`
	Remark  string `json:"remark"`
	Status  int    `json:"status"`
}

// UpdateCustomerRequest 更新客户请求
type UpdateCustomerRequest struct {
	Name    *string `json:"name"`
	Code    *string `json:"code"`
	Contact *string `json:"contact"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`
	Region  *string `json:"region"`
	Remark  *string `json:"remark"`
	Status  *int    `json:"status"`
}

// CustomerListQuery 客户列表查询条件（name/code 模糊，region/status 精确，createdAt/updatedAt 区间）
type CustomerListQuery struct {
	ListQuery
	Name           string `form:"name"`
	Code           string `form:"code"`
	Region         string `form:"region"`
	Status         *int   `form:"status"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
}
