package dashboard

import (
	"context"
	"encoding/json"
	"time"

	"github.com/manufacturing-base/backend-go/internal/domain/project"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"gorm.io/gorm"
)

type ScopeInfo struct {
	ProjectID     string `json:"project_id,omitempty"`
	BatchID       string `json:"batch_id,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
}

type Summary struct {
	Scope              *ScopeInfo      `json:"scope,omitempty"`
	ContextLabel       string          `json:"context_label,omitempty"`
	FlowProgress       int             `json:"flow_progress,omitempty"`
	PurchaseOrders     int64           `json:"purchase_orders"`
	ProductionOrders   int64           `json:"production_orders"`
	PendingInspections int64           `json:"pending_inspections"`
	InventoryItems     int64           `json:"inventory_items"`
	LowStockItems      int64           `json:"low_stock_items"`
	ShipmentsInTransit int64           `json:"shipments_in_transit"`
	UnpaidInvoices     int64           `json:"unpaid_invoices"`
	InspectionPassRate float64         `json:"inspection_pass_rate"`
	RecentOrders       []RecentOrder   `json:"recent_orders"`
	Pipeline           []PipelineStage `json:"pipeline"`
	// 新增统计数据
	Projects             int64            `json:"projects"`              // 项目总数
	Contracts            int64            `json:"contracts"`             // 合同总数
	ShipmentsTotal       int64            `json:"shipments_total"`       // 物流发货单总数
	Installations        int64            `json:"installations"`         // 安装调试记录数
	ContractsPending     int64            `json:"contracts_pending"`     // 待执行合同数
	ShipmentsDelivered   int64            `json:"shipments_delivered"`   // 已完成发货数
	InstallationsPending int64            `json:"installations_pending"` // 待安装数
	GeneratedAt          time.Time        `json:"generated_at"`
	RecentActivities     []RecentActivity `json:"recent_activities"`
}

type RecentActivity struct {
	ID            string    `json:"id"`
	EntityType    string    `json:"entity_type"`
	DocNo         string    `json:"doc_no"`
	Action        string    `json:"action"`
	Status        string    `json:"status"`
	Stage         string    `json:"stage,omitempty"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	OccurredAt    time.Time `json:"occurred_at"`
}

type RecentOrder struct {
	ID            string    `json:"id"`
	OrderNo       string    `json:"order_no"`
	Type          string    `json:"type"`
	Status        string    `json:"status"`
	Amount        float64   `json:"amount"`
	CorrelationID string    `json:"correlation_id"`
	CreatedAt     time.Time `json:"created_at"`
}

type PipelineStage struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Count  int64  `json:"count"`
	Status string `json:"status"`
}

type Service struct {
	db    *gorm.DB
	cache *cache.Cache
}

func NewService(db *gorm.DB, c *cache.Cache) *Service {
	return &Service{db: db, cache: c}
}

func (s *Service) GetSummary(ctx context.Context, scope query.Scope, bypassCache bool) (*Summary, error) {
	if s.cache == nil || bypassCache {
		return s.getSummaryDB(ctx, scope)
	}
	key := cachekeys.DashboardSummary(scope.ProjectID, scope.BatchID, scope.CorrelationID)
	var summary Summary
	err := s.cache.GetJSON(ctx, key, &summary, cache.TTLDashboard, func() ([]byte, error) {
		r, err := s.getSummaryDB(ctx, scope)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

func (s *Service) getSummaryDB(ctx context.Context, scope query.Scope) (*Summary, error) {
	summary := &Summary{GeneratedAt: time.Now()}

	qiQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.QualityInspection{}), scope)
	shQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Shipment{}), scope)
	invQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Invoice{}), scope)

	// KPI：进行中采购单（排除已关闭/取消/已收货）
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.PurchaseOrder{}).
		Where("status NOT IN ?", []string{"closed", "cancelled", "received"}), scope).Count(&summary.PurchaseOrders)
	// KPI：在制生产工单
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.ProductionOrder{}).
		Where("status IN ?", []string{"planned", "in_progress", "paused"}), scope).Count(&summary.ProductionOrders)
	query.ApplyScope(s.db.WithContext(ctx).Model(&model.QualityInspection{}).Where("result = ?", "pending"), scope).Count(&summary.PendingInspections)

	// 库存统计：通过 InventoryTransaction 子查询关联 scope 过滤（与 warehouse service 保持一致）
	invBaseQ := s.db.WithContext(ctx).Model(&model.Inventory{})
	lowStockBaseQ := s.db.WithContext(ctx).Model(&model.Inventory{}).Where("quantity < ?", 10)
	if scope.ProjectID != "" || scope.BatchID != "" || scope.CorrelationID != "" {
		invSub := s.db.WithContext(ctx).Model(&model.InventoryTransaction{}).Select("DISTINCT material_id, warehouse_id, lot_no")
		invSub = query.ApplyScope(invSub, scope)
		invBaseQ = invBaseQ.Where("(material_id, warehouse_id, lot_no) IN (?)", invSub)
		lowStockBaseQ = lowStockBaseQ.Where("(material_id, warehouse_id, lot_no) IN (?)", invSub)
	}
	invBaseQ.Count(&summary.InventoryItems)
	lowStockBaseQ.Count(&summary.LowStockItems)

	shQ.Where("status IN ?", []string{"created", "shipped", "in_transit", "arrived"}).Count(&summary.ShipmentsInTransit)
	invQ.Where("status IN ?", []string{"draft", "sent"}).Count(&summary.UnpaidInvoices)

	// 项目统计：在 scoped 视图下显示当前项目相关的项目数（含子项目），全局视图显示所有活跃项目
	if scope.ProjectID != "" || scope.BatchID != "" || scope.CorrelationID != "" {
		projectQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Project{}).Where("status != ?", "closed"), scope)
		projectQ.Count(&summary.Projects)
	} else {
		s.db.WithContext(ctx).Model(&model.Project{}).Where("status != ?", "closed").Count(&summary.Projects)
	}
	// 合同统计
	contractQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Contract{}), scope)
	contractQ.Count(&summary.Contracts)
	// 重新创建查询以获取待执行合同数（按scope过滤后再查draft状态）
	contractPendingQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Contract{}).Where("status = ?", "draft"), scope)
	contractPendingQ.Count(&summary.ContractsPending)
	// 物流发货统计
	shipQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Shipment{}), scope)
	shipQ.Count(&summary.ShipmentsTotal)
	// 重新创建查询以获取已完成发货数（按scope过滤）
	shipDeliveredQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Shipment{}).Where("status = ?", "delivered"), scope)
	shipDeliveredQ.Count(&summary.ShipmentsDelivered)
	// 安装调试统计（使用FieldDocument，module_type为installation）
	instQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.FieldDocument{}).Where("module_type = ?", "installation"), scope)
	instQ.Count(&summary.Installations)
	// 重新创建查询以获取待安装数（按scope过滤）
	instPendingQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.FieldDocument{}).Where("module_type = ? AND status = ?", "installation", "pending"), scope)
	instPendingQ.Count(&summary.InstallationsPending)

	var totalInsp, passedInsp int64
	qiQ.Where("result IN ?", []string{"pass", "fail", "passed", "failed"}).Count(&totalInsp)
	qiQ.Where("result IN ?", []string{"pass", "passed"}).Count(&passedInsp)
	if totalInsp > 0 {
		summary.InspectionPassRate = float64(passedInsp) / float64(totalInsp) * 100
	}

	summary.RecentOrders = s.collectRecentOrders(ctx, scope, 5)
	summary.RecentActivities = s.collectRecentActivities(ctx, scope, 12)

	// 待出库统计（obQ 已在前面被 shQ/invQ 使用过，需重新创建查询）
	var pendingOutbound int64
	pendingObQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.OutboundOrder{}), scope)
	pendingObQ.Where("status IN ?", []string{"draft", "pending", "approved"}).Count(&pendingOutbound)

	pendingStatus := "warning"
	if summary.PendingInspections == 0 {
		pendingStatus = "active"
	}
	financeStatus := "warning"
	if summary.UnpaidInvoices == 0 {
		financeStatus = "active"
	}

	// 管道数据与 KPI 保持一致，避免用户看到不匹配的数字
	summary.Pipeline = []PipelineStage{
		{Key: "purchase", Label: "采购", Count: summary.PurchaseOrders, Status: "active"},
		{Key: "production", Label: "生产", Count: summary.ProductionOrders, Status: "active"},
		{Key: "quality", Label: "质检", Count: summary.PendingInspections, Status: pendingStatus},
		{Key: "warehouse", Label: "仓储", Count: pendingOutbound, Status: "active"},
		{Key: "logistics", Label: "物流", Count: summary.ShipmentsInTransit, Status: "active"},
		{Key: "finance", Label: "财务", Count: summary.UnpaidInvoices, Status: financeStatus},
	}

	if scope.BatchID != "" || scope.ProjectID != "" || scope.CorrelationID != "" {
		summary.Scope = &ScopeInfo{
			ProjectID: scope.ProjectID, BatchID: scope.BatchID, CorrelationID: scope.CorrelationID,
		}
		s.fillScopeMeta(ctx, summary, scope)
	}

	return summary, nil
}

func (s *Service) fillScopeMeta(ctx context.Context, summary *Summary, scope query.Scope) {
	if scope.BatchID != "" {
		id := model.ID(scope.BatchID)
		var batch model.GoodsBatch
		if err := s.db.WithContext(ctx).First(&batch, "id = ?", id).Error; err != nil {
			return
		}
		label := batch.LotNo
		if batch.MaterialID != nil {
			var mat model.Material
			if err := s.db.WithContext(ctx).First(&mat, "id = ?", *batch.MaterialID).Error; err == nil {
				label = batch.LotNo + " · " + mat.Name
			}
		}
		summary.ContextLabel = label
		summary.FlowProgress = project.StageProgress(batch.CurrentStage)
		return
	}
	if scope.ProjectID != "" {
		id := model.ID(scope.ProjectID)
		var proj model.Project
		if err := s.db.WithContext(ctx).First(&proj, "id = ?", id).Error; err != nil {
			return
		}
		summary.ContextLabel = proj.Code + " · " + proj.Name
		var batches []model.GoodsBatch
		s.db.WithContext(ctx).Where("project_id = ? AND lifecycle = ?", id, "active").Find(&batches)
		if len(batches) > 0 {
			total := 0
			for _, b := range batches {
				total += project.StageProgress(b.CurrentStage)
			}
			summary.FlowProgress = total / len(batches)
		} else {
			summary.FlowProgress = project.StageProgress(proj.CurrentStage)
		}
	}
}
