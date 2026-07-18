package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	// 测试查询项目
	var projects []model.Project
	if err := db.Order("code ASC").Limit(20).Find(&projects).Error; err != nil {
		log.Fatal("查询项目失败:", err)
	}
	fmt.Printf("=== 查询到 %d 个项目 ===\n", len(projects))
	if len(projects) == 0 {
		fmt.Println("警告: 没有查询到项目数据!")
	}
	for i, p := range projects {
		fmt.Printf("%d. ID: %s, Code: %s, Name: %s, Status: %s\n",
			i+1, p.ID, p.Code, p.Name, p.Status)
	}

	// 测试查询批次
	if len(projects) > 0 {
		var batches []model.GoodsBatch
		projectIDs := make([]model.ID, len(projects))
		for i, p := range projects {
			projectIDs[i] = p.ID
		}
		if err := db.Where("project_id IN ?", projectIDs).Limit(10).Find(&batches).Error; err != nil {
			log.Fatal("查询批次失败:", err)
		}
		fmt.Printf("\n=== 查询到 %d 个批次 ===\n", len(batches))
		for i, b := range batches {
			fmt.Printf("%d. ID: %s, LotNo: %s, ProjectID: %s, CorrelationID: %s\n",
				i+1, b.ID, b.LotNo, b.ProjectID, b.CorrelationID)
		}
	}

	fmt.Println("\n=== 测试完成 ===")
}
