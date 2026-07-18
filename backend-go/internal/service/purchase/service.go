package purchase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	domain "github.com/manufacturing-base/backend-go/internal/domain/purchase"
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
var ErrInvalidState = errors.New("状态不允许此操作")

type Service struct {
	db       *gorm.DB
	trace    *trace.Service
	workflow *workflow.Service
	cache    *cache.Cache
	approval *approval.Service
	contract *contract.Service
	states   *stateguard.Guard
	meta     *MaterialMetaService
}

func NewService(db *gorm.DB, traceSvc *trace.Service, wf *workflow.Service, c *cache.Cache, approvalSvc *approval.Service) *Service {
	return &Service{
		db:       db,
		trace:    traceSvc,
		workflow: wf,
		cache:    c,
		approval: approvalSvc,
		meta:     NewMaterialMetaService(db),
	}
}

func (s *Service) SetContractService(cs *contract.Service) {
	s.contract = cs
}

func (s *Service) SetStateGuard(g *stateguard.Guard) {
	s.states = g
}

// MaterialMeta 获取物料元数据服务（分类/最近/收藏）
func (s *Service) MaterialMeta() *MaterialMetaService {
	if s.meta == nil {
		s.meta = NewMaterialMetaService(s.db)
	}
	return s.meta
}

func (s *Service) invalidatePurchaseCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.PurchaseInvalidate()...)
}

type PageQuery struct {
	Page          int
	PageSize      int
	Search        string
	Status        string
	Category      string
	ProjectID     string
	ProjectCode   string
	BatchID       string
	CorrelationID string
}

type PageResult[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

type CreateOrderInput struct {
	SupplierID   model.ID
	ProjectID    *model.ID
	BatchID      *model.ID
	ExpectedDate *time.Time
	Remark       string
	Items        []CreateOrderItemInput
	UserID       model.ID
}

type CreateOrderItemInput struct {
	MaterialID model.ID
	Quantity   float64
	UnitPrice  float64
	LotNo      string
}

func (s *Service) ListSuppliers(ctx context.Context, q PageQuery) (*PageResult[model.Supplier], error) {
	if s.cache == nil {
		return s.listSuppliersDB(ctx, q)
	}
	key := cachekeys.SuppliersList(q.Page, q.PageSize, q.Search)
	var result PageResult[model.Supplier]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listSuppliersDB(ctx, q)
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

func (s *Service) listSuppliersDB(ctx context.Context, q PageQuery) (*PageResult[model.Supplier], error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
	dbq := s.db.WithContext(ctx).Model(&model.Supplier{})
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Where("name LIKE ? OR code LIKE ?", like, like)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Supplier
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &PageResult[model.Supplier]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) CreateSupplier(ctx context.Context, sup *model.Supplier) error {
	if sup.ID.IsEmpty() {
		sup.ID = model.ID(idgen.SupplierID())
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(sup).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "SUPPLIER_CREATED",
				AggregateType: "supplier",
				AggregateID:   sup.ID,
				EventData:     sup,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidatePurchaseCache(ctx)
	return nil
}

func (s *Service) GetSupplier(ctx context.Context, id model.ID) (*model.Supplier, error) {
	var sup model.Supplier
	if err := s.db.WithContext(ctx).First(&sup, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &sup, nil
}

func (s *Service) UpdateSupplier(ctx context.Context, id model.ID, updates map[string]interface{}) (*model.Supplier, error) {
	oldSupplier, err := s.GetSupplier(ctx, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Supplier{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "SUPPLIER_UPDATED",
				AggregateType: "supplier",
				AggregateID:   id,
				EventData:     map[string]interface{}{"old": oldSupplier, "updates": updates},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidatePurchaseCache(ctx)
	return s.GetSupplier(ctx, id)
}

func (s *Service) DeleteSupplier(ctx context.Context, id model.ID) error {
	oldSupplier, err := s.GetSupplier(ctx, id)
	if err != nil {
		return err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.Supplier{}, "id = ?", id).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "SUPPLIER_DELETED",
				AggregateType: "supplier",
				AggregateID:   id,
				EventData:     oldSupplier,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidatePurchaseCache(ctx)
	return nil
}

func (s *Service) ListMaterials(ctx context.Context, q PageQuery) (*PageResult[model.Material], error) {
	if s.cache == nil {
		return s.listMaterialsDB(ctx, q)
	}
	key := cachekeys.MaterialsList(q.Page, q.PageSize, q.Search)
	var result PageResult[model.Material]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listMaterialsDB(ctx, q)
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

func (s *Service) listMaterialsDB(ctx context.Context, q PageQuery) (*PageResult[model.Material], error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 1000 {
		q.PageSize = 50
	}
	dbq := s.db.WithContext(ctx).Model(&model.Material{})
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Where("name LIKE ? OR code LIKE ? OR spec LIKE ?", like, like, like)
	}
	if q.Category != "" {
		dbq = dbq.Where("category = ?", q.Category)
	}
	if q.ProjectID != "" || q.BatchID != "" || q.CorrelationID != "" {
		scope := query.ResolveScope(ctx, s.db, q.ProjectID, q.ProjectCode, q.BatchID, q.CorrelationID)
		if scope.ProjectID != "" {
			dbq = dbq.Where("JSON_UNQUOTE(JSON_EXTRACT(custom_fields,'$.project_id')) = ? OR JSON_UNQUOTE(JSON_EXTRACT(custom_fields,'$.project_id')) IS NULL", scope.ProjectID)
		}
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Material
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("category ASC, code ASC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &PageResult[model.Material]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetMaterial(ctx context.Context, id model.ID) (*model.Material, error) {
	var m model.Material
	if err := s.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (s *Service) CreateMaterial(ctx context.Context, m *model.Material) error {
	if m.Code == "" || m.Name == "" {
		return errors.New("编码和名称必填")
	}
	if m.Unit == "" {
		m.Unit = "pcs"
	}
	if m.CustomFields == "" {
		m.CustomFields = "{}"
	}
	if m.Model3D == "" {
		m.Model3D = "{}"
	}
	if m.ID.IsEmpty() {
		m.ID = model.ID(idgen.MaterialID())
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "MATERIAL_CREATED",
				AggregateType: "material",
				AggregateID:   m.ID,
				EventData:     m,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidatePurchaseCache(ctx)
	return nil
}

func (s *Service) UpdateMaterial(ctx context.Context, id model.ID, updates map[string]interface{}) (*model.Material, error) {
	oldMaterial, err := s.GetMaterial(ctx, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Material{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "MATERIAL_UPDATED",
				AggregateType: "material",
				AggregateID:   id,
				EventData:     map[string]interface{}{"old": oldMaterial, "updates": updates},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidatePurchaseCache(ctx)
	return s.GetMaterial(ctx, id)
}

func (s *Service) DeleteMaterial(ctx context.Context, id model.ID) error {
	oldMaterial, err := s.GetMaterial(ctx, id)
	if err != nil {
		return err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.Material{}, "id = ?", id)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if res.Error != nil {
			return res.Error
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "MATERIAL_DELETED",
				AggregateType: "material",
				AggregateID:   id,
				EventData:     oldMaterial,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidatePurchaseCache(ctx)
	return nil
}

func (s *Service) ListOrders(ctx context.Context, q PageQuery) (*PageResult[model.PurchaseOrder], error) {
	if s.cache == nil {
		return s.listOrdersDB(ctx, q)
	}
	key := cachekeys.PurchaseOrdersList(q.Page, q.PageSize, q.Status, q.Search, q.ProjectID, q.BatchID, q.CorrelationID)
	var result PageResult[model.PurchaseOrder]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listOrdersDB(ctx, q)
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

func (s *Service) listOrdersDB(ctx context.Context, q PageQuery) (*PageResult[model.PurchaseOrder], error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
	dbq := s.db.WithContext(ctx).Model(&model.PurchaseOrder{}).Preload("Supplier")
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Where("purchase_order_no LIKE ?", like)
	}
	dbq = query.ApplyScope(dbq, query.ResolveScope(ctx, s.db, q.ProjectID, q.ProjectCode, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.PurchaseOrder
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &PageResult[model.PurchaseOrder]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetOrder(ctx context.Context, id model.ID) (*model.PurchaseOrder, error) {
	var order model.PurchaseOrder
	err := s.db.WithContext(ctx).
		Preload("Supplier").
		Preload("Items").
		Preload("Items.Material").
		First(&order, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (s *Service) CreateOrder(ctx context.Context, in CreateOrderInput) (*model.PurchaseOrder, error) {
	if len(in.Items) == 0 {
		return nil, errors.New("订单明细不能为空")
	}

	resolved, err := scopepkg.Resolve(ctx, s.db, in.ProjectID, in.BatchID)
	if err != nil {
		return nil, err
	}
	correlationID := resolved.CorrelationID
	orderNo, err := s.generateOrderNo(ctx)
	if err != nil {
		return nil, err
	}

	var total float64
	items := make([]model.PurchaseOrderItem, 0, len(in.Items))
	for _, it := range in.Items {
		amount := it.Quantity * it.UnitPrice
		total += amount
		items = append(items, model.PurchaseOrderItem{
			ID:         model.NewUUID(),
			MaterialID: it.MaterialID,
			Quantity:   it.Quantity,
			UnitPrice:  it.UnitPrice,
			Amount:     amount,
			LotNo:      it.LotNo,
		})
	}

	order := model.PurchaseOrder{
		ID:              model.ID(idgen.PurchaseOrderID()),
		PurchaseOrderNo: orderNo,
		SupplierID:      in.SupplierID,
		CorrelationID:   correlationID,
		ProjectID:       resolved.ProjectID,
		BatchID:         resolved.BatchID,
		Status:          "draft",
		OrderDate:       time.Now(),
		ExpectedDate:    in.ExpectedDate,
		TotalAmount:     total,
		Currency:        "CNY",
		Remark:          in.Remark,
		CreatedBy:       &in.UserID,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "PURCHASE_ORDER_CREATED",
			AggregateType: "purchase_order",
			AggregateID:   order.ID,
			CorrelationID: &correlationID,
			UserID:        &in.UserID,
			EventData:     order,
		})
	})
	if err != nil {
		return nil, err
	}
	s.invalidatePurchaseCache(ctx)
	return s.GetOrder(ctx, order.ID)
}

type UpdateOrderInput struct {
	Remark       string
	ExpectedDate *time.Time
	Items        []CreateOrderItemInput
}

func (s *Service) UpdateOrder(ctx context.Context, orderID model.ID, in UpdateOrderInput) (*model.PurchaseOrder, error) {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != "draft" && order.Status != "rejected" {
		return nil, ErrInvalidState
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{"remark": in.Remark}
		if in.ExpectedDate != nil {
			updates["expected_date"] = in.ExpectedDate
		}
		if err := tx.Model(&model.PurchaseOrder{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
			return err
		}
		if len(in.Items) > 0 {
			if err := tx.Where("order_id = ?", orderID).Delete(&model.PurchaseOrderItem{}).Error; err != nil {
				return err
			}
			var total float64
			items := make([]model.PurchaseOrderItem, 0, len(in.Items))
			for _, it := range in.Items {
				amount := it.Quantity * it.UnitPrice
				total += amount
				items = append(items, model.PurchaseOrderItem{
					ID: model.NewUUID(), OrderID: orderID, MaterialID: it.MaterialID,
					Quantity: it.Quantity, UnitPrice: it.UnitPrice, Amount: amount, LotNo: it.LotNo,
				})
			}
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
			if err := tx.Model(&model.PurchaseOrder{}).Where("id = ?", orderID).Update("total_amount", total).Error; err != nil {
				return err
			}
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PURCHASE_ORDER_UPDATED",
				AggregateType: "purchase_order",
				AggregateID:   orderID,
				CorrelationID: &order.CorrelationID,
				EventData:     map[string]interface{}{"old": order, "input": in},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidatePurchaseCache(ctx)
	return s.GetOrder(ctx, orderID)
}

func (s *Service) ReviseOrder(ctx context.Context, orderID model.ID, reason string) (*model.PurchaseOrder, error) {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{"submitted": true, "approved": true, "rejected": true, "shipped": true}
	if !allowed[order.Status] {
		return nil, ErrInvalidState
	}
	remark := order.Remark
	if reason != "" {
		if remark != "" {
			remark += " | "
		}
		remark += "修正: " + reason
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(order).Updates(map[string]interface{}{
			"status": "draft", "remark": remark,
		}).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PURCHASE_ORDER_REVISED",
				AggregateType: "purchase_order",
				AggregateID:   orderID,
				CorrelationID: &order.CorrelationID,
				EventData:     map[string]interface{}{"from_status": order.Status, "to_status": "draft", "reason": reason},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidatePurchaseCache(ctx)
	return s.GetOrder(ctx, orderID)
}

func (s *Service) DeleteOrder(ctx context.Context, orderID model.ID) error {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != "draft" {
		return ErrInvalidState
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("order_id = ?", orderID).Delete(&model.PurchaseOrderItem{}).Error; err != nil {
			return err
		}
		res := tx.Delete(&model.PurchaseOrder{}, "id = ?", orderID)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if res.Error != nil {
			return res.Error
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PURCHASE_ORDER_DELETED",
				AggregateType: "purchase_order",
				AggregateID:   orderID,
				CorrelationID: &order.CorrelationID,
				EventData:     order,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidatePurchaseCache(ctx)
	return nil
}

func (s *Service) Transition(ctx context.Context, orderID model.ID, action string, userID model.ID) (*model.PurchaseOrder, error) {
	newStatus, ok := domain.ActionToStatus(action)
	if !ok {
		return nil, errors.New("未知操作")
	}

	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if !s.states.CanTransition(ctx, "purchase_order", order.Status, newStatus, domain.CanTransition) {
		return nil, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, order.Status, newStatus)
	}

	updates := map[string]interface{}{"status": newStatus}
	if newStatus == "approved" {
		now := time.Now()
		updates["approved_by"] = userID
		updates["approved_at"] = now
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.PurchaseOrder{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "PURCHASE_ORDER_" + newStatus,
			AggregateType: "purchase_order",
			AggregateID:   orderID,
			CorrelationID: &order.CorrelationID,
			UserID:        &userID,
			EventData: map[string]interface{}{
				"from": order.Status,
				"to":   newStatus,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	if s.approval != nil {
		_ = s.approval.Record(ctx, approval.RecordInput{
			EntityType: "purchase_order",
			EntityID:   orderID,
			Action:     action,
			FromStatus: order.Status,
			ToStatus:   newStatus,
			ActorID:    userID,
		})
	}
	s.invalidatePurchaseCache(ctx)
	if newStatus == "approved" && s.contract != nil {
		if fullOrder, err := s.GetOrder(ctx, orderID); err == nil {
			_ = s.contract.EnsureFromPurchaseOrder(ctx, fullOrder, userID)
		}
	}
	if newStatus == "received" && s.workflow != nil {
		_ = s.workflow.OnPurchaseReceived(ctx, orderID, userID)
	}
	return s.GetOrder(ctx, orderID)
}

func (s *Service) GetTrace(ctx context.Context, orderID model.ID) ([]model.TraceabilityEvent, error) {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return s.trace.ByCorrelation(ctx, order.CorrelationID)
}

func (s *Service) generateOrderNo(ctx context.Context) (string, error) {
	prefix := settings.Prefix(ctx, s.db, "numbering.po_prefix", "PO")
	return docno.Sequential(ctx, s.db, prefix, &model.PurchaseOrder{}, "purchase_order_no")
}
