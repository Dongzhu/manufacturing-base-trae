// Package search 提供全局聚合搜索能力。
//
// 设计目标：覆盖业务侧所有"高频可搜索"实体——项目、合同、表单（现场单据）、
// 批次、采购订单、生产订单、销售订单、发货单、签收回单、发票、客户、供应商、
// 物料/产品；同时支持精确（exact）与模糊（默认 LIKE）匹配，并允许按字段过滤
// 与按实体类型（types）裁剪结果集。
package search

import (
	"context"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// Service 全局搜索服务
type Service struct {
	db *gorm.DB
}

// NewService 创建全局搜索服务实例
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Hit 单条搜索命中结果
type Hit struct {
	Type        string                 `json:"type"`              // 实体类型
	ID          string                 `json:"id"`                // 实体主键
	Title       string                 `json:"title"`             // 主标题（编号 + 名称等）
	Subtitle    string                 `json:"subtitle,omitempty"`// 副标题（业务说明）
	Code        string                 `json:"code,omitempty"`    // 编号
	Status      string                 `json:"status,omitempty"`  // 状态
	ProjectID   string                 `json:"project_id,omitempty"`
	BatchID     string                 `json:"batch_id,omitempty"`
	CorrelationID string               `json:"correlation_id,omitempty"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
}

// Query 全局搜索请求
type Query struct {
	Keyword string   // 关键词
	Exact   bool     // 是否精确匹配（false 时使用 LIKE %keyword%）
	Types   []string // 限定实体类型（为空时返回全部类型）；可选值见下面常量
	Field   string   // 限定字段，例如 code/name/contract_no/field_doc_no/...；为空时跨所有字段
	Limit   int      // 每个实体类型最多返回数（默认 5）
}

// 实体类型常量
const (
	TypeProject         = "project"
	TypeContract        = "contract"
	TypeFieldDocument   = "field_document"
	TypeBatch           = "batch"
	TypePurchaseOrder   = "purchase_order"
	TypeProductionOrder = "production_order"
	TypeSalesOrder      = "sales_order"
	TypeShipment        = "shipment"
	TypeDeliveryReceipt = "delivery_receipt"
	TypeInvoice         = "invoice"
	TypeCustomer        = "customer"
	TypeSupplier        = "supplier"
	TypeMaterial        = "material"
	TypeProduct         = "product"
	TypeCorrelation     = "correlation"
)

// allTypes 默认搜索的全部实体类型
var allTypes = []string{
	TypeProject, TypeContract, TypeFieldDocument, TypeBatch,
	TypePurchaseOrder, TypeProductionOrder, TypeSalesOrder,
	TypeShipment, TypeDeliveryReceipt, TypeInvoice,
	TypeCustomer, TypeSupplier, TypeMaterial, TypeProduct,
	TypeCorrelation,
}

// typeAliases 实体类型别名映射，便于前端传中文/复数等
var typeAliases = map[string]string{
	"projects":           TypeProject,
	"项目":                 TypeProject,
	"contracts":          TypeContract,
	"合同":                 TypeContract,
	"form":               TypeFieldDocument,
	"forms":              TypeFieldDocument,
	"field":              TypeFieldDocument,
	"field_documents":    TypeFieldDocument,
	"表单":                 TypeFieldDocument,
	"现场单据":               TypeFieldDocument,
	"batches":            TypeBatch,
	"批次":                 TypeBatch,
	"purchase":           TypePurchaseOrder,
	"purchase_orders":    TypePurchaseOrder,
	"采购单":                TypePurchaseOrder,
	"production":         TypeProductionOrder,
	"production_orders":  TypeProductionOrder,
	"生产单":                TypeProductionOrder,
	"sales":              TypeSalesOrder,
	"sales_orders":       TypeSalesOrder,
	"销售单":                TypeSalesOrder,
	"shipments":          TypeShipment,
	"发货":                 TypeShipment,
	"发货单":                TypeShipment,
	"receipt":            TypeDeliveryReceipt,
	"delivery_receipts":  TypeDeliveryReceipt,
	"回单":                 TypeDeliveryReceipt,
	"invoices":           TypeInvoice,
	"发票":                 TypeInvoice,
	"customers":          TypeCustomer,
	"客户":                 TypeCustomer,
	"suppliers":          TypeSupplier,
	"供应商":                TypeSupplier,
	"materials":          TypeMaterial,
	"物料":                 TypeMaterial,
	"products":           TypeProduct,
	"产品":                 TypeProduct,
	"correlations":       TypeCorrelation,
	"链路":                 TypeCorrelation,
	"correlation_id":     TypeCorrelation,
}

func normalizeTypes(types []string) []string {
	if len(types) == 0 {
		return allTypes
	}
	seen := make(map[string]struct{}, len(types))
	out := make([]string, 0, len(types))
	for _, t := range types {
		key := strings.TrimSpace(strings.ToLower(t))
		if mapped, ok := typeAliases[key]; ok {
			key = mapped
		}
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	if len(out) == 0 {
		return allTypes
	}
	return out
}

// Search 执行全局聚合搜索；按实体类型分组返回。
func (s *Service) Search(ctx context.Context, q Query) (map[string][]Hit, error) {
	keyword := strings.TrimSpace(q.Keyword)
	result := make(map[string][]Hit)
	if keyword == "" {
		return result, nil
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 5
	}
	if limit > 50 {
		limit = 50
	}
	types := normalizeTypes(q.Types)
	for _, t := range types {
		hits, err := s.searchByType(ctx, t, keyword, q.Exact, q.Field, limit)
		if err != nil {
			return nil, err
		}
		if len(hits) > 0 {
			result[t] = hits
		}
	}
	return result, nil
}

// SearchFlat 执行全局聚合搜索并返回扁平列表（按命中度简单合并）。
func (s *Service) SearchFlat(ctx context.Context, q Query) ([]Hit, error) {
	grouped, err := s.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	// 按 allTypes 顺序拼接以稳定输出
	out := make([]Hit, 0, 32)
	for _, t := range allTypes {
		out = append(out, grouped[t]...)
	}
	return out, nil
}

func (s *Service) searchByType(ctx context.Context, t, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	switch t {
	case TypeProject:
		return s.searchProjects(ctx, keyword, exact, field, limit)
	case TypeContract:
		return s.searchContracts(ctx, keyword, exact, field, limit)
	case TypeFieldDocument:
		return s.searchFieldDocuments(ctx, keyword, exact, field, limit)
	case TypeBatch:
		return s.searchBatches(ctx, keyword, exact, field, limit)
	case TypePurchaseOrder:
		return s.searchPurchaseOrders(ctx, keyword, exact, field, limit)
	case TypeProductionOrder:
		return s.searchProductionOrders(ctx, keyword, exact, field, limit)
	case TypeSalesOrder:
		return s.searchSalesOrders(ctx, keyword, exact, field, limit)
	case TypeShipment:
		return s.searchShipments(ctx, keyword, exact, field, limit)
	case TypeDeliveryReceipt:
		return s.searchDeliveryReceipts(ctx, keyword, exact, field, limit)
	case TypeInvoice:
		return s.searchInvoices(ctx, keyword, exact, field, limit)
	case TypeCustomer:
		return s.searchCustomers(ctx, keyword, exact, field, limit)
	case TypeSupplier:
		return s.searchSuppliers(ctx, keyword, exact, field, limit)
	case TypeMaterial:
		return s.searchMaterials(ctx, keyword, exact, field, limit)
	case TypeProduct:
		return s.searchProducts(ctx, keyword, exact, field, limit)
	case TypeCorrelation:
		return s.searchCorrelations(ctx, keyword, exact, limit)
	}
	return nil, nil
}

// withMatch 在 dbq 上构造按字段精确/模糊匹配条件
//
//	cols: 候选列；exact 时使用 = ANY；否则 LIKE %k%
func withMatch(dbq *gorm.DB, keyword string, exact bool, field string, cols []string) *gorm.DB {
	if keyword == "" {
		return dbq
	}
	target := cols
	if field != "" {
		// 仅在指定列存在时生效
		matched := []string{}
		for _, c := range cols {
			if c == field {
				matched = append(matched, c)
				break
			}
		}
		if len(matched) > 0 {
			target = matched
		}
	}
	if exact {
		conds := make([]string, 0, len(target))
		args := make([]interface{}, 0, len(target))
		for _, c := range target {
			conds = append(conds, c+" = ?")
			args = append(args, keyword)
		}
		return dbq.Where("("+strings.Join(conds, " OR ")+")", args...)
	}
	like := "%" + keyword + "%"
	conds := make([]string, 0, len(target))
	args := make([]interface{}, 0, len(target))
	for _, c := range target {
		conds = append(conds, c+" LIKE ?")
		args = append(args, like)
	}
	return dbq.Where("("+strings.Join(conds, " OR ")+")", args...)
}

func (s *Service) searchProjects(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Project{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"code", "name", "id", "remark", "status", "current_stage"})
	var rows []model.Project
	if err := dbq.Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, p := range rows {
		hits = append(hits, Hit{
			Type:          TypeProject,
			ID:            string(p.ID),
			Title:         p.Code + " · " + p.Name,
			Subtitle:      p.Remark,
			Code:          p.Code,
			Status:        p.Status,
			ProjectID:     string(p.ID),
			CorrelationID: string(p.RootCorrelationID),
		})
	}
	return hits, nil
}

func (s *Service) searchContracts(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Contract{})
	if exact {
		dbq = withMatch(dbq, keyword, true, field, []string{"contract_no", "title", "id", "contract_type", "stage", "reference_id", "correlation_id", "project_id"})
	} else {
		// 模糊：合同自身字段 + 关联签约方/标的/项目
		like := "%" + keyword + "%"
		switch field {
		case "":
			dbq = dbq.Where(
				`contract_no LIKE ? OR title LIKE ? OR contract_type LIKE ? OR stage LIKE ?
				 OR EXISTS (SELECT 1 FROM contract_parties cp WHERE cp.contract_id COLLATE utf8mb4_unicode_ci = contracts.id COLLATE utf8mb4_unicode_ci AND (cp.party_name LIKE ? OR cp.tax_no LIKE ?))
				 OR EXISTS (SELECT 1 FROM contract_items ci WHERE ci.contract_id COLLATE utf8mb4_unicode_ci = contracts.id COLLATE utf8mb4_unicode_ci AND (ci.item_name LIKE ? OR ci.spec_model LIKE ?))
				 OR project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)`,
				like, like, like, like, like, like, like, like, like, like,
			)
		case "contract_no":
			dbq = dbq.Where("contract_no LIKE ?", like)
		case "title":
			dbq = dbq.Where("title LIKE ?", like)
		case "party_name":
			dbq = dbq.Where("EXISTS (SELECT 1 FROM contract_parties cp WHERE cp.contract_id COLLATE utf8mb4_unicode_ci = contracts.id COLLATE utf8mb4_unicode_ci AND cp.party_name LIKE ?)", like)
		case "item_name", "material_name":
			dbq = dbq.Where("EXISTS (SELECT 1 FROM contract_items ci WHERE ci.contract_id COLLATE utf8mb4_unicode_ci = contracts.id COLLATE utf8mb4_unicode_ci AND (ci.item_name LIKE ? OR ci.spec_model LIKE ?))", like, like)
		case "project_code", "project_name":
			dbq = dbq.Where("project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)", like, like)
		default:
			// 未知 field 仍走默认全字段
			dbq = dbq.Where("contract_no LIKE ? OR title LIKE ?", like, like)
		}
	}
	var rows []model.Contract
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, c := range rows {
		projectID := ""
		if c.ProjectID != nil {
			projectID = string(*c.ProjectID)
		}
		referenceID := ""
		if c.ReferenceID != nil {
			referenceID = string(*c.ReferenceID)
		}
		hits = append(hits, Hit{
			Type:          TypeContract,
			ID:            string(c.ID),
			Title:         c.ContractNo + " · " + c.Title,
			Subtitle:      c.ContractType + " / " + c.Stage,
			Code:          c.ContractNo,
			Status:        c.Status,
			ProjectID:     projectID,
			CorrelationID: string(c.CorrelationID),
			Extra: map[string]interface{}{
				"contract_type":  c.ContractType,
				"stage":          c.Stage,
				"reference_type": c.ReferenceType,
				"reference_id":   referenceID,
			},
		})
	}
	return hits, nil
}

func (s *Service) searchFieldDocuments(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.FieldDocument{})
	if exact {
		dbq = withMatch(dbq, keyword, true, field, []string{"field_doc_no", "id", "correlation_id", "module_type", "status"})
	} else {
		like := "%" + keyword + "%"
		switch field {
		case "":
			dbq = dbq.Where(
				`field_doc_no LIKE ? OR remark LIKE ? OR module_type LIKE ?
				 OR project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)`,
				like, like, like, like, like,
			)
		case "field_doc_no", "doc_no":
			dbq = dbq.Where("field_doc_no LIKE ?", like)
		case "module_type", "type":
			dbq = dbq.Where("module_type LIKE ?", like)
		case "remark":
			dbq = dbq.Where("remark LIKE ?", like)
		case "project_code", "project_name":
			dbq = dbq.Where("project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)", like, like)
		default:
			dbq = dbq.Where("field_doc_no LIKE ?", like)
		}
	}
	var rows []model.FieldDocument
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, d := range rows {
		projectID := ""
		if d.ProjectID != nil {
			projectID = string(*d.ProjectID)
		}
		batchID := ""
		if d.BatchID != nil {
			batchID = string(*d.BatchID)
		}
		hits = append(hits, Hit{
			Type:          TypeFieldDocument,
			ID:            string(d.ID),
			Title:         d.FieldDocNo,
			Subtitle:      d.ModuleType,
			Code:          d.FieldDocNo,
			Status:        d.Status,
			ProjectID:     projectID,
			BatchID:       batchID,
			CorrelationID: string(d.CorrelationID),
			Extra: map[string]interface{}{
				"module_type": d.ModuleType,
			},
		})
	}
	return hits, nil
}

func (s *Service) searchBatches(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.GoodsBatch{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"lot_no", "id", "remark", "current_stage", "lifecycle"})
	var rows []model.GoodsBatch
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, b := range rows {
		hits = append(hits, Hit{
			Type:          TypeBatch,
			ID:            string(b.ID),
			Title:         b.LotNo + " · " + b.MaterialName,
			Subtitle:      b.CurrentStage,
			Code:          b.LotNo,
			Status:        b.Lifecycle,
			ProjectID:     string(b.ProjectID),
			CorrelationID: string(b.CorrelationID),
		})
	}
	return hits, nil
}

func (s *Service) searchPurchaseOrders(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.PurchaseOrder{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"purchase_order_no", "id", "remark", "status"})
	var rows []model.PurchaseOrder
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, o := range rows {
		projectID := ""
		if o.ProjectID != nil {
			projectID = string(*o.ProjectID)
		}
		batchID := ""
		if o.BatchID != nil {
			batchID = string(*o.BatchID)
		}
		hits = append(hits, Hit{
			Type:          TypePurchaseOrder,
			ID:            string(o.ID),
			Title:         o.PurchaseOrderNo,
			Subtitle:      o.Remark,
			Code:          o.PurchaseOrderNo,
			Status:        o.Status,
			ProjectID:     projectID,
			BatchID:       batchID,
			CorrelationID: string(o.CorrelationID),
		})
	}
	return hits, nil
}

func (s *Service) searchProductionOrders(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.ProductionOrder{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"production_order_no", "id", "remark", "status"})
	var rows []model.ProductionOrder
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, o := range rows {
		projectID := ""
		if o.ProjectID != nil {
			projectID = string(*o.ProjectID)
		}
		batchID := ""
		if o.BatchID != nil {
			batchID = string(*o.BatchID)
		}
		hits = append(hits, Hit{
			Type:          TypeProductionOrder,
			ID:            string(o.ID),
			Title:         o.ProductionOrderNo,
			Subtitle:      o.Remark,
			Code:          o.ProductionOrderNo,
			Status:        o.Status,
			ProjectID:     projectID,
			BatchID:       batchID,
			CorrelationID: string(o.CorrelationID),
		})
	}
	return hits, nil
}

func (s *Service) searchSalesOrders(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.SalesOrder{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"sales_order_no", "id", "remark", "status"})
	var rows []model.SalesOrder
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, o := range rows {
		projectID := ""
		if o.ProjectID != nil {
			projectID = string(*o.ProjectID)
		}
		batchID := ""
		if o.BatchID != nil {
			batchID = string(*o.BatchID)
		}
		hits = append(hits, Hit{
			Type:          TypeSalesOrder,
			ID:            string(o.ID),
			Title:         o.SalesOrderNo,
			Subtitle:      o.Remark,
			Code:          o.SalesOrderNo,
			Status:        o.Status,
			ProjectID:     projectID,
			BatchID:       batchID,
			CorrelationID: string(o.CorrelationID),
		})
	}
	return hits, nil
}

func (s *Service) searchShipments(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Shipment{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"shipment_no", "id", "tracking_no", "carrier", "status"})
	var rows []model.Shipment
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, sh := range rows {
		projectID := ""
		if sh.ProjectID != nil {
			projectID = string(*sh.ProjectID)
		}
		batchID := ""
		if sh.BatchID != nil {
			batchID = string(*sh.BatchID)
		}
		hits = append(hits, Hit{
			Type:          TypeShipment,
			ID:            string(sh.ID),
			Title:         sh.ShipmentNo,
			Subtitle:      sh.Carrier,
			Code:          sh.ShipmentNo,
			Status:        sh.Status,
			ProjectID:     projectID,
			BatchID:       batchID,
			CorrelationID: string(sh.CorrelationID),
		})
	}
	return hits, nil
}

func (s *Service) searchDeliveryReceipts(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.DeliveryReceipt{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"receipt_no", "id", "signer_name", "status"})
	var rows []model.DeliveryReceipt
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, r := range rows {
		projectID := ""
		if r.ProjectID != nil {
			projectID = string(*r.ProjectID)
		}
		batchID := ""
		if r.BatchID != nil {
			batchID = string(*r.BatchID)
		}
		hits = append(hits, Hit{
			Type:          TypeDeliveryReceipt,
			ID:            string(r.ID),
			Title:         r.ReceiptNo,
			Subtitle:      r.SignerName,
			Code:          r.ReceiptNo,
			Status:        r.Status,
			ProjectID:     projectID,
			BatchID:       batchID,
			CorrelationID: string(r.CorrelationID),
		})
	}
	return hits, nil
}

func (s *Service) searchInvoices(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Invoice{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"invoice_no", "id", "invoice_code", "buyer_name", "seller_name", "status"})
	var rows []model.Invoice
	if err := dbq.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, inv := range rows {
		projectID := ""
		if inv.ProjectID != nil {
			projectID = string(*inv.ProjectID)
		}
		correlationID := ""
		if inv.CorrelationID != nil {
			correlationID = string(*inv.CorrelationID)
		}
		hits = append(hits, Hit{
			Type:          TypeInvoice,
			ID:            string(inv.ID),
			Title:         inv.InvoiceNo,
			Subtitle:      inv.BuyerName + " ← " + inv.SellerName,
			Code:          inv.InvoiceNo,
			Status:        inv.Status,
			ProjectID:     projectID,
			CorrelationID: correlationID,
			Extra: map[string]interface{}{
				"invoice_kind":      inv.InvoiceKind,
				"invoice_direction": inv.InvoiceDirection,
			},
		})
	}
	return hits, nil
}

func (s *Service) searchCustomers(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Customer{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"code", "name", "id", "contact_name", "contact_phone"})
	var rows []model.Customer
	if err := dbq.Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, c := range rows {
		hits = append(hits, Hit{
			Type:     TypeCustomer,
			ID:       string(c.ID),
			Title:    c.Code + " · " + c.Name,
			Subtitle: c.ContactName,
			Code:     c.Code,
		})
	}
	return hits, nil
}

func (s *Service) searchSuppliers(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Supplier{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"code", "name", "id", "contact_name", "contact_phone", "status"})
	var rows []model.Supplier
	if err := dbq.Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, sp := range rows {
		hits = append(hits, Hit{
			Type:     TypeSupplier,
			ID:       string(sp.ID),
			Title:    sp.Code + " · " + sp.Name,
			Subtitle: sp.ContactName,
			Code:     sp.Code,
			Status:   sp.Status,
		})
	}
	return hits, nil
}

func (s *Service) searchMaterials(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Material{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"code", "name", "id", "spec", "category"})
	var rows []model.Material
	if err := dbq.Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, m := range rows {
		hits = append(hits, Hit{
			Type:     TypeMaterial,
			ID:       string(m.ID),
			Title:    m.Code + " · " + m.Name,
			Subtitle: m.Spec,
			Code:     m.Code,
		})
	}
	return hits, nil
}

func (s *Service) searchProducts(ctx context.Context, keyword string, exact bool, field string, limit int) ([]Hit, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Product{})
	dbq = withMatch(dbq, keyword, exact, field, []string{"code", "name", "id", "spec", "category"})
	var rows []model.Product
	if err := dbq.Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(rows))
	for _, p := range rows {
		hits = append(hits, Hit{
			Type:     TypeProduct,
			ID:       string(p.ID),
			Title:    p.Code + " · " + p.Name,
			Subtitle: p.Spec,
			Code:     p.Code,
		})
	}
	return hits, nil
}

// searchCorrelations 按 correlation_id 在多张表中精确定位（仅当 keyword 看起来像 ID 时返回）。
func (s *Service) searchCorrelations(ctx context.Context, keyword string, exact bool, limit int) ([]Hit, error) {
	// correlation_id 仅做精确等值搜索（即使 exact=false 也精确匹配，避免全表 LIKE）
	_ = exact
	if len(keyword) < 6 {
		return nil, nil
	}
	hits := make([]Hit, 0, 4)
	// 以项目 root_correlation_id 命中
	var p model.Project
	if err := s.db.WithContext(ctx).Where("root_correlation_id = ?", keyword).Limit(1).Take(&p).Error; err == nil {
		hits = append(hits, Hit{
			Type:          TypeCorrelation,
			ID:            keyword,
			Title:         "链路 · 项目 " + p.Code,
			Subtitle:      p.Name,
			CorrelationID: keyword,
			ProjectID:     string(p.ID),
		})
	}
	// 批次
	var b model.GoodsBatch
	if err := s.db.WithContext(ctx).Where("correlation_id = ?", keyword).Limit(1).Take(&b).Error; err == nil {
		hits = append(hits, Hit{
			Type:          TypeCorrelation,
			ID:            keyword,
			Title:         "链路 · 批次 " + b.LotNo,
			Subtitle:      b.MaterialName,
			CorrelationID: keyword,
			ProjectID:     string(b.ProjectID),
			BatchID:       string(b.ID),
		})
	}
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}
