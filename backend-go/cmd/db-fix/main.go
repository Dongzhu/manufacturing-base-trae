// 一次性 DB 修复脚本:
//   1. 创建 manufacturing_sandbox 库(供 BOM Guard 沙箱使用)
//   2. 在 manufacturing 库中创建 industry_templates 表(WMS/MES engine 需要)
//   3. 同步执行现有 migrate-audit-log 工具的所有 ALTER TABLE
package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	rootDSN := "root:123456@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	gdb, err := gorm.Open(mysql.Open(rootDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}

	// 1. 创建 manufacturing_sandbox 库
	stmt := "CREATE DATABASE IF NOT EXISTS manufacturing_sandbox DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
	if err := gdb.Exec(stmt).Error; err != nil {
		log.Fatalf("create sandbox DB failed: %v", err)
	}
	fmt.Println("[ok] manufacturing_sandbox database ready")

	// 切到主库
	mfgDSN := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	mdb, err := gorm.Open(mysql.Open(mfgDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("manufacturing DB connect failed: %v", err)
	}

	// 2. industry_templates (WMS/MES 引擎加载模板用)
	type IndustryTemplate struct {
		ID             uint   `gorm:"primaryKey;autoIncrement"`
		TemplateCode   string `gorm:"size:64;uniqueIndex;not null"`
		TemplateName   string `gorm:"size:128;not null"`
		Industry       string `gorm:"size:64"`
		ProcessFlow    string `gorm:"type:json"`
		WorkstationCfg string `gorm:"type:json"`
		IsActive       bool   `gorm:"default:true;index"`
		CreatedAt      int64  `gorm:"autoCreateTime"`
		UpdatedAt      int64  `gorm:"autoUpdateTime"`
	}
	if err := mdb.AutoMigrate(&IndustryTemplate{}); err != nil {
		log.Fatalf("create industry_templates failed: %v", err)
	}
	fmt.Println("[ok] industry_templates table created")

	// 2.5 WMS/MES 引擎表(WMS/MES 引擎加载需要)
	if err := mdb.Exec(`CREATE TABLE IF NOT EXISTS adapter_operations (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		adapter_id VARCHAR(64) NOT NULL,
		adapter_type VARCHAR(64) NOT NULL,
		operation_code VARCHAR(64) NOT NULL,
		operation_name VARCHAR(128) NOT NULL,
		sequence_no INT NOT NULL DEFAULT 0,
		duration_minutes INT NOT NULL DEFAULT 0,
		required_role VARCHAR(64),
		quality_required TINYINT(1) NOT NULL DEFAULT 0,
		is_active TINYINT(1) NOT NULL DEFAULT 1,
		INDEX idx_adapter (adapter_id, adapter_type, is_active)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] adapter_operations: %v\n", err)
	} else {
		fmt.Println("[ok] adapter_operations table ready")
	}

	// 默认插入一组工序
	mdb.Exec(`INSERT IGNORE INTO adapter_operations (adapter_id, adapter_type, operation_code, operation_name, sequence_no, duration_minutes, required_role, quality_required, is_active)
		VALUES
		('1','industry','ASSY','装配',10,30,'operator',1,1),
		('1','industry','WIRE','接线',20,20,'operator',1,1),
		('1','industry','TEST','测试',30,15,'qc',1,1),
		('1','industry','PACK','包装',40,10,'operator',0,1)`)

	// 不良代码表(QC扫码异常分类)
	if err := mdb.Exec(`DROP TABLE IF EXISTS defect_codes`).Error; err != nil {
		fmt.Printf("[fail] drop defect_codes: %v\n", err)
	}
	if err := mdb.Exec(`CREATE TABLE defect_codes (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		code VARCHAR(32) NOT NULL,
		name VARCHAR(128) NOT NULL,
		category VARCHAR(64) NOT NULL,
		severity VARCHAR(16) NOT NULL DEFAULT 'minor',
		description TEXT,
		is_active TINYINT(1) NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uk_code (code),
		INDEX idx_category (category, is_active)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] defect_codes: %v\n", err)
	} else {
		fmt.Println("[ok] defect_codes table created")
	}
	mdb.Exec(`INSERT IGNORE INTO defect_codes (code, name, category, severity, description, is_active) VALUES
		('D001','焊接不良','craft','major','虚焊/漏焊',1),
		('D002','配件错装','assembly','critical','错装/漏装',1),
		('D003','外观划伤','appearance','minor','表面划伤/磕碰',1),
		('D004','电气测试失败','test','critical','耐压/绝缘失败',1)`)

	// MES 产线表
	if err := mdb.Exec(`CREATE TABLE IF NOT EXISTS production_lines (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		code VARCHAR(32) NOT NULL,
		name VARCHAR(128) NOT NULL,
		workshop VARCHAR(64),
		capacity_per_day INT NOT NULL DEFAULT 0,
		manager VARCHAR(64),
		is_active TINYINT(1) NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uk_code (code),
		INDEX idx_workshop (workshop, is_active)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] production_lines: %v\n", err)
	} else {
		fmt.Println("[ok] production_lines table ready")
	}
	mdb.Exec(`INSERT IGNORE INTO production_lines (code, name, workshop, capacity_per_day, manager, is_active) VALUES
		('L01','一号装配线','一车间',50,'张工',1),
		('L02','二号装配线','一车间',50,'李工',1),
		('L03','测试包装线','二车间',80,'王工',1)`)

	// MES 工位表
	if err := mdb.Exec(`CREATE TABLE IF NOT EXISTS workstations (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		code VARCHAR(32) NOT NULL,
		name VARCHAR(128) NOT NULL,
		line_id BIGINT,
		operation_code VARCHAR(64),
		required_role VARCHAR(64),
		equipment VARCHAR(255),
		is_active TINYINT(1) NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uk_code (code),
		INDEX idx_line (line_id, is_active)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] workstations: %v\n", err)
	} else {
		fmt.Println("[ok] workstations table ready")
	}
	mdb.Exec(`INSERT IGNORE INTO workstations (code, name, line_id, operation_code, required_role, equipment, is_active) VALUES
		('WS-001','装配工位1',1,'ASSY','operator','电批/扭力计',1),
		('WS-002','接线工位1',1,'WIRE','operator','剥线钳/压接钳',1),
		('WS-003','测试工位1',3,'TEST','qc','耐压仪/示波器',1),
		('WS-004','包装工位1',3,'PACK','operator','包装台/扫码枪',1)`)

	// 3. 幂等幂插入一条默认模板(electronics),避免启动时 warn
	row := mdb.Exec(`INSERT IGNORE INTO industry_templates (template_code, template_name, industry, process_flow, workstation_cfg, is_active)
		VALUES (?, ?, ?, ?, ?, 1)`,
		"electronics", "电力电子默认工艺", "power",
		`[{"step":"assembly","name":"装配"},{"step":"wiring","name":"接线"},{"step":"testing","name":"测试"},{"step":"packaging","name":"包装"}]`,
		`[{"id":"ws-1","name":"装配工位"},{"id":"ws-2","name":"测试工位"}]`)
	if row.Error != nil {
		fmt.Printf("[warn] insert default template: %v\n", row.Error)
	} else if row.RowsAffected > 0 {
		fmt.Println("[ok] default industry_templates row inserted")
	} else {
		fmt.Println("[skip] default industry_templates row already exists")
	}

	// 4. 补充 audit_logs 表字段(与 migrate-audit-log 一致)
	type colDef struct {
		name string
		def  string
	}
	cols := []colDef{
		{"project_id", "varchar(36) DEFAULT NULL"},
		{"request_id", "varchar(64) DEFAULT NULL"},
		{"method", "varchar(10) DEFAULT NULL"},
		{"path", "varchar(500) DEFAULT NULL"},
		{"http_status", "int DEFAULT NULL"},
		{"result", "varchar(20) DEFAULT NULL"},
	}
	for _, c := range cols {
		var colsExist int64
		mdb.Raw(`SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='manufacturing' AND table_name='audit_logs' AND column_name=?`, c.name).Scan(&colsExist)
		if colsExist > 0 {
			fmt.Printf("[skip] audit_logs.%s exists\n", c.name)
			continue
		}
		sql := fmt.Sprintf("ALTER TABLE audit_logs ADD COLUMN %s %s", c.name, c.def)
		if err := mdb.Exec(sql).Error; err != nil {
			fmt.Printf("[fail] audit_logs.%s: %v\n", c.name, err)
		} else {
			fmt.Printf("[ok]   audit_logs.%s added\n", c.name)
		}
	}

	fmt.Println("\nDB fix completed.")
}
