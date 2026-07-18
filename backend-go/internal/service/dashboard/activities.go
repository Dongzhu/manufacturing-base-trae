package dashboard

import (
	"context"
	"sort"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
)

type activityCandidate struct {
	ID            string
	EntityType    string
	DocNo         string
	Status        string
	Stage         string
	CorrelationID string
	OccurredAt    time.Time
}

var entityStage = map[string]string{
	"purchase_order":    "purchase",
	"production_order":  "production",
	"quality_inspection": "quality",
	"outbound_order":    "warehouse",
	"shipment":          "logistics",
	"invoice":           "finance",
	"delivery_receipt":  "delivery-receipt",
	"installation":      "installation",
	"acceptance":        "acceptance",
	"asset":             "assets",
}

var entityLabel = map[string]string{
	"purchase_order":     "采购订单",
	"production_order":   "生产工单",
	"quality_inspection": "质量检验",
	"outbound_order":     "出库备运",
	"shipment":           "物流发货",
	"invoice":            "财务发票",
	"delivery_receipt":   "签收入库",
	"installation":       "安装调试",
	"acceptance":         "验收上线",
	"asset":              "资产管理",
}

func activityAction(entityType, status string) string {
	label := entityLabel[entityType]
	if label == "" {
		label = entityType
	}
	switch status {
	case "draft":
		return label + " · 草稿"
	case "submitted", "pending":
		return label + " · 待处理"
	case "approved", "confirmed", "signed":
		return label + " · 已审批"
	case "in_progress", "executing", "planned":
		return label + " · 进行中"
	case "shipped", "in_transit", "created":
		return label + " · 运输中"
	case "delivered", "completed", "received", "closed":
		return label + " · 已完成"
	case "pass", "passed":
		return label + " · 检验合格"
	case "fail", "failed":
		return label + " · 检验不合格"
	case "cancelled", "rejected":
		return label + " · 已取消"
	default:
		return label + " · " + status
	}
}

func (s *Service) collectRecentActivities(ctx context.Context, scope query.Scope, limit int) []RecentActivity {
	if limit <= 0 {
		limit = 15
	}
	var candidates []activityCandidate

	var pos []model.PurchaseOrder
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.PurchaseOrder{}), scope).
		Order("updated_at DESC").Limit(limit).Find(&pos)
	for _, o := range pos {
		candidates = append(candidates, activityCandidate{
			ID: o.ID.String(), EntityType: "purchase_order", DocNo: o.PurchaseOrderNo,
			Status: o.Status, Stage: "purchase", CorrelationID: o.CorrelationID.String(), OccurredAt: o.UpdatedAt,
		})
	}

	var mos []model.ProductionOrder
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.ProductionOrder{}), scope).
		Order("updated_at DESC").Limit(limit).Find(&mos)
	for _, o := range mos {
		candidates = append(candidates, activityCandidate{
			ID: o.ID.String(), EntityType: "production_order", DocNo: o.ProductionOrderNo,
			Status: o.Status, Stage: "production", CorrelationID: o.CorrelationID.String(), OccurredAt: o.UpdatedAt,
		})
	}

	var insps []model.QualityInspection
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.QualityInspection{}), scope).
		Order("updated_at DESC").Limit(limit).Find(&insps)
	for _, o := range insps {
		corr := ""
		if o.CorrelationID != nil {
			corr = o.CorrelationID.String()
		}
		candidates = append(candidates, activityCandidate{
			ID: o.ID.String(), EntityType: "quality_inspection", DocNo: o.InspectionNo,
			Status: o.Result, Stage: "quality", CorrelationID: corr, OccurredAt: o.UpdatedAt,
		})
	}

	var outbounds []model.OutboundOrder
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.OutboundOrder{}), scope).
		Order("updated_at DESC").Limit(limit).Find(&outbounds)
	for _, o := range outbounds {
		candidates = append(candidates, activityCandidate{
			ID: o.ID.String(), EntityType: "outbound_order", DocNo: o.OutboundOrderNo,
			Status: o.Status, Stage: "warehouse", CorrelationID: o.CorrelationID.String(), OccurredAt: o.UpdatedAt,
		})
	}

	var ships []model.Shipment
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.Shipment{}), scope).
		Order("updated_at DESC").Limit(limit).Find(&ships)
	for _, o := range ships {
		candidates = append(candidates, activityCandidate{
			ID: o.ID.String(), EntityType: "shipment", DocNo: o.ShipmentNo,
			Status: o.Status, Stage: "logistics", CorrelationID: o.CorrelationID.String(), OccurredAt: o.UpdatedAt,
		})
	}

	var invs []model.Invoice
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.Invoice{}), scope).
		Order("updated_at DESC").Limit(limit).Find(&invs)
	for _, o := range invs {
		corr := ""
		if o.CorrelationID != nil {
			corr = o.CorrelationID.String()
		}
		candidates = append(candidates, activityCandidate{
			ID: o.ID.String(), EntityType: "invoice", DocNo: o.InvoiceNo,
			Status: o.Status, Stage: "finance", CorrelationID: corr, OccurredAt: o.UpdatedAt,
		})
	}

	fieldQ := s.db.WithContext(ctx).Model(&model.FieldDocument{})
	if scope.BatchID != "" {
		fieldQ = fieldQ.Where("batch_id = ?", scope.BatchID)
	} else if scope.ProjectID != "" {
		fieldQ = fieldQ.Where("project_id = ?", scope.ProjectID)
	} else if scope.CorrelationID != "" {
		fieldQ = fieldQ.Where("correlation_id = ?", scope.CorrelationID)
	}
	var fields []model.FieldDocument
	fieldQ.Order("updated_at DESC").Limit(limit).Find(&fields)
	for _, o := range fields {
		stage := entityStage[o.ModuleType]
		if stage == "" {
			stage = o.ModuleType
		}
		candidates = append(candidates, activityCandidate{
			ID: string(o.ID), EntityType: o.ModuleType, DocNo: o.FieldDocNo,
			Status: o.Status, Stage: stage, CorrelationID: o.CorrelationID.String(), OccurredAt: o.UpdatedAt,
		})
	}

	var events []model.TraceabilityEvent
	evQ := s.db.WithContext(ctx).Model(&model.TraceabilityEvent{})
	if scope.CorrelationID != "" {
		evQ = evQ.Where("correlation_id = ?", scope.CorrelationID)
	} else if scope.ProjectID != "" || scope.BatchID != "" {
		evQ = evQ.Where(`correlation_id IN (
			SELECT correlation_id FROM purchase_orders WHERE project_id = ? OR batch_id = ?
			UNION SELECT correlation_id FROM production_orders WHERE project_id = ? OR batch_id = ?
			UNION SELECT correlation_id FROM shipments WHERE project_id = ? OR batch_id = ?
		)`, scope.ProjectID, scope.BatchID, scope.ProjectID, scope.BatchID, scope.ProjectID, scope.BatchID)
	}
	evQ.Order("occurred_at DESC").Limit(limit).Find(&events)
	for _, ev := range events {
		corr := ""
		if ev.CorrelationID != nil {
			corr = ev.CorrelationID.String()
		}
		stage := entityStage[ev.AggregateType]
		candidates = append(candidates, activityCandidate{
			ID: ev.ID.String(), EntityType: ev.AggregateType, DocNo: ev.EventType,
			Status: ev.EventType, Stage: stage, CorrelationID: corr, OccurredAt: ev.OccurredAt,
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].OccurredAt.After(candidates[j].OccurredAt)
	})

	seen := make(map[string]bool, limit)
	out := make([]RecentActivity, 0, limit)
	for _, c := range candidates {
		key := c.EntityType + ":" + c.ID
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, RecentActivity{
			ID: c.ID, EntityType: c.EntityType, DocNo: c.DocNo,
			Action: activityAction(c.EntityType, c.Status), Status: c.Status,
			Stage: c.Stage, CorrelationID: c.CorrelationID, OccurredAt: c.OccurredAt,
		})
		if len(out) >= limit {
			break
		}
	}
	return out
}

func (s *Service) collectRecentOrders(ctx context.Context, scope query.Scope, limit int) []RecentOrder {
	if limit <= 0 {
		limit = 5
	}
	type row struct {
		ID            string
		OrderNo       string
		Type          string
		Status        string
		Amount        float64
		CorrelationID string
		CreatedAt     time.Time
	}
	var rows []row

	var pos []model.PurchaseOrder
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.PurchaseOrder{}), scope).
		Order("created_at DESC").Limit(limit).Find(&pos)
	for _, o := range pos {
		rows = append(rows, row{
			ID: o.ID.String(), OrderNo: o.PurchaseOrderNo, Type: "purchase", Status: o.Status,
			Amount: o.TotalAmount, CorrelationID: o.CorrelationID.String(), CreatedAt: o.CreatedAt,
		})
	}

	var mos []model.ProductionOrder
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.ProductionOrder{}), scope).
		Order("created_at DESC").Limit(limit).Find(&mos)
	for _, o := range mos {
		rows = append(rows, row{
			ID: o.ID.String(), OrderNo: o.ProductionOrderNo, Type: "production", Status: o.Status,
			Amount: 0, CorrelationID: o.CorrelationID.String(), CreatedAt: o.CreatedAt,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].CreatedAt.After(rows[j].CreatedAt)
	})
	if len(rows) > limit {
		rows = rows[:limit]
	}

	out := make([]RecentOrder, 0, len(rows))
	for _, r := range rows {
		out = append(out, RecentOrder{
			ID: r.ID, OrderNo: r.OrderNo, Type: r.Type, Status: r.Status,
			Amount: r.Amount, CorrelationID: r.CorrelationID, CreatedAt: r.CreatedAt,
		})
	}
	return out
}
