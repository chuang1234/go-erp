package model

import (
	"time"

	"gorm.io/gorm"
)

// Category 商品目录（独立的目录表，商品通过 category_id 关联）
type Category struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID  int64          `json:"tenantId" gorm:"index;not null"`
	Name      string         `json:"name" gorm:"size:100;not null"`
	ParentID  int64          `json:"parentId" gorm:"index;default:0"` // 父目录（0 表示一级目录）
	Sort      int            `json:"sort" gorm:"default:0"`
	Status    int            `json:"status" gorm:"default:1"` // 1:启用 0:停用
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// CreateCategoryRequest 创建目录请求
type CreateCategoryRequest struct {
	Name     string `json:"name" binding:"required"`
	ParentID int64  `json:"parentId"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status"`
}

// UpdateCategoryRequest 更新目录请求
type UpdateCategoryRequest struct {
	Name     *string `json:"name"`
	ParentID *int64  `json:"parentId"`
	Sort     *int    `json:"sort"`
	Status   *int    `json:"status"`
}
