package main

import (
	"fmt"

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

	fmt.Println("=== 现场模块文档统计 ===")
	var results []struct {
		ModuleType string `json:"module_type"`
		Count      int    `json:"count"`
	}
	db.Raw("SELECT module_type, COUNT(*) as count FROM field_documents GROUP BY module_type").Scan(&results)
	
	if len(results) == 0 {
		fmt.Println("没有找到 field_documents 数据")
	} else {
		for _, r := range results {
			fmt.Printf("模块: %s, 数量: %d\n", r.ModuleType, r.Count)
		}
	}

	fmt.Println("\n=== 有 project_id 关联的数据 ===")
	var scopedCount int64
	db.Raw("SELECT COUNT(*) FROM field_documents WHERE project_id IS NOT NULL").Scan(&scopedCount)
	fmt.Printf("关联项目的数据: %d\n", scopedCount)

	fmt.Println("\n=== 检查 projects 表 ===")
	var projectCount int64
	db.Raw("SELECT COUNT(*) FROM projects").Scan(&projectCount)
	fmt.Printf("项目总数: %d\n", projectCount)

	fmt.Println("\n=== 示例项目 ===")
	var projects []struct {
		ID   string `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	}
	db.Raw("SELECT id, code, name FROM projects LIMIT 3").Scan(&projects)
	for _, p := range projects {
		fmt.Printf("ID: %s, Code: %s, Name: %s\n", p.ID, p.Code, p.Name)
	}
}
