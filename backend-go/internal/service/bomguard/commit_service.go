package bomguard

import (
	"context"
	"errors"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// CommitService 持久化编排服务
type CommitService struct {
	mainDB   *gorm.DB
	sess     *SessionService
	backup   *BackupService
	audit    *AuditLogService
	approval *ApprovalService
}

// NewCommitService
func NewCommitService(
	mainDB *gorm.DB,
	sess *SessionService,
	backup *BackupService,
	audit *AuditLogService,
	approval *ApprovalService,
) *CommitService {
	return &CommitService{mainDB: mainDB, sess: sess, backup: backup, audit: audit, approval: approval}
}

// CommitInput
type CommitInput struct {
	SessionID   string
	RequestID   string
	CommitterID string
	IP          string
}

// CommitResult
type CommitResult struct {
	SessionID   string         `json:"session_id"`
	RequestID   string         `json:"request_id"`
	Applied     int            `json:"applied"`
	TableCounts map[string]int `json:"table_counts"`
}

// Commit
func (s *CommitService) Commit(ctx context.Context, in CommitInput) (*CommitResult, error) {
	if in.SessionID == "" || in.RequestID == "" {
		return nil, errors.New("session_id 和 request_id 必填")
	}

	req, _, err := s.approval.GetStatus(ctx, in.RequestID)
	if err != nil {
		return nil, fmt.Errorf("查询审批状态失败: %w", err)
	}
	if req.Status != model.BOMGuardApprovalApproved {
		return nil, fmt.Errorf("审批未通过(当前状态 %s),禁止 commit", req.Status)
	}
	if req.SessionID != in.SessionID {
		return nil, errors.New("request 与 session 不匹配")
	}

	sess, err := s.sess.Get(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	if sess.Status != model.BOMGuardSessionStaged {
		return nil, fmt.Errorf("session 状态必须为 staged,当前 %s", sess.Status)
	}
	edits, err := decodeEdits(sess.EditsJSON)
	if err != nil {
		return nil, err
	}

	_ = s.sess.Transition(ctx, in.SessionID, model.BOMGuardSessionCommitting, in.CommitterID, in.IP)

	result := &CommitResult{SessionID: in.SessionID, RequestID: in.RequestID, TableCounts: map[string]int{}}
	err = s.mainDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, ed := range edits {
			table := entityToTable(ed.EntityType)
			if table == "" {
				return fmt.Errorf("未知 entity_type: %s", ed.EntityType)
			}
			switch ed.Op {
			case "create":
				if err := insertJSONTx(tx, table, ed.NewValue); err != nil {
					return fmt.Errorf("insert %s: %w", table, err)
				}
			case "update":
				if err := updateJSONTx(tx, table, ed.EntityID, ed.NewValue); err != nil {
					return fmt.Errorf("update %s: %w", table, err)
				}
			case "delete":
				if err := tx.Exec(fmt.Sprintf("DELETE FROM `%s` WHERE id = ?", table), ed.EntityID).Error; err != nil {
					return fmt.Errorf("delete %s: %w", table, err)
				}
			}
			result.TableCounts[ed.EntityType]++
		}

		if err := s.audit.RecordTx(ctx, tx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.CommitterID,
			Action:     model.BOMGuardOpCommit,
			EntityType: "bom",
			BOMID:      &sess.BOMID,
			BOMScope:   &sess.BOMScope,
			Result:     model.BOMGuardResultSuccess,
			IP:         in.IP,
			Payload: map[string]interface{}{
				"request_id":   in.RequestID,
				"applied":      len(edits),
				"table_counts": result.TableCounts,
			},
		}); err != nil {
			return err
		}

		var snapshots []model.BOMGuardPreSnapshot
		_ = tx.Where("session_id = ?", in.SessionID).Find(&snapshots).Error
		if len(snapshots) > 0 {
			ids := make([]string, 0, len(snapshots))
			for _, sn := range snapshots {
				ids = append(ids, sn.ID)
			}
			if err := tx.Model(&model.BOMGuardPreSnapshot{}).
				Where("id IN ?", ids).
				Update("consumed_at", nowUTC()).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		_ = s.audit.Record(ctx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.CommitterID,
			Action:     model.BOMGuardOpCommit,
			EntityType: "session",
			Result:     model.BOMGuardResultFail,
			ErrorMsg:   err.Error(),
		})
		_ = s.sess.Transition(ctx, in.SessionID, model.BOMGuardSessionFailed, in.CommitterID, in.IP)
		return nil, err
	}

	_ = s.sess.Transition(ctx, in.SessionID, model.BOMGuardSessionCommitted, in.CommitterID, in.IP)
	result.Applied = len(edits)
	return result, nil
}

func insertJSONTx(tx *gorm.DB, table string, v map[string]interface{}) error {
	if v == nil {
		return errors.New("new_value 为空")
	}
	cols, vals := buildInsert(table, v)
	q := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", table, joinCSV(cols), joinCSV(vals))
	return tx.Exec(q).Error
}

func updateJSONTx(tx *gorm.DB, table, id string, v map[string]interface{}) error {
	if id == "" {
		return errors.New("entity_id 必填")
	}
	parts := []string{}
	args := []interface{}{}
	for col, val := range v {
		if col == "id" {
			continue
		}
		parts = append(parts, fmt.Sprintf("`%s` = ?", col))
		args = append(args, val)
	}
	if len(parts) == 0 {
		return errors.New("无可更新字段")
	}
	args = append(args, id)
	q := fmt.Sprintf("UPDATE `%s` SET %s WHERE id = ?", table, joinCSV(parts))
	return tx.Exec(q, args...).Error
}

func joinCSV(s []string) string {
	out := ""
	for i, v := range s {
		if i > 0 {
			out += ","
		}
		out += v
	}
	return out
}
