package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// CustomerService 客户业务逻辑（按租户隔离）
type CustomerService struct {
	repo repository.CustomerRepository
}

func NewCustomerService(repo repository.CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

func (s *CustomerService) Create(c *gin.Context, req *model.CreateCustomerRequest) (*model.Customer, error) {
	status := req.Status
	if status == 0 {
		status = 1
	}
	now := time.Now()
	cu := &model.Customer{
		TenantID: context.TenantID(c),
		Name:     req.Name,
		Code:     req.Code,
		Contact:  req.Contact,
		Phone:    req.Phone,
		Email:    req.Email,
		Address:  req.Address,
		Region:   req.Region,
		Remark:   req.Remark,
		Status:   status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(c, cu); err != nil {
		return nil, err
	}
	return cu, nil
}

func (s *CustomerService) GetByID(c *gin.Context, id int64) (*model.Customer, error) {
	cu, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if cu == nil {
		return nil, errors.New("客户不存在")
	}
	return cu, nil
}

func (s *CustomerService) Update(c *gin.Context, id int64, req *model.UpdateCustomerRequest) (*model.Customer, error) {
	cu, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if cu == nil {
		return nil, errors.New("客户不存在")
	}
	if req.Name != nil {
		cu.Name = *req.Name
	}
	if req.Code != nil {
		cu.Code = *req.Code
	}
	if req.Contact != nil {
		cu.Contact = *req.Contact
	}
	if req.Phone != nil {
		cu.Phone = *req.Phone
	}
	if req.Email != nil {
		cu.Email = *req.Email
	}
	if req.Address != nil {
		cu.Address = *req.Address
	}
	if req.Region != nil {
		cu.Region = *req.Region
	}
	if req.Remark != nil {
		cu.Remark = *req.Remark
	}
	if req.Status != nil {
		cu.Status = *req.Status
	}
	cu.UpdatedAt = time.Now()
	if err := s.repo.Update(c, cu); err != nil {
		return nil, err
	}
	return cu, nil
}

func (s *CustomerService) Delete(c *gin.Context, id int64) error {
	cu, err := s.repo.GetByID(c, id)
	if err != nil {
		return err
	}
	if cu == nil {
		return errors.New("客户不存在")
	}
	return s.repo.Delete(c, id)
}

func (s *CustomerService) List(c *gin.Context, query *model.ListQuery) ([]model.Customer, int64, error) {
	page, size := query.Paginate()
	return s.repo.List(c, page, size)
}
