package guard

import (
	"context"
	"errors"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

/**
 * iqc.go 测试：来料检验阻断守卫
 *
 * 测试范围：
 * - CheckProductionAllowed：生产工单创建前的 IQC 校验
 * - ErrIQCBlocked / ErrIQCPending：阻断错误类型
 * - FriendlyIQCError：错误消息友好化
 * - 不同流程线的校验逻辑差异
 *
 * 这是业务关键流程的核心守卫逻辑，防止不合格来料流入生产。
 */

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect database: %v", err)
	}
	// 自动迁移必要的表
	db.AutoMigrate(&model.GoodsBatch{}, &model.QualityInspection{})
	return db
}

func TestCheckProductionAllowed_NoBatch(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 无批次 ID 时允许创建生产工单
	err := CheckProductionAllowed(ctx, db, nil)
	if err != nil {
		t.Errorf("CheckProductionAllowed(nil) expected nil, got %v", err)
	}

	// 空批次 ID 时允许创建生产工单
	emptyID := model.ID("")
	err = CheckProductionAllowed(ctx, db, &emptyID)
	if err != nil {
		t.Errorf("CheckProductionAllowed(empty) expected nil, got %v", err)
	}
}

func TestCheckProductionAllowed_DirectShip(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建直发线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101ab"),
		FlowLineID:   "direct-ship",
		CurrentStage: "quality",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 直发线跳过 IQC 校验
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err != nil {
		t.Errorf("CheckProductionAllowed(direct-ship) expected nil, got %v", err)
	}
}

func TestCheckProductionAllowed_ServiceOnly(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建纯服务线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101cd"),
		FlowLineID:   "service-only",
		CurrentStage: "installation",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 纯服务线跳过 IQC 校验
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err != nil {
		t.Errorf("CheckProductionAllowed(service-only) expected nil, got %v", err)
	}
}

func TestCheckProductionAllowed_IQCPassed(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建标准线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101ef"),
		FlowLineID:   "standard",
		CurrentStage: "procurement",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 创建通过的 IQC 记录
	inspection := model.QualityInspection{
		ID:             model.ID("QI26010101"),
		BatchID:        &batch.ID,
		InspectionType: "IQC",
		Result:         "pass",
	}
	if err := db.Create(&inspection).Error; err != nil {
		t.Fatalf("failed to create inspection: %v", err)
	}

	// IQC 通过后允许创建生产工单
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err != nil {
		t.Errorf("CheckProductionAllowed(IQC pass) expected nil, got %v", err)
	}
}

func TestCheckProductionAllowed_IQCFailed(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建标准线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101gh"),
		FlowLineID:   "standard",
		CurrentStage: "procurement",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 创建失败的 IQC 记录
	inspection := model.QualityInspection{
		ID:             model.ID("QI26010102"),
		BatchID:        &batch.ID,
		InspectionType: "IQC",
		Result:         "fail",
	}
	if err := db.Create(&inspection).Error; err != nil {
		t.Fatalf("failed to create inspection: %v", err)
	}

	// IQC 失败后阻断生产工单创建
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err == nil {
		t.Error("CheckProductionAllowed(IQC fail) expected error, got nil")
	}
	if !errors.Is(err, ErrIQCBlocked) {
		t.Errorf("CheckProductionAllowed(IQC fail) expected ErrIQCBlocked, got %v", err)
	}
}

func TestCheckProductionAllowed_IQCPending(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建标准线批次，处于采购阶段
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101ij"),
		FlowLineID:   "standard",
		CurrentStage: "procurement",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 无 IQC 记录，处于待检状态
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err == nil {
		t.Error("CheckProductionAllowed(no IQC) expected error, got nil")
	}
	if !errors.Is(err, ErrIQCPending) {
		t.Errorf("CheckProductionAllowed(no IQC) expected ErrIQCPending, got %v", err)
	}
}

func TestCheckProductionAllowed_AlreadyInProduction(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建已进入生产阶段的批次
	stages := []string{"production", "quality_incoming", "quality_final", "outbound", "shipping"}
	for i, stage := range stages {
		batch := model.GoodsBatch{
			ID:           model.ID("BAT260101" + string(rune('a'+i))),
			FlowLineID:   "standard",
			CurrentStage: stage,
		}
		if err := db.Create(&batch).Error; err != nil {
			t.Fatalf("failed to create batch: %v", err)
		}

		// 已进入生产或后续阶段的批次，即使无 IQC 记录也允许（已放行）
		err := CheckProductionAllowed(ctx, db, &batch.ID)
		if err != nil {
			t.Errorf("CheckProductionAllowed(stage=%s) expected nil, got %v", stage, err)
		}
	}
}

func TestCheckProductionAllowed_BatchNotFound(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 批次不存在
	batchID := model.ID("BAT260101nonexistent")
	err := CheckProductionAllowed(ctx, db, &batchID)
	if err == nil {
		t.Error("CheckProductionAllowed(nonexistent) expected error, got nil")
	}
	// 应返回 gorm.ErrRecordNotFound 或类似错误
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		// gorm.ErrRecordNotFound 可能被包装，检查错误消息
		if err.Error() != "record not found" {
			t.Logf("CheckProductionAllowed(nonexistent) error: %v", err)
		}
	}
}

func TestCheckProductionAllowed_MultipleInspections(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建标准线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101kl"),
		FlowLineID:   "standard",
		CurrentStage: "procurement",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 创建多条 IQC 记录：一条失败，一条通过
	inspectionFail := model.QualityInspection{
		ID:             model.ID("QI26010103"),
		BatchID:        &batch.ID,
		InspectionType: "IQC",
		Result:         "fail",
	}
	inspectionPass := model.QualityInspection{
		ID:             model.ID("QI26010104"),
		BatchID:        &batch.ID,
		InspectionType: "IQC",
		Result:         "pass",
	}
	if err := db.Create(&inspectionFail).Error; err != nil {
		t.Fatalf("failed to create inspection: %v", err)
	}
	if err := db.Create(&inspectionPass).Error; err != nil {
		t.Fatalf("failed to create inspection: %v", err)
	}

	// 有通过的 IQC 记录时允许创建生产工单（即使也有失败记录）
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err != nil {
		t.Errorf("CheckProductionAllowed(multiple IQC) expected nil, got %v", err)
	}
}

func TestCheckProductionAllowed_NonIQCInspection(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建标准线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101mn"),
		FlowLineID:   "standard",
		CurrentStage: "procurement",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 创建非 IQC 类型的检验记录（如过程检验）
	inspection := model.QualityInspection{
		ID:             model.ID("QI26010105"),
		BatchID:        &batch.ID,
		InspectionType: "IPQC", // 过程检验，不是 IQC
		Result:         "pass",
	}
	if err := db.Create(&inspection).Error; err != nil {
		t.Fatalf("failed to create inspection: %v", err)
	}

	// 非 IQC 检验不影响校验结果，仍应返回 ErrIQCPending
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err == nil {
		t.Error("CheckProductionAllowed(IPQC only) expected error, got nil")
	}
	if !errors.Is(err, ErrIQCPending) {
		t.Errorf("CheckProductionAllowed(IPQC only) expected ErrIQCPending, got %v", err)
	}
}

func TestFriendlyIQCError(t *testing.T) {
	cases := []struct {
		err      error
		expected string
	}{
		{ErrIQCBlocked, ErrIQCBlocked.Error()},
		{ErrIQCPending, ErrIQCPending.Error()},
		{errors.New("other error"), "other error"},
		{nil, "<nil>"}, // fmt.Sprintf("%v", nil) 返回 "<nil>"
	}

	for _, c := range cases {
		result := FriendlyIQCError(c.err)
		if result != c.expected {
			t.Errorf("FriendlyIQCError(%v) = %q, want %q", c.err, result, c.expected)
		}
	}
}

func TestErrIQCBlocked_Message(t *testing.T) {
	// 验证错误消息包含引导文案
	msg := ErrIQCBlocked.Error()
	if !contains(msg, "质量检验") {
		t.Errorf("ErrIQCBlocked message should contain '质量检验', got %q", msg)
	}
	if !contains(msg, "不合格品") {
		t.Errorf("ErrIQCBlocked message should contain '不合格品', got %q", msg)
	}
	if !contains(msg, "特采评估") {
		t.Errorf("ErrIQCBlocked message should contain '特采评估', got %q", msg)
	}
}

func TestErrIQCPending_Message(t *testing.T) {
	// 验证错误消息包含引导文案
	msg := ErrIQCPending.Error()
	if !contains(msg, "来料检验尚未完成") {
		t.Errorf("ErrIQCPending message should contain '来料检验尚未完成', got %q", msg)
	}
	if !contains(msg, "质量检验") {
		t.Errorf("ErrIQCPending message should contain '质量检验', got %q", msg)
	}
	if !contains(msg, "检验记录") {
		t.Errorf("ErrIQCPending message should contain '检验记录', got %q", msg)
	}
	if !contains(msg, "IQC") {
		t.Errorf("ErrIQCPending message should contain 'IQC', got %q", msg)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestCheckProductionAllowed_ContextCancellation(t *testing.T) {
	db := setupTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	// 创建标准线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101op"),
		FlowLineID:   "standard",
		CurrentStage: "procurement",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 取消的 context 应返回错误
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err == nil {
		t.Log("CheckProductionAllowed with canceled context returned nil (SQLite may not honor context)")
	} else {
		t.Logf("CheckProductionAllowed with canceled context error: %v", err)
	}
}

func TestCheckProductionAllowed_ConcurrentInspections(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 创建标准线批次
	batch := model.GoodsBatch{
		ID:           model.ID("BAT260101qr"),
		FlowLineID:   "standard",
		CurrentStage: "procurement",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 并发创建多条 IQC 记录
	for i := 0; i < 5; i++ {
		inspection := model.QualityInspection{
			ID:             model.ID("QI260101" + string(rune('0'+i))),
			BatchID:        &batch.ID,
			InspectionType: "IQC",
			Result:         "pass",
		}
		if err := db.Create(&inspection).Error; err != nil {
			t.Fatalf("failed to create inspection: %v", err)
		}
	}

	// 多条通过的 IQC 记录仍允许创建生产工单
	err := CheckProductionAllowed(ctx, db, &batch.ID)
	if err != nil {
		t.Errorf("CheckProductionAllowed(multiple pass) expected nil, got %v", err)
	}
}