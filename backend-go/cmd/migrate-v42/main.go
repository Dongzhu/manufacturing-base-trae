package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("Open error:", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fmt.Println("Ping error:", err)
		os.Exit(1)
	}
	fmt.Println("✓ Connected to MySQL")

	// 直接运行每个 ALTER 语句
	stmts := []string{
		"ALTER TABLE bom_items ADD COLUMN material_type VARCHAR(30) DEFAULT NULL COMMENT '物料类型'",
		"ALTER TABLE bom_items ADD COLUMN custom_fields JSON DEFAULT NULL COMMENT '扩展属性 JSON'",
		"ALTER TABLE bom_items ADD COLUMN model_3d JSON DEFAULT NULL COMMENT '3D 模型 JSON'",
		"ALTER TABLE bom_items ADD COLUMN remark TEXT DEFAULT NULL COMMENT '备注'",
		"ALTER TABLE materials ADD COLUMN icon VARCHAR(50) DEFAULT NULL COMMENT '物料图标'",
		"ALTER TABLE materials ADD COLUMN color VARCHAR(20) DEFAULT NULL COMMENT '物料主题色'",
		"ALTER TABLE materials ADD COLUMN custom_fields JSON DEFAULT NULL COMMENT '扩展属性 JSON'",
		"ALTER TABLE materials ADD COLUMN model_3d JSON DEFAULT NULL COMMENT '3D 模型 JSON'",
		"CREATE INDEX idx_materials_category ON materials(category)",
		"CREATE INDEX idx_materials_make_or_buy ON materials(make_or_buy)",
		"CREATE INDEX idx_bom_items_material_type ON bom_items(material_type)",
	}
	for _, stmt := range stmts {
		_, err := db.Exec(stmt)
		if err != nil {
			if strings.Contains(err.Error(), "Duplicate column name") || strings.Contains(err.Error(), "Duplicate key name") {
				preview := stmt
				if len(preview) > 60 {
					preview = preview[:60]
				}
				fmt.Printf("⏭ 跳过（已存在）: %s\n", preview)
				continue
			}
			fmt.Printf("✗ 错误: %v\nSQL: %s\n", err, stmt)
			continue
		}
		preview := stmt
		if len(preview) > 60 {
			preview = preview[:60]
		}
		fmt.Printf("✓ OK: %s\n", preview)
	}
	fmt.Println("\n✓ 迁移完成")
}
