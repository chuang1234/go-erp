package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// SupplierService 供应商业务逻辑（按租户隔离）
type SupplierService struct {
	repo repository.SupplierRepository
}

func NewSupplierService(repo repository.SupplierRepository) *SupplierService {
	return &SupplierService{repo: repo}
}

func (s *SupplierService) Create(c *gin.Context, req *model.CreateSupplierRequest) (*model.Supplier, error) {
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	now := time.Now()
	sp := &model.Supplier{
		TenantID:  context.TenantID(c),
		Name:      req.Name,
		Code:      req.Code,
		Contact:   req.Contact,
		Phone:     req.Phone,
		Email:     req.Email,
		Address:   req.Address,
		Remark:    req.Remark,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(c, sp); err != nil {
		return nil, err
	}
	return sp, nil
}

func (s *SupplierService) GetByID(c *gin.Context, id int64) (*model.Supplier, error) {
	sp, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if sp == nil {
		return nil, errors.New("供应商不存在")
	}
	return sp, nil
}

func (s *SupplierService) Update(c *gin.Context, id int64, req *model.UpdateSupplierRequest) (*model.Supplier, error) {
	sp, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if sp == nil {
		return nil, errors.New("供应商不存在")
	}
	if req.Name != nil {
		sp.Name = *req.Name
	}
	if req.Code != nil {
		sp.Code = *req.Code
	}
	if req.Contact != nil {
		sp.Contact = *req.Contact
	}
	if req.Phone != nil {
		sp.Phone = *req.Phone
	}
	if req.Email != nil {
		sp.Email = *req.Email
	}
	if req.Address != nil {
		sp.Address = *req.Address
	}
	if req.Remark != nil {
		sp.Remark = *req.Remark
	}
	if req.Status != nil {
		sp.Status = *req.Status
	}
	sp.UpdatedAt = time.Now()
	if err := s.repo.Update(c, sp); err != nil {
		return nil, err
	}
	return sp, nil
}

func (s *SupplierService) Delete(c *gin.Context, id int64) error {
	sp, err := s.repo.GetByID(c, id)
	if err != nil {
		return err
	}
	if sp == nil {
		return errors.New("供应商不存在")
	}
	return s.repo.Delete(c, id)
}

func (s *SupplierService) List(c *gin.Context, query *model.ListQuery) ([]model.Supplier, int64, error) {
	page, size := query.Paginate()
	return s.repo.List(c, page, size)
}
