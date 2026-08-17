package equipment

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
	ErrNotFound      = errors.New("记录不存在")
	ErrInvalidStatus = errors.New("设备状态不合法")
	ErrConflict      = errors.New("设备编码已存在")
)

// 设备状态流转规则(支持合法变更)
var allowedEquipmentStatus = map[string]map[string]bool{
	"idle":       {"running": true, "maintenance": true, "fault": true, "scrapped": true},
	"running":    {"idle": true, "maintenance": true, "fault": true, "scrapped": true},
	"maintenance": {"idle": true, "fault": true, "scrapped": true},
	"fault":      {"idle": true, "maintenance": true, "scrapped": true},
	"scrapped":   {}, // 报废不可恢复
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// =============== Equipment CRUD ===============

// ListEquipment 列出设备,支持分页 + 过滤(状态/类型/产线/搜索)
func (s *Service) ListEquipment(ctx context.Context, q query.Page) (*query.Result[model.Equipment], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Equipment{})
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.Type != "" {
		dbq = dbq.Where("equipment_type = ?", q.Type)
	}
	if v := strings.TrimSpace(q.Search); v != "" {
		like := "%" + v + "%"
		dbq = dbq.Where("equipment_code LIKE ? OR name LIKE ? OR manufacturer LIKE ? OR model LIKE ?",
			like, like, like, like)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Equipment
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Equipment]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// GetEquipment 获取单个设备
func (s *Service) GetEquipment(ctx context.Context, id model.ID) (*model.Equipment, error) {
	var e model.Equipment
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// CreateEquipment 创建设备
func (s *Service) CreateEquipment(ctx context.Context, in *model.Equipment) error {
	if in.ID.IsEmpty() {
		in.ID = model.ID(idgen.EquipmentID())
	}
	if in.EquipmentCode == "" {
		return errors.New("设备编码不能为空")
	}
	if in.Name == "" {
		return errors.New("设备名称不能为空")
	}
	// 检查编码唯一
	var cnt int64
	if err := s.db.WithContext(ctx).Model(&model.Equipment{}).
		Where("equipment_code = ?", in.EquipmentCode).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return ErrConflict
	}
	if in.Status == "" {
		in.Status = "idle"
	}
	if err := s.db.WithContext(ctx).Create(in).Error; err != nil {
		return err
	}
	// 记录初始状态变更
	return s.recordStatusChange(ctx, in.ID, "", in.Status, "设备建档", nil, "", nil)
}

// UpdateEquipment 更新设备主数据(仅允许部分字段)
func (s *Service) UpdateEquipment(ctx context.Context, id model.ID, in *model.Equipment) (*model.Equipment, error) {
	var e model.Equipment
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&e).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if e.Status == "scrapped" {
		return nil, errors.New("报废设备不可修改")
	}
	updates := map[string]interface{}{}
	if in.Name != "" {
		updates["name"] = in.Name
	}
	if in.EquipmentType != "" {
		updates["equipment_type"] = in.EquipmentType
	}
	if in.Manufacturer != "" {
		updates["manufacturer"] = in.Manufacturer
	}
	if in.Model != "" {
		updates["model"] = in.Model
	}
	if in.SerialNumber != "" {
		updates["serial_number"] = in.SerialNumber
	}
	if in.ProductionLine != "" {
		updates["production_line"] = in.ProductionLine
	}
	if in.Workstation != "" {
		updates["workstation"] = in.Workstation
	}
	if in.Workshop != "" {
		updates["workshop"] = in.Workshop
	}
	if in.Location != "" {
		updates["location"] = in.Location
	}
	if in.Parameters != "" {
		// 验证 JSON 合法
		var v interface{}
		if err := json.Unmarshal([]byte(in.Parameters), &v); err != nil {
			return nil, errors.New("设备参数必须为合法 JSON")
		}
		updates["parameters"] = in.Parameters
	}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if in.LastMaintenanceAt != nil {
		updates["last_maintenance_at"] = in.LastMaintenanceAt
	}
	if in.NextMaintenanceAt != nil {
		updates["next_maintenance_at"] = in.NextMaintenanceAt
	}
	if in.OwnerID != nil {
		updates["owner_id"] = in.OwnerID
	}
	if err := s.db.WithContext(ctx).Model(&model.Equipment{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetEquipment(ctx, id)
}

// UpdateEquipmentStatus 状态流转
func (s *Service) UpdateEquipmentStatus(ctx context.Context, id model.ID, newStatus, reason string, operatorID *model.ID) (*model.Equipment, error) {
	var e model.Equipment
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&e).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if e.Status == newStatus {
		return &e, nil
	}
	allowed, ok := allowedEquipmentStatus[e.Status]
	if !ok {
		return nil, ErrInvalidStatus
	}
	if !allowed[newStatus] {
		return nil, errors.New("不允许从 " + e.Status + " 流转到 " + newStatus)
	}
	updates := map[string]interface{}{"status": newStatus}
	// 累计运行时间(简化为:从 maintenance 进入 running 时清零记录;此处简化处理)
	if newStatus == "running" && e.Status == "idle" {
		// 进入运行态,记录启动时刻
		// 字段可能不存在于所有 DB schema,此处仅做状态切换
		_ = time.Now()
	}
	if err := s.db.WithContext(ctx).Model(&model.Equipment{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	// 记录状态历史
	if err := s.recordStatusChange(ctx, id, e.Status, newStatus, reason, operatorID, "", nil); err != nil {
		return nil, err
	}
	return s.GetEquipment(ctx, id)
}

// DeleteEquipment 删除设备(仅 scrapped 状态允许物理删除;否则软删=状态置 scrapped)
func (s *Service) DeleteEquipment(ctx context.Context, id model.ID, operatorID *model.ID) error {
	var e model.Equipment
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&e).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if e.Status != "scrapped" {
		// 软删除:状态流转到 scrapped
		_, err := s.UpdateEquipmentStatus(ctx, id, "scrapped", "删除设备(系统操作)", operatorID)
		return err
	}
	// 物理删除
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先删维护日志
		if err := tx.Where("equipment_id = ?", id).Delete(&model.EquipmentMaintenanceLog{}).Error; err != nil {
			return err
		}
		if err := tx.Where("equipment_id = ?", id).Delete(&model.EquipmentStatusHistory{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&model.Equipment{}).Error
	})
}

// =============== Maintenance Logs ===============

func (s *Service) ListMaintenanceLogs(ctx context.Context, equipmentID model.ID) ([]model.EquipmentMaintenanceLog, error) {
	var logs []model.EquipmentMaintenanceLog
	err := s.db.WithContext(ctx).
		Preload("Equipment").
		Where("equipment_id = ?", equipmentID).
		Order("started_at DESC").
		Find(&logs).Error
	return logs, err
}

// CreateMaintenanceLog 创建维护日志,同时更新设备状态为 maintenance 并记录历史
func (s *Service) CreateMaintenanceLog(ctx context.Context, log *model.EquipmentMaintenanceLog) error {
	if log.ID.IsEmpty() {
		log.ID = model.ID(idgen.EquipmentMaintenanceLogID())
	}
	if log.EquipmentID.IsEmpty() {
		return errors.New("必须指定设备")
	}
	if log.Title == "" {
		return errors.New("维护标题不能为空")
	}
	if log.MaintenanceType == "" {
		log.MaintenanceType = "corrective"
	}
	if log.Status == "" {
		log.Status = "in_progress"
	}
	if log.StartedAt.IsZero() {
		log.StartedAt = time.Now()
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 检查设备状态是否允许
		var e model.Equipment
		if err := tx.Where("id = ?", log.EquipmentID).First(&e).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if e.Status == "scrapped" {
			return errors.New("报废设备不可维护")
		}
		// 创建维护日志
		if err := tx.Create(log).Error; err != nil {
			return err
		}
		// 设备状态切到 maintenance(若非)
		if e.Status != "maintenance" {
			if err := tx.Model(&model.Equipment{}).
				Where("id = ?", log.EquipmentID).
				Update("status", "maintenance").Error; err != nil {
				return err
			}
			// 记录状态历史
			hist := model.EquipmentStatusHistory{
				ID:          model.NewUUID(),
				EquipmentID: log.EquipmentID,
				OldStatus:   e.Status,
				NewStatus:   "maintenance",
				Reason:      "开始维护:" + log.Title,
				OperatorID:  log.OperatorID,
				ChangedAt:   time.Now(),
			}
			if err := tx.Create(&hist).Error; err != nil {
				return err
			}
		}
		// 更新设备 last_maintenance_at
		if err := tx.Model(&model.Equipment{}).
			Where("id = ?", log.EquipmentID).
			Update("last_maintenance_at", log.StartedAt).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

// CompleteMaintenanceLog 完成维护(更新完成时间/状态/成本,并恢复设备到 idle)
func (s *Service) CompleteMaintenanceLog(ctx context.Context, logID model.ID, cost float64, partsUsed, remark string) error {
	var log model.EquipmentMaintenanceLog
	if err := s.db.WithContext(ctx).Where("id = ?", logID).First(&log).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if log.Status == "completed" {
		return errors.New("维护已完成")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		updates := map[string]interface{}{
			"status":       "completed",
			"completed_at": now,
			"cost":         cost,
		}
		if partsUsed != "" {
			var v interface{}
			if err := json.Unmarshal([]byte(partsUsed), &v); err != nil {
				return errors.New("备件消耗必须为合法 JSON")
			}
			updates["parts_used"] = partsUsed
		}
		if remark != "" {
			updates["remark"] = remark
		}
		if err := tx.Model(&model.EquipmentMaintenanceLog{}).
			Where("id = ?", logID).Updates(updates).Error; err != nil {
			return err
		}
		// 设备状态恢复 idle(若当前是 maintenance)
		var e model.Equipment
		if err := tx.Where("id = ?", log.EquipmentID).First(&e).Error; err != nil {
			return err
		}
		if e.Status == "maintenance" {
			if err := tx.Model(&model.Equipment{}).
				Where("id = ?", log.EquipmentID).
				Update("status", "idle").Error; err != nil {
				return err
			}
			hist := model.EquipmentStatusHistory{
				ID:          model.NewUUID(),
				EquipmentID: log.EquipmentID,
				OldStatus:   "maintenance",
				NewStatus:   "idle",
				Reason:      "维护完成:" + log.Title,
				ChangedAt:   now,
			}
			if err := tx.Create(&hist).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// =============== Helpers ===============

func (s *Service) recordStatusChange(ctx context.Context, eqID model.ID, oldStatus, newStatus, reason string, operatorID *model.ID, refType string, refID *model.ID) error {
	if oldStatus == newStatus {
		return nil
	}
	hist := model.EquipmentStatusHistory{
		ID:          model.NewUUID(),
		EquipmentID: eqID,
		OldStatus:   oldStatus,
		NewStatus:   newStatus,
		Reason:      reason,
		OperatorID:  operatorID,
		RefType:     refType,
		RefID:       refID,
		ChangedAt:   time.Now(),
	}
	return s.db.WithContext(ctx).Create(&hist).Error
}

// GetStatusHistory 查询设备状态变更历史
func (s *Service) GetStatusHistory(ctx context.Context, equipmentID model.ID, limit int) ([]model.EquipmentStatusHistory, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var hist []model.EquipmentStatusHistory
	err := s.db.WithContext(ctx).
		Where("equipment_id = ?", equipmentID).
		Order("changed_at DESC").
		Limit(limit).
		Find(&hist).Error
	return hist, err
}

// Stats 返回设备统计
func (s *Service) Stats(ctx context.Context) (map[string]interface{}, error) {
	type countRow struct {
		Status string
		Count  int64
	}
	var rows []countRow
	if err := s.db.WithContext(ctx).Model(&model.Equipment{}).
		Select("status, COUNT(*) as count").
		Group("status").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[string]int64{
		"idle": 0, "running": 0, "maintenance": 0, "fault": 0, "scrapped": 0,
	}
	for _, r := range rows {
		out[r.Status] = r.Count
	}
	// 待维护设备(下此维护已过)
	var dueCount int64
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(&model.Equipment{}).
		Where("next_maintenance_at IS NOT NULL AND next_maintenance_at <= ?", now).
		Count(&dueCount).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"status_counts":  out,
		"due_maintenance": dueCount,
	}, nil
}