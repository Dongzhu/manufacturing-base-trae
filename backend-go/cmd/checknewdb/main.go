package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func main() {
	// 检查manufacturing_new数据库
	dsn := "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local"
	fmt.Printf("\n=== 检查数据库: %s ===\n", dsn)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}

	// 检查项目表
	var count int64
	db.Model(&model.Project{}).Count(&count)
	fmt.Printf("项目数量: %d\n", count)

	if count > 0 {
		var projects []model.Project
		db.Order("created_at DESC").Limit(50).Find(&projects)
		fmt.Println("\n所有项目:")
		for i, p := range projects {
			fmt.Printf("%d. ID: %s, Code: %s, Name: %s, Status: %s\n",
				i+1, p.ID, p.Code, p.Name, p.Status)
		}
	}

	// 检查表结构
	fmt.Println("\n=== 检查表结构 ===")
	var tables []string
	db.Raw("SHOW TABLES").Pluck("Tables_in_manufacturing_new", &tables)
	for _, t := range tables {
		fmt.Printf("- %s\n", t)
	}
}
