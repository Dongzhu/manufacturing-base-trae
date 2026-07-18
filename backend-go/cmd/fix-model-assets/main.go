package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 创建 model_assets 表(3D模型库主表)
func main() {
	mdb, _ := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"), &gorm.Config{})

	if err := mdb.Exec(`CREATE TABLE IF NOT EXISTS model_assets (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(128) NOT NULL,
		code VARCHAR(64),
		category VARCHAR(64),
		format VARCHAR(16),
		file_path VARCHAR(500),
		file_size BIGINT DEFAULT 0,
		thumbnail_path VARCHAR(500),
		vendor VARCHAR(128),
		version VARCHAR(32) DEFAULT '1.0',
		description TEXT,
		tags VARCHAR(500),
		source VARCHAR(64) DEFAULT 'local',
		source_id VARCHAR(128),
		is_active TINYINT(1) DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		deleted_at DATETIME NULL DEFAULT NULL,
		INDEX idx_category (category),
		INDEX idx_source (source, source_id),
		INDEX idx_active (is_active, deleted_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] model_assets: %v\n", err)
	} else {
		fmt.Println("[ok] model_assets table created")
	}

	// bom_item_models 关联表
	if err := mdb.Exec(`CREATE TABLE IF NOT EXISTS bom_item_models (
		id VARCHAR(36) PRIMARY KEY,
		bom_item_id VARCHAR(36) NOT NULL,
		model_id VARCHAR(36) NOT NULL,
		transform_json VARCHAR(500),
		bound_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		bound_by VARCHAR(36),
		INDEX idx_item (bom_item_id),
		INDEX idx_model (model_id),
		UNIQUE KEY uk_item_model (bom_item_id, model_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] bom_item_models: %v\n", err)
	} else {
		fmt.Println("[ok] bom_item_models table created")
	}

	// 插入几条样例模型
	mdb.Exec(`INSERT IGNORE INTO model_assets (id, name, code, category, format, file_path, vendor, version, is_active) VALUES
		(UUID(),'10kV 开关柜模型','MA-001','switchgear','glb','/storage/models/switchgear-10kv.glb','正泰电气','1.0',1),
		(UUID(),'低压配电柜模型','MA-002','distribution','glb','/storage/models/distribution-low.glb','正泰电气','1.0',1),
		(UUID(),'变压器模型','MA-003','transformer','glb','/storage/models/transformer-630kva.glb','特变电工','1.0',1),
		(UUID(),'母线槽模型','MA-004','busbar','glb','/storage/models/busbar-1600a.glb','西门子','1.0',1)`)
	fmt.Println("[ok] sample model_assets inserted")
}
