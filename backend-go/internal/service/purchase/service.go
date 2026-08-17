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

// PurchaseOrderResponse 增强的采购订单响应结构
type PurchaseOrderResponse struct {
	model.PurchaseOrder
	// 预填充的可读字段名称
	SupplierName  string `json:"supplier_name,omitempty"`   // 供应商名称
	ProjectName   string `json:"project_name,omitempty"`   // 项目名称
	BatchName     string `json:"batch_name,omitempty"`     // 批次名称
	CreatorName   string `json:"creator_name,omitempty"`   // 创建人名称
	MaterialNames string `json:"material_names,omitempty"`  // 物料名称列表
}

// SupplierResponse 增强的供应商响应结构
type SupplierResponse struct {
	model.Supplier
	// 预填充的可读字段
	ProjectCount int64 `json:"project_count,omitempty"` // 关联项目数量
}

// MaterialResponse 增强的物料响应结构
type MaterialResponse struct {
	model.Material
	// 预填充的可读字段
	CategoryName string `json:"category_name,omitempty"` // 分类名称
	UnitName    string `json:"unit_name,omitempty"`     // 单位名称
}

// EnrichPurchaseOrderResponse 将 PurchaseOrder 转换为 PurchaseOrderResponse，填充可读字段
func (s *Service) EnrichPurchaseOrderResponse(po *model.PurchaseOrder) *PurchaseOrderResponse {
	resp := &PurchaseOrderResponse{PurchaseOrder: *po}

	// 填充供应商名称（从预加载的关联获取）
	if po.Supplier != nil && po.Supplier.Name != "" {
		resp.SupplierName = po.Supplier.Name
	}

	// 填充项目名称
	if po.ProjectID != nil {
		var project model.Project
		if err := s.db.Select("name").First(&project, "id = ?", po.ProjectID).Error; err == nil {
			resp.ProjectName = project.Name
		}
	}

	// 填充批次名称
	if po.BatchID != nil {
		var batch model.GoodsBatch
		if err := s.db.Select("lot_no").First(&batch, "id = ?", po.BatchID).Error; err == nil {
			resp.BatchName = batch.LotNo
		}
	}

	// 填充创建人名称
	if po.CreatedBy != nil {
		var user model.User
		if err := s.db.Select("display_name").First(&user, "id = ?", po.CreatedBy).Error; err == nil {
			resp.CreatorName = user.DisplayName
		}
	}

	// 填充物料名称列表
	if len(po.Items) > 0 {
		names := make([]string, 0, len(po.Items))
		for _, item := range po.Items {
			if item.Material != nil && item.Material.Name != "" {
				names = append(names, item.Material.Name)
			}
		}
		if len(names) > 0 {
			resp.MaterialNames = joinStrings(names, ", ")
		}
	}

	return resp
}

// EnrichPurchaseOrders 批量填充采购订单的可读字段
func (s *Service) EnrichPurchaseOrders(orders []model.PurchaseOrder) []PurchaseOrderResponse {
	responses := make([]PurchaseOrderResponse, len(orders))
	for i := range orders {
		responses[i] = *s.EnrichPurchaseOrderResponse(&orders[i])
	}
	return responses
}

// EnrichSupplierResponse 填充供应商的可读字段
func (s *Service) EnrichSupplierResponse(supplier *model.Supplier) *SupplierResponse {
	resp := &SupplierResponse{Supplier: *supplier}
	// 统计关联项目数量
	s.db.Model(&model.Project{}).Where("supplier_id = ?", supplier.ID).Count(&resp.ProjectCount)
	return resp
}

// EnrichMaterialResponse 填充物料的可读字段
func (s *Service) EnrichMaterialResponse(material *model.Material) *MaterialResponse {
	resp := &MaterialResponse{Material: *material}
	// 分类名称直接使用 Category 字段
	if material.Category != "" {
		resp.CategoryName = material.Category
	}
	// 单位名称直接使用 Unit 字段
	if material.Unit != "" {
		resp.UnitName = material.Unit
	}
	return resp
}

// joinStrings 辅助函数，连接字符串切片
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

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

func (s *Service) ListOrders(ctx context.Context, q PageQuery) (*PageResult[PurchaseOrderResponse], error) {
	if s.cache == nil {
		return s.listOrdersDB(ctx, q)
	}
	key := cachekeys.PurchaseOrdersList(q.Page, q.PageSize, q.Status, q.Search, q.ProjectID, q.BatchID, q.CorrelationID)
	var result PageResult[PurchaseOrderResponse]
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

func (s *Service) listOrdersDB(ctx context.Context, q PageQuery) (*PageResult[PurchaseOrderResponse], error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
	dbq := s.db.WithContext(ctx).Model(&model.PurchaseOrder{}).Preload("Supplier").Preload("Items").Preload("Items.Material")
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
	// 填充可读字段
	responses := s.EnrichPurchaseOrders(items)
	return &PageResult[PurchaseOrderResponse]{Items: responses, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetOrder(ctx context.Context, id model.ID) (*PurchaseOrderResponse, error) {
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
	return s.EnrichPurchaseOrderResponse(&order), nil
}

func (s *Service) CreateOrder(ctx context.Context, in CreateOrderInput) (*PurchaseOrderResponse, error) {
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

func (s *Service) UpdateOrder(ctx context.Context, orderID model.ID, in UpdateOrderInput) (*PurchaseOrderResponse, error) {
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

func (s *Service) ReviseOrder(ctx context.Context, orderID model.ID, reason string) (*PurchaseOrderResponse, error) {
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

func (s *Service) Transition(ctx context.Context, orderID model.ID, action string, userID model.ID) (*PurchaseOrderResponse, error) {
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
			_ = s.contract.EnsureFromPurchaseOrder(ctx, &fullOrder.PurchaseOrder, userID)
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

// =============== Purchase Order Item 独立 CRUD ===============

// ListOrderItems 列出某订单的所有明细
func (s *Service) ListOrderItems(ctx context.Context, orderID model.ID) ([]model.PurchaseOrderItem, error) {
	var items []model.PurchaseOrderItem
	err := s.db.WithContext(ctx).Preload("Material").
		Where("order_id = ?", orderID).
		Order("created_at ASC").
		Find(&items).Error
	return items, err
}

// GetOrderItem 获取单个明细
func (s *Service) GetOrderItem(ctx context.Context, itemID model.ID) (*model.PurchaseOrderItem, error) {
	var item model.PurchaseOrderItem
	err := s.db.WithContext(ctx).Preload("Material").
		Where("id = ?", itemID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateOrderItem 单条新增订单明细
func (s *Service) CreateOrderItem(ctx context.Context, in *model.PurchaseOrderItem) error {
	if in.ID.IsEmpty() {
		in.ID = model.NewUUID()
	}
	if in.OrderID.IsEmpty() {
		return errors.New("必须指定 order_id")
	}
	if in.MaterialID.IsEmpty() {
		return errors.New("必须指定 material_id")
	}
	if in.Quantity <= 0 {
		return errors.New("数量必须大于 0")
	}
	if in.UnitPrice < 0 {
		return errors.New("单价不能为负")
	}
	in.Amount = in.Quantity * in.UnitPrice
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(in).Error; err != nil {
			return err
		}
		// 重新汇总金额
		return s.recalcOrderTotal(ctx, tx, in.OrderID)
	})
}

// UpdateOrderItem 更新订单明细
func (s *Service) UpdateOrderItem(ctx context.Context, itemID model.ID, in *model.PurchaseOrderItem) (*model.PurchaseOrderItem, error) {
	var item model.PurchaseOrderItem
	if err := s.db.WithContext(ctx).Where("id = ?", itemID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.MaterialID != "" && in.MaterialID != item.MaterialID {
		updates["material_id"] = in.MaterialID
	}
	if in.Quantity > 0 {
		updates["quantity"] = in.Quantity
	}
	if in.UnitPrice >= 0 {
		updates["unit_price"] = in.UnitPrice
	}
	if in.LotNo != "" {
		updates["lot_no"] = in.LotNo
	}
	if in.ExpectedDate != nil {
		updates["expected_date"] = in.ExpectedDate
	}
	// 重算 amount
	if q, ok := updates["quantity"]; ok {
		updates["amount"] = q.(float64) * in.UnitPrice
	} else if p, ok := updates["unit_price"]; ok {
		updates["amount"] = item.Quantity * p.(float64)
	}
	if len(updates) == 0 {
		return &item, nil
	}
	if err := s.db.WithContext(ctx).Model(&model.PurchaseOrderItem{}).
		Where("id = ?", itemID).Updates(updates).Error; err != nil {
		return nil, err
	}
	if err := s.recalcOrderTotal(ctx, s.db, item.OrderID); err != nil {
		return nil, err
	}
	return s.GetOrderItem(ctx, itemID)
}

// DeleteOrderItem 删除订单明细
func (s *Service) DeleteOrderItem(ctx context.Context, itemID model.ID) error {
	var item model.PurchaseOrderItem
	if err := s.db.WithContext(ctx).Where("id = ?", itemID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", itemID).Delete(&model.PurchaseOrderItem{}).Error; err != nil {
			return err
		}
		return s.recalcOrderTotal(ctx, tx, item.OrderID)
	})
}

func (s *Service) recalcOrderTotal(ctx context.Context, tx *gorm.DB, orderID model.ID) error {
	var total float64
	if err := tx.Model(&model.PurchaseOrderItem{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("order_id = ?", orderID).
		Scan(&total).Error; err != nil {
		return err
	}
	return tx.Model(&model.PurchaseOrder{}).
		Where("id = ?", orderID).
		Update("total_amount", total).Error
}

// BatchReceiveItems 收货:批量更新明细的已收数量(简化版)
func (s *Service) BatchReceiveItems(ctx context.Context, orderID model.ID, receipts map[model.ID]float64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for itemID, qty := range receipts {
			if qty <= 0 {
				continue
			}
			res := tx.Model(&model.PurchaseOrderItem{}).
				Where("id = ? AND order_id = ?", itemID, orderID).
				UpdateColumn("received_qty", gorm.Expr("COALESCE(received_qty, 0) + ?", qty))
			if res.Error != nil {
				return res.Error
			}
		}
		return nil
	})
}
