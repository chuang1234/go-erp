package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/pkg/auth"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// 认证相关错误
var (
	ErrTenantCodeExists   = errors.New("租户编码已存在")
	ErrUserExists         = errors.New("用户名或邮箱已存在")
	ErrInvalidCredential  = errors.New("用户名或密码错误")
	ErrTokenInvalid       = errors.New("刷新令牌无效或已过期")
	ErrNotAuthenticated   = errors.New("未认证")
	ErrUserNotFound       = errors.New("用户不存在")
	ErrAccountDisabled    = errors.New("账号已被禁用")
)

// AuthService 认证与令牌管理
type AuthService struct {
	userRepo    repository.UserRepository
	tenantRepo  repository.TenantRepository
	refreshRepo repository.RefreshTokenRepository
	jwtSecret   string
	accessExp   int // 访问令牌有效期（小时）
	refreshExp  int // 刷新令牌有效期（小时）
}

func NewAuthService(
	userRepo repository.UserRepository,
	tenantRepo repository.TenantRepository,
	refreshRepo repository.RefreshTokenRepository,
	jwtSecret string,
	accessExp, refreshExp int,
) *AuthService {
	return &AuthService{
		userRepo: userRepo, tenantRepo: tenantRepo, refreshRepo: refreshRepo,
		jwtSecret: jwtSecret, accessExp: accessExp, refreshExp: refreshExp,
	}
}

// Register 注册：一步创建租户 + 首个管理员账号
func (s *AuthService) Register(c *gin.Context, req *model.RegisterRequest) (*model.LoginResponse, error) {
	if existing, _ := s.tenantRepo.GetByCode(c, req.CompanyCode); existing != nil {
		return nil, ErrTenantCodeExists
	}
	if existing, _ := s.userRepo.GetByUsername(c, 0, req.AdminUsername); existing != nil {
		return nil, ErrUserExists
	}
	if existing, _ := s.userRepo.GetByEmail(c, req.AdminEmail); existing != nil {
		return nil, ErrUserExists
	}

	now := time.Now()
	tenant := &model.Tenant{
		Name: req.CompanyName, Code: req.CompanyCode, Status: 1,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.tenantRepo.Create(c, tenant); err != nil {
		return nil, err
	}

	hashed, err := auth.HashPassword(req.AdminPassword)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		TenantID: tenant.ID, Username: req.AdminUsername, Password: hashed,
		Name: req.AdminName, Email: req.AdminEmail, Phone: req.AdminPhone,
		Role: model.RoleAdmin, Status: 1, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.userRepo.Create(c, user); err != nil {
		return nil, err
	}
	return s.issueTokens(c, user)
}

// Login 登录
func (s *AuthService) Login(c *gin.Context, req *model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(c, 0, req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredential
	}
	if user.Status != 1 {
		return nil, ErrAccountDisabled
	}
	if !auth.CheckPassword(user.Password, req.Password) {
		return nil, ErrInvalidCredential
	}
	return s.issueTokens(c, user)
}

// issueTokens 生成 access + refresh，并把 refresh 落库以便撤销
func (s *AuthService) issueTokens(c *gin.Context, user *model.User) (*model.LoginResponse, error) {
	claims := &auth.Claims{
		UserID: user.ID, TenantID: user.TenantID,
		Username: user.Username, Role: user.Role,
	}
	access, exp, err := auth.GenerateAccessToken(s.jwtSecret, claims, s.accessExp)
	if err != nil {
		return nil, err
	}
	refreshStr, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	rt := &model.RefreshToken{
		TenantID: user.TenantID, UserID: user.ID, Token: refreshStr,
		ExpiresAt: time.Now().Add(time.Duration(s.refreshExp) * time.Hour),
		CreatedAt: time.Now(),
	}
	if err := s.refreshRepo.Create(c, rt); err != nil {
		return nil, err
	}
	return &model.LoginResponse{
		Token: model.TokenResponse{
			AccessToken: access, RefreshToken: refreshStr,
			ExpiresAt: exp.UnixMilli(), TokenType: "Bearer",
		},
		User: user.ToSafe(),
	}, nil
}

// Refresh 用 refresh token 换取新的令牌对（轮换：旧 refresh 撤销）
func (s *AuthService) Refresh(c *gin.Context, refreshToken string) (*model.TokenResponse, error) {
	rt, err := s.refreshRepo.GetByToken(c, refreshToken)
	if err != nil {
		return nil, err
	}
	if rt == nil || rt.Revoked || rt.ExpiresAt.Before(time.Now()) {
		return nil, ErrTokenInvalid
	}
	// 刷新接口不挂鉴权中间件，不能用按租户隔离的 GetByID；
	// 身份来自可信的刷新令牌，这里跨租户按主键取用户，并校验租户归属。
	user, err := s.userRepo.GetByIDGlobal(c, rt.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil || user.Status != 1 || user.TenantID != rt.TenantID {
		return nil, ErrTokenInvalid
	}
	_ = s.refreshRepo.Revoke(c, refreshToken)
	resp, err := s.issueTokens(c, user)
	if err != nil {
		return nil, err
	}
	return &resp.Token, nil
}

// Logout 登出：撤销该用户所有刷新令牌（强制全部终端重新登录）
func (s *AuthService) Logout(c *gin.Context) error {
	u, ok := context.GetCurrentUser(c)
	if !ok {
		return ErrNotAuthenticated
	}
	return s.refreshRepo.RevokeAllForUser(c, u.UserID)
}

// GetProfile 获取当前登录用户信息
func (s *AuthService) GetProfile(c *gin.Context) (*model.SafeUser, error) {
	u, ok := context.GetCurrentUser(c)
	if !ok {
		return nil, ErrNotAuthenticated
	}
	user, err := s.userRepo.GetByID(c, u.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user.ToSafe(), nil
}

// UpdateProfile 维护个人资料（不含角色/密码）
func (s *AuthService) UpdateProfile(c *gin.Context, req *model.UpdateProfileRequest) (*model.SafeUser, error) {
	u, ok := context.GetCurrentUser(c)
	if !ok {
		return nil, ErrNotAuthenticated
	}
	user, err := s.userRepo.GetByID(c, u.UserID)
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
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(c, user); err != nil {
		return nil, err
	}
	return user.ToSafe(), nil
}

// ChangePassword 修改密码（改密后撤销其他令牌，强制重新登录）
func (s *AuthService) ChangePassword(c *gin.Context, req *model.ChangePasswordRequest) error {
	u, ok := context.GetCurrentUser(c)
	if !ok {
		return ErrNotAuthenticated
	}
	user, err := s.userRepo.GetByID(c, u.UserID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	if !auth.CheckPassword(user.Password, req.OldPassword) {
		return errors.New("原密码错误")
	}
	hashed, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	user.Password = hashed
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(c, user); err != nil {
		return err
	}
	return s.refreshRepo.RevokeAllForUser(c, user.ID)
}
