package dataintegrity

import (
	"context"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type IntegrityCheckResult struct {
	CheckName   string      `json:"check_name"`
	Status      string      `json:"status"`
	Description string      `json:"description"`
	Issues      []IssueItem `json:"issues,omitempty"`
	CheckedAt   time.Time   `json:"checked_at"`
}

type IssueItem struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

func (s *Service) CheckAll(ctx context.Context) ([]IntegrityCheckResult, error) {
	var results []IntegrityCheckResult

	checks := []func(context.Context) (IntegrityCheckResult, error){
		s.CheckMasterDataCompleteness,
		s.CheckPrimaryKeyUniqueness,
		s.CheckRequiredFields,
		s.CheckBusinessCodeUniqueness,
		s.CheckProjectBatchIntegrity,
		s.CheckProductionOrderReferences,
		s.CheckPurchaseOrderReferences,
		s.CheckQualityInspectionReferences,
		s.CheckInventoryConsistency,
		s.CheckTraceEventConsistency,
		s.CheckOrphanRecords,
	}

	for _, check := range checks {
		result, err := check(ctx)
		if err != nil {
			result.Status = "error"
			result.Description = fmt.Sprintf("检查执行失败: %v", err)
		}
		results = append(results, result)
	}

	return results, nil
}

func (s *Service) CheckMasterDataCompleteness(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "基础主数据完整性检查",
		Description: "检查供应商、物料、产品、客户、仓库等基础主数据是否存在有效记录",
		CheckedAt:   time.Now(),
	}

	masterTables := []struct {
		name   string
		model  interface{}
		label  string
	}{
		{"suppliers", &model.Supplier{}, "供应商"},
		{"materials", &model.Material{}, "物料"},
		{"products", &model.Product{}, "产品"},
		{"customers", &model.Customer{}, "客户"},
		{"warehouses", &model.Warehouse{}, "仓库"},
	}

	for _, mt := range masterTables {
		var count int64
		if err := s.db.WithContext(ctx).Model(mt.model).Count(&count).Error; err != nil {
			continue
		}
		if count == 0 {
			result.Issues = append(result.Issues, IssueItem{
				Type:     "no_" + mt.name,
				Message:  fmt.Sprintf("%s主数据为空，系统无法正常运作", mt.label),
				Severity: "high",
			})
		}
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}
	return result, nil
}

func (s *Service) CheckPrimaryKeyUniqueness(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "主键唯一性检查",
		Description: "检查各业务表主键ID是否存在重复",
		CheckedAt:   time.Now(),
	}

	tables := []string{
		"suppliers", "materials", "products", "customers", "warehouses",
		"projects", "goods_batches", "purchase_orders", "production_orders",
		"sales_orders", "invoices", "contracts", "quality_inspections",
	}

	for _, table := range tables {
		type DupRow struct {
			ID  string
			Cnt int64
		}
		var dups []DupRow
		err := s.db.WithContext(ctx).Raw(
			fmt.Sprintf("SELECT id, COUNT(*) as cnt FROM %s WHERE deleted_at IS NULL GROUP BY id HAVING cnt > 1", table),
		).Scan(&dups).Error
		if err != nil {
			continue
		}
		for _, d := range dups {
			result.Issues = append(result.Issues, IssueItem{
				ID:       d.ID,
				Type:     "duplicate_pk_" + table,
				Message:  fmt.Sprintf("表 %s 存在重复主键 %s (出现%d次)", table, d.ID, d.Cnt),
				Severity: "high",
			})
		}
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}
	return result, nil
}

func (s *Service) CheckRequiredFields(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "必填字段完整性检查",
		Description: "检查各业务表必填字段是否存在空值",
		CheckedAt:   time.Now(),
	}

	type NullCheck struct {
		Table string
		Field string
		Label string
	}

	nullChecks := []NullCheck{
		{"suppliers", "code", "供应商编码"},
		{"suppliers", "name", "供应商名称"},
		{"materials", "code", "物料编码"},
		{"materials", "name", "物料名称"},
		{"products", "code", "产品编码"},
		{"products", "name", "产品名称"},
		{"customers", "code", "客户编码"},
		{"customers", "name", "客户名称"},
		{"projects", "code", "项目编码"},
		{"projects", "name", "项目名称"},
		{"purchase_orders", "purchase_order_no", "采购单号"},
		{"purchase_orders", "supplier_id", "采购单供应商"},
		{"production_orders", "production_order_no", "生产工单号"},
		{"production_orders", "product_id", "工单产品"},
	}

	for _, nc := range nullChecks {
		var count int64
		err := s.db.WithContext(ctx).Table(nc.Table).
			Where(fmt.Sprintf("(%s IS NULL OR %s = '') AND deleted_at IS NULL", nc.Field, nc.Field)).
			Count(&count).Error
		if err != nil {
			continue
		}
		if count > 0 {
			result.Issues = append(result.Issues, IssueItem{
				Type:     "null_" + nc.Table + "_" + nc.Field,
				Message:  fmt.Sprintf("表 %s 中 %d 条记录的%s(%s)为空", nc.Table, count, nc.Label, nc.Field),
				Severity: "high",
			})
		}
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}
	return result, nil
}

func (s *Service) CheckBusinessCodeUniqueness(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "业务编码唯一性检查",
		Description: "检查各业务表的业务编码(code/单号)是否存在重复",
		CheckedAt:   time.Now(),
	}

	type CodeCheck struct {
		Table   string
		CodeCol string
		Label   string
	}

	codeChecks := []CodeCheck{
		{"suppliers", "code", "供应商编码"},
		{"materials", "code", "物料编码"},
		{"products", "code", "产品编码"},
		{"customers", "code", "客户编码"},
		{"warehouses", "code", "仓库编码"},
		{"projects", "code", "项目编码"},
		{"purchase_orders", "purchase_order_no", "采购单号"},
		{"production_orders", "production_order_no", "生产工单号"},
		{"sales_orders", "sales_order_no", "销售单号"},
	}

	for _, cc := range codeChecks {
		type DupCode struct {
			Code string
			Cnt  int64
		}
		var dups []DupCode
		err := s.db.WithContext(ctx).Raw(
			fmt.Sprintf("SELECT %s as code, COUNT(*) as cnt FROM %s WHERE deleted_at IS NULL GROUP BY %s HAVING cnt > 1", cc.CodeCol, cc.Table, cc.CodeCol),
		).Scan(&dups).Error
		if err != nil {
			continue
		}
		for _, d := range dups {
			result.Issues = append(result.Issues, IssueItem{
				ID:       d.Code,
				Type:     "dup_code_" + cc.Table,
				Message:  fmt.Sprintf("表 %s 中%s %s 重复(出现%d次)", cc.Table, cc.Label, d.Code, d.Cnt),
				Severity: "high",
			})
		}
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}
	return result, nil
}

func (s *Service) CheckProjectBatchIntegrity(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "项目批次完整性检查",
		Description: "检查批次是否都有关联的项目，项目是否有根关联ID",
		CheckedAt:   time.Now(),
	}

	var batchesWithoutProject int64
	if err := s.db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("project_id IS NULL OR project_id = ''").
		Count(&batchesWithoutProject).Error; err != nil {
		return result, err
	}
	if batchesWithoutProject > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "batch_without_project",
			Message:  fmt.Sprintf("存在 %d 个批次没有关联项目", batchesWithoutProject),
			Severity: "high",
		})
	}

	var projectsWithoutRootCorrelation int64
	if err := s.db.WithContext(ctx).Model(&model.Project{}).
		Where("root_correlation_id IS NULL OR root_correlation_id = ''").
		Count(&projectsWithoutRootCorrelation).Error; err != nil {
		return result, err
	}
	if projectsWithoutRootCorrelation > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "project_without_root_correlation",
			Message:  fmt.Sprintf("存在 %d 个项目没有根关联ID", projectsWithoutRootCorrelation),
			Severity: "high",
		})
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}

	return result, nil
}

func (s *Service) CheckProductionOrderReferences(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "生产工单引用完整性检查",
		Description: "检查生产工单的产品、BOM、项目、批次引用是否有效",
		CheckedAt:   time.Now(),
	}

	var ordersWithoutProduct int64
	if err := s.db.WithContext(ctx).Model(&model.ProductionOrder{}).
		Where("product_id IS NULL OR product_id = ''").
		Count(&ordersWithoutProduct).Error; err != nil {
		return result, err
	}
	if ordersWithoutProduct > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "production_order_without_product",
			Message:  fmt.Sprintf("存在 %d 个生产工单没有关联产品", ordersWithoutProduct),
			Severity: "high",
		})
	}

	var ordersWithInvalidProduct int64
	if err := s.db.WithContext(ctx).Model(&model.ProductionOrder{}).
		Joins("LEFT JOIN products ON products.id = production_orders.product_id").
		Where("products.id IS NULL AND production_orders.product_id IS NOT NULL").
		Count(&ordersWithInvalidProduct).Error; err != nil {
		return result, err
	}
	if ordersWithInvalidProduct > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "production_order_invalid_product",
			Message:  fmt.Sprintf("存在 %d 个生产工单引用了不存在的产品", ordersWithInvalidProduct),
			Severity: "high",
		})
	}

	var ordersWithoutCorrelation int64
	if err := s.db.WithContext(ctx).Model(&model.ProductionOrder{}).
		Where("correlation_id IS NULL OR correlation_id = ''").
		Count(&ordersWithoutCorrelation).Error; err != nil {
		return result, err
	}
	if ordersWithoutCorrelation > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "production_order_without_correlation",
			Message:  fmt.Sprintf("存在 %d 个生产工单没有关联ID", ordersWithoutCorrelation),
			Severity: "medium",
		})
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}

	return result, nil
}

func (s *Service) CheckPurchaseOrderReferences(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "采购订单引用完整性检查",
		Description: "检查采购订单的供应商、项目、批次引用是否有效",
		CheckedAt:   time.Now(),
	}

	var ordersWithoutSupplier int64
	if err := s.db.WithContext(ctx).Model(&model.PurchaseOrder{}).
		Where("supplier_id IS NULL OR supplier_id = ''").
		Count(&ordersWithoutSupplier).Error; err != nil {
		return result, err
	}
	if ordersWithoutSupplier > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "purchase_order_without_supplier",
			Message:  fmt.Sprintf("存在 %d 个采购订单没有关联供应商", ordersWithoutSupplier),
			Severity: "high",
		})
	}

	var ordersWithoutItems int64
	if err := s.db.WithContext(ctx).Model(&model.PurchaseOrder{}).
		Joins("LEFT JOIN purchase_order_items ON purchase_order_items.order_id = purchase_orders.id").
		Where("purchase_order_items.id IS NULL").
		Count(&ordersWithoutItems).Error; err != nil {
		return result, err
	}
	if ordersWithoutItems > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "purchase_order_without_items",
			Message:  fmt.Sprintf("存在 %d 个采购订单没有明细项", ordersWithoutItems),
			Severity: "medium",
		})
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}

	return result, nil
}

func (s *Service) CheckQualityInspectionReferences(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "质量检验引用完整性检查",
		Description: "检查质量检验单的源数据、模板引用是否有效",
		CheckedAt:   time.Now(),
	}

	var inspectionsWithoutSource int64
	if err := s.db.WithContext(ctx).Model(&model.QualityInspection{}).
		Where("source_id IS NULL OR source_id = ''").
		Count(&inspectionsWithoutSource).Error; err != nil {
		return result, err
	}
	if inspectionsWithoutSource > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "quality_inspection_without_source",
			Message:  fmt.Sprintf("存在 %d 个质量检验单没有源数据", inspectionsWithoutSource),
			Severity: "high",
		})
	}

	var inspectionsWithoutInspector int64
	if err := s.db.WithContext(ctx).Model(&model.QualityInspection{}).
		Where("result != 'pending' AND (inspector_id IS NULL OR inspector_id = '')").
		Count(&inspectionsWithoutInspector).Error; err != nil {
		return result, err
	}
	if inspectionsWithoutInspector > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "quality_inspection_without_inspector",
			Message:  fmt.Sprintf("存在 %d 个已完成的质量检验单没有检验员", inspectionsWithoutInspector),
			Severity: "medium",
		})
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}

	return result, nil
}

func (s *Service) CheckInventoryConsistency(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "库存一致性检查",
		Description: "检查库存数量与交易记录是否一致",
		CheckedAt:   time.Now(),
	}

	type InventoryCheck struct {
		MaterialID  model.ID `gorm:"material_id"`
		WarehouseID model.ID `gorm:"warehouse_id"`
		LotNo       string   `gorm:"lot_no"`
		CurrentQty  float64  `gorm:"current_qty"`
		Calculated  float64  `gorm:"calculated"`
	}

	var inconsistentItems []InventoryCheck
	err := s.db.WithContext(ctx).Raw(`
		SELECT 
			i.material_id,
			i.warehouse_id,
			i.lot_no,
			i.quantity as current_qty,
			COALESCE(SUM(CASE WHEN it.transaction_type = 'receipt' THEN it.quantity 
							  WHEN it.transaction_type = 'issue' THEN -it.quantity 
							  ELSE 0 END), 0) as calculated
		FROM inventory i
		LEFT JOIN inventory_transactions it ON 
			it.material_id = i.material_id 
			AND it.warehouse_id = i.warehouse_id 
			AND it.lot_no = i.lot_no
		GROUP BY i.material_id, i.warehouse_id, i.lot_no, i.quantity
		HAVING ABS(i.quantity - calculated) > 0.001
	`).Scan(&inconsistentItems).Error
	if err != nil {
		return result, err
	}

	if len(inconsistentItems) > 0 {
		for _, item := range inconsistentItems {
			result.Issues = append(result.Issues, IssueItem{
				ID:       fmt.Sprintf("%s-%s-%s", item.MaterialID, item.WarehouseID, item.LotNo),
				Type:     "inventory_inconsistent",
				Message:  fmt.Sprintf("库存不一致: 当前=%.2f, 计算=%.2f", item.CurrentQty, item.Calculated),
				Severity: "high",
			})
		}
	}

	var negativeInventory int64
	if err := s.db.WithContext(ctx).Model(&model.Inventory{}).
		Where("quantity < 0").
		Count(&negativeInventory).Error; err != nil {
		return result, err
	}
	if negativeInventory > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "negative_inventory",
			Message:  fmt.Sprintf("存在 %d 条负库存记录", negativeInventory),
			Severity: "high",
		})
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}

	return result, nil
}

func (s *Service) CheckTraceEventConsistency(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "追溯事件一致性检查",
		Description: "检查关键操作是否都有对应的追溯记录",
		CheckedAt:   time.Now(),
	}

	type MissingTraceCheck struct {
		EntityType string
		EventType  string
		Status     string
		Total      int64
		WithTrace  int64
		Missing    int64
	}

	checks := []struct {
		entityType string
		eventType  string
		table      string
		statusCond string
	}{
		{"project", "PROJECT_CREATED", "projects", "status = 'active'"},
		{"production_order", "PRODUCTION_ORDER_CREATED", "production_orders", "1=1"},
		{"purchase_order", "PURCHASE_ORDER_CREATED", "purchase_orders", "1=1"},
		{"quality_inspection", "QUALITY_INSPECTION_PASS", "quality_inspections", "result = 'pass'"},
		{"quality_inspection", "QUALITY_INSPECTION_FAIL", "quality_inspections", "result = 'fail'"},
	}

	for _, check := range checks {
		var total int64
		if err := s.db.WithContext(ctx).Table(check.table).
			Where(check.statusCond).
			Count(&total).Error; err != nil {
			continue
		}

		var withTrace int64
		if err := s.db.WithContext(ctx).Table("traceability_events").
			Where("event_type = ? AND aggregate_type = ?", check.eventType, check.entityType).
			Count(&withTrace).Error; err != nil {
			continue
		}

		missing := total - withTrace
		if missing > 0 {
			result.Issues = append(result.Issues, IssueItem{
				Type:     "missing_trace_" + check.entityType,
				Message:  fmt.Sprintf("%s: 总计%d, 有追溯%d, 缺失%d", check.eventType, total, withTrace, missing),
				Severity: "medium",
			})
		}
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}

	return result, nil
}

func (s *Service) CheckOrphanRecords(ctx context.Context) (IntegrityCheckResult, error) {
	result := IntegrityCheckResult{
		CheckName:   "孤立记录检查",
		Description: "检查是否存在孤立的明细记录或无效引用",
		CheckedAt:   time.Now(),
	}

	var orphanBOMItems int64
	if err := s.db.WithContext(ctx).Model(&model.BOMItem{}).
		Joins("LEFT JOIN boms ON boms.id = bom_items.bom_id").
		Where("boms.id IS NULL").
		Count(&orphanBOMItems).Error; err != nil {
		return result, err
	}
	if orphanBOMItems > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "orphan_bom_items",
			Message:  fmt.Sprintf("存在 %d 个孤立的BOM明细", orphanBOMItems),
			Severity: "high",
		})
	}

	var orphanPurchaseItems int64
	if err := s.db.WithContext(ctx).Model(&model.PurchaseOrderItem{}).
		Joins("LEFT JOIN purchase_orders ON purchase_orders.id = purchase_order_items.order_id").
		Where("purchase_orders.id IS NULL").
		Count(&orphanPurchaseItems).Error; err != nil {
		return result, err
	}
	if orphanPurchaseItems > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "orphan_purchase_items",
			Message:  fmt.Sprintf("存在 %d 个孤立的采购明细", orphanPurchaseItems),
			Severity: "high",
		})
	}

	var orphanWorkReports int64
	if err := s.db.WithContext(ctx).Model(&model.WorkReport{}).
		Joins("LEFT JOIN production_orders ON production_orders.id = work_reports.order_id").
		Where("production_orders.id IS NULL").
		Count(&orphanWorkReports).Error; err != nil {
		return result, err
	}
	if orphanWorkReports > 0 {
		result.Issues = append(result.Issues, IssueItem{
			Type:     "orphan_work_reports",
			Message:  fmt.Sprintf("存在 %d 个孤立的报工记录", orphanWorkReports),
			Severity: "high",
		})
	}

	if len(result.Issues) == 0 {
		result.Status = "pass"
	} else {
		result.Status = "fail"
	}

	return result, nil
}
