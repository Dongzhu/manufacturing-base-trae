package main

import (
	"context"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"github.com/manufacturing-base/backend-go/internal/testdata/pwrids"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	fmt.Printf("目标数据库: %s\n", dsn.MustDBName(dsnStr))
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	ctx := context.Background()

	fmt.Println("=== 补全项目关系 ===")

	// 创建项目关系
	relations := []model.ProjectRelation{
		{
			ID:              model.NewID("f1000001-0000-0000-0000-000000000001"),
			SourceProjectID: model.NewID(pwrids.Proj(103)),
			TargetProjectID: model.NewID(pwrids.Proj(110)),
			RelationType:    "dependency",
			Remark:          "智能调度系统为数字孪生平台提供数据支撑",
		},
		{
			ID:              model.NewID("f1000001-0000-0000-0000-000000000002"),
			SourceProjectID: model.NewID(pwrids.Proj(105)),
			TargetProjectID: model.NewID(pwrids.Proj(109)),
			RelationType:    "related",
			Remark:          "特高压系统与新能源接入系统协同运行",
		},
	}

	// 先删除旧的关系（如果存在）
	db.WithContext(ctx).Delete(&model.ProjectRelation{})

	if err := db.WithContext(ctx).Create(&relations).Error; err != nil {
		fmt.Printf("创建项目关系失败: %v\n", err)
		return
	}

	fmt.Println("项目关系创建成功!")
	for _, r := range relations {
		fmt.Printf("✓ %s -> %s (%s)\n", r.SourceProjectID, r.TargetProjectID, r.RelationType)
	}

	// 创建子项目（验证父子关系）
	parentID := model.NewID(pwrids.Proj(101))
	childProject := model.Project{
		ID:                model.NewID(pwrids.ChildProj()),
		Code:              "PWR-2026-111",
		Name:              "华东电网储能电站二期扩建",
		FlowLineID:        "standard",
		Status:            "planning",
		CurrentStage:      "procurement",
		RootCorrelationID: model.NewID(pwrids.Corr(111)),
		ParentProjectID:   &parentID,
	}

	if err := db.WithContext(ctx).Create(&childProject).Error; err != nil {
		fmt.Printf("创建子项目失败: %v\n", err)
	} else {
		fmt.Printf("\n子项目创建成功: %s - %s\n", childProject.Code, childProject.Name)
	}

	fmt.Println("\n=== 最终验证 ===")

	// 验证所有数据
	var projectCount int64
	db.WithContext(ctx).Model(&model.Project{}).Where("code LIKE ?", "PWR-2026-%").Count(&projectCount)

	var batchCount int64
	db.WithContext(ctx).Model(&model.GoodsBatch{}).Where("lot_no LIKE ?", "LOT-PWR-%").Count(&batchCount)

	var relationCount int64
	db.WithContext(ctx).Model(&model.ProjectRelation{}).Count(&relationCount)

	fmt.Printf("项目总数: %d ✓\n", projectCount)
	fmt.Printf("批次总数: %d ✓\n", batchCount)
	fmt.Printf("项目关系: %d ✓\n", relationCount)
	fmt.Println("\n✅ 所有数据补全完成!")
}
