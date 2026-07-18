// 清理并重新加载 PWR 电力测试数据
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:123456@tcp(localhost:3306)/manufacturing-new?charset=utf8mb4&parseTime=True&loc=Local"
	}

	cleanSQL := `
SET FOREIGN_KEY_CHECKS=0;
DELETE FROM traceability_events;
DELETE FROM approval_records WHERE entity_id LIKE 'b2%-4000-8000-%';
DELETE FROM field_documents WHERE field_doc_no LIKE '%-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM payments WHERE payment_no LIKE 'PAY-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM invoices WHERE invoice_no LIKE 'INV-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM shipment_tracks WHERE id LIKE 'b2%-4000-8000-%' OR shipment_id LIKE 'b2%-4000-8000-%';
DELETE FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM sales_order_items WHERE id LIKE 'b2%-4000-8000-%' OR order_id LIKE 'b2%-4000-8000-%';
DELETE FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM work_reports WHERE id LIKE 'b2%-4000-8000-%' OR order_id LIKE 'b2%-4000-8000-%';
DELETE FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM purchase_order_items WHERE id LIKE 'b2%-4000-8000-%' OR order_id LIKE 'b2%-4000-8000-%';
DELETE FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM contracts WHERE contract_no LIKE 'CON-PWR-%' OR contract_no LIKE 'CO-PWR-%' OR id LIKE 'b2%-4000-8000-%';
DELETE FROM batch_lineage_events;
DELETE FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%';
DELETE FROM project_relations;
DELETE FROM projects WHERE code LIKE 'PWR-2026-%';
SET FOREIGN_KEY_CHECKS=1;
`
	tmp, err := os.CreateTemp("", "pwr-clean-*.sql")
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建临时文件失败: %v\n", err)
		os.Exit(1)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(cleanSQL); err != nil {
		os.Exit(1)
	}
	tmp.Close()

	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "database")); err != nil {
		root = ".."
	}

	fmt.Println("=== 清理 PWR 旧数据 ===")
	run("go", "run", "./cmd/loadtestdata", tmp.Name())

	fmt.Println("=== 加载项目骨架 ===")
	run("go", "run", "./cmd/loadtestdata", filepath.Join(root, "database/test-data/power-grid-projects.sql"))

	fmt.Println("=== 加载全链路单据 ===")
	run("go", "run", "./cmd/loadtestdata", filepath.Join(root, "database/test-data/power-grid-full-chain.sql"))

	if os.Getenv("SKIP_VS_BASELINE") != "1" {
		fmt.Println("=== 加载 VS 视频监控物料 ===")
		run("go", "run", "./cmd/loadtestdata", filepath.Join(root, "database/test-data/power-grid-vs-materials.sql"))
		fmt.Println("=== 加载 VS BOM ===")
		run("go", "run", "./cmd/loadtestdata", filepath.Join(root, "database/test-data/power-grid-vs-bom.sql"))
		fmt.Println("=== 加载 VS 项目骨架 ===")
		run("go", "run", "./cmd/loadtestdata", filepath.Join(root, "database/test-data/power-grid-vs-projects.sql"))
		fmt.Println("=== 加载 VS 全链路单据 ===")
		run("go", "run", "./cmd/loadtestdata", filepath.Join(root, "database/test-data/power-grid-vs-full-chain.sql"))
	}

	fmt.Println("=== 执行迁移 000024 ===")
	run("go", "run", "./cmd/runmigration024")

	fmt.Println("=== 验证 ===")
	run("go", "run", "./cmd/pwrverify")
}

func run(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "命令失败: %v %v: %v\n", name, args, err)
		os.Exit(1)
	}
}
