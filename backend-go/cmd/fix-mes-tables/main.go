package main

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	mdb, _ := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"), &gorm.Config{})

	// 重做 production_lines: UUID PK + 正确列名
	mdb.Exec(`DROP TABLE IF EXISTS production_lines`)
	if err := mdb.Exec(`CREATE TABLE production_lines (
		id VARCHAR(36) PRIMARY KEY,
		line_code VARCHAR(30) NOT NULL,
		line_name VARCHAR(100) NOT NULL,
		line_type VARCHAR(30),
		workshop VARCHAR(100),
		capacity_per_hour INT DEFAULT 0,
		shift_count INT DEFAULT 1,
		status VARCHAR(20) DEFAULT 'active',
		responsible_id VARCHAR(36),
		remark VARCHAR(500),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		deleted_at DATETIME NULL DEFAULT NULL,
		UNIQUE KEY uk_line_code (line_code),
		INDEX idx_workshop (workshop),
		INDEX idx_status (status),
		INDEX idx_deleted_at (deleted_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] production_lines: %v\n", err)
	} else {
		fmt.Println("[ok] production_lines rebuilt")
	}
	// 默认产线
	lines := []struct {
		code, name, ttype, ws string
		cap, shift            int
	}{
		{"L01", "一号装配线", "assembly", "一车间", 10, 2},
		{"L02", "二号装配线", "assembly", "一车间", 10, 2},
		{"L03", "测试包装线", "packing", "二车间", 15, 1},
		{"L04", "SMT贴片线", "smt", "三车间", 20, 3},
	}
	for _, l := range lines {
		mdb.Exec(`INSERT INTO production_lines (id, line_code, line_name, line_type, workshop, capacity_per_hour, shift_count, status) VALUES (?, ?, ?, ?, ?, ?, ?, 'active')`,
			uuid.NewString(), l.code, l.name, l.ttype, l.ws, l.cap, l.shift)
	}

	// 重做 workstations: UUID PK + 正确列名
	mdb.Exec(`DROP TABLE IF EXISTS workstations`)
	if err := mdb.Exec(`CREATE TABLE workstations (
		id VARCHAR(36) PRIMARY KEY,
		station_code VARCHAR(30) NOT NULL,
		station_name VARCHAR(100) NOT NULL,
		line_id VARCHAR(36) NOT NULL,
		line_code VARCHAR(30),
		operation_code VARCHAR(30),
		sequence_no INT DEFAULT 0,
		station_type VARCHAR(30),
		equipment_id VARCHAR(50),
		ip_address VARCHAR(50),
		status VARCHAR(20) DEFAULT 'active',
		remark VARCHAR(500),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		deleted_at DATETIME NULL DEFAULT NULL,
		UNIQUE KEY uk_station_code (station_code),
		INDEX idx_line_id (line_id),
		INDEX idx_line_code (line_code),
		INDEX idx_op (operation_code),
		INDEX idx_deleted_at (deleted_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`).Error; err != nil {
		fmt.Printf("[fail] workstations: %v\n", err)
	} else {
		fmt.Println("[ok] workstations rebuilt")
	}
	// 获取所有产线 ID
	type lineRow struct {
		ID       string
		LineCode string
	}
	var lineRows []lineRow
	mdb.Raw("SELECT id, line_code FROM production_lines").Scan(&lineRows)
	stations := []struct {
		code, name, lineCode, op, stype, equip string
		seq                                    int
	}{
		{"WS-001", "装配工位1", "L01", "ASSY", "process", "电批-001", 1},
		{"WS-002", "装配工位2", "L01", "ASSY", "process", "电批-002", 2},
		{"WS-003", "接线工位1", "L01", "WIRE", "process", "压接钳-001", 3},
		{"WS-004", "测试工位1", "L03", "TEST", "test", "耐压仪-001", 1},
		{"WS-005", "测试工位2", "L03", "TEST", "test", "示波器-001", 2},
		{"WS-006", "包装工位1", "L03", "PACK", "packing", "包装台-001", 3},
		{"WS-007", "SMT贴片1", "L04", "SMT", "process", "贴片机-001", 1},
		{"WS-008", "回流焊1", "L04", "SMT", "process", "回流焊-001", 2},
	}
	for _, s := range stations {
		var lineID string
		for _, lr := range lineRows {
			if lr.LineCode == s.lineCode {
				lineID = lr.ID
				break
			}
		}
		if lineID == "" {
			continue
		}
		mdb.Exec(`INSERT INTO workstations (id, station_code, station_name, line_id, line_code, operation_code, sequence_no, station_type, equipment_id, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active')`,
			uuid.NewString(), s.code, s.name, lineID, s.lineCode, s.op, s.seq, s.stype, s.equip)
	}

	fmt.Println("MES tables fixed.")
}
