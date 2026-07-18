package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	bomvisual "github.com/manufacturing-base/backend-go/internal/service/bom_visual"
)

// GetProjectRelationshipGraph GET /bom-scope/projects/:projectId/relationship-graph
// 返回项目→批次→产品 三级关系图（用于画布渲染）
func (h *ProductionHandler) GetProjectRelationshipGraph(c *gin.Context) {
	projectID := paramModelIDNamed(c, "projectId")
	if h.vis == nil {
		response.Error(c, http.StatusInternalServerError, 500, "可视化服务未初始化")
		return
	}
	graph, err := h.vis.BuildProjectGraph(c.Request.Context(), projectID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, graph)
}

// GetCanvasGraph GET /bom-scope/canvas-graph/:bomId
// 返回单 BOM 子系统→物料关系图
func (h *ProductionHandler) GetCanvasGraph(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if h.vis == nil {
		response.Error(c, http.StatusInternalServerError, 500, "可视化服务未初始化")
		return
	}
	graph, err := h.vis.BuildBOMGraph(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, graph)
}

// GetExplodedParts GET /bom-scope/exploded-parts/:bomId
// 返回 BOM 拆解图部件数据（用于 three.js 渲染）
func (h *ProductionHandler) GetExplodedParts(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if h.vis == nil {
		response.Error(c, http.StatusInternalServerError, 500, "可视化服务未初始化")
		return
	}
	result, err := h.vis.BuildExplodedParts(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// SetBOMVisualService 注入可视化服务（由 router.go 调用）
func (h *ProductionHandler) SetBOMVisualService(svc *bomvisual.Service) {
	h.vis = svc
}

// 哨兵：用于错误识别
var errVisNotInit = errors.New("可视化服务未初始化")
