package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	stmts := []string{
		"ALTER TABLE materials ADD COLUMN icon VARCHAR(50) DEFAULT NULL COMMENT '物料图标（emoji或标识）'",
		"ALTER TABLE materials ADD COLUMN color VARCHAR(20) DEFAULT NULL COMMENT '物料主题色'",
		"ALTER TABLE materials ADD COLUMN custom_fields JSON DEFAULT NULL COMMENT '扩展属性JSON'",
		"ALTER TABLE materials ADD COLUMN model_3d JSON DEFAULT NULL COMMENT '3D模型JSON'",
	}

	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			fmt.Printf("[WARN] %s -> %v\n", stmt, err)
		} else {
			fmt.Printf("[OK]   %s\n", stmt)
		}
	}

	var count int64
	db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='manufacturing' AND table_name='materials' AND column_name IN ('icon','color','custom_fields','model_3d')").Scan(&count)
	fmt.Printf("\n新字段已存在数: %d / 4\n", count)

	if count == 4 {
		fmt.Println("[SUCCESS] materials 表 v4.1 扩展完成")
	} else {
		fmt.Println("[PARTIAL] 部分字段可能已存在，请检查")
	}
}
