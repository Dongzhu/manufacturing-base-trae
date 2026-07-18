package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

func init() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
}

func main() {
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 需要扩宽的列: (表名, 列名, 新类型)
	alters := []struct {
		table  string
		column string
		newType string
	}{
		// BOM 深化设计
		{"bom_changes", "bom_id", "varchar(36)"},
		{"bom_changes", "id", "varchar(36)"},
		{"bom_change_items", "id", "varchar(36)"},
		{"bom_change_items", "change_id", "varchar(36)"},
		{"bom_installation_points", "bom_id", "varchar(36)"},
		{"bom_installation_points", "id", "varchar(36)"},
		{"bom_point_devices", "id", "varchar(36)"},
		{"bom_point_devices", "point_id", "varchar(36)"},
		{"bom_point_devices", "bom_id", "varchar(36)"},
		{"bom_point_devices", "bom_item_id", "varchar(36)"},
		{"bom_where_used", "material_id", "varchar(36)"},
		{"bom_where_used", "bom_id", "varchar(36)"},
		{"bom_where_used", "bom_item_id", "varchar(36)"},
		{"bom_where_used", "id", "varchar(36)"},
		{"bom_cost_breakdown", "bom_id", "varchar(36)"},
		{"bom_cost_breakdown", "id", "varchar(36)"},
		{"bom_versions", "bom_id", "varchar(36)"},
		{"bom_versions", "id", "varchar(36)"},
		{"bom_routes", "bom_id", "varchar(36)"},
		{"bom_routes", "id", "varchar(36)"},
		{"bom_route_operations", "id", "varchar(36)"},
		{"bom_route_operations", "route_id", "varchar(36)"},
		{"bom_route_operations", "bom_id", "varchar(36)"},
		{"bom_route_operations", "output_item_id", "varchar(36)"},
		{"bom_operation_materials", "id", "varchar(36)"},
		{"bom_operation_materials", "operation_id", "varchar(36)"},
		{"bom_operation_materials", "bom_item_id", "varchar(36)"},
		{"bom_operation_materials", "bom_id", "varchar(36)"},
		{"bom_item_processes", "id", "varchar(36)"},
		{"bom_item_processes", "bom_item_id", "varchar(36)"},
		{"bom_item_substitutes", "id", "varchar(36)"},
		{"bom_item_substitutes", "bom_item_id", "varchar(36)"},
		{"bom_item_substitutes", "material_id", "varchar(36)"},
		{"bom_overrides", "id", "varchar(36)"},
	}

	// 修正列名: bom_versions 有 created_by_name 不是 changed_by_name
	// 添加缺失列
	addColumns := []struct {
		table  string
		column string
		colType string
		after  string
	}{
		{"bom_item_models", "version", "int DEFAULT 1", "model_id"},
		{"bom_item_models", "position", "json", "version"},
		{"bom_item_models", "rotation", "json", "position"},
		{"bom_item_models", "scale", "json", "rotation"},
		{"bom_item_models", "material_overrides", "json", "scale"},
		{"bom_item_models", "color_override", "varchar(20)", "material_overrides"},
		{"bom_item_models", "is_active", "tinyint(1) DEFAULT 1", "color_override"},
		{"bom_item_models", "bind_note", "varchar(500)", "is_active"},
		{"bom_item_models", "updated_at", "datetime(3)", "bound_at"},
		{"bom_item_models", "lock_version", "int DEFAULT 0", "updated_at"},
		{"bom_versions", "changed_by_name", "varchar(100)", "changed_by"},
	}

	for _, a := range alters {
		sql := fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `%s` %s NOT NULL", a.table, a.column, a.newType)
		fmt.Printf("Executing: %s\n", sql)
		if err := database.Exec(sql).Error; err != nil {
			log.Printf("  WARN: %v", err)
		} else {
			fmt.Printf("  OK\n")
		}
	}

	for _, a := range addColumns {
		sql := fmt.Sprintf("ALTER TABLE `%s` ADD COLUMN `%s` %s AFTER `%s`", a.table, a.column, a.colType, a.after)
		fmt.Printf("Executing: %s\n", sql)
		if err := database.Exec(sql).Error; err != nil {
			log.Printf("  WARN (may already exist): %v", err)
		} else {
			fmt.Printf("  OK\n")
		}
	}

	// 重命名 model_id -> model_asset_id (如果 model_asset_id 不存在)
	fmt.Println("\nChecking bom_item_models columns...")
	var cols []struct{ Field string }
	database.Raw("SHOW COLUMNS FROM bom_item_models").Scan(&cols)
	hasModelAssetID := false
	for _, c := range cols {
		if c.Field == "model_asset_id" {
			hasModelAssetID = true
			break
		}
	}
	if !hasModelAssetID {
		sql := "ALTER TABLE bom_item_models RENAME COLUMN model_id TO model_asset_id"
		fmt.Printf("Executing: %s\n", sql)
		if err := database.Exec(sql).Error; err != nil {
			log.Printf("  WARN: %v", err)
		} else {
			fmt.Printf("  OK\n")
		}
	}

	fmt.Println("\n=== Column fixes complete ===")
}