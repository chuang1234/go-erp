package repository

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/model"
)

// RefreshTokenRepository 刷新令牌仓储，用于 token 的发放、校验与撤销。
type RefreshTokenRepository interface {
	Create(c *gin.Context, rt *model.RefreshToken) error
	GetByToken(c *gin.Context, token string) (*model.RefreshToken, error)
	Revoke(c *gin.Context, token string) error
	RevokeAllForUser(c *gin.Context, userID int64) error
	DeleteExpired(c *gin.Context) error
}

type refreshTokenRepositoryDB struct {
	db *gorm.DB
}

func NewRefreshTokenRepositoryDB(db *gorm.DB) RefreshTokenRepository {
	return &refreshTokenRepositoryDB{db: db}
}

func (r *refreshTokenRepositoryDB) Create(c *gin.Context, rt *model.RefreshToken) error {
	return r.db.WithContext(c).Create(rt).Error
}

func (r *refreshTokenRepositoryDB) GetByToken(c *gin.Context, token string) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	if err := r.db.WithContext(c).Where("token = ?", token).First(&rt).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &rt, nil
}

func (r *refreshTokenRepositoryDB) Revoke(c *gin.Context, token string) error {
	return r.db.WithContext(c).Model(&model.RefreshToken{}).
		Where("token = ?", token).Update("revoked", true).Error
}

func (r *refreshTokenRepositoryDB) RevokeAllForUser(c *gin.Context, userID int64) error {
	return r.db.WithContext(c).Model(&model.RefreshToken{}).
		Where("user_id = ?", userID).Update("revoked", true).Error
}

func (r *refreshTokenRepositoryDB) DeleteExpired(c *gin.Context) error {
	return r.db.WithContext(c).Where("expires_at < ?", time.Now()).
		Delete(&model.RefreshToken{}).Error
}
