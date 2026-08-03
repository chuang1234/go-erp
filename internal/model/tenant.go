package model

import (
	"time"

	"gorm.io/gorm"
)

// Tenant 租户（公司/组织）。注册时自动创建，用户归属于某个租户。
// 多租户隔离的边界：所有业务数据都带 TenantID。
type Tenant struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	Name      string         `json:"name" gorm:"size:100;not null;comment:公司/组织名称"`
	Code      string         `json:"code" gorm:"size:50;not null;uniqueIndex;comment:租户编码(唯一)"`
	Status    int            `json:"status" gorm:"default:1;comment:状态:1正常0停用"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}
