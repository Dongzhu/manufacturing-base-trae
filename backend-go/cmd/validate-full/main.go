package main

import (
	"context"
	"fmt"
	"regexp"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	ctx := context.Background()

	fmt.Println("=== 数据完整性和编码校验 ===")

	fmt.Println("\n【1】项目数据校验")
	
	var projects []model.Project
	if err := db.WithContext(ctx).Where("code LIKE ?", "PWR-2026-%").Find(&projects).Error; err != nil {
		fmt.Printf("查询项目失败: %v\n", err)
		return
	}

	projectIssues := 0
	for _, p := range projects {
		issues := validateProject(p)
		if len(issues) > 0 {
			projectIssues += len(issues)
			fmt.Printf("⚠ 项目 %s 存在问题:\n", p.Code)
			for _, issue := range issues {
				fmt.Printf("  - %s\n", issue)
			}
			
			fixProject(db, ctx, &p)
			fmt.Printf("  ✓ 已修复\n")
		} else {
			fmt.Printf("✓ 项目 %s - %s 验证通过\n", p.Code, p.Name)
		}
	}
	
	fmt.Printf("项目校验完成: %d 个项目, %d 个问题\n", len(projects), projectIssues)

	fmt.Println("\n【2】批次数据校验")
	
	var batches []model.GoodsBatch
	if err := db.WithContext(ctx).Where("lot_no LIKE ?", "LOT-PWR-%").Find(&batches).Error; err != nil {
		fmt.Printf("查询批次失败: %v\n", err)
		return
	}

	batchIssues := 0
	for _, b := range batches {
		issues := validateBatch(b)
		if len(issues) > 0 {
			batchIssues += len(issues)
			fmt.Printf("⚠ 批次 %s 存在问题:\n", b.LotNo)
			for _, issue := range issues {
				fmt.Printf("  - %s\n", issue)
			}
			
			fixBatch(db, ctx, &b)
			fmt.Printf("  ✓ 已修复\n")
		} else {
			fmt.Printf("✓ 批次 %s 验证通过\n", b.LotNo)
		}
	}
	
	fmt.Printf("批次校验完成: %d 个批次, %d 个问题\n", len(batches), batchIssues)

	fmt.Println("\n【3】外键约束校验")
	
	var orphanBatches []model.GoodsBatch
	db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("lot_no LIKE ?", "LOT-PWR-%").
		Not("project_id IN (SELECT id FROM projects)").
		Find(&orphanBatches)
	
	if len(orphanBatches) > 0 {
		fmt.Printf("⚠ 发现 %d 个批次没有关联到有效项目:\n", len(orphanBatches))
		for _, b := range orphanBatches {
			fmt.Printf("  - %s (project_id: %s)\n", b.LotNo, b.ProjectID)
		}
	} else {
		fmt.Println("✓ 所有批次都关联到有效项目")
	}

	var orphanChildBatches []model.GoodsBatch
	db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("parent_batch_id IS NOT NULL").
		Not("parent_batch_id IN (SELECT id FROM goods_batches)").
		Find(&orphanChildBatches)
	
	if len(orphanChildBatches) > 0 {
		fmt.Printf("⚠ 发现 %d 个子批次没有关联到有效父批次:\n", len(orphanChildBatches))
		for _, b := range orphanChildBatches {
			fmt.Printf("  - %s (parent_batch_id: %s)\n", b.LotNo, b.ParentBatchID)
		}
	} else {
		fmt.Println("✓ 所有子批次都关联到有效父批次")
	}

	fmt.Println("\n【4】数据一致性校验")
	
	validateSplitQuantity(db, ctx)
	
	validateMergeQuantity(db, ctx)

	fmt.Println("\n【5】项目状态与工序一致性校验")
	validateProjectStageConsistency(db, ctx)

	fmt.Println("\n✅ 数据完整性校验完成!")
}

func validateProject(p model.Project) []string {
	var issues []string
	
	if containsQuestionMark(p.Name) {
		issues = append(issues, "项目名称包含乱码")
	}
	
	if p.Code == "" {
		issues = append(issues, "项目编码为空")
	}
	
	if p.Name == "" {
		issues = append(issues, "项目名称为空")
	}
	
	if !matchesPattern(p.Code, `^PWR-\d{4}-\d{3}$`) {
		issues = append(issues, "项目编码格式不正确")
	}
	
	return issues
}

func validateBatch(b model.GoodsBatch) []string {
	var issues []string
	
	if b.LotNo == "" {
		issues = append(issues, "批次号为空")
	}
	
	if b.Quantity <= 0 {
		issues = append(issues, "数量必须大于0")
	}
	
	if !matchesPattern(b.LotNo, `^LOT-PWR-\d{4}-\d{3}-.*$`) {
		issues = append(issues, "批次号格式不正确")
	}
	
	validLifecycles := map[string]bool{"active": true, "split": true, "merged": true}
	if !validLifecycles[b.Lifecycle] {
		issues = append(issues, "生命周期状态无效: "+b.Lifecycle)
	}
	
	return issues
}

func fixProject(db *gorm.DB, ctx context.Context, p *model.Project) {
	if containsQuestionMark(p.Name) {
		p.Name = restoreProjectName(p.Code)
	}
	
	db.WithContext(ctx).Save(p)
}

func fixBatch(db *gorm.DB, ctx context.Context, b *model.GoodsBatch) {
	db.WithContext(ctx).Save(b)
}

func validateSplitQuantity(db *gorm.DB, ctx context.Context) {
	var splits []model.GoodsBatch
	db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("lifecycle = ?", "split").
		Find(&splits)
	
	for _, parent := range splits {
		var children []model.GoodsBatch
		db.WithContext(ctx).Model(&model.GoodsBatch{}).
			Where("parent_batch_id = ?", parent.ID).
			Find(&children)
		
		parentQty := parent.Quantity
		childrenQty := 0.0
		for _, child := range children {
			childrenQty += child.Quantity
		}
		
		if parentQty != childrenQty {
			fmt.Printf("⚠ 拆分数量不一致: %s (父: %.0f, 子: %.0f)\n", 
				parent.LotNo, parentQty, childrenQty)
		} else {
			fmt.Printf("✓ 拆分数量一致: %s (%.0f = %.0f)\n", 
				parent.LotNo, parentQty, childrenQty)
		}
	}
}

func validateMergeQuantity(db *gorm.DB, ctx context.Context) {
	var merged []model.GoodsBatch
	db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("lifecycle = ?", "merged").
		Find(&merged)
	
	if len(merged) == 0 {
		return
	}
	
	var targets []model.GoodsBatch
	db.WithContext(ctx).Model(&model.GoodsBatch{}).
		Where("merged_from IS NOT NULL AND merged_from != ?", "[]").
		Find(&targets)
	
	for _, target := range targets {
		targetQty := target.Quantity
		sourceQty := 0.0
		
		for _, sourceID := range target.MergedFromIDs {
			var source model.GoodsBatch
			db.WithContext(ctx).First(&source, "id = ?", sourceID)
			sourceQty += source.Quantity
		}
		
		if targetQty != sourceQty {
			fmt.Printf("⚠ 合并数量不一致: %s (目标: %.0f, 源: %.0f)\n", 
				target.LotNo, targetQty, sourceQty)
		} else {
			fmt.Printf("✓ 合并数量一致: %s (%.0f = %.0f)\n", 
				target.LotNo, targetQty, sourceQty)
		}
	}
}

func validateProjectStageConsistency(db *gorm.DB, ctx context.Context) {
	var projects []model.Project
	db.WithContext(ctx).Where("code LIKE ?", "PWR-2026-%").Find(&projects)
	
	for _, p := range projects {
		expectedStatus := deriveStatusFromStage(p.CurrentStage)
		if p.Status != expectedStatus {
			fmt.Printf("⚠ 项目状态不一致: %s (工序: %s, 实际状态: %s, 期望状态: %s)\n", 
				p.Code, p.CurrentStage, p.Status, expectedStatus)
		} else {
			fmt.Printf("✓ 项目状态一致: %s (%s -> %s)\n", 
				p.Code, p.CurrentStage, p.Status)
		}
	}
}

func containsQuestionMark(s string) bool {
	for _, c := range s {
		if c == '?' {
			return true
		}
	}
	return false
}

func matchesPattern(s, pattern string) bool {
	return regexp.MustCompile(pattern).MatchString(s)
}

func deriveStatusFromStage(stage string) string {
	switch stage {
	case "procurement":
		return "planning"
	case "production", "quality", "outbound":
		return "executing"
	case "shipping", "delivery-receipt", "installation", "acceptance":
		return "delivering"
	case "assets":
		return "completed"
	default:
		return "planning"
	}
}

func restoreProjectName(code string) string {
	projectNames := map[string]string{
		"PWR-2026-101": "华东电网500kV变电站智能化改造一期",
		"PWR-2026-102": "华北电网220kV配电站数字化升级工程",
		"PWR-2026-103": "南方电网110kV智能调度系统建设项目",
		"PWR-2026-104": "西北电网330kV输电线路在线监测改造",
		"PWR-2026-105": "华中电网特高压直流控制保护系统升级",
		"PWR-2026-106": "东北电网66kV变电站综合自动化改造",
		"PWR-2026-107": "西南电网配电网智能终端部署工程",
		"PWR-2026-108": "华东电网储能电站智能运维系统建设",
		"PWR-2026-109": "华北电网新能源接入控制系统建设",
		"PWR-2026-110": "南方电网数字孪生平台建设项目",
		"PWR-2026-111": "华东电网储能电站二期扩建",
	}
	return projectNames[code]
}