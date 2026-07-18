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

	fmt.Println("=== 数据库中的客户 ===")
	var results []struct {
		ID   string `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	}
	db.Raw("SELECT id, code, name FROM customers").Scan(&results)

	if len(results) == 0 {
		fmt.Println("没有找到客户数据")
		return
	}

	for _, r := range results {
		fmt.Printf("ID: %s\nCode: %s\nName: %s\n---\n", r.ID, r.Code, r.Name)
	}
}
