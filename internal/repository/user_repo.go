package repository

import (
	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
)

// UserRepository 用户数据访问接口
// 多租户约定：所有按 ID/列表查询都必须匹配当前租户（由 gin.Context 携带）。
type UserRepository interface {
	Create(c *gin.Context, user *model.User) error
	GetByID(c *gin.Context, id int64) (*model.User, error)
	GetByIDGlobal(c *gin.Context, id int64) (*model.User, error)
	GetByUsername(c *gin.Context, tenantID int64, username string) (*model.User, error)
	GetByEmail(c *gin.Context, email string) (*model.User, error)
	Update(c *gin.Context, user *model.User) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, q *model.UserListQuery) ([]model.User, int64, error)
}
