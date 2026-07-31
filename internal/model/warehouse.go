package model

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

// 销售区域（用于仓库的区域限制）。留空表示不限制（可售全国）。
var SalesRegionsAll = []string{"华北", "东北", "华东", "华中", "华南", "西南", "西北"}

// Warehouse 仓库
type Warehouse struct {
	ID           int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID     int64          `json:"tenantId" gorm:"index;not null"`
	Name         string         `json:"name" gorm:"size:100;not null"`
	Code         string         `json:"code" gorm:"size:50"`
	Location     string         `json:"location" gorm:"size:200"`
	Contact      string         `json:"contact" gorm:"size:100"`
	SalesRegions string         `json:"salesRegions" gorm:"size:200"` // 逗号分隔的销售区域，如 "华东,华南"，留空=不限
	Status       int            `json:"status" gorm:"default:1"`      // 1:启用 0:停用
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// CreateWarehouseRequest 创建仓库请求
type CreateWarehouseRequest struct {
	Name         string `json:"name" binding:"required"`
	Code         string `json:"code"`
	Location     string `json:"location"`
	Contact      string `json:"contact"`
	SalesRegions string `json:"salesRegions"`
	Status       int    `json:"status"`
}

// UpdateWarehouseRequest 更新仓库请求
type UpdateWarehouseRequest struct {
	Name         *string `json:"name"`
	Code         *string `json:"code"`
	Location     *string `json:"location"`
	Contact      *string `json:"contact"`
	SalesRegions *string `json:"salesRegions"`
	Status       *int    `json:"status"`
}

// RegionAllowed 判断某销售区域是否被仓库允许。
// 仓库 salesRegions 为空表示不限制（任何区域都允许）。
func RegionAllowed(salesRegions, region string) bool {
	if salesRegions == "" {
		return true
	}
	for _, r := range strings.Split(salesRegions, ",") {
		if strings.TrimSpace(r) == region {
			return true
		}
	}
	return false
}
