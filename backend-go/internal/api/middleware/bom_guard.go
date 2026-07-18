package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

const (
	BOMGuardInternalCommitKey = "bomguard_internal_commit"
	BOMGuardSessionIDHeader   = "X-BOM-Guard-Session-ID"
	BOMGuardRequestIDHeader   = "X-BOM-Guard-Request-ID"
)

func bomGuardStrictMode() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("BOM_GUARD_STRICT")))
	return v != "false" && v != "0" && v != "off"
}

func isBOMWriteMethod(method string) bool {
	m := strings.ToUpper(method)
	return m == http.MethodPost || m == http.MethodPut || m == http.MethodDelete || m == http.MethodPatch
}

func isBOMScopePath(path string) bool {
	return strings.Contains(path, "/bom-scope/") && !strings.Contains(path, "/bom-scope/export/")
}

func isBOMGuardPath(path string) bool {
	return strings.Contains(path, "/bom-guard/")
}

// RequireBOMGuardApproval BOM写操作保护中间件
// 严格模式下(BOM_GUARD_STRICT=true,默认false)，所有bom-scope写操作必须:
// 1. 带内部commit标记(由bomguard commit service设置)，或
// 2. 带X-BOM-Guard-Session-ID和X-BOM-Guard-Request-ID头且请求已审批通过
// 非严格模式下仅记录日志不阻断，用于过渡
func RequireBOMGuardApproval(db *gorm.DB) gin.HandlerFunc {
	strict := bomGuardStrictMode()
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method

		if isBOMGuardPath(path) {
			c.Next()
			return
		}

		if !isBOMScopePath(path) {
			c.Next()
			return
		}

		if strings.ToUpper(method) == http.MethodGet {
			c.Next()
			return
		}

		if !isBOMWriteMethod(method) {
			c.Next()
			return
		}

		if v, exists := c.Get(BOMGuardInternalCommitKey); exists && v == true {
			c.Next()
			return
		}

		sessionID := c.GetHeader(BOMGuardSessionIDHeader)
		requestID := c.GetHeader(BOMGuardRequestIDHeader)

		if sessionID != "" && requestID != "" {
			var req model.BOMGuardApprovalRequest
			if err := db.WithContext(c.Request.Context()).
				Where("id = ? AND session_id = ? AND status = ?", requestID, sessionID, model.BOMGuardApprovalApproved).
				First(&req).Error; err == nil {
				c.Next()
				return
			}
		}

		if strict {
			response.ErrorWithData(c, http.StatusForbidden, 403,
				"BOM修改必须通过审批流程: 沙箱编辑 → 二级密码验证 → 多级审核 → 确认提交",
				map[string]string{"error_code": "BOM_GUARD_APPROVAL_REQUIRED"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// MarkBOMGuardInternalCommit 标记请求为bomguard内部commit流程(绕过写保护)
func MarkBOMGuardInternalCommit(c *gin.Context) {
	c.Set(BOMGuardInternalCommitKey, true)
}
