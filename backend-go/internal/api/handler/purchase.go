package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	purchsvc "github.com/manufacturing-base/backend-go/internal/service/purchase"
	reportsvc "github.com/manufacturing-base/backend-go/internal/service/report"
)

type PurchaseHandler struct {
	svc    *purchsvc.Service
	report *reportsvc.Service
}

func NewPurchaseHandler(svc *purchsvc.Service, report *reportsvc.Service) *PurchaseHandler {
	return &PurchaseHandler{svc: svc, report: report}
}

func pageQuery(c *gin.Context) purchsvc.PageQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return purchsvc.PageQuery{
		Page:          page,
		PageSize:      pageSize,
		Search:        c.Query("search"),
		Status:        c.Query("status"),
		Category:      c.Query("category"),
		ProjectID:     c.Query("project_id"),
		ProjectCode:   c.Query("project_code"),
		BatchID:       c.Query("batch_id"),
		CorrelationID: c.Query("correlation_id"),
	}
}

// --- Suppliers ---

func (h *PurchaseHandler) ListSuppliers(c *gin.Context) {
	result, err := h.svc.ListSuppliers(c.Request.Context(), pageQuery(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *PurchaseHandler) CreateSupplier(c *gin.Context) {
	var sup model.Supplier
	if err := c.ShouldBindJSON(&sup); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if userID, ok := middleware.GetUserID(c); ok {
		uid := model.ID(userID)
		sup.CreatedBy = &uid
	}
	if err := h.svc.CreateSupplier(c.Request.Context(), &sup); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, sup)
}

func (h *PurchaseHandler) GetSupplier(c *gin.Context) {
	id := paramModelID(c)
	sup, err := h.svc.GetSupplier(c.Request.Context(), id)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, sup)
}

func (h *PurchaseHandler) UpdateSupplier(c *gin.Context) {
	id := paramModelID(c)
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	sup, err := h.svc.UpdateSupplier(c.Request.Context(), id, body)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, sup)
}

func (h *PurchaseHandler) DeleteSupplier(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteSupplier(c.Request.Context(), id); err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// --- Materials ---

func (h *PurchaseHandler) ListMaterials(c *gin.Context) {
	result, err := h.svc.ListMaterials(c.Request.Context(), pageQuery(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *PurchaseHandler) GetMaterial(c *gin.Context) {
	id := paramModelID(c)
	m, err := h.svc.GetMaterial(c.Request.Context(), id)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, m)
}

func (h *PurchaseHandler) CreateMaterial(c *gin.Context) {
	var m model.Material
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CreateMaterial(c.Request.Context(), &m); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, m)
}

func (h *PurchaseHandler) UpdateMaterial(c *gin.Context) {
	id := paramModelID(c)
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	m, err := h.svc.UpdateMaterial(c.Request.Context(), id, body)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, m)
}

func (h *PurchaseHandler) DeleteMaterial(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteMaterial(c.Request.Context(), id); err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// --- Material Meta: Categories / Recents / Favorites ---

// ListMaterialCategories 聚合物料分类统计（按 category 聚合）
func (h *PurchaseHandler) ListMaterialCategories(c *gin.Context) {
	cats, err := h.svc.MaterialMeta().ListCategories(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": cats, "total": len(cats)})
}

// ListRecentMaterials 列出当前用户最近使用的物料
func (h *PurchaseHandler) ListRecentMaterials(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	mats, err := h.svc.MaterialMeta().ListRecent(c.Request.Context(), model.ID(userID), limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": mats, "total": len(mats)})
}

// RecordRecentMaterial 记录一次最近使用（拖入/保存 BOM 时调用）
func (h *PurchaseHandler) RecordRecentMaterial(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var body struct {
		MaterialID string `json:"material_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.MaterialMeta().RecordRecent(c.Request.Context(), model.ID(userID), model.ID(body.MaterialID)); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// ListFavoriteMaterials 列出当前用户收藏的物料
func (h *PurchaseHandler) ListFavoriteMaterials(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	mats, err := h.svc.MaterialMeta().ListFavorites(c.Request.Context(), model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": mats, "total": len(mats)})
}

// AddFavoriteMaterial 添加收藏（幂等）
func (h *PurchaseHandler) AddFavoriteMaterial(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var body struct {
		MaterialID string `json:"material_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.MaterialMeta().AddFavorite(c.Request.Context(), model.ID(userID), model.ID(body.MaterialID)); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// RemoveFavoriteMaterial 取消收藏
func (h *PurchaseHandler) RemoveFavoriteMaterial(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	materialID := c.Param("materialId")
	if materialID == "" {
		response.Error(c, http.StatusBadRequest, 400, "material_id 必填")
		return
	}
	if err := h.svc.MaterialMeta().RemoveFavorite(c.Request.Context(), model.ID(userID), model.ID(materialID)); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// --- Orders ---

type createOrderRequest struct {
	SupplierID   model.ID              `json:"supplier_id" binding:"required"`
	ProjectID    *model.ID             `json:"project_id"`
	BatchID      *model.ID             `json:"batch_id"`
	ExpectedDate *string               `json:"expected_date"`
	Remark       string                `json:"remark"`
	Items        []createOrderItemInput `json:"items" binding:"required,min=1"`
}

type createOrderItemInput struct {
	MaterialID model.ID `json:"material_id" binding:"required"`
	Quantity   float64  `json:"quantity" binding:"required,gt=0"`
	UnitPrice  float64  `json:"unit_price" binding:"required,gte=0"`
	LotNo      string   `json:"lot_no"`
}

func (h *PurchaseHandler) ListOrders(c *gin.Context) {
	result, err := h.svc.ListOrders(c.Request.Context(), pageQuery(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *PurchaseHandler) CreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	items := make([]purchsvc.CreateOrderItemInput, len(req.Items))
	for i, it := range req.Items {
		items[i] = purchsvc.CreateOrderItemInput{
			MaterialID: it.MaterialID,
			Quantity:   it.Quantity,
			UnitPrice:  it.UnitPrice,
			LotNo:      it.LotNo,
		}
	}
	var expectedDate *time.Time
	if req.ExpectedDate != nil && *req.ExpectedDate != "" {
		t, err := time.Parse("2006-01-02", *req.ExpectedDate)
		if err != nil {
			response.Error(c, http.StatusBadRequest, 400, "expected_date 格式应为 YYYY-MM-DD")
			return
		}
		expectedDate = &t
	}
	order, err := h.svc.CreateOrder(c.Request.Context(), purchsvc.CreateOrderInput{
		SupplierID:   req.SupplierID,
		ProjectID:    req.ProjectID,
		BatchID:      req.BatchID,
		ExpectedDate: expectedDate,
		Remark:       req.Remark,
		Items:        items,
		UserID:       model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, order)
}

func (h *PurchaseHandler) GetOrder(c *gin.Context) {
	id := paramModelID(c)
	order, err := h.svc.GetOrder(c.Request.Context(), id)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, order)
}

func (h *PurchaseHandler) UpdateOrder(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		Remark       string                 `json:"remark"`
		ExpectedDate *string                `json:"expected_date"`
		Items        []createOrderItemInput `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	items := make([]purchsvc.CreateOrderItemInput, len(req.Items))
	for i, it := range req.Items {
		items[i] = purchsvc.CreateOrderItemInput{
			MaterialID: it.MaterialID, Quantity: it.Quantity, UnitPrice: it.UnitPrice, LotNo: it.LotNo,
		}
	}
	var expectedDate *time.Time
	if req.ExpectedDate != nil && *req.ExpectedDate != "" {
		t, err := time.Parse("2006-01-02", *req.ExpectedDate)
		if err != nil {
			response.Error(c, http.StatusBadRequest, 400, "expected_date 格式应为 YYYY-MM-DD")
			return
		}
		expectedDate = &t
	}
	order, err := h.svc.UpdateOrder(c.Request.Context(), id, purchsvc.UpdateOrderInput{
		Remark: req.Remark, ExpectedDate: expectedDate, Items: items,
	})
	if err != nil {
		if errors.Is(err, purchsvc.ErrInvalidState) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, order)
}

func (h *PurchaseHandler) DeleteOrder(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteOrder(c.Request.Context(), id); err != nil {
		if errors.Is(err, purchsvc.ErrInvalidState) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *PurchaseHandler) OrderAction(c *gin.Context) {
	id := paramModelID(c)
	action := c.Param("action")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	order, err := h.svc.Transition(c.Request.Context(), id, action, model.ID(userID))
	if err != nil {
		if errors.Is(err, purchsvc.ErrInvalidTransition) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		if errors.Is(err, purchsvc.ErrInvalidState) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, order)
}

func (h *PurchaseHandler) GetOrderTrace(c *gin.Context) {
	id := paramModelID(c)
	events, err := h.svc.GetTrace(c.Request.Context(), id)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, events)
}

func (h *PurchaseHandler) ReviseOrder(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	order, err := h.svc.ReviseOrder(c.Request.Context(), id, body.Reason)
	if err != nil {
		if errors.Is(err, purchsvc.ErrInvalidState) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, order)
}

func (h *PurchaseHandler) PreviewPurchaseReport(c *gin.Context) {
	id := paramModelID(c)
	html, err := h.report.PreviewPurchaseReport(c.Request.Context(), id)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *PurchaseHandler) GeneratePurchaseReport(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	result, err := h.report.GeneratePurchaseReport(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, result)
}

func writePurchaseErr(c *gin.Context, err error) {
	if errors.Is(err, purchsvc.ErrNotFound) {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	if errors.Is(err, purchsvc.ErrSplitInvalid) || errors.Is(err, purchsvc.ErrSplitQty) {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}

type splitOrderReq struct {
	TargetProjectID string                    `json:"target_project_id" binding:"required"`
	TargetBatchID   string                    `json:"target_batch_id"`
	Items           []purchsvc.SplitItemInput `json:"items" binding:"required"`
	Remark          string                    `json:"remark"`
}

func (h *PurchaseHandler) SplitOrder(c *gin.Context) {
	id := paramModelID(c)
	var req splitOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	targetPID := model.NewID(req.TargetProjectID)
	if targetPID.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "目标项目无效")
		return
	}
	var targetBID *model.ID
	if req.TargetBatchID != "" {
		bid := model.NewID(req.TargetBatchID)
		targetBID = &bid
	}
	order, err := h.svc.SplitOrder(c.Request.Context(), purchsvc.SplitOrderInput{
		OrderID:         id,
		TargetProjectID: targetPID,
		TargetBatchID:   targetBID,
		Items:           req.Items,
		Remark:          req.Remark,
		UserID:          model.ID(userID),
	})
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, order)
}

// =============== Order Item 独立 CRUD ===============

func (h *PurchaseHandler) ListOrderItems(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效订单 ID")
		return
	}
	items, err := h.svc.ListOrderItems(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

func (h *PurchaseHandler) GetOrderItem(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效明细 ID")
		return
	}
	item, err := h.svc.GetOrderItem(c.Request.Context(), id)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, item)
}

func (h *PurchaseHandler) CreateOrderItem(c *gin.Context) {
	var req model.PurchaseOrderItem
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CreateOrderItem(c.Request.Context(), &req); err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, req)
}

func (h *PurchaseHandler) UpdateOrderItem(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效明细 ID")
		return
	}
	var req model.PurchaseOrderItem
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	item, err := h.svc.UpdateOrderItem(c.Request.Context(), id, &req)
	if err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, item)
}

func (h *PurchaseHandler) DeleteOrderItem(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效明细 ID")
		return
	}
	if err := h.svc.DeleteOrderItem(c.Request.Context(), id); err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

type batchReceiveReq struct {
	Receipts map[string]float64 `json:"receipts" binding:"required"`
}

func (h *PurchaseHandler) BatchReceiveItems(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效订单 ID")
		return
	}
	var req batchReceiveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	receipts := map[model.ID]float64{}
	for k, v := range req.Receipts {
		receipts[model.NewID(k)] = v
	}
	if err := h.svc.BatchReceiveItems(c.Request.Context(), id, receipts); err != nil {
		writePurchaseErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}
