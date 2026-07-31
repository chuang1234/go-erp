package context

import "github.com/gin-gonic/gin"

// CurrentUser 当前登录用户信息，由鉴权中间件注入到 gin.Context。
type CurrentUser struct {
	UserID   int64
	TenantID int64
	Username string
	Role     string
}

const currentUserKey = "current_user"

// SetCurrentUser 将当前用户写入上下文。
func SetCurrentUser(c *gin.Context, u *CurrentUser) {
	c.Set(currentUserKey, u)
}

// GetCurrentUser 从上下文取出当前用户。
func GetCurrentUser(c *gin.Context) (*CurrentUser, bool) {
	v, ok := c.Get(currentUserKey)
	if !ok {
		return nil, false
	}
	u, ok := v.(*CurrentUser)
	return u, ok
}

// TenantID 便捷获取当前租户 ID，未登录返回 0。
// 多租户隔离的核心：所有业务查询都以此为过滤条件。
func TenantID(c *gin.Context) int64 {
	if u, ok := GetCurrentUser(c); ok {
		return u.TenantID
	}
	return 0
}
