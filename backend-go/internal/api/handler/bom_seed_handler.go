package handler

import (
	"errors"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	bomvisual "github.com/manufacturing-base/backend-go/internal/service/bom_visual"
)

// SeedDemoData POST /bom-scope/seed-demo-data
// 一键导入示例 BOM 数据。仅在 ENABLE_DEBUG_ROUTES=1 且 admin 角色可调用；主库 BOM 表非空时返回 409。
// 生产环境此接口返回 403 Forbidden。
func (h *ProductionHandler) SeedDemoData(c *gin.Context) {
	if os.Getenv("ENABLE_DEBUG_ROUTES") != "1" {
		response.Error(c, http.StatusForbidden, 403, "示例数据导入功能仅在开发调试模式下可用")
		return
	}
	if h.vis == nil {
		response.Error(c, http.StatusInternalServerError, 500, "可视化服务未初始化")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	res, err := h.vis.SeedDemoData(c.Request.Context(), model.ID(userID))
	if err != nil {
		if errors.Is(err, bomvisual.ErrMainDBNotEmpty) {
			response.Error(c, http.StatusConflict, 409, "主库已有 BOM 数据，禁止导入示例数据")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, res)
}
