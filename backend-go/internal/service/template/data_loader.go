package template

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// EntityTypeService 实体类型字典服务
type EntityTypeService struct {
	db *gorm.DB
}

func NewEntityTypeService(db *gorm.DB) *EntityTypeService {
	return &EntityTypeService{db: db}
}

type EntityTypeInput struct {
	EntityKey   string `json:"entity_key" binding:"required"`
	LegacyKeys  string `json:"legacy_keys"`
	Label       string `json:"label" binding:"required"`
	Category    string `json:"category" binding:"required"`
	TableName   string `json:"table_name"`
	PKColumn    string `json:"pk_column"`
	HasReport   bool   `json:"has_report"`
	HasTemplate bool   `json:"has_template"`
	HasProcess  bool   `json:"has_process"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	IsActive    *bool  `json:"is_active"`
}

func (s *EntityTypeService) List(ctx context.Context, category string, activeOnly bool) ([]model.EntityType, error) {
	q := s.db.WithContext(ctx).Model(&model.EntityType{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	var out []model.EntityType
	if err := q.Order("sort_order ASC, label ASC").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (s *EntityTypeService) Get(ctx context.Context, key string) (*model.EntityType, error) {
	var et model.EntityType
	if err := s.db.WithContext(ctx).First(&et, "entity_key = ?", key).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &et, nil
}

func (s *EntityTypeService) Create(ctx context.Context, in EntityTypeInput) (*model.EntityType, error) {
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	if in.PKColumn == "" {
		in.PKColumn = "id"
	}
	et := &model.EntityType{
		ID:          model.NewUUID(),
		EntityKey:   in.EntityKey,
		LegacyKeys:  in.LegacyKeys,
		Label:       in.Label,
		Category:    in.Category,
		TableRef:    in.TableName,
		PKColumn:    in.PKColumn,
		HasReport:   in.HasReport,
		HasTemplate: in.HasTemplate,
		HasProcess:  in.HasProcess,
		Icon:        in.Icon,
		Description: in.Description,
		SortOrder:   in.SortOrder,
		IsActive:    active,
	}
	if err := s.db.WithContext(ctx).Create(et).Error; err != nil {
		return nil, err
	}
	return et, nil
}

func (s *EntityTypeService) Update(ctx context.Context, key string, in EntityTypeInput) (*model.EntityType, error) {
	et, err := s.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.Label != "" {
		updates["label"] = in.Label
	}
	if in.Category != "" {
		updates["category"] = in.Category
	}
	if in.TableName != "" {
		updates["table_name"] = in.TableName
	}
	if in.PKColumn != "" {
		updates["pk_column"] = in.PKColumn
	}
	updates["legacy_keys"] = in.LegacyKeys
	updates["has_report"] = in.HasReport
	updates["has_template"] = in.HasTemplate
	updates["has_process"] = in.HasProcess
	updates["icon"] = in.Icon
	updates["description"] = in.Description
	updates["sort_order"] = in.SortOrder
	if in.IsActive != nil {
		updates["is_active"] = *in.IsActive
	}
	if err := s.db.WithContext(ctx).Model(et).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.Get(ctx, key)
}

func (s *EntityTypeService) Delete(ctx context.Context, key string) error {
	res := s.db.WithContext(ctx).Delete(&model.EntityType{}, "entity_key = ?", key)
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return res.Error
}

// ResolveEntityKey 把 legacy key 解析为规范 entity_key
// 用于兼容老调用 (例如 "quality_report" → "quality.iqc")
func (s *BindingService) ResolveEntityKey(ctx context.Context, key string) (string, error) {
	if key == "" {
		return "", nil
	}
	var et model.EntityType
	if err := s.db.WithContext(ctx).First(&et, "entity_key = ?", key).Error; err == nil {
		return et.EntityKey, nil
	}
	// 尝试 legacy_keys 匹配
	var ets []model.EntityType
	if err := s.db.WithContext(ctx).Where("legacy_keys IS NOT NULL AND legacy_keys <> ''").Find(&ets).Error; err != nil {
		return key, nil
	}
	for _, candidate := range ets {
		if candidate.LegacyKeys == "" {
			continue
		}
		var legacy []string
		if err := json.Unmarshal([]byte(candidate.LegacyKeys), &legacy); err != nil {
			continue
		}
		for _, lk := range legacy {
			if strings.EqualFold(lk, key) {
				return candidate.EntityKey, nil
			}
		}
	}
	return key, nil
}

// DataLoader 通用数据加载器
// 根据 entity_type 从对应业务表组装渲染数据
// 设计: 旁路, 不重写现有 buildXxxData, 各 loader 函数复用现有 GORM 查询

type DataLoader struct {
	db *gorm.DB
}

func NewDataLoader(db *gorm.DB) *DataLoader {
	return &DataLoader{db: db}
}

// Load 通用入口
func (d *DataLoader) Load(ctx context.Context, entityType, entityID string) (map[string]interface{}, error) {
	if entityType == "" || entityID == "" {
		return nil, errors.New("entity_type 与 entity_id 必填")
	}
	switch entityType {
	case "production.order":
		return d.loadProductionOrder(ctx, entityID)
	case "purchase.order":
		return d.loadPurchaseOrder(ctx, entityID)
	case "shipment":
		return d.loadShipment(ctx, entityID)
	case "goods.batch":
		return d.loadGoodsBatch(ctx, entityID)
	case "material":
		return d.loadMaterial(ctx, entityID)
	case "quality.iqc", "quality.ipqc", "quality.fqc", "quality.oqc":
		return d.loadQualityInspection(ctx, entityID)
	case "field.acceptance", "field.delivery", "field.installation", "field.asset":
		return d.loadFieldDocument(ctx, entityID)
	default:
		return nil, fmt.Errorf("暂未支持 entity_type=%s 的通用加载", entityType)
	}
}

// loadProductionOrder 加载生产工单
func (d *DataLoader) loadProductionOrder(ctx context.Context, id string) (map[string]interface{}, error) {
	var po struct {
		ID            string
		OrderNo       string
		ProductCode   string
		ProductName   string
		Quantity      float64
		Status        string
		PlanStartDate *time.Time
		PlanEndDate   *time.Time
		Remark        string
	}
	if err := d.db.WithContext(ctx).
		Table("production_orders").
		Select("id, order_no AS orderno, product_code AS productcode, product_name AS productname, quantity, status, plan_start_date AS planstartdate, plan_end_date AS planenddate, remark").
		Where("id = ?", id).
		Scan(&po).Error; err != nil {
		return nil, err
	}
	data := map[string]interface{}{
		"OrderNo":      po.OrderNo,
		"ProductCode":  po.ProductCode,
		"ProductName":  po.ProductName,
		"Quantity":     po.Quantity,
		"Status":       po.Status,
		"PlanStart":    formatTimePtr(po.PlanStartDate),
		"PlanEnd":      formatTimePtr(po.PlanEndDate),
		"Remark":       po.Remark,
		"GeneratedAt":  time.Now().Format("2006-01-02 15:04:05"),
		"EntityType":   "production.order",
		"EntityID":     id,
		// 工序相关: 通过 production_orders.current_stage / flow_line_id 注入
	}
	// 工序阶段补充
	var stage struct {
		CurrentStage string
		FlowLineID   string
	}
	_ = d.db.WithContext(ctx).Table("production_orders").
		Select("current_stage AS currentstage, flow_line_id AS flowlineid").
		Where("id = ?", id).Scan(&stage).Error
	if stage.CurrentStage != "" {
		data["CurrentStage"] = stage.CurrentStage
	}
	if stage.FlowLineID != "" {
		data["FlowLineID"] = stage.FlowLineID
	}
	return data, nil
}

// loadPurchaseOrder 采购订单
func (d *DataLoader) loadPurchaseOrder(ctx context.Context, id string) (map[string]interface{}, error) {
	var po struct {
		ID            string
		OrderNo       string
		SupplierID    string
		SupplierName  string
		MaterialCode  string
		MaterialName  string
		Quantity      float64
		UnitPrice     float64
		TotalAmount   float64
		Status        string
		OrderDate     *time.Time
		ExpectedDate  *time.Time
		Remark        string
	}
	if err := d.db.WithContext(ctx).Table("purchase_orders").
		Select(`id, order_no AS orderno, supplier_id AS supplierid, supplier_name AS suppliername,
		        material_code AS materialcode, material_name AS materialname,
		        quantity, unit_price AS unitprice, total_amount AS totalamount,
		        status, order_date AS orderdate, expected_date AS expecteddate, remark`).
		Where("id = ?", id).Scan(&po).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"OrderNo":      po.OrderNo,
		"SupplierID":   po.SupplierID,
		"SupplierName": po.SupplierName,
		"MaterialCode": po.MaterialCode,
		"MaterialName": po.MaterialName,
		"Quantity":     po.Quantity,
		"UnitPrice":    po.UnitPrice,
		"TotalAmount":  po.TotalAmount,
		"Status":       po.Status,
		"OrderDate":    formatTimePtr(po.OrderDate),
		"ExpectedDate": formatTimePtr(po.ExpectedDate),
		"Remark":       po.Remark,
		"GeneratedAt":  time.Now().Format("2006-01-02 15:04:05"),
		"EntityType":   "purchase.order",
		"EntityID":     id,
	}, nil
}

// loadShipment 发货单
func (d *DataLoader) loadShipment(ctx context.Context, id string) (map[string]interface{}, error) {
	var s struct {
		ID            string
		ShipmentNo    string
		CustomerName  string
		Carrier       string
		TrackingNo    string
		Address       string
		TotalWeight   float64
		Status        string
		ShippedAt     *time.Time
		Remark        string
	}
	if err := d.db.WithContext(ctx).Table("shipments").
		Select(`id, shipment_no AS shipmentno, customer_name AS customername, carrier,
		        tracking_no AS trackingno, address, total_weight AS totalweight, status,
		        shipped_at AS shippedat, remark`).
		Where("id = ?", id).Scan(&s).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"ShipmentNo":   s.ShipmentNo,
		"CustomerName": s.CustomerName,
		"Carrier":      s.Carrier,
		"TrackingNo":   s.TrackingNo,
		"Address":      s.Address,
		"TotalWeight":  s.TotalWeight,
		"Status":       s.Status,
		"ShippedAt":    formatTimePtr(s.ShippedAt),
		"Remark":       s.Remark,
		"GeneratedAt":  time.Now().Format("2006-01-02 15:04:05"),
		"EntityType":   "shipment",
		"EntityID":     id,
	}, nil
}

// loadGoodsBatch 物料批次(磁盘)
func (d *DataLoader) loadGoodsBatch(ctx context.Context, id string) (map[string]interface{}, error) {
	var b struct {
		ID            string
		BatchNo       string
		MaterialCode  string
		MaterialName  string
		Quantity      float64
		Unit          string
		ProductionDate *time.Time
		ExpiryDate    *time.Time
		Status        string
		SourceOrder   string
		Location      string
	}
	if err := d.db.WithContext(ctx).Table("goods_batches").
		Select(`id, batch_no AS batchno, material_code AS materialcode, material_name AS materialname,
		        quantity, unit, production_date AS productiondate, expiry_date AS expirydate,
		        status, source_order AS sourceorder, location`).
		Where("id = ?", id).Scan(&b).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"BatchNo":        b.BatchNo,
		"MaterialCode":   b.MaterialCode,
		"MaterialName":   b.MaterialName,
		"Quantity":       b.Quantity,
		"Unit":           b.Unit,
		"ProductionDate": formatTimePtr(b.ProductionDate),
		"ExpiryDate":     formatTimePtr(b.ExpiryDate),
		"Status":         b.Status,
		"SourceOrder":    b.SourceOrder,
		"Location":       b.Location,
		"GeneratedAt":    time.Now().Format("2006-01-02 15:04:05"),
		"EntityType":     "goods.batch",
		"EntityID":       id,
	}, nil
}

// loadMaterial 物料主数据
func (d *DataLoader) loadMaterial(ctx context.Context, id string) (map[string]interface{}, error) {
	var m struct {
		ID            string
		MaterialCode  string
		MaterialName  string
		Category      string
		Specification string
		Unit          string
		StockQuantity float64
		SafeStock     float64
		Status        string
	}
	if err := d.db.WithContext(ctx).Table("materials").
		Select(`id, material_code AS materialcode, material_name AS materialname, category,
		        specification, unit, stock_quantity AS stockquantity, safe_stock AS safestock, status`).
		Where("id = ?", id).Scan(&m).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"MaterialCode":  m.MaterialCode,
		"MaterialName":  m.MaterialName,
		"Category":      m.Category,
		"Specification": m.Specification,
		"Unit":          m.Unit,
		"StockQuantity": m.StockQuantity,
		"SafeStock":     m.SafeStock,
		"Status":        m.Status,
		"GeneratedAt":   time.Now().Format("2006-01-02 15:04:05"),
		"EntityType":    "material",
		"EntityID":      id,
	}, nil
}

// loadQualityInspection 质检单(参考实现, 不重写现有 buildQualityData)
func (d *DataLoader) loadQualityInspection(ctx context.Context, id string) (map[string]interface{}, error) {
	var insp struct {
		ID             string
		InspectionNo   string
		InspectionType string
		Result         string
		DefectCount    int
		Inspector      string
		InspectionDate *time.Time
		Remark         string
	}
	if err := d.db.WithContext(ctx).Table("quality_inspections").
		Select(`id, inspection_no AS inspectionno, inspection_type AS inspectiontype,
		        result, defect_count AS defectcount, inspector,
		        inspection_date AS inspectiondate, remark`).
		Where("id = ?", id).Scan(&insp).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"InspectionNo":   insp.InspectionNo,
		"InspectionType": insp.InspectionType,
		"Result":         insp.Result,
		"DefectCount":    insp.DefectCount,
		"Inspector":      insp.Inspector,
		"InspectionDate": formatTimePtr(insp.InspectionDate),
		"Remark":         insp.Remark,
		"GeneratedAt":    time.Now().Format("2006-01-02 15:04:05"),
		"EntityType":     "quality",
		"EntityID":       id,
	}, nil
}

// loadFieldDocument 现场单据
func (d *DataLoader) loadFieldDocument(ctx context.Context, id string) (map[string]interface{}, error) {
	var f struct {
		ID         string
		DocNo      string
		DocType    string
		Title      string
		Location   string
		Operator   string
		Status     string
		OccurredAt *time.Time
		Extra      []byte
		Remark     string
	}
	if err := d.db.WithContext(ctx).Table("field_documents").
		Select(`id, doc_no AS docno, doc_type AS doctype, title, location, operator, status,
		        occurred_at AS occurredat, extra, remark`).
		Where("id = ?", id).Scan(&f).Error; err != nil {
		return nil, err
	}
	data := map[string]interface{}{
		"DocNo":       f.DocNo,
		"DocType":     f.DocType,
		"Title":       f.Title,
		"Location":    f.Location,
		"Operator":    f.Operator,
		"Status":      f.Status,
		"OccurredAt":  formatTimePtr(f.OccurredAt),
		"Remark":      f.Remark,
		"GeneratedAt": time.Now().Format("2006-01-02 15:04:05"),
		"EntityType":  "field",
		"EntityID":    id,
	}
	// 平展 extra JSON 到 data
	if len(f.Extra) > 0 {
		var extraMap map[string]interface{}
		if err := json.Unmarshal(f.Extra, &extraMap); err == nil {
			for k, v := range extraMap {
				if _, exists := data[k]; !exists {
					data[k] = v
				}
			}
		}
	}
	return data, nil
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
