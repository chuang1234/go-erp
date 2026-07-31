package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// CategoryService 商品目录业务逻辑（按租户隔离）
type CategoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) Create(c *gin.Context, req *model.CreateCategoryRequest) (*model.Category, error) {
	status := req.Status
	if status == 0 {
		status = 1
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
	return s.repo.Delete(c, id)
}

func (s *CategoryService) List(c *gin.Context, query *model.ListQuery) ([]model.Category, int64, error) {
	page, size := query.Paginate()
	return s.repo.List(c, page, size)
}
