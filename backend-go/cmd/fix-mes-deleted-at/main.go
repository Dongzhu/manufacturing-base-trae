package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	mdb, _ := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"), &gorm.Config{})
	for _, t := range []string{"production_lines", "workstations", "industry_templates", "adapter_operations", "defect_codes"} {
		sql := fmt.Sprintf("ALTER TABLE %s ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL", t)
		if err := mdb.Exec(sql).Error; err != nil {
			fmt.Printf("[skip] %s.deleted_at: %v\n", t, err)
		} else {
			fmt.Printf("[ok] %s.deleted_at added\n", t)
		}
	}
}
