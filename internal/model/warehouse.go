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
	ID           int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID     int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	Name         string         `json:"name" gorm:"size:100;not null;comment:仓库名称"`
	Code         string         `json:"code" gorm:"size:50;comment:仓库编码"`
	Location     string         `json:"location" gorm:"size:200;comment:位置"`
	Contact      string         `json:"contact" gorm:"size:100;comment:联系人"`
	SalesRegions string         `json:"salesRegions" gorm:"size:200;comment:逗号分隔销售区域,留空=不限"`
	Status       int            `json:"status" gorm:"default:1;comment:状态:1启用0停用"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// WarehouseListQuery 仓库列表查询条件（name 模糊，status 精确，region 精确，createdAt/updatedAt 区间）
type WarehouseListQuery struct {
	ListQuery
	Name           string `form:"name"`
	Region         string `form:"region"`
	Status         *int   `form:"status"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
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
