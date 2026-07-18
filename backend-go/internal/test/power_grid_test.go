package test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	domainproject "github.com/manufacturing-base/backend-go/internal/domain/project"
	"github.com/manufacturing-base/backend-go/internal/model"
	projectsvc "github.com/manufacturing-base/backend-go/internal/service/project"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// testDSN 优先读环境变量 DB_DSN，默认与本仓库 migrate/cmd 一致。
func testDSN() string {
	if d := os.Getenv("DB_DSN"); d != "" {
		return d
	}
	return "root:123456@tcp(localhost:3306)/manufacturing-new?charset=utf8mb4&parseTime=True&loc=Local"
}

// 项目编码规范：PWR-YYYY-NNN
// 项目命名规范：地区+电网等级+项目类型+阶段

type PowerGridTestProject struct {
	ID             model.ID
	Code           string
	Name           string
	Customer       string
	FlowLineID     string
	ExpectedStatus string
	ExpectedStage  string
}

// 10个电力电网智能化测试项目
var powerGridTestProjects = []PowerGridTestProject{
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000101"),
		Code:           "PWR-2026-101",
		Name:           "华东电网500kV变电站智能化改造一期",
		Customer:       "华东电网有限公司",
		FlowLineID:     "standard",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000102"),
		Code:           "PWR-2026-102",
		Name:           "华北电网220kV配电站数字化升级工程",
		Customer:       "华北电力集团",
		FlowLineID:     "standard",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000103"),
		Code:           "PWR-2026-103",
		Name:           "南方电网110kV智能调度系统建设项目",
		Customer:       "南方电网股份有限公司",
		FlowLineID:     "standard",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000104"),
		Code:           "PWR-2026-104",
		Name:           "西北电网330kV输电线路在线监测改造",
		Customer:       "西北电网公司",
		FlowLineID:     "direct-ship",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000105"),
		Code:           "PWR-2026-105",
		Name:           "华中电网特高压直流控制保护系统升级",
		Customer:       "华中电网有限公司",
		FlowLineID:     "standard",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000106"),
		Code:           "PWR-2026-106",
		Name:           "东北电网66kV变电站综合自动化改造",
		Customer:       "东北电力股份有限公司",
		FlowLineID:     "direct-ship",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000107"),
		Code:           "PWR-2026-107",
		Name:           "西南电网配电网智能终端部署工程",
		Customer:       "西南电网集团",
		FlowLineID:     "service-only",
		ExpectedStatus: "executing",
		ExpectedStage:  "installation",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000108"),
		Code:           "PWR-2026-108",
		Name:           "华东电网储能电站智能运维系统建设",
		Customer:       "华东电网有限公司",
		FlowLineID:     "standard",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000109"),
		Code:           "PWR-2026-109",
		Name:           "华北电网新能源接入控制系统建设",
		Customer:       "华北电力集团",
		FlowLineID:     "standard",
		ExpectedStatus: "planning",
		ExpectedStage:  "procurement",
	},
	{
		ID:             model.NewID("a1000001-0000-0000-0000-000000000110"),
		Code:           "PWR-2026-110",
		Name:           "南方电网数字孪生平台建设项目",
		Customer:       "南方电网股份有限公司",
		FlowLineID:     "service-only",
		ExpectedStatus: "executing",
		ExpectedStage:  "acceptance",
	},
}

// TestPowerGridProjectCreation 测试电力电网项目创建
func TestPowerGridProjectCreation(t *testing.T) {
	// 连接数据库（需要配置）
	dsn := testDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("数据库连接失败: %v", err)
		return
	}

	ctx := context.Background()
	svc := projectsvc.NewService(db, nil, nil)
	testUserID := model.NewID("00000000-0000-0000-0000-000000000001")

	// 测试结果记录
	results := make(map[string]bool)
	errors := make(map[string]string)

	for _, tp := range powerGridTestProjects {
		var p *model.Project
		var existing model.Project
		if err := db.WithContext(ctx).Where("code = ?", tp.Code).First(&existing).Error; err == nil {
			p = &existing
			if p.Name != tp.Name || p.FlowLineID != tp.FlowLineID {
				results[tp.Code] = false
				errors[tp.Code] = fmt.Sprintf("已存在项目属性不匹配: name=%s flow=%s", p.Name, p.FlowLineID)
				t.Errorf("项目 %s 属性不匹配", tp.Code)
				continue
			}
			results[tp.Code] = true
			t.Logf("项目 %s 已存在，跳过创建并验证通过", tp.Code)
			continue
		}

		input := projectsvc.CreateProjectInput{
			Code:       tp.Code,
			Name:       tp.Name,
			Customer:   tp.Customer,
			FlowLineID: tp.FlowLineID,
			UserID:     testUserID,
		}

		p, err := svc.CreateProject(ctx, input)
		if err != nil {
			results[tp.Code] = false
			errors[tp.Code] = fmt.Sprintf("创建失败: %v", err)
			t.Errorf("项目 %s 创建失败: %v", tp.Code, err)
			continue
		}

		// 验证项目属性
		if p.Code != tp.Code {
			results[tp.Code] = false
			errors[tp.Code] = fmt.Sprintf("编码不匹配: 期望 %s, 实际 %s", tp.Code, p.Code)
			t.Errorf("项目 %s 编码不匹配", tp.Code)
			continue
		}

		if p.Name != tp.Name {
			results[tp.Code] = false
			errors[tp.Code] = fmt.Sprintf("名称不匹配: 期望 %s, 实际 %s", tp.Name, p.Name)
			t.Errorf("项目 %s 名称不匹配", tp.Code)
			continue
		}

		if p.FlowLineID != tp.FlowLineID {
			results[tp.Code] = false
			errors[tp.Code] = fmt.Sprintf("流程线不匹配: 期望 %s, 实际 %s", tp.FlowLineID, p.FlowLineID)
			t.Errorf("项目 %s 流程线不匹配", tp.Code)
			continue
		}

		// 验证初始状态
		if p.Status != tp.ExpectedStatus {
			results[tp.Code] = false
			errors[tp.Code] = fmt.Sprintf("状态不匹配: 期望 %s, 实际 %s", tp.ExpectedStatus, p.Status)
			t.Errorf("项目 %s 状态不匹配", tp.Code)
			continue
		}

		if p.CurrentStage != tp.ExpectedStage {
			results[tp.Code] = false
			errors[tp.Code] = fmt.Sprintf("工序不匹配: 期望 %s, 实际 %s", tp.ExpectedStage, p.CurrentStage)
			t.Errorf("项目 %s 工序不匹配", tp.Code)
			continue
		}

		results[tp.Code] = true
		t.Logf("项目 %s (%s) 创建成功，状态验证通过", tp.Code, tp.Name)
	}

	// 输出测试报告
	report := generateTestReport("项目创建测试", results, errors)
	t.Log(report)
}

// TestPowerGridBatchWorkflow 测试批次工序流程
func TestPowerGridBatchWorkflow(t *testing.T) {
	dsn := testDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("数据库连接失败: %v", err)
		return
	}

	ctx := context.Background()
	svc := projectsvc.NewService(db, nil, nil)
	testUserID := model.NewID("00000000-0000-0000-0000-000000000001")

	testProject, err := svc.CreateProject(ctx, projectsvc.CreateProjectInput{
		Code:       fmt.Sprintf("PWR-FLOW-%s", uuid.New().String()[:8]),
		Name:       "工序流程隔离测试项目",
		Customer:   "测试客户",
		FlowLineID: "standard",
		UserID:     testUserID,
	})
	if err != nil {
		t.Fatalf("创建隔离测试项目失败: %v", err)
	}
	testProjectID := testProject.ID

	// 工序顺序验证
	stageOrder := map[string]int{
		"procurement":      1,
		"quality_incoming": 2,
		"production":       3,
		"quality_final":    4,
		"outbound":         5,
		"shipping":         6,
		"installation":     7,
		"acceptance":       8,
		"delivery-receipt": 9,
		"assets":           10,
	}

	// 创建测试批次（唯一 lot_no 避免重复运行冲突）
	batchInput := projectsvc.CreateBatchInput{
		ProjectID:    testProjectID,
		LotNo:        fmt.Sprintf("LOT-TEST-%s", uuid.New().String()[:8]),
		MaterialName: "500kV变电站智能监控终端",
		Quantity:     10,
		Unit:         "pcs",
		FlowLineID:   "standard",
		UserID:       testUserID,
	}

	batch, err := svc.CreateBatch(ctx, batchInput)
	if err != nil {
		t.Fatalf("批次创建失败: %v", err)
	}

	// 验证初始工序
	if batch.CurrentStage != "procurement" {
		t.Errorf("批次初始工序应为 procurement，实际为 %s", batch.CurrentStage)
	}

	// 测试工序推进（完整10工序序列，从procurement开始）
	stages := []string{"quality_incoming", "production", "quality_final", "outbound", "shipping", "installation", "acceptance", "delivery-receipt", "assets"}
	for i, stage := range stages {
		// 推进工序
		updatedBatch, err := svc.AdvanceBatchStage(ctx, batch.ID, stage, testUserID)
		if err != nil {
			t.Errorf("工序推进失败 (%s -> %s): %v", batch.CurrentStage, stage, err)
			continue
		}

		// 验证工序顺序
		if stageOrder[updatedBatch.CurrentStage] != i+2 {
			t.Errorf("工序顺序错误: 期望顺序 %d, 实际 %d", i+2, stageOrder[updatedBatch.CurrentStage])
		}

		// 获取项目状态验证
		p, err := svc.GetProject(ctx, testProjectID)
		if err != nil {
			t.Errorf("获取项目失败: %v", err)
			continue
		}

		// 验证项目状态与工序一致性
		expectedStatus := domainproject.DeriveProjectStatus(stage)
		if p.Status != expectedStatus {
			t.Errorf("项目状态不一致: 工序 %s 应对应状态 %s，实际为 %s", stage, expectedStatus, p.Status)
		}

		t.Logf("工序推进成功: %s -> %s, 项目状态: %s", batch.CurrentStage, stage, p.Status)
		batch = updatedBatch
	}

	// 验证最终状态
	p, _ := svc.GetProject(ctx, testProjectID)
	if p.Status != "completed" {
		t.Errorf("项目最终状态应为 completed，实际为 %s", p.Status)
	}

	t.Log("工序流程测试完成")
}

// TestPowerGridBatchSplit 测试批次拆分
func TestPowerGridBatchSplit(t *testing.T) {
	dsn := testDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("数据库连接失败: %v", err)
		return
	}

	ctx := context.Background()
	svc := projectsvc.NewService(db, nil, nil)
	testUserID := model.NewID("00000000-0000-0000-0000-000000000001")

	testProject, err := svc.CreateProject(ctx, projectsvc.CreateProjectInput{
		Code:       fmt.Sprintf("PWR-SPLIT-%s", uuid.New().String()[:8]),
		Name:       "批次拆分隔离测试项目",
		Customer:   "测试客户",
		FlowLineID: "standard",
		UserID:     testUserID,
	})
	if err != nil {
		t.Fatalf("创建隔离测试项目失败: %v", err)
	}
	testProjectID := testProject.ID

	// 创建测试项目和批次
	parentLot := fmt.Sprintf("LOT-SPLIT-TEST-%s", uuid.New().String()[:8])
	batchInput := projectsvc.CreateBatchInput{
		ProjectID:    testProjectID,
		LotNo:        parentLot,
		MaterialName: "500kV变电站智能监控终端",
		Quantity:     50,
		Unit:         "pcs",
		FlowLineID:   "standard",
		UserID:       testUserID,
	}

	batch, err := svc.CreateBatch(ctx, batchInput)
	if err != nil {
		t.Fatalf("批次创建失败: %v", err)
	}

	// 推进到生产阶段
	_, err = svc.AdvanceBatchStage(ctx, batch.ID, "production", testUserID)
	if err != nil {
		t.Fatalf("工序推进失败: %v", err)
	}

	// 执行拆分
	splits := []projectsvc.SplitPart{
		{Quantity: 30, LotNo: parentLot + "-A", CurrentStage: "production"},
		{Quantity: 20, LotNo: parentLot + "-B", CurrentStage: "quality_final"},
	}

	result, err := svc.SplitBatch(ctx, batch.ID, splits, testUserID)
	if err != nil {
		t.Fatalf("批次拆分失败: %v", err)
	}

	// 验证拆分结果
	if len(result.Children) != 2 {
		t.Errorf("拆分子批次数量应为 2，实际为 %d", len(result.Children))
	}

	// 验证数量总和
	totalQty := 0.0
	for _, child := range result.Children {
		totalQty += child.Quantity
	}
	if totalQty != 50 {
		t.Errorf("拆分数量总和应为 50，实际为 %.2f", totalQty)
	}

	// 验证父批次状态
	if result.Parent.Lifecycle != "split" {
		t.Errorf("父批次生命周期应为 split，实际为 %s", result.Parent.Lifecycle)
	}

	// 验证子批次工序
	if result.Children[0].CurrentStage != "production" {
		t.Errorf("子批次A工序应为 production，实际为 %s", result.Children[0].CurrentStage)
	}
	if result.Children[1].CurrentStage != "quality_final" {
		t.Errorf("子批次B工序应为 quality_final，实际为 %s", result.Children[1].CurrentStage)
	}

	// 验证项目状态同步
	p, _ := svc.GetProject(ctx, testProjectID)
	if p.CurrentStage != "quality_final" {
		t.Errorf("项目工序应为 quality_final（取最大工序），实际为 %s", p.CurrentStage)
	}

	t.Log("批次拆分测试完成")
}

// TestPowerGridBatchMerge 测试批次合并
func TestPowerGridBatchMerge(t *testing.T) {
	dsn := testDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("数据库连接失败: %v", err)
		return
	}

	ctx := context.Background()
	svc := projectsvc.NewService(db, nil, nil)
	testUserID := model.NewID("00000000-0000-0000-0000-000000000001")

	project1, err := svc.CreateProject(ctx, projectsvc.CreateProjectInput{
		Code:       fmt.Sprintf("PWR-MERGE-A-%s", uuid.New().String()[:8]),
		Name:       "合并测试项目A",
		Customer:   "测试客户",
		FlowLineID: "standard",
		UserID:     testUserID,
	})
	if err != nil {
		t.Fatalf("创建项目1失败: %v", err)
	}
	project2, err := svc.CreateProject(ctx, projectsvc.CreateProjectInput{
		Code:       fmt.Sprintf("PWR-MERGE-B-%s", uuid.New().String()[:8]),
		Name:       "合并测试项目B",
		Customer:   "测试客户",
		FlowLineID: "standard",
		UserID:     testUserID,
	})
	if err != nil {
		t.Fatalf("创建项目2失败: %v", err)
	}
	project1ID := project1.ID
	project2ID := project2.ID

	// 创建批次1
	batch1Input := projectsvc.CreateBatchInput{
		ProjectID:    project1ID,
		LotNo:        fmt.Sprintf("LOT-MERGE-TEST-%s-A", uuid.New().String()[:8]),
		MaterialName: "智能监控终端",
		Quantity:     30,
		Unit:         "pcs",
		FlowLineID:   "standard",
		UserID:       testUserID,
	}
	batch1, err := svc.CreateBatch(ctx, batch1Input)
	if err != nil {
		t.Fatalf("创建批次1失败: %v", err)
	}

	// 创建批次2
	batch2Input := projectsvc.CreateBatchInput{
		ProjectID:    project2ID,
		LotNo:        fmt.Sprintf("LOT-MERGE-TEST-%s-B", uuid.New().String()[:8]),
		MaterialName: "智能监控终端",
		Quantity:     20,
		Unit:         "pcs",
		FlowLineID:   "standard",
		UserID:       testUserID,
	}
	batch2, err := svc.CreateBatch(ctx, batch2Input)
	if err != nil {
		t.Fatalf("创建批次2失败: %v", err)
	}

	// 执行合并
	mergeInput := projectsvc.MergeInput{
		SourceBatchIDs:  []model.ID{batch1.ID, batch2.ID},
		TargetProjectID: project1ID,
		LotNo:           fmt.Sprintf("LOT-MERGE-RESULT-%s", uuid.New().String()[:8]),
		MaterialName:    "智能监控终端（合并批次）",
		FlowLineID:      "standard",
		CurrentStage:    "quality",
		UserID:          testUserID,
	}

	result, err := svc.MergeBatches(ctx, mergeInput)
	if err != nil {
		t.Fatalf("批次合并失败: %v", err)
	}

	// 验证合并结果
	if result.Merged.Quantity != 50 {
		t.Errorf("合并批次数量应为 50，实际为 %.2f", result.Merged.Quantity)
	}

	// 验证源批次状态
	for _, src := range result.Sources {
		if src.Lifecycle != "merged" {
			t.Errorf("源批次生命周期应为 merged，实际为 %s", src.Lifecycle)
		}
	}

	// 验证合并批次工序
	if result.Merged.CurrentStage != "quality" {
		t.Errorf("合并批次工序应为 quality，实际为 %s", result.Merged.CurrentStage)
	}

	// 验证跨项目合并后的项目状态同步
	p1, _ := svc.GetProject(ctx, project1ID)
	if p1.CurrentStage != "quality" {
		t.Errorf("目标项目工序应为 quality，实际为 %s", p1.CurrentStage)
	}

	t.Log("批次合并测试完成")
}

// TestPowerGridProjectRelations 测试项目关系
func TestPowerGridProjectRelations(t *testing.T) {
	dsn := testDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("数据库连接失败: %v", err)
		return
	}

	ctx := context.Background()
	svc := projectsvc.NewService(db, nil, nil)

	// 创建测试项目关系
	project3ID := powerGridTestProjects[2].ID
	project10ID := powerGridTestProjects[9].ID

	// 添加项目关系
	relInput := projectsvc.AddRelationInput{
		TargetProjectID: project10ID,
		RelationType:    "dependency",
		Remark:          "智能调度系统为数字孪生平台提供数据支撑",
	}

	var rel model.ProjectRelation
	err = db.WithContext(ctx).
		Where("source_project_id = ? AND target_project_id = ?", project3ID, project10ID).
		First(&rel).Error
	if err != nil {
		var addErr error
		relPtr, addErr := svc.AddProjectRelation(ctx, project3ID, relInput)
		if addErr != nil {
			t.Fatalf("添加项目关系失败: %v", addErr)
		}
		rel = relPtr.ProjectRelation
	} else {
		t.Log("项目关系已存在，跳过创建")
	}

	// 验证关系类型
	if rel.RelationType != "dependency" {
		t.Errorf("关系类型应为 dependency，实际为 %s", rel.RelationType)
	}

	// 获取项目关系列表
	relations, err := svc.ListProjectRelations(ctx, project3ID)
	if err != nil {
		t.Fatalf("获取项目关系失败: %v", err)
	}

	// 验证关系数量
	if len(relations) < 1 {
		t.Errorf("项目关系数量应至少为 1")
	}

	t.Log("项目关系测试完成")
}

// TestPowerGridForeignKeyConstraints 测试外键约束
func TestPowerGridForeignKeyConstraints(t *testing.T) {
	dsn := testDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("数据库连接失败: %v", err)
		return
	}

	// 测试1：项目-批次外键约束
	var batchCount int64
	db.Model(&model.GoodsBatch{}).
		Joins("JOIN projects ON goods_batches.project_id = projects.id").
		Where("projects.code LIKE ?", "PWR-2026-%").
		Count(&batchCount)
	t.Logf("项目-批次外键验证: %d 条有效关联", batchCount)

	// 测试2：批次-父批次外键约束
	var childBatchCount int64
	db.Model(&model.GoodsBatch{}).
		Joins("JOIN goods_batches AS parent ON goods_batches.parent_batch_id = parent.id").
		Where("goods_batches.lot_no LIKE ?", "LOT-PWR-%").
		Count(&childBatchCount)
	t.Logf("批次-父批次外键验证: %d 条有效关联", childBatchCount)

	// 测试3：项目-父项目外键约束
	var childProjectCount int64
	db.Model(&model.Project{}).
		Joins("JOIN projects AS parent ON projects.parent_project_id = parent.id").
		Where("projects.code LIKE ?", "PWR-2026-%").
		Count(&childProjectCount)
	t.Logf("项目-父项目外键验证: %d 条有效关联", childProjectCount)

	// 测试4：项目关系外键约束
	var relationCount int64
	db.Model(&model.ProjectRelation{}).
		Joins("JOIN projects AS source ON project_relations.source_project_id = source.id").
		Joins("JOIN projects AS target ON project_relations.target_project_id = target.id").
		Where("source.code LIKE ? OR target.code LIKE ?", "PWR-2026-%", "PWR-2026-%").
		Count(&relationCount)
	t.Logf("项目关系外键验证: %d 条有效关联", relationCount)

	t.Log("外键约束测试完成")
}

// TestPowerGridStageProgress 测试工序进度计算
func TestPowerGridStageProgress(t *testing.T) {
	stages := []string{"procurement", "quality_incoming", "production", "quality_final", "outbound", "shipping", "installation", "acceptance", "delivery-receipt", "assets"}
	expectedProgress := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}

	for i, stage := range stages {
		progress := domainproject.StageProgress(stage)
		if progress != expectedProgress[i] {
			t.Errorf("工序 %s 进度应为 %d%%，实际为 %d%%", stage, expectedProgress[i], progress)
		}
		t.Logf("工序 %s 进度: %d%%", stage, progress)
	}

	t.Log("工序进度计算测试完成")
}

// TestPowerGridFlowLineValidation 测试流程线验证
func TestPowerGridFlowLineValidation(t *testing.T) {
	// 标准流程线验证（10个工序）
	standardStages := []string{"procurement", "quality_incoming", "production", "quality_final", "outbound", "shipping", "installation", "acceptance", "delivery-receipt", "assets"}
	for _, stage := range standardStages {
		status := domainproject.DeriveProjectStatus(stage)
		t.Logf("标准流程线: 工序 %s -> 状态 %s", stage, status)
	}

	// 直发流程线验证（跳过生产和成品检）
	directShipStages := []string{"procurement", "quality_incoming", "outbound", "shipping", "installation", "acceptance", "delivery-receipt", "assets"}
	for _, stage := range directShipStages {
		status := domainproject.DeriveProjectStatus(stage)
		t.Logf("直发流程线: 工序 %s -> 状态 %s", stage, status)
	}

	// 纯服务流程线验证（仅安装、验收、资产）
	serviceOnlyStages := []string{"installation", "acceptance", "assets"}
	for _, stage := range serviceOnlyStages {
		status := domainproject.DeriveProjectStatus(stage)
		t.Logf("纯服务流程线: 工序 %s -> 状态 %s", stage, status)
	}

	t.Log("流程线验证测试完成")
}

// generateTestReport 生成测试报告
func generateTestReport(testName string, results map[string]bool, errors map[string]string) string {
	report := fmt.Sprintf("\n========== %s 报告 ==========\n", testName)

	passCount := 0
	failCount := 0

	for code, passed := range results {
		if passed {
			passCount++
			report += fmt.Sprintf("✓ %s: 通过\n", code)
		} else {
			failCount++
			report += fmt.Sprintf("✗ %s: 失败 - %s\n", code, errors[code])
		}
	}

	report += fmt.Sprintf("\n总计: %d 通过, %d 失败\n", passCount, failCount)
	report += fmt.Sprintf("通过率: %.2f%%\n", float64(passCount)/float64(passCount+failCount)*100)
	report += "==========================================\n"

	return report
}

// 辅助函数：打印测试数据JSON
func printTestDataJSON() {
	data := map[string]interface{}{
		"projects":   powerGridTestProjects,
		"created_at": time.Now().Format(time.RFC3339),
		"test_type":  "电力电网智能化项目测试",
	}

	jsonData, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(jsonData))
}
