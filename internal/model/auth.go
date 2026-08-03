package model

import "time"

// RefreshToken 刷新令牌记录，存于数据库以便主动撤销/轮换。
// 登录时生成一条；刷新时校验未过期且未撤销；登出时标记 revoked。
type RefreshToken struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64     `json:"tenantId" gorm:"index;comment:租户ID（多租户隔离）"`
	UserID    int64     `json:"userId" gorm:"index;comment:所属用户ID"`
	Token     string    `json:"-" gorm:"size:100;uniqueIndex;comment:刷新令牌随机串（不返回前端）"`
	ExpiresAt time.Time `json:"expiresAt" gorm:"comment:过期时间"`
	Revoked   bool      `json:"revoked" gorm:"default:false;index;comment:是否已撤销"`
	CreatedAt time.Time `json:"createdAt" gorm:"comment:创建时间"`
}

// RegisterRequest 注册请求：一步创建租户 + 首个管理员账号。
type RegisterRequest struct {
	CompanyName   string `json:"companyName" binding:"required"`   // 租户/公司名
	CompanyCode   string `json:"companyCode" binding:"required"`   // 租户编码，全局唯一
	AdminUsername string `json:"adminUsername" binding:"required"` // 管理员登录名
	AdminPassword string `json:"adminPassword" binding:"required,min=6"`
	AdminName     string `json:"adminName" binding:"required"`
	AdminEmail    string `json:"adminEmail" binding:"required,email"`
	AdminPhone    string `json:"adminPhone"`
}

// LoginRequest 登录请求。
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// TokenResponse 令牌对。
type TokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresAt    int64  `json:"expiresAt"` // 毫秒时间戳
	TokenType    string `json:"tokenType"` // Bearer
}

// LoginResponse 登录成功返回。
type LoginResponse struct {
	Token TokenResponse `json:"token"`
	User  *SafeUser     `json:"user"`
}

// RefreshRequest 用刷新令牌换取新的访问令牌。
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}
