package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/guard"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	bomvisual "github.com/manufacturing-base/backend-go/internal/service/bom_visual"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	"gorm.io/gorm"
)

type ProductionHandler struct {
	svc *prodsvc.Service
	vis *bomvisual.Service
	db  *gorm.DB
}

func NewProductionHandler(svc *prodsvc.Service) *ProductionHandler {
	return &ProductionHandler{svc: svc}
}

// SetDB 注入 gorm.DB 以支持报工记录等需要直接数据库访问的端点
func (h *ProductionHandler) SetDB(db *gorm.DB) {
	h.db = db
}

func pageFromCtx(c *gin.Context) query.Page {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	// 兼容多种传参：search / keyword / q
	search := c.Query("search")
	keyword := c.Query("keyword")
	if search == "" {
		search = c.Query("q")
	}
	if search == "" {
		search = keyword
	}
	if keyword == "" {
		keyword = search
	}
	exact := c.Query("exact") == "1" || c.Query("exact") == "true" || c.Query("match") == "exact"
	return query.Page{
		Page:          page,
		PageSize:      pageSize,
		Search:        search,
		Keyword:       keyword,
		Status:        c.Query("status"),
		Type:          c.Query("type"),
		Direction:     c.Query("direction"),
		ProjectID:     c.Query("project_id"),
		ProjectCode:   c.Query("project_code"),
		BatchID:       c.Query("batch_id"),
		CorrelationID: c.Query("correlation_id"),
		Exact:         exact,
		SearchField:   c.Query("search_field"),
	}
}

func (h *ProductionHandler) ListProducts(c *gin.Context) {
	result, err := h.svc.ListProducts(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ProductionHandler) GetProduct(c *gin.Context) {
	id := paramModelID(c)
	p, err := h.svc.GetProduct(c.Request.Context(), id)
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProductionHandler) CreateProduct(c *gin.Context) {
	var p model.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CreateProduct(c.Request.Context(), &p); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, p)
}

func (h *ProductionHandler) UpdateProduct(c *gin.Context) {
	id := paramModelID(c)
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	delete(updates, "id")
	p, err := h.svc.UpdateProduct(c.Request.Context(), id, updates)
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProductionHandler) DeleteProduct(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteProduct(c.Request.Context(), id); err != nil {
		if errors.Is(err, prodsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *ProductionHandler) ListBOMs(c *gin.Context) {
	id := paramModelID(c)
	scope := query.ScopeFromQuery(c.Query("project_id"), c.Query("batch_id"), c.Query("correlation_id"))
	boms, err := h.svc.ListBOMs(c.Request.Context(), id, scope)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, boms)
}

func (h *ProductionHandler) ListAllBOMs(c *gin.Context) {
	result, err := h.svc.ListAllBOMs(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ProductionHandler) ListOrders(c *gin.Context) {
	result, err := h.svc.ListOrders(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ProductionHandler) GetOrder(c *gin.Context) {
	id := paramModelID(c)
	order, err := h.svc.GetOrder(c.Request.Context(), id)
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, order)
}

type createProductionOrderReq struct {
	ProductID  model.ID  `json:"product_id" binding:"required"`
	BOMID      *model.ID `json:"bom_id"`
	ProjectID  *model.ID `json:"project_id"`
	BatchID    *model.ID `json:"batch_id"`
	PlannedQty int       `json:"planned_qty" binding:"required,min=1"`
	Remark     string    `json:"remark"`
}

func (h *ProductionHandler) CreateOrder(c *gin.Context) {
	var req createProductionOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	order, err := h.svc.CreateOrder(c.Request.Context(), prodsvc.CreateOrderInput{
		ProductID:  req.ProductID,
		BOMID:      req.BOMID,
		ProjectID:  req.ProjectID,
		BatchID:    req.BatchID,
		PlannedQty: req.PlannedQty,
		Remark:     req.Remark,
		UserID:     model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, order)
}

func (h *ProductionHandler) UpdateOrder(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		Remark     string `json:"remark"`
		PlannedQty *int   `json:"planned_qty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	order, err := h.svc.UpdateOrder(c.Request.Context(), id, prodsvc.UpdateOrderInput{
		Remark: req.Remark, PlannedQty: req.PlannedQty,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, order)
}

func (h *ProductionHandler) DeleteOrder(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteOrder(c.Request.Context(), id); err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *ProductionHandler) OrderAction(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	order, err := h.svc.Transition(c.Request.Context(), id, c.Param("action"), model.ID(userID))
	if err != nil {
		if errors.Is(err, prodsvc.ErrInvalidTransition) || errors.Is(err, guard.ErrIQCBlocked) || errors.Is(err, guard.ErrIQCPending) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		writeProdErr(c, err)
		return
	}
	response.OK(c, order)
}

type workReportReq struct {
	OperationSeq int    `json:"operation_seq"`
	Qty          int    `json:"qty" binding:"required,min=1"`
	Remark       string `json:"remark"`
}

func (h *ProductionHandler) ReportWork(c *gin.Context) {
	id := paramModelID(c)
	var req workReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	report, err := h.svc.ReportWork(c.Request.Context(), prodsvc.WorkReportInput{
		OrderID:      id,
		OperationSeq: req.OperationSeq,
		Qty:          req.Qty,
		Remark:       req.Remark,
		UserID:       model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, report)
}

func (h *ProductionHandler) GetBOM(c *gin.Context) {
	id := paramModelID(c)
	bom, err := h.svc.GetBOM(c.Request.Context(), id)
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, bom)
}

type bomItemReq struct {
	MaterialID   model.ID `json:"material_id" binding:"required"`
	Quantity     float64  `json:"quantity" binding:"required"`
	Unit         string   `json:"unit"`
	Level        int      `json:"level"`
	PositionNo   string   `json:"position_no"`
	IsKeyPart    bool     `json:"is_key_part"`
	ProcessStage string   `json:"process_stage"`
	SubProcess   string   `json:"sub_process"`
	SubsystemID  *string  `json:"subsystem_id"`
	ScrapRate    float64  `json:"scrap_rate"`
	LaborMinutes float64  `json:"labor_minutes"`
	SortOrder    int      `json:"sort_order"`
	ParentItemID *string  `json:"parent_item_id"`
	// v4.2 BOM Studio 深化字段
	UnitPrice             float64                `json:"unit_price"`
	MakeOrBuy             string                 `json:"make_or_buy"`
	MaterialType          string                 `json:"material_type"`
	Remark                string                 `json:"remark"`
	CustomFields          map[string]interface{} `json:"custom_fields"`
	Model3D               map[string]interface{} `json:"model_3d"`
	Spec                  string                 `json:"spec"`
	ItemType              string                 `json:"item_type"`
	ItemNo                string                 `json:"item_no"`
	DrawingNo             string                 `json:"drawing_no"`
	MaterialVersion       string                 `json:"material_version"`
	IsVirtual             bool                   `json:"is_virtual"`
	IsAuxiliary           bool                   `json:"is_auxiliary"`
	IsCritical            bool                   `json:"is_critical"`
	LeadTimeDays          int                    `json:"lead_time_days"`
	Workstation           string                 `json:"workstation"`
	OperationSeq          int                    `json:"operation_seq"`
	SetupMinutes          float64                `json:"setup_minutes"`
	RunMinutes            float64                `json:"run_minutes"`
	ToolingCode           string                 `json:"tooling_code"`
	ConstructionScrapRate float64                `json:"construction_scrap_rate"`
	UnitPriceQuoted       float64                `json:"unit_price_quoted"`
	SupplierID            *string                `json:"supplier_id"`
	InstallationPoint     string                 `json:"installation_point"`
	PointCode             string                 `json:"point_code"`
	CableLength           float64                `json:"cable_length"`
	CableSpec             string                 `json:"cable_spec"`
}

type bomSubsystemReq struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
	Remark    string `json:"remark"`
}

type upsertBOMReq struct {
	ProductID     model.ID         `json:"product_id" binding:"required"`
	Version       string           `json:"version"`
	Remark        string           `json:"remark"`
	IsActive      bool             `json:"is_active"`
	ProjectID     *model.ID        `json:"project_id"`
	BatchID       *model.ID        `json:"batch_id"`
	CorrelationID *model.ID        `json:"correlation_id"`
	Items         []bomItemReq     `json:"items" binding:"required"`
	Subsystems    []bomSubsystemReq `json:"subsystems"`
}

func (h *ProductionHandler) CreateBOM(c *gin.Context) {
	var req upsertBOMReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	items := toBOMItemInputs(req.Items)
	subsystems := make([]prodsvc.BOMSubsystemInput, len(req.Subsystems))
	for i, s := range req.Subsystems {
		subsystems[i] = prodsvc.BOMSubsystemInput{Code: s.Code, Name: s.Name, SortOrder: s.SortOrder, Remark: s.Remark}
	}
	bom, err := h.svc.CreateBOM(c.Request.Context(), prodsvc.CreateBOMInput{
		ProductID: req.ProductID, Version: req.Version, Remark: req.Remark, IsActive: req.IsActive,
		ProjectID: req.ProjectID, BatchID: req.BatchID, CorrelationID: req.CorrelationID,
		Items: items, Subsystems: subsystems,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, bom)
}

func (h *ProductionHandler) UpdateBOM(c *gin.Context) {
	id := paramModelID(c)
	var req upsertBOMReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	items := toBOMItemInputs(req.Items)
	subsystems := make([]prodsvc.BOMSubsystemInput, len(req.Subsystems))
	for i, s := range req.Subsystems {
		subsystems[i] = prodsvc.BOMSubsystemInput{Code: s.Code, Name: s.Name, SortOrder: s.SortOrder, Remark: s.Remark}
	}
	bom, err := h.svc.UpdateBOM(c.Request.Context(), id, prodsvc.CreateBOMInput{
		ProductID: req.ProductID, Version: req.Version, Remark: req.Remark, IsActive: req.IsActive,
		ProjectID: req.ProjectID, BatchID: req.BatchID, CorrelationID: req.CorrelationID,
		Items: items, Subsystems: subsystems,
	})
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, bom)
}

// toBOMItemInputs 将请求结构体转换为服务层输入（v4.2 BOM Studio 全字段映射）
func toBOMItemInputs(reqs []bomItemReq) []prodsvc.BOMItemInput {
	items := make([]prodsvc.BOMItemInput, len(reqs))
	for i, it := range reqs {
		var subID, parentID, supplierID *model.ID
		if it.SubsystemID != nil && *it.SubsystemID != "" {
			sid := model.ID(*it.SubsystemID)
			subID = &sid
		}
		if it.ParentItemID != nil && *it.ParentItemID != "" {
			pid := model.ID(*it.ParentItemID)
			parentID = &pid
		}
		if it.SupplierID != nil && *it.SupplierID != "" {
			supid := model.ID(*it.SupplierID)
			supplierID = &supid
		}
		customJSON, _ := json.Marshal(it.CustomFields)
		model3dJSON, _ := json.Marshal(it.Model3D)
		// MySQL JSON 字段不接受空字符串 ""，把空对象 {} 序列化为 null（合法 JSON）
		customStr := string(customJSON)
		if customStr == "" || customStr == "{}" {
			customStr = "null"
		}
		model3dStr := string(model3dJSON)
		if model3dStr == "" || model3dStr == "{}" {
			model3dStr = "null"
		}
		items[i] = prodsvc.BOMItemInput{
			MaterialID: it.MaterialID, Quantity: it.Quantity, Unit: it.Unit,
			Level: it.Level, PositionNo: it.PositionNo, IsKeyPart: it.IsKeyPart,
			ProcessStage: it.ProcessStage, SubProcess: it.SubProcess,
			SubsystemID: subID, ParentItemID: parentID,
			ScrapRate: it.ScrapRate, LaborMinutes: it.LaborMinutes,
			SortOrder: it.SortOrder,
			// v4.2 深化字段
			UnitPrice: it.UnitPrice, MakeOrBuy: it.MakeOrBuy, MaterialType: it.MaterialType,
			Remark: it.Remark, CustomFields: customStr, Model3D: model3dStr,
			Spec: it.Spec, ItemType: it.ItemType, ItemNo: it.ItemNo,
			DrawingNo: it.DrawingNo, MaterialVersion: it.MaterialVersion,
			IsVirtual: it.IsVirtual, IsAuxiliary: it.IsAuxiliary, IsCritical: it.IsCritical,
			LeadTimeDays: it.LeadTimeDays,
			Workstation: it.Workstation, OperationSeq: it.OperationSeq,
			SetupMinutes: it.SetupMinutes, RunMinutes: it.RunMinutes, ToolingCode: it.ToolingCode,
			ConstructionScrapRate: it.ConstructionScrapRate,
			UnitPriceQuoted:       it.UnitPriceQuoted,
			SupplierID:            supplierID,
			InstallationPoint:     it.InstallationPoint,
			PointCode:             it.PointCode,
			CableLength:           it.CableLength,
			CableSpec:             it.CableSpec,
		}
	}
	return items
}

func (h *ProductionHandler) ActivateBOM(c *gin.Context) {
	id := paramModelID(c)
	bom, err := h.svc.ActivateBOM(c.Request.Context(), id)
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, bom)
}

func (h *ProductionHandler) DeleteBOM(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteBOM(c.Request.Context(), id); err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *ProductionHandler) ReviseOrder(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	order, err := h.svc.ReviseOrder(c.Request.Context(), id, body.Reason)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, order)
}

// GetBOMTree 获取四级 BOM 树
func (h *ProductionHandler) GetBOMTree(c *gin.Context) {
	id := c.Param("id")
	tree, err := h.svc.GetBOMTree(c.Request.Context(), model.ID(id))
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, tree)
}

// DiffBOM 对比两个 BOM 版本
func (h *ProductionHandler) DiffBOM(c *gin.Context) {
	fromID := c.Param("id")
	toID := c.Query("to")
	if toID == "" {
		c.JSON(400, gin.H{"error": "to 参数必填"})
		return
	}
	diff, err := h.svc.DiffBOM(c.Request.Context(), model.ID(fromID), model.ID(toID))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, diff)
}

// CopyBOM 复制 BOM
func (h *ProductionHandler) CopyBOM(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Version string `json:"version" binding:"required"`
		UserID  string `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	bom, err := h.svc.CopyBOM(c.Request.Context(), model.ID(id), req.Version, model.ID(req.UserID))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, bom)
}

// SnapshotBOM 生成版本快照
func (h *ProductionHandler) SnapshotBOM(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Note   string `json:"note"`
		UserID string `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.SnapshotBOM(c.Request.Context(), model.ID(id), req.Note, model.ID(req.UserID)); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "快照已生成"})
}

// GetBOMTotalQty 计算物料总需求
func (h *ProductionHandler) GetBOMTotalQty(c *gin.Context) {
	id := c.Param("id")
	plannedQty := 1
	if v := c.Query("planned_qty"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			plannedQty = n
		}
	}
	demands, err := h.svc.CalculateTotalQty(c.Request.Context(), model.ID(id), plannedQty)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, demands)
}

func writeProdErr(c *gin.Context, err error) {
	if errors.Is(err, prodsvc.ErrNotFound) {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	if errors.Is(err, guard.ErrIQCBlocked) || errors.Is(err, guard.ErrIQCPending) {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}

// =============================================================================
// v4.3 BOM 元数据独立 API：子系统 / 工序
// =============================================================================

var globalMetadataSvc *prodsvc.MetadataService

// SetProductionMetadataService 注入元数据服务（由 router.go 调用）
func SetProductionMetadataService(svc *prodsvc.MetadataService) {
	globalMetadataSvc = svc
}

func getMetadataSvc() *prodsvc.MetadataService {
	if globalMetadataSvc == nil {
		panic("production metadata service not initialized; call SetProductionMetadataService in router.go")
	}
	return globalMetadataSvc
}

// --- Subsystem ---

// ListSubsystems GET /production/subsystems?bom_id=xxx
func ListSubsystems(c *gin.Context) {
	var bomID *string
	if v := c.Query("bom_id"); v != "" {
		bomID = &v
	}
	subs, err := getMetadataSvc().ListSubsystems(c.Request.Context(), bomID)
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, subs)
}

// GetSubsystem GET /production/subsystems/:id
func GetSubsystem(c *gin.Context) {
	sub, err := getMetadataSvc().GetSubsystem(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, sub)
}

type subsystemCreateReq struct {
	BOMID     *string `json:"bom_id"`
	Code      string  `json:"code" binding:"required"`
	Name      string  `json:"name" binding:"required"`
	SortOrder int     `json:"sort_order"`
	Remark    string  `json:"remark"`
}

// CreateSubsystem POST /production/subsystems
func CreateSubsystem(c *gin.Context) {
	var req subsystemCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	sub, err := getMetadataSvc().CreateSubsystem(c.Request.Context(), prodsvc.SubsystemCreateInput{
		BOMID:     req.BOMID,
		Code:      req.Code,
		Name:      req.Name,
		SortOrder: req.SortOrder,
		Remark:    req.Remark,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			response.Error(c, http.StatusConflict, 409, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, sub)
}

type subsystemUpdateReq struct {
	Code      *string `json:"code"`
	Name      *string `json:"name"`
	SortOrder *int    `json:"sort_order"`
	Remark    *string `json:"remark"`
}

// UpdateSubsystem PUT /production/subsystems/:id
func UpdateSubsystem(c *gin.Context) {
	var req subsystemUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	sub, err := getMetadataSvc().UpdateSubsystem(c.Request.Context(), c.Param("id"), prodsvc.SubsystemUpdateInput{
		Code:      req.Code,
		Name:      req.Name,
		SortOrder: req.SortOrder,
		Remark:    req.Remark,
	})
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, sub)
}

// DeleteSubsystem DELETE /production/subsystems/:id
func DeleteSubsystem(c *gin.Context) {
	err := getMetadataSvc().DeleteSubsystem(c.Request.Context(), c.Param("id"))
	if err != nil {
		if strings.Contains(err.Error(), "referenced by") {
			response.Error(c, http.StatusConflict, 409, err.Error())
			return
		}
		writeProdErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// --- ProcessRoute ---

// ListProcessRoutes GET /production/process-routes?tree=1
func ListProcessRoutes(c *gin.Context) {
	if c.Query("tree") == "1" {
		tree, err := getMetadataSvc().ListProcessRoutesTree(c.Request.Context())
		if err != nil {
			writeProdErr(c, err)
			return
		}
		response.OK(c, tree)
		return
	}
	routes, err := getMetadataSvc().ListProcessRoutes(c.Request.Context())
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, routes)
}

// GetProcessRoute GET /production/process-routes/:id
func GetProcessRoute(c *gin.Context) {
	pr, err := getMetadataSvc().GetProcessRoute(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, pr)
}

type processRouteReq struct {
	Code         string  `json:"code" binding:"required"`
	Name         string  `json:"name" binding:"required"`
	ParentCode   string  `json:"parent_code"`
	SortOrder    int     `json:"sort_order"`
	Workstation  string  `json:"workstation"`
	SetupMinutes float64 `json:"setup_minutes"`
	RunMinutes   float64 `json:"run_minutes"`
	Description  string  `json:"description"`
}

// CreateProcessRoute POST /production/process-routes
func CreateProcessRoute(c *gin.Context) {
	var req processRouteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	pr, err := getMetadataSvc().CreateProcessRoute(c.Request.Context(), prodsvc.ProcessRouteInput{
		Code:         req.Code,
		Name:         req.Name,
		ParentCode:   req.ParentCode,
		SortOrder:    req.SortOrder,
		Workstation:  req.Workstation,
		SetupMinutes: req.SetupMinutes,
		RunMinutes:   req.RunMinutes,
		Description:  req.Description,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			response.Error(c, http.StatusConflict, 409, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, pr)
}

// UpdateProcessRoute PUT /production/process-routes/:id
func UpdateProcessRoute(c *gin.Context) {
	var req processRouteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	pr, err := getMetadataSvc().UpdateProcessRoute(c.Request.Context(), c.Param("id"), prodsvc.ProcessRouteInput{
		Code:         req.Code,
		Name:         req.Name,
		ParentCode:   req.ParentCode,
		SortOrder:    req.SortOrder,
		Workstation:  req.Workstation,
		SetupMinutes: req.SetupMinutes,
		RunMinutes:   req.RunMinutes,
		Description:  req.Description,
	})
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, pr)
}

// DeleteProcessRoute DELETE /production/process-routes/:id
func DeleteProcessRoute(c *gin.Context) {
	err := getMetadataSvc().DeleteProcessRoute(c.Request.Context(), c.Param("id"))
	if err != nil {
		if strings.Contains(err.Error(), "child process") {
			response.Error(c, http.StatusConflict, 409, err.Error())
			return
		}
		writeProdErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// =============================================================================
// v4.4 BOM 工时统计 API
// =============================================================================

var globalWorkHoursSvc *prodsvc.WorkHoursService

// SetProductionWorkHoursService 注入工时统计服务（由 router.go 调用）
func SetProductionWorkHoursService(svc *prodsvc.WorkHoursService) {
	globalWorkHoursSvc = svc
}

func getWorkHoursSvc() *prodsvc.WorkHoursService {
	if globalWorkHoursSvc == nil {
		panic("production work hours service not initialized; call SetProductionWorkHoursService in router.go")
	}
	return globalWorkHoursSvc
}

// GetBOMWorkHours GET /production/boms/:id/work-hours
// 返回指定 BOM 的工时统计：明细 + 顶级分组 + 工位分组
func GetBOMWorkHours(c *gin.Context) {
	bomID := c.Param("id")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "bom id is required")
		return
	}
	summary, err := getWorkHoursSvc().GetBOMWorkHours(c.Request.Context(), bomID)
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, summary)
}

// =============================================================================
// v8.x 报工记录 REST API
// =============================================================================

// ListWorkReports GET /production/work-reports
func (h *ProductionHandler) ListWorkReports(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}

	var (
		reports []model.WorkReport
		total   int64
	)
	db := h.db
	if db == nil {
		response.Error(c, http.StatusInternalServerError, 500, "production handler db not initialized")
		return
	}
	q := db.WithContext(c.Request.Context()).Model(&model.WorkReport{})
	if orderID := c.Query("order_id"); orderID != "" {
		q = q.Where("order_id = ?", orderID)
	}
	if operator := c.Query("operator_id"); operator != "" {
		q = q.Where("reported_by = ?", operator)
	}
	if status := c.Query("status"); status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if err := q.Order("reported_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&reports).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"items": reports,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// CreateWorkReport POST /production/work-reports
func (h *ProductionHandler) CreateWorkReport(c *gin.Context) {
	var req struct {
		OrderID      string `json:"order_id" binding:"required"`
		OperationSeq int    `json:"operation_seq"`
		Qty          int    `json:"qty" binding:"required"`
		Remark       string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	uid, _ := middleware.GetUserID(c)
	var uidModel model.ID
	if uid != "" {
		uidModel = model.ID(uid)
	}
	report, err := h.svc.ReportWork(c.Request.Context(), prodsvc.WorkReportInput{
		OrderID:      model.ID(req.OrderID),
		OperationSeq: req.OperationSeq,
		Qty:          req.Qty,
		Remark:       req.Remark,
		UserID:       uidModel,
	})
	if err != nil {
		writeProdErr(c, err)
		return
	}
	response.OK(c, report)
}

// GetWorkReport GET /production/work-reports/:id
func (h *ProductionHandler) GetWorkReport(c *gin.Context) {
	id := c.Param("id")
	var report model.WorkReport
	db := h.db
	if db == nil {
		response.Error(c, http.StatusInternalServerError, 500, "production handler db not initialized")
		return
	}
	if err := db.WithContext(c.Request.Context()).First(&report, "id = ?", id).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "work report not found")
		return
	}
	response.OK(c, report)
}
