package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func main() {
	// 尝试连接多个可能的数据库
	databases := []string{
		"root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local",
		"root:123456@tcp(localhost:3306)/manufacturing_base?charset=utf8mb4&parseTime=True&loc=Local",
	}

	for _, dsn := range databases {
		fmt.Printf("\n=== 检查数据库: %s ===\n", dsn)
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		if err != nil {
			fmt.Printf("连接失败: %v\n", err)
			continue
		}

		// 检查项目表
		var count int64
		db.Model(&model.Project{}).Count(&count)
		fmt.Printf("项目数量: %d\n", count)

		if count > 0 {
			var projects []model.Project
			db.Order("created_at DESC").Find(&projects)
			fmt.Println("\n所有项目:")
			for i, p := range projects {
				fmt.Printf("%d. ID: %s, Code: %s, Name: %s, Status: %s\n",
					i+1, p.ID, p.Code, p.Name, p.Status)
			}
		}
	}

	// 检查是否有其他数据库
	fmt.Println("\n=== 列出所有数据库 ===")
	db, _ := gorm.Open(mysql.Open("root:123456@tcp(localhost:3306)/?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	var results []string
	db.Raw("SHOW DATABASES").Pluck("Database", &results)
	for _, dbName := range results {
		fmt.Printf("- %s\n", dbName)
	}
}
