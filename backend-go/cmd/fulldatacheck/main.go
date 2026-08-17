package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

type Issue struct {
	Table     string
	Type      string
	Severity  string
	Message   string
	SQL       string
}

type TableInfo struct {
	Name      string
	Columns   map[string]ColumnInfo
}

type ColumnInfo struct {
	Field   string
	Type    string
	Null    string
	Key     string
	Default sql.NullString
	Extra   string
}

var db *sql.DB

const bt = "`"  // backtick helper

func q(name string) string {
	return bt + name + bt
}

func main() {
	var err error
	db, err = sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		panic(fmt.Sprintf("数据库连接失败: %v", err))
	}

	fmt.Println("=" + strings.Repeat("=", 78))
	fmt.Println("  制造业全链路管控系统 - 数据库全面检查与修复工具")
	fmt.Println("=" + strings.Repeat("=", 78))
	fmt.Println()

	var issues []Issue

	// 1. 获取所有表
	tables := getAllTables()
	fmt.Printf("[1/7] 发现 %d 个数据表\n", len(tables))

	// 2. 检查表结构（主键字段类型一致性）
	fmt.Println("[2/7] 检查表结构一致性...")
	tableInfos := make(map[string]TableInfo)
	for _, t := range tables {
		info := getTableInfo(t)
		tableInfos[t] = info
	}
	structureIssues := checkTableStructure(tableInfos)
	issues = append(issues, structureIssues...)
	fmt.Printf("       表结构问题: %d 个\n", len(structureIssues))

	// 3. 检查主键唯一性
	fmt.Println("[3/7] 检查主键唯一性...")
	pkIssues := checkPrimaryKeyDuplicates(tableInfos)
	issues = append(issues, pkIssues...)
	fmt.Printf("       主键重复问题: %d 个\n", len(pkIssues))

	// 4. 检查必填字段为空
	fmt.Println("[4/7] 检查必填字段完整性...")
	nullIssues := checkRequiredFields(tableInfos)
	issues = append(issues, nullIssues...)
	fmt.Printf("       必填字段为空问题: %d 个\n", len(nullIssues))

	// 5. 检查外键引用完整性
	fmt.Println("[5/7] 检查外键引用完整性...")
	fkIssues := checkForeignKeyIntegrity(tableInfos)
	issues = append(issues, fkIssues...)
	fmt.Printf("       外键引用问题: %d 个\n", len(fkIssues))

	// 6. 检查业务编码唯一性
	fmt.Println("[6/7] 检查业务编码唯一性...")
	codeIssues := checkBusinessCodeDuplicates()
	issues = append(issues, codeIssues...)
	fmt.Printf("       业务编码重复问题: %d 个\n", len(codeIssues))

	// 7. 检查垃圾/测试数据
	fmt.Println("[7/7] 检查垃圾测试数据...")
	garbageIssues := checkGarbageData()
	issues = append(issues, garbageIssues...)
	fmt.Printf("       垃圾测试数据问题: %d 个\n", len(garbageIssues))

	// 输出报告
	fmt.Println()
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("  检查结果报告")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()

	severityCounts := map[string]int{"high": 0, "medium": 0, "low": 0}
	for _, issue := range issues {
		severityCounts[issue.Severity]++
	}

	fmt.Printf("  总计问题: %d 个 (高: %d, 中: %d, 低: %d)\n", len(issues), severityCounts["high"], severityCounts["medium"], severityCounts["low"])
	fmt.Println()

	if len(issues) == 0 {
		fmt.Println("  OK 数据库检查通过，未发现问题！")
		return
	}

	// 按严重程度分组输出
	for _, severity := range []string{"high", "medium", "low"} {
		severityIssues := filterBySeverity(issues, severity)
		if len(severityIssues) == 0 {
			continue
		}
		severityLabel := map[string]string{"high": "严重", "medium": "中等", "low": "轻微"}[severity]
		fmt.Printf("  +-- [%s] %s级别问题 (%d 个)\n", strings.ToUpper(severity), severityLabel, len(severityIssues))
		for i, issue := range severityIssues {
			prefix := "  |   "
			last := (i == len(severityIssues)-1)
			if last {
				prefix = "  +-- "
			} else {
				prefix = "  |-- "
			}
			fmt.Printf("%s[%s] %s\n", prefix, issue.Table, issue.Message)
			if issue.SQL != "" {
				subPrefix := "  |   "
				if last {
					subPrefix = "      "
				}
				fmt.Printf("%s    SQL: %s\n", subPrefix, issue.SQL)
			}
		}
		fmt.Println()
	}

	// 生成修复SQL建议
	generateFixSQL(issues)
}

func getAllTables() []string {
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		panic(err)
	}
	defer func() { _ = rows.Close() }()

	var tables []string
	for rows.Next() {
		var table string
		rows.Scan(&table)
		tables = append(tables, table)
	}
	return tables
}

func getTableInfo(tableName string) TableInfo {
	rows, err := db.Query("DESCRIBE " + q(tableName))
	if err != nil {
		return TableInfo{Name: tableName, Columns: map[string]ColumnInfo{}}
	}
	defer func() { _ = rows.Close() }()

	info := TableInfo{Name: tableName, Columns: make(map[string]ColumnInfo)}
	for rows.Next() {
		var col ColumnInfo
		rows.Scan(&col.Field, &col.Type, &col.Null, &col.Key, &col.Default, &col.Extra)
		info.Columns[col.Field] = col
	}
	return info
}

func checkTableStructure(tableInfos map[string]TableInfo) []Issue {
	var issues []Issue

	mainTables := map[string]string{
		"suppliers":           "varchar(36)",
		"materials":           "varchar(36)",
		"products":            "varchar(36)",
		"customers":           "varchar(36)",
		"warehouses":          "varchar(36)",
		"purchase_orders":     "varchar(36)",
		"production_orders":   "varchar(36)",
		"sales_orders":        "varchar(36)",
		"projects":            "varchar(36)",
		"goods_batches":       "varchar(36)",
		"invoices":            "varchar(36)",
		"contracts":           "varchar(36)",
		"quality_inspections": "varchar(36)",
	}

	for table, expectedType := range mainTables {
		info, exists := tableInfos[table]
		if !exists {
			issues = append(issues, Issue{
				Table:    table,
				Type:     "missing_table",
				Severity: "high",
				Message:  fmt.Sprintf("关键业务表 %s 不存在", table),
			})
			continue
		}
		idCol, hasID := info.Columns["id"]
		if !hasID {
			issues = append(issues, Issue{
				Table:    table,
				Type:     "missing_pk",
				Severity: "high",
				Message:  fmt.Sprintf("表 %s 缺少id主键字段", table),
			})
			continue
		}
		actualType := strings.ToLower(idCol.Type)
		expectedLower := strings.ToLower(expectedType)
		// 兼容类型：char(36)和varchar(36)都可以接受（两者都能容纳UUID和20字符短ID）
		isCompatible := actualType == expectedLower ||
			actualType == "char(36)" && expectedLower == "varchar(36)" ||
			actualType == "varchar(36)" && expectedLower == "char(36)"
		if !isCompatible {
			issues = append(issues, Issue{
				Table:    table,
				Type:     "pk_type_mismatch",
				Severity: "high",
				Message:  fmt.Sprintf("主键id类型为 %s，但GORM模型定义为 %s，可能导致ID插入或查询问题", actualType, expectedType),
			})
		}
	}

	return issues
}

func checkPrimaryKeyDuplicates(tableInfos map[string]TableInfo) []Issue {
	var issues []Issue

	for tableName, info := range tableInfos {
		_, hasID := info.Columns["id"]
		if !hasID {
			continue
		}

		hasDeletedAt := false
		if _, ok := info.Columns["deleted_at"]; ok {
			hasDeletedAt = true
		}

		delFilter := ""
		if hasDeletedAt {
			delFilter = " WHERE deleted_at IS NULL"
		}

		var count int
		dupSQL := fmt.Sprintf("SELECT COUNT(*) FROM (SELECT id FROM %s%s GROUP BY id HAVING COUNT(*) > 1) t", q(tableName), delFilter)
		err := db.QueryRow(dupSQL).Scan(&count)
		if err == nil && count > 0 {
			rows, _ := db.Query(fmt.Sprintf("SELECT id, COUNT(*) as cnt FROM %s%s GROUP BY id HAVING COUNT(*) > 1", q(tableName), delFilter))
			var dupIDs []string
			for rows.Next() {
				var id string
				var cnt int
				rows.Scan(&id, &cnt)
				dupIDs = append(dupIDs, fmt.Sprintf("%s(x%d)", id, cnt))
			}
			rows.Close()

			issues = append(issues, Issue{
				Table:    tableName,
				Type:     "pk_duplicate",
				Severity: "high",
				Message:  fmt.Sprintf("存在 %d 组重复主键: %s", count, strings.Join(dupIDs, ", ")),
			})
		}

		var emptyCount int
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id IS NULL OR id = ''", q(tableName))).Scan(&emptyCount)
		if emptyCount > 0 {
			issues = append(issues, Issue{
				Table:    tableName,
				Type:     "empty_pk",
				Severity: "high",
				Message:  fmt.Sprintf("存在 %d 条主键ID为空的记录", emptyCount),
			})
		}
	}

	return issues
}

func checkRequiredFields(tableInfos map[string]TableInfo) []Issue {
	var issues []Issue

	requiredFields := map[string][]string{
		"suppliers":         {"code", "name"},
		"materials":         {"code", "name", "unit"},
		"products":          {"code", "name", "unit"},
		"customers":         {"code", "name"},
		"warehouses":        {"code", "name"},
		"projects":          {"code", "name"},
		"purchase_orders":   {"purchase_order_no", "supplier_id", "status"},
		"production_orders": {"production_order_no", "product_id", "status"},
		"sales_orders":      {"sales_order_no", "customer_id", "status"},
	}

	for table, fields := range requiredFields {
		info, exists := tableInfos[table]
		if !exists {
			continue
		}
		hasDeletedAt := false
		if _, ok := info.Columns["deleted_at"]; ok {
			hasDeletedAt = true
		}
		for _, field := range fields {
			if _, hasField := info.Columns[field]; !hasField {
				continue
			}
			delFilter := ""
			if hasDeletedAt {
				delFilter = " AND deleted_at IS NULL"
			}
			var count int
			db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE (%s IS NULL OR %s = '')%s", q(table), q(field), q(field), delFilter)).Scan(&count)
			if count > 0 {
				issues = append(issues, Issue{
					Table:    table,
					Type:     "required_field_null",
					Severity: "high",
					Message:  fmt.Sprintf("字段 %s 存在 %d 条空值记录", field, count),
				})
			}
		}
	}

	return issues
}

func checkForeignKeyIntegrity(tableInfos map[string]TableInfo) []Issue {
	var issues []Issue

	fkChecks := []struct {
		Table      string
		FKCol      string
		RefTable   string
		RefCol     string
		ExtraWhere string
	}{
		{"suppliers", "created_by", "users", "id", ""},
		{"materials", "preferred_supplier_id", "suppliers", "id", "preferred_supplier_id IS NOT NULL AND preferred_supplier_id != ''"},
		{"projects", "customer_id", "customers", "id", "customer_id IS NOT NULL AND customer_id != ''"},
		{"purchase_orders", "supplier_id", "suppliers", "id", "supplier_id IS NOT NULL AND supplier_id != ''"},
		{"purchase_order_items", "order_id", "purchase_orders", "id", "order_id IS NOT NULL AND order_id != ''"},
		{"purchase_order_items", "material_id", "materials", "id", "material_id IS NOT NULL AND material_id != ''"},
		{"production_orders", "product_id", "products", "id", "product_id IS NOT NULL AND product_id != ''"},
		{"work_reports", "order_id", "production_orders", "id", "order_id IS NOT NULL AND order_id != ''"},
		{"sales_orders", "customer_id", "customers", "id", "customer_id IS NOT NULL AND customer_id != ''"},
		{"sales_order_items", "order_id", "sales_orders", "id", "order_id IS NOT NULL AND order_id != ''"},
		{"sales_order_items", "product_id", "products", "id", "product_id IS NOT NULL AND product_id != ''"},
		{"inventory", "material_id", "materials", "id", "material_id IS NOT NULL AND material_id != ''"},
		{"inventory", "warehouse_id", "warehouses", "id", "warehouse_id IS NOT NULL AND warehouse_id != ''"},
		{"goods_batches", "project_id", "projects", "id", "project_id IS NOT NULL AND project_id != ''"},
		{"boms", "product_id", "products", "id", "product_id IS NOT NULL AND product_id != ''"},
		{"bom_items", "bom_id", "boms", "id", "bom_id IS NOT NULL AND bom_id != ''"},
		{"bom_items", "material_id", "materials", "id", "material_id IS NOT NULL AND material_id != ''"},
	}

	for _, check := range fkChecks {
		tblInfo, tableExists := tableInfos[check.Table]
		_, refExists := tableInfos[check.RefTable]
		if !tableExists || !refExists {
			continue
		}

		hasDeletedAt := false
		if _, ok := tblInfo.Columns["deleted_at"]; ok {
			hasDeletedAt = true
		}

		where := fmt.Sprintf("t1.%s IS NOT NULL AND t1.%s != ''", q(check.FKCol), q(check.FKCol))
		if check.ExtraWhere != "" {
			where = check.ExtraWhere
		}
		if hasDeletedAt {
			where = where + " AND t1.deleted_at IS NULL"
		}

		var count int
		query := fmt.Sprintf("SELECT COUNT(*) FROM %s t1 LEFT JOIN %s t2 ON t2.id = t1.%s WHERE %s AND t2.id IS NULL",
			q(check.Table), q(check.RefTable), q(check.FKCol), where)

		err := db.QueryRow(query).Scan(&count)
		if err == nil && count > 0 {
			issues = append(issues, Issue{
				Table:    check.Table,
				Type:     "fk_invalid_reference",
				Severity: "high",
				Message:  fmt.Sprintf("外键字段 %s 引用 %s.%s，存在 %d 条无效引用", check.FKCol, check.RefTable, check.RefCol, count),
			})
		}
	}

	return issues
}

func checkBusinessCodeDuplicates() []Issue {
	var issues []Issue

	codeChecks := []struct {
		Table   string
		CodeCol string
	}{
		{"suppliers", "code"},
		{"materials", "code"},
		{"products", "code"},
		{"customers", "code"},
		{"warehouses", "code"},
		{"projects", "code"},
		{"purchase_orders", "purchase_order_no"},
		{"production_orders", "production_order_no"},
		{"sales_orders", "sales_order_no"},
	}

	for _, check := range codeChecks {
		rows, err := db.Query(fmt.Sprintf("SELECT %s FROM %s WHERE deleted_at IS NULL", q(check.CodeCol), q(check.Table)))
		if err != nil {
			// table might not exist
			continue
		}
		rows.Close()

		var count int
		err = db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM (SELECT %s FROM %s WHERE deleted_at IS NULL GROUP BY %s HAVING COUNT(*) > 1) t", q(check.CodeCol), q(check.Table), q(check.CodeCol))).Scan(&count)
		if err == nil && count > 0 {
			rows, _ := db.Query(fmt.Sprintf("SELECT %s, COUNT(*) as cnt FROM %s WHERE deleted_at IS NULL GROUP BY %s HAVING COUNT(*) > 1", q(check.CodeCol), q(check.Table), q(check.CodeCol)))
			var dupCodes []string
			for rows.Next() {
				var code string
				var cnt int
				rows.Scan(&code, &cnt)
				dupCodes = append(dupCodes, fmt.Sprintf("%s(x%d)", code, cnt))
			}
			rows.Close()

			issues = append(issues, Issue{
				Table:    check.Table,
				Type:     "business_code_duplicate",
				Severity: "high",
				Message:  fmt.Sprintf("业务编码字段 %s 存在 %d 组重复: %s", check.CodeCol, count, strings.Join(dupCodes, ", ")),
			})
		}
	}

	return issues
}

func checkGarbageData() []Issue {
	var issues []Issue

	garbagePatterns := []struct {
		Table   string
		Field   string
		Pattern string
		Desc    string
	}{
		{"suppliers", "name", "111", "全111测试数据"},
		{"suppliers", "code", "111", "全111测试编码"},
	}

	for _, g := range garbagePatterns {
		var count int
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = ? AND deleted_at IS NULL", q(g.Table), q(g.Field)), g.Pattern).Scan(&count)
		if err == nil && count > 0 {
			issues = append(issues, Issue{
				Table:    g.Table,
				Type:     "garbage_test_data",
				Severity: "medium",
				Message:  fmt.Sprintf("发现 %d 条%s (%s='%s')", count, g.Desc, g.Field, g.Pattern),
				SQL:      fmt.Sprintf("DELETE FROM %s WHERE %s = '%s' AND deleted_at IS NULL;", q(g.Table), q(g.Field), g.Pattern),
			})
		}
	}

	idFormatTables := []string{"suppliers", "materials", "products", "customers", "projects"}
	for _, table := range idFormatTables {
		var uuidCount int
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id LIKE '%%-%%%%-%%%%-%%%%-%%%%%%%%%%%%' AND deleted_at IS NULL", q(table))).Scan(&uuidCount)
		if uuidCount > 0 {
			issues = append(issues, Issue{
				Table:    table,
				Type:     "legacy_uuid_id",
				Severity: "low",
				Message:  fmt.Sprintf("存在 %d 条历史UUID格式ID（新数据将使用业务短ID，不影响功能）", uuidCount),
			})
		}
	}

	var invalidRating int
	db.QueryRow("SELECT COUNT(*) FROM suppliers WHERE (rating < 0 OR rating > 5) AND deleted_at IS NULL").Scan(&invalidRating)
	if invalidRating > 0 {
		issues = append(issues, Issue{
			Table:    "suppliers",
			Type:     "rating_out_of_range",
			Severity: "low",
			Message:  fmt.Sprintf("存在 %d 条评级数据超出0-5范围", invalidRating),
		})
	}

	return issues
}

func filterBySeverity(issues []Issue, severity string) []Issue {
	var result []Issue
	for _, i := range issues {
		if i.Severity == severity {
			result = append(result, i)
		}
	}
	return result
}

func generateFixSQL(issues []Issue) {
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("  数据清理与修复建议")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println()

	for _, i := range issues {
		if i.Type == "garbage_test_data" && i.SQL != "" {
			fmt.Println("-- 清理垃圾数据:")
			fmt.Println(i.SQL)
			fmt.Println()
		}
	}

	hasDupPK := false
	for _, i := range issues {
		if i.Type == "pk_duplicate" {
			hasDupPK = true
			break
		}
	}

	if hasDupPK {
		fmt.Println("-- 处理主键重复记录:")
		fmt.Println("-- 原则: 保留最早创建(created_at最小)的记录，软删除其他重复记录")
		fmt.Println("-- 示例SQL:")
		fmt.Println("--   UPDATE suppliers t1")
		fmt.Println("--   INNER JOIN suppliers t2 ON t1.id = t2.id AND t1.created_at > t2.created_at")
		fmt.Println("--   SET t1.deleted_at = NOW();")
		fmt.Println()
	}

	hasPKMismatch := false
	for _, i := range issues {
		if i.Type == "pk_type_mismatch" && i.SQL != "" {
			if !hasPKMismatch {
				fmt.Println("-- 修复主键字段类型不匹配:")
				hasPKMismatch = true
			}
			fmt.Println(i.SQL)
		}
	}
	if hasPKMismatch {
		fmt.Println()
		fmt.Println("-- WARNING: 修改主键字段长度前请先备份数据！")
		fmt.Println()
	}
}
