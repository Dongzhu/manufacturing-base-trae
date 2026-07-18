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

	fmt.Println("=== 添加缺失的数据库字段 ===")

	// 添加 project_id 和 batch_id 列到 sales_orders 表
	fmt.Println("\n处理 sales_orders 表:")

	// 直接添加字段，不检查是否存在
	err = db.Exec("ALTER TABLE sales_orders ADD COLUMN project_id CHAR(36) NULL AFTER customer_id").Error
	if err != nil {
		fmt.Printf("添加 project_id: %v\n", err)
	} else {
		fmt.Println("✓ 添加 project_id 字段")
	}

	err = db.Exec("ALTER TABLE sales_orders ADD COLUMN batch_id CHAR(36) NULL AFTER project_id").Error
	if err != nil {
		fmt.Printf("添加 batch_id: %v\n", err)
	} else {
		fmt.Println("✓ 添加 batch_id 字段")
	}

	fmt.Println("\n=== 数据库字段添加完成 ===")
}
