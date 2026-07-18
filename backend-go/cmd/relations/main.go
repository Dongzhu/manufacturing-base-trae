package main

import (
	"context"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func mustID(s string) model.ID {
	return model.NewID(s)
}

func idPtr(s string) *model.ID {
	id := model.NewID(s)
	return &id
}

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	ctx := context.Background()

	fmt.Println("=== 创建详细的项目-工序关系测试数据 ===")

	var projects []model.Project
	if err := db.WithContext(ctx).Where("code LIKE ?", "PWR-2026-%").Find(&projects).Error; err != nil {
		fmt.Printf("查询项目失败: %v\n", err)
		return
	}

	fmt.Printf("找到 %d 个电力电网项目\n\n", len(projects))

	var multiBatches []model.GoodsBatch

	project1 := getProjectByCode(projects, "PWR-2026-101")
	if project1 != nil {
		batchesForProject1 := []model.GoodsBatch{
			{
				ID: mustID("b1000001-0000-0000-0000-000000000201"), LotNo: "LOT-PWR-2026-101-002",
				ProjectID: project1.ID, Quantity: 20, Unit: "pcs", FlowLineID: project1.FlowLineID,
				Lifecycle: "active", CurrentStage: "production",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000301"), Remark: "主设备批次",
			},
			{
				ID: mustID("b1000001-0000-0000-0000-000000000202"), LotNo: "LOT-PWR-2026-101-003",
				ProjectID: project1.ID, Quantity: 50, Unit: "pcs", FlowLineID: project1.FlowLineID,
				Lifecycle: "active", CurrentStage: "quality",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000302"), Remark: "配套设备批次",
			},
			{
				ID: mustID("b1000001-0000-0000-0000-000000000203"), LotNo: "LOT-PWR-2026-101-004",
				ProjectID: project1.ID, Quantity: 1000, Unit: "m", FlowLineID: project1.FlowLineID,
				Lifecycle: "active", CurrentStage: "procurement",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000303"), Remark: "材料批次",
			},
		}
		multiBatches = append(multiBatches, batchesForProject1...)
		fmt.Printf("✓ 项目 %s 创建了 %d 个批次\n", project1.Code, len(batchesForProject1))
	}

	project2 := getProjectByCode(projects, "PWR-2026-102")
	if project2 != nil {
		parentBatch := model.GoodsBatch{
			ID: mustID("b1000001-0000-0000-0000-000000000204"), LotNo: "LOT-PWR-2026-102-SPLIT-001",
			ProjectID: project2.ID, Quantity: 100, Unit: "pcs", FlowLineID: project2.FlowLineID,
			Lifecycle: "split", CurrentStage: "production",
			CorrelationID: mustID("c1000001-0000-0000-0000-000000000304"), Remark: "已拆分配电柜批次",
		}
		childBatches := []model.GoodsBatch{
			{
				ID: mustID("b1000001-0000-0000-0000-000000000205"), LotNo: "LOT-PWR-2026-102-SPLIT-001-A",
				ProjectID: project2.ID, Quantity: 40, Unit: "pcs", FlowLineID: project2.FlowLineID,
				Lifecycle: "active", CurrentStage: "production",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000305"), ParentBatchID: idPtr(parentBatch.ID.String()),
				Remark: "拆分批次-A区",
			},
			{
				ID: mustID("b1000001-0000-0000-0000-000000000206"), LotNo: "LOT-PWR-2026-102-SPLIT-001-B",
				ProjectID: project2.ID, Quantity: 35, Unit: "pcs", FlowLineID: project2.FlowLineID,
				Lifecycle: "active", CurrentStage: "quality",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000306"), ParentBatchID: idPtr(parentBatch.ID.String()),
				Remark: "拆分批次-B区",
			},
			{
				ID: mustID("b1000001-0000-0000-0000-000000000207"), LotNo: "LOT-PWR-2026-102-SPLIT-001-C",
				ProjectID: project2.ID, Quantity: 25, Unit: "pcs", FlowLineID: project2.FlowLineID,
				Lifecycle: "active", CurrentStage: "outbound",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000307"), ParentBatchID: idPtr(parentBatch.ID.String()),
				Remark: "拆分批次-C区",
			},
		}
		multiBatches = append(multiBatches, parentBatch)
		multiBatches = append(multiBatches, childBatches...)
		fmt.Printf("✓ 项目 %s 创建拆分批次: 1个父批次拆分为%d个子批次\n", project2.Code, len(childBatches))
	}

	project3 := getProjectByCode(projects, "PWR-2026-103")
	if project3 != nil {
		sourceBatches := []model.GoodsBatch{
			{
				ID: mustID("b1000001-0000-0000-0000-000000000208"), LotNo: "LOT-PWR-2026-103-MERGE-SRC1",
				ProjectID: project3.ID, Quantity: 5, Unit: "set", FlowLineID: project3.FlowLineID,
				Lifecycle: "merged", CurrentStage: "quality",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000308"), Remark: "合并源批次1",
			},
			{
				ID: mustID("b1000001-0000-0000-0000-000000000209"), LotNo: "LOT-PWR-2026-103-MERGE-SRC2",
				ProjectID: project3.ID, Quantity: 3, Unit: "set", FlowLineID: project3.FlowLineID,
				Lifecycle: "merged", CurrentStage: "quality",
				CorrelationID: mustID("c1000001-0000-0000-0000-000000000309"), Remark: "合并源批次2",
			},
		}
		mergedBatch := model.GoodsBatch{
			ID: mustID("b1000001-0000-0000-0000-000000000210"), LotNo: "LOT-PWR-2026-103-MERGE-001",
			ProjectID: project3.ID, Quantity: 8, Unit: "set", FlowLineID: project3.FlowLineID,
			Lifecycle: "active", CurrentStage: "acceptance",
			CorrelationID: mustID("c1000001-0000-0000-0000-000000000310"),
			MergedFromIDs: []string{"b1000001-0000-0000-0000-000000000208", "b1000001-0000-0000-0000-000000000209"},
			Remark: "合并批次(5+3=8)",
		}
		multiBatches = append(multiBatches, sourceBatches...)
		multiBatches = append(multiBatches, mergedBatch)
		fmt.Printf("✓ 项目 %s 创建合并批次\n", project3.Code)
	}

	project4 := getProjectByCode(projects, "PWR-2026-103")
	project10 := getProjectByCode(projects, "PWR-2026-110")
	if project4 != nil && project10 != nil {
		multiBatches = append(multiBatches, model.GoodsBatch{
			ID: mustID("b1000001-0000-0000-0000-000000000211"), LotNo: "LOT-PWR-2026-SHARED-001",
			ProjectID: project4.ID, Quantity: 2, Unit: "set", FlowLineID: "standard",
			Lifecycle: "active", CurrentStage: "installation",
			CorrelationID: mustID("c1000001-0000-0000-0000-000000000311"),
			Remark: "智能调度与数字孪生平台共享设备",
		})
		fmt.Printf("✓ 创建跨项目共享批次: %s 和 %s\n", project4.Code, project10.Code)
	}

	if len(multiBatches) > 0 {
		for i := range multiBatches {
			if err := multiBatches[i].BeforeSave(nil); err != nil {
				fmt.Printf("批次序列化失败: %v\n", err)
				return
			}
		}
		if err := db.WithContext(ctx).Create(&multiBatches).Error; err != nil {
			fmt.Printf("创建批次失败: %v\n", err)
		} else {
			fmt.Printf("\n✓ 成功创建 %d 个批次\n", len(multiBatches))
		}
	}

	var lineageEvents []model.BatchLineageEvent
	targetSplit := mustID("b1000001-0000-0000-0000-000000000205")
	lineageEvents = append(lineageEvents, model.BatchLineageEvent{
		ID: mustID("e0000001-0000-0000-0000-000000000001"), BatchID: mustID("b1000001-0000-0000-0000-000000000204"),
		EventType: "split", Stage: "production",
		SourceIDs: []string{"b1000001-0000-0000-0000-000000000204"}, TargetBatchID: &targetSplit,
		Remark: "220kV控制柜拆分为A/B/C三个区域批次", CreatedAt: time.Now(),
	})
	targetMerge := mustID("b1000001-0000-0000-0000-000000000210")
	lineageEvents = append(lineageEvents, model.BatchLineageEvent{
		ID: mustID("e0000001-0000-0000-0000-000000000002"), BatchID: mustID("b1000001-0000-0000-0000-000000000208"),
		EventType: "merge", Stage: "quality",
		SourceIDs: []string{"b1000001-0000-0000-0000-000000000208", "b1000001-0000-0000-0000-000000000209"},
		TargetBatchID: &targetMerge,
		Remark: "调度服务器A/B型号合并为服务器集群", CreatedAt: time.Now(),
	})
	for i := range lineageEvents {
		if err := lineageEvents[i].BeforeSave(nil); err != nil {
			fmt.Printf("血缘事件序列化失败: %v\n", err)
			return
		}
	}
	if len(lineageEvents) > 0 {
		if err := db.WithContext(ctx).Create(&lineageEvents).Error; err != nil {
			fmt.Printf("创建血缘事件失败: %v\n", err)
		} else {
			fmt.Printf("✓ 成功创建 %d 个血缘事件\n", len(lineageEvents))
		}
	}

	fmt.Println("\n✅ 项目-工序关系测试数据创建完成!")
}

func getProjectByCode(projects []model.Project, code string) *model.Project {
	for i := range projects {
		if projects[i].Code == code {
			return &projects[i]
		}
	}
	return nil
}
