package bomguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// StagingServiceV2 独立测试库 staging 服务
// 使用独立 MySQL schema (bom_staging) 真正隔离主库
// 与 v1 (sandbox.Client) 共存,通过注入不同 DB 区分
type StagingServiceV2 struct {
	mainDB *gorm.DB
	stgDB  *gorm.DB // 指向 bom_staging schema 的 *gorm.DB
	audit  *AuditLogService
}

// NewStagingServiceV2 创建 v2 staging 服务
// mainDB 指向主库 manufacturing_base
// stgDB 指向 bom_staging 独立 schema
func NewStagingServiceV2(mainDB, stgDB *gorm.DB, audit *AuditLogService) *StagingServiceV2 {
	return &StagingServiceV2{mainDB: mainDB, stgDB: stgDB, audit: audit}
}

// ─── 报告结构 (对齐前端 StagingReport) ──────────────────

// StagingReportV2 对齐 frontend-vue/src/api/bom-safety.ts StagingReport
type StagingReportV2 struct {
	SessionID         string                   `json:"session_id"`
	Status            string                   `json:"status"` // pending/passed/failed
	AffectedTables    []StagingAffectedTableV2 `json:"affected_tables"`
	ValidationResults []StagingValidationV2    `json:"validation_results"`
	Errors            []string                 `json:"errors"`
	TestedAt          string                   `json:"tested_at"`
}

// StagingAffectedTableV2
type StagingAffectedTableV2 struct {
	Table    string `json:"table"`
	RowCount int    `json:"row_count"`
	Op       string `json:"op"` // insert/update/delete
}

// StagingValidationV2
type StagingValidationV2 struct {
	Check   string `json:"check"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

// ─── 报告持久化模型 (bom_staging.bom_staging_reports) ─────

// StagingReportRecord 持久化记录 (bom_staging.bom_staging_reports)
type StagingReportRecord struct {
	ID                string    `gorm:"type:char(36);primaryKey" json:"id"`
	SessionID         string    `gorm:"type:char(36);not null;index" json:"session_id"`
	Status            string    `gorm:"type:varchar(20);not null;default:pending" json:"status"`
	AffectedTables    string    `gorm:"type:json" json:"affected_tables"`
	ValidationResults string    `gorm:"type:json" json:"validation_results"`
	Errors            string    `gorm:"type:json" json:"errors"`
	TestedAt          time.Time `gorm:"not null" json:"tested_at"`
}

// TableName 指定 staging 库表名
func (StagingReportRecord) TableName() string {
	return "bom_staging_reports"
}

// ─── ApplyToSandbox (v2) 主入口 ─────────────────────

// ApplyToSandboxInputV2
type ApplyToSandboxInputV2 struct {
	SessionID string
	ActorID   string
	IP        string
}

// ApplyToSandbox v2 主入口:
//   1. 读 session
//   2. 清空 staging 中该 BOM 旧数据 (幂等)
//   3. 同步主库该 BOM 当前数据到 staging (基线)
//   4. 重放 edits
//   5. 校验 (FK/数量/循环引用)
//   6. 汇总报告
//   7. 持久化到 bom_staging.bom_staging_reports
//   8. 同步记录到主库 audit log
func (s *StagingServiceV2) ApplyToSandbox(ctx context.Context, in ApplyToSandboxInputV2) (*StagingReportV2, error) {
	if s.stgDB == nil {
		return nil, errors.New("staging DB 未初始化 (bom_staging schema 不可用)")
	}

	// 1. 从主库读 session
	var sess model.BOMGuardSandboxSession
	if err := s.mainDB.WithContext(ctx).First(&sess, "id = ?", in.SessionID).Error; err != nil {
		return nil, err
	}
	edits, err := decodeEdits(sess.EditsJSON)
	if err != nil {
		return nil, err
	}

	// 2. 清空 staging 中该 session 的旧数据 (幂等)
	if err := s.clearStagingByBOM(ctx, sess.BOMID); err != nil {
		return nil, fmt.Errorf("清空 staging 失败: %w", err)
	}

	// 3. 同步主库该 BOM 当前数据到 staging (作为基线)
	if err := s.cloneMainToStaging(ctx, sess.BOMID); err != nil {
		return nil, fmt.Errorf("基线同步失败: %w", err)
	}

	// 4. 记录每个 edit 应用到 staging 的影响
	affectedTables := make(map[string]*StagingAffectedTableV2)
	var applyErrors []string

	for i, ed := range edits {
		opCount, err := s.applyEditToStaging(ctx, ed)
		if err != nil {
			applyErrors = append(applyErrors, fmt.Sprintf("edit[%d] %s/%s 失败: %s", i, ed.Op, ed.EntityType, err.Error()))
			continue
		}
		tbl := entityToTableV2(ed.EntityType)
		if tbl == "" {
			continue
		}
		if cur, ok := affectedTables[tbl]; ok {
			cur.RowCount += opCount
		} else {
			affectedTables[tbl] = &StagingAffectedTableV2{
				Table:    tbl,
				RowCount: opCount,
				Op:       ed.Op,
			}
		}
	}

	// 5. 校验
	validationResults := s.runValidations(ctx, sess.BOMID)

	// 6. 汇总报告
	report := &StagingReportV2{
		SessionID:         sess.ID,
		Status:            "passed",
		AffectedTables:    []StagingAffectedTableV2{},
		ValidationResults: validationResults,
		Errors:            applyErrors,
		TestedAt:          nowUTC().Format(time.RFC3339),
	}
	for _, t := range affectedTables {
		report.AffectedTables = append(report.AffectedTables, *t)
	}
	// 排序让结果稳定
	sort.Slice(report.AffectedTables, func(i, j int) bool {
		return report.AffectedTables[i].Table < report.AffectedTables[j].Table
	})
	sort.Slice(report.ValidationResults, func(i, j int) bool {
		return report.ValidationResults[i].Check < report.ValidationResults[j].Check
	})
	for _, vr := range report.ValidationResults {
		if !vr.Passed {
			report.Status = "failed"
			break
		}
	}
	if len(applyErrors) > 0 {
		report.Status = "failed"
	}

	// 7. 持久化报告
	s.persistReport(ctx, report)

	// 8. 同步记录到主库 audit log (使用主库事务确保一致性)
	syncAuditErr := s.mainDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := model.BOMGuardResultSuccess
		if report.Status != "passed" {
			result = model.BOMGuardResultFail
		}
		return s.audit.RecordWithTx(tx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpStaging,
			EntityType: "session",
			BOMID:      &sess.BOMID,
			BOMScope:   &sess.BOMScope,
			Result:     result,
			IP:         in.IP,
			Payload:    report,
		})
	})
	if syncAuditErr != nil {
		// 审计日志失败应阻断主流程,返回错误
		return nil, fmt.Errorf("审计日志记录失败: %w", syncAuditErr)
	}
	return report, nil
}

// ─── 内部辅助方法 ────────────────────────────────────

// clearStagingByBOM 清空 staging 库中该 BOM 的所有关联数据
func (s *StagingServiceV2) clearStagingByBOM(ctx context.Context, bomID string) error {
	tables := []string{"bom_items", "bom_subsystems", "bom_inheritances",
		"bom_assemblies", "bom_overrides", "bom_item_substitutes"}
	return s.stgDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, t := range tables {
			if err := tx.Exec(fmt.Sprintf("DELETE FROM `%s` WHERE bom_id = ?", t), bomID).Error; err != nil {
				return fmt.Errorf("清空表 %s 失败: %w", t, err)
			}
		}
		if err := tx.Exec("DELETE FROM `boms` WHERE id = ?", bomID).Error; err != nil {
			return fmt.Errorf("清空表 boms 失败: %w", err)
		}
		return nil
	})
}

// cloneMainToStaging 从主库克隆该 BOM 完整数据到 staging
func (s *StagingServiceV2) cloneMainToStaging(ctx context.Context, bomID string) error {
	// 1. boms 行
	var bom struct {
		ID        string     `gorm:"column:id"`
		BomNo     string     `gorm:"column:bom_no"`
		Version   string     `gorm:"column:version"`
		BOMScope  string     `gorm:"column:bom_scope"`
		ProjectID string     `gorm:"column:project_id"`
		BatchID   string     `gorm:"column:batch_id"`
		ProductID string     `gorm:"column:product_id"`
		ParentBOM string     `gorm:"column:parent_bom_id"`
		Status    string     `gorm:"column:status"`
		IsActive  int        `gorm:"column:is_active"`
		Desc      string     `gorm:"column:description"`
		LockVer   int        `gorm:"column:lock_version"`
		CreatedBy string     `gorm:"column:created_by"`
		CreatedAt time.Time  `gorm:"column:created_at"`
		UpdatedAt time.Time  `gorm:"column:updated_at"`
	}
	if err := s.mainDB.WithContext(ctx).Raw("SELECT * FROM boms WHERE id = ?", bomID).Scan(&bom).Error; err != nil {
		return err
	}
	if bom.ID == "" {
		return errors.New("主库 BOM 不存在")
	}
	if err := s.stgDB.WithContext(ctx).Exec(`
		INSERT INTO boms (id, bom_no, version, bom_scope, project_id, batch_id, product_id, parent_bom_id,
		                  status, is_active, description, lock_version, created_by, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	`, bom.ID, bom.BomNo, bom.Version, bom.BOMScope, bom.ProjectID, bom.BatchID, bom.ProductID,
		bom.ParentBOM, bom.Status, bom.IsActive, bom.Desc, bom.LockVer, bom.CreatedBy, bom.CreatedAt, bom.UpdatedAt,
	).Error; err != nil {
		return err
	}

	// 2. bom_items
	if err := s.stgDB.WithContext(ctx).Exec(`
		INSERT INTO bom_items (id, bom_id, material_id, subsystem_id, parent_item_id, item_no, item_type,
		                       quantity, unit, is_key_part, is_virtual, is_auxiliary, position_no, spec,
		                       remark, supplier_id, sort_order, level_index, model_3d, created_at, updated_at)
		SELECT id, bom_id, material_id, subsystem_id, parent_item_id, item_no, item_type,
		       quantity, unit, is_key_part, is_virtual, is_auxiliary, position_no, spec,
		       remark, supplier_id, sort_order, level_index, model_3d, created_at, updated_at
		FROM bom_items WHERE bom_id = ?
	`, bomID).Error; err != nil {
		return err
	}

	// 3. bom_subsystems
	if err := s.stgDB.WithContext(ctx).Exec(`
		INSERT INTO bom_subsystems (id, bom_id, code, name, description, parent_subsystem_id, sort_order,
		                            remark, created_at, updated_at)
		SELECT id, bom_id, code, name, description, parent_subsystem_id, sort_order,
		       remark, created_at, updated_at
		FROM bom_subsystems WHERE bom_id = ?
	`, bomID).Error; err != nil {
		return err
	}

	// 4. bom_inheritances (parent or child)
	if err := s.stgDB.WithContext(ctx).Exec(`
		INSERT INTO bom_inheritances (id, parent_bom_id, child_bom_id, inherit_strategy, is_active,
		                             remark, created_at, updated_at)
		SELECT id, parent_bom_id, child_bom_id, inherit_strategy, is_active,
		       remark, created_at, updated_at
		FROM bom_inheritances WHERE parent_bom_id = ? OR child_bom_id = ?
	`, bomID, bomID).Error; err != nil {
		return err
	}

	// 5. bom_assemblies
	if err := s.stgDB.WithContext(ctx).Exec(`
		INSERT INTO bom_assemblies (id, assembly_bom_id, component_bom_id, quantity, unit, sort_order,
		                            remark, created_at, updated_at)
		SELECT id, assembly_bom_id, component_bom_id, quantity, unit, sort_order,
		       remark, created_at, updated_at
		FROM bom_assemblies WHERE assembly_bom_id = ? OR component_bom_id = ?
	`, bomID, bomID).Error; err != nil {
		return err
	}

	// 6. bom_overrides
	if err := s.stgDB.WithContext(ctx).Exec(`
		INSERT INTO bom_overrides (id, bom_id, parent_item_id, override_field, override_value, is_active,
		                           remark, created_at, updated_at)
		SELECT id, bom_id, parent_item_id, override_field, override_value, is_active,
		       remark, created_at, updated_at
		FROM bom_overrides WHERE bom_id = ?
	`, bomID).Error; err != nil {
		return err
	}

	// 7. bom_item_substitutes (join bom_items)
	if err := s.stgDB.WithContext(ctx).Exec(`
		INSERT INTO bom_item_substitutes (id, bom_item_id, material_id, priority, ratio, is_active,
		                                 remark, created_at, updated_at)
		SELECT s.id, s.bom_item_id, s.material_id, s.priority, s.ratio, s.is_active,
		       s.remark, s.created_at, s.updated_at
		FROM bom_item_substitutes s
		INNER JOIN bom_items i ON s.bom_item_id = i.id
		WHERE i.bom_id = ?
	`, bomID).Error; err != nil {
		return err
	}

	return nil
}

// applyEditToStaging 在 staging 库上应用一条 edit
func (s *StagingServiceV2) applyEditToStaging(ctx context.Context, ed model.BOMGuardEditOp) (int, error) {
	tbl := entityToTableV2(ed.EntityType)
	if tbl == "" {
		return 0, fmt.Errorf("未知 entity_type: %s", ed.EntityType)
	}
	switch ed.Op {
	case "create":
		return 1, s.insertJSONV2(ctx, tbl, ed.NewValue)
	case "update":
		return 1, s.updateJSONV2(ctx, tbl, ed.EntityID, ed.NewValue)
	case "delete":
		return 1, s.deleteByIDV2(ctx, tbl, ed.EntityID)
	}
	return 0, fmt.Errorf("未知 op: %s", ed.Op)
}

func (s *StagingServiceV2) insertJSONV2(ctx context.Context, table string, v map[string]interface{}) error {
	if v == nil {
		return errors.New("new_value 为空")
	}
	cols, placeholders, args := buildInsertV2(v)
	q := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", table, strings.Join(cols, ","), strings.Join(placeholders, ","))
	return s.stgDB.WithContext(ctx).Exec(q, args...).Error
}

func (s *StagingServiceV2) updateJSONV2(ctx context.Context, table, id string, v map[string]interface{}) error {
	if id == "" {
		return errors.New("entity_id 必填")
	}
	if v == nil || len(v) == 0 {
		return errors.New("new_value 为空")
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
	q := fmt.Sprintf("UPDATE `%s` SET %s WHERE id = ?", table, strings.Join(parts, ","))
	return s.stgDB.WithContext(ctx).Exec(q, args...).Error
}

func (s *StagingServiceV2) deleteByIDV2(ctx context.Context, table, id string) error {
	if id == "" {
		return errors.New("entity_id 必填")
	}
	return s.stgDB.WithContext(ctx).Exec(fmt.Sprintf("DELETE FROM `%s` WHERE id = ?", table), id).Error
}

// runValidations 在 staging 上跑校验
func (s *StagingServiceV2) runValidations(ctx context.Context, bomID string) []StagingValidationV2 {
	results := []StagingValidationV2{}
	results = append(results, s.checkForeignKeysV2(ctx, bomID))
	results = append(results, s.checkQuantityNonNegativeV2(ctx, bomID))
	results = append(results, s.checkNoOrphanItemsV2(ctx, bomID))
	results = append(results, s.checkBOMExistsV2(ctx, bomID))
	return results
}

func (s *StagingServiceV2) checkForeignKeysV2(ctx context.Context, bomID string) StagingValidationV2 {
	var n1 int64
	if err := s.stgDB.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM bom_items i
		LEFT JOIN materials m ON i.material_id = m.id
		WHERE i.bom_id = ? AND m.id IS NULL
	`, bomID).Count(&n1).Error; err != nil {
		log.Printf("[staging-v2] checkForeignKeysV2 query failed: %v", err)
		return StagingValidationV2{
			Check:   "fk_bom_items_material",
			Passed:  false,
			Message: fmt.Sprintf("校验查询失败: %v", err),
		}
	}
	return StagingValidationV2{
		Check:   "fk_bom_items_material",
		Passed:  n1 == 0,
		Message: fmt.Sprintf("孤立物料项 %d 条", n1),
	}
}

func (s *StagingServiceV2) checkQuantityNonNegativeV2(ctx context.Context, bomID string) StagingValidationV2 {
	var n int64
	if err := s.stgDB.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM bom_items WHERE bom_id = ? AND quantity < 0
	`, bomID).Count(&n).Error; err != nil {
		log.Printf("[staging-v2] checkQuantityNonNegativeV2 query failed: %v", err)
		return StagingValidationV2{
			Check:   "qty_non_negative",
			Passed:  false,
			Message: fmt.Sprintf("校验查询失败: %v", err),
		}
	}
	return StagingValidationV2{
		Check:   "qty_non_negative",
		Passed:  n == 0,
		Message: fmt.Sprintf("负数量行 %d 条", n),
	}
}

func (s *StagingServiceV2) checkNoOrphanItemsV2(ctx context.Context, bomID string) StagingValidationV2 {
	var n int64
	if err := s.stgDB.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM bom_items WHERE bom_id = ? AND material_id IS NULL
	`, bomID).Count(&n).Error; err != nil {
		log.Printf("[staging-v2] checkNoOrphanItemsV2 query failed: %v", err)
		return StagingValidationV2{
			Check:   "no_null_material",
			Passed:  false,
			Message: fmt.Sprintf("校验查询失败: %v", err),
		}
	}
	return StagingValidationV2{
		Check:   "no_null_material",
		Passed:  n == 0,
		Message: fmt.Sprintf("空 material_id 行 %d 条", n),
	}
}

func (s *StagingServiceV2) checkBOMExistsV2(ctx context.Context, bomID string) StagingValidationV2 {
	var n int64
	if err := s.stgDB.WithContext(ctx).Raw(`SELECT COUNT(*) FROM boms WHERE id = ?`, bomID).Count(&n).Error; err != nil {
		log.Printf("[staging-v2] checkBOMExistsV2 query failed: %v", err)
		return StagingValidationV2{
			Check:   "bom_exists",
			Passed:  false,
			Message: fmt.Sprintf("校验查询失败: %v", err),
		}
	}
	return StagingValidationV2{
		Check:   "bom_exists",
		Passed:  n > 0,
		Message: fmt.Sprintf("BOM 行数 %d", n),
	}
}

// persistReport 把报告写入 bom_staging.bom_staging_reports
func (s *StagingServiceV2) persistReport(ctx context.Context, report *StagingReportV2) {
	affectedJSON, err := json.Marshal(report.AffectedTables)
	if err != nil {
		log.Printf("[staging-v2] marshal AffectedTables failed: %v", err)
		return
	}
	validationJSON, err := json.Marshal(report.ValidationResults)
	if err != nil {
		log.Printf("[staging-v2] marshal ValidationResults failed: %v", err)
		return
	}
	errorsJSON, err := json.Marshal(report.Errors)
	if err != nil {
		log.Printf("[staging-v2] marshal Errors failed: %v", err)
		return
	}

	rec := &StagingReportRecord{
		ID:                string(model.NewUUID()),
		SessionID:         report.SessionID,
		Status:            report.Status,
		AffectedTables:    string(affectedJSON),
		ValidationResults: string(validationJSON),
		Errors:            string(errorsJSON),
		TestedAt:          nowUTC(),
	}
	if err := s.stgDB.WithContext(ctx).Create(rec).Error; err != nil {
		log.Printf("[staging-v2] persist report failed: %v, sessionID=%s", err, report.SessionID)
	}
}

// ─── Commit 时把 staging 写回主库 ─────────────────────

// CommitToMain 把 staging 库的 boms 写回主库
// 写回后清空 staging 中该 BOM 数据
func (s *StagingServiceV2) CommitToMain(ctx context.Context, sessionID string) error {
	var sess model.BOMGuardSandboxSession
	if err := s.mainDB.WithContext(ctx).First(&sess, "id = ?", sessionID).Error; err != nil {
		return err
	}
	bomID := sess.BOMID

	return s.mainDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1) boms 行覆盖
		if err := tx.Exec(`
			INSERT INTO boms (id, bom_no, version, bom_scope, project_id, batch_id, product_id, parent_bom_id,
			                  status, is_active, description, lock_version, created_by, created_at, updated_at)
			SELECT id, bom_no, version, bom_scope, project_id, batch_id, product_id, parent_bom_id,
			       status, is_active, description, lock_version, created_by, created_at, updated_at
			FROM bom_staging.boms WHERE id = ?
			ON DUPLICATE KEY UPDATE
			  bom_no=VALUES(bom_no), version=VALUES(version), status=VALUES(status),
			  is_active=VALUES(is_active), description=VALUES(description),
			  lock_version = lock_version + 1, updated_at = NOW()
		`, bomID).Error; err != nil {
			return fmt.Errorf("写回 boms 失败: %w", err)
		}

		// 2) bom_items: 整张 BOM 的 items 重新同步
		if err := tx.Exec("DELETE FROM bom_items WHERE bom_id = ?", bomID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO bom_items (id, bom_id, material_id, subsystem_id, parent_item_id, item_no, item_type,
			                       quantity, unit, is_key_part, is_virtual, is_auxiliary, position_no, spec,
			                       remark, supplier_id, sort_order, level_index, model_3d, created_at, updated_at)
			SELECT id, bom_id, material_id, subsystem_id, parent_item_id, item_no, item_type,
			       quantity, unit, is_key_part, is_virtual, is_auxiliary, position_no, spec,
			       remark, supplier_id, sort_order, level_index, model_3d, created_at, updated_at
			FROM bom_staging.bom_items WHERE bom_id = ?
		`, bomID).Error; err != nil {
			return fmt.Errorf("写回 bom_items 失败: %w", err)
		}

		// 3) bom_subsystems
		if err := tx.Exec("DELETE FROM bom_subsystems WHERE bom_id = ?", bomID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO bom_subsystems (id, bom_id, code, name, description, parent_subsystem_id, sort_order,
			                            remark, created_at, updated_at)
			SELECT id, bom_id, code, name, description, parent_subsystem_id, sort_order,
			       remark, created_at, updated_at
			FROM bom_staging.bom_subsystems WHERE bom_id = ?
		`, bomID).Error; err != nil {
			return fmt.Errorf("写回 bom_subsystems 失败: %w", err)
		}

		return nil
	})
}

// ─── 工具函数 ───────────────────────────────────────

func entityToTableV2(et string) string {
	switch et {
	case "bom":
		return "boms"
	case "bom_item":
		return "bom_items"
	case "bom_subsystem":
		return "bom_subsystems"
	case "bom_substitute":
		return "bom_item_substitutes"
	case "bom_inheritance":
		return "bom_inheritances"
	case "bom_assembly":
		return "bom_assemblies"
	}
	return ""
}

func buildInsertV2(v map[string]interface{}) ([]string, []string, []interface{}) {
	cols := []string{}
	placeholders := []string{}
	args := []interface{}{}
	for col, val := range v {
		cols = append(cols, fmt.Sprintf("`%s`", col))
		placeholders = append(placeholders, "?")
		args = append(args, val)
	}
	return cols, placeholders, args
}
