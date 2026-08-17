package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

const bt = "`"
func q(name string) string { return bt + name + bt }

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	mainTables := []string{
		"suppliers", "materials", "products", "customers", "warehouses",
		"projects", "purchase_orders", "production_orders", "sales_orders",
		"goods_batches", "invoices", "contracts", "quality_inspections",
		"users", "boms", "inventory",
	}

	fmt.Println(strings.Repeat("=", 90))
	fmt.Println("  各主数据表数据状态统计")
	fmt.Println(strings.Repeat("=", 90))
	fmt.Printf("%-25s %10s %10s %10s %10s %10s\n", "表名", "总记录", "未删除", "已软删", "ID样例", "ID长度")
	fmt.Println(strings.Repeat("-", 90))

	for _, table := range mainTables {
		var total, active, deleted int
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", q(table))).Scan(&total)
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NULL", q(table))).Scan(&active)
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NOT NULL", q(table))).Scan(&deleted)

		// 获取ID列类型和样例
		var idType, sampleID string
		var idLen int
		rows, _ := db.Query(fmt.Sprintf("SELECT id, LENGTH(id) FROM %s WHERE deleted_at IS NULL LIMIT 1", q(table)))
		if rows.Next() {
			rows.Scan(&sampleID, &idLen)
		}
		rows.Close()

		rows2, _ := db.Query(fmt.Sprintf("SELECT DATA_TYPE, CHARACTER_MAXIMUM_LENGTH FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = 'manufacturing' AND TABLE_NAME = '%s' AND COLUMN_NAME = 'id'", table))
		if rows2.Next() {
			var dataType string
			var charMaxLen sql.NullInt64
			rows2.Scan(&dataType, &charMaxLen)
			idType = dataType
			if charMaxLen.Valid {
				idType += fmt.Sprintf("(%d)", charMaxLen.Int64)
			}
		}
		rows2.Close()

		if len(sampleID) > 20 {
			sampleID = sampleID[:17] + "..."
		}

		warnMark := ""
		if total > 0 && active == 0 {
			warnMark = " <-- 全部软删!"
		}
		fmt.Printf("%-25s %10d %10d %10d %-20s %-10s%s\n", table, total, active, deleted, sampleID, idType, warnMark)
	}

	// 检查ID生成器配置
	fmt.Println()
	fmt.Println(strings.Repeat("=", 90))
	fmt.Println("  ID前缀配置检查 (system_settings)")
	fmt.Println(strings.Repeat("=", 90))
	prefixes := []string{"supplierCodePrefix", "materialCodePrefix", "productCodePrefix", "customerCodePrefix", "projectCodePrefix", "purchaseOrderNoPrefix", "productionOrderNoPrefix", "salesOrderNoPrefix", "bomNoPrefix"}
	for _, key := range prefixes {
		var val string
		err := db.QueryRow("SELECT setting_value FROM system_settings WHERE setting_key = ?", key).Scan(&val)
		if err != nil {
			fmt.Printf("%-30s = (未配置)\n", key)
		} else {
			fmt.Printf("%-30s = %s\n", key, val)
		}
	}

	// 检查suppliers中未删除的数据详情
	fmt.Println()
	fmt.Println(strings.Repeat("=", 90))
	fmt.Println("  Suppliers表未删除数据详情")
	fmt.Println(strings.Repeat("=", 90))
	rows, _ := db.Query("SELECT id, code, name, contact_name, status, LENGTH(id) as id_len FROM suppliers WHERE deleted_at IS NULL")
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, code, name, contact, status string
		var idLen int
		rows.Scan(&id, &code, &name, &contact, &status, &idLen)
		fmt.Printf("ID=%s (%d) Code=%s Name=%s Contact=%s Status=%s\n", id, idLen, code, name, contact, status)
	}

	// 检查materials表
	fmt.Println()
	fmt.Println(strings.Repeat("=", 90))
	fmt.Println("  Materials表未删除数据统计")
	fmt.Println(strings.Repeat("=", 90))
	var matActive int
	db.QueryRow("SELECT COUNT(*) FROM materials WHERE deleted_at IS NULL").Scan(&matActive)
	fmt.Printf("Materials未删除记录数: %d\n", matActive)
	if matActive > 0 {
		rows2, _ := db.Query("SELECT id, code, name, unit, LENGTH(id) as id_len FROM materials WHERE deleted_at IS NULL LIMIT 10")
		for rows2.Next() {
			var id, code, name, unit string
			var idLen int
			rows2.Scan(&id, &code, &name, &unit, &idLen)
			fmt.Printf("  ID=%s (%d) Code=%s Name=%s Unit=%s\n", id[:min(36, len(id))], idLen, code, name, unit)
		}
		rows2.Close()
	}

	// 检查ID是业务编码前缀的记录 vs UUID的记录
	fmt.Println()
	fmt.Println(strings.Repeat("=", 90))
	fmt.Println("  各表ID格式分布（业务编码 vs UUID）")
	fmt.Println(strings.Repeat("=", 90))
	tablesForIDCheck := []string{"suppliers", "materials", "products", "customers", "projects"}
	for _, table := range tablesForIDCheck {
		var uuidCount, bizCount int
		uuidSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NULL AND id LIKE '%%-%%-%%-%%'", q(table))
		bizSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NULL AND id NOT LIKE '%%-%%-%%-%%'", q(table))
		db.QueryRow(uuidSQL).Scan(&uuidCount)
		db.QueryRow(bizSQL).Scan(&bizCount)
		fmt.Printf("%-20s: 业务编码ID=%d, UUID格式ID=%d\n", table, bizCount, uuidCount)
	}

	_ = strings.Builder{}
}

func min(a, b int) int {
	if a < b { return a }
	return b
}
