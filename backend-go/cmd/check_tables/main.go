package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 加载 .env 文件
	envPaths := []string{
		filepath.Join(".env"),
		filepath.Join("..", ".env"),
		filepath.Join("..", "..", ".env"),
	}
	for _, p := range envPaths {
		_ = godotenv.Load(p)
	}

	// 构造 DSN
	host := envOrDefault("DB_HOST", "127.0.0.1")
	port := envOrDefault("DB_PORT", "3306")
	user := envOrDefault("DB_USER", "root")
	pass := envOrDefault("DB_PASSWORD", "")
	name := envOrDefault("DB_NAME", "manufacturing")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name)

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("已连接到数据库: %s\n", name)
	fmt.Println()

	// 所有需要检查的表
	tables := []string{
		"projects",
		"goods_batches",
		"products",
		"materials",
		"customers",
		"suppliers",
		"contracts",
		"purchase_orders",
		"sales_orders",
		"production_orders",
		"invoices",
		"shipments",
		"warehouses",
		"inventory",
		"inventory_transactions",
		"quality_inspections",
		"boms",
		"bom_items",
		"bom_subsystems",
		"field_documents",
		"field_documents_data",
		"delivery_receipts",
		"delivery_confirmations",
		"payment_records",
		"approvals",
		"batch_lineage_events",
		"project_relations",
		"template_versions",
		"report_template_samples",
		"report_templates",
		"work_reports",
		"traceability_events",
		"model_assets",
		"bom_item_models",
		"production_lines",
		"workstations",
		"industry_templates",
		"adapter_operations",
		"defect_codes",
	}

	type result struct {
		table string
		count int64
		err   string
	}

	var results []result

	for _, table := range tables {
		var count int64
		err := db.Table(table).Count(&count).Error
		r := result{table: table, count: count}
		if err != nil {
			r.err = err.Error()
		}
		results = append(results, r)
		fmt.Printf("%-30s : %d 条\n", table, count)
	}

	// 按行数排序输出摘要
	sort.Slice(results, func(i, j int) bool {
		return results[i].count < results[j].count
	})

	fmt.Println()
	fmt.Println("=== 数据为空或不足的表 ===")
	emptyOrLow := false
	for _, r := range results {
		if r.count == 0 {
			fmt.Printf("  [空]   %s\n", r.table)
			emptyOrLow = true
		}
	}
	if !emptyOrLow {
		fmt.Println("  所有表均有数据")
	}
	fmt.Println()

	// 写入文件
	outputPath := filepath.Join("..", "..", "check_tables_result.txt")
	var sb strings.Builder
	sb.WriteString("=== 数据库表数据行数统计 ===\n")
	sb.WriteString(fmt.Sprintf("数据库: %s\n\n", name))
	for _, r := range results {
		status := ""
		if r.err != "" {
			status = fmt.Sprintf(" [错误: %s]", r.err)
		}
		sb.WriteString(fmt.Sprintf("%-30s : %d%s\n", r.table, r.count, status))
	}
	sb.WriteString("\n=== 数据为空或不足的表 ===\n")
	for _, r := range results {
		if r.count == 0 {
			sb.WriteString(fmt.Sprintf("  [空]   %s\n", r.table))
		}
	}
	if err := os.WriteFile(outputPath, []byte(sb.String()), 0644); err != nil {
		fmt.Printf("写入文件失败: %v\n", err)
	} else {
		absPath, _ := filepath.Abs(outputPath)
		fmt.Printf("结果已保存到: %s\n", absPath)
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}