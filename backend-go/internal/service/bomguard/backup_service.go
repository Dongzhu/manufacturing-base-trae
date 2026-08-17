package bomguard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// BackupService 备份服务
type BackupService struct {
	db      *gorm.DB
	audit   *AuditLogService
	ttlDays int
}

// NewBackupService
func NewBackupService(db *gorm.DB, audit *AuditLogService, cfg Config) *BackupService {
	return &BackupService{db: db, audit: audit, ttlDays: cfg.PreSnapshotTTLDays}
}

var bomBackupTables = []string{
	"boms",
	"bom_items",
	"bom_subsystems",
	"bom_item_substitutes",
	"bom_item_processes",
	"bom_versions",
	"bom_inheritances",
	"bom_assemblies",
	"bom_overrides",
	"bom_routes",
	"bom_route_operations",
	"bom_operation_materials",
	"bom_changes",
	"bom_change_items",
	"bom_installation_points",
	"bom_point_devices",
	"bom_where_used",
	"bom_cost_breakdown",
	"bom_item_models",
}

// CreateBackupInput
type CreateBackupInput struct {
	SessionID string
	BOMID     string
	BOMScope  string
	ActorID   string
	IP        string
}

// CreateBackupResult
type CreateBackupResult struct {
	SessionID     string               `json:"session_id"`
	SnapshotIDs   map[string]string    `json:"snapshot_ids"`
	TableRowCount map[string]int       `json:"table_row_count"`
	PayloadHashes map[string]string    `json:"payload_hashes"`
	CreatedAt     time.Time            `json:"created_at"`
}

// CreateBackup
func (s *BackupService) CreateBackup(ctx context.Context, in CreateBackupInput) (*CreateBackupResult, error) {
	result := &CreateBackupResult{
		SessionID:     in.SessionID,
		SnapshotIDs:   make(map[string]string),
		TableRowCount: make(map[string]int),
		PayloadHashes: make(map[string]string),
		CreatedAt:     nowUTC(),
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, table := range bomBackupTables {
			rows, err := s.dumpTableJSON(tx, table, in.BOMID, in.BOMScope)
			if err != nil {
				return fmt.Errorf("dump %s: %w", table, err)
			}
			payload, _ := json.Marshal(rows)
			hash := sha256Hex(payload)

			snapID := string(model.NewUUID())
			snap := model.BOMGuardPreSnapshot{
				ID:          snapID,
				SessionID:   in.SessionID,
				BOMID:       in.BOMID,
				BOMScope:    in.BOMScope,
				Table:       table,
				RowCount:    len(rows),
				PayloadJSON: string(payload),
				PayloadHash: hash,
				CreatedBy:   in.ActorID,
				CreatedAt:   result.CreatedAt,
				ExpireAt:    result.CreatedAt.AddDate(0, 0, s.ttlDays),
			}
			if err := tx.Create(&snap).Error; err != nil {
				return fmt.Errorf("insert snapshot %s: %w", table, err)
			}

			result.SnapshotIDs[table] = string(snapID)
			result.TableRowCount[table] = len(rows)
			result.PayloadHashes[table] = hash
		}

		return s.audit.RecordTx(ctx, tx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpBackup,
			EntityType: "bom",
			BOMID:      &in.BOMID,
			BOMScope:   &in.BOMScope,
			Result:     model.BOMGuardResultSuccess,
			Payload: map[string]interface{}{
				"snapshots": result.SnapshotIDs,
				"row_count": result.TableRowCount,
			},
			IP: in.IP,
		})
	})

	if err != nil {
		_ = s.audit.Record(ctx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpBackup,
			EntityType: "bom",
			BOMID:      &in.BOMID,
			BOMScope:   &in.BOMScope,
			Result:     model.BOMGuardResultFail,
			ErrorMsg:   err.Error(),
		})
		return nil, err
	}
	return result, nil
}

func (s *BackupService) dumpTableJSON(tx *gorm.DB, table, bomID, scope string) ([]map[string]interface{}, error) {
	var rows []map[string]interface{}

	if table == "bom_item_substitutes" {
		err := tx.Raw(`
			SELECT s.* FROM bom_item_substitutes s
			INNER JOIN bom_items i ON s.bom_item_id = i.id
			WHERE i.bom_id = ?`, bomID).Scan(&rows).Error
		return rows, err
	}
	if table == "bom_inheritances" {
		err := tx.Raw(`
			SELECT * FROM bom_inheritances
			WHERE parent_bom_id = ? OR child_bom_id = ?`, bomID, bomID).Scan(&rows).Error
		return rows, err
	}

	var column string
	switch table {
	case "boms":
		column = "id"
	case "bom_subsystems":
		column = "bom_id"
	case "bom_items":
		column = "bom_id"
	case "bom_assemblies":
		column = "assembly_bom_id"
	default:
		column = "bom_id"
	}
	q := fmt.Sprintf("SELECT * FROM `%s` WHERE `%s` = ?", table, column)
	if err := tx.Raw(q, bomID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// CleanupExpired
func (s *BackupService) CleanupExpired(ctx context.Context) (int64, error) {
	res := s.db.WithContext(ctx).
		Where("expire_at < ? AND consumed_at IS NULL", nowUTC()).
		Delete(&model.BOMGuardPreSnapshot{})
	return res.RowsAffected, res.Error
}

// MarkConsumed
func (s *BackupService) MarkConsumed(ctx context.Context, snapshotIDs []string) error {
	if len(snapshotIDs) == 0 {
		return nil
	}
	now := nowUTC()
	return s.db.WithContext(ctx).
		Model(&model.BOMGuardPreSnapshot{}).
		Where("id IN ?", snapshotIDs).
		Update("consumed_at", now).Error
}

// ListBySession
func (s *BackupService) ListBySession(ctx context.Context, sessionID string) ([]model.BOMGuardPreSnapshot, error) {
	var snaps []model.BOMGuardPreSnapshot
	err := s.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at ASC").
		Find(&snaps).Error
	return snaps, err
}

// ListByBOM
func (s *BackupService) ListByBOM(ctx context.Context, bomID string, limit int) ([]model.BOMGuardPreSnapshot, error) {
	if limit <= 0 {
		limit = 50
	}
	var snaps []model.BOMGuardPreSnapshot
	err := s.db.WithContext(ctx).
		Where("bom_id = ?", bomID).
		Order("created_at DESC").
		Limit(limit).
		Find(&snaps).Error
	return snaps, err
}

// VerifySnapshotHash
func VerifySnapshotHash(snap *model.BOMGuardPreSnapshot) bool {
	h := sha256Hex([]byte(snap.PayloadJSON))
	return h == snap.PayloadHash
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
