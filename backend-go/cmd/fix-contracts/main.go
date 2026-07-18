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

	fmt.Println("=== 修复 contracts 表的 id 字段 ===")

	// 获取所有非UUID的id
	var contracts []struct {
		ID         string `gorm:"column:id"`
		ContractNo string `gorm:"column:contract_no"`
	}
	db.Raw("SELECT id, contract_no FROM contracts WHERE CHAR_LENGTH(id) != 36").Scan(&contracts)

	fmt.Printf("需要修复的记录数: %d\n\n", len(contracts))

	for _, c := range contracts {
		newID := uuid.New().String()
		fmt.Printf("合同 %s: %s -> %s\n", c.ContractNo, c.ID, newID)
		err = db.Exec("UPDATE contracts SET id = ? WHERE contract_no = ?", newID, c.ContractNo).Error
		if err != nil {
			fmt.Printf("  修复失败: %v\n", err)
		}
	}

	fmt.Println("\n=== 验证修复结果 ===")
	var count int64
	db.Raw("SELECT COUNT(*) FROM contracts WHERE CHAR_LENGTH(id) = 36").Scan(&count)
	fmt.Printf("有效UUID格式的记录数: %d\n", count)
}
