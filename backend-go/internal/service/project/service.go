package project

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	domain "github.com/manufacturing-base/backend-go/internal/domain/project"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

var (
	ErrNotFound     = errors.New("记录不存在")
	ErrConflict     = errors.New("数据冲突")
	ErrInvalidState = errors.New("状态不允许此操作")
	ErrInvalidInput = errors.New("请求参数无效")
)

type Service struct {
	db    *gorm.DB
	trace *trace.Service
	cache *cache.Cache
}

func NewService(db *gorm.DB, traceSvc *trace.Service, c *cache.Cache) *Service {
	return &Service{db: db, trace: traceSvc, cache: c}
}

func (s *Service) invalidateProjectCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.ProjectInvalidate()...)
}

type ProjectDetail struct {
	model.Project
	Batches       []model.GoodsBatch `json:"batches"`
	ParentProject *model.Project     `json:"parent_project,omitempty"`
	ChildProjects []model.Project    `json:"child_projects,omitempty"`
	Relations     []RelationDetail   `json:"relations"`
}

type BatchDetail struct {
	model.GoodsBatch
	Project  *model.Project            `json:"project,omitempty"`
	Children []model.GoodsBatch        `json:"children"`
	Lineage  []model.BatchLineageEvent `json:"lineage"`
}

type SplitResult struct {
	Parent   model.GoodsBatch   `json:"parent"`
	Children []model.GoodsBatch `json:"children"`
}

type MergeResult struct {
	Merged  model.GoodsBatch   `json:"merged"`
	Sources []model.GoodsBatch `json:"sources"`
}

func (s *Service) ListProjects(ctx context.Context, q query.Page) (*query.Result[model.Project], error) {
	if s.cache == nil {
		return s.listProjectsDB(ctx, q)
	}
	key := cachekeys.ProjectsList(q.Page, q.PageSize, q.Status, q.Search)
	var result query.Result[model.Project]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listProjectsDB(ctx, q)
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

func (s *Service) listProjectsDB(ctx context.Context, q query.Page) (*query.Result[model.Project], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Project{})
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	dbq = s.applyProjectSearch(dbq, q.Search)
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Project
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Project]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetProject(ctx context.Context, id model.ID) (*ProjectDetail, error) {
	var p model.Project
	if err := s.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var batches []model.GoodsBatch
	if err := s.db.WithContext(ctx).Where("project_id = ?", id).Order("created_at DESC").Find(&batches).Error; err != nil {
		return nil, err
	}
	for i := range batches {
		batches[i].ProjectName = p.Name
	}
	parent, err := s.loadParentProject(ctx, p.ParentProjectID)
	if err != nil {
		return nil, err
	}
	children, err := s.loadChildProjects(ctx, id)
	if err != nil {
		return nil, err
	}
	relations, err := s.ListProjectRelations(ctx, id)
	if err != nil {
		return nil, err
	}
	return &ProjectDetail{
		Project:       p,
		Batches:       batches,
		ParentProject: parent,
		ChildProjects: children,
		Relations:     relations,
	}, nil
}

type CreateProjectInput struct {
	Code            string
	Name            string
	Customer        string
	FlowLineID      string
	Remark          string
	ParentProjectID *model.ID
	UserID          model.ID
}

func (s *Service) CreateProject(ctx context.Context, in CreateProjectInput) (*model.Project, error) {
	if in.Code == "" || in.Name == "" {
		return nil, ErrInvalidInput
	}
	if in.ParentProjectID != nil {
		if err := s.validateParentProject(ctx, model.ID(""), *in.ParentProjectID); err != nil {
			return nil, err
		}
	}
	var exists int64
	if err := s.db.WithContext(ctx).Model(&model.Project{}).Where("code = ?", in.Code).Count(&exists).Error; err != nil {
		return nil, err
	}
	if exists > 0 {
		return nil, ErrConflict
	}
	flow := in.FlowLineID
	if flow == "" {
		flow = "standard"
	}
	var customerID *model.ID
	if in.Customer != "" {
		var cust model.Customer
		if err := s.db.WithContext(ctx).Where("name = ?", in.Customer).First(&cust).Error; err == nil {
			customerID = &cust.ID
		}
	}
	p := model.Project{
		ID:                model.NewID(idgen.ProjectID()),
		Code:              in.Code,
		Name:              in.Name,
		CustomerID:        customerID,
		FlowLineID:        flow,
		Status:            "planning",
		CurrentStage:      "procurement",
		RootCorrelationID: model.NewID(idgen.ShortUUID()),
		ParentProjectID:   in.ParentProjectID,
		Remark:            in.Remark,
		CreatedBy:         &in.UserID,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		// 自动创建项目级BOM
		projectBOM := model.BOM{
			ID:           model.NewUUID(),
			BomNo:        "BOM-PRJ-" + p.Code,
			BomScope:     model.BOMScopeProject,
			ProjectID:    &p.ID,
			Version:      "1.0",
			Status:       "active",
			IsActive:     true,
			IndustryType: "manufacturing",
			Remark:       "项目级BOM（自动创建）",
		}
		if err := tx.Create(&projectBOM).Error; err != nil {
			return fmt.Errorf("创建项目级BOM失败: %w", err)
		}
		if s.trace != nil {
			corr := p.RootCorrelationID
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PROJECT_CREATED",
				AggregateType: "project",
				AggregateID:   p.ID,
				CorrelationID: &corr,
				UserID:        &in.UserID,
				EventData:     p,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProjectCache(ctx)
	return &p, nil
}

type UpdateProjectInput struct {
	Name            *string
	Customer        *string
	FlowLineID      *string
	Remark          *string
	CurrentStage    *string
	ParentProjectID *model.ID
	ClearParent     bool
}

func (s *Service) UpdateProject(ctx context.Context, id model.ID, in UpdateProjectInput) (*model.Project, error) {
	var p model.Project
	if err := s.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	oldData := p
	if in.ClearParent {
		in.ParentProjectID = nil
	} else if in.ParentProjectID != nil {
		if err := s.validateParentProject(ctx, id, *in.ParentProjectID); err != nil {
			return nil, err
		}
	}
	updates := map[string]interface{}{}
	if in.Name != nil {
		updates["name"] = *in.Name
	}
	if in.Customer != nil {
		var customerID *model.ID
		if *in.Customer != "" {
			var cust model.Customer
			if err := s.db.WithContext(ctx).Where("name = ?", *in.Customer).First(&cust).Error; err == nil {
				customerID = &cust.ID
			}
		}
		updates["customer_id"] = customerID
	}
	if in.FlowLineID != nil {
		updates["flow_line_id"] = *in.FlowLineID
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	if in.ParentProjectID != nil && !in.ClearParent {
		updates["parent_project_id"] = *in.ParentProjectID
	} else if in.ClearParent {
		updates["parent_project_id"] = nil
	}
	if in.CurrentStage != nil {
		updates["current_stage"] = *in.CurrentStage
		updates["status"] = domain.DeriveProjectStatus(*in.CurrentStage)
	}
	if len(updates) == 0 {
		return &p, nil
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&p).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.First(&p, "id = ?", id).Error; err != nil {
			return err
		}
		if s.trace != nil {
			corr := p.RootCorrelationID
			changeData := map[string]interface{}{
				"before": oldData,
				"after":  p,
			}
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PROJECT_UPDATED",
				AggregateType: "project",
				AggregateID:   p.ID,
				CorrelationID: &corr,
				EventData:     changeData,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProjectCache(ctx)
	return &p, nil
}

func (s *Service) DeleteProject(ctx context.Context, id model.ID) error {
	var active int64
	if err := s.db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("project_id = ? AND lifecycle = ?", id, "active").Count(&active).Error; err != nil {
		return err
	}
	if active > 0 {
		return fmt.Errorf("%w: 项目下仍有活跃批次，请先处理批次后再删除", ErrInvalidState)
	}
	var p model.Project
	if err := s.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.Project{}, "id = ?", id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if s.trace != nil {
			corr := p.RootCorrelationID
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PROJECT_DELETED",
				AggregateType: "project",
				AggregateID:   p.ID,
				CorrelationID: &corr,
				EventData:     p,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidateProjectCache(ctx)
	return nil
}

func (s *Service) DeleteBatch(ctx context.Context, id model.ID) error {
	var b model.GoodsBatch
	if err := s.db.WithContext(ctx).First(&b, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if b.Lifecycle == "active" {
		return fmt.Errorf("%w: 活跃批次不可删除，请先拆分/合并或关闭", ErrInvalidState)
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&b).Error; err != nil {
			return err
		}
		if s.trace != nil {
			corr := b.CorrelationID
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BATCH_DELETED",
				AggregateType: "goods_batch",
				AggregateID:   b.ID,
				CorrelationID: &corr,
				EventData:     b,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return s.syncProjectInTx(tx, b.ProjectID)
	})
	if err != nil {
		return err
	}
	s.invalidateProjectCache(ctx)
	return nil
}

func (s *Service) ListBatches(ctx context.Context, q query.Page, projectID, lifecycle string) (*query.Result[model.GoodsBatch], error) {
	if s.cache == nil {
		return s.listBatchesDB(ctx, q, projectID, lifecycle)
	}
	key := cachekeys.BatchesList(q.Page, q.PageSize, projectID, lifecycle)
	var result query.Result[model.GoodsBatch]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listBatchesDB(ctx, q, projectID, lifecycle)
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

func (s *Service) listBatchesDB(ctx context.Context, q query.Page, projectID, lifecycle string) (*query.Result[model.GoodsBatch], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.GoodsBatch{})
	if projectID != "" {
		dbq = dbq.Where("project_id = ?", model.ID(projectID))
	}
	if lifecycle != "" {
		dbq = dbq.Where("lifecycle = ?", lifecycle)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.GoodsBatch
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	s.fillProjectNames(ctx, items)
	return &query.Result[model.GoodsBatch]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetBatch(ctx context.Context, id model.ID) (*BatchDetail, error) {
	var b model.GoodsBatch
	if err := s.db.WithContext(ctx).First(&b, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var p model.Project
	var projectPtr *model.Project
	if err := s.db.WithContext(ctx).First(&p, "id = ?", b.ProjectID).Error; err == nil {
		b.ProjectName = p.Name
		projectPtr = &p
	}
	var children []model.GoodsBatch
	dberr.LogWarn("project find child batches",
		s.db.WithContext(ctx).Where("parent_batch_id = ?", id).Find(&children).Error)
	s.fillProjectNames(ctx, children)

	var lineage []model.BatchLineageEvent
	dberr.LogWarn("project find batch lineage",
		s.db.WithContext(ctx).Where("project_id = ?", b.ProjectID).Order("created_at DESC").Find(&lineage).Error)
	filtered := make([]model.BatchLineageEvent, 0)
	idStr := id.String()
	for _, e := range lineage {
		if e.TargetBatchID != nil && e.TargetBatchID.String() == idStr {
			filtered = append(filtered, e)
			continue
		}
		for _, sid := range e.SourceIDs {
			if sid == idStr {
				filtered = append(filtered, e)
				break
			}
		}
	}

	return &BatchDetail{
		GoodsBatch: b,
		Project:    projectPtr,
		Children:   children,
		Lineage:    filtered,
	}, nil
}

type CreateBatchInput struct {
	ProjectID    model.ID
	LotNo        string
	MaterialName string
	MaterialID   *model.ID
	Quantity     float64
	Unit         string
	FlowLineID   string
	CurrentStage string
	Remark       string
	UserID       model.ID
}

func (s *Service) CreateBatch(ctx context.Context, in CreateBatchInput) (*model.GoodsBatch, error) {
	if in.LotNo == "" || in.MaterialName == "" || in.Quantity <= 0 {
		return nil, ErrInvalidInput
	}
	var p model.Project
	if err := s.db.WithContext(ctx).First(&p, "id = ?", in.ProjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var dup int64
	if err := s.db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("project_id = ? AND lot_no = ?", in.ProjectID, in.LotNo).Count(&dup).Error; err != nil {
		return nil, err
	}
	if dup > 0 {
		return nil, fmt.Errorf("%w: 同项目下批次号已存在", ErrConflict)
	}
	flow := in.FlowLineID
	if flow == "" {
		flow = p.FlowLineID
	}
	stage := in.CurrentStage
	if stage == "" {
		stage = "procurement"
	}
	unit := in.Unit
	if unit == "" {
		unit = "pcs"
	}
	b := model.GoodsBatch{
		ID:            model.NewID(idgen.BatchID()),
		LotNo:         in.LotNo,
		ProjectID:     in.ProjectID,
		ProjectName:   p.Name,
		MaterialID:    in.MaterialID,
		MaterialName:  in.MaterialName,
		Quantity:      in.Quantity,
		Unit:          unit,
		FlowLineID:    flow,
		Lifecycle:     "active",
		CurrentStage:  stage,
		CorrelationID: model.NewID(idgen.ShortUUID()),
		Remark:        in.Remark,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&b).Error; err != nil {
			return err
		}
		// 自动创建批次级BOM：查找项目级BOM作为父级
		var projectBOM model.BOM
		parentBOMID := model.ID("")
		if err := tx.Where("bom_scope = ? AND project_id = ?", model.BOMScopeProject, in.ProjectID).First(&projectBOM).Error; err == nil {
			parentBOMID = projectBOM.ID
		}
		batchBOM := model.BOM{
			ID:           model.NewUUID(),
			BomNo:        "BOM-BAT-" + b.LotNo,
			BomScope:     model.BOMScopeBatch,
			ProjectID:    &b.ProjectID,
			BatchID:      &b.ID,
			Version:      "1.0",
			Status:       "active",
			IsActive:     true,
			IndustryType: "manufacturing",
			Remark:       "批次级BOM（自动创建）",
		}
		if parentBOMID != "" {
			batchBOM.ParentBOMID = &parentBOMID
		}
		if err := tx.Create(&batchBOM).Error; err != nil {
			return fmt.Errorf("创建批次级BOM失败: %w", err)
		}
		// 如果有父BOM，创建继承关系
		if parentBOMID != "" {
			inheritance := model.BOMInheritance{
				ID:              model.NewUUID(),
				ParentBOMID:     projectBOM.ID,
				ChildBOMID:      batchBOM.ID,
				InheritanceType: "full",
			}
			if err := tx.Create(&inheritance).Error; err != nil {
				return fmt.Errorf("创建BOM继承关系失败: %w", err)
			}
		}
		if s.trace != nil {
			corr := b.CorrelationID
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BATCH_CREATED",
				AggregateType: "goods_batch",
				AggregateID:   b.ID,
				CorrelationID: &corr,
				UserID:        &in.UserID,
				EventData:     b,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return s.syncProjectInTx(tx, in.ProjectID)
	}); err != nil {
		return nil, err
	}
	s.invalidateProjectCache(ctx)
	return &b, nil
}

type UpdateBatchInput struct {
	LotNo        *string
	Quantity     *float64
	FlowLineID   *string
	CurrentStage *string
	Remark       *string
}

func (s *Service) UpdateBatch(ctx context.Context, id model.ID, in UpdateBatchInput) (*model.GoodsBatch, error) {
	var b model.GoodsBatch
	if err := s.db.WithContext(ctx).First(&b, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if b.Lifecycle != "active" {
		return nil, fmt.Errorf("%w: 仅活跃批次可编辑", ErrInvalidState)
	}
	oldData := b
	updates := map[string]interface{}{}
	if in.LotNo != nil {
		updates["lot_no"] = *in.LotNo
	}
	if in.Quantity != nil {
		updates["quantity"] = *in.Quantity
	}
	if in.FlowLineID != nil {
		updates["flow_line_id"] = *in.FlowLineID
	}
	if in.CurrentStage != nil {
		updates["current_stage"] = *in.CurrentStage
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	if len(updates) == 0 {
		return &b, nil
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&b).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.First(&b, "id = ?", id).Error; err != nil {
			return err
		}
		if s.trace != nil {
			corr := b.CorrelationID
			changeData := map[string]interface{}{
				"before": oldData,
				"after":  b,
			}
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BATCH_UPDATED",
				AggregateType: "goods_batch",
				AggregateID:   b.ID,
				CorrelationID: &corr,
				EventData:     changeData,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return s.syncProjectInTx(tx, b.ProjectID)
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProjectCache(ctx)
	return &b, nil
}

func (s *Service) AdvanceBatchStage(ctx context.Context, id model.ID, stage string, userID model.ID) (*model.GoodsBatch, error) {
	if stage == "" {
		return nil, ErrInvalidInput
	}
	var b model.GoodsBatch
	if err := s.db.WithContext(ctx).First(&b, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if b.Lifecycle != "active" {
		return nil, fmt.Errorf("%w: 仅活跃批次可推进工序", ErrInvalidState)
	}
	oldStage := b.CurrentStage
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&b).Update("current_stage", stage).Error; err != nil {
			return err
		}
		b.CurrentStage = stage
		if s.trace != nil {
			corr := b.CorrelationID
			changeData := map[string]interface{}{
				"from_stage": oldStage,
				"to_stage":   stage,
			}
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BATCH_STAGE_ADVANCED",
				AggregateType: "goods_batch",
				AggregateID:   b.ID,
				CorrelationID: &corr,
				UserID:        &userID,
				EventData:     changeData,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return s.syncProjectInTx(tx, b.ProjectID)
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProjectCache(ctx)
	return &b, nil
}

type SplitPart struct {
	Quantity     float64
	LotNo        string
	FlowLineID   string
	CurrentStage string
}

func (s *Service) SplitBatch(ctx context.Context, id model.ID, splits []SplitPart, userID model.ID) (*SplitResult, error) {
	if len(splits) < 2 {
		return nil, ErrInvalidInput
	}
	var parent model.GoodsBatch
	if err := s.db.WithContext(ctx).First(&parent, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if parent.Lifecycle != "active" {
		return nil, fmt.Errorf("%w: 仅活跃批次可拆分", ErrInvalidState)
	}
	var total float64
	for _, sp := range splits {
		total += sp.Quantity
	}
	if math.Abs(total-parent.Quantity) > 0.001 {
		return nil, fmt.Errorf("%w: 拆分数量之和必须等于原批次", ErrInvalidInput)
	}

	result := &SplitResult{Parent: parent}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&parent).Update("lifecycle", "split").Error; err != nil {
			return err
		}
		parent.Lifecycle = "split"

		children := make([]model.GoodsBatch, 0, len(splits))
		for i, sp := range splits {
			lotNo := sp.LotNo
			if lotNo == "" {
				lotNo = fmt.Sprintf("%s-%d", parent.LotNo, i+1)
			}
			flow := sp.FlowLineID
			if flow == "" {
				flow = parent.FlowLineID
			}
			stage := sp.CurrentStage
			if stage == "" {
				stage = parent.CurrentStage
			}
			child := model.GoodsBatch{
				ID:            model.NewID(idgen.BatchID()),
				LotNo:         lotNo,
				ProjectID:     parent.ProjectID,
				ProjectName:   parent.ProjectName,
				MaterialID:    parent.MaterialID,
				MaterialName:  parent.MaterialName,
				Quantity:      sp.Quantity,
				Unit:          parent.Unit,
				FlowLineID:    flow,
				Lifecycle:     "active",
				CurrentStage:  stage,
				CorrelationID: parent.CorrelationID,
				ParentBatchID: &parent.ID,
			}
			if err := tx.Create(&child).Error; err != nil {
				return err
			}
			// 为拆分出的子批次自动创建批次级BOM
			var projectBOMForSplit model.BOM
			parentBOMIDForSplit := model.ID("")
			if err := tx.Where("bom_scope = ? AND project_id = ?", model.BOMScopeProject, parent.ProjectID).First(&projectBOMForSplit).Error; err == nil {
				parentBOMIDForSplit = projectBOMForSplit.ID
			}
			childBatchBOM := model.BOM{
				ID:           model.NewUUID(),
				BomNo:        "BOM-BAT-" + child.LotNo,
				BomScope:     model.BOMScopeBatch,
				ProjectID:    &child.ProjectID,
				BatchID:      &child.ID,
				Version:      "1.0",
				Status:       "active",
				IsActive:     true,
				IndustryType: "manufacturing",
				Remark:       "批次级BOM（拆分自动创建）",
			}
			if parentBOMIDForSplit != "" {
				childBatchBOM.ParentBOMID = &parentBOMIDForSplit
			}
			if err := tx.Create(&childBatchBOM).Error; err != nil {
				return fmt.Errorf("创建拆分子批次BOM失败: %w", err)
			}
			if parentBOMIDForSplit != "" {
				childInh := model.BOMInheritance{
					ID:              model.NewUUID(),
					ParentBOMID:     projectBOMForSplit.ID,
					ChildBOMID:      childBatchBOM.ID,
					InheritanceType: "full",
				}
				if err := tx.Create(&childInh).Error; err != nil {
					return fmt.Errorf("创建拆分子批次BOM继承关系失败: %w", err)
				}
			}
			child.ProjectName = parent.ProjectName
			children = append(children, child)
		}
		ev := model.BatchLineageEvent{
			ID:            model.NewID(idgen.GenerateByModule("batch_lineage_event")),
			BatchID:       parent.ID,
			EventType:     "split",
			SourceIDs:     []string{parent.ID.String()},
			TargetBatchID: &children[0].ID,
			OperatorID:    &userID,
			Remark:        fmt.Sprintf("拆分为 %d 个子批次", len(children)),
		}
		if err := tx.Create(&ev).Error; err != nil {
			return err
		}
		result.Children = children
		return s.syncProjectInTx(tx, parent.ProjectID)
	}); err != nil {
		return nil, err
	}
	result.Parent.Lifecycle = "split"
	s.invalidateProjectCache(ctx)
	return result, nil
}

type MergeInput struct {
	SourceBatchIDs  []model.ID
	TargetProjectID model.ID
	LotNo           string
	MaterialName    string
	FlowLineID      string
	CurrentStage    string
	Remark          string
	UserID          model.ID
}

func (s *Service) MergeBatches(ctx context.Context, in MergeInput) (*MergeResult, error) {
	if len(in.SourceBatchIDs) < 1 || in.LotNo == "" {
		return nil, ErrInvalidInput
	}
	var targetProject model.Project
	if err := s.db.WithContext(ctx).First(&targetProject, "id = ?", in.TargetProjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	result := &MergeResult{}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sources := make([]model.GoodsBatch, 0, len(in.SourceBatchIDs))
		var totalQty float64
		sourceIDStrs := make([]string, 0, len(in.SourceBatchIDs))
		projectIDs := map[model.ID]struct{}{in.TargetProjectID: {}}

		for _, sid := range in.SourceBatchIDs {
			var b model.GoodsBatch
			if err := tx.First(&b, "id = ?", sid).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrNotFound
				}
				return err
			}
			if b.Lifecycle != "active" {
				return fmt.Errorf("%w: 批次 %s 不可合并", ErrInvalidState, b.LotNo)
			}
			if err := tx.Model(&b).Update("lifecycle", "merged").Error; err != nil {
				return err
			}
			b.Lifecycle = "merged"
			sources = append(sources, b)
			totalQty += b.Quantity
			sourceIDStrs = append(sourceIDStrs, b.ID.String())
			projectIDs[b.ProjectID] = struct{}{}
		}

		flow := in.FlowLineID
		if flow == "" {
			flow = targetProject.FlowLineID
		}
		stage := in.CurrentStage
		if stage == "" {
			stage = sources[0].CurrentStage
		}
		merged := model.GoodsBatch{
			ID:            model.NewID(idgen.BatchID()),
			LotNo:         in.LotNo,
			ProjectID:     in.TargetProjectID,
			ProjectName:   targetProject.Name,
			MaterialID:    sources[0].MaterialID,
			MaterialName:  in.MaterialName,
			Quantity:      totalQty,
			Unit:          sources[0].Unit,
			FlowLineID:    flow,
			Lifecycle:     "active",
			CurrentStage:  stage,
			CorrelationID: model.NewID(idgen.ShortUUID()),
			MergedFromIDs: sourceIDStrs,
			Remark:        in.Remark,
		}
		if err := tx.Create(&merged).Error; err != nil {
			return err
		}
		// 为合并出的新批次自动创建批次级BOM
		var projectBOMForMerge model.BOM
		parentBOMIDForMerge := model.ID("")
		if err := tx.Where("bom_scope = ? AND project_id = ?", model.BOMScopeProject, in.TargetProjectID).First(&projectBOMForMerge).Error; err == nil {
			parentBOMIDForMerge = projectBOMForMerge.ID
		}
		mergedBatchBOM := model.BOM{
			ID:           model.NewUUID(),
			BomNo:        "BOM-BAT-" + merged.LotNo,
			BomScope:     model.BOMScopeBatch,
			ProjectID:    &in.TargetProjectID,
			BatchID:      &merged.ID,
			Version:      "1.0",
			Status:       "active",
			IsActive:     true,
			IndustryType: "manufacturing",
			Remark:       "批次级BOM（合并自动创建）",
		}
		if parentBOMIDForMerge != "" {
			mergedBatchBOM.ParentBOMID = &parentBOMIDForMerge
		}
		if err := tx.Create(&mergedBatchBOM).Error; err != nil {
			return fmt.Errorf("创建合并批次BOM失败: %w", err)
		}
		if parentBOMIDForMerge != "" {
			mergeInh := model.BOMInheritance{
				ID:              model.NewUUID(),
				ParentBOMID:     projectBOMForMerge.ID,
				ChildBOMID:      mergedBatchBOM.ID,
				InheritanceType: "full",
			}
			if err := tx.Create(&mergeInh).Error; err != nil {
				return fmt.Errorf("创建合并批次BOM继承关系失败: %w", err)
			}
		}
		ev := model.BatchLineageEvent{
			ID:            model.NewID(idgen.GenerateByModule("batch_lineage_event")),
			BatchID:       merged.ID,
			EventType:     "merge",
			SourceIDs:     sourceIDStrs,
			TargetBatchID: &merged.ID,
			OperatorID:    &in.UserID,
			Remark:        in.Remark,
		}
		if ev.Remark == "" {
			ev.Remark = fmt.Sprintf("合并 %d 个批次", len(sources))
		}
		if err := tx.Create(&ev).Error; err != nil {
			return err
		}
		result.Merged = merged
		result.Sources = sources
		for pid := range projectIDs {
			if err := s.syncProjectInTx(tx, pid); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	s.invalidateProjectCache(ctx)
	return result, nil
}

func (s *Service) syncProjectInTx(tx *gorm.DB, projectID model.ID) error {
	var batches []model.GoodsBatch
	if err := tx.Where("project_id = ? AND lifecycle = ?", projectID, "active").Find(&batches).Error; err != nil {
		return err
	}
	stages := make([]string, 0, len(batches))
	for _, b := range batches {
		stages = append(stages, b.CurrentStage)
	}
	var p model.Project
	if err := tx.First(&p, "id = ?", projectID).Error; err != nil {
		return err
	}
	domain.SyncProjectStage(&p.Status, &p.CurrentStage, stages)
	return tx.Model(&p).Updates(map[string]interface{}{
		"status":        p.Status,
		"current_stage": p.CurrentStage,
	}).Error
}

func (s *Service) fillProjectNames(ctx context.Context, batches []model.GoodsBatch) {
	if len(batches) == 0 {
		return
	}
	ids := make([]model.ID, 0)
	seen := map[model.ID]struct{}{}
	for _, b := range batches {
		if _, ok := seen[b.ProjectID]; !ok {
			ids = append(ids, b.ProjectID)
			seen[b.ProjectID] = struct{}{}
		}
	}
	var projects []model.Project
	dberr.LogWarn("project fillProjectNames enrich projects",
		s.db.WithContext(ctx).Where("id IN ?", ids).Find(&projects).Error)
	nameMap := map[model.ID]string{}
	for _, p := range projects {
		nameMap[p.ID] = p.Name
	}
	for i := range batches {
		batches[i].ProjectName = nameMap[batches[i].ProjectID]
	}
}
