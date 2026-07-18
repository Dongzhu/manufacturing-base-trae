package bomguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// RollbackService 回滚服务
type RollbackService struct {
	mainDB *gorm.DB
	sess   *SessionService
	backup *BackupService
	audit  *AuditLogService
}

// NewRollbackService
func NewRollbackService(mainDB *gorm.DB, sess *SessionService, backup *BackupService, audit *AuditLogService) *RollbackService {
	return &RollbackService{mainDB: mainDB, sess: sess, backup: backup, audit: audit}
}

// RollbackBySessionInput
type RollbackBySessionInput struct {
	SessionID string
	ActorID   string
	IP        string
	Reason    string
}

// RollbackResult
type RollbackResult struct {
	SessionID   string           `json:"session_id"`
	Restored    map[string]int   `json:"restored_table_rows"`
	SnapshotIDs []string         `json:"snapshot_ids"`
}

// RollbackBySession
func (s *RollbackService) RollbackBySession(ctx context.Context, in RollbackBySessionInput) (*RollbackResult, error) {
	sess, err := s.sess.Get(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	snaps, err := s.backup.ListBySession(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	if len(snaps) == 0 {
		return nil, errors.New("session 无关联快照,无法回滚")
	}

	for i := range snaps {
		if !VerifySnapshotHash(&snaps[i]) {
			return nil, fmt.Errorf("快照 %s hash 校验失败,拒绝回滚", snaps[i].ID)
		}
	}

	result := &RollbackResult{SessionID: in.SessionID, Restored: map[string]int{}}
	snapIDs := make([]string, 0, len(snaps))

	err = s.mainDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range snaps {
			snap := &snaps[i]
			rows, err := unmarshalRows(snap.PayloadJSON)
			if err != nil {
				return fmt.Errorf("snapshot %s unmarshal: %w", snap.ID, err)
			}
			tbl := snap.Table
			if err := s.restoreTableTx(ctx, tx, tbl, snap.BOMID, rows); err != nil {
				return fmt.Errorf("restore %s: %w", tbl, err)
			}
			result.Restored[tbl] = len(rows)
			snapIDs = append(snapIDs, snap.ID)
		}

		return s.audit.RecordTx(ctx, tx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpRollback,
			EntityType: "bom",
			BOMID:      &sess.BOMID,
			BOMScope:   &sess.BOMScope,
			Result:     model.BOMGuardResultSuccess,
			IP:         in.IP,
			Payload: map[string]interface{}{
				"snapshots": snapIDs,
				"reason":    in.Reason,
				"restored":  result.Restored,
			},
		})
	})

	if err != nil {
		_ = s.audit.Record(ctx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpRollback,
			EntityType: "session",
			Result:     model.BOMGuardResultFail,
			ErrorMsg:   err.Error(),
		})
		return nil, err
	}

	_ = s.sess.Transition(ctx, in.SessionID, model.BOMGuardSessionRolledBack, in.ActorID, in.IP)
	_ = s.backup.MarkConsumed(ctx, snapIDs)
	result.SnapshotIDs = snapIDs
	return result, nil
}

// RollbackToSnapshotInput
type RollbackToSnapshotInput struct {
	SnapshotID string
	ActorID    string
	IP         string
	Reason     string
}

// RollbackToSnapshot
func (s *RollbackService) RollbackToSnapshot(ctx context.Context, in RollbackToSnapshotInput) (*RollbackResult, error) {
	var snap model.BOMGuardPreSnapshot
	if err := s.mainDB.WithContext(ctx).First(&snap, "id = ?", in.SnapshotID).Error; err != nil {
		return nil, err
	}
	if !VerifySnapshotHash(&snap) {
		return nil, errors.New("快照 hash 校验失败,拒绝回滚")
	}
	rows, err := unmarshalRows(snap.PayloadJSON)
	if err != nil {
		return nil, err
	}

	result := &RollbackResult{SessionID: snap.SessionID, Restored: map[string]int{}}
	snapIDs := []string{snap.ID}

	err = s.mainDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tbl := snap.Table
		if err := s.restoreTableTx(ctx, tx, tbl, snap.BOMID, rows); err != nil {
			return err
		}
		result.Restored[tbl] = len(rows)
		return s.audit.RecordTx(ctx, tx, RecordInput{
			SessionID:  &snap.SessionID,
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpRestore,
			EntityType: "bom",
			BOMID:      &snap.BOMID,
			BOMScope:   &snap.BOMScope,
			Result:     model.BOMGuardResultSuccess,
			IP:         in.IP,
			Payload: map[string]interface{}{
				"snapshot_id": snap.ID,
				"reason":      in.Reason,
			},
		})
	})
	if err != nil {
		_ = s.audit.Record(ctx, RecordInput{
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpRestore,
			EntityType: "snapshot",
			Result:     model.BOMGuardResultFail,
			ErrorMsg:   err.Error(),
		})
		return nil, err
	}
	_ = s.backup.MarkConsumed(ctx, snapIDs)
	result.SnapshotIDs = snapIDs
	return result, nil
}

func (s *RollbackService) restoreTableTx(ctx context.Context, tx *gorm.DB, table, bomID string, rows []map[string]interface{}) error {
	switch table {
	case "boms":
		if err := tx.Exec("DELETE FROM `boms` WHERE `id` = ?", bomID).Error; err != nil {
			return err
		}
	case "bom_subsystems", "bom_items":
		if err := tx.Exec(fmt.Sprintf("DELETE FROM `%s` WHERE `bom_id` = ?", table), bomID).Error; err != nil {
			return err
		}
	case "bom_item_substitutes":
		if err := tx.Exec(`
			DELETE FROM bom_item_substitutes
			WHERE bom_item_id IN (SELECT id FROM bom_items WHERE bom_id = ?)`, bomID).Error; err != nil {
			return err
		}
	case "bom_inheritances":
		if err := tx.Exec(`
			DELETE FROM bom_inheritances
			WHERE parent_bom_id = ? OR child_bom_id = ?`, bomID, bomID).Error; err != nil {
			return err
		}
	case "bom_assemblies":
		if err := tx.Exec(fmt.Sprintf("DELETE FROM `%s` WHERE `assembly_bom_id` = ?", table), bomID).Error; err != nil {
			return err
		}
	default:
		return fmt.Errorf("不支持还原表: %s", table)
	}

	if len(rows) == 0 {
		return nil
	}
	cols := mapKeysUnion(rows)
	placeholders := strings.Repeat("?,", len(cols))
	placeholders = strings.TrimRight(placeholders, ",")
	insertSQL := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", table, strings.Join(cols, ","), placeholders)

	for _, row := range rows {
		args := make([]interface{}, 0, len(cols))
		for _, c := range cols {
			args = append(args, row[c])
		}
		if err := tx.Exec(insertSQL, args...).Error; err != nil {
			return fmt.Errorf("insert row: %w", err)
		}
	}
	return nil
}

func unmarshalRows(s string) ([]map[string]interface{}, error) {
	if s == "" {
		return nil, nil
	}
	var rows []map[string]interface{}
	err := json.Unmarshal([]byte(s), &rows)
	return rows, err
}

func mapKeysUnion(rows []map[string]interface{}) []string {
	if len(rows) == 0 {
		return nil
	}
	seen := map[string]bool{}
	keys := []string{}
	for k := range rows[0] {
		seen[k] = true
		keys = append(keys, k)
	}
	for _, r := range rows[1:] {
		for k := range r {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	return keys
}
