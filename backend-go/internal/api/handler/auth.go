package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	authsvc "github.com/manufacturing-base/backend-go/internal/service/auth"
)

type AuthHandler struct {
	svc *authsvc.Service
}

func NewAuthHandler(svc *authsvc.Service) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	result, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, authsvc.ErrInvalidCredentials) || errors.Is(err, authsvc.ErrUserDisabled) {
			response.Error(c, http.StatusUnauthorized, 401, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Refresh 使用 refresh token 换取新的 access + refresh token 对。
// POST /api/v1/auth/refresh  （公开端点，无需 access token）
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	result, err := h.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, authsvc.ErrInvalidRefreshToken) || errors.Is(err, authsvc.ErrUserDisabled) {
			response.Error(c, http.StatusUnauthorized, 401, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	user, err := h.svc.GetUser(c.Request.Context(), model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, user)
}

func (h *AuthHandler) ListUsers(c *gin.Context) {
	users, err := h.svc.ListUsers(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, users)
}

func (h *AuthHandler) ListRoles(c *gin.Context) {
	roles, err := h.svc.ListRoles(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, roles)
}

type createUserRequest struct {
	Username    string   `json:"username" binding:"required"`
	Password    string   `json:"password" binding:"required,min=6"`
	DisplayName string   `json:"display_name" binding:"required"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
}

func (h *AuthHandler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	user, err := h.svc.CreateUser(c.Request.Context(), authsvc.CreateUserInput{
		Username: req.Username, Password: req.Password,
		DisplayName: req.DisplayName, Email: req.Email, Roles: req.Roles,
	})
	if err != nil {
		if errors.Is(err, authsvc.ErrUsernameTaken) || errors.Is(err, authsvc.ErrRoleNotFound) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, user)
}

type updateUserRequest struct {
	DisplayName *string  `json:"display_name"`
	Email       *string  `json:"email"`
	IsActive    *bool    `json:"is_active"`
	Password    *string  `json:"password"`
	Roles       []string `json:"roles"`
}

func (h *AuthHandler) UpdateUser(c *gin.Context) {
	id := paramModelID(c)
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	user, err := h.svc.UpdateUser(c.Request.Context(), id, authsvc.UpdateUserInput{
		DisplayName: req.DisplayName, Email: req.Email, IsActive: req.IsActive,
		Password: req.Password, Roles: req.Roles,
	})
	if err != nil {
		if errors.Is(err, authsvc.ErrRoleNotFound) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, user)
}

// ─── 二层防篡改操作密码 ──────────────────────────────────────────

type setOperationPasswordRequest struct {
	OldPassword        string `json:"old_password"`         // 首次设置可空；修改时需验证旧操作密码或登录密码
	NewOperationPassword string `json:"new_operation_password" binding:"required,min=4,max=64"`
	LoginPassword      string `json:"login_password" binding:"required"` // 登录密码二次确认，防篡改
}

// SetOperationPassword 设置或修改二层操作密码
// PUT /api/v1/auth/operation-password
func (h *AuthHandler) SetOperationPassword(c *gin.Context) {
	var req setOperationPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效：操作密码需 4-64 位")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ctx := c.Request.Context()
	// 验证登录密码（防篡改：即使 token 泄露也无法改操作密码）
	var user model.User
	if err := h.svc.DB(ctx).Select("password_hash, operation_password_hash").First(&user, "id = ?", userID).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "用户查询失败")
		return
	}
	if err := authsvc.ComparePassword(user.PasswordHash, req.LoginPassword); err != nil {
		response.Error(c, http.StatusForbidden, 403, "登录密码错误，无法设置操作密码")
		return
	}
	// 若已设置操作密码，需验证旧操作密码（除非用登录密码已验证且 old_password 为空时允许首次设置）
	if user.OperationPasswordHash != "" && req.OldPassword != "" {
		if err := authsvc.ComparePassword(user.OperationPasswordHash, req.OldPassword); err != nil {
			response.Error(c, http.StatusForbidden, 403, "旧操作密码错误")
			return
		}
	}
	if err := h.svc.SetOperationPassword(ctx, model.ID(userID), req.NewOperationPassword); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "操作密码设置失败")
		return
	}
	response.OK(c, gin.H{"message": "操作密码设置成功"})
}

type verifyOperationPasswordRequest struct {
	OperationPassword string `json:"operation_password" binding:"required"`
}

// VerifyOperationPassword 验证二层操作密码（前端敏感操作前调用）
// POST /api/v1/auth/operation-password/verify
func (h *AuthHandler) VerifyOperationPassword(c *gin.Context) {
	var req verifyOperationPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	if err := h.svc.VerifyOperationPassword(c.Request.Context(), model.ID(userID), req.OperationPassword); err != nil {
		if errors.Is(err, authsvc.ErrOperationPasswordNotSet) {
			response.Error(c, http.StatusForbidden, 403, "操作密码未设置，请先在用户设置中配置")
			return
		}
		if errors.Is(err, authsvc.ErrOperationPasswordMismatch) {
			response.Error(c, http.StatusForbidden, 403, "操作密码错误")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, "验证失败")
		return
	}
	response.OK(c, gin.H{"valid": true})
}

// GetOperationPasswordStatus 查询当前用户是否已设置操作密码
// GET /api/v1/auth/operation-password/status
func (h *AuthHandler) GetOperationPasswordStatus(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	has, err := h.svc.HasOperationPassword(c.Request.Context(), model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"has_operation_password": has})
}
