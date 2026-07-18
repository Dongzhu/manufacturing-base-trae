package main

import (
	"context"
	"fmt"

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

	var projects []model.Project
	if err := db.WithContext(ctx).Where("code LIKE ?", "PWR-2026-%").Find(&projects).Error; err != nil {
		fmt.Printf("查询项目失败: %v\n", err)
		return
	}

	fmt.Printf("找到 %d 个电力电网项目\n", len(projects))

	stages := []string{"procurement", "production", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"}

	var batches []model.GoodsBatch
	for i, p := range projects {
		stageIndex := i % len(stages)
		batches = append(batches, model.GoodsBatch{
			ID:            mustID(fmt.Sprintf("b1000001-0000-0000-0000-%012d", 101+i)),
			LotNo:         fmt.Sprintf("LOT-PWR-2026-%03d-001", 101+i),
			ProjectID:     p.ID,
			Quantity:      float64(10 + i*5),
			Unit:          "pcs",
			FlowLineID:    p.FlowLineID,
			Lifecycle:     "active",
			CurrentStage:  stages[stageIndex],
			CorrelationID: mustID(fmt.Sprintf("c1000001-0000-0000-0000-%012d", 201+i)),
		})
	}

	if err := db.WithContext(ctx).Create(&batches).Error; err != nil {
		fmt.Printf("创建批次失败: %v\n", err)
		return
	}

	fmt.Println("\n批次创建成功!")
	for _, b := range batches {
		fmt.Printf("✓ %s - %s - %d pcs\n", b.LotNo, b.CurrentStage, int(b.Quantity))
	}

	for _, b := range batches {
		var p model.Project
		if err := db.WithContext(ctx).First(&p, "id = ?", b.ProjectID).Error; err != nil {
			continue
		}
		newStatus := p.Status
		switch b.CurrentStage {
		case "procurement":
			newStatus = "planning"
		case "production", "quality", "outbound":
			newStatus = "executing"
		case "shipping", "delivery-receipt", "installation", "acceptance":
			newStatus = "delivering"
		case "assets":
			newStatus = "completed"
		}
		if p.CurrentStage == "" || b.CurrentStage != p.CurrentStage {
			_ = db.WithContext(ctx).Model(&p).Updates(map[string]interface{}{
				"status":        newStatus,
				"current_stage": b.CurrentStage,
			}).Error
		}
	}

	fmt.Println("\n项目状态已同步更新!")

	relations := []model.ProjectRelation{
		{
			ID:              mustID("10000001-0000-0000-0000-000000000001"),
			SourceProjectID: mustID("a1000001-0000-0000-0000-000000000103"),
			TargetProjectID: mustID("a1000001-0000-0000-0000-000000000110"),
			RelationType:    "dependency",
			Remark:          "智能调度系统为数字孪生平台提供数据支撑",
		},
		{
			ID:              mustID("10000001-0000-0000-0000-000000000002"),
			SourceProjectID: mustID("a1000001-0000-0000-0000-000000000105"),
			TargetProjectID: mustID("a1000001-0000-0000-0000-000000000109"),
			RelationType:    "related",
			Remark:          "特高压系统与新能源接入系统协同运行",
		},
	}

	if err := db.WithContext(ctx).Create(&relations).Error; err != nil {
		fmt.Printf("创建项目关系失败: %v\n", err)
		return
	}

	fmt.Println("\n项目关系创建成功!")

	targetID := mustID("b1000001-0000-0000-0000-000000000101")
	splitEvents := []model.BatchLineageEvent{
		{
			ID:            mustID("e1000001-0000-0000-0000-000000000001"),
			BatchID:       mustID("b1000001-0000-0000-0000-000000000101"),
			EventType:     "split",
			Stage:         "production",
			SourceIDs:     []string{"b1000001-0000-0000-0000-000000000101"},
			TargetBatchID: &targetID,
			Remark:        "变电站终端拆分为A区30台+B区20台",
		},
	}
	for i := range splitEvents {
		if err := splitEvents[i].BeforeSave(nil); err != nil {
			fmt.Printf("血缘事件序列化失败: %v\n", err)
			return
		}
	}

	if err := db.WithContext(ctx).Create(&splitEvents).Error; err != nil {
		fmt.Printf("创建血缘事件失败: %v\n", err)
		return
	}

	fmt.Println("\n批次血缘事件创建成功!")

	var projectCount, batchCount, relationCount int64
	db.WithContext(ctx).Model(&model.Project{}).Where("code LIKE ?", "PWR-2026-%").Count(&projectCount)
	db.WithContext(ctx).Model(&model.GoodsBatch{}).Where("lot_no LIKE ?", "LOT-PWR-%").Count(&batchCount)
	db.WithContext(ctx).Model(&model.ProjectRelation{}).Count(&relationCount)
	fmt.Printf("\n项目数量: %d  批次数量: %d  关系数量: %d\n", projectCount, batchCount, relationCount)
	fmt.Println("\n✅ 所有数据创建并验证完成!")
}
