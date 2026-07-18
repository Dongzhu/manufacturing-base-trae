package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	authsvc "github.com/manufacturing-base/backend-go/internal/service/auth"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// operationPasswordEnabled 控制二层密码中间件是否生效。
// 环境变量 OPERATION_PASSWORD_ENABLED=false 可临时关闭（回退用），默认启用。
func operationPasswordEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("OPERATION_PASSWORD_ENABLED")))
	return v != "false" && v != "0" && v != "off"
}

// RequireOperationPassword 验证二层防篡改操作密码（双层校验）。
// 第一层（用户级）：X-Operation-Password 头 → bcrypt 校验 User.OperationPasswordHash
// 第二层（作用域级）：X-Scope-Password 头 → 从路径推断 scope/refID → 校验 bom_scope_passwords
// 兼容：若作用域未设置密码，跳过第二层；若路径无法推断 scope，跳过第二层（由 service 层校验）
func RequireOperationPassword(authSvc *authsvc.Service, db *gorm.DB) gin.HandlerFunc {
	enabled := operationPasswordEnabled()
	return func(c *gin.Context) {
		if !enabled {
			c.Next()
			return
		}
		// 第一层：用户级操作密码
		password := c.GetHeader("X-Operation-Password")
		if password == "" {
			response.Error(c, http.StatusForbidden, 403, "敏感操作需要操作密码，请在弹窗中输入")
			c.Abort()
			return
		}
		userID, ok := GetUserID(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, 401, "未认证")
			c.Abort()
			return
		}
		if err := authSvc.VerifyOperationPassword(c.Request.Context(), model.ID(userID), password); err != nil {
			msg := "操作密码错误"
			if err == authsvc.ErrOperationPasswordNotSet {
				msg = "操作密码未设置，请先在用户设置中配置操作密码"
			}
			response.Error(c, http.StatusForbidden, 403, msg)
			c.Abort()
			return
		}

		// 第二层：作用域级操作密码（可选，若设置则必须校验）
		scopePassword := c.GetHeader("X-Scope-Password")
		if scopePassword != "" && db != nil {
			scope, refID := inferScopeFromPath(c)
			if scope != "" && refID != "" {
				var pwd model.BOMScopePassword
				err := db.WithContext(c.Request.Context()).
					Where("scope = ? AND scope_ref_id = ? AND is_active = 1", scope, refID).
					First(&pwd).Error
				if err == nil {
					// 作用域密码已设置，必须校验
					if bcrypt.CompareHashAndPassword([]byte(pwd.PasswordHash), []byte(scopePassword)) != nil {
						response.Error(c, http.StatusForbidden, 403, "作用域操作密码错误")
						c.Abort()
						return
					}
				}
				// 作用域未设置密码（ErrRecordNotFound），跳过（向后兼容）
			}
			// 路径无法推断 scope（如 sandbox 路由），由 service 层校验
		}

		// 将 scope password 传递给 handler（service 层使用）
		if scopePassword != "" {
			c.Set("scope_password", scopePassword)
		}
		c.Next()
	}
}

// GetScopePassword 从 gin.Context 读取作用域密码（handler 使用）
func GetScopePassword(c *gin.Context) string {
	if v, ok := c.Get("scope_password"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// inferScopeFromPath 从路由路径推断 BOM 作用域和实体ID
// /bom-scope/project/:projectId → scope=project, refID=projectId
// /bom-scope/batch/:batchId → scope=batch, refID=batchId
// /bom-scope/product/:productId → scope=product, refID=productId
func inferScopeFromPath(c *gin.Context) (scope, refID string) {
	if v, ok := c.Params.Get("projectId"); ok && v != "" {
		return "project", v
	}
	if v, ok := c.Params.Get("batchId"); ok && v != "" {
		return "batch", v
	}
	if v, ok := c.Params.Get("productId"); ok && v != "" {
		return "product", v
	}
	return "", ""
}
