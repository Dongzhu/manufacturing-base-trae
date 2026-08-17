package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/domain/salesorder"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	"github.com/manufacturing-base/backend-go/internal/pkg/stateguard"
	"github.com/manufacturing-base/backend-go/internal/service/approval"
	"github.com/manufacturing-base/backend-go/internal/service/contract"
	"github.com/manufacturing-base/backend-go/internal/service/settings"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/service/workflow"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")
var ErrInvalidTransition = errors.New("状态流转不合法")

// SalesOrderResponse 增强的销售订单响应结构
type SalesOrderResponse struct {
	model.SalesOrder
	// 预填充的可读字段名称
	CustomerName   string `json:"customer_name,omitempty"`   // 客户名称
	ProjectName   string `json:"project_name,omitempty"`   // 项目名称
	BatchName     string `json:"batch_name,omitempty"`    // 批次名称
	CreatorName   string `json:"creator_name,omitempty"`  // 创建人名称
	MaterialNames string `json:"material_names,omitempty"` // 物料名称列表
}

// ShipmentResponse 增强的发货单响应结构
type ShipmentResponse struct {
	model.Shipment
	// 预填充的可读字段名称
	SalesOrderNo    string `json:"sales_order_no,omitempty"`    // 销售订单号
	CustomerName    string `json:"customer_name,omitempty"`     // 客户名称
	ProjectName     string `json:"project_name,omitempty"`     // 项目名称
	CreatorName     string `json:"creator_name,omitempty"`     // 创建人名称
}

// DeliveryReceiptResponse 增强的收货单响应结构
type DeliveryReceiptResponse struct {
	model.DeliveryReceipt
	// 预填充的可读字段名称
	ShipmentNo     string `json:"shipment_no,omitempty"`     // 发货单号
	CustomerName   string `json:"customer_name,omitempty"`   // 客户名称
	ProjectName    string `json:"project_name,omitempty"`    // 项目名称
	ReceiverName   string `json:"receiver_name,omitempty"`   // 收货人名称
	CreatorName    string `json:"creator_name,omitempty"`    // 创建人名称
}

var transitions = map[string][]string{
	"created":    {"picking", "shipped", "cancelled"},
	"picking":    {"shipped", "cancelled"},
	"shipped":    {"in_transit", "delivered"},
	"in_transit": {"delivered", "exception"},
	"delivered":  {"received"},
	"received":   {"closed"},
	"exception":  {"in_transit", "delivered", "cancelled"},
}

var shipmentActionToStatus = map[string]string{
	"pick":    "picking",
	"ship":    "shipped",
	"track":   "in_transit",
	"deliver": "delivered",
	"receive": "received",
	"close":   "closed",
	"cancel":  "cancelled",
}

type Service struct {
	db       *gorm.DB
	trace    *trace.Service
	workflow *workflow.Service
	cache    *cache.Cache
	approval *approval.Service
	contract *contract.Service
	states   *stateguard.Guard
}

func NewService(db *gorm.DB, traceSvc *trace.Service, wf *workflow.Service, c *cache.Cache, approvalSvc *approval.Service) *Service {
	return &Service{db: db, trace: traceSvc, workflow: wf, cache: c, approval: approvalSvc}
}

func (s *Service) SetContractService(cs *contract.Service) {
	s.contract = cs
}

func (s *Service) SetStateGuard(g *stateguard.Guard) {
	s.states = g
}

// EnrichSalesOrderResponse 填充销售订单的可读字段
func (s *Service) EnrichSalesOrderResponse(so *model.SalesOrder) *SalesOrderResponse {
	resp := &SalesOrderResponse{SalesOrder: *so}

	// 填充客户名称
	if so.CustomerID != "" {
		var customer model.Customer
		if err := s.db.Select("name").First(&customer, "id = ?", so.CustomerID).Error; err == nil {
			resp.CustomerName = customer.Name
		}
	}

	// 填充项目名称
	if so.ProjectID != nil && *so.ProjectID != "" {
		var project model.Project
		if err := s.db.Select("name").First(&project, "id = ?", so.ProjectID).Error; err == nil {
			resp.ProjectName = project.Name
		}
	}

	// 填充批次名称
	if so.BatchID != nil {
		var batch model.GoodsBatch
		if err := s.db.Select("lot_no").First(&batch, "id = ?", so.BatchID).Error; err == nil {
			resp.BatchName = batch.LotNo
		}
	}

	// 填充创建人名称
	if so.CreatedBy != nil {
		var user model.User
		if err := s.db.Select("display_name").First(&user, "id = ?", so.CreatedBy).Error; err == nil {
			resp.CreatorName = user.DisplayName
		}
	}

	return resp
}

// EnrichShipmentResponse 填充发货单的可读字段
func (s *Service) EnrichShipmentResponse(sh *model.Shipment) *ShipmentResponse {
	resp := &ShipmentResponse{Shipment: *sh}

	// 填充销售订单号
	if sh.SalesOrderID != nil {
		var so model.SalesOrder
		if err := s.db.Select("sales_order_no").First(&so, "id = ?", sh.SalesOrderID).Error; err == nil {
			resp.SalesOrderNo = so.SalesOrderNo
		}
	}

	// 填充客户名称（从销售订单获取）
	if sh.SalesOrderID != nil {
		var so model.SalesOrder
		if err := s.db.Select("customer_id").First(&so, "id = ?", sh.SalesOrderID).Error; err == nil {
			if so.CustomerID != "" {
				var customer model.Customer
				if err := s.db.Select("name").First(&customer, "id = ?", so.CustomerID).Error; err == nil {
					resp.CustomerName = customer.Name
				}
			}
		}
	}

	// 填充项目名称
	if sh.ProjectID != nil {
		var project model.Project
		if err := s.db.Select("name").First(&project, "id = ?", sh.ProjectID).Error; err == nil {
			resp.ProjectName = project.Name
		}
	}

	// 填充创建人名称
	if sh.CreatedBy != nil {
		var user model.User
		if err := s.db.Select("display_name").First(&user, "id = ?", sh.CreatedBy).Error; err == nil {
			resp.CreatorName = user.DisplayName
		}
	}

	return resp
}

// EnrichDeliveryReceiptResponse 填充收货单的可读字段
func (s *Service) EnrichDeliveryReceiptResponse(dr *model.DeliveryReceipt) *DeliveryReceiptResponse {
	resp := &DeliveryReceiptResponse{DeliveryReceipt: *dr}

	// 填充发货单号
	if dr.ShipmentID != "" {
		var shipment model.Shipment
		if err := s.db.Select("tracking_no").First(&shipment, "id = ?", dr.ShipmentID).Error; err == nil {
			resp.ShipmentNo = shipment.TrackingNo
		}
	}

	// 填充客户名称
	if dr.CustomerID != nil && *dr.CustomerID != "" {
		var customer model.Customer
		if err := s.db.Select("name").First(&customer, "id = ?", *dr.CustomerID).Error; err == nil {
			resp.CustomerName = customer.Name
		}
	}

	// 填充项目名称
	if dr.ProjectID != nil && *dr.ProjectID != "" {
		var project model.Project
		if err := s.db.Select("name").First(&project, "id = ?", dr.ProjectID).Error; err == nil {
			resp.ProjectName = project.Name
		}
	}

	// 填充收货人名称（签收回单使用 SignerName）
	if dr.SignerName != "" {
		resp.ReceiverName = dr.SignerName
	}

	return resp
}

// EnrichSalesOrders 批量填充销售订单
func (s *Service) EnrichSalesOrders(orders []model.SalesOrder) []SalesOrderResponse {
	responses := make([]SalesOrderResponse, len(orders))
	for i := range orders {
		responses[i] = *s.EnrichSalesOrderResponse(&orders[i])
	}
	return responses
}

// EnrichShipments 批量填充发货单
func (s *Service) EnrichShipments(shipments []model.Shipment) []ShipmentResponse {
	responses := make([]ShipmentResponse, len(shipments))
	for i := range shipments {
		responses[i] = *s.EnrichShipmentResponse(&shipments[i])
	}
	return responses
}

// EnrichDeliveryReceipts 批量填充收货单
func (s *Service) EnrichDeliveryReceipts(receipts []model.DeliveryReceipt) []DeliveryReceiptResponse {
	responses := make([]DeliveryReceiptResponse, len(receipts))
	for i := range receipts {
		responses[i] = *s.EnrichDeliveryReceiptResponse(&receipts[i])
	}
	return responses
}

func (s *Service) invalidateLogisticsCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.LogisticsInvalidate()...)
}

type CreateShipmentInput struct {
	SalesOrderID *model.ID
	Carrier      string
	TrackingNo   string
	UserID       model.ID
}

func (s *Service) ListShipments(ctx context.Context, q query.Page) (*query.Result[model.Shipment], error) {
	if s.cache == nil {
		return s.listShipmentsDB(ctx, q)
	}
	key := cachekeys.ShipmentsList(q.Page, q.PageSize, q.Status, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.Shipment]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listShipmentsDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Service) listShipmentsDB(ctx context.Context, q query.Page) (*query.Result[model.Shipment], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Shipment{}).Preload("SalesOrder").Preload("SalesOrder.Customer")
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Shipment
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Shipment]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetShipment(ctx context.Context, id model.ID) (*model.Shipment, error) {
	var ship model.Shipment
	err := s.db.WithContext(ctx).
		Preload("SalesOrder").Preload("SalesOrder.Customer").
		Preload("Tracks", func(db *gorm.DB) *gorm.DB { return db.Order("tracked_at ASC") }).
		Preload("Receipts", func(db *gorm.DB) *gorm.DB { return db.Order("signed_at DESC") }).
		First(&ship, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &ship, nil
}

func (s *Service) CreateShipment(ctx context.Context, in CreateShipmentInput) (*model.Shipment, error) {
	corr := model.NewUUID()
	if in.SalesOrderID != nil {
		var so model.SalesOrder
		if err := s.db.WithContext(ctx).First(&so, "id = ?", *in.SalesOrderID).Error; err != nil {
			return nil, ErrNotFound
		}
		if so.Status != "confirmed" && so.Status != "shipped" {
			return nil, errors.New("销售订单须为已确认或已发货状态方可创建发货单")
		}
		corr = so.CorrelationID
	}
	no, err := s.generateNo(ctx, settings.Prefix(ctx, s.db, "numbering.sh_prefix", "SH"))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ship := model.Shipment{
		ID:            model.ID(idgen.ShipmentID()),
		ShipmentNo:    no,
		SalesOrderID:  in.SalesOrderID,
		CorrelationID: corr,
		Carrier:       in.Carrier,
		TrackingNo:    in.TrackingNo,
		Status:        "created",
		ShippingDate:  &now,
		CreatedBy:     &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(&ship).Error; err != nil {
		return nil, err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType: "SHIPMENT_CREATED", AggregateType: "shipment",
		AggregateID: ship.ID, CorrelationID: &corr, UserID: &in.UserID, EventData: ship,
	})
	s.invalidateLogisticsCache(ctx)
	return s.GetShipment(ctx, ship.ID)
}

type UpdateShipmentInput struct {
	Carrier    string
	TrackingNo string
}

func (s *Service) UpdateShipment(ctx context.Context, id model.ID, in UpdateShipmentInput) (*model.Shipment, error) {
	ship, err := s.GetShipment(ctx, id)
	if err != nil {
		return nil, err
	}
	if ship.Status == "delivered" || ship.Status == "closed" {
		return nil, errors.New("已签收发货单不可编辑")
	}
	updates := map[string]interface{}{}
	if in.Carrier != "" {
		updates["carrier"] = in.Carrier
	}
	if in.TrackingNo != "" {
		updates["tracking_no"] = in.TrackingNo
	}
	if len(updates) == 0 {
		return ship, nil
	}
	if err := s.db.WithContext(ctx).Model(&model.Shipment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateLogisticsCache(ctx)
	return s.GetShipment(ctx, id)
}

func (s *Service) DeleteShipment(ctx context.Context, id model.ID, userID *model.ID) error {
	ship, err := s.GetShipment(ctx, id)
	if err != nil {
		return err
	}
	if ship.Status != "created" {
		if ship.SalesOrderID != nil {
			var so model.SalesOrder
			if err := s.db.WithContext(ctx).First(&so, "id = ?", *ship.SalesOrderID).Error; err == nil {
				if so.Status != "cancelled" {
					return errors.New("仅已创建状态或关联订单已作废的发货单可删除")
				}
			}
		}
	}
	err = s.db.WithContext(ctx).Delete(&model.Shipment{}, "id = ?", id).Error
	if err == nil {
		_ = s.trace.Record(ctx, trace.RecordInput{
			EventType:     "SHIPMENT_DELETED",
			AggregateType: "shipment",
			AggregateID:   id,
			CorrelationID: &ship.CorrelationID,
			UserID:        userID,
			EventData: map[string]interface{}{
				"shipment_no":    ship.ShipmentNo,
				"sales_order_id": ship.SalesOrderID,
				"status":         ship.Status,
			},
		})
		s.invalidateLogisticsCache(ctx)
	}
	return err
}

func (s *Service) ReviseShipment(ctx context.Context, id model.ID, reason string) (*model.Shipment, error) {
	ship, err := s.GetShipment(ctx, id)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{"shipped": true, "in_transit": true, "exception": true}
	if !allowed[ship.Status] {
		return nil, errors.New("当前状态不可退回修正")
	}
	if err := s.db.WithContext(ctx).Model(ship).Update("status", "created").Error; err != nil {
		return nil, err
	}
	_ = s.addTrack(ctx, id, "created", "退回修正: "+reason)
	s.invalidateLogisticsCache(ctx)
	return s.GetShipment(ctx, id)
}

func (s *Service) Transition(ctx context.Context, id model.ID, newStatus string, userID model.ID) (*model.Shipment, error) {
	ship, err := s.GetShipment(ctx, id)
	if err != nil {
		return nil, err
	}
	if !s.states.CanTransition(ctx, "shipment", ship.Status, newStatus, canTransition) {
		return nil, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, ship.Status, newStatus)
	}
	updates := map[string]interface{}{"status": newStatus}
	if newStatus == "delivered" {
		now := time.Now()
		updates["actual_arrival"] = now
	}
	if err := s.db.WithContext(ctx).Model(&model.Shipment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	_ = s.addTrack(ctx, id, newStatus, "系统自动更新")
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType: "SHIPMENT_" + newStatus, AggregateType: "shipment",
		AggregateID: id, CorrelationID: &ship.CorrelationID, UserID: &userID,
		EventData: map[string]string{"status": newStatus},
	})
	s.invalidateLogisticsCache(ctx)
	return s.GetShipment(ctx, id)
}

func (s *Service) ShipmentAction(ctx context.Context, id model.ID, action string, userID model.ID) (*model.Shipment, error) {
	if action == "receive" {
		return nil, errors.New("客户签收需填写签收回单，请使用签收确认功能")
	}
	newStatus, ok := shipmentActionToStatus[action]
	if !ok {
		return nil, errors.New("未知操作")
	}
	return s.Transition(ctx, id, newStatus, userID)
}

type ConfirmDeliveryReceiptInput struct {
	SignerName        string
	SignerPhone       string
	SignerRole        string
	SignMethod        string
	ReceivedQuantity  float64
	ExceptionQuantity float64
	PackageCount      int
	CargoCondition    string
	ExceptionReason   string
	SignLocation      string
	ProofURL          string
	AttachmentURL     string
	Remark            string
	UserID            model.ID
}

func (s *Service) ConfirmDelivery(ctx context.Context, id model.ID, signerName string, userID model.ID) (*model.DeliveryReceipt, error) {
	return s.ConfirmDeliveryReceipt(ctx, id, ConfirmDeliveryReceiptInput{
		SignerName:     signerName,
		SignMethod:     "manual",
		CargoCondition: "intact",
		UserID:         userID,
	})
}

func (s *Service) ConfirmDeliveryReceipt(ctx context.Context, id model.ID, in ConfirmDeliveryReceiptInput) (*model.DeliveryReceipt, error) {
	if in.SignerName == "" {
		return nil, errors.New("签收人不能为空")
	}
	ship, err := s.GetShipment(ctx, id)
	if err != nil {
		return nil, err
	}
	if ship.Status != "delivered" && ship.Status != "in_transit" && ship.Status != "shipped" {
		return nil, errors.New("仅已发运、运输中或已送达的发货单可办理签收")
	}
	var activeCount int64
	if err := s.db.WithContext(ctx).Model(&model.DeliveryReceipt{}).
		Where("shipment_id = ? AND status <> ?", id, "voided").
		Count(&activeCount).Error; err != nil {
		return nil, err
	}
	if activeCount > 0 {
		return nil, errors.New("该发货单已存在有效签收回单")
	}
	receiptNo, err := docno.Sequential(ctx, s.db, settings.Prefix(ctx, s.db, "numbering.dr_prefix", "DR"), &model.DeliveryReceipt{}, "receipt_no")
	if err != nil {
		return nil, err
	}
	signMethod := in.SignMethod
	if signMethod == "" {
		signMethod = "manual"
	}
	cargoCondition := in.CargoCondition
	if cargoCondition == "" {
		cargoCondition = "intact"
	}
	status := "signed"
	if in.ExceptionQuantity > 0 || cargoCondition == "damaged" || cargoCondition == "shortage" || in.ExceptionReason != "" {
		status = "exception"
	}
	now := time.Now()
	var salesOrderID *model.ID
	var customerID *model.ID
	if ship.SalesOrderID != nil {
		salesOrderID = ship.SalesOrderID
	}
	if ship.SalesOrder != nil {
		customerID = &ship.SalesOrder.CustomerID
	}
	receipt := model.DeliveryReceipt{
		ID:                model.NewUUID(),
		ReceiptNo:         receiptNo,
		ShipmentID:        id,
		SalesOrderID:      salesOrderID,
		CustomerID:        customerID,
		CorrelationID:     ship.CorrelationID,
		ProjectID:         ship.ProjectID,
		BatchID:           ship.BatchID,
		Status:            status,
		SignMethod:        signMethod,
		SignerName:        in.SignerName,
		SignerPhone:       in.SignerPhone,
		SignerRole:        in.SignerRole,
		SignedAt:          now,
		ReceivedQuantity:  in.ReceivedQuantity,
		ExceptionQuantity: in.ExceptionQuantity,
		PackageCount:      in.PackageCount,
		CargoCondition:    cargoCondition,
		ExceptionReason:   in.ExceptionReason,
		SignLocation:      in.SignLocation,
		ProofURL:          in.ProofURL,
		AttachmentURL:     in.AttachmentURL,
		Remark:            in.Remark,
		CreatedBy:         &in.UserID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&receipt).Error; err != nil {
			return err
		}
		updates := map[string]interface{}{
			"status":         "received",
			"actual_arrival": now,
		}
		if in.ProofURL != "" {
			updates["delivery_proof_url"] = in.ProofURL
		}
		if err := tx.Model(&model.Shipment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Create(&model.ShipmentTrack{
			ID: model.NewUUID(), ShipmentID: id, Status: "received",
			Location: in.SignLocation, Description: "客户签收并生成回单 " + receiptNo, TrackedAt: now,
		}).Error
	}); err != nil {
		return nil, err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "DELIVERY_RECEIPT_CONFIRMED",
		AggregateType: "delivery_receipt",
		AggregateID:   receipt.ID,
		CorrelationID: &ship.CorrelationID,
		UserID:        &in.UserID,
		EventData:     receipt,
	})
	if status == "signed" && s.workflow != nil {
		_, _ = s.workflow.OnShipmentDelivered(ctx, id, in.UserID)
	}
	s.invalidateLogisticsCache(ctx)
	return s.GetDeliveryReceipt(ctx, receipt.ID)
}

func (s *Service) ListDeliveryReceipts(ctx context.Context, q query.Page) (*query.Result[model.DeliveryReceipt], error) {
	if s.cache == nil {
		return s.listDeliveryReceiptsDB(ctx, q)
	}
	key := cachekeys.DeliveryReceiptsList(q.Page, q.PageSize, q.Status, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.DeliveryReceipt]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listDeliveryReceiptsDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	return &result, err
}

func (s *Service) listDeliveryReceiptsDB(ctx context.Context, q query.Page) (*query.Result[model.DeliveryReceipt], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.DeliveryReceipt{}).
		Preload("Shipment").Preload("Customer")
	if q.Status != "" {
		dbq = dbq.Where("delivery_receipts.status = ?", q.Status)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Joins("LEFT JOIN shipments ON shipments.id = delivery_receipts.shipment_id").
			Where("delivery_receipts.receipt_no LIKE ? OR delivery_receipts.signer_name LIKE ? OR shipments.shipment_no LIKE ?", like, like, like)
	}
	if q.BatchID != "" {
		dbq = dbq.Where("delivery_receipts.batch_id = ?", q.BatchID)
	} else if q.ProjectID != "" {
		dbq = dbq.Where("delivery_receipts.project_id = ? OR delivery_receipts.correlation_id = ?", q.ProjectID, q.ProjectID)
	} else if q.CorrelationID != "" {
		dbq = dbq.Where("delivery_receipts.correlation_id = ?", q.CorrelationID)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.DeliveryReceipt
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("delivery_receipts.signed_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.DeliveryReceipt]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetDeliveryReceipt(ctx context.Context, id model.ID) (*model.DeliveryReceipt, error) {
	var receipt model.DeliveryReceipt
	err := s.db.WithContext(ctx).
		Preload("Shipment").Preload("Shipment.SalesOrder").Preload("Shipment.SalesOrder.Customer").
		Preload("Customer").
		First(&receipt, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &receipt, nil
}

func (s *Service) VoidDeliveryReceipt(ctx context.Context, id model.ID, reason string, userID model.ID) (*model.DeliveryReceipt, error) {
	receipt, err := s.GetDeliveryReceipt(ctx, id)
	if err != nil {
		return nil, err
	}
	if receipt.Status == "voided" {
		return receipt, nil
	}
	if err := s.db.WithContext(ctx).Model(&model.DeliveryReceipt{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status": "voided",
		"remark": "作废原因: " + reason,
	}).Error; err != nil {
		return nil, err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "DELIVERY_RECEIPT_VOIDED",
		AggregateType: "delivery_receipt",
		AggregateID:   id,
		CorrelationID: &receipt.CorrelationID,
		UserID:        &userID,
		EventData:     map[string]string{"reason": reason},
	})
	s.invalidateLogisticsCache(ctx)
	return s.GetDeliveryReceipt(ctx, id)
}

func (s *Service) addTrack(ctx context.Context, shipmentID model.ID, status, location string) error {
	return s.db.WithContext(ctx).Create(&model.ShipmentTrack{
		ID: model.NewUUID(), ShipmentID: shipmentID, Status: status,
		Location: location, TrackedAt: time.Now(),
	}).Error
}

func canTransition(from, to string) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

func (s *Service) generateNo(ctx context.Context, prefix string) (string, error) {
	return docno.Sequential(ctx, s.db, prefix, &model.Shipment{}, "shipment_no")
}

// ListCustomers 客户列表
func (s *Service) ListCustomers(ctx context.Context, q query.Page) (*query.Result[model.Customer], error) {
	if s.cache == nil {
		return s.listCustomersDB(ctx, q)
	}
	key := cachekeys.CustomersList()
	var result query.Result[model.Customer]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listCustomersDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	return &result, err
}

func (s *Service) listCustomersDB(ctx context.Context, q query.Page) (*query.Result[model.Customer], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Customer{})
	searchTerm := q.Search
	if searchTerm == "" {
		searchTerm = q.Keyword
	}
	if searchTerm != "" {
		like := "%" + searchTerm + "%"
		dbq = dbq.Where("name LIKE ? OR code LIKE ? OR contact_name LIKE ? OR contact_phone LIKE ?", like, like, like, like)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Customer
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("code ASC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Customer]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// CreateCustomer 创建客户
func (s *Service) CreateCustomer(ctx context.Context, c *model.Customer) error {
	if c.ID.IsEmpty() {
		c.ID = model.ID(idgen.CustomerID())
	}
	if err := s.db.WithContext(ctx).Create(c).Error; err != nil {
		return err
	}
	s.invalidateLogisticsCache(ctx)
	return nil
}

func (s *Service) GetCustomer(ctx context.Context, id model.ID) (*model.Customer, error) {
	var c model.Customer
	if err := s.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (s *Service) UpdateCustomer(ctx context.Context, id model.ID, updates map[string]interface{}) (*model.Customer, error) {
	if _, err := s.GetCustomer(ctx, id); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&model.Customer{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateLogisticsCache(ctx)
	return s.GetCustomer(ctx, id)
}

func (s *Service) DeleteCustomer(ctx context.Context, id model.ID, userID *model.ID) error {
	customer, err := s.GetCustomer(ctx, id)
	if err != nil {
		return err
	}
	var activeOrders int64
	if err := s.db.WithContext(ctx).Model(&model.SalesOrder{}).
		Where("customer_id = ? AND status != ?", id, "cancelled").
		Count(&activeOrders).Error; err != nil {
		return errors.New("检查销售订单关联失败: " + err.Error())
	}
	if activeOrders > 0 {
		return errors.New("该客户存在非作废状态的销售订单，无法删除")
	}
	var refs int64
	if err := s.db.WithContext(ctx).Model(&model.Invoice{}).Where("customer_id = ?", id).Count(&refs).Error; err != nil {
		return errors.New("检查发票关联失败: " + err.Error())
	}
	if refs > 0 {
		return errors.New("该客户存在发票记录，无法删除")
	}
	// 检查现金收款记录
	var cashRefs int64
	if err := s.db.WithContext(ctx).Model(&model.CashReceipt{}).Where("counterparty_id = ?", id).Count(&cashRefs).Error; err != nil {
		return errors.New("检查收款记录关联失败: " + err.Error())
	}
	if cashRefs > 0 {
		return errors.New("该客户存在收款记录，无法删除")
	}
	if err := s.db.WithContext(ctx).Delete(&model.Customer{}, "id = ?", id).Error; err != nil {
		return err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CUSTOMER_DELETED",
		AggregateType: "customer",
		AggregateID:   id,
		UserID:        userID,
		EventData: map[string]interface{}{
			"code": customer.Code,
			"name": customer.Name,
		},
	})
	s.invalidateLogisticsCache(ctx)
	return nil
}

// CreateSalesOrderInput 创建销售订单
type CreateSalesOrderInput struct {
	CustomerID    model.ID
	ProjectID     *model.ID
	BatchID       *model.ID
	CorrelationID *model.ID
	Items         []struct {
		ProductID model.ID
		Quantity  int
		UnitPrice float64
	}
	UserID model.ID
}

// CreateSalesOrder 创建销售订单
func (s *Service) CreateSalesOrder(ctx context.Context, in CreateSalesOrderInput) (*model.SalesOrder, error) {
	corr := model.NewUUID()
	if in.CorrelationID != nil {
		corr = *in.CorrelationID
	} else if in.BatchID != nil || in.ProjectID != nil {
		if resolved, err := scopepkg.Resolve(ctx, s.db, in.ProjectID, in.BatchID); err == nil {
			corr = resolved.CorrelationID
		}
	}
	no, err := docno.Sequential(ctx, s.db, settings.Prefix(ctx, s.db, "numbering.so_prefix", "SO"), &model.SalesOrder{}, "sales_order_no")
	if err != nil {
		return nil, err
	}
	var total float64
	orderItems := make([]model.SalesOrderItem, 0, len(in.Items))
	for _, it := range in.Items {
		amt := float64(it.Quantity) * it.UnitPrice
		total += amt
		orderItems = append(orderItems, model.SalesOrderItem{
			ID: model.NewUUID(), ProductID: it.ProductID,
			Quantity: it.Quantity, UnitPrice: it.UnitPrice, Amount: amt,
		})
	}
	order := model.SalesOrder{
		ID: model.ID(idgen.SalesOrderID()), SalesOrderNo: no, CustomerID: in.CustomerID,
		ProjectID: in.ProjectID, BatchID: in.BatchID,
		CorrelationID: corr, Status: "draft", TotalAmount: total, CreatedBy: &in.UserID,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		if len(orderItems) == 0 {
			return nil
		}
		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		return tx.Create(&orderItems).Error
	})
	if err != nil {
		return nil, err
	}
	corrCopy := corr
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "SALES_ORDER_created",
		AggregateType: "sales_order",
		AggregateID:   order.ID,
		CorrelationID: &corrCopy,
		UserID:        &in.UserID,
		EventData:     map[string]string{"order_no": order.SalesOrderNo, "status": order.Status},
	})
	s.invalidateLogisticsCache(ctx)
	var result model.SalesOrder
	s.db.WithContext(ctx).Preload("Customer").Preload("Items").Preload("Items.Product").First(&result, "id = ?", order.ID)
	return &result, nil
}

func (s *Service) ListSalesOrders(ctx context.Context, q query.Page) (*query.Result[SalesOrderResponse], error) {
	if s.cache == nil {
		return s.listSalesOrdersDB(ctx, q)
	}
	key := cachekeys.SalesOrdersList(q.Page, q.PageSize, q.Status, q.Search, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[SalesOrderResponse]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listSalesOrdersDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Service) listSalesOrdersDB(ctx context.Context, q query.Page) (*query.Result[SalesOrderResponse], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.SalesOrder{}).Preload("Customer")
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.SalesOrder
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	// 填充可读字段
	responses := s.EnrichSalesOrders(items)
	return &query.Result[SalesOrderResponse]{Items: responses, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

type UpdateSalesOrderInput struct {
	Remark string
	Items  []struct {
		ProductID model.ID
		Quantity  int
		UnitPrice float64
	}
}

func (s *Service) UpdateSalesOrder(ctx context.Context, orderID model.ID, in UpdateSalesOrderInput) (*SalesOrderResponse, error) {
	order, err := s.GetSalesOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != "draft" {
		return nil, errors.New("仅草稿可编辑")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.SalesOrder{}).Where("id = ?", orderID).Update("remark", in.Remark).Error; err != nil {
			return err
		}
		if len(in.Items) > 0 {
			if err := tx.Where("order_id = ?", orderID).Delete(&model.SalesOrderItem{}).Error; err != nil {
				return err
			}
			var total float64
			items := make([]model.SalesOrderItem, 0, len(in.Items))
			for _, it := range in.Items {
				amt := float64(it.Quantity) * it.UnitPrice
				total += amt
				items = append(items, model.SalesOrderItem{
					ID: model.NewUUID(), OrderID: orderID, ProductID: it.ProductID,
					Quantity: it.Quantity, UnitPrice: it.UnitPrice, Amount: amt,
				})
			}
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
			if err := tx.Model(&model.SalesOrder{}).Where("id = ?", orderID).Update("total_amount", total).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateLogisticsCache(ctx)
	return s.GetSalesOrder(ctx, orderID)
}

func (s *Service) DeleteSalesOrder(ctx context.Context, orderID model.ID) error {
	order, err := s.GetSalesOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != "draft" {
		return errors.New("仅草稿可删除")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("order_id = ?", orderID).Delete(&model.SalesOrderItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.SalesOrder{}, "id = ?", orderID).Error
	})
	if err != nil {
		return err
	}
	s.invalidateLogisticsCache(ctx)
	return nil
}

func (s *Service) GetSalesOrder(ctx context.Context, id model.ID) (*SalesOrderResponse, error) {
	var order model.SalesOrder
	err := s.db.WithContext(ctx).
		Preload("Customer").
		Preload("Items").
		Preload("Items.Product").
		First(&order, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.EnrichSalesOrderResponse(&order), nil
}

func (s *Service) TransitionSalesOrder(ctx context.Context, orderID model.ID, action string, userID model.ID) (*SalesOrderResponse, error) {
	newStatus, ok := salesorder.ActionToStatus(action)
	if !ok {
		return nil, errors.New("未知操作")
	}
	order, err := s.GetSalesOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if !s.states.CanTransition(ctx, "sales_order", order.Status, newStatus, salesorder.CanTransition) {
		return nil, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, order.Status, newStatus)
	}
	if err := s.db.WithContext(ctx).Model(&model.SalesOrder{}).Where("id = ?", orderID).Update("status", newStatus).Error; err != nil {
		return nil, err
	}
	corr := order.CorrelationID
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "SALES_ORDER_" + newStatus,
		AggregateType: "sales_order",
		AggregateID:   orderID,
		CorrelationID: &corr,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"from": order.Status,
			"to":   newStatus,
		},
	})
	if s.approval != nil {
		_ = s.approval.Record(ctx, approval.RecordInput{
			EntityType: "sales_order",
			EntityID:   orderID,
			Action:     action,
			FromStatus: order.Status,
			ToStatus:   newStatus,
			ActorID:    userID,
		})
	}
	s.invalidateLogisticsCache(ctx)
	if newStatus == "confirmed" && s.contract != nil {
		if fullOrder, err := s.GetSalesOrder(ctx, orderID); err == nil {
			_ = s.contract.EnsureFromSalesOrder(ctx, &fullOrder.SalesOrder, userID)
		}
	}
	return s.GetSalesOrder(ctx, orderID)
}
