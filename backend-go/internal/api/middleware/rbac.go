package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	authsvc "github.com/manufacturing-base/backend-go/internal/service/auth"
)

const ContextPermissionsKey = "permissions"

// ModulePerm maps a route module to permission codes.
type ModulePerm struct {
	Read    string
	Write   string // empty means write uses Read
	Approve string // workflow / approve actions
}

var ModulePermissions = map[string]ModulePerm{
	"purchase":       {Read: "purchase:read", Write: "purchase:write", Approve: "purchase:approve"},
	"production":     {Read: "production:read", Write: "production:write", Approve: "production:approve"},
	"quality":        {Read: "quality:read", Write: "quality:write", Approve: "quality:approve"},
	"warehouse":      {Read: "warehouse:read", Write: "warehouse:write", Approve: "warehouse:approve"},
	"field":          {Read: "field:read", Write: "field:write", Approve: "field:approve"},
	"logistics":      {Read: "logistics:read", Write: "logistics:write", Approve: "logistics:approve"},
	"finance":        {Read: "finance:read", Write: "finance:write", Approve: "finance:approve"},
	"projects":       {Read: "projects:read", Write: "projects:write", Approve: "projects:approve"},
	"templates":      {Read: "template:read", Write: "template:write"},
	"model-library":  {Read: "model-library:read", Write: "model-library:write", Approve: "model-library:approve"},
}

// strictApproveActions require :approve only (write alone is insufficient).
var strictApproveActions = map[string]bool{
	"approve": true,
	"reject":  true,
}

func isAdminRole(roles []string) bool {
	for _, r := range roles {
		switch strings.ToLower(r) {
		case "admin", "super_admin":
			return true
		}
	}
	return false
}

func hasPermission(perms []string, required string) bool {
	for _, p := range perms {
		if p == required || p == "system:admin" {
			return true
		}
		// 粗粒度 :manage 权限兼容细粒度 :read/:write/:approve
		if manage := toManagePerm(required); manage != "" && p == manage {
			return true
		}
	}
	return false
}

func toManagePerm(required string) string {
	if strings.HasSuffix(required, ":read") || strings.HasSuffix(required, ":write") || strings.HasSuffix(required, ":approve") {
		parts := strings.Split(required, ":")
		if len(parts) >= 2 {
			return parts[0] + ":manage"
		}
	}
	return ""
}

func getRoles(c *gin.Context) []string {
	v, ok := c.Get(ContextRolesKey)
	if !ok {
		return nil
	}
	roles, _ := v.([]string)
	return roles
}

// RequirePermission checks the user holds at least one of the given permission codes.
func RequirePermission(authSvc *authsvc.Service, codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isAdminRole(getRoles(c)) {
			c.Next()
			return
		}
		userID, ok := GetUserID(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, 401, "未认证")
			c.Abort()
			return
		}
		perms, err := authSvc.LoadPermissionsForUser(c.Request.Context(), model.ID(userID))
		if err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "权限加载失败")
			c.Abort()
			return
		}
		c.Set(ContextPermissionsKey, perms)
		for _, code := range codes {
			if hasPermission(perms, code) {
				c.Next()
				return
			}
		}
		response.Error(c, http.StatusForbidden, 403, "权限不足")
		c.Abort()
	}
}

// RequireModule enforces read/write permission based on HTTP method.
func RequireModule(authSvc *authsvc.Service, module string) gin.HandlerFunc {
	mp, ok := ModulePermissions[module]
	if !ok {
		return func(c *gin.Context) {
			response.Error(c, http.StatusForbidden, 403, "模块权限未配置")
			c.Abort()
		}
	}
	return func(c *gin.Context) {
		if isAdminRole(getRoles(c)) {
			c.Next()
			return
		}
		required := mp.Read
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if mp.Write != "" {
				required = mp.Write
			}
		}
		userID, ok := GetUserID(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, 401, "未认证")
			c.Abort()
			return
		}
		perms, err := authSvc.LoadPermissionsForUser(c.Request.Context(), model.ID(userID))
		if err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "权限加载失败")
			c.Abort()
			return
		}
		c.Set(ContextPermissionsKey, perms)
		if !hasPermission(perms, required) {
			response.Error(c, http.StatusForbidden, 403, "权限不足")
			c.Abort()
			return
		}
		c.Next()
	}
}

func moduleWritePerm(mp ModulePerm) string {
	if mp.Write != "" {
		return mp.Write
	}
	return mp.Read
}

func checkWorkflowPermission(perms []string, mp ModulePerm, action string) bool {
	action = strings.ToLower(action)
	if mp.Approve == "" {
		writePerm := moduleWritePerm(mp)
		return hasPermission(perms, writePerm)
	}
	if strictApproveActions[action] {
		return hasPermission(perms, mp.Approve)
	}
	writePerm := moduleWritePerm(mp)
	return hasPermission(perms, mp.Approve) || hasPermission(perms, writePerm)
}

// RequireWorkflowAction enforces approve vs write for POST /:action routes.
func RequireWorkflowAction(authSvc *authsvc.Service, module string, actionParam string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isAdminRole(getRoles(c)) {
			c.Next()
			return
		}
		mp, ok := ModulePermissions[module]
		if !ok {
			c.Next()
			return
		}
		userID, ok := GetUserID(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, 401, "未认证")
			c.Abort()
			return
		}
		perms, err := authSvc.LoadPermissionsForUser(c.Request.Context(), model.ID(userID))
		if err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "权限加载失败")
			c.Abort()
			return
		}
		c.Set(ContextPermissionsKey, perms)
		action := c.Param(actionParam)
		if !checkWorkflowPermission(perms, mp, action) {
			response.Error(c, http.StatusForbidden, 403, "权限不足")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireApproveOrWrite allows workflow confirm/submit when user has approve or write.
func RequireApproveOrWrite(authSvc *authsvc.Service, module string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isAdminRole(getRoles(c)) {
			c.Next()
			return
		}
		mp, ok := ModulePermissions[module]
		if !ok {
			c.Next()
			return
		}
		userID, ok := GetUserID(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, 401, "未认证")
			c.Abort()
			return
		}
		perms, err := authSvc.LoadPermissionsForUser(c.Request.Context(), model.ID(userID))
		if err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "权限加载失败")
			c.Abort()
			return
		}
		c.Set(ContextPermissionsKey, perms)
		writePerm := moduleWritePerm(mp)
		if mp.Approve != "" && (hasPermission(perms, mp.Approve) || hasPermission(perms, writePerm)) {
			c.Next()
			return
		}
		if mp.Approve == "" && hasPermission(perms, writePerm) {
			c.Next()
			return
		}
		response.Error(c, http.StatusForbidden, 403, "权限不足")
		c.Abort()
	}
}

// GetPermissions returns cached permissions set by RequirePermission/RequireModule.
func GetPermissions(c *gin.Context) []string {
	v, ok := c.Get(ContextPermissionsKey)
	if !ok {
		return nil
	}
	perms, _ := v.([]string)
	return perms
}

// GetUserIDOrZero returns user ID or zero UUID.
func GetUserIDOrZero(c *gin.Context) string {
	id, ok := GetUserID(c)
	if !ok {
		return ""
	}
	return id
}
