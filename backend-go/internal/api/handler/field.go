package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	fieldsvc "github.com/manufacturing-base/backend-go/internal/service/field"
	reportsvc "github.com/manufacturing-base/backend-go/internal/service/report"
	whsvc "github.com/manufacturing-base/backend-go/internal/service/warehouse"
)

type FieldHandler struct {
	svc    *fieldsvc.Service
	report *reportsvc.Service
}

func NewFieldHandler(svc *fieldsvc.Service, report *reportsvc.Service) *FieldHandler {
	return &FieldHandler{svc: svc, report: report}
}

func (h *FieldHandler) ListDocuments(c *gin.Context) {
	module := c.Param("module")
	q := pageFromCtx(c)
	result, err := h.svc.ListDocuments(c.Request.Context(), module, q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *FieldHandler) GetDocument(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	doc, err := h.svc.GetDocument(c.Request.Context(), c.Param("module"), id)
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, doc)
}

func (h *FieldHandler) CreateDocument(c *gin.Context) {
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	in := fieldsvc.UpsertDocumentInput{
		ProjectID:     parseModelIDPtr(body["project_id"]),
		BatchID:       parseModelIDPtr(body["batch_id"]),
		CorrelationID: parseModelIDPtr(body["correlation_id"]),
		Status:        strVal(body["status"]),
		Remark:        strVal(body["remark"]),
		Extra:         body,
		UserID:        model.ID(userID),
	}
	doc, err := h.svc.CreateDocument(c.Request.Context(), c.Param("module"), in)
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, doc)
}

func (h *FieldHandler) UpdateDocument(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, _ := middleware.GetUserID(c)
	doc, err := h.svc.UpdateDocument(c.Request.Context(), c.Param("module"), id, fieldsvc.UpsertDocumentInput{
		Status: strVal(body["status"]),
		Remark: strVal(body["remark"]),
		Extra:  body,
		UserID: model.ID(userID),
	})
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, doc)
}

func (h *FieldHandler) DeleteDocument(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteDocument(c.Request.Context(), c.Param("module"), id); err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *FieldHandler) ConfirmDocument(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	doc, err := h.svc.ConfirmDocument(c.Request.Context(), c.Param("module"), id, model.ID(userID))
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, doc)
}

func (h *FieldHandler) ReviseDocument(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	doc, err := h.svc.ReviseDocument(c.Request.Context(), c.Param("module"), id, body.Reason)
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, doc)
}

func (h *FieldHandler) ListOutbound(c *gin.Context) {
	result, err := h.svc.ListOutbound(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *FieldHandler) CreateOutbound(c *gin.Context) {
	var body struct {
		ProjectID     *string   `json:"project_id"`
		BatchID       *string   `json:"batch_id"`
		CorrelationID *string   `json:"correlation_id"`
		MaterialID    model.ID  `json:"material_id" binding:"required"`
		WarehouseID   model.ID  `json:"warehouse_id" binding:"required"`
		Quantity      float64   `json:"quantity" binding:"required"`
		LotNo         string    `json:"lot_no"`
		ShipmentID    *model.ID `json:"shipment_id"`
		Remark        string    `json:"remark"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var projectID, batchID, correlationID *model.ID
	if body.ProjectID != nil && *body.ProjectID != "" {
		id := model.NewID(*body.ProjectID)
		projectID = &id
	}
	if body.BatchID != nil && *body.BatchID != "" {
		id := model.NewID(*body.BatchID)
		batchID = &id
	}
	if body.CorrelationID != nil && *body.CorrelationID != "" {
		id := model.NewID(*body.CorrelationID)
		correlationID = &id
	}
	ob, err := h.svc.CreateOutbound(c.Request.Context(), fieldsvc.CreateOutboundInput{
		ProjectID: projectID, BatchID: batchID, CorrelationID: correlationID,
		MaterialID: body.MaterialID, WarehouseID: body.WarehouseID,
		Quantity: body.Quantity, LotNo: body.LotNo, ShipmentID: body.ShipmentID,
		Remark: body.Remark, UserID: model.ID(userID),
	})
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, ob)
}

func (h *FieldHandler) GetOutbound(c *gin.Context) {
	id := paramModelID(c)
	ob, err := h.svc.GetOutbound(c.Request.Context(), id)
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, ob)
}

func (h *FieldHandler) UpdateOutbound(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Quantity float64 `json:"quantity"`
		LotNo    string  `json:"lot_no"`
		Remark   string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	ob, err := h.svc.UpdateOutbound(c.Request.Context(), id, fieldsvc.UpdateOutboundInput{
		Quantity: body.Quantity, LotNo: body.LotNo, Remark: body.Remark,
	})
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, ob)
}

func (h *FieldHandler) DeleteOutbound(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteOutbound(c.Request.Context(), id); err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *FieldHandler) ConfirmOutbound(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ob, err := h.svc.ConfirmOutbound(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, ob)
}

func (h *FieldHandler) ReviseOutbound(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	ob, err := h.svc.ReviseOutbound(c.Request.Context(), id, body.Reason)
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, ob)
}

func (h *FieldHandler) PreviewAcceptanceReport(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	html, err := h.report.PreviewAcceptanceReport(c.Request.Context(), id)
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *FieldHandler) GenerateAcceptanceReport(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	result, err := h.report.GenerateAcceptanceReport(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeFieldErr(c, err)
		return
	}
	response.OK(c, result)
}

func writeFieldErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, fieldsvc.ErrNotFound), errors.Is(err, scopepkg.ErrNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	case errors.Is(err, fieldsvc.ErrInvalidState), errors.Is(err, fieldsvc.ErrInvalidInput):
		response.Error(c, http.StatusBadRequest, 400, err.Error())
	case errors.Is(err, whsvc.ErrInsufficientStock):
		response.Error(c, http.StatusBadRequest, 400, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
	}
}

func strVal(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
