package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	logsvc "github.com/manufacturing-base/backend-go/internal/service/logistics"
	reportsvc "github.com/manufacturing-base/backend-go/internal/service/report"
)

type LogisticsHandler struct {
	svc    *logsvc.Service
	report *reportsvc.Service
}

func NewLogisticsHandler(svc *logsvc.Service, report *reportsvc.Service) *LogisticsHandler {
	return &LogisticsHandler{svc: svc, report: report}
}

func (h *LogisticsHandler) ListShipments(c *gin.Context) {
	result, err := h.svc.ListShipments(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *LogisticsHandler) GetShipment(c *gin.Context) {
	id := paramModelID(c)
	ship, err := h.svc.GetShipment(c.Request.Context(), id)
	if err != nil {
		writeLogErr(c, err)
		return
	}
	response.OK(c, ship)
}

type createShipmentReq struct {
	SalesOrderID *model.ID `json:"sales_order_id"`
	Carrier      string    `json:"carrier"`
	TrackingNo   string    `json:"tracking_no"`
}

func (h *LogisticsHandler) CreateShipment(c *gin.Context) {
	var req createShipmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ship, err := h.svc.CreateShipment(c.Request.Context(), logsvc.CreateShipmentInput{
		SalesOrderID: req.SalesOrderID,
		Carrier:      req.Carrier,
		TrackingNo:   req.TrackingNo,
		UserID:       model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, ship)
}

func (h *LogisticsHandler) UpdateShipment(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		Carrier    string `json:"carrier"`
		TrackingNo string `json:"tracking_no"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	ship, err := h.svc.UpdateShipment(c.Request.Context(), id, logsvc.UpdateShipmentInput{
		Carrier: req.Carrier, TrackingNo: req.TrackingNo,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, ship)
}

func (h *LogisticsHandler) ReviseShipment(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	ship, err := h.svc.ReviseShipment(c.Request.Context(), id, body.Reason)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, ship)
}

func (h *LogisticsHandler) ShipmentAction(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ship, err := h.svc.ShipmentAction(c.Request.Context(), id, c.Param("action"), model.ID(userID))
	if err != nil {
		if errors.Is(err, logsvc.ErrInvalidTransition) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		writeLogErr(c, err)
		return
	}
	response.OK(c, ship)
}

func (h *LogisticsHandler) DeleteShipment(c *gin.Context) {
	id := paramModelID(c)
	userID, _ := middleware.GetUserID(c)
	uid := model.ID(userID)
	if err := h.svc.DeleteShipment(c.Request.Context(), id, &uid); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

type confirmDeliveryReq struct {
	SignerName        string  `json:"signer_name" binding:"required"`
	SignerPhone       string  `json:"signer_phone"`
	SignerRole        string  `json:"signer_role"`
	SignMethod        string  `json:"sign_method"`
	ReceivedQuantity  float64 `json:"received_quantity"`
	ExceptionQuantity float64 `json:"exception_quantity"`
	PackageCount      int     `json:"package_count"`
	CargoCondition    string  `json:"cargo_condition"`
	ExceptionReason   string  `json:"exception_reason"`
	SignLocation      string  `json:"sign_location"`
	ProofURL          string  `json:"proof_url"`
	AttachmentURL     string  `json:"attachment_url"`
	Remark            string  `json:"remark"`
}

func (h *LogisticsHandler) ConfirmDelivery(c *gin.Context) {
	id := paramModelID(c)
	var req confirmDeliveryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	conf, err := h.svc.ConfirmDeliveryReceipt(c.Request.Context(), id, logsvc.ConfirmDeliveryReceiptInput{
		SignerName:        req.SignerName,
		SignerPhone:       req.SignerPhone,
		SignerRole:        req.SignerRole,
		SignMethod:        req.SignMethod,
		ReceivedQuantity:  req.ReceivedQuantity,
		ExceptionQuantity: req.ExceptionQuantity,
		PackageCount:      req.PackageCount,
		CargoCondition:    req.CargoCondition,
		ExceptionReason:   req.ExceptionReason,
		SignLocation:      req.SignLocation,
		ProofURL:          req.ProofURL,
		AttachmentURL:     req.AttachmentURL,
		Remark:            req.Remark,
		UserID:            model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, conf)
}

func (h *LogisticsHandler) ListDeliveryReceipts(c *gin.Context) {
	result, err := h.svc.ListDeliveryReceipts(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *LogisticsHandler) GetDeliveryReceipt(c *gin.Context) {
	id := paramModelID(c)
	receipt, err := h.svc.GetDeliveryReceipt(c.Request.Context(), id)
	if err != nil {
		writeLogErr(c, err)
		return
	}
	response.OK(c, receipt)
}

func (h *LogisticsHandler) VoidDeliveryReceipt(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	receipt, err := h.svc.VoidDeliveryReceipt(c.Request.Context(), id, body.Reason, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, receipt)
}

func (h *LogisticsHandler) ListCustomers(c *gin.Context) {
	result, err := h.svc.ListCustomers(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *LogisticsHandler) CreateCustomer(c *gin.Context) {
	var customer model.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CreateCustomer(c.Request.Context(), &customer); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, customer)
}

func (h *LogisticsHandler) GetCustomer(c *gin.Context) {
	id := paramModelID(c)
	customer, err := h.svc.GetCustomer(c.Request.Context(), id)
	if err != nil {
		writeLogErr(c, err)
		return
	}
	response.OK(c, customer)
}

func (h *LogisticsHandler) UpdateCustomer(c *gin.Context) {
	id := paramModelID(c)
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	customer, err := h.svc.UpdateCustomer(c.Request.Context(), id, body)
	if err != nil {
		writeLogErr(c, err)
		return
	}
	response.OK(c, customer)
}

func (h *LogisticsHandler) DeleteCustomer(c *gin.Context) {
	id := paramModelID(c)
	userID, _ := middleware.GetUserID(c)
	uid := model.ID(userID)
	if err := h.svc.DeleteCustomer(c.Request.Context(), id, &uid); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *LogisticsHandler) CreateSalesOrder(c *gin.Context) {
	var req struct {
		CustomerID    model.ID  `json:"customer_id" binding:"required"`
		ProjectID     *model.ID `json:"project_id"`
		BatchID       *model.ID `json:"batch_id"`
		CorrelationID *model.ID `json:"correlation_id"`
		Items         []struct {
			ProductID model.ID `json:"product_id" binding:"required"`
			Quantity  int      `json:"quantity" binding:"required,gt=0"`
			UnitPrice float64  `json:"unit_price" binding:"required,gte=0"`
		} `json:"items" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	items := make([]struct {
		ProductID model.ID
		Quantity  int
		UnitPrice float64
	}, len(req.Items))
	for i, it := range req.Items {
		items[i] = struct {
			ProductID model.ID
			Quantity  int
			UnitPrice float64
		}{ProductID: it.ProductID, Quantity: it.Quantity, UnitPrice: it.UnitPrice}
	}
	order, err := h.svc.CreateSalesOrder(c.Request.Context(), logsvc.CreateSalesOrderInput{
		CustomerID: req.CustomerID, ProjectID: req.ProjectID, BatchID: req.BatchID,
		CorrelationID: req.CorrelationID, Items: items, UserID: model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, order)
}

func (h *LogisticsHandler) ListSalesOrders(c *gin.Context) {
	result, err := h.svc.ListSalesOrders(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *LogisticsHandler) GetSalesOrder(c *gin.Context) {
	id := paramModelID(c)
	order, err := h.svc.GetSalesOrder(c.Request.Context(), id)
	if err != nil {
		writeLogErr(c, err)
		return
	}
	response.OK(c, order)
}

func (h *LogisticsHandler) UpdateSalesOrder(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		Remark string `json:"remark"`
		Items  []struct {
			ProductID model.ID `json:"product_id" binding:"required"`
			Quantity  int      `json:"quantity" binding:"required,gt=0"`
			UnitPrice float64  `json:"unit_price" binding:"required,gte=0"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	items := make([]struct {
		ProductID model.ID
		Quantity  int
		UnitPrice float64
	}, len(req.Items))
	for i, it := range req.Items {
		items[i] = struct {
			ProductID model.ID
			Quantity  int
			UnitPrice float64
		}{ProductID: it.ProductID, Quantity: it.Quantity, UnitPrice: it.UnitPrice}
	}
	order, err := h.svc.UpdateSalesOrder(c.Request.Context(), id, logsvc.UpdateSalesOrderInput{
		Remark: req.Remark, Items: items,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, order)
}

func (h *LogisticsHandler) DeleteSalesOrder(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteSalesOrder(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *LogisticsHandler) SalesOrderAction(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	order, err := h.svc.TransitionSalesOrder(c.Request.Context(), id, c.Param("action"), model.ID(userID))
	if err != nil {
		if errors.Is(err, logsvc.ErrInvalidTransition) {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		writeLogErr(c, err)
		return
	}
	response.OK(c, order)
}

func (h *LogisticsHandler) PreviewShipmentReport(c *gin.Context) {
	id := paramModelID(c)
	html, err := h.report.PreviewShipmentReport(c.Request.Context(), id)
	if err != nil {
		writeLogErr(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *LogisticsHandler) GenerateShipmentReport(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	result, err := h.report.GenerateShipmentReport(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeLogErr(c, err)
		return
	}
	response.OK(c, result)
}

func writeLogErr(c *gin.Context, err error) {
	if errors.Is(err, logsvc.ErrNotFound) {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}
