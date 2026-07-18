package dataio

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/service/settings"
	"gorm.io/gorm"
)

var ErrUnsupported = errors.New("不支持的实体类型")

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type ImportResult struct {
	OperationID model.ID `json:"operation_id"`
	TotalRows   int       `json:"total_rows"`
	SuccessRows int       `json:"success_rows"`
	FailedRows  int       `json:"failed_rows"`
	Errors      []string  `json:"errors"`
}

type BatchOperateResult struct {
	OperationID model.ID `json:"operation_id"`
	TotalCount  int       `json:"total_count"`
	SuccessCount int      `json:"success_count"`
	FailedCount  int      `json:"failed_count"`
	Errors      []string  `json:"errors"`
}

func (s *Service) GenerateTemplate(entityType string) ([]byte, string, string, error) {
	def, ok := GetEntityDef(entityType)
	if !ok || !def.Importable {
		return nil, "", "", ErrUnsupported
	}

	data, err := exportXLSX(def, []map[string]interface{}{})
	if err != nil {
		return nil, "", "", err
	}

	fileName := fmt.Sprintf("%s_导入模板.xlsx", def.Label)
	return data, fileName, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
}

func (s *Service) Export(ctx context.Context, entityType, format string, filter ExportFilter) ([]byte, string, string, error) {
	def, ok := GetEntityDef(entityType)
	if !ok || !def.Exportable {
		return nil, "", "", ErrUnsupported
	}

	rows, err := s.fetchRows(ctx, entityType, filter)
	if err != nil {
		return nil, "", "", err
	}

	ts := time.Now().Format("20060102_150405")
	baseName := fmt.Sprintf("%s_%s", def.Label, ts)
	if filter.scoped() {
		baseName += "_筛选"
	}

	switch format {
	case "json":
		payload := map[string]interface{}{
			"entity":      entityType,
			"label":       def.Label,
			"exported_at": time.Now().Format(time.RFC3339),
			"columns":     def.Columns,
			"rows":        rows,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return nil, "", "", err
		}
		return data, baseName + ".json", "application/json; charset=utf-8", nil
	case "xlsx":
		data, err := exportXLSX(def, rows)
		if err != nil {
			return nil, "", "", err
		}
		return data, baseName + ".xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	default:
		data, err := s.exportCSV(def, rows)
		if err != nil {
			return nil, "", "", err
		}
		return data, baseName + ".csv", "text/csv; charset=utf-8", nil
	}
}

func (s *Service) exportCSV(def *EntityDef, rows []map[string]interface{}) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	headers := make([]string, len(def.Columns))
	for i, c := range def.Columns {
		headers[i] = c.Label
	}
	_ = w.Write(headers)
	for _, row := range rows {
		line := make([]string, len(def.Columns))
		for i, c := range def.Columns {
			line[i] = formatExportValue(def.Key, c.Key, fmt.Sprintf("%v", row[c.Key]))
		}
		_ = w.Write(line)
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func (s *Service) Import(ctx context.Context, entityType string, reader io.Reader, userID model.ID) (*ImportResult, error) {
	def, ok := GetEntityDef(entityType)
	if !ok || !def.Importable {
		return nil, ErrUnsupported
	}

	csvReader := csv.NewReader(reader)
	csvReader.FieldsPerRecord = -1
	allRows, err := csvReader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(allRows) < 2 {
		return nil, errors.New("文件无数据行")
	}

	headerMap := mapHeader(allRows[0], def.Columns)
	opID := model.NewUUID()
	result := &ImportResult{OperationID: opID, TotalRows: len(allRows) - 1}
	var errList []string

	for i, row := range allRows[1:] {
		rowData := map[string]string{}
		for key, idx := range headerMap {
			if idx < len(row) {
				rowData[key] = strings.TrimSpace(row[idx])
			}
		}
		if err := s.importRow(ctx, entityType, rowData); err != nil {
			result.FailedRows++
			errList = append(errList, fmt.Sprintf("第%d行: %s", i+2, err.Error()))
		} else {
			result.SuccessRows++
		}
	}
	result.Errors = errList

	errLog, _ := json.Marshal(errList)
	opNo, err := docno.DataOperation(ctx, s.db)
	if err != nil {
		return nil, err
	}
	op := model.DataOperation{
		ID:            opID,
		OperationNo:   opNo,
		OperationType: "import",
		EntityType:    entityType,
		TotalRows:     result.TotalRows,
		SuccessRows:   result.SuccessRows,
		FailedRows:    result.FailedRows,
		Status:        "completed",
		ErrorLog:      errLog,
		CreatedBy:     &userID,
		CompletedAt:   ptrTime(time.Now()),
	}
	dberr.LogWarn("dataio create import op", s.db.WithContext(ctx).Create(&op).Error)
	return result, nil
}

func (s *Service) BatchImport(ctx context.Context, entityType string, reader io.Reader, userID model.ID) (*ImportResult, error) {
	def, ok := GetEntityDef(entityType)
	if !ok || !def.Importable {
		return nil, ErrUnsupported
	}

	csvReader := csv.NewReader(reader)
	csvReader.FieldsPerRecord = -1
	allRows, err := csvReader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(allRows) < 2 {
		return nil, errors.New("文件无数据行")
	}

	headerMap := mapHeader(allRows[0], def.Columns)
	opID := model.NewUUID()
	result := &ImportResult{OperationID: opID, TotalRows: len(allRows) - 1}
	var errList []string

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, row := range allRows[1:] {
			rowData := map[string]string{}
			for key, idx := range headerMap {
				if idx < len(row) {
					rowData[key] = strings.TrimSpace(row[idx])
				}
			}
			if err := s.importRowWithTx(ctx, tx, entityType, rowData); err != nil {
				result.FailedRows++
				errList = append(errList, fmt.Sprintf("第%d行: %s", i+2, err.Error()))
			} else {
				result.SuccessRows++
			}
		}
		
		if result.FailedRows == result.TotalRows {
			return errors.New("所有数据导入失败")
		}
		
		return nil
	})

	if err != nil {
		return nil, err
	}

	result.Errors = errList

	errLog, _ := json.Marshal(errList)
	opNo, err := docno.DataOperation(ctx, s.db)
	if err != nil {
		return nil, err
	}
	op := model.DataOperation{
		ID:            opID,
		OperationNo:   opNo,
		OperationType: "batch_import",
		EntityType:    entityType,
		TotalRows:     result.TotalRows,
		SuccessRows:   result.SuccessRows,
		FailedRows:    result.FailedRows,
		Status:        "completed",
		ErrorLog:      errLog,
		CreatedBy:     &userID,
		CompletedAt:   ptrTime(time.Now()),
	}
	dberr.LogWarn("dataio create import op", s.db.WithContext(ctx).Create(&op).Error)
	return result, nil
}

func (s *Service) BatchOperate(ctx context.Context, entityType, action string, ids []string, userID model.ID) (*BatchOperateResult, error) {
	if _, ok := GetEntityDef(entityType); !ok {
		return nil, ErrUnsupported
	}

	if len(ids) == 0 {
		return nil, errors.New("请选择要操作的记录")
	}

	opID := model.NewUUID()
	result := &BatchOperateResult{OperationID: opID, TotalCount: len(ids)}
	var errList []string

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			if err := s.executeBatchAction(ctx, tx, entityType, action, id); err != nil {
				result.FailedCount++
				errList = append(errList, fmt.Sprintf("ID %s: %s", id, err.Error()))
			} else {
				result.SuccessCount++
			}
		}
		
		if result.FailedCount == result.TotalCount {
			return errors.New("所有操作失败")
		}
		
		return nil
	})

	if err != nil {
		return nil, err
	}

	result.Errors = errList

	errLog, _ := json.Marshal(errList)
	opNo, err := docno.DataOperation(ctx, s.db)
	if err != nil {
		return nil, err
	}
	op := model.DataOperation{
		ID:            opID,
		OperationNo:   opNo,
		OperationType: "batch_operate_" + action,
		EntityType:    entityType,
		TotalRows:     result.TotalCount,
		SuccessRows:   result.SuccessCount,
		FailedRows:    result.FailedCount,
		Status:        "completed",
		ErrorLog:      errLog,
		CreatedBy:     &userID,
		CompletedAt:   ptrTime(time.Now()),
	}
	dberr.LogWarn("dataio create import op", s.db.WithContext(ctx).Create(&op).Error)
	return result, nil
}

func (s *Service) executeBatchAction(ctx context.Context, tx *gorm.DB, entityType, action, id string) error {
	switch entityType {
	case "purchase_orders":
		return s.executePurchaseOrderAction(ctx, tx, id, action)
	case "production_orders":
		return s.executeProductionOrderAction(ctx, tx, id, action)
	case "quality_inspections":
		return s.executeInspectionAction(ctx, tx, id, action)
	case "outbound_orders":
		return s.executeOutboundAction(ctx, tx, id, action)
	case "sales_orders":
		return s.executeSalesOrderAction(ctx, tx, id, action)
	case "invoices":
		return s.executeInvoiceAction(ctx, tx, id, action)
	case "suppliers":
		return s.executeSupplierAction(ctx, tx, id, action)
	case "materials":
		return s.executeMaterialAction(ctx, tx, id, action)
	case "customers":
		return s.executeCustomerAction(ctx, tx, id, action)
	default:
		return ErrUnsupported
	}
}

func (s *Service) executePurchaseOrderAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var order model.PurchaseOrder
	if err := tx.WithContext(ctx).First(&order, id).Error; err != nil {
		return err
	}

	switch action {
	case "approve":
		if order.Status != "draft" {
			return errors.New("只能审批草稿状态的采购单")
		}
		order.Status = "approved"
	case "revise":
		if !contains([]string{"approved", "rejected", "shipped"}, order.Status) {
			return errors.New("当前状态不允许修正")
		}
		order.Status = "draft"
	case "delete":
		if order.Status != "draft" {
			return errors.New("只能删除草稿状态的采购单")
		}
		return tx.WithContext(ctx).Delete(&order).Error
	default:
		return errors.New("不支持的操作")
	}

	return tx.WithContext(ctx).Save(&order).Error
}

func (s *Service) executeProductionOrderAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var order model.ProductionOrder
	if err := tx.WithContext(ctx).First(&order, id).Error; err != nil {
		return err
	}

	switch action {
	case "release":
		if order.Status != "planned" {
			return errors.New("只能下达计划状态的工单")
		}
		order.Status = "released"
	case "revise":
		if !contains([]string{"released", "in_progress", "paused", "quality_check"}, order.Status) {
			return errors.New("当前状态不允许修正")
		}
		order.Status = "planned"
	case "delete":
		if order.Status != "planned" {
			return errors.New("只能删除计划状态的工单")
		}
		return tx.WithContext(ctx).Delete(&order).Error
	case "pause":
		if order.Status != "in_progress" {
			return errors.New("只能暂停进行中的工单")
		}
		order.Status = "paused"
	default:
		return errors.New("不支持的操作")
	}

	return tx.WithContext(ctx).Save(&order).Error
}

func (s *Service) executeInspectionAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var inspection model.QualityInspection
	if err := tx.WithContext(ctx).First(&inspection, id).Error; err != nil {
		return err
	}

	switch action {
	case "submit":
		if inspection.Result != "pending" {
			return errors.New("只能提交待检验状态的检验单")
		}
		inspection.Result = "passed"
	case "void":
		if inspection.Result != "pending" {
			return errors.New("只能作废待检验状态的检验单")
		}
		inspection.Result = "void"
	case "delete":
		if inspection.Result != "pending" {
			return errors.New("只能删除待检验状态的检验单")
		}
		return tx.WithContext(ctx).Delete(&inspection).Error
	default:
		return errors.New("不支持的操作")
	}

	return tx.WithContext(ctx).Save(&inspection).Error
}

func (s *Service) executeOutboundAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var order model.OutboundOrder
	if err := tx.WithContext(ctx).First(&order, id).Error; err != nil {
		return err
	}

	switch action {
	case "confirm":
		if order.Status != "draft" {
			return errors.New("只能确认草稿状态的出库单")
		}
		order.Status = "confirmed"
	case "revise":
		if order.Status != "confirmed" {
			return errors.New("只能退回已确认状态的出库单")
		}
		order.Status = "draft"
	case "delete":
		if order.Status != "draft" {
			return errors.New("只能删除草稿状态的出库单")
		}
		return tx.WithContext(ctx).Delete(&order).Error
	default:
		return errors.New("不支持的操作")
	}

	return tx.WithContext(ctx).Save(&order).Error
}

func (s *Service) executeSalesOrderAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var order model.SalesOrder
	if err := tx.WithContext(ctx).First(&order, id).Error; err != nil {
		return err
	}

	switch action {
	case "confirm":
		if order.Status != "draft" {
			return errors.New("只能确认草稿状态的销售订单")
		}
		order.Status = "confirmed"
	case "void":
		if order.Status != "draft" {
			return errors.New("只能作废草稿状态的销售订单")
		}
		order.Status = "void"
	case "delete":
		if order.Status != "draft" {
			return errors.New("只能删除草稿状态的销售订单")
		}
		return tx.WithContext(ctx).Delete(&order).Error
	default:
		return errors.New("不支持的操作")
	}

	return tx.WithContext(ctx).Save(&order).Error
}

func (s *Service) executeInvoiceAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var invoice model.Invoice
	if err := tx.WithContext(ctx).First(&invoice, id).Error; err != nil {
		return err
	}

	switch action {
	case "issue":
		if invoice.Status != "draft" {
			return errors.New("只能开具草稿状态的发票")
		}
		invoice.Status = "issued"
	case "void":
		if invoice.Status != "draft" {
			return errors.New("只能作废草稿状态的发票")
		}
		invoice.Status = "void"
	case "delete":
		if invoice.Status != "draft" {
			return errors.New("只能删除草稿状态的发票")
		}
		return tx.WithContext(ctx).Delete(&invoice).Error
	default:
		return errors.New("不支持的操作")
	}

	return tx.WithContext(ctx).Save(&invoice).Error
}

func (s *Service) executeSupplierAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var supplier model.Supplier
	if err := tx.WithContext(ctx).First(&supplier, id).Error; err != nil {
		return err
	}

	switch action {
	case "disable":
		supplier.Status = "inactive"
	case "enable":
		supplier.Status = "active"
	case "delete":
		return tx.WithContext(ctx).Delete(&supplier).Error
	default:
		return errors.New("不支持的操作")
	}

	return tx.WithContext(ctx).Save(&supplier).Error
}

func (s *Service) executeMaterialAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var material model.Material
	if err := tx.WithContext(ctx).First(&material, id).Error; err != nil {
		return err
	}

	switch action {
	case "delete":
		return tx.WithContext(ctx).Delete(&material).Error
	default:
		return errors.New("不支持的操作")
	}
}

func (s *Service) executeCustomerAction(ctx context.Context, tx *gorm.DB, id, action string) error {
	var customer model.Customer
	if err := tx.WithContext(ctx).First(&customer, id).Error; err != nil {
		return err
	}

	switch action {
	case "delete":
		return tx.WithContext(ctx).Delete(&customer).Error
	default:
		return errors.New("不支持的操作")
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func mapHeader(headers []string, cols []Column) map[string]int {
	m := map[string]int{}
	for i, h := range headers {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\xEF\xBB\xBF"))
		for _, c := range cols {
			if h == c.Label || h == c.Key {
				m[c.Key] = i
			}
		}
	}
	return m
}

func (s *Service) importRow(ctx context.Context, entityType string, row map[string]string) error {
	return s.importRowWithTx(ctx, s.db, entityType, row)
}

func (s *Service) importRowWithTx(ctx context.Context, tx *gorm.DB, entityType string, row map[string]string) error {
	switch entityType {
	case "suppliers":
		if row["code"] == "" || row["name"] == "" {
			return errors.New("编码和名称必填")
		}
		var existing model.Supplier
		if err := tx.WithContext(ctx).Where("code = ?", row["code"]).First(&existing).Error; err == nil {
			return tx.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
				"name": row["name"], "contact_name": row["contact_name"], "contact_phone": row["contact_phone"],
			}).Error
		}
		return tx.WithContext(ctx).Create(&model.Supplier{
		ID: model.NewUUID(), Code: row["code"], Name: row["name"],
			ContactName: row["contact_name"], ContactPhone: row["contact_phone"], Status: "active",
		}).Error
	case "materials":
		if row["code"] == "" || row["name"] == "" {
			return errors.New("编码和名称必填")
		}
		unit := row["unit"]
		if unit == "" {
			unit = "pcs"
		}
		var existing model.Material
		if err := tx.WithContext(ctx).Where("code = ?", row["code"]).First(&existing).Error; err == nil {
			return tx.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
				"name": row["name"], "spec": row["spec"], "unit": unit, "category": row["category"],
			}).Error
		}
		return tx.WithContext(ctx).Create(&model.Material{
		ID: model.NewUUID(), Code: row["code"], Name: row["name"], Spec: row["spec"], Unit: unit, Category: row["category"],
		}).Error
	case "products":
		if row["code"] == "" || row["name"] == "" {
			return errors.New("编码和名称必填")
		}
		unit := row["unit"]
		if unit == "" {
			unit = "pcs"
		}
		var existing model.Product
		if err := tx.WithContext(ctx).Where("code = ?", row["code"]).First(&existing).Error; err == nil {
			return tx.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
				"name": row["name"], "spec": row["spec"], "unit": unit, "category": row["category"],
			}).Error
		}
		return tx.WithContext(ctx).Create(&model.Product{
		ID: model.NewUUID(), Code: row["code"], Name: row["name"], Spec: row["spec"], Unit: unit, Category: row["category"],
		}).Error
	case "boms":
		if row["product_code"] == "" || row["material_code"] == "" {
			return errors.New("产品编码和物料编码必填")
		}
		var product model.Product
		if err := tx.WithContext(ctx).Where("code = ?", row["product_code"]).First(&product).Error; err != nil {
			return fmt.Errorf("产品不存在: %s", row["product_code"])
		}
		var material model.Material
		if err := tx.WithContext(ctx).Where("code = ?", row["material_code"]).First(&material).Error; err != nil {
			return fmt.Errorf("物料不存在: %s", row["material_code"])
		}
		version := row["version"]
		if version == "" {
			version = "1.0"
		}
		qty, _ := strconv.ParseFloat(row["quantity"], 64)
		if qty <= 0 {
			return errors.New("用量必须大于0")
		}
		var bom model.BOM
		err := tx.WithContext(ctx).Where("product_id = ? AND version = ?", product.ID, version).First(&bom).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			pid := product.ID
			bom = model.BOM{ID: model.NewUUID(), ProductID: &pid, Version: version, IsActive: true}
			if err := tx.WithContext(ctx).Create(&bom).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		unit := row["unit"]
		if unit == "" {
			unit = "pcs"
		}
		return tx.WithContext(ctx).Create(&model.BOMItem{
			ID: model.NewUUID(), BOMID: bom.ID, MaterialID: material.ID, Quantity: qty, Unit: unit,
		}).Error
	case "quality_inspections":
		if row["inspection_type"] == "" {
			return errors.New("检验类型必填")
		}
		result := row["result"]
		if result == "" {
			result = "pending"
		}
		defectCount, _ := strconv.Atoi(row["defect_count"])
		inspNo := row["inspection_no"]
		if inspNo == "" {
			var err error
			inspNo, err = docno.Sequential(ctx, tx, settings.Prefix(ctx, tx, "numbering.qr_prefix", "QR"), &model.QualityInspection{}, "inspection_no")
			if err != nil {
				return err
			}
		}
		var corr *model.ID
		if row["correlation_id"] != "" {
			id := model.NewID(row["correlation_id"])
			corr = &id
		}
		return tx.WithContext(ctx).Create(&model.QualityInspection{
			ID: model.NewUUID(), InspectionNo: inspNo, InspectionType: row["inspection_type"],
			SourceType: "import", SourceID: model.NewUUID(), Result: result, CorrelationID: corr,
			DefectCount: defectCount, InspectionDate: time.Now(),
		}).Error
	case "field_delivery_receipts", "field_installations", "field_acceptances", "field_assets":
		return s.importFieldRowWithTx(ctx, tx, entityType, row)
	default:
		return ErrUnsupported
	}
}

func (s *Service) fetchRows(ctx context.Context, entityType string, filter ExportFilter) ([]map[string]interface{}, error) {
	switch entityType {
	case "suppliers":
		var items []model.Supplier
		dbq := applyScope(s.db.WithContext(ctx), filter, false, false, false)
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapSuppliers(items), nil
	case "materials":
		var items []model.Material
		dbq := applyScope(s.db.WithContext(ctx), filter, false, false, false)
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapMaterials(items), nil
	case "products":
		var items []model.Product
		dbq := applyScope(s.db.WithContext(ctx), filter, false, false, false)
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapProducts(items), nil
	case "purchase_orders":
		var items []model.PurchaseOrder
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapPurchaseOrders(items), nil
	case "production_orders":
		var items []model.ProductionOrder
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapProductionOrders(items), nil
	case "quality_inspections":
		var items []model.QualityInspection
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.InspectionType != "" {
			dbq = dbq.Where("inspection_type = ?", filter.InspectionType)
		}
		if filter.Result != "" {
			dbq = dbq.Where("result = ?", filter.Result)
		}
		if err := dbq.Order("inspection_date DESC").Find(&items).Error; err != nil {
			return nil, err
		}
		return mapInspections(items), nil
	case "inventory":
		var items []model.Inventory
		if err := s.db.WithContext(ctx).Preload("Material").Preload("Warehouse").Find(&items).Error; err != nil {
			return nil, err
		}
		return mapInventory(items), nil
	case "boms":
		var items []model.BOMItem
		if err := s.db.WithContext(ctx).Preload("Material").Preload("BOM").Preload("BOM.Product").Find(&items).Error; err != nil {
			return nil, err
		}
		return mapBOMItems(items), nil
	case "customers":
		var items []model.Customer
		dbq := s.db.WithContext(ctx)
		if len(filter.IDs) > 0 {
			dbq = dbq.Where("id IN ?", filter.IDs)
		}
		if err := dbq.Order("code ASC").Find(&items).Error; err != nil {
			return nil, err
		}
		return mapCustomers(items), nil
	case "sales_orders":
		var items []model.SalesOrder
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Preload("Customer").Find(&items).Error; err != nil {
			return nil, err
		}
		return mapSalesOrders(items), nil
	case "shipments":
		var items []model.Shipment
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapShipments(items), nil
	case "outbound_orders":
		var items []model.OutboundOrder
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapOutboundOrders(items), nil
	case "projects":
		var items []model.Project
		dbq := s.db.WithContext(ctx)
		if filter.ProjectID != "" {
			dbq = dbq.Where("id = ?", filter.ProjectID)
		}
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if len(filter.IDs) > 0 {
			dbq = dbq.Where("id IN ?", filter.IDs)
		}
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapProjects(items), nil
	case "field_delivery_receipts", "field_installations", "field_acceptances", "field_assets":
		moduleType := fieldModuleType(entityType)
		var items []model.FieldDocument
		dbq := applyScope(s.db.WithContext(ctx).Where("module_type = ?", moduleType), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapFieldDocuments(items), nil
	case "invoices":
		var items []model.Invoice
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Find(&items).Error; err != nil {
			return nil, err
		}
		return mapInvoices(items), nil
	case "payments":
		var items []model.Payment
		dbq := s.db.WithContext(ctx)
		if len(filter.IDs) > 0 {
			dbq = dbq.Where("id IN ?", filter.IDs)
		}
		if err := dbq.Preload("Invoice").Find(&items).Error; err != nil {
			return nil, err
		}
		return mapPayments(items), nil
	case "contracts":
		var items []model.Contract
		dbq := applyScope(s.db.WithContext(ctx), filter, true, true, true)
		if filter.Status != "" {
			dbq = dbq.Where("status = ?", filter.Status)
		}
		if err := dbq.Order("created_at DESC").Find(&items).Error; err != nil {
			return nil, err
		}
		return mapContracts(items), nil
	default:
		return nil, ErrUnsupported
	}
}

func mapSuppliers(items []model.Supplier) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, s := range items {
		out[i] = map[string]interface{}{"code": s.Code, "name": s.Name, "contact_name": s.ContactName, "contact_phone": s.ContactPhone, "status": s.Status}
	}
	return out
}

func mapMaterials(items []model.Material) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, m := range items {
		out[i] = map[string]interface{}{"code": m.Code, "name": m.Name, "spec": m.Spec, "unit": m.Unit, "category": m.Category}
	}
	return out
}

func mapProducts(items []model.Product) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, p := range items {
		out[i] = map[string]interface{}{"code": p.Code, "name": p.Name, "spec": p.Spec, "unit": p.Unit, "category": p.Category}
	}
	return out
}

func mapPurchaseOrders(items []model.PurchaseOrder) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, o := range items {
		out[i] = map[string]interface{}{"order_no": o.PurchaseOrderNo, "status": o.Status, "total_amount": o.TotalAmount, "order_date": o.OrderDate.Format("2006-01-02")}
	}
	return out
}

func mapProductionOrders(items []model.ProductionOrder) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, o := range items {
		out[i] = map[string]interface{}{"order_no": o.ProductionOrderNo, "status": o.Status, "planned_qty": o.PlannedQty, "actual_qty": o.ActualQty}
	}
	return out
}

func mapInspections(items []model.QualityInspection) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, in := range items {
		out[i] = map[string]interface{}{"inspection_no": in.InspectionNo, "inspection_type": in.InspectionType, "result": in.Result, "defect_count": in.DefectCount, "inspection_date": in.InspectionDate.Format("2006-01-02 15:04")}
	}
	return out
}

func mapInventory(items []model.Inventory) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, inv := range items {
		matCode, whCode := "", ""
		if inv.Material != nil {
			matCode = inv.Material.Code
		}
		if inv.Warehouse != nil {
			whCode = inv.Warehouse.Code
		}
		out[i] = map[string]interface{}{"material_code": matCode, "warehouse_code": whCode, "lot_no": inv.LotNo, "quantity": inv.Quantity}
	}
	return out
}

func mapBOMItems(items []model.BOMItem) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, item := range items {
		prodCode, matCode := "", ""
		version := ""
		if item.BOM != nil {
			version = item.BOM.Version
			if item.BOM.Product != nil {
				prodCode = item.BOM.Product.Code
			}
		}
		if item.Material != nil {
			matCode = item.Material.Code
		}
		out[i] = map[string]interface{}{"product_code": prodCode, "version": version, "material_code": matCode, "quantity": item.Quantity, "unit": item.Unit}
	}
	return out
}

func mapCustomers(items []model.Customer) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, c := range items {
		out[i] = map[string]interface{}{
			"code": c.Code, "name": c.Name,
			"contact_name": c.ContactName, "contact_phone": c.ContactPhone,
			"contact_email": c.ContactEmail, "address": c.Address,
		}
	}
	return out
}

func mapSalesOrders(items []model.SalesOrder) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, o := range items {
		customerName := ""
		if o.Customer != nil {
			customerName = o.Customer.Name
		}
		out[i] = map[string]interface{}{
			"order_no": o.SalesOrderNo, "customer_name": customerName, "status": o.Status,
			"total_amount": o.TotalAmount, "correlation_id": o.CorrelationID.String(),
		}
	}
	return out
}

func mapShipments(items []model.Shipment) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, sh := range items {
		out[i] = map[string]interface{}{
			"shipment_no": sh.ShipmentNo, "status": sh.Status, "carrier": sh.Carrier,
			"tracking_no": sh.TrackingNo, "correlation_id": sh.CorrelationID.String(),
		}
	}
	return out
}

func mapInvoices(items []model.Invoice) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, inv := range items {
		issueDate := ""
		if inv.IssueDate != nil {
			issueDate = inv.IssueDate.Format("2006-01-02")
		}
		out[i] = map[string]interface{}{
			"invoice_no": inv.InvoiceNo, "status": inv.Status,
			"total_amount": inv.TotalAmount, "tax_amount": inv.TaxAmount, "issue_date": issueDate,
		}
	}
	return out
}

func mapPayments(items []model.Payment) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, p := range items {
		invoiceNo := ""
		if p.Invoice != nil {
			invoiceNo = p.Invoice.InvoiceNo
		}
		paidAt := ""
		if !p.PaidAt.IsZero() {
			paidAt = p.PaidAt.Format("2006-01-02 15:04")
		}
		out[i] = map[string]interface{}{
			"payment_no": p.PaymentNo, "invoice_no": invoiceNo,
			"amount": p.Amount, "payment_method": p.PaymentMethod,
			"paid_at": paidAt,
		}
	}
	return out
}

func mapContracts(items []model.Contract) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, c := range items {
		out[i] = map[string]interface{}{
			"contract_no": c.ContractNo, "title": c.Title, "contract_type": c.ContractType,
			"status": c.Status, "total_amount": c.TotalAmount,
		}
	}
	return out
}

func mapOutboundOrders(items []model.OutboundOrder) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, o := range items {
		out[i] = map[string]interface{}{
			"doc_no": o.OutboundOrderNo, "status": o.Status, "lot_no": o.LotNo,
			"quantity": o.Quantity, "correlation_id": o.CorrelationID.String(),
		}
	}
	return out
}

func mapProjects(items []model.Project) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, p := range items {
		out[i] = map[string]interface{}{
			"code": p.Code, "name": p.Name, "flow_line_id": p.FlowLineID,
			"current_stage": p.CurrentStage, "status": p.Status,
		}
	}
	return out
}

func mapFieldDocuments(items []model.FieldDocument) []map[string]interface{} {
	out := make([]map[string]interface{}, len(items))
	for i, d := range items {
		out[i] = map[string]interface{}{
			"doc_no": d.FieldDocNo, "status": d.Status,
			"correlation_id": d.CorrelationID.String(), "remark": d.Remark,
		}
	}
	return out
}

func fieldModuleType(entityType string) string {
	switch entityType {
	case "field_delivery_receipts":
		return "delivery_receipt"
	case "field_installations":
		return "installation"
	case "field_acceptances":
		return "acceptance"
	case "field_assets":
		return "asset"
	default:
		return entityType
	}
}

func (s *Service) importFieldRow(ctx context.Context, entityType string, row map[string]string) error {
	return s.importFieldRowWithTx(ctx, s.db, entityType, row)
}

func (s *Service) importFieldRowWithTx(ctx context.Context, tx *gorm.DB, entityType string, row map[string]string) error {
	docNo := row["doc_no"]
	if docNo == "" {
		return errors.New("单号必填")
	}
	status := row["status"]
	if status == "" {
		status = "draft"
	}
	corr := model.NewUUID()
	if row["correlation_id"] != "" {
		corr = model.NewID(row["correlation_id"])
	}
	var existing model.FieldDocument
	moduleType := fieldModuleType(entityType)
	if err := tx.WithContext(ctx).Where("field_doc_no = ?", docNo).First(&existing).Error; err == nil {
		return tx.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
			"status": status, "remark": row["remark"],
		}).Error
	}
	return tx.WithContext(ctx).Create(&model.FieldDocument{
		ID: model.NewUUID(), ModuleType: moduleType, FieldDocNo: docNo,
		CorrelationID: corr, Status: status, Remark: row["remark"],
	}).Error
}

func ptrTime(t time.Time) *time.Time { return &t }
