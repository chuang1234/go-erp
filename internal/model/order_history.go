package model

import "time"

// 订单操作类型（订单修改历史的 op_type 取值）
const (
	OrderOpCreate       = "create"        // 创建订单
	OrderOpStatusChange = "status_change" // 订单状态变更
	OrderOpCancel       = "cancel"        // 取消订单（pending/paid -> cancelled）
	OrderOpDelete       = "delete"        // 删除订单
	OrderOpUpdateRemark = "update_remark" // 修改备注（预留，暂无入口）
)

// OrderHistory 订单修改历史（每次订单状态变更/删除等都留痕，独立于订单主表）
type OrderHistory struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64     `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	OrderID   int64     `json:"orderId" gorm:"index;not null;comment:订单ID"`
	OrderNo   string    `json:"orderNo" gorm:"size:50;comment:订单号(快照)"`
	OpType    string    `json:"opType" gorm:"size:30;comment:操作类型:create/status_change/cancel/delete"`
	OpBy      int64     `json:"opBy" gorm:"comment:操作人ID"`
	OpByName  string    `json:"opByName" gorm:"size:50;comment:操作人名称(快照)"`
	Before    string    `json:"before" gorm:"type:text;comment:变更前快照(JSON)"`
	After     string    `json:"after" gorm:"type:text;comment:变更后快照(JSON)"`
	Changes   string    `json:"changes" gorm:"type:text;comment:变更明细(JSON)"`
	Remark    string    `json:"remark" gorm:"size:500;comment:备注/原因"`
	CreatedAt time.Time `json:"createdAt"`
}

// ListOrderHistoryQuery 订单历史查询（可按订单/操作类型过滤）
type ListOrderHistoryQuery struct {
	ListQuery
	OrderID int64  `json:"orderId" form:"orderId"`
	OrderNo string `json:"orderNo" form:"orderNo"`
	OpType  string `json:"opType" form:"opType"`
}
