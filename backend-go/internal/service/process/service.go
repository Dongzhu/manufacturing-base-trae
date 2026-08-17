package process

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("工艺编码已存在")
)

// 工艺步骤状态流转
var allowedStepStatus = map[string]map[string]bool{
	"pending":     {"in_progress": true, "skipped": true},
	"in_progress": {"completed": true, "failed": true},
	"failed":      {"in_progress": true, "skipped": true},
	"completed":   {}, // 完成不可再次修改
	"skipped":     {"in_progress": true},
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// =============== Process 主数据 CRUD ===============

// ListProcesses 列出工艺主数据
func (s *Service) ListProcesses(ctx context.Context, q query.Page) (*query.Result[model.Process], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Process{})
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.Type != "" {
		dbq = dbq.Where("category = ?", q.Type)
	}
	if v := strings.TrimSpace(q.Search); v != "" {
		like := "%" + v + "%"
		dbq = dbq.Where("process_code LIKE ? OR name LIKE ?", like, like)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Process
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Process]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// GetProcess 获取单个工艺
func (s *Service) GetProcess(ctx context.Context, id model.ID) (*model.Process, error) {
	var p model.Process
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateProcess 创建工艺
func (s *Service) CreateProcess(ctx context.Context, in *model.Process) error {
	if in.ID.IsEmpty() {
		in.ID = model.ID(idgen.ProcessID())
	}
	if in.ProcessCode == "" {
		return errors.New("工艺编码不能为空")
	}
	if in.Name == "" {
		return errors.New("工艺名称不能为空")
	}
	if in.Status == "" {
		in.Status = "active"
	}
	// 编码唯一
	var cnt int64
	if err := s.db.WithContext(ctx).Model(&model.Process{}).
		Where("process_code = ?", in.ProcessCode).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return ErrConflict
	}
	return s.db.WithContext(ctx).Create(in).Error
}

// UpdateProcess 更新工艺
func (s *Service) UpdateProcess(ctx context.Context, id model.ID, in *model.Process) (*model.Process, error) {
	var p model.Process
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.Name != "" {
		updates["name"] = in.Name
	}
	if in.Category != "" {
		updates["category"] = in.Category
	}
	if in.EquipmentType != "" {
		updates["equipment_type"] = in.EquipmentType
	}
	if in.StandardMinutes > 0 {
		updates["standard_minutes"] = in.StandardMinutes
	}
	if in.SetupMinutes > 0 {
		updates["setup_minutes"] = in.SetupMinutes
	}
	if in.QualityRequirement != "" {
		updates["quality_requirement"] = in.QualityRequirement
	}
	if in.Parameters != "" {
		var v interface{}
		if err := json.Unmarshal([]byte(in.Parameters), &v); err != nil {
			return nil, errors.New("工艺参数必须为合法 JSON")
		}
		updates["parameters"] = in.Parameters
	}
	if in.QualityTemplateID != nil {
		updates["quality_template_id"] = in.QualityTemplateID
	}
	updates["inspection_required"] = in.InspectionRequired
	updates["is_critical"] = in.IsCritical
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if err := s.db.WithContext(ctx).Model(&model.Process{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetProcess(ctx, id)
}

// DeleteProcess 删除工艺(校验是否被引用)
func (s *Service) DeleteProcess(ctx context.Context, id model.ID) error {
	var p model.Process
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	// 检查引用
	var cnt int64
	if err := s.db.WithContext(ctx).Model(&model.ProcessStep{}).
		Where("process_id = ? AND status NOT IN ?", id, []string{"completed", "skipped"}).
		Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("该工艺存在未完成工序步骤,无法删除")
	}
	// 软删除:置 deprecated
	return s.db.WithContext(ctx).Model(&model.Process{}).
		Where("id = ?", id).Update("status", "deprecated").Error
}

// CloneProcess 克隆工艺
func (s *Service) CloneProcess(ctx context.Context, id model.ID, newCode string) (*model.Process, error) {
	src, err := s.GetProcess(ctx, id)
	if err != nil {
		return nil, err
	}
	clone := *src
	clone.ID = model.ID(idgen.ProcessID())
	if newCode == "" {
		clone.ProcessCode = src.ProcessCode + "-COPY"
	} else {
		clone.ProcessCode = newCode
	}
	clone.Status = "active"
	clone.Version = "1.0"
	clone.CreatedAt = time.Time{}
	clone.UpdatedAt = time.Time{}
	if err := s.db.WithContext(ctx).Create(&clone).Error; err != nil {
		return nil, err
	}
	return &clone, nil
}

// =============== ProcessStep 步骤执行 ===============

// ListSteps 列出某对象的工序步骤
func (s *Service) ListSteps(ctx context.Context, refType string, refID model.ID) ([]model.ProcessStep, error) {
	var steps []model.ProcessStep
	q := s.db.WithContext(ctx).Preload("Process")
	if refType != "" {
		q = q.Where("ref_type = ?", refType)
	}
	if !refID.IsEmpty() {
		q = q.Where("ref_id = ?", refID)
	}
	if err := q.Order("step_no ASC").Find(&steps).Error; err != nil {
		return nil, err
	}
	return steps, nil
}

// GetStep 获取单个工序步骤
func (s *Service) GetStep(ctx context.Context, id model.ID) (*model.ProcessStep, error) {
	var step model.ProcessStep
	err := s.db.WithContext(ctx).Preload("Process").Where("id = ?", id).First(&step).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &step, nil
}

// CreateStep 创建工序步骤
func (s *Service) CreateStep(ctx context.Context, step *model.ProcessStep) error {
	if step.ID.IsEmpty() {
		step.ID = model.ID(idgen.ProcessStepID())
	}
	if step.RefType == "" || step.RefID.IsEmpty() {
		return errors.New("必须指定 ref_type 与 ref_id")
	}
	if step.ProcessID.IsEmpty() {
		return errors.New("必须指定 process_id")
	}
	if step.StepNo <= 0 {
		return errors.New("步骤序号必须 > 0")
	}
	if step.Status == "" {
		step.Status = "pending"
	}
	// 检查同 ref 下 step_no 唯一
	var cnt int64
	if err := s.db.WithContext(ctx).Model(&model.ProcessStep{}).
		Where("ref_type = ? AND ref_id = ? AND step_no = ?", step.RefType, step.RefID, step.StepNo).
		Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("步骤序号已存在")
	}
	return s.db.WithContext(ctx).Create(step).Error
}

// UpdateStep 更新步骤信息(主要更新状态/数量/时间)
func (s *Service) UpdateStep(ctx context.Context, id model.ID, in *model.ProcessStep) (*model.ProcessStep, error) {
	var step model.ProcessStep
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&step).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.StepName != "" {
		updates["step_name"] = in.StepName
	}
	if in.PlannedQty > 0 {
		updates["planned_qty"] = in.PlannedQty
	}
	if in.CompletedQty >= 0 {
		updates["completed_qty"] = in.CompletedQty
	}
	if in.PlannedStart != nil {
		updates["planned_start"] = in.PlannedStart
	}
	if in.PlannedEnd != nil {
		updates["planned_end"] = in.PlannedEnd
	}
	if in.OwnerID != nil {
		updates["owner_id"] = in.OwnerID
	}
	if in.EquipmentID != nil {
		updates["equipment_id"] = in.EquipmentID
	}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if err := s.db.WithContext(ctx).Model(&model.ProcessStep{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetStep(ctx, id)
}

// UpdateStepStatus 状态流转
func (s *Service) UpdateStepStatus(ctx context.Context, id model.ID, newStatus string) (*model.ProcessStep, error) {
	step, err := s.GetStep(ctx, id)
	if err != nil {
		return nil, err
	}
	if step.Status == newStatus {
		return step, nil
	}
	allowed, ok := allowedStepStatus[step.Status]
	if !ok {
		return nil, errors.New("状态非法:" + step.Status)
	}
	if !allowed[newStatus] {
		return nil, errors.New("不允许从 " + step.Status + " 流转到 " + newStatus)
	}
	updates := map[string]interface{}{"status": newStatus}
	now := time.Now()
	switch newStatus {
	case "in_progress":
		updates["actual_start"] = now
	case "completed":
		updates["actual_end"] = now
		if !step.ActualStart.IsZero() {
			// 自动计算 completed_qty = planned_qty(简化)
			updates["completed_qty"] = step.PlannedQty
		}
	}
	if err := s.db.WithContext(ctx).Model(&model.ProcessStep{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetStep(ctx, id)
}

// ReorderSteps 重新排序工序步骤
func (s *Service) ReorderSteps(ctx context.Context, refType string, refID model.ID, orderedIDs []model.ID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for idx, id := range orderedIDs {
			res := tx.Model(&model.ProcessStep{}).
				Where("id = ? AND ref_type = ? AND ref_id = ?", id, refType, refID).
				Update("step_no", idx+1)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return errors.New("步骤 ID " + string(id) + " 不属于该对象")
			}
		}
		return nil
	})
}

// DeleteStep 删除步骤
func (s *Service) DeleteStep(ctx context.Context, id model.ID) error {
	var step model.ProcessStep
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&step).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if step.Status == "in_progress" || step.Status == "completed" {
		return errors.New("进行中或已完成步骤不可删除")
	}
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.ProcessStep{}).Error
}

// Stats 返回工艺统计
func (s *Service) Stats(ctx context.Context) (map[string]interface{}, error) {
	type statusRow struct {
		Status string
		Count  int64
	}
	var stepRows []statusRow
	if err := s.db.WithContext(ctx).Model(&model.ProcessStep{}).
		Select("status, COUNT(*) as count").Group("status").Find(&stepRows).Error; err != nil {
		return nil, err
	}
	stepOut := map[string]int64{
		"pending": 0, "in_progress": 0, "completed": 0, "skipped": 0, "failed": 0,
	}
	for _, r := range stepRows {
		stepOut[r.Status] = r.Count
	}
	// 工艺主数据统计
	var activeCount, depCount int64
	if err := s.db.WithContext(ctx).Model(&model.Process{}).
		Where("status = ?", "active").Count(&activeCount).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&model.Process{}).
		Where("status = ?", "deprecated").Count(&depCount).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"step_status_counts": stepOut,
		"process_active":     activeCount,
		"process_deprecated": depCount,
	}, nil
}