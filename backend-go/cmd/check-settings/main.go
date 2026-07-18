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

	fmt.Println("=== 检查 system_settings 表结构 ===")
	var columns []struct {
		Field string `gorm:"column:Field"`
		Type  string `gorm:"column:Type"`
	}
	db.Raw("DESCRIBE system_settings").Scan(&columns)
	for _, col := range columns {
		fmt.Printf("  %s: %s\n", col.Field, col.Type)
	}
}
