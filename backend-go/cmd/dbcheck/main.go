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

	fmt.Println("=== 检查 field_documents 表结构 ===")
	var columns []struct {
		ColumnName string `gorm:"column_name"`
		DataType   string `gorm:"data_type"`
	}
	db.Raw("SELECT column_name, data_type FROM information_schema.columns WHERE table_name = 'field_documents'").Scan(&columns)
	for _, col := range columns {
		fmt.Printf("  %-20s %s\n", col.ColumnName, col.DataType)
	}

	fmt.Println("\n=== 检查前5条数据 ===")
	var rows []struct {
		ID     string `gorm:"id"`
		Length int    `gorm:"length(id)"`
	}
	db.Raw("SELECT id, LENGTH(id) as length FROM field_documents LIMIT 5").Scan(&rows)
	for i, row := range rows {
		fmt.Printf("  行%d: id='%s' 长度=%d\n", i+1, row.ID, row.Length)
	}

	fmt.Println("\n=== 检查是否有长度不为36的ID ===")
	var badRows []struct {
		ID        string `gorm:"id"`
		Length    int    `gorm:"length(id)"`
		ModuleType string `gorm:"module_type"`
	}
	db.Raw("SELECT id, LENGTH(id) as length, module_type FROM field_documents WHERE LENGTH(id) != 36").Scan(&badRows)
	if len(badRows) == 0 {
		fmt.Println("  所有ID长度都是36")
	} else {
		fmt.Printf("  发现 %d 条异常数据:\n", len(badRows))
		for _, row := range badRows {
			fmt.Printf("    id='%s' 长度=%d 类型=%s\n", row.ID, row.Length, row.ModuleType)
		}
	}
}
