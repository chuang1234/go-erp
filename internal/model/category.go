package model

import (
	"time"

	"gorm.io/gorm"
)

// 商品目录状态——字符串枚举，避免 int 零值陷阱。
const (
	CategoryStatusEnabled  = "enabled"  // 启用
	CategoryStatusDisabled = "disabled" // 停用
)

// Category 商品目录（独立的目录表，商品通过 category_id 关联）
type Category struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	Name      string         `json:"name" gorm:"size:100;not null;comment:目录名称"`
	ParentID  int64          `json:"parentId" gorm:"index;default:0;comment:父目录ID(0=一级目录)"`
	Sort      int            `json:"sort" gorm:"default:0;comment:排序"`
	Status    string         `json:"status" gorm:"size:20;not null;default:'enabled';comment:状态:enabled/disabled"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// CategoryListQuery 目录列表查询条件（name 模糊，status 精确，createdAt/updatedAt 区间）
type CategoryListQuery struct {
	ListQuery
	Name           string  `form:"name"`
	Status         *string `form:"status"`
	CreatedAtStart string  `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
}

// CreateCategoryRequest 创建目录请求
type CreateCategoryRequest struct {
	Name     string `json:"name" binding:"required"`
	ParentID int64  `json:"parentId"`
	Sort     int     `json:"sort"`
	Status   *string `json:"status"`
}

// UpdateCategoryRequest 更新目录请求
type UpdateCategoryRequest struct {
	Name     *string `json:"name"`
	ParentID *int64  `json:"parentId"`
	Sort     *int    `json:"sort"`
	Status   *string `json:"status"`
}
