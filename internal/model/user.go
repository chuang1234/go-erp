package model

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

// 角色常量
const (
	RoleAdmin   = "admin"   // 租户管理员：可管理本租户所有资源与用户
	RoleManager = "manager" // 经理：可管理业务数据（仓库/商品/订单）
	RoleStaff   = "staff"   // 普通员工：受限操作
)

// User ERP 认证用户模型（同时承担“员工/账号”职责）
// 密码字段 json:"-" 确保它永远不会被序列化返回给前端。
type User struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64          `json:"tenantId" gorm:"index;not null;default:0;comment:租户ID(多租户隔离)"`
	Username  string         `json:"username" gorm:"size:50;uniqueIndex;comment:登录名(全局唯一)"`
	Password  string         `json:"-" gorm:"size:100;comment:bcrypt密码哈希(不返回)"`
	Name      string         `json:"name" gorm:"size:100;not null;comment:姓名"`
	Email     string         `json:"email" gorm:"size:200;uniqueIndex;comment:邮箱(全局唯一)"`
	Phone     string         `json:"phone" gorm:"size:20;comment:电话"`
	Role      string         `json:"role" gorm:"size:20;not null;default:'staff';comment:角色:admin/manager/staff"`
	Status    int            `json:"status" gorm:"default:1;comment:状态:1启用0禁用"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// UserListQuery 用户列表查询条件（username/name 模糊，role/status 精确，createdAt/updatedAt 区间）
type UserListQuery struct {
	ListQuery
	Username       string `form:"username"`
	Name           string `form:"name"`
	Role           string `form:"role"`
	Status         *int   `form:"status"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
}

// SafeUser 对外暴露的用户信息（不含密码）。
type SafeUser struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenantId"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ToSafe 转换为安全视图。
func (u *User) ToSafe() *SafeUser {
	return &SafeUser{
		ID: u.ID, TenantID: u.TenantID, Username: u.Username, Name: u.Name,
		Email: u.Email, Phone: u.Phone, Role: u.Role, Status: u.Status,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
}

// CreateUserRequest 租户内创建用户（管理员操作）。
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"` // 默认 staff
	Status   int    `json:"status"`
}

// UpdateUserRequest 更新用户（部分字段）。
type UpdateUserRequest struct {
	Name   *string `json:"name"`
	Email  *string `json:"email" binding:"omitempty,email"`
	Phone  *string `json:"phone"`
	Role   *string `json:"role"`
	Status *int    `json:"status"`
}

// UpdateProfileRequest 用户维护自己的资料（不含角色/密码）。
type UpdateProfileRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email" binding:"omitempty,email"`
	Phone *string `json:"phone"`
}

// ChangePasswordRequest 修改密码。
type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

// ListQuery 分页查询参数（各模块复用）
type ListQuery struct {
	Page  int    `form:"page" binding:"omitempty,min=1"`
	Size  int    `form:"size" binding:"omitempty,min=1"` // 上限由 Paginate 收敛，避免 >100 直接 400
	Order string `form:"order"`                          // 例: "id desc"
}

// Paginate 返回分页参数（Size 归一化到 [1,100]，缺省 10）
func (q *ListQuery) Paginate() (int, int) {
	if q.Page <= 0 {
		q.Page = 1
	}
	switch {
	case q.Size <= 0:
		q.Size = 10
	case q.Size > 100:
		q.Size = 100
	}
	return q.Page, q.Size
}

// OrderBy 将前端传入的 order 解析为安全的 ORDER BY 子句，避免 SQL 注入。
// order 形如 "created_at desc" 或 "created_at:desc"，多个字段以逗号分隔；
// 仅允许白名单内的列（allowed 的 key 为传入列名，value 为真实列名，可避免暴露表结构）。
// 若解析为空或不合法，回退到 def（如 "id DESC"）。
func (q *ListQuery) OrderBy(allowed map[string]string, def string) string {
	raw := strings.TrimSpace(q.Order)
	if raw == "" {
		return def
	}
	var parts []string
	for _, seg := range strings.Split(raw, ",") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		fields := strings.Fields(seg)
		col := fields[0]
		dir := "ASC"
		if len(fields) > 1 && strings.EqualFold(fields[1], "desc") {
			dir = "DESC"
		}
		if real, ok := allowed[col]; ok {
			parts = append(parts, real+" "+dir)
		}
	}
	if len(parts) == 0 {
		return def
	}
	return strings.Join(parts, ", ")
}
