package main

import (
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"gorm.io/gorm"
)

const dsn = "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"

func main() {
	gdb := db.MustConnect(dsn)

	fmt.Println("============================================================")
	fmt.Println(" 全量数据校验报告 (fullverify)")
	fmt.Println(" 数据库: root:123456@tcp(127.0.0.1:3306)/manufacturing")
	fmt.Println("============================================================")

	// ===== A. 核心数据计数 =====
	sectionA(gdb)

	// ===== B. 关系完整性 =====
	sectionB(gdb)

	// ===== C. BOM 层级 =====
	sectionC(gdb)

	// ===== D. 流程流转 =====
	sectionD(gdb)

	// ===== E. 孤儿数据检测 =====
	sectionE(gdb)

	fmt.Println("\n============================================================")
	fmt.Println(" 校验结束")
	fmt.Println("============================================================")
}

// ---------- A. 核心数据计数 ----------

func sectionA(gdb *gorm.DB) {
	fmt.Println("\n========== A. 核心数据计数 ==========")

	groups := [][]string{
		{"[基础主数据]"},
		{"projects", "customers", "suppliers", "materials", "products", "goods_batches", "boms", "bom_items", "bom_subsystems", "bom_inheritances"},
		{"[业务单据]"},
		{"contracts", "sales_orders", "purchase_orders", "invoices", "payments", "cash_receipts"},
		{"[生产/质量/物流]"},
		{"quality_inspections", "production_orders", "outbound_orders", "shipments", "delivery_receipts", "field_documents", "assets"},
	}

	for _, g := range groups {
		if len(g) == 1 {
			fmt.Printf("\n  -- %s --\n", g[0])
			continue
		}
		for _, t := range g {
			fmt.Printf("  %-25s: %s\n", t, countTable(gdb, t))
		}
	}
}

// countTable 返回表的行数；若表不存在或查询出错，返回错误信息字符串。
func countTable(gdb *gorm.DB, table string) string {
	var n int64
	err := gdb.Raw("SELECT COUNT(*) FROM " + table).Row().Scan(&n)
	if err != nil {
		return "ERR: " + err.Error()
	}
	return fmt.Sprintf("%d 条", n)
}

// ---------- B. 关系完整性 ----------

type projectInfo struct {
	ID           string `gorm:"column:id"`
	Code         string `gorm:"column:code"`
	Name         string `gorm:"column:name"`
	CurrentStage string `gorm:"column:current_stage"`
}

func sectionB(gdb *gorm.DB) {
	fmt.Println("\n========== B. 关系完整性 (按项目) ==========")

	var projects []projectInfo
	if err := gdb.Raw("SELECT id, code, name, current_stage FROM projects ORDER BY code").Scan(&projects).Error; err != nil {
		fmt.Printf("  ❌ 查询项目失败: %v\n", err)
		return
	}
	fmt.Printf("  项目总数: %d\n", len(projects))

	type relCheck struct {
		name  string
		query string // 含 ? 占位符（project_id = ?）
	}

	checks := []relCheck{
		{"批次(goods_batches)", "SELECT COUNT(*) FROM goods_batches WHERE project_id = ?"},
		{"产品级BOM(boms)", "SELECT COUNT(*) FROM boms WHERE bom_scope='product' AND batch_id IN (SELECT id FROM goods_batches WHERE project_id=?)"},
		{"项目级BOM(boms)", "SELECT COUNT(*) FROM boms WHERE bom_scope='project' AND project_id = ?"},
		{"合同(contracts)", "SELECT COUNT(*) FROM contracts WHERE project_id = ?"},
		{"销售订单(sales_orders)", "SELECT COUNT(*) FROM sales_orders WHERE project_id = ?"},
		{"采购订单(purchase_orders)", "SELECT COUNT(*) FROM purchase_orders WHERE project_id = ?"},
		{"生产订单(production_orders)", "SELECT COUNT(*) FROM production_orders WHERE project_id = ?"},
		{"质检(quality_inspections)", "SELECT COUNT(*) FROM quality_inspections WHERE project_id = ?"},
		{"库存记录(inventory)", "SELECT COUNT(*) FROM inventory WHERE project_id = ?"},
		{"出库单(outbound_orders)", "SELECT COUNT(*) FROM outbound_orders WHERE project_id = ?"},
	}

	// 汇总统计
	missing := make(map[string]int, len(checks))
	for _, c := range checks {
		missing[c.name] = 0
	}

	for _, p := range projects {
		gaps := []string{}
		for _, c := range checks {
			var n int64
			if err := gdb.Raw(c.query, p.ID).Row().Scan(&n); err != nil {
				gaps = append(gaps, c.name+"(查询失败)")
				continue
			}
			if n == 0 {
				gaps = append(gaps, c.name)
				missing[c.name]++
			}
		}
		if len(gaps) > 0 {
			fmt.Printf("  ⚠ [%s] %s — 缺失: %v\n", p.Code, p.Name, gaps)
		}
	}

	fmt.Println("\n  -- 缺失汇总 --")
	for _, c := range checks {
		status := "✅ 全部项目均有"
		if missing[c.name] > 0 {
			status = fmt.Sprintf("❌ %d 个项目缺失", missing[c.name])
		}
		fmt.Printf("  %-35s: %s\n", c.name, status)
	}
}

// ---------- C. BOM 层级 ----------

func sectionC(gdb *gorm.DB) {
	fmt.Println("\n========== C. BOM 层级 ==========")

	type kc struct {
		Label string
		SQL   string
		Expect string
	}
	queries := []kc{
		{"有项目级BOM的项目数", "SELECT COUNT(DISTINCT project_id) FROM boms WHERE bom_scope='project' AND project_id IS NOT NULL", "期望 30"},
		{"有批次级BOM的批次数", "SELECT COUNT(DISTINCT batch_id) FROM boms WHERE bom_scope='batch' AND batch_id IS NOT NULL", "应与批次总数一致"},
		{"有产品级BOM的产品数", "SELECT COUNT(DISTINCT product_id) FROM boms WHERE bom_scope='product' AND product_id IS NOT NULL", ""},
		{"BOM继承关系数", "SELECT COUNT(*) FROM bom_inheritances", ""},
		{"孤儿BOM(无project/batch/product)", "SELECT COUNT(*) FROM boms WHERE project_id IS NULL AND batch_id IS NULL AND product_id IS NULL", "期望 0"},
	}
	for _, q := range queries {
		var n int64
		err := gdb.Raw(q.SQL).Row().Scan(&n)
		extra := q.Expect
		if extra == "" {
			extra = "-"
		}
		if err != nil {
			fmt.Printf("  %-35s: ERR: %v  (%s)\n", q.Label, err, extra)
		} else {
			fmt.Printf("  %-35s: %d  (%s)\n", q.Label, n, extra)
		}
	}
}

// ---------- D. 流程流转 ----------

type stageCount struct {
	Stage string `gorm:"column:stage"`
	Count int64  `gorm:"column:cnt"`
}

func sectionD(gdb *gorm.DB) {
	fmt.Println("\n========== D. 流程流转 ==========")

	// D1: bom_items 中 distinct process_stage
	fmt.Println("\n  -- D1. bom_items 中 process_stage 分布 --")
	var stages []stageCount
	if err := gdb.Raw("SELECT process_stage AS stage, COUNT(*) AS cnt FROM bom_items WHERE process_stage IS NOT NULL AND process_stage != '' GROUP BY process_stage ORDER BY cnt DESC").Scan(&stages).Error; err != nil {
		fmt.Printf("  ❌ 查询失败: %v\n", err)
	} else {
		var total int64
		for _, s := range stages {
			fmt.Printf("    %-25s: %d\n", s.Stage, s.Count)
			total += s.Count
		}
		fmt.Printf("    %-25s: %d\n", "(有stage的item合计)", total)
	}

	// D2: projects per current_stage
	fmt.Println("\n  -- D2. 项目 current_stage 分布 --")
	var projStages []stageCount
	if err := gdb.Raw("SELECT current_stage AS stage, COUNT(*) AS cnt FROM projects GROUP BY current_stage ORDER BY cnt DESC").Scan(&projStages).Error; err != nil {
		fmt.Printf("  ❌ 查询失败: %v\n", err)
	} else {
		for _, s := range projStages {
			label := s.Stage
			if label == "" {
				label = "(空)"
			}
			fmt.Printf("    %-25s: %d\n", label, s.Count)
		}
	}

	// D3: bom_items 工时数据
	fmt.Println("\n  -- D3. BOM items 工时数据 --")
	// 注: bom_items 表无 work_hours 列，使用 run_minutes/setup_minutes/labor_minutes 作为工时数据
	var withWork int64
	if err := gdb.Raw("SELECT COUNT(*) FROM bom_items WHERE run_minutes > 0 OR setup_minutes > 0 OR labor_minutes > 0").Row().Scan(&withWork); err != nil {
		fmt.Printf("    含工时(run/setup/labor>0): ERR: %v\n", err)
	} else {
		fmt.Printf("    含工时(run/setup/labor>0): %d\n", withWork)
	}
	var totalItems int64
	gdb.Raw("SELECT COUNT(*) FROM bom_items").Row().Scan(&totalItems)
	fmt.Printf("    bom_items 总数          : %d\n", totalItems)
	if totalItems > 0 {
		fmt.Printf("    工时覆盖率              : %.1f%%\n", float64(withWork)/float64(totalItems)*100)
	}
}

// ---------- E. 孤儿数据检测 ----------

type orphanResult struct {
	Label string
	SQL   string
}

func sectionE(gdb *gorm.DB) {
	fmt.Println("\n========== E. 孤儿数据检测 ==========")

	checks := []orphanResult{
		{"BOM items 无有效BOM(bom_id 不在 boms 表)", "SELECT COUNT(*) FROM bom_items WHERE bom_id NOT IN (SELECT id FROM boms)"},
		{"生产订单无有效项目", "SELECT COUNT(*) FROM production_orders WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects)"},
		{"采购订单无有效项目", "SELECT COUNT(*) FROM purchase_orders WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects)"},
		{"质检记录无有效项目", "SELECT COUNT(*) FROM quality_inspections WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects)"},
		{"合同无有效项目", "SELECT COUNT(*) FROM contracts WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects)"},
	}

	for _, c := range checks {
		var n int64
		err := gdb.Raw(c.SQL).Row().Scan(&n)
		if err != nil {
			fmt.Printf("  ❌ %-45s: ERR: %v\n", c.Label, err)
			continue
		}
		status := "✅ 无孤儿"
		if n > 0 {
			status = fmt.Sprintf("⚠  发现 %d 条孤儿记录", n)
		}
		fmt.Printf("  %-50s: %s\n", c.Label, status)
	}

	// 额外: 列出孤儿详情（前 10 条）
	fmt.Println("\n  -- 孤儿详情 (最多各列 10 条) --")
	for _, c := range checks {
		var n int64
		gdb.Raw(c.SQL).Row().Scan(&n)
		if n == 0 {
			continue
		}
		fmt.Printf("\n    [%s] 共 %d 条:\n", c.Label, n)
		var rawIDs []struct {
			ID string `gorm:"column:id"`
		}
		detailSQL := detailQuery(c.Label)
		if detailSQL != "" {
			gdb.Raw(detailSQL).Scan(&rawIDs)
			for i, r := range rawIDs {
				if i >= 10 {
					fmt.Printf("      ... 还有 %d 条\n", n-10)
					break
				}
				fmt.Printf("      - %s\n", r.ID)
			}
		}
	}
}

// detailQuery 返回孤儿详情查询 SQL（取 id）
func detailQuery(label string) string {
	switch {
	case containsStr(label, "BOM items"):
		return "SELECT id FROM bom_items WHERE bom_id NOT IN (SELECT id FROM boms) LIMIT 10"
	case containsStr(label, "生产订单"):
		return "SELECT id FROM production_orders WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects) LIMIT 10"
	case containsStr(label, "采购订单"):
		return "SELECT id FROM purchase_orders WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects) LIMIT 10"
	case containsStr(label, "质检"):
		return "SELECT id FROM quality_inspections WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects) LIMIT 10"
	case containsStr(label, "合同"):
		return "SELECT id FROM contracts WHERE project_id IS NOT NULL AND project_id NOT IN (SELECT id FROM projects) LIMIT 10"
	}
	return ""
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
