package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

type userRepositoryDB struct {
	db *gorm.DB
}

// NewUserRepositoryDB 基于 GORM 创建用户仓储
func NewUserRepositoryDB(db *gorm.DB) UserRepository {
	return &userRepositoryDB{db: db}
}

func (r *userRepositoryDB) Create(c *gin.Context, user *model.User) error {
	return r.db.WithContext(c).Create(user).Error
}

// GetByID 仅返回当前租户下的用户（多租户隔离）
func (r *userRepositoryDB) GetByID(c *gin.Context, id int64) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// GetByIDGlobal 跨租户按主键查询（不施加租户隔离）。
// 仅用于刷新令牌等“身份已由可信凭据携带”的场景，调用方须自行校验租户归属。
func (r *userRepositoryDB) GetByIDGlobal(c *gin.Context, id int64) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(c).First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepositoryDB) GetByUsername(c *gin.Context, _ int64, username string) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(c).Where("username = ?", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepositoryDB) GetByEmail(c *gin.Context, email string) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(c).Where("email = ?", email).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepositoryDB) Update(c *gin.Context, user *model.User) error {
	return r.db.WithContext(c).Model(user).Updates(user).Error
}

func (r *userRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.User{}, id).Error
}

func (r *userRepositoryDB) List(c *gin.Context, q *model.UserListQuery) ([]model.User, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.User
		total int64
	)
	db := r.db.WithContext(c).Model(&model.User{}).Where("tenant_id = ?", context.TenantID(c))
	if q.Username != "" {
		db = db.Where("username LIKE ?", "%"+q.Username+"%")
	}
	if q.Name != "" {
		db = db.Where("name LIKE ?", "%"+q.Name+"%")
	}
	if q.Role != "" {
		db = db.Where("role = ?", q.Role)
	}
	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
	}
	if q.CreatedAtStart != "" {
		db = db.Where("DATE(created_at) >= ?", q.CreatedAtStart)
	}
	if q.CreatedAtEnd != "" {
		db = db.Where("DATE(created_at) <= ?", q.CreatedAtEnd)
	}
	if q.UpdatedAtStart != "" {
		db = db.Where("DATE(updated_at) >= ?", q.UpdatedAtStart)
	}
	if q.UpdatedAtEnd != "" {
		db = db.Where("DATE(updated_at) <= ?", q.UpdatedAtEnd)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{"id": "id", "created_at": "created_at", "updated_at": "updated_at"}
	if err := db.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
