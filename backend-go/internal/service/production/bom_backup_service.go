package production

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// BOMBackupService 操作前备份服务（自动快照 + 回滚兜底）
// 每次写主库前自动快照受影响行，支持按 operation_id 分组原子回滚
type BOMBackupService struct {
	db *gorm.DB
}

func NewBOMBackupService(db *gorm.DB) *BOMBackupService {
	return &BOMBackupService{db: db}
}

// BackupInput 创建备份的输入参数
type BackupInput struct {
	OperationID string
	BOMID       string
	Scope       string
	OpType      string
	Table       string
	RowID       string
	Action      string // insert/update/delete
	Snapshot    interface{}
}

// CreateBackup 创建操作前备份快照
func (s *BOMBackupService) CreateBackup(ctx context.Context, in BackupInput, userID string) error {
	var snapshotJSON *string
	if in.Snapshot != nil {
		data, err := json.Marshal(in.Snapshot)
		if err != nil {
			return fmt.Errorf("序列化快照失败: %w", err)
		}
		s := string(data)
		snapshotJSON = &s
	}

	record := model.BOMOperationBackup{
		ID:           uuid.NewString(),
		OperationID:  in.OperationID,
		BOMID:        in.BOMID,
		Scope:        in.Scope,
		OpType:       in.OpType,
		Table:        in.Table,
		RowID:        in.RowID,
		Action:       in.Action,
		SnapshotJSON: snapshotJSON,
		CreatedBy:    userID,
		Status:       model.BackupStatusActive,
	}
	return s.db.WithContext(ctx).Create(&record).Error
}

// CreateBackupFromRow 从数据库行创建备份（查询当前值后快照）
func (s *BOMBackupService) CreateBackupFromRow(ctx context.Context, operationID, bomID, scope, opType, tableName, rowID, action, userID string) error {
	var snapshot interface{}
	if action == "update" || action == "delete" {
		var result map[string]interface{}
		err := s.db.WithContext(ctx).Table(tableName).Where("id = ?", rowID).First(&result).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("查询备份源行失败: %w", err)
		}
		snapshot = result
	}
	return s.CreateBackup(ctx, BackupInput{
		OperationID: operationID,
		BOMID:       bomID,
		Scope:       scope,
		OpType:      opType,
		Table:       tableName,
		RowID:       rowID,
		Action:      action,
		Snapshot:    snapshot,
	}, userID)
}

// Rollback 按 operation_id 原子回滚（反向恢复）
func (s *BOMBackupService) Rollback(ctx context.Context, operationID, userID string) error {
	var backups []model.BOMOperationBackup
	err := s.db.WithContext(ctx).
		Where("operation_id = ? AND status = ?", operationID, model.BackupStatusActive).
		Order("created_at DESC").
		Find(&backups).Error
	if err != nil {
		return err
	}
	if len(backups) == 0 {
		return errors.New("未找到可回滚的备份记录")
	}

	now := time.Now()
	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, b := range backups {
		switch b.Action {
		case "insert":
			if err := tx.Table(b.Table).Where("id = ?", b.RowID).Delete(nil).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("回滚 insert 失败 (table=%s row=%s): %w", b.Table, b.RowID, err)
			}
		case "update", "delete":
			if b.SnapshotJSON != nil {
				var snapshot map[string]interface{}
				if err := json.Unmarshal([]byte(*b.SnapshotJSON), &snapshot); err != nil {
					tx.Rollback()
					return fmt.Errorf("反序列化快照失败: %w", err)
				}
				if b.Action == "delete" {
					snapshot["id"] = b.RowID
					if err := tx.Table(b.Table).Create(&snapshot).Error; err != nil {
						tx.Rollback()
						return fmt.Errorf("回滚 delete 失败 (table=%s row=%s): %w", b.Table, b.RowID, err)
					}
				} else {
					if err := tx.Table(b.Table).Where("id = ?", b.RowID).Updates(&snapshot).Error; err != nil {
						tx.Rollback()
						return fmt.Errorf("回滚 update 失败 (table=%s row=%s): %w", b.Table, b.RowID, err)
					}
				}
			}
		}
		if err := tx.Model(&model.BOMOperationBackup{}).Where("id = ?", b.ID).
			Updates(map[string]interface{}{"status": model.BackupStatusRolledBack, "rolled_back_at": now, "rolled_back_by": userID}).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// ListBackups 查询 BOM 的历史备份
func (s *BOMBackupService) ListBackups(ctx context.Context, bomID string, page, pageSize int) ([]model.BOMOperationBackup, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var total int64
	if err := s.db.WithContext(ctx).Model(&model.BOMOperationBackup{}).Where("bom_id = ?", bomID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var backups []model.BOMOperationBackup
	err := s.db.WithContext(ctx).Where("bom_id = ?", bomID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&backups).Error
	return backups, total, err
}

// MarkConsumed 标记备份为已消费（正常提交后调用）
func (s *BOMBackupService) MarkConsumed(ctx context.Context, operationID string) error {
	return s.db.WithContext(ctx).Model(&model.BOMOperationBackup{}).
		Where("operation_id = ? AND status = ?", operationID, model.BackupStatusActive).
		Update("status", model.BackupStatusConsumed).Error
}
