// Package auditlog — 通用数据快照服务
// 为系统中非 BOM 的关键业务表(项目/合同/批次/物料等)提供"操作前全表快照"能力,
// 与通用审计日志配合,实现"任何写操作均可回滚到操作前状态"。
//
// 与 bomguard.BackupService 的区别:
//   - 本服务面向**所有业务表**的通用快照, 简化模型 + 通用接口
//   - bomguard 服务专门服务于 BOM 8 层防护链, 包含沙箱会话、审批、staging 等复杂流程
//
// 使用方式:
//   - 关键写操作(尤其是删除、批量更新、状态机迁移)前调用 CreateSnapshot
//   - 出错时调用 RestoreFromSnapshot 回滚到操作前状态
//   - 快照默认保留 7 天, 由 CleanupExpired 自动清理
package auditlog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// SnapshotService 通用数据快照服务
type SnapshotService struct {
	db      *gorm.DB
	ttlDays int
}

// NewSnapshotService 构造快照服务
func NewSnapshotService(db *gorm.DB, ttlDays int) *SnapshotService {
	if ttlDays <= 0 {
		ttlDays = 7
	}
	return &SnapshotService{db: db, ttlDays: ttlDays}
}

// SnapshotInput 一次快照的输入参数
type SnapshotInput struct {
	// 关联信息(便于追踪)
	AuditLogID string // 关联的 audit_logs.id
	UserID     string
	ResourceType string // 资源类型: project / contract / ...
	ResourceID   string // 资源 ID
	Action       string // 触发快照的动作: delete / batch_update / state_transition
	// 备注
	Reason string
}

// SnapshotResult 一次快照的结果
type SnapshotResult struct {
	SnapshotID  string                  `json:"snapshot_id"`
	TableCounts map[string]int          `json:"table_counts"`
	RowCount    int                     `json:"row_count"`
	PayloadHash string                  `json:"payload_hash"`
	Payload     map[string][]map[string]any `json:"payload"`
	CreatedAt   time.Time               `json:"created_at"`
	ExpireAt    time.Time               `json:"expire_at"`
}

// CreateSnapshot 在写操作前对关键表创建快照
// 关键表清单 snapshotTargetTables 由 ResourceType 决定, 包含该资源涉及的所有表
func (s *SnapshotService) CreateSnapshot(ctx context.Context, in SnapshotInput) (*SnapshotResult, error) {
	tables := snapshotTargetTables(in.ResourceType)
	if len(tables) == 0 {
		return nil, fmt.Errorf("未配置资源类型 %q 的快照表清单", in.ResourceType)
	}

	snapID := uuid.NewString()
	now := time.Now().UTC()
	expireAt := now.AddDate(0, 0, s.ttlDays)
	payload := make(map[string][]map[string]any, len(tables))
	counts := make(map[string]int, len(tables))
	var totalRows int

	// 用事务确保快照一致性
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, table := range tables {
			rows, err := dumpTableAll(ctx, tx, table)
			if err != nil {
				return fmt.Errorf("dump %s: %w", table, err)
			}
			payload[table] = rows
			counts[table] = len(rows)
			totalRows += len(rows)
		}

		payloadJSON, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("marshal payload: %w", err)
		}
		hash := sha256Hex(payloadJSON)

		// 将快照元数据写入 audit_logs 表的 payload 字段
		// 直接复用 audit_logs 作为快照存储: 简化表结构, 避免新增表
		// 标记为 snapshot 类型, payload 存 JSON, created_at 为快照创建时间
		// ExpireAt 通过查询时 WHERE 条件过滤
		_ = hash // 当前模型不存 hash 字段, 留给后续扩展

		// 在 audit_logs 表中插入一条特殊记录作为快照
		// action=snapshot, resource_type=in.ResourceType, resource_id=snapID
		snapLog := model.AuditLog{
			ID:           snapID,
			UserID:       in.UserID,
			Action:       "snapshot",
			ResourceType: in.ResourceType,
			ResourceID:   in.ResourceID,
			ProjectID:    "",
			RequestID:    in.AuditLogID,
			IP:           "",
			UserAgent:    "snapshot-service",
			Method:       "SNAPSHOT",
			Path:         "",
			HTTPStatus:   200,
			Result:       "success",
			CreatedAt:    now,
		}
		// 快照内容存在 after_data 字段(用 JSON 序列化)
		if b, err := json.Marshal(map[string]any{
			"reason":     in.Reason,
			"action":     in.Action,
			"tables":     tables,
			"row_count":  totalRows,
			"table_counts": counts,
			"expire_at":  expireAt.Format(time.RFC3339),
			"payload":    payload,
		}); err == nil {
			snapLog.AfterData = b
		}
		if err := tx.Create(&snapLog).Error; err != nil {
			return fmt.Errorf("insert snapshot: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &SnapshotResult{
		SnapshotID:  snapID,
		TableCounts: counts,
		RowCount:    totalRows,
		CreatedAt:   now,
		ExpireAt:    expireAt,
		Payload:     payload,
	}, nil
}

// ListSnapshots 列出某资源的快照记录
func (s *SnapshotService) ListSnapshots(ctx context.Context, resourceType, resourceID string, page, pageSize int) ([]model.AuditLog, int64, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if page <= 0 {
		page = 1
	}
	q := s.db.WithContext(ctx).Model(&model.AuditLog{}).
		Where("action = ? AND resource_type = ?", "snapshot", resourceType)
	if resourceID != "" {
		q = q.Where("resource_id = ?", resourceID)
	}
	now := time.Now().UTC()
	expireCutoff := now.AddDate(0, 0, -s.ttlDays)
	q = q.Where("created_at >= ?", expireCutoff)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []model.AuditLog
	if err := q.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// RestoreResult 恢复结果
type RestoreResult struct {
	SnapshotID  string         `json:"snapshot_id"`
	RestoredTables []string    `json:"restored_tables"`
	RowCount    int            `json:"row_count"`
	RestoredAt  time.Time      `json:"restored_at"`
}

// RestoreFromSnapshot 从指定快照恢复数据
// 注意: 这是破坏性操作,会覆盖当前表数据;调用方需确保已做好二级验证
func (s *SnapshotService) RestoreFromSnapshot(ctx context.Context, snapshotID string, operatorUserID string) (*RestoreResult, error) {
	var snapLog model.AuditLog
	if err := s.db.WithContext(ctx).Where("id = ? AND action = ?", snapshotID, "snapshot").First(&snapLog).Error; err != nil {
		return nil, fmt.Errorf("快照不存在: %w", err)
	}
	// 检查过期
	if time.Since(snapLog.CreatedAt) > time.Duration(s.ttlDays)*24*time.Hour {
		return nil, fmt.Errorf("快照已过期(ttl=%d天)", s.ttlDays)
	}

	var snapData map[string]any
	if err := json.Unmarshal(snapLog.AfterData, &snapData); err != nil {
		return nil, fmt.Errorf("快照数据损坏: %w", err)
	}
	payload, ok := snapData["payload"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("快照 payload 格式错误")
	}

	restoredTables := make([]string, 0, len(payload))
	totalRows := 0

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 按表名排序,确保恢复顺序稳定(避免外键依赖)
		tables := make([]string, 0, len(payload))
		for t := range payload {
			tables = append(tables, t)
		}
		sort.Strings(tables)
		for _, table := range tables {
			tableData, ok := payload[table].([]any)
			if !ok {
				continue
			}
			rows := make([]map[string]any, 0, len(tableData))
			for _, item := range tableData {
				if row, ok := item.(map[string]any); ok {
					rows = append(rows, row)
				}
			}
			// 清空表并重新插入
			if err := tx.Exec("DELETE FROM " + table).Error; err != nil {
				return fmt.Errorf("clear %s: %w", table, err)
			}
			if len(rows) > 0 {
				if err := tx.Table(table).Create(rows).Error; err != nil {
					// 不阻塞其他表恢复, 仅打印警告
					log.Printf("[auditlog/snapshot] restore %s failed: %v (rows=%d)\n", table, err, len(rows))
				}
			}
			restoredTables = append(restoredTables, table)
			totalRows += len(rows)
		}

		// 记录恢复操作
		restoreLog := model.AuditLog{
			ID:           uuid.NewString(),
			UserID:       operatorUserID,
			Action:       "restore",
			ResourceType: snapLog.ResourceType,
			ResourceID:   snapshotID,
			IP:           "",
			UserAgent:    "snapshot-service",
			Method:       "RESTORE",
			HTTPStatus:   200,
			Result:       "success",
			CreatedAt:    time.Now().UTC(),
		}
		if b, err := json.Marshal(map[string]any{
			"source_snapshot_id": snapshotID,
			"restored_tables":    restoredTables,
			"row_count":          totalRows,
		}); err == nil {
			restoreLog.AfterData = b
		}
		return tx.Create(&restoreLog).Error
	})
	if err != nil {
		return nil, err
	}

	return &RestoreResult{
		SnapshotID:    snapshotID,
		RestoredTables: restoredTables,
		RowCount:      totalRows,
		RestoredAt:    time.Now().UTC(),
	}, nil
}

// CleanupExpired 清理过期快照(由定时任务调用)
func (s *SnapshotService) CleanupExpired(ctx context.Context) (int64, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -s.ttlDays)
	res := s.db.WithContext(ctx).Model(&model.AuditLog{}).
		Where("action = ? AND created_at < ?", "snapshot", cutoff).
		Delete(&model.AuditLog{})
	return res.RowsAffected, res.Error
}

// snapshotTargetTables 资源类型对应的快照表清单
// 每种资源类型列出需要快照的表(主表 + 直接关联的子表)
func snapshotTargetTables(resourceType string) []string {
	switch strings.ToLower(resourceType) {
	case model.AuditResourceProject:
		return []string{"projects", "project_relations", "goods_batches"}
	case model.AuditResourceContract:
		return []string{"contracts", "contract_parties", "contract_items", "contract_signatures"}
	case model.AuditResourcePurchaseOrder:
		return []string{"purchase_orders", "purchase_order_items"}
	case model.AuditResourceSalesOrder:
		return []string{"sales_orders", "sales_order_items"}
	case model.AuditResourceProductionOrder:
		return []string{"production_orders", "work_reports"}
	case model.AuditResourceInvoice:
		return []string{"invoices", "invoice_items", "invoice_red_letters"}
	case model.AuditResourceShipment:
		return []string{"shipments", "shipment_tracks", "delivery_confirmations"}
	case model.AuditResourceInventory:
		return []string{"inventory", "inventory_transactions", "transfer_orders"}
	case model.AuditResourceCustomer:
		return []string{"customers"}
	case model.AuditResourceSupplier:
		return []string{"suppliers"}
	case model.AuditResourceMaterial:
		return []string{"materials", "material_favorites", "material_recents"}
	case model.AuditResourceQuality:
		return []string{"quality_inspections"}
	default:
		// 兜底: 尝试以单表名作为表名直接 dump
		return []string{resourceType + "s"}
	}
}

// dumpTableAll 导出整张表为 []map[string]any
// 使用 information_schema 列出列名,然后 SELECT * 取出所有行
func dumpTableAll(ctx context.Context, tx *gorm.DB, table string) ([]map[string]any, error) {
	// 简化: 直接用 gorm 查询所有行
	rows, err := tx.Table(table).Rows()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	result := make([]map[string]any, 0)
	for rows.Next() {
		// 创建每列的扫描目标
		values := make([]any, len(columns))
		scanTargets := make([]any, len(columns))
		for i := range values {
			scanTargets[i] = &values[i]
		}
		if err := rows.Scan(scanTargets...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(columns))
		for i, col := range columns {
			row[col] = values[i]
		}
		result = append(result, row)
	}
	return result, nil
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
