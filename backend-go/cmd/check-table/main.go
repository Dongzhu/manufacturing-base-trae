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

	fmt.Println("=== sales_orders 表结构 ===")
	rows, err := db.Raw(`DESCRIBE sales_orders`).Rows()
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}
	defer func() { _ = rows.Close() }()

	fmt.Printf("%-20s %-20s %-10s %-10s %-20s %s\n", 
		"字段名", "类型", "是否为空", "键", "默认值", "额外")
	
	for rows.Next() {
		var field, typ, null, key, defaultVal, extra string
		rows.Scan(&field, &typ, &null, &key, &defaultVal, &extra)
		fmt.Printf("%-20s %-20s %-10s %-10s %-20s %s\n", 
			field, typ, null, key, defaultVal, extra)
	}
}