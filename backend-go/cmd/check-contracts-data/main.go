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

	var ids []string
	db.Raw("SELECT id FROM contracts LIMIT 10").Scan(&ids)
	fmt.Printf("contracts表中的id数据:\n")
	for i, id := range ids {
		fmt.Printf("  %d. '%s' (长度: %d)\n", i+1, id, len(id))
	}

	var count int64
	db.Raw("SELECT COUNT(*) FROM contracts").Scan(&count)
	fmt.Printf("\n总记录数: %d\n", count)
}
