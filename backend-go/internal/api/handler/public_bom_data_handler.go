package handler

import (
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/bomdict"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	purchsvc "github.com/manufacturing-base/backend-go/internal/service/purchase"
)

// PublicBOMDataHandler 提供 BOM Studio iframe 无 Token 读取的基础数据。
// 仅返回非敏感信息，不暴露成本、供应商、库存等字段。
type PublicBOMDataHandler struct {
	prodSvc  *prodsvc.Service
	purchSvc *purchsvc.Service
}

// NewPublicBOMDataHandler 创建公共 BOM 数据 handler
func NewPublicBOMDataHandler(prodSvc *prodsvc.Service, purchSvc *purchsvc.Service) *PublicBOMDataHandler {
	return &PublicBOMDataHandler{
		prodSvc:  prodSvc,
		purchSvc: purchSvc,
	}
}

// PublicMaterial 公共物料视图（去除敏感字段）
type PublicMaterial struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Spec          string `json:"spec"`
	Unit          string `json:"unit"`
	Category      string `json:"category"`
	MaterialType  string `json:"material_type"`
	MakeOrBuy     string `json:"make_or_buy"`
	DrawingNo     string `json:"drawing_no"`
	MaterialVersion string `json:"material_version"`
	IsVirtual     bool   `json:"is_virtual"`
	IsAuxiliary   bool   `json:"is_auxiliary"`
	IsKeyMaterial bool   `json:"is_key_material"`
	Icon          string `json:"icon,omitempty"`
	Color         string `json:"color,omitempty"`
	CustomFields  string `json:"custom_fields,omitempty"`
	Model3D       string `json:"model_3d,omitempty"`
}

func toPublicMaterial(m model.Material) PublicMaterial {
	return PublicMaterial{
		ID:              m.ID.String(),
		Code:            m.Code,
		Name:            m.Name,
		Spec:            m.Spec,
		Unit:            m.Unit,
		Category:        m.Category,
		MaterialType:    m.MaterialType,
		MakeOrBuy:       m.MakeOrBuy,
		DrawingNo:       m.DrawingNo,
		MaterialVersion: m.MaterialVersion,
		IsVirtual:       m.IsVirtual,
		IsAuxiliary:     m.IsAuxiliary,
		IsKeyMaterial:   m.IsKeyMaterial,
		Icon:            m.Icon,
		Color:           m.Color,
		CustomFields:    m.CustomFields,
		Model3D:         m.Model3D,
	}
}

// isAllowedOrigin 简单的来源校验：同域或环境变量 PUBLIC_BOM_DATA_ORIGINS 中配置的域名
func isAllowedOrigin(c *gin.Context) bool {
	origin := c.Request.Header.Get("Origin")
	referer := c.Request.Header.Get("Referer")
	if origin == "" && referer == "" {
		return true
	}
	allowed := []string{}
	if env := os.Getenv("PUBLIC_BOM_DATA_ORIGINS"); env != "" {
		allowed = strings.Split(env, ",")
	}
	check := func(u string) bool {
		if u == "" {
			return true
		}
		parsed, err := url.Parse(u)
		if err != nil {
			return false
		}
		host := parsed.Host
		if host == "" {
			return true
		}
		// 同域放行
		if host == c.Request.Host {
			return true
		}
		for _, a := range allowed {
			if strings.TrimSpace(a) == host {
				return true
			}
		}
		return false
	}
	return check(origin) && check(referer)
}

// ListMaterials GET /api/v1/public/bom-data/materials
func (h *PublicBOMDataHandler) ListMaterials(c *gin.Context) {
	if !isAllowedOrigin(c) {
		response.Error(c, http.StatusForbidden, 403, "来源不合法")
		return
	}
	q := purchsvc.PageQuery{
		Page:     1,
		PageSize: 50,
	}
	if p, _ := strconv.Atoi(c.DefaultQuery("page", "1")); p > 0 {
		q.Page = p
	}
	if ps, _ := strconv.Atoi(c.DefaultQuery("page_size", "50")); ps > 0 && ps <= 200 {
		q.PageSize = ps
	}
	q.Search = c.Query("search")
	if q.Search == "" {
		q.Search = c.Query("keyword")
	}
	q.Category = c.Query("category")

	result, err := h.purchSvc.ListMaterials(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	items := make([]PublicMaterial, 0, len(result.Items))
	for _, m := range result.Items {
		items = append(items, toPublicMaterial(m))
	}
	response.OK(c, gin.H{
		"items":     items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
		"has_more":  int64(result.Page*result.PageSize) < result.Total,
	})
}

// GetBOMTree GET /api/v1/public/bom-data/boms/:id/tree
func (h *PublicBOMDataHandler) GetBOMTree(c *gin.Context) {
	if !isAllowedOrigin(c) {
		response.Error(c, http.StatusForbidden, 403, "来源不合法")
		return
	}
	bomID := paramModelID(c)
	tree, err := h.prodSvc.GetBOMTree(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, tree)
}

// ListSubsystems GET /api/v1/public/bom-data/subsystems
func (h *PublicBOMDataHandler) ListSubsystems(c *gin.Context) {
	if !isAllowedOrigin(c) {
		response.Error(c, http.StatusForbidden, 403, "来源不合法")
		return
	}
	var bomID *string
	if v := c.Query("bom_id"); v != "" {
		bomID = &v
	}
	subs, err := getMetadataSvc().ListSubsystems(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, subs)
}

// ListProcessRoutes GET /api/v1/public/bom-data/process-routes
func (h *PublicBOMDataHandler) ListProcessRoutes(c *gin.Context) {
	if !isAllowedOrigin(c) {
		response.Error(c, http.StatusForbidden, 403, "来源不合法")
		return
	}
	routes, err := getMetadataSvc().ListProcessRoutes(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, routes)
}

// GetDict GET /api/v1/public/bom-data/dict/:type
func (h *PublicBOMDataHandler) GetDict(c *gin.Context) {
	if !isAllowedOrigin(c) {
		response.Error(c, http.StatusForbidden, 403, "来源不合法")
		return
	}
	dictType := c.Param("type")
	var items interface{}
	switch dictType {
	case "status":
		items = bomdict.BOMStatusLabels()
	case "scope":
		items = bomdict.BOMScopeLabels()
	case "bom-type":
		items = bomdict.BOMTypeLabels()
	case "material-type":
		items = bomdict.MaterialTypeLabels()
	case "make-or-buy":
		items = bomdict.MakeOrBuyLabels()
	case "op-type":
		items = bomdict.OpTypeLabels()
	case "item-type":
		items = bomdict.ItemTypeLabels()
	case "change-type":
		items = bomdict.ChangeTypeLabels()
	case "change-action":
		items = bomdict.ChangeActionLabels()
	case "industry-type":
		items = bomdict.IndustryTypeLabels()
	case "bom-level":
		items = bomdict.BOMLevelLabels()
	default:
		response.Error(c, http.StatusBadRequest, 400, "未知字典类型")
		return
	}
	response.OK(c, items)
}
