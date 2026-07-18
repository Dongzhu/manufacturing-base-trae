package bomguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/sandbox"
	"gorm.io/gorm"
)

// StagingService 测试库验证服务
type StagingService struct {
	mainDB  *gorm.DB
	sandCli *sandbox.Client
	sandDB  *gorm.DB // 测试用:直接传沙箱 DB,优先于 sandCli
	audit   *AuditLogService
}

// NewStagingService
func NewStagingService(mainDB *gorm.DB, sandCli *sandbox.Client, audit *AuditLogService) *StagingService {
	return &StagingService{mainDB: mainDB, sandCli: sandCli, audit: audit}
}

// NewStagingServiceWithDB 测试用:直接传沙箱 *gorm.DB(无需 sandbox.Client)
func NewStagingServiceWithDB(mainDB, sandDB *gorm.DB, audit *AuditLogService) *StagingService {
	return &StagingService{mainDB: mainDB, sandDB: sandDB, audit: audit}
}

// sandDBFor 返回当前可用的沙箱 *gorm.DB(测试用 sandDB 优先)
func (s *StagingService) sandDBFor() *gorm.DB {
	if s.sandDB != nil {
		return s.sandDB
	}
	if s.sandCli != nil {
		return s.sandCli.DB()
	}
	return nil
}

// StagingReport
type StagingReport struct {
	SessionID   string        `json:"session_id"`
	BOMID       string        `json:"bom_id"`
	Applied     int           `json:"applied_edits"`
	Checks      []CheckResult `json:"checks"`
	Passed      bool          `json:"passed"`
	DiffPreview string        `json:"diff_preview,omitempty"`
	Error       string        `json:"error,omitempty"`
}

// CheckResult
type CheckResult struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

// ApplyToSandboxInput
type ApplyToSandboxInput struct {
	SessionID string
	ActorID   string
	IP        string
}

// ApplyToSandbox
func (s *StagingService) ApplyToSandbox(ctx context.Context, in ApplyToSandboxInput) (*StagingReport, error) {
	if s.sandCli != nil {
		if err := s.sandCli.Ping(); err != nil {
			return nil, fmt.Errorf("沙箱库不可用: %w", err)
		}
	}
	sand := s.sandDBFor()
	if sand == nil {
		return nil, fmt.Errorf("沙箱 DB 未配置")
	}

	var sess model.BOMGuardSandboxSession
	if err := s.mainDB.WithContext(ctx).First(&sess, "id = ?", in.SessionID).Error; err != nil {
		return nil, err
	}
	edits, err := decodeEdits(sess.EditsJSON)
	if err != nil {
		return nil, err
	}
	report := &StagingReport{SessionID: sess.ID, BOMID: sess.BOMID, Applied: len(edits)}

	for _, ed := range edits {
		if err := s.applyEditToSandbox(ctx, sand, ed); err != nil {
			report.Checks = append(report.Checks, CheckResult{
				Name:    "edit_" + ed.Op + "_" + ed.EntityType,
				Passed:  false,
				Message: err.Error(),
			})
		}
	}

	report.Checks = append(report.Checks, s.checkForeignKeys(ctx, sand, sess.BOMID)...)
	report.Checks = append(report.Checks, s.checkQuantityNonNegative(ctx, sand, sess.BOMID)...)
	report.Checks = append(report.Checks, s.checkNoOrphanItems(ctx, sand, sess.BOMID)...)

	report.Passed = true
	for _, c := range report.Checks {
		if !c.Passed {
			report.Passed = false
			break
		}
	}

	report.DiffPreview = s.diffPreview(ctx, sess.BOMID)

	result := model.BOMGuardResultSuccess
	if !report.Passed {
		result = model.BOMGuardResultFail
	}
	_ = s.audit.Record(ctx, RecordInput{
		SessionID:  &in.SessionID,
		ActorID:    in.ActorID,
		Action:     model.BOMGuardOpStagingVerify,
		EntityType: "session",
		BOMID:      &sess.BOMID,
		BOMScope:   &sess.BOMScope,
		Result:     result,
		IP:         in.IP,
		Payload:    report,
	})
	return report, nil
}

func (s *StagingService) applyEditToSandbox(ctx context.Context, sand *gorm.DB, ed model.BOMGuardEditOp) error {
	table := entityToTable(ed.EntityType)
	if table == "" {
		return fmt.Errorf("未知 entity_type: %s", ed.EntityType)
	}
	switch ed.Op {
	case "create":
		return s.insertJSON(ctx, sand, table, ed.NewValue)
	case "update":
		return s.updateJSON(ctx, sand, table, ed.EntityID, ed.NewValue)
	case "delete":
		return s.deleteByID(ctx, sand, table, ed.EntityID)
	}
	return fmt.Errorf("未知 op: %s", ed.Op)
}

func (s *StagingService) insertJSON(ctx context.Context, db *gorm.DB, table string, v map[string]interface{}) error {
	if v == nil {
		return errors.New("new_value 为空")
	}
	cols, vals := buildInsert(table, v)
	q := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", table, strings.Join(cols, ","), strings.Join(vals, ","))
	return db.Exec(q).Error
}

func (s *StagingService) updateJSON(ctx context.Context, db *gorm.DB, table, id string, v map[string]interface{}) error {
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
	return db.Exec(q, args...).Error
}

func (s *StagingService) deleteByID(ctx context.Context, db *gorm.DB, table, id string) error {
	if id == "" {
		return errors.New("entity_id 必填")
	}
	return db.Exec(fmt.Sprintf("DELETE FROM `%s` WHERE id = ?", table), id).Error
}

func (s *StagingService) checkForeignKeys(ctx context.Context, sand *gorm.DB, bomID string) []CheckResult {
	results := []CheckResult{}
	var n1 int64
	sand.Raw(`SELECT COUNT(*) FROM bom_items i LEFT JOIN materials m ON i.material_id = m.id WHERE i.bom_id = ? AND m.id IS NULL`, bomID).Count(&n1)
	results = append(results, CheckResult{
		Name:    "fk_bom_items_material",
		Passed:  n1 == 0,
		Message: fmt.Sprintf("孤立物料项 %d 条", n1),
	})
	var n2 int64
	sand.Raw(`SELECT COUNT(*) FROM bom_items i LEFT JOIN boms b ON i.bom_id = b.id WHERE i.bom_id = ? AND b.id IS NULL`, bomID).Count(&n2)
	results = append(results, CheckResult{
		Name:    "fk_bom_items_bom",
		Passed:  n2 == 0,
		Message: fmt.Sprintf("指向不存在 BOM 的物料项 %d 条", n2),
	})
	return results
}

func (s *StagingService) checkQuantityNonNegative(ctx context.Context, sand *gorm.DB, bomID string) []CheckResult {
	var n int64
	sand.Raw(`SELECT COUNT(*) FROM bom_items WHERE bom_id = ? AND quantity < 0`, bomID).Count(&n)
	return []CheckResult{{
		Name:    "qty_non_negative",
		Passed:  n == 0,
		Message: fmt.Sprintf("负数量行 %d 条", n),
	}}
}

func (s *StagingService) checkNoOrphanItems(ctx context.Context, sand *gorm.DB, bomID string) []CheckResult {
	var refCount int64
	sand.Raw(`
		SELECT COUNT(*) FROM bom_items i
		INNER JOIN boms b ON i.material_id = b.id
		WHERE i.bom_id = ? AND b.id <> ?`, bomID, bomID).Count(&refCount)
	return []CheckResult{{
		Name:    "no_circular_ref",
		Passed:  refCount == 0,
		Message: fmt.Sprintf("自引用/循环引用 %d 条", refCount),
	}}
}

func (s *StagingService) diffPreview(ctx context.Context, bomID string) string {
	type row map[string]interface{}
	var mainRow, sandRow row

	mainQ := s.mainDB.Raw(`SELECT * FROM boms WHERE id = ?`, bomID).Scan(&mainRow)
	sandDB := s.sandDBFor()
	if sandDB == nil {
		return ""
	}
	sandQ := sandDB.Raw(`SELECT * FROM boms WHERE id = ?`, bomID).Scan(&sandRow)
	if mainQ.Error != nil || sandQ.Error != nil {
		return ""
	}
	diff := map[string]interface{}{}
	for k, v := range mainRow {
		if fmt.Sprintf("%v", v) != fmt.Sprintf("%v", sandRow[k]) {
			diff[k] = map[string]interface{}{"old": v, "new": sandRow[k]}
		}
	}
	if len(diff) == 0 {
		return "无字段差异"
	}
	b, _ := json.Marshal(diff)
	return string(b)
}

func entityToTable(et string) string {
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

func buildInsert(table string, v map[string]interface{}) ([]string, []string) {
	cols := []string{}
	vals := []string{}
	for col, val := range v {
		cols = append(cols, fmt.Sprintf("`%s`", col))
		vals = append(vals, fmt.Sprintf("'%v'", val))
	}
	return cols, vals
}
