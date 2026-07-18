package main

import (
	"fmt"
	"log"
	"os"

	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 检查 bom_scope 字段
	var hasBomScope bool
	db.Raw(`SELECT COUNT(*) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'boms' AND COLUMN_NAME = 'bom_scope'`).Scan(&hasBomScope)

	fmt.Printf("boms.bom_scope 字段: %v\n", hasBomScope)

	// 检查 bom_inheritances 表
	var hasInheritances bool
	db.Raw(`SELECT COUNT(*) FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bom_inheritances'`).Scan(&hasInheritances)

	fmt.Printf("bom_inheritances 表: %v\n", hasInheritances)

	// 检查 bom_assemblies 表
	var hasAssemblies bool
	db.Raw(`SELECT COUNT(*) FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bom_assemblies'`).Scan(&hasAssemblies)

	fmt.Printf("bom_assemblies 表: %v\n", hasAssemblies)

	// 检查 bom_overrides 表
	var hasOverrides bool
	db.Raw(`SELECT COUNT(*) FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bom_overrides'`).Scan(&hasOverrides)

	fmt.Printf("bom_overrides 表: %v\n", hasOverrides)

	if hasBomScope && hasInheritances && hasAssemblies && hasOverrides {
		fmt.Println("\n✓ 三级BOM迁移已完成")
		os.Exit(0)
	} else {
		fmt.Println("\n⚠ 三级BOM迁移未完成，需要执行迁移脚本")
		os.Exit(1)
	}
}
