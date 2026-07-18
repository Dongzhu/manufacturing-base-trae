package production

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

var (
	ErrSandboxNotFound      = errors.New("沙箱会话不存在")
	ErrSandboxNotActive     = errors.New("沙箱会话已结束，无法操作")
	ErrSandboxLockConflict  = errors.New("BOM 已被其他人修改，请刷新后重试")
	ErrSandboxItemNotFound  = errors.New("沙箱物料项不存在")
)

// BOMSandboxService 沙箱编辑服务
// 编辑期间所有读写走沙箱镜像表，与主数据完全隔离
type BOMSandboxService struct {
	db       *gorm.DB
	backup   *BOMBackupService
	password *BOMScopePasswordService
}

func NewBOMSandboxService(db *gorm.DB, backup *BOMBackupService, password *BOMScopePasswordService) *BOMSandboxService {
	return &BOMSandboxService{db: db, backup: backup, password: password}
}

// SandboxData 沙箱完整数据（返回给前端）
type SandboxData struct {
	Session  model.BOMSandboxSession `json:"session"`
	BOM      model.BOM               `json:"bom"`
	Items    []model.BOMItem         `json:"items"`
}

// CreateSession 创建沙箱会话并克隆主库数据
func (s *BOMSandboxService) CreateSession(ctx context.Context, bomID, scope, userID string) (*model.BOMSandboxSession, error) {
	var bom model.BOM
	err := s.db.WithContext(ctx).Where("id = ?", bomID).First(&bom).Error
	if err != nil {
		return nil, fmt.Errorf("BOM 不存在: %w", err)
	}

	sessionID := uuid.NewString()
	now := time.Now()
	session := model.BOMSandboxSession{
		ID:                sessionID,
		BOMID:             bomID,
		Scope:             scope,
		UserID:            userID,
		Status:            model.SandboxStatusActive,
		SourceBOMVersion:  bom.Version,
		SourceLockVersion: bom.LockVersion,
		CreatedAt:         now,
		ExpiresAt:         now.Add(2 * time.Hour),
	}

	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(&session).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := s.cloneToSandbox(tx, sessionID, bomID); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("克隆数据到沙箱失败: %w", err)
	}

	return &session, tx.Commit().Error
}

// cloneToSandbox 克隆主库数据到沙箱镜像表（raw SQL: INSERT INTO ... SELECT t.*, session_id, NULL, 'upsert'）
func (s *BOMSandboxService) cloneToSandbox(tx *gorm.DB, sessionID, bomID string) error {
	tables := []string{
		"bom_sandbox_boms",
		"bom_sandbox_bom_items",
		"bom_sandbox_bom_subsystems",
		"bom_sandbox_bom_inheritances",
		"bom_sandbox_bom_assemblies",
		"bom_sandbox_bom_overrides",
		"bom_sandbox_bom_item_substitutes",
	}
	queries := map[string]string{
		"bom_sandbox_boms":                `INSERT INTO bom_sandbox_boms SELECT t.*, ?, NULL, 'upsert' FROM boms t WHERE t.id = ?`,
		"bom_sandbox_bom_items":           `INSERT INTO bom_sandbox_bom_items SELECT t.*, ?, NULL, 'upsert' FROM bom_items t WHERE t.bom_id = ?`,
		"bom_sandbox_bom_subsystems":      `INSERT INTO bom_sandbox_bom_subsystems SELECT t.*, ?, NULL, 'upsert' FROM bom_subsystems t WHERE t.bom_id = ?`,
		"bom_sandbox_bom_inheritances":    `INSERT INTO bom_sandbox_bom_inheritances SELECT t.*, ?, NULL, 'upsert' FROM bom_inheritances t WHERE t.parent_bom_id = ? OR t.child_bom_id = ?`,
		"bom_sandbox_bom_assemblies":      `INSERT INTO bom_sandbox_bom_assemblies SELECT t.*, ?, NULL, 'upsert' FROM bom_assemblies t WHERE t.assembly_bom_id = ? OR t.component_bom_id = ?`,
		"bom_sandbox_bom_overrides":       `INSERT INTO bom_sandbox_bom_overrides SELECT t.*, ?, NULL, 'upsert' FROM bom_overrides t WHERE t.child_bom_id = ?`,
		"bom_sandbox_bom_item_substitutes": `INSERT INTO bom_sandbox_bom_item_substitutes SELECT t.*, ?, NULL, 'upsert' FROM bom_item_substitutes t WHERE t.bom_item_id IN (SELECT id FROM bom_items WHERE bom_id = ?)`,
	}

	for _, table := range tables {
		query := queries[table]
		var err error
		if table == "bom_sandbox_bom_inheritances" || table == "bom_sandbox_bom_assemblies" {
			err = tx.Exec(query, sessionID, bomID, bomID).Error
		} else {
			err = tx.Exec(query, sessionID, bomID).Error
		}
		if err != nil {
			return fmt.Errorf("克隆表 %s 失败: %w", table, err)
		}
	}
	return nil
}

// GetSandboxData 读取沙箱完整数据
func (s *BOMSandboxService) GetSandboxData(ctx context.Context, sessionID string) (*SandboxData, error) {
	session, err := s.getSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	var bom model.BOM
	if err := s.db.WithContext(ctx).Table("bom_sandbox_boms").
		Where("id = ? AND session_id = ?", session.BOMID, sessionID).First(&bom).Error; err != nil {
		return nil, fmt.Errorf("读取沙箱 BOM 失败: %w", err)
	}

	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Table("bom_sandbox_bom_items").
		Where("bom_id = ? AND session_id = ? AND operation != 'delete'", session.BOMID, sessionID).
		Order("sort_order ASC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("读取沙箱物料项失败: %w", err)
	}

	return &SandboxData{Session: *session, BOM: bom, Items: items}, nil
}

// UpdateSandboxItem 更新沙箱物料项
func (s *BOMSandboxService) UpdateSandboxItem(ctx context.Context, sessionID, itemID string, patch map[string]interface{}) error {
	if err := s.checkActive(ctx, sessionID); err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Table("bom_sandbox_bom_items").
		Where("id = ? AND session_id = ? AND operation != 'delete'", itemID, sessionID).
		Updates(patch)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrSandboxItemNotFound
	}
	return nil
}

// DeleteSandboxItem 标记沙箱物料项为删除（软删）
func (s *BOMSandboxService) DeleteSandboxItem(ctx context.Context, sessionID, itemID string) error {
	if err := s.checkActive(ctx, sessionID); err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Table("bom_sandbox_bom_items").
		Where("id = ? AND session_id = ?", itemID, sessionID).
		Update("operation", "delete")
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrSandboxItemNotFound
	}
	return nil
}

// CommitSession 提交沙箱到主库
// 流程：①校验作用域密码 ②乐观锁校验 ③操作前备份 ④promote 沙箱→主库 ⑤写审计 ⑥标记 committed
func (s *BOMSandboxService) CommitSession(ctx context.Context, sessionID, userID, scopePassword string) error {
	session, err := s.getSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Status != model.SandboxStatusActive {
		return ErrSandboxNotActive
	}

	if err := s.password.VerifyScopePassword(ctx, session.Scope, session.BOMID, scopePassword); err != nil {
		if errors.Is(err, ErrScopePasswordNotSet) {
			// 兼容：未设置作用域密码时跳过（向后兼容）
		} else {
			return err
		}
	}

	// 乐观锁校验
	var currentBOM model.BOM
	if err := s.db.WithContext(ctx).Where("id = ?", session.BOMID).First(&currentBOM).Error; err != nil {
		return fmt.Errorf("查询主库 BOM 失败: %w", err)
	}
	if currentBOM.LockVersion != session.SourceLockVersion {
		return ErrSandboxLockConflict
	}

	operationID := uuid.NewString()
	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := s.promoteToMain(tx, sessionID, session.BOMID, operationID, userID, session.Scope); err != nil {
		tx.Rollback()
		return fmt.Errorf("提交到主库失败: %w", err)
	}

	now := time.Now()
	if err := tx.Model(&model.BOMSandboxSession{}).Where("id = ?", sessionID).
		Updates(map[string]interface{}{
			"status":              model.SandboxStatusCommitted,
			"committed_at":        now,
			"committed_by":        userID,
			"commit_operation_id": operationID,
		}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 递增主库 lock_version
	if err := tx.Model(&model.BOM{}).Where("id = ?", session.BOMID).
		UpdateColumn("lock_version", gorm.Expr("lock_version + 1")).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// promoteToMain 将沙箱数据提升到主库
func (s *BOMSandboxService) promoteToMain(tx *gorm.DB, sessionID, bomID, operationID, userID, scope string) error {
	// 1. 查询沙箱 item 操作类型
	type itemOp struct {
		ID          string  `gorm:"column:id"`
		SourceRowID *string `gorm:"column:source_row_id"`
		Operation   string  `gorm:"column:operation"`
	}
	var ops []itemOp
	if err := tx.Table("bom_sandbox_bom_items").
		Select("id, source_row_id, operation").
		Where("session_id = ?", sessionID).
		Find(&ops).Error; err != nil {
		return err
	}

	// 2. 对每个 item 执行 promote
	for _, op := range ops {
		switch op.Operation {
		case "delete":
			if op.SourceRowID != nil {
				// 操作前备份
				if err := s.backup.CreateBackupFromRow(context.Background(), operationID, bomID, scope, "delete_item", "bom_items", *op.SourceRowID, "delete", userID); err != nil {
					return err
				}
				if err := tx.Where("id = ?", *op.SourceRowID).Delete(&model.BOMItem{}).Error; err != nil {
					return err
				}
			}
		case "upsert":
			var item model.BOMItem
			if err := tx.Table("bom_sandbox_bom_items").
				Where("id = ? AND session_id = ?", op.ID, sessionID).
				First(&item).Error; err != nil {
				return err
			}
			if op.SourceRowID != nil {
				// 操作前备份（更新前快照）
				if err := s.backup.CreateBackupFromRow(context.Background(), operationID, bomID, scope, "edit_item", "bom_items", *op.SourceRowID, "update", userID); err != nil {
					return err
				}
				item.ID = model.ID(*op.SourceRowID)
				if err := tx.Save(&item).Error; err != nil {
					return err
				}
			} else {
				// 新增项
				if err := s.backup.CreateBackup(context.Background(), BackupInput{
					OperationID: operationID, BOMID: bomID, Scope: scope,
					OpType: "edit_item", Table: "bom_items", RowID: string(item.ID), Action: "insert",
				}, userID); err != nil {
					return err
				}
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
	}

	// 3. 更新 BOM 头（从沙箱读取最新值）
	var sandboxBOM model.BOM
	if err := tx.Table("bom_sandbox_boms").
		Where("id = ? AND session_id = ?", bomID, sessionID).
		First(&sandboxBOM).Error; err != nil {
		return err
	}
	if err := tx.Model(&model.BOM{}).Where("id = ?", bomID).
		Updates(map[string]interface{}{
			"version":        sandboxBOM.Version,
			"status":         sandboxBOM.Status,
			"material_cost":  sandboxBOM.MaterialCost,
			"labor_cost":     sandboxBOM.LaborCost,
			"overhead_cost":  sandboxBOM.OverheadCost,
			"total_cost":     sandboxBOM.TotalCost,
			"remark":         sandboxBOM.Remark,
			"updated_at":     time.Now(),
		}).Error; err != nil {
		return err
	}

	return nil
}

// DiscardSession 丢弃沙箱会话
func (s *BOMSandboxService) DiscardSession(ctx context.Context, sessionID string) error {
	session, err := s.getSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Status != model.SandboxStatusActive {
		return ErrSandboxNotActive
	}
	now := time.Now()
	return s.db.WithContext(ctx).Model(&model.BOMSandboxSession{}).Where("id = ?", sessionID).
		Updates(map[string]interface{}{
			"status":        model.SandboxStatusDiscarded,
			"discarded_at":  now,
		}).Error
}

// ExpireSessions 清理过期沙箱会话（定时任务调用）
func (s *BOMSandboxService) ExpireSessions(ctx context.Context) error {
	now := time.Now()
	return s.db.WithContext(ctx).Model(&model.BOMSandboxSession{}).
		Where("status = ? AND expires_at < ?", model.SandboxStatusActive, now).
		Update("status", model.SandboxStatusExpired).Error
}

// getSession 查询沙箱会话
func (s *BOMSandboxService) getSession(ctx context.Context, sessionID string) (*model.BOMSandboxSession, error) {
	var session model.BOMSandboxSession
	err := s.db.WithContext(ctx).Where("id = ?", sessionID).First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSandboxNotFound
	}
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// checkActive 检查会话是否活跃
func (s *BOMSandboxService) checkActive(ctx context.Context, sessionID string) error {
	session, err := s.getSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Status != model.SandboxStatusActive {
		return ErrSandboxNotActive
	}
	if time.Now().After(session.ExpiresAt) {
		return ErrSandboxNotActive
	}
	return nil
}
