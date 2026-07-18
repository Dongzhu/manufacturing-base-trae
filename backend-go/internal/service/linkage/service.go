package linkage

import (
	"context"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"gorm.io/gorm"
)

// EntityLink 同一链路 ID 下的业务单据关联项
type EntityLink struct {
	EntityType    string     `json:"entity_type"`
	EntityID      string     `json:"entity_id"`
	DocNo         string     `json:"doc_no"`
	Stage         string     `json:"stage"`
	Status        string     `json:"status"`
	ProjectID     *model.ID  `json:"project_id,omitempty"`
	BatchID       *model.ID  `json:"batch_id,omitempty"`
	CorrelationID model.ID   `json:"correlation_id"`
	SourceType    string     `json:"source_type,omitempty"`
	SourceID      *string    `json:"source_id,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	RouteHint     string     `json:"route_hint"`
}

// LinkGraph 链路关联视图：容器 + 单据 + 主线工序 + 反向查看上下文
type LinkGraph struct {
	CorrelationID model.ID     `json:"correlation_id"`
	Project       *Container   `json:"project,omitempty"`
	Batch         *Container   `json:"batch,omitempty"`
	FlowLineID    string       `json:"flow_line_id,omitempty"`
	CurrentStage  string           `json:"current_stage,omitempty"`
	Context       *LinkContext     `json:"context,omitempty"`
	Attachments   []LinkAttachment `json:"attachments,omitempty"`
	Links         []EntityLink     `json:"links"`
}

type Container struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) BuildLinkGraph(ctx context.Context, correlationID model.ID) (*LinkGraph, error) {
	graph := &LinkGraph{CorrelationID: correlationID, Links: []EntityLink{}}
	corrStr := correlationID.String()

	// 收集所有需要查询的correlation_id
	correlationIDs := []string{corrStr}

	var projID *model.ID

	// 解析容器：批次优先于项目
	var batch model.GoodsBatch
	if err := s.db.WithContext(ctx).Where("correlation_id = ?", corrStr).First(&batch).Error; err == nil {
		batchName := batch.LotNo
		if batch.MaterialID != nil {
			var mat model.Material
			if err := s.db.WithContext(ctx).First(&mat, "id = ?", *batch.MaterialID).Error; err == nil {
				batchName = mat.Name + " (" + batch.LotNo + ")"
			}
		}
		graph.Batch = &Container{ID: batch.ID.String(), Code: batch.LotNo, Name: batchName}
		graph.FlowLineID = batch.FlowLineID
		graph.CurrentStage = batch.CurrentStage
		pid := batch.ProjectID
		projID = &pid
		var proj model.Project
		if err := s.db.WithContext(ctx).First(&proj, "id = ?", batch.ProjectID).Error; err == nil {
			graph.Project = &Container{ID: proj.ID.String(), Code: proj.Code, Name: proj.Name}
		}
	} else {
		var proj model.Project
		if err := s.db.WithContext(ctx).Where("root_correlation_id = ?", corrStr).First(&proj).Error; err == nil {
			graph.Project = &Container{ID: proj.ID.String(), Code: proj.Code, Name: proj.Name}
			graph.FlowLineID = proj.FlowLineID
			graph.CurrentStage = proj.CurrentStage
			pid := proj.ID
			projID = &pid
		}
	}

	// 获取项目下所有批次的correlation_id（无论入口是批次还是项目）
	if projID != nil {
		var batches []model.GoodsBatch
		dberr.LogWarn("linkage find batches by project", s.db.WithContext(ctx).Where("project_id = ?", *projID).Find(&batches).Error)
		for _, b := range batches {
			corrIDs := b.CorrelationID.String()
			if corrIDs != corrStr {
				correlationIDs = append(correlationIDs, corrIDs)
			}
		}
	}

	s.appendPurchaseOrders(ctx, correlationIDs, graph)
	s.appendProductionOrders(ctx, correlationIDs, graph)
	s.appendInspections(ctx, correlationIDs, graph)
	s.appendOutbound(ctx, correlationIDs, graph)
	s.appendShipments(ctx, correlationIDs, graph)
	s.appendFieldDocs(ctx, correlationIDs, graph)
	s.appendInvoices(ctx, correlationIDs, graph)
	s.appendContracts(ctx, correlationIDs, graph)
	s.appendSalesOrders(ctx, correlationIDs, graph)
	s.appendPayments(ctx, correlationIDs, graph)
	s.buildContext(ctx, correlationID, graph)
	s.appendAttachments(ctx, graph)

	return graph, nil
}

func (s *Service) appendPurchaseOrders(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.PurchaseOrder
	dberr.LogWarn("linkage find purchase_orders", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, o := range items {
		g.Links = append(g.Links, EntityLink{
			EntityType: "purchase_order", EntityID: o.ID.String(), DocNo: o.PurchaseOrderNo, Stage: "procurement",
			Status: o.Status, ProjectID: o.ProjectID, BatchID: o.BatchID, CorrelationID: o.CorrelationID,
			CreatedAt: o.CreatedAt, RouteHint: "purchase-order-detail",
		})
	}
}

func (s *Service) appendProductionOrders(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.ProductionOrder
	dberr.LogWarn("linkage find production_orders", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, o := range items {
		g.Links = append(g.Links, EntityLink{
			EntityType: "production_order", EntityID: o.ID.String(), DocNo: o.ProductionOrderNo, Stage: "production",
			Status: o.Status, ProjectID: o.ProjectID, BatchID: o.BatchID, CorrelationID: o.CorrelationID,
			CreatedAt: o.CreatedAt, RouteHint: "production-order-detail",
		})
	}
}

func (s *Service) appendInspections(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.QualityInspection
	dberr.LogWarn("linkage find inspections", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, in := range items {
		srcID := in.SourceID.String()
		// 根据检验类型映射到正确的工序阶段
		stage := "quality_incoming"
		if in.InspectionType == "FQC" {
			stage = "quality_final"
		}
		g.Links = append(g.Links, EntityLink{
			EntityType: "quality_inspection", EntityID: in.ID.String(), DocNo: in.InspectionNo, Stage: stage,
			Status: in.Result, ProjectID: in.ProjectID, BatchID: in.BatchID,
			CorrelationID: derefID(in.CorrelationID), SourceType: in.SourceType, SourceID: &srcID,
			CreatedAt: in.CreatedAt, RouteHint: "inspection-detail",
		})
	}
}

func (s *Service) appendOutbound(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.OutboundOrder
	dberr.LogWarn("linkage find outbound_orders", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, o := range items {
		g.Links = append(g.Links, EntityLink{
			EntityType: "outbound_order", EntityID: o.ID.String(), DocNo: o.OutboundOrderNo, Stage: "outbound",
			Status: o.Status, ProjectID: o.ProjectID, BatchID: o.BatchID, CorrelationID: o.CorrelationID,
			CreatedAt: o.CreatedAt, RouteHint: "warehouse-outbound-detail",
		})
	}
}

func (s *Service) appendShipments(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.Shipment
	dberr.LogWarn("linkage find shipments", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, sh := range items {
		g.Links = append(g.Links, EntityLink{
			EntityType: "shipment", EntityID: sh.ID.String(), DocNo: sh.ShipmentNo, Stage: "shipping",
			Status: sh.Status, CorrelationID: sh.CorrelationID,
			CreatedAt: sh.CreatedAt, RouteHint: "shipment-detail",
		})
	}
}

func (s *Service) appendFieldDocs(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.FieldDocument
	dberr.LogWarn("linkage find field_docs", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	stageMap := map[string]string{
		"delivery_receipt": "delivery-receipt",
		"installation":     "installation",
		"acceptance":       "acceptance",
		"asset":            "assets",
	}
	routeMap := map[string]string{
		"delivery_receipt": "delivery-receipt-detail",
		"installation":     "installation-detail",
		"acceptance":       "acceptance-detail",
		"asset":            "asset-detail",
	}
	for _, d := range items {
		g.Links = append(g.Links, EntityLink{
			EntityType: "field_document", EntityID: d.ID.String(), DocNo: d.FieldDocNo,
			Stage: stageMap[d.ModuleType], Status: d.Status,
			ProjectID: d.ProjectID, BatchID: d.BatchID, CorrelationID: d.CorrelationID,
			SourceType: d.ModuleType, CreatedAt: d.CreatedAt, RouteHint: routeMap[d.ModuleType],
		})
	}
}

func (s *Service) appendContracts(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.Contract
	dberr.LogWarn("linkage find contracts", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, c := range items {
		stage := c.Stage
		if stage == "" {
			stage = "procurement"
		}
		refStr := ""
		if c.ReferenceID != nil {
			refStr = c.ReferenceID.String()
		}
		g.Links = append(g.Links, EntityLink{
			EntityType: "contract", EntityID: c.ID.String(), DocNo: c.ContractNo, Stage: stage,
			Status: c.Status, ProjectID: c.ProjectID, BatchID: c.BatchID, CorrelationID: c.CorrelationID,
			SourceType: c.ReferenceType, SourceID: strPtr(refStr),
			CreatedAt: c.CreatedAt, RouteHint: "contract-detail",
		})
	}
}

func (s *Service) appendInvoices(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.Invoice
	dberr.LogWarn("linkage find invoices", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, inv := range items {
		refID := inv.ReferenceID.String()
		g.Links = append(g.Links, EntityLink{
			EntityType: "invoice", EntityID: inv.ID.String(), DocNo: inv.InvoiceNo, Stage: "procurement",
			Status: inv.Status, CorrelationID: derefID(inv.CorrelationID),
			SourceType: inv.ReferenceType, SourceID: &refID,
			CreatedAt: inv.CreatedAt, RouteHint: "finance-invoice-detail",
		})
	}
}

func (s *Service) appendSalesOrders(ctx context.Context, corr []string, g *LinkGraph) {
	var items []model.SalesOrder
	dberr.LogWarn("linkage find sales_orders", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Order("created_at ASC").Find(&items).Error)
	for _, o := range items {
		g.Links = append(g.Links, EntityLink{
			EntityType: "sales_order", EntityID: o.ID.String(), DocNo: o.SalesOrderNo, Stage: "shipping",
			Status: o.Status, CorrelationID: o.CorrelationID,
			CreatedAt: o.CreatedAt, RouteHint: "sales-order-detail",
		})
	}
}

func (s *Service) appendPayments(ctx context.Context, corr []string, g *LinkGraph) {
	var invoices []model.Invoice
	dberr.LogWarn("linkage find invoices for payments", s.db.WithContext(ctx).Where("correlation_id IN ?", corr).Find(&invoices).Error)
	if len(invoices) == 0 {
		return
	}
	invIDs := make([]model.ID, len(invoices))
	for i, inv := range invoices {
		invIDs[i] = inv.ID
	}
	var payments []model.Payment
	dberr.LogWarn("linkage find payments", s.db.WithContext(ctx).Where("invoice_id IN ?", invIDs).Order("created_at ASC").Find(&payments).Error)
	for _, p := range payments {
		g.Links = append(g.Links, EntityLink{
			EntityType: "payment", EntityID: p.ID.String(), DocNo: p.PaymentNo, Stage: "procurement",
			Status: "recorded", CorrelationID: derefID(invoices[0].CorrelationID),
			CreatedAt: p.CreatedAt, RouteHint: "finance-payments",
		})
	}
}

func derefID(p *model.ID) model.ID {
	if p == nil || p.IsEmpty() {
		return model.ID("")
	}
	return *p
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
