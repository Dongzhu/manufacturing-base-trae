package main

import (
	"fmt"

	"github.com/google/uuid"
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

	fmt.Println("=== 修复 field_documents 表中的短ID ===")

	var badRows []struct {
		ID         string `gorm:"id"`
		ModuleType string `gorm:"module_type"`
	}
	db.Raw("SELECT id, module_type FROM field_documents WHERE LENGTH(id) != 36").Scan(&badRows)
	
	if len(badRows) == 0 {
		fmt.Println("  没有发现需要修复的短ID")
		return
	}

	fmt.Printf("  发现 %d 条短ID记录需要修复\n", len(badRows))

	for _, row := range badRows {
		newID := uuid.New().String()
		fmt.Printf("    %s (%s) -> %s\n", row.ID, row.ModuleType, newID)
		
		err := db.Exec("UPDATE field_documents SET id = ? WHERE id = ?", newID, row.ID).Error
		if err != nil {
			fmt.Printf("    ✗ 更新失败: %v\n", err)
		}
	}

	fmt.Println("\n=== 修复完成 ===")
}
