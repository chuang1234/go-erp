package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"
)

// Recovery 异常恢复中间件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Panic recovered: %v", err)
				response.FailWithMsg(c, fmt.Sprintf("服务器内部错误: %v", err))
				c.Abort()
			}
		}()
		c.Next()
	}
}
