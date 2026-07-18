package main

import (
	"fmt"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	g := db.MustConnect(dsn)

	fmt.Println("=== 1. BOM工序数据检查 ===")
	var stages []string
	g.Table("bom_items").Select("DISTINCT process_stage").Where("process_stage != '' AND process_stage IS NOT NULL").Find(&stages)
	fmt.Printf("  BOMItem中共有 %d 种不同工序:\n", len(stages))
	for _, s := range stages {
		var count int64
		g.Table("bom_items").Where("process_stage = ?", s).Count(&count)
		fmt.Printf("    %s: %d 条\n", s, count)
	}

	fmt.Println("\n=== 2. 核心表记录数 ===")
	tables := []string{
		"projects", "customers", "suppliers", "materials", "products",
		"goods_batches", "boms", "bom_items", "contracts", "sales_orders",
		"purchase_orders", "invoices", "payments", "cash_receipts",
		"quality_inspections", "production_orders", "inventory", "outbound_orders",
		"shipments", "delivery_receipts", "field_documents",
	}
	total := int64(0)
	for _, t := range tables {
		var c int64
		g.Table(t).Count(&c)
		total += c
		fmt.Printf("  %-22s: %d\n", t, c)
	}
	fmt.Printf("  %-22s: %d\n", "总计", total)

	fmt.Println("\n=== 3. BOM按类型分布 ===")
	type bomCount struct {
		BomType string
		Count   int64
	}
	var bomCounts []bomCount
	g.Table("boms").Select("bom_type, count(*) as count").Group("bom_type").Scan(&bomCounts)
	for _, bc := range bomCounts {
		fmt.Printf("  %s: %d\n", bc.BomType, bc.Count)
	}

	fmt.Println("\n=== 4. BOM按Scope分布 ===")
	type scopeCount struct {
		BomScope string
		Count    int64
	}
	var scopeCounts []scopeCount
	g.Table("boms").Select("bom_scope, count(*) as count").Group("bom_scope").Scan(&scopeCounts)
	for _, sc := range scopeCounts {
		fmt.Printf("  %s: %d\n", sc.BomScope, sc.Count)
	}

	fmt.Println("\n=== 5. BOM子系统数据 ===")
	type subCount struct {
		BomID string
		Name  string
		Count int64
	}
	var subCounts []subCount
	g.Table("bom_subsystems").Select("bom_id, name, count(*) as count").Group("bom_id, name").Limit(10).Scan(&subCounts)
	for _, sc := range subCounts {
		fmt.Printf("  BOM %s - %s: %d个子系统\n", sc.BomID[:8], sc.Name, sc.Count)
	}
	var totalSub int64
	g.Table("bom_subsystems").Count(&totalSub)
	fmt.Printf("  子系统总数: %d\n", totalSub)

	fmt.Println("\n=== 6. 生产工工序分布 ===")
	var poStages []struct {
		CurrentStage string
		Count        int64
	}
	g.Table("production_orders").Select("current_stage, count(*) as count").Where("current_stage != ''").Group("current_stage").Scan(&poStages)
	for _, ps := range poStages {
		fmt.Printf("  %s: %d\n", ps.CurrentStage, ps.Count)
	}
}
