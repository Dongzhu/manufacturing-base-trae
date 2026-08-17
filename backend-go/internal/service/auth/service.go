package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/ratelimit"
	jwtmgr "github.com/manufacturing-base/backend-go/internal/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("用户名或密码错误")
var ErrUserDisabled = errors.New("账号已禁用")
var ErrInvalidRefreshToken = errors.New("刷新令牌无效或已过期")
var ErrOperationPasswordNotSet = errors.New("操作密码未设置")
var ErrOperationPasswordMismatch = errors.New("操作密码错误")
var ErrAccountLocked = errors.New("登录尝试过多，请稍后再试")

type Service struct {
	db              *gorm.DB
	jwt             *jwtmgr.Manager
	loginRateLimiter *ratelimit.LoginRateLimiter
}

func NewService(db *gorm.DB, jwt *jwtmgr.Manager, loginRateLimiter *ratelimit.LoginRateLimiter) *Service {
	return &Service{
		db:              db,
		jwt:             jwt,
		loginRateLimiter: loginRateLimiter,
	}
}

// JWT 返回JWT管理器实例，用于Logout时吊销token
func (s *Service) JWT() *jwtmgr.Manager {
	return s.jwt
}

type LoginResult struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	ExpiresIn    int64    `json:"expires_in"`
	User         UserDTO  `json:"user"`
}

type UserDTO struct {
	ID          model.ID `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

type UserListItem struct {
	ID          model.ID  `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	IsActive    bool      `json:"is_active"`
	Roles       []string  `json:"roles"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

func (s *Service) Login(ctx context.Context, username, password string, ip string) (*LoginResult, error) {
	// 1. 登录限速检查（防暴力破解）
	if s.loginRateLimiter != nil {
		if locked, retryAfter := s.loginRateLimiter.IsLocked(username); locked {
			return nil, fmt.Errorf("%w: 请 %s 后再试", ErrAccountLocked, retryAfter.Round(time.Second))
		}
	}

	var user model.User
	err := s.db.WithContext(ctx).Preload("Roles").Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 模拟bcrypt验证以增加时间恒定性，防止时序攻击
			bcrypt.CompareHashAndPassword([]byte("$2a$10$dummy.hash.to.prevent.timing.attack................"), []byte(password))
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !user.IsActive {
		// 统一错误消息，防止用户名枚举
		if s.loginRateLimiter != nil {
			s.loginRateLimiter.RecordFailure(username)
		}
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		// 记录失败
		if s.loginRateLimiter != nil {
			s.loginRateLimiter.RecordFailure(username)
		}
		return nil, ErrInvalidCredentials
	}

	// 登录成功：清除失败计数
	if s.loginRateLimiter != nil {
		s.loginRateLimiter.ClearFailures(username)
	}

	roles := roleCodes(user.Roles)
	token, err := s.jwt.Sign(user.ID.String(), user.Username, roles)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwt.SignRefresh(user.ID.String(), user.Username, roles)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	s.db.WithContext(ctx).Model(&user).Update("last_login_at", now)

	perms, _ := s.loadPermissions(ctx, user.ID)
	return &LoginResult{
		AccessToken:  token,
		RefreshToken: refreshToken,
		ExpiresIn:    s.jwt.ExpireSeconds(),
		User: UserDTO{
			ID:          user.ID,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Email:       user.Email,
			Roles:       roles,
			Permissions: perms,
		},
	}, nil
}

// Refresh 验证 refresh token 并颁发新的 access + refresh token 对。
// refresh token 仅能通过 /auth/refresh 端点使用，不能用于 API 鉴权。
// 每次刷新会颁发新的 refresh token，实现简单的轮换机制。
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*LoginResult, error) {
	claims, err := s.jwt.ParseRefresh(refreshToken)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", claims.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrUserDisabled
	}
	roles := roleCodes(user.Roles)
	token, err := s.jwt.Sign(user.ID.String(), user.Username, roles)
	if err != nil {
		return nil, err
	}
	newRefresh, err := s.jwt.SignRefresh(user.ID.String(), user.Username, roles)
	if err != nil {
		return nil, err
	}
	perms, _ := s.loadPermissions(ctx, user.ID)
	return &LoginResult{
		AccessToken:  token,
		RefreshToken: newRefresh,
		ExpiresIn:    s.jwt.ExpireSeconds(),
		User: UserDTO{
			ID:          user.ID,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Email:       user.Email,
			Roles:       roles,
			Permissions: perms,
		},
	}, nil
}

func (s *Service) GetUser(ctx context.Context, userID model.ID) (*UserDTO, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}
	perms, _ := s.loadPermissions(ctx, userID)
	return &UserDTO{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Email:       user.Email,
		Roles:       roleCodes(user.Roles),
		Permissions: perms,
	}, nil
}

func (s *Service) ListUsers(ctx context.Context) ([]UserListItem, error) {
	var users []model.User
	if err := s.db.WithContext(ctx).Preload("Roles").Order("username ASC").Find(&users).Error; err != nil {
		return nil, err
	}
	items := make([]UserListItem, 0, len(users))
	for _, u := range users {
		items = append(items, UserListItem{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			Email:       u.Email,
			IsActive:    u.IsActive,
			Roles:       roleCodes(u.Roles),
			LastLoginAt: u.LastLoginAt,
		})
	}
	return items, nil
}

// LoadPermissionsForUser returns permission codes for RBAC enforcement.
func (s *Service) LoadPermissionsForUser(ctx context.Context, userID model.ID) ([]string, error) {
	return s.loadPermissions(ctx, userID)
}

func (s *Service) loadPermissions(ctx context.Context, userID model.ID) ([]string, error) {
	var codes []string
	err := s.db.WithContext(ctx).Table("permissions p").
		Select("DISTINCT p.code").
		Joins("JOIN role_permissions rp ON rp.permission_id = p.id").
		Joins("JOIN user_roles ur ON ur.role_id = rp.role_id").
		Where("ur.user_id = ?", userID).
		Pluck("p.code", &codes).Error
	return codes, err
}

func roleCodes(roles []model.Role) []string {
	codes := make([]string, 0, len(roles))
	for _, r := range roles {
		codes = append(codes, r.Code)
	}
	return codes
}

var ErrUsernameTaken = errors.New("用户名已存在")
var ErrRoleNotFound = errors.New("角色不存在")

type RoleItem struct {
	ID   model.ID `json:"id"`
	Code string   `json:"code"`
	Name string   `json:"name"`
}

type CreateUserInput struct {
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
}

type UpdateUserInput struct {
	DisplayName *string  `json:"display_name"`
	Email       *string  `json:"email"`
	IsActive    *bool    `json:"is_active"`
	Password    *string  `json:"password"`
	Roles       []string `json:"roles"`
}

func (s *Service) ListRoles(ctx context.Context) ([]RoleItem, error) {
	var roles []model.Role
	if err := s.db.WithContext(ctx).Order("code ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	items := make([]RoleItem, 0, len(roles))
	for _, r := range roles {
		items = append(items, RoleItem{ID: r.ID, Code: r.Code, Name: r.Name})
	}
	return items, nil
}

// UpdateRoleInput 更新角色输入
type UpdateRoleInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// UpdateRole 更新角色基本信息
func (s *Service) UpdateRole(ctx context.Context, id model.ID, in UpdateRoleInput) (*model.Role, error) {
	var role model.Role
	if err := s.db.WithContext(ctx).First(&role, "id = ?", id).Error; err != nil {
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.Name != nil && *in.Name != "" {
		updates["name"] = *in.Name
	}
	if in.Description != nil {
		updates["description"] = *in.Description
	}
	if len(updates) > 0 {
		if err := s.db.WithContext(ctx).Model(&role).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	return &role, nil
}

// DeleteRole 删除角色（系统内置角色不可删除）
func (s *Service) DeleteRole(ctx context.Context, id model.ID) error {
	var role model.Role
	if err := s.db.WithContext(ctx).First(&role, "id = ?", id).Error; err != nil {
		return err
	}
	// 防止删除有用户关联的角色
	var userCount int64
	if err := s.db.WithContext(ctx).Table("user_roles").Where("role_id = ?", id).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount > 0 {
		return errors.New("该角色下仍有用户，无法删除")
	}
	return s.db.WithContext(ctx).Delete(&role).Error
}

func (s *Service) CreateUser(ctx context.Context, in CreateUserInput) (*UserListItem, error) {
	if in.Username == "" || in.Password == "" || in.DisplayName == "" {
		return nil, errors.New("用户名、密码、显示名不能为空")
	}
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.User{}).Where("username = ?", in.Username).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrUsernameTaken
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	user := model.User{
		ID:           model.NewUUID(),
		Username:     in.Username,
		PasswordHash: hash,
		DisplayName:  in.DisplayName,
		Email:        in.Email,
		IsActive:     true,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return s.syncUserRoles(ctx, tx, user.ID, in.Roles)
	}); err != nil {
		return nil, err
	}
	return s.getUserListItem(ctx, user.ID)
}

func (s *Service) UpdateUser(ctx context.Context, userID model.ID, in UpdateUserInput) (*UserListItem, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.DisplayName != nil {
		updates["display_name"] = *in.DisplayName
	}
	if in.Email != nil {
		updates["email"] = *in.Email
	}
	if in.IsActive != nil {
		updates["is_active"] = *in.IsActive
	}
	if in.Password != nil && *in.Password != "" {
		hash, err := HashPassword(*in.Password)
		if err != nil {
			return nil, err
		}
		updates["password_hash"] = hash
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&model.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
				return err
			}
		}
		if in.Roles != nil {
			return s.syncUserRoles(ctx, tx, userID, in.Roles)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return s.getUserListItem(ctx, userID)
}

func (s *Service) syncUserRoles(ctx context.Context, tx *gorm.DB, userID model.ID, roleCodes []string) error {
	if err := tx.Exec("DELETE FROM user_roles WHERE user_id = ?", userID).Error; err != nil {
		return err
	}
	if len(roleCodes) == 0 {
		return nil
	}
	var roles []model.Role
	if err := tx.Where("code IN ?", roleCodes).Find(&roles).Error; err != nil {
		return err
	}
	if len(roles) != len(roleCodes) {
		return ErrRoleNotFound
	}
	for _, r := range roles {
		if err := tx.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, r.ID).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) getUserListItem(ctx context.Context, userID model.ID) (*UserListItem, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}
	item := UserListItem{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Email:       user.Email,
		IsActive:    user.IsActive,
		Roles:       roleCodes(user.Roles),
		LastLoginAt: user.LastLoginAt,
	}
	return &item, nil
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

// ComparePassword 校验明文密码与哈希是否匹配（供 handler 层复用）
func ComparePassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// DB 返回带上下文的数据库连接（供 handler 层做轻量查询）
func (s *Service) DB(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx)
}

// VerifyOperationPassword 验证二层防篡改操作密码（BOM写回/删除/拆解等敏感操作）
func (s *Service) VerifyOperationPassword(ctx context.Context, userID model.ID, password string) error {
	var user model.User
	if err := s.db.WithContext(ctx).Select("operation_password_hash").First(&user, "id = ?", userID).Error; err != nil {
		return err
	}
	if user.OperationPasswordHash == "" {
		return ErrOperationPasswordNotSet
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.OperationPasswordHash), []byte(password)); err != nil {
		return ErrOperationPasswordMismatch
	}
	return nil
}

// SetOperationPassword 设置或修改二层防篡改操作密码
func (s *Service) SetOperationPassword(ctx context.Context, userID model.ID, password string) error {
	if password == "" {
		return errors.New("操作密码不能为空")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ?", userID).
		Update("operation_password_hash", hash).Error
}

// HasOperationPassword 检查用户是否已设置操作密码
func (s *Service) HasOperationPassword(ctx context.Context, userID model.ID) (bool, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Select("operation_password_hash").First(&user, "id = ?", userID).Error; err != nil {
		return false, err
	}
	return user.OperationPasswordHash != "", nil
}
