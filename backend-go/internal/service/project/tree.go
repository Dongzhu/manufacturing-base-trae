package project

import (
	"context"
	"fmt"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"gorm.io/gorm"
)

// TreeNodeType 树节点类型
type TreeNodeType string

const (
	NodeTypeProject        TreeNodeType = "project"
	NodeTypeBatch          TreeNodeType = "batch"
	NodeTypeRelatedProject TreeNodeType = "related_project"
	NodeTypeGroup          TreeNodeType = "group"
)

// ProjectTreeNode 项目树节点
type ProjectTreeNode struct {
	Key           string            `json:"key"`
	Type          TreeNodeType      `json:"type"`
	ID            string            `json:"id"`
	Label         string            `json:"label"`
	Code          string            `json:"code,omitempty"`
	ProjectID     string            `json:"project_id,omitempty"`
	BatchID       string            `json:"batch_id,omitempty"`
	CorrelationID string            `json:"correlation_id,omitempty"`
	RelationType  string            `json:"relation_type,omitempty"`
	FlowLineID    string            `json:"flow_line_id,omitempty"`
	CurrentStage  string            `json:"current_stage,omitempty"`
	Status        string            `json:"status,omitempty"`
	IsLeaf        bool              `json:"is_leaf"`
	Disabled      bool              `json:"disabled,omitempty"`
	Children      []ProjectTreeNode `json:"children,omitempty"`
}

// SearchHitKind 搜索命中类型
type SearchHitKind string

const (
	HitProject         SearchHitKind = "project"
	HitBatch           SearchHitKind = "batch"
	HitPurchaseOrder   SearchHitKind = "purchase_order"
	HitProductionOrder SearchHitKind = "production_order"
	HitShipment        SearchHitKind = "shipment"
	HitInvoice         SearchHitKind = "invoice"
)

// SearchHit 统一搜索结果
type SearchHit struct {
	Kind          SearchHitKind `json:"kind"`
	ID            string        `json:"id"`
	Label         string        `json:"label"`
	Subtitle      string        `json:"subtitle,omitempty"`
	ProjectID     string        `json:"project_id,omitempty"`
	BatchID       string        `json:"batch_id,omitempty"`
	CorrelationID string        `json:"correlation_id,omitempty"`
	MatchField    string        `json:"match_field,omitempty"`
}

type TreeQuery struct {
	Search string
	Status string
	Limit  int
}

func (s *Service) GetProjectTree(ctx context.Context, q TreeQuery) ([]ProjectTreeNode, error) {
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 200
	}
	projects, err := s.fetchProjectsForTree(ctx, q)
	if err != nil {
		return nil, err
	}
	if len(projects) == 0 {
		return nil, nil
	}

	projectIDs := make([]model.ID, len(projects))
	projectMap := map[model.ID]model.Project{}
	for i, p := range projects {
		projectIDs[i] = p.ID
		projectMap[p.ID] = p
	}

	var batches []model.GoodsBatch
	if err := s.db.WithContext(ctx).
		Where("project_id IN ?", projectIDs).
		Order("lot_no ASC").
		Limit(q.Limit * 5).
		Find(&batches).Error; err != nil {
		return nil, err
	}
	s.fillProjectNames(ctx, batches)

	batchesByProject := map[model.ID][]model.GoodsBatch{}
	for _, b := range batches {
		batchesByProject[b.ProjectID] = append(batchesByProject[b.ProjectID], b)
	}

	var relations []model.ProjectRelation
	dberr.LogWarn("project tree find relations",
		s.db.WithContext(ctx).
			Where("source_project_id IN ? OR target_project_id IN ?", projectIDs, projectIDs).
			Find(&relations).Error)

	return buildProjectTree(projects, batchesByProject, relations, projectMap), nil
}

func (s *Service) SearchScope(ctx context.Context, query string, limit int) ([]SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	like := "%" + query + "%"
	hits := make([]SearchHit, 0, limit)

	// 项目
	var projects []model.Project
	if err := s.db.WithContext(ctx).
		Where("code LIKE ? OR name LIKE ? OR remark LIKE ?",
			like, like, like).
		Limit(limit).
		Find(&projects).Error; err != nil {
		return nil, err
	}
	for _, p := range projects {
		hits = append(hits, SearchHit{
			Kind:          HitProject,
			ID:            p.ID.String(),
			Label:         fmt.Sprintf("%s · %s", p.Code, p.Name),
			ProjectID:     p.ID.String(),
			CorrelationID: p.RootCorrelationID.String(),
			MatchField:    matchField(query, p.Code, p.Name, p.Remark),
		})
	}

	// 批次
	var batches []model.GoodsBatch
	if err := s.db.WithContext(ctx).
		Where("lot_no LIKE ? OR remark LIKE ?", like, like).
		Limit(limit).
		Find(&batches).Error; err != nil {
		return nil, err
	}
	s.fillProjectNames(ctx, batches)

	// 批量预加载 Material, 避免 N+1 查询
	materialMap := s.batchLoadMaterials(ctx, batches)

	for _, b := range batches {
		label := b.LotNo
		if b.MaterialID != nil {
			if mat, ok := materialMap[*b.MaterialID]; ok {
				label = fmt.Sprintf("%s · %s", b.LotNo, mat.Name)
			}
		}
		hits = append(hits, SearchHit{
			Kind:          HitBatch,
			ID:            b.ID.String(),
			Label:         label,
			Subtitle:      b.ProjectName,
			ProjectID:     b.ProjectID.String(),
			BatchID:       b.ID.String(),
			CorrelationID: b.CorrelationID.String(),
			MatchField:    matchField(query, b.LotNo, b.Remark),
		})
	}

	// 采购单
	var poOrders []model.PurchaseOrder
	if err := s.db.WithContext(ctx).
		Where("purchase_order_no LIKE ?", like).
		Limit(limit).
		Find(&poOrders).Error; err != nil {
		return nil, err
	}
	for _, o := range poOrders {
		pid, bid, corr := scopeFields(o.ProjectID, o.BatchID, o.CorrelationID)
		hits = append(hits, SearchHit{
			Kind:          HitPurchaseOrder,
			ID:            o.ID.String(),
			Label:         o.PurchaseOrderNo,
			Subtitle:      "采购订单",
			ProjectID:     pid,
			BatchID:       bid,
			CorrelationID: corr,
			MatchField:    "purchase_order_no",
		})
	}

	// 生产工单
	var prodOrders []model.ProductionOrder
	if err := s.db.WithContext(ctx).
		Where("production_order_no LIKE ?", like).
		Limit(limit).
		Find(&prodOrders).Error; err != nil {
		return nil, err
	}
	for _, o := range prodOrders {
		pid, bid, corr := scopeFields(o.ProjectID, o.BatchID, o.CorrelationID)
		hits = append(hits, SearchHit{
			Kind:          HitProductionOrder,
			ID:            o.ID.String(),
			Label:         o.ProductionOrderNo,
			Subtitle:      "生产工单",
			ProjectID:     pid,
			BatchID:       bid,
			CorrelationID: corr,
			MatchField:    "production_order_no",
		})
	}

	// 发货单
	var shipments []model.Shipment
	if err := s.db.WithContext(ctx).
		Where("shipment_no LIKE ?", like).
		Limit(limit).
		Find(&shipments).Error; err != nil {
		return nil, err
	}
	for _, sh := range shipments {
		pid, bid, corr := scopeFields(sh.ProjectID, sh.BatchID, sh.CorrelationID)
		hits = append(hits, SearchHit{
			Kind:          HitShipment,
			ID:            sh.ID.String(),
			Label:         sh.ShipmentNo,
			Subtitle:      "发货单",
			ProjectID:     pid,
			BatchID:       bid,
			CorrelationID: corr,
			MatchField:    "shipment_no",
		})
	}

	// 发票
	var invoices []model.Invoice
	if err := s.db.WithContext(ctx).
		Where("invoice_no LIKE ?", like).
		Limit(limit).
		Find(&invoices).Error; err != nil {
		return nil, err
	}
	for _, inv := range invoices {
		pid, bid := "", ""
		if inv.ProjectID != nil {
			pid = inv.ProjectID.String()
		}
		if inv.BatchID != nil {
			bid = inv.BatchID.String()
		}
		corr := ""
		if inv.CorrelationID != nil {
			corr = inv.CorrelationID.String()
		}
		hits = append(hits, SearchHit{
			Kind:          HitInvoice,
			ID:            inv.ID.String(),
			Label:         inv.InvoiceNo,
			Subtitle:      "发票",
			ProjectID:     pid,
			BatchID:       bid,
			CorrelationID: corr,
			MatchField:    "invoice_no",
		})
	}

	// 精确匹配 correlation_id
	if len(query) >= 8 {
		if pid, bid, corr, ok := s.findByCorrelation(ctx, query); ok {
			hits = append([]SearchHit{{
				Kind:          HitBatch,
				ID:            bid,
				Label:         "链路标识匹配",
				Subtitle:      corr,
				ProjectID:     pid,
				BatchID:       bid,
				CorrelationID: corr,
				MatchField:    "correlation_id",
			}}, hits...)
		}
	}

	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

func (s *Service) fetchProjectsForTree(ctx context.Context, q TreeQuery) ([]model.Project, error) {
	dbq := s.db.WithContext(ctx).Model(&model.Project{})
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Where(
			"code LIKE ? OR name LIKE ? OR remark LIKE ?",
			like, like, like,
		)
	}
	var projects []model.Project
	if err := dbq.Order("code ASC").Limit(q.Limit).Find(&projects).Error; err != nil {
		return nil, err
	}
	if q.Search != "" {
		// 搜索时也包含匹配批次的所属项目
		like := "%" + q.Search + "%"
		var batchProjectIDs []model.ID
		dberr.LogWarn("project tree find batch project_ids by search",
			s.db.WithContext(ctx).Model(&model.GoodsBatch{}).
				Where("lot_no LIKE ? OR material_name LIKE ?", like, like).
				Distinct("project_id").
				Pluck("project_id", &batchProjectIDs).Error)
		if len(batchProjectIDs) > 0 {
			seen := map[model.ID]bool{}
			for _, p := range projects {
				seen[p.ID] = true
			}
			var extra []model.Project
			dberr.LogWarn("project tree find extra projects by batch",
			s.db.WithContext(ctx).Where("id IN ?", batchProjectIDs).Find(&extra).Error)
			for _, p := range extra {
				if !seen[p.ID] {
					projects = append(projects, p)
					seen[p.ID] = true
				}
			}
		}
	}
	return projects, nil
}

func buildProjectTree(
	projects []model.Project,
	batchesByProject map[model.ID][]model.GoodsBatch,
	relations []model.ProjectRelation,
	projectMap map[model.ID]model.Project,
) []ProjectTreeNode {
	childrenOf := map[model.ID][]model.Project{}
	roots := make([]model.Project, 0)
	inSet := map[model.ID]bool{}
	for _, p := range projects {
		inSet[p.ID] = true
	}
	for _, p := range projects {
		if p.ParentProjectID != nil && inSet[*p.ParentProjectID] {
			childrenOf[*p.ParentProjectID] = append(childrenOf[*p.ParentProjectID], p)
		} else {
			roots = append(roots, p)
		}
	}

	relBySource := map[model.ID][]model.ProjectRelation{}
	for _, r := range relations {
		relBySource[r.SourceProjectID] = append(relBySource[r.SourceProjectID], r)
	}

	nodes := make([]ProjectTreeNode, 0, len(roots))
	for _, p := range roots {
		nodes = append(nodes, projectToTreeNode(p, childrenOf, batchesByProject, relBySource, projectMap, inSet))
	}
	return nodes
}

func projectToTreeNode(
	p model.Project,
	childrenOf map[model.ID][]model.Project,
	batchesByProject map[model.ID][]model.GoodsBatch,
	relBySource map[model.ID][]model.ProjectRelation,
	projectMap map[model.ID]model.Project,
	inSet map[model.ID]bool,
) ProjectTreeNode {
	children := make([]ProjectTreeNode, 0)

	// 子项目
	for _, child := range childrenOf[p.ID] {
		children = append(children, projectToTreeNode(child, childrenOf, batchesByProject, relBySource, projectMap, inSet))
	}

	// 批次树
	batchRoots := buildBatchTree(batchesByProject[p.ID])
	children = append(children, batchRoots...)

	// 关联项目
	related := relBySource[p.ID]
	if len(related) > 0 {
		relChildren := make([]ProjectTreeNode, 0, len(related))
		for _, r := range related {
			target, ok := projectMap[r.TargetProjectID]
			if !ok {
				continue
			}
			relChildren = append(relChildren, ProjectTreeNode{
				Key:           fmt.Sprintf("related:%s:%s", r.RelationType, target.ID.String()),
				Type:          NodeTypeRelatedProject,
				ID:            target.ID.String(),
				Label:         fmt.Sprintf("%s · %s", target.Code, target.Name),
				Code:          target.Code,
				ProjectID:     target.ID.String(),
				CorrelationID: target.RootCorrelationID.String(),
				RelationType:  r.RelationType,
				FlowLineID:    target.FlowLineID,
				CurrentStage:  target.CurrentStage,
				Status:        target.Status,
				IsLeaf:        true,
			})
		}
		if len(relChildren) > 0 {
			children = append(children, ProjectTreeNode{
				Key:      fmt.Sprintf("group:related:%s", p.ID.String()),
				Type:     NodeTypeGroup,
				ID:       p.ID.String(),
				Label:    "关联项目",
				IsLeaf:   false,
				Disabled: true,
				Children: relChildren,
			})
		}
	}

	return ProjectTreeNode{
		Key:           fmt.Sprintf("project:%s", p.ID.String()),
		Type:          NodeTypeProject,
		ID:            p.ID.String(),
		Label:         projectLabel(p),
		Code:          p.Code,
		ProjectID:     p.ID.String(),
		CorrelationID: p.RootCorrelationID.String(),
		FlowLineID:    p.FlowLineID,
		CurrentStage:  p.CurrentStage,
		Status:        p.Status,
		IsLeaf:        len(children) == 0,
		Children:      children,
	}
}

func buildBatchTree(batches []model.GoodsBatch) []ProjectTreeNode {
	if len(batches) == 0 {
		return nil
	}
	idSet := map[model.ID]bool{}
	for _, b := range batches {
		idSet[b.ID] = true
	}
	byParent := map[model.ID][]model.GoodsBatch{}
	roots := make([]model.GoodsBatch, 0)
	for _, b := range batches {
		if b.ParentBatchID != nil && idSet[*b.ParentBatchID] {
			byParent[*b.ParentBatchID] = append(byParent[*b.ParentBatchID], b)
		} else {
			roots = append(roots, b)
		}
	}
	nodes := make([]ProjectTreeNode, 0, len(roots))
	for _, b := range roots {
		nodes = append(nodes, batchToTreeNode(b, byParent))
	}
	return nodes
}

func batchToTreeNode(b model.GoodsBatch, byParent map[model.ID][]model.GoodsBatch) ProjectTreeNode {
	childBatches := byParent[b.ID]
	children := make([]ProjectTreeNode, 0, len(childBatches))
	for _, c := range childBatches {
		children = append(children, batchToTreeNode(c, byParent))
	}
	lifecycleTag := ""
	if b.Lifecycle != "active" {
		lifecycleTag = " [" + b.Lifecycle + "]"
	}
	stageTag := stageTagLabel(b.CurrentStage)
	return ProjectTreeNode{
		Key:           fmt.Sprintf("batch:%s", b.ID.String()),
		Type:          NodeTypeBatch,
		ID:            b.ID.String(),
		Label:         fmt.Sprintf("%s%s%s", b.LotNo, stageTag, lifecycleTag),
		Code:          b.LotNo,
		ProjectID:     b.ProjectID.String(),
		BatchID:       b.ID.String(),
		CorrelationID: b.CorrelationID.String(),
		FlowLineID:    b.FlowLineID,
		CurrentStage:  b.CurrentStage,
		Status:        b.Lifecycle,
		IsLeaf:        len(children) == 0,
		Children:      children,
	}
}

func stageTagLabel(stage string) string {
	m := map[string]string{
		"procurement":      "【待采购】",
		"quality_incoming": "【来料检】",
		"production":       "【生产中】",
		"quality_final":    "【成品质检】",
		"outbound":         "【待出库】",
		"shipping":         "【发货中】",
		"delivery-receipt": "【待签收】",
		"installation":     "【安装中】",
		"acceptance":       "【待验收】",
		"assets":           "【已转资】",
	}
	if tag, ok := m[stage]; ok {
		return tag
	}
	return ""
}

func projectLabel(p model.Project) string {
	tag := stageTagLabel(p.CurrentStage)
	vsTag := vsProjectTag(p.Remark)
	return fmt.Sprintf("%s · %s%s%s", p.Code, p.Name, vsTag, tag)
}

func vsProjectTag(remark string) string {
	if remark == "" {
		return ""
	}
	projectType, vsProgress := parseProjectRemark(remark)
	if projectType != "video_surveillance" {
		return ""
	}
	if vsProgress > 0 {
		return fmt.Sprintf("【监控·%d%%】", vsProgress)
	}
	return "【监控】"
}

func parseProjectRemark(remark string) (projectType string, vsProgress int) {
	for _, part := range strings.Split(remark, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "project_type=") {
			projectType = strings.TrimPrefix(part, "project_type=")
		}
		if strings.HasPrefix(part, "vs_progress=") {
			fmt.Sscanf(strings.TrimPrefix(part, "vs_progress="), "%d", &vsProgress)
		}
	}
	return projectType, vsProgress
}

func relationLabel(t string) string {
	switch t {
	case "child":
		return "子"
	case "cross":
		return "交叉"
	case "split_from":
		return "拆分来源"
	default:
		return "关联"
	}
}

func matchField(query string, fields ...string) string {
	q := strings.ToLower(query)
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return f
		}
	}
	return ""
}

func scopeFields(projectID, batchID interface{}, correlationID interface{}) (string, string, string) {
	pid, bid, corr := "", "", ""
	if projectID != nil {
		pid = fmt.Sprintf("%v", projectID)
	}
	if batchID != nil {
		bid = fmt.Sprintf("%v", batchID)
	}
	if correlationID != nil {
		corr = fmt.Sprintf("%v", correlationID)
	}
	return pid, bid, corr
}

func (s *Service) findByCorrelation(ctx context.Context, query string) (pid, bid, corr string, ok bool) {
	var batch model.GoodsBatch
	err := s.db.WithContext(ctx).Where("correlation_id = ?", query).First(&batch).Error
	if err == nil {
		return batch.ProjectID.String(), batch.ID.String(), batch.CorrelationID.String(), true
	}
	var project model.Project
	err = s.db.WithContext(ctx).Where("root_correlation_id = ?", query).First(&project).Error
	if err == nil {
		return project.ID.String(), "", project.RootCorrelationID.String(), true
	}
	return "", "", "", false
}

// applyProjectSearch 在项目列表查询上应用搜索条件，支持精确/模糊匹配。
// search 为关键词；为空时直接返回原查询。
func (s *Service) applyProjectSearch(dbq *gorm.DB, search string) *gorm.DB {
	return s.applyProjectSearchAdvanced(dbq, search, false, "")
}

// applyProjectSearchAdvanced 提供更细粒度的搜索控制。
// exact=true 时使用等值匹配；field 非空时仅在指定字段上搜索；
// 否则跨 code/name/remark 三列模糊匹配。
func (s *Service) applyProjectSearchAdvanced(dbq *gorm.DB, search string, exact bool, field string) *gorm.DB {
	if search == "" {
		return dbq
	}
	if exact {
		switch field {
		case "code":
			return dbq.Where("code = ?", search)
		case "name":
			return dbq.Where("name = ?", search)
		case "id":
			return dbq.Where("id = ?", search)
		default:
			return dbq.Where("code = ? OR name = ? OR id = ?", search, search, search)
		}
	}
	like := "%" + search + "%"
	switch field {
	case "code":
		return dbq.Where("code LIKE ?", like)
	case "name":
		return dbq.Where("name LIKE ?", like)
	case "remark":
		return dbq.Where("remark LIKE ?", like)
	default:
		return dbq.Where("code LIKE ? OR name LIKE ? OR remark LIKE ?", like, like, like)
	}
}

// fillPurchaseOrderProjectNames 填充采购订单的项目名称
func (s *Service) fillPurchaseOrderProjectNames(ctx context.Context, orders []model.PurchaseOrder) {
	if len(orders) == 0 {
		return
	}
	ids := make([]model.ID, 0)
	seen := map[model.ID]struct{}{}
	for _, o := range orders {
		if o.ProjectID != nil && *o.ProjectID != "" {
			if _, ok := seen[*o.ProjectID]; !ok {
				ids = append(ids, *o.ProjectID)
				seen[*o.ProjectID] = struct{}{}
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	var projects []model.Project
	dberr.LogWarn("project tree enrich projects by ids",
		s.db.WithContext(ctx).Where("id IN ?", ids).Find(&projects).Error)
	nameMap := map[model.ID]string{}
	for _, p := range projects {
		nameMap[p.ID] = p.Name
	}
	for i := range orders {
		if orders[i].ProjectID != nil && *orders[i].ProjectID != "" {
			orders[i].ProjectName = nameMap[*orders[i].ProjectID]
		}
	}
}

// fillProductionOrderProjectNames 填充生产工单的项目名称
func (s *Service) fillProductionOrderProjectNames(ctx context.Context, orders []model.ProductionOrder) {
	if len(orders) == 0 {
		return
	}
	ids := make([]model.ID, 0)
	seen := map[model.ID]struct{}{}
	for _, o := range orders {
		if o.ProjectID != nil && *o.ProjectID != "" {
			if _, ok := seen[*o.ProjectID]; !ok {
				ids = append(ids, *o.ProjectID)
				seen[*o.ProjectID] = struct{}{}
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	var projects []model.Project
	dberr.LogWarn("project tree enrich projects by ids",
		s.db.WithContext(ctx).Where("id IN ?", ids).Find(&projects).Error)
	nameMap := map[model.ID]string{}
	for _, p := range projects {
		nameMap[p.ID] = p.Name
	}
	for i := range orders {
		if orders[i].ProjectID != nil && *orders[i].ProjectID != "" {
			orders[i].ProjectName = nameMap[*orders[i].ProjectID]
		}
	}
}

// fillShipmentProjectNames 填充发货单的项目名称
func (s *Service) fillShipmentProjectNames(ctx context.Context, shipments []model.Shipment) {
	if len(shipments) == 0 {
		return
	}
	ids := make([]model.ID, 0)
	seen := map[model.ID]struct{}{}
	for _, sh := range shipments {
		if sh.ProjectID != nil && *sh.ProjectID != "" {
			if _, ok := seen[*sh.ProjectID]; !ok {
				ids = append(ids, *sh.ProjectID)
				seen[*sh.ProjectID] = struct{}{}
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	var projects []model.Project
	dberr.LogWarn("project tree enrich projects by ids",
		s.db.WithContext(ctx).Where("id IN ?", ids).Find(&projects).Error)
	nameMap := map[model.ID]string{}
	for _, p := range projects {
		nameMap[p.ID] = p.Name
	}
	for i := range shipments {
		if shipments[i].ProjectID != nil && *shipments[i].ProjectID != "" {
			shipments[i].ProjectName = nameMap[*shipments[i].ProjectID]
		}
	}
}

// fillInvoiceProjectNames 填充发票的项目名称
func (s *Service) fillInvoiceProjectNames(ctx context.Context, invoices []model.Invoice) {
	if len(invoices) == 0 {
		return
	}
	ids := make([]model.ID, 0)
	seen := map[model.ID]struct{}{}
	for _, inv := range invoices {
		if inv.ProjectID != nil && *inv.ProjectID != "" {
			if _, ok := seen[*inv.ProjectID]; !ok {
				ids = append(ids, *inv.ProjectID)
				seen[*inv.ProjectID] = struct{}{}
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	var projects []model.Project
	dberr.LogWarn("project tree enrich projects by ids",
		s.db.WithContext(ctx).Where("id IN ?", ids).Find(&projects).Error)
	nameMap := map[model.ID]string{}
	for _, p := range projects {
		nameMap[p.ID] = p.Name
	}
	for i := range invoices {
		if invoices[i].ProjectID != nil && *invoices[i].ProjectID != "" {
			invoices[i].ProjectName = nameMap[*invoices[i].ProjectID]
		}
	}
}

// batchLoadMaterials 批量预加载批次关联的物料信息,避免 N+1 查询
func (s *Service) batchLoadMaterials(ctx context.Context, batches []model.GoodsBatch) map[model.ID]model.Material {
	result := make(map[model.ID]model.Material)
	if len(batches) == 0 {
		return result
	}
	materialIDs := make([]model.ID, 0)
	seen := map[model.ID]struct{}{}
	for _, b := range batches {
		if b.MaterialID != nil {
			if _, ok := seen[*b.MaterialID]; !ok {
				materialIDs = append(materialIDs, *b.MaterialID)
				seen[*b.MaterialID] = struct{}{}
			}
		}
	}
	if len(materialIDs) == 0 {
		return result
	}
	var materials []model.Material
	dberr.LogWarn("project tree batch load materials",
		s.db.WithContext(ctx).Where("id IN ?", materialIDs).Find(&materials).Error)
	for _, m := range materials {
		result[m.ID] = m
	}
	return result
}
