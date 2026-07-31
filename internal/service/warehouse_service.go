package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// WarehouseService 仓库业务逻辑（按租户隔离）
type WarehouseService struct {
	repo repository.WarehouseRepository
}

func NewWarehouseService(repo repository.WarehouseRepository) *WarehouseService {
	return &WarehouseService{repo: repo}
}

func (s *WarehouseService) Create(c *gin.Context, req *model.CreateWarehouseRequest) (*model.Warehouse, error) {
	status := req.Status
	if status == 0 {
		status = 1
	}
	now := time.Now()
	w := &model.Warehouse{
		TenantID: context.TenantID(c), Name: req.Name, Code: req.Code,
		Location: req.Location, Contact: req.Contact, SalesRegions: req.SalesRegions, Status: status,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.Create(c, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *WarehouseService) GetByID(c *gin.Context, id int64) (*model.Warehouse, error) {
	w, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errors.New("仓库不存在")
	}
	return w, nil
}

func (s *WarehouseService) Update(c *gin.Context, id int64, req *model.UpdateWarehouseRequest) (*model.Warehouse, error) {
	w, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errors.New("仓库不存在")
	}
	if req.Name != nil {
		w.Name = *req.Name
	}
	if req.Code != nil {
		w.Code = *req.Code
	}
	if req.Location != nil {
		w.Location = *req.Location
	}
	if req.Contact != nil {
		w.Contact = *req.Contact
	}
	if req.SalesRegions != nil {
		w.SalesRegions = *req.SalesRegions
	}
	if req.Status != nil {
		w.Status = *req.Status
	}
	w.UpdatedAt = time.Now()
	if err := s.repo.Update(c, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *WarehouseService) Delete(c *gin.Context, id int64) error {
	w, err := s.repo.GetByID(c, id)
	if err != nil {
		return err
	}
	if w == nil {
		return errors.New("仓库不存在")
	}
	return s.repo.Delete(c, id)
}

func (s *WarehouseService) List(c *gin.Context, query *model.ListQuery) ([]model.Warehouse, int64, error) {
	page, size := query.Paginate()
	return s.repo.List(c, page, size)
}
