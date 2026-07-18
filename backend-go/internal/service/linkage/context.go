package linkage

import (
	"context"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// GoodsInfo 关联货物/批次摘要
type GoodsInfo struct {
	BatchID      string  `json:"batch_id,omitempty"`
	LotNo        string    `json:"lot_no"`
	MaterialName string    `json:"material_name"`
	MaterialSpec string    `json:"material_spec,omitempty"`
	Quantity     float64   `json:"quantity"`
	Unit         string    `json:"unit"`
}

// ProductInfo 产品摘要
type ProductInfo struct {
	ID   model.ID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
	Spec string    `json:"spec"`
	Unit string    `json:"unit,omitempty"`
}

// ComponentItem BOM 组成部件 / 核心原材料
type ComponentItem struct {
	MaterialID   model.ID `json:"material_id"`
	MaterialCode string    `json:"material_code"`
	MaterialName string    `json:"material_name"`
	Spec         string    `json:"spec"`
	Quantity     float64   `json:"quantity"`
	Unit         string    `json:"unit"`
}

// DeliveryStatus 交付状态摘要
type DeliveryStatus struct {
	Stage      string    `json:"stage"`
	Status     string    `json:"status"`
	DocNo      string    `json:"doc_no,omitempty"`
	EntityType string    `json:"entity_type,omitempty"`
	EntityID   string `json:"entity_id,omitempty"`
	RouteHint  string    `json:"route_hint,omitempty"`
}

// LinkContext 反向查看所需的关联上下文
type LinkContext struct {
	Goods      *GoodsInfo      `json:"goods,omitempty"`
	Product    *ProductInfo    `json:"product,omitempty"`
	Components []ComponentItem `json:"components,omitempty"`
	Delivery   *DeliveryStatus `json:"delivery,omitempty"`
}

func (s *Service) buildContext(ctx context.Context, correlationID model.ID, graph *LinkGraph) {
	linkCtx := &LinkContext{}
	s.fillGoods(ctx, correlationID, linkCtx)
	s.fillProductAndComponents(ctx, correlationID, linkCtx)
	s.fillDelivery(ctx, correlationID, graph, linkCtx)
	if linkCtx.Goods != nil || linkCtx.Product != nil || len(linkCtx.Components) > 0 || linkCtx.Delivery != nil {
		graph.Context = linkCtx
	}
}

func (s *Service) fillGoods(ctx context.Context, correlationID model.ID, linkCtx *LinkContext) {
	var batch model.GoodsBatch
	if err := s.db.WithContext(ctx).Where("correlation_id = ?", correlationID).First(&batch).Error; err != nil {
		return
	}
	goods := &GoodsInfo{
		BatchID:  batch.ID.String(),
		LotNo:    batch.LotNo,
		Quantity: batch.Quantity,
		Unit:     batch.Unit,
	}
	if batch.MaterialID != nil {
		var mat model.Material
		if err := s.db.WithContext(ctx).First(&mat, "id = ?", *batch.MaterialID).Error; err == nil {
			goods.MaterialName = mat.Name
			goods.MaterialSpec = mat.Spec
		}
	}
	linkCtx.Goods = goods
}

func (s *Service) fillProductAndComponents(ctx context.Context, correlationID model.ID, linkCtx *LinkContext) {
	var prodOrder model.ProductionOrder
	err := s.db.WithContext(ctx).
		Preload("Product").
		Preload("BOM.Items.Material").
		Where("correlation_id = ?", correlationID).
		Order("created_at DESC").
		First(&prodOrder).Error
	if err != nil {
		// 尝试从销售订单明细获取产品信息
		var salesOrder model.SalesOrder
		if err2 := s.db.WithContext(ctx).
			Preload("Items.Product").
			Where("correlation_id = ?", correlationID).
			Order("created_at DESC").
			First(&salesOrder).Error; err2 == nil && len(salesOrder.Items) > 0 && salesOrder.Items[0].Product != nil {
			p := salesOrder.Items[0].Product
			linkCtx.Product = &ProductInfo{ID: p.ID, Code: p.Code, Name: p.Name, Spec: p.Spec, Unit: p.Unit}
		}
		return
	}
	if prodOrder.Product != nil {
		p := prodOrder.Product
		linkCtx.Product = &ProductInfo{ID: p.ID, Code: p.Code, Name: p.Name, Spec: p.Spec, Unit: p.Unit}
	}
	if prodOrder.BOM != nil && len(prodOrder.BOM.Items) > 0 {
		items := make([]ComponentItem, 0, len(prodOrder.BOM.Items))
		for _, it := range prodOrder.BOM.Items {
			ci := ComponentItem{MaterialID: it.MaterialID, Quantity: it.Quantity, Unit: it.Unit}
			if it.Material != nil {
				ci.MaterialCode = it.Material.Code
				ci.MaterialName = it.Material.Name
				ci.Spec = it.Material.Spec
			}
			items = append(items, ci)
		}
		linkCtx.Components = items
	}
}

func (s *Service) fillDelivery(ctx context.Context, correlationID model.ID, graph *LinkGraph, linkCtx *LinkContext) {
	corrStr := correlationID.String()

	// 优先取最新发货单状态
	var shipment model.Shipment
	if err := s.db.WithContext(ctx).
		Where("correlation_id = ?", corrStr).
		Order("updated_at DESC").
		First(&shipment).Error; err == nil {
		linkCtx.Delivery = &DeliveryStatus{
			Stage: "shipping", Status: shipment.Status, DocNo: shipment.ShipmentNo,
			EntityType: "shipment", EntityID: shipment.ID.String(), RouteHint: "shipment-detail",
		}
		return
	}

	// 其次取最新现场单据（签收/安装/验收）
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
	var fieldDoc model.FieldDocument
	if err := s.db.WithContext(ctx).
		Where("correlation_id = ?", corrStr).
		Order("updated_at DESC").
		First(&fieldDoc).Error; err == nil {
		linkCtx.Delivery = &DeliveryStatus{
			Stage: stageMap[fieldDoc.ModuleType], Status: fieldDoc.Status, DocNo: fieldDoc.FieldDocNo,
			EntityType: "field_document", EntityID: fieldDoc.ID.String(), RouteHint: routeMap[fieldDoc.ModuleType],
		}
		return
	}

	// 回退到容器当前工序
	if graph.CurrentStage != "" {
		linkCtx.Delivery = &DeliveryStatus{Stage: graph.CurrentStage, Status: "in_progress"}
	}
}
