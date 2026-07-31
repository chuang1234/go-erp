package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/pkg/auth"
	"whalecloud/go-webapp/pkg/response"
)

// AuthMiddleware 校验 Bearer Token，并把当前用户注入 gin.Context。
// 后续所有受保护路由都应挂此中间件。
func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.Fail(c, response.CodeUnauthorized, "未提供认证令牌")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := auth.ParseAccessToken(secret, tokenStr)
		if err != nil {
			response.Fail(c, response.CodeUnauthorized, "令牌无效或已过期")
			c.Abort()
			return
		}
		context.SetCurrentUser(c, &context.CurrentUser{
			UserID:   claims.UserID,
			TenantID: claims.TenantID,
			Username: claims.Username,
			Role:     claims.Role,
		})
		c.Next()
	}
}

// RequireRole 角色校验中间件，必须放在 AuthMiddleware 之后。
// 用法：.Use(middleware.RequireRole("admin", "manager"))
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := context.GetCurrentUser(c)
		if !ok {
			response.Fail(c, response.CodeUnauthorized, "未认证")
			c.Abort()
			return
		}
		for _, r := range roles {
			if u.Role == r {
				c.Next()
				return
			}
		}
		response.Fail(c, response.CodeForbidden, "无权访问该资源")
		c.Abort()
	}
}
