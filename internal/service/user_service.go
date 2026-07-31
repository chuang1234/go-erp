package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
	"whalecloud/go-webapp/pkg/auth"
)

// UserService 用户业务逻辑（租户内用户管理）
type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// Create 租户内创建用户（管理员操作）；租户 ID 取自当前登录用户。
func (s *UserService) Create(c *gin.Context, req *model.CreateUserRequest) (*model.SafeUser, error) {
	tenantID := context.TenantID(c)
	if existing, _ := s.repo.GetByUsername(c, 0, req.Username); existing != nil {
		return nil, errors.New("用户名已存在")
	}
	if existing, _ := s.repo.GetByEmail(c, req.Email); existing != nil {
		return nil, errors.New("邮箱已存在")
	}
	hashed, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	role := req.Role
	if role == "" {
		role = model.RoleStaff
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	now := time.Now()
	user := &model.User{
		TenantID: tenantID, Username: req.Username, Password: hashed,
		Name: req.Name, Email: req.Email, Phone: req.Phone,
		Role: role, Status: status, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.Create(c, user); err != nil {
		return nil, err
	}
	return user.ToSafe(), nil
}

func (s *UserService) GetByID(c *gin.Context, id int64) (*model.SafeUser, error) {
	user, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user.ToSafe(), nil
}

func (s *UserService) Update(c *gin.Context, id int64, req *model.UpdateUserRequest) (*model.SafeUser, error) {
	user, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Phone != nil {
		user.Phone = *req.Phone
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.Status != nil {
		user.Status = *req.Status
	}
	user.UpdatedAt = time.Now()
	if err := s.repo.Update(c, user); err != nil {
		return nil, err
	}
	return user.ToSafe(), nil
}

func (s *UserService) Delete(c *gin.Context, id int64) error {
	user, err := s.repo.GetByID(c, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	return s.repo.Delete(c, id)
}

// List 返回当前租户下的用户（已做隔离）
func (s *UserService) List(c *gin.Context, query *model.ListQuery) ([]model.SafeUser, int64, error) {
	page, size := query.Paginate()
	users, total, err := s.repo.List(c, page, size)
	if err != nil {
		return nil, 0, err
	}
	safe := make([]model.SafeUser, 0, len(users))
	for _, u := range users {
		safe = append(safe, *u.ToSafe())
	}
	return safe, total, nil
}
