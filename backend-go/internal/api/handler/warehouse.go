package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	whsvc "github.com/manufacturing-base/backend-go/internal/service/warehouse"
)

type WarehouseHandler struct {
	svc *whsvc.Service
}

func NewWarehouseHandler(svc *whsvc.Service) *WarehouseHandler {
	return &WarehouseHandler{svc: svc}
}

func (h *WarehouseHandler) ListWarehouses(c *gin.Context) {
	whs, err := h.svc.ListWarehouses(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, whs)
}

func (h *WarehouseHandler) ListInventory(c *gin.Context) {
	result, err := h.svc.ListInventory(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *WarehouseHandler) ListTransactions(c *gin.Context) {
	result, err := h.svc.ListTransactions(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

type stockMovementReq struct {
	MaterialID    model.ID   `json:"material_id" binding:"required"`
	WarehouseID   model.ID   `json:"warehouse_id" binding:"required"`
	LotNo         string     `json:"lot_no"`
	Quantity      float64    `json:"quantity" binding:"required,gt=0"`
	SourceType    string     `json:"source_type"`
	SourceID      *model.ID  `json:"source_id"`
	ReferenceNo   string     `json:"reference_no"`
	CorrelationID *model.ID  `json:"correlation_id"`
	ProjectID     *model.ID  `json:"project_id"`
	BatchID       *model.ID  `json:"batch_id"`
}

func (h *WarehouseHandler) Receipt(c *gin.Context) {
	h.move(c, true)
}

func (h *WarehouseHandler) Issue(c *gin.Context) {
	h.move(c, false)
}

func (h *WarehouseHandler) move(c *gin.Context, receipt bool) {
	var req stockMovementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	in := whsvc.StockMovementInput{
		MaterialID:    req.MaterialID,
		WarehouseID:   req.WarehouseID,
		LotNo:         req.LotNo,
		Quantity:      req.Quantity,
		SourceType:    req.SourceType,
		SourceID:      req.SourceID,
		ReferenceNo:   req.ReferenceNo,
		CorrelationID: req.CorrelationID,
		ProjectID:     req.ProjectID,
		BatchID:       req.BatchID,
		UserID:        model.ID(userID),
	}
	var txn interface{}
	var err error
	if receipt {
		txn, err = h.svc.Receipt(c.Request.Context(), in)
	} else {
		txn, err = h.svc.Issue(c.Request.Context(), in)
	}
	if err != nil {
		if errors.Is(err, whsvc.ErrInsufficientStock) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, txn)
}

type transferReq struct {
	FromProjectID string   `json:"from_project_id" binding:"required"`
	ToProjectID   string   `json:"to_project_id" binding:"required"`
	MaterialID    model.ID `json:"material_id" binding:"required"`
	WarehouseID   model.ID `json:"warehouse_id" binding:"required"`
	Quantity      float64  `json:"quantity" binding:"required,gt=0"`
	LotNo         string   `json:"lot_no"`
	Remark        string   `json:"remark"`
}

func (h *WarehouseHandler) Transfer(c *gin.Context) {
	var req transferReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	fromPID := model.NewID(req.FromProjectID)
	toPID := model.NewID(req.ToProjectID)
	if fromPID.IsEmpty() || toPID.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "项目标识无效")
		return
	}
	result, err := h.svc.Transfer(c.Request.Context(), whsvc.TransferInput{
		FromProjectID: fromPID,
		ToProjectID:   toPID,
		MaterialID:    req.MaterialID,
		WarehouseID:   req.WarehouseID,
		Quantity:      req.Quantity,
		LotNo:         req.LotNo,
		Remark:        req.Remark,
		UserID:        model.ID(userID),
	})
	if err != nil {
		if errors.Is(err, whsvc.ErrInsufficientStock) || errors.Is(err, whsvc.ErrTransferSameProject) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *WarehouseHandler) ListTransfers(c *gin.Context) {
	projectID := c.Query("project_id")
	if projectID == "" {
		projectID = c.Query("project_code")
	}
	items, err := h.svc.ListTransfers(c.Request.Context(), projectID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

// ===== v1.7.3-correction-phase2: 补全仓库主数据 CRUD =====
// 用户原话:"检查所有要求、代码和数据库,数据必须从数据库查出,并100%完成CRUD闭环"

type warehouseReq struct {
	Code     string `json:"code" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Type     string `json:"type"`
	IsActive *bool  `json:"is_active"`
}

func (h *WarehouseHandler) GetWarehouse(c *gin.Context) {
	id := paramModelID(c)
	wh, err := h.svc.GetWarehouse(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, whsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, "仓库不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, wh)
}

func (h *WarehouseHandler) CreateWarehouse(c *gin.Context) {
	var req warehouseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	whType := req.Type
	if whType == "" {
		whType = "raw"
	}
	wh := &model.Warehouse{
		Code:     req.Code,
		Name:     req.Name,
		Type:     whType,
		IsActive: isActive,
	}
	if err := h.svc.CreateWarehouse(c.Request.Context(), wh); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, wh)
}

func (h *WarehouseHandler) UpdateWarehouse(c *gin.Context) {
	id := paramModelID(c)
	var req warehouseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	updates := map[string]any{}
	if req.Code != "" {
		updates["code"] = req.Code
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	wh, err := h.svc.UpdateWarehouse(c.Request.Context(), id, updates)
	if err != nil {
		if errors.Is(err, whsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, "仓库不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, wh)
}

func (h *WarehouseHandler) DeleteWarehouse(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteWarehouse(c.Request.Context(), id); err != nil {
		if errors.Is(err, whsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, "仓库不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true, "id": id})
}

// =============== Inventory 单条 CRUD ===============

func (h *WarehouseHandler) GetInventoryItem(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效库存 ID")
		return
	}
	inv, err := h.svc.GetInventory(c.Request.Context(), id)
	if err != nil {
		writeWarehouseErr(c, err)
		return
	}
	response.OK(c, inv)
}

type updateInventoryReq struct {
	ReservedQty *float64 `json:"reserved_qty"`
	LotNo       *string  `json:"lot_no"`
}

func (h *WarehouseHandler) UpdateInventoryItem(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效库存 ID")
		return
	}
	var req updateInventoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	updates := map[string]interface{}{}
	if req.ReservedQty != nil {
		if *req.ReservedQty < 0 {
			response.Error(c, http.StatusBadRequest, 400, "预留数量不能为负")
			return
		}
		updates["reserved_qty"] = *req.ReservedQty
	}
	if req.LotNo != nil {
		updates["lot_no"] = *req.LotNo
	}
	inv, err := h.svc.UpdateInventory(c.Request.Context(), id, updates)
	if err != nil {
		writeWarehouseErr(c, err)
		return
	}
	response.OK(c, inv)
}

type adjustInventoryReq struct {
	NewQuantity float64 `json:"new_quantity" binding:"required,gte=0"`
	Reason      string  `json:"reason"`
}

func (h *WarehouseHandler) AdjustInventory(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效库存 ID")
		return
	}
	var req adjustInventoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	txn, err := h.svc.AdjustInventory(c.Request.Context(), id, req.NewQuantity, req.Reason, model.ID(uid))
	if err != nil {
		writeWarehouseErr(c, err)
		return
	}
	response.OK(c, txn)
}

func (h *WarehouseHandler) DeleteInventoryItem(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效库存 ID")
		return
	}
	if err := h.svc.DeleteInventory(c.Request.Context(), id); err != nil {
		writeWarehouseErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true, "id": id})
}

func (h *WarehouseHandler) InventoryStats(c *gin.Context) {
	stats, err := h.svc.InventoryStats(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, stats)
}

// =============== InventoryTransaction 单条/过滤 ===============

func (h *WarehouseHandler) GetTransaction(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效事务 ID")
		return
	}
	txn, err := h.svc.GetTransaction(c.Request.Context(), id)
	if err != nil {
		writeWarehouseErr(c, err)
		return
	}
	response.OK(c, txn)
}

func (h *WarehouseHandler) ListTransactionsByMaterial(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效物料 ID")
		return
	}
	txns, err := h.svc.ListTransactionsByMaterial(c.Request.Context(), id, parseLimitQ(c.Query("limit")))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, txns)
}

func writeWarehouseErr(c *gin.Context, err error) {
	if errors.Is(err, whsvc.ErrNotFound) {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	if errors.Is(err, whsvc.ErrInsufficientStock) {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}

// parseLimitQ 安全解析查询参数 limit(默认 50)
func parseLimitQ(s string) int {
	if s == "" {
		return 50
	}
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 50
		}
		n = n*10 + int(ch-'0')
	}
	if n <= 0 || n > 500 {
		return 50
	}
	return n
}
