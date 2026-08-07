package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// CategoryService 商品目录业务逻辑（按租户隔离）
type CategoryService struct {
	repo repository.CategoryRepository
	db   *gorm.DB
}

func NewCategoryService(repo repository.CategoryRepository, db *gorm.DB) *CategoryService {
	return &CategoryService{repo: repo, db: db}
}

func (s *CategoryService) Create(c *gin.Context, req *model.CreateCategoryRequest) (*model.Category, error) {
	status := model.CategoryStatusEnabled
	if req.Status != nil && *req.Status != "" {
		if *req.Status != model.CategoryStatusEnabled && *req.Status != model.CategoryStatusDisabled {
			return nil, errors.New("目录状态非法")
		}
		status = *req.Status
	}
	now := time.Now()
	cat := &model.Category{
		TenantID: context.TenantID(c),
		Name:     req.Name,
		ParentID: req.ParentID,
		Sort:     req.Sort,
		Status:   status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(c, cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *CategoryService) GetByID(c *gin.Context, id int64) (*model.Category, error) {
	cat, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if cat == nil {
		return nil, errors.New("目录不存在")
	}
	return cat, nil
}

func (s *CategoryService) Update(c *gin.Context, id int64, req *model.UpdateCategoryRequest) (*model.Category, error) {
	cat, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if cat == nil {
		return nil, errors.New("目录不存在")
	}
	if req.Name != nil {
		cat.Name = *req.Name
	}
	if req.ParentID != nil {
		cat.ParentID = *req.ParentID
	}
	if req.Sort != nil {
		cat.Sort = *req.Sort
	}
	if req.Status != nil {
		if *req.Status != model.CategoryStatusEnabled && *req.Status != model.CategoryStatusDisabled {
			return nil, errors.New("目录状态非法")
		}
		cat.Status = *req.Status
	}
	cat.UpdatedAt = time.Now()
	if err := s.repo.Update(c, cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *CategoryService) Delete(c *gin.Context, id int64) error {
	cat, err := s.repo.GetByID(c, id)
	if err != nil {
		return err
	}
	if cat == nil {
		return errors.New("目录不存在")
	}
	tid := context.TenantID(c)
	// 引用校验：仍关联商品 / 含子目录时拒绝删除，避免孤儿数据或悬空父子引用
	var productCnt, childCnt int64
	s.db.WithContext(c).Model(&model.Product{}).Where("tenant_id = ? AND category_id = ?", tid, id).Count(&productCnt)
	if productCnt > 0 {
		return fmt.Errorf("该目录仍关联 %d 个商品，无法删除", productCnt)
	}
	s.db.WithContext(c).Model(&model.Category{}).Where("tenant_id = ? AND parent_id = ?", tid, id).Count(&childCnt)
	if childCnt > 0 {
		return fmt.Errorf("该目录下还有 %d 个子目录，无法删除", childCnt)
	}
	return s.repo.Delete(c, id)
}

func (s *CategoryService) List(c *gin.Context, query *model.CategoryListQuery) ([]model.Category, int64, error) {
	return s.repo.List(c, query)
}
