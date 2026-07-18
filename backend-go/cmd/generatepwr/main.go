// 电力电网智能化项目全链路测试数据生成器
// 生成 10 个项目 × 3 种流程线 × 九步工序合规单据/追溯/报告数据
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/testdata/pwrids"
)

const adminUser = "00000000-0000-0000-0000-000000000001"

var (
	productID = "20000000-0000-0000-0000-000000000001"
	matShell  = "10000000-0000-0000-0000-000000000001"
	matPCB    = "10000000-0000-0000-0000-000000000002"
	matScrew  = "10000000-0000-0000-0000-000000000003"
	whRaw     = "550e8400-e29b-41d4-a716-446655440011"
	whFG      = "550e8400-e29b-41d4-a716-446655440012"
)

type pwrProject struct {
	Num          int
	ID           string
	Code         string
	Name         string
	Customer     string
	CustomerCode string
	CustomerID   string
	FlowLine     string
	Status       string
	Stage        string
	BatchID      string
	LotNo        string
	CorrID       string
	Material     string
	Qty          int
	Unit         string
	UnitPrice    float64
	VSType       string // video_surveillance | substation_auto | ...
	VsProgress   int    // 视频监控施工进度 0~100（仅 VS 项目）
}

func main() {
	baseline := flag.String("baseline", "legacy", "数据基线：legacy（101~110）| vs（201~210 视频监控专版）")
	out := flag.String("out", "", "全链路 SQL 输出路径（默认随 baseline 变化）")
	projectsOut := flag.String("projects-out", "", "项目/批次骨架 SQL 输出路径（默认随 baseline 变化）")
	flag.Parse()

	var projects []pwrProject
	var chainHeader, chainFooter func() string
	var writeProjects func(*strings.Builder, []pwrProject)

	switch *baseline {
	case "vs":
		if *out == "" {
			*out = "../database/test-data/power-grid-vs-full-chain.sql"
		}
		if *projectsOut == "" {
			*projectsOut = "../database/test-data/power-grid-vs-projects.sql"
		}
		projects = defineVSProjects()
		chainHeader = headerSQLVS
		chainFooter = footerSQLVS
		writeProjects = writeProjectsSQLVS
	default:
		if *out == "" {
			*out = "../database/test-data/power-grid-full-chain.sql"
		}
		if *projectsOut == "" {
			*projectsOut = "../database/test-data/power-grid-projects.sql"
		}
		projects = defineProjects()
		chainHeader = headerSQL
		chainFooter = footerSQL
		writeProjects = writeProjectsSQL
	}

	var chain strings.Builder
	chain.WriteString(chainHeader())
	for _, p := range projects {
		writeProjectChain(&chain, p)
	}
	chain.WriteString(chainFooter())

	if err := writeFile(*out, chain.String()); err != nil {
		fmt.Fprintf(os.Stderr, "写入全链路 SQL 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("已生成 %s（%d 字节，%d 个项目全链路数据，baseline=%s）\n", *out, chain.Len(), len(projects), *baseline)

	var proj strings.Builder
	writeProjects(&proj, projects)
	if err := writeFile(*projectsOut, proj.String()); err != nil {
		fmt.Fprintf(os.Stderr, "写入项目骨架 SQL 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("已生成 %s（%d 字节，项目/批次骨架，baseline=%s）\n", *projectsOut, proj.Len(), *baseline)
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func defineProjects() []pwrProject {
	mk := func(n int, code, name, customer, custCode, custID, flow, status, stage, material string, qty int, unit string, price float64) pwrProject {
		batchID := pwrids.Bat(n)
		lotNo := fmt.Sprintf("LOT-PWR-2026-%03d-001", n)
		if n == 103 {
			batchID = pwrids.BatMerge()
			lotNo = "LOT-PWR-MERGE-001"
		}
		return pwrProject{
			Num: n, ID: pwrids.Proj(n), Code: code, Name: name,
			Customer: customer, CustomerCode: custCode, CustomerID: custID,
			FlowLine: flow, Status: status, Stage: stage,
			BatchID: batchID, LotNo: lotNo, CorrID: pwrids.Corr(n),
			Material: material, Qty: qty, Unit: unit, UnitPrice: price,
		}
	}
	return []pwrProject{
		mk(101, "PWR-2026-101", "华东电网500kV变电站智能化改造一期", "华东电网有限公司", "CUST-HD", "d1000001-0000-0000-0000-000000000001", "standard", "executing", "procurement", "500kV变电站智能监控终端", 50, "pcs", 28000),
		mk(102, "PWR-2026-102", "华北电网220kV配电站数字化升级工程", "华北电力集团", "CUST-HB", "d1000001-0000-0000-0000-000000000002", "standard", "executing", "production", "220kV配电站数字化控制柜", 20, "set", 45000),
		mk(103, "PWR-2026-103", "南方电网110kV智能调度系统建设项目", "南方电网股份有限公司", "CUST-NF", "d1000001-0000-0000-0000-000000000003", "standard", "executing", "quality", "智能调度与数字孪生共享服务器", 12, "set", 120000),
		mk(104, "PWR-2026-104", "西北电网330kV输电线路在线监测改造", "西北电网公司", "CUST-XB", "d1000001-0000-0000-0000-000000000004", "direct-ship", "executing", "outbound", "330kV输电线路在线监测装置", 100, "pcs", 3500),
		mk(105, "PWR-2026-105", "华中电网特高压直流控制保护系统升级", "华中电网有限公司", "CUST-HZ", "d1000001-0000-0000-0000-000000000005", "standard", "delivering", "shipping", "特高压直流控制保护装置", 5, "set", 380000),
		mk(106, "PWR-2026-106", "东北电网66kV变电站综合自动化改造", "东北电力股份有限公司", "CUST-DB", "d1000001-0000-0000-0000-000000000006", "direct-ship", "delivering", "delivery-receipt", "66kV变电站自动化控制单元", 30, "pcs", 18000),
		mk(107, "PWR-2026-107", "西南电网配电网智能终端部署工程", "西南电网集团", "CUST-XN", "d1000001-0000-0000-0000-000000000007", "service-only", "delivering", "installation", "配电网智能采集终端", 200, "pcs", 1200),
		mk(108, "PWR-2026-108", "华东电网储能电站智能运维系统建设", "华东电网有限公司", "CUST-HD", "d1000001-0000-0000-0000-000000000001", "standard", "delivering", "acceptance", "储能电站智能运维监控柜", 15, "set", 52000),
		mk(109, "PWR-2026-109", "华北电网新能源接入控制系统建设", "华北电力集团", "CUST-HB", "d1000001-0000-0000-0000-000000000002", "standard", "completed", "assets", "新能源接入控制保护系统", 8, "set", 185000),
		mk(110, "PWR-2026-110", "南方电网数字孪生平台建设项目", "南方电网股份有限公司", "CUST-NF", "d1000001-0000-0000-0000-000000000003", "service-only", "delivering", "acceptance", "数字孪生平台服务器集群", 1, "set", 980000),
	}
}

// defineVSProjects 优化02 V6.0 视频监控专项联调基线（PWR-2026-201~210）
func defineVSProjects() []pwrProject {
	mk := func(n int, code, name, customer, custCode, custID, flow, status, stage, material string, qty int, unit string, price float64, vsType string, vsProgress int) pwrProject {
		return pwrProject{
			Num: n, ID: pwrids.Proj(n), Code: code, Name: name,
			Customer: customer, CustomerCode: custCode, CustomerID: custID,
			FlowLine: flow, Status: status, Stage: stage,
			BatchID: pwrids.Bat(n), LotNo: fmt.Sprintf("LOT-PWR-2026-%03d-001", n),
			CorrID: pwrids.Corr(n), Material: material, Qty: qty, Unit: unit, UnitPrice: price,
			VSType: vsType, VsProgress: vsProgress,
		}
	}
	return []pwrProject{
		mk(201, "PWR-2026-201", "110kV某变电站视频监控系统建设项目", "华东电网有限公司", "CUST-HD", "d1000001-0000-0000-0000-000000000001", "standard", "planning", "procurement", "110kV变电站视频监控系统", 1, "set", 850000, "video_surveillance", 10),
		mk(202, "PWR-2026-202", "某220kV变电站智能辅助监控系统改造项目", "华北电力集团", "CUST-HB", "d1000001-0000-0000-0000-000000000002", "standard", "executing", "production", "220kV变电站智能辅助监控系统", 1, "set", 1280000, "video_surveillance", 30),
		mk(203, "PWR-2026-203", "某30万千瓦光伏电站视频监控系统采购及安装项目", "南方电网股份有限公司", "CUST-NF", "d1000001-0000-0000-0000-000000000003", "direct-ship", "executing", "quality_final", "光伏电站视频监控系统", 1, "set", 980000, "video_surveillance", 40),
		mk(204, "PWR-2026-204", "某输电线路视频在线监测装置部署项目", "西北电网公司", "CUST-XB", "d1000001-0000-0000-0000-000000000004", "direct-ship", "delivering", "shipping", "输电线路视频在线监测装置", 10, "set", 45000, "video_surveillance", 60),
		mk(205, "PWR-2026-205", "某配电房视频监控全覆盖建设项目", "西南电网集团", "CUST-XN", "d1000001-0000-0000-0000-000000000007", "service-only", "delivering", "installation", "配电房视频监控系统", 1, "set", 280000, "video_surveillance", 70),
		mk(206, "PWR-2026-206", "某110kV变电站综合自动化系统改造", "华中电网有限公司", "CUST-HZ", "d1000001-0000-0000-0000-000000000005", "standard", "delivering", "acceptance", "110kV变电站综合自动化系统", 1, "set", 620000, "substation_auto", 0),
		mk(207, "PWR-2026-207", "某配电网自动化终端建设项目", "东北电力股份有限公司", "CUST-DB", "d1000001-0000-0000-0000-000000000006", "standard", "delivering", "delivery-receipt", "配电网自动化终端", 50, "set", 8500, "distribution_auto", 0),
		mk(208, "PWR-2026-208", "某智能电表集抄系统建设项目", "华东电网有限公司", "CUST-HD", "d1000001-0000-0000-0000-000000000001", "direct-ship", "completed", "assets", "智能电表集抄系统", 1, "set", 320000, "meter_collection", 0),
		mk(209, "PWR-2026-209", "某新能源储能并网监控系统项目", "华北电力集团", "CUST-HB", "d1000001-0000-0000-0000-000000000002", "standard", "executing", "quality_incoming", "新能源储能并网监控系统", 1, "set", 750000, "energy_storage", 0),
		mk(210, "PWR-2026-210", "某电力调度数据网建设项目", "南方电网股份有限公司", "CUST-NF", "d1000001-0000-0000-0000-000000000003", "direct-ship", "executing", "outbound", "电力调度数据网设备", 1, "set", 560000, "dispatch_network", 0),
	}
}

func stagesForFlowVS(flow string) []string {
	switch flow {
	case "direct-ship":
		return []string{"procurement", "quality_incoming", "outbound", "shipping", "installation", "acceptance", "delivery-receipt", "assets"}
	case "service-only":
		return []string{"installation", "acceptance", "delivery-receipt", "assets"}
	default:
		return []string{"procurement", "quality_incoming", "production", "quality_final", "outbound", "shipping", "installation", "acceptance", "delivery-receipt", "assets"}
	}
}

func isVSBaseline(p pwrProject) bool { return p.Num >= 201 && p.Num <= 210 }

func stagesForFlow(flow string) []string {
	switch flow {
	case "direct-ship":
		return []string{"procurement", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"}
	case "service-only":
		return []string{"installation", "acceptance", "assets"}
	default:
		return []string{"procurement", "production", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"}
	}
}

func stageIndex(stages []string, target string) int {
	for i, s := range stages {
		if s == target {
			return i
		}
	}
	return len(stages) - 1
}

// pwrUUID 生成合法 UUID（kind 区分实体类型，n 为项目编号 101-110）
func pwrUUID(kind int, n int) string {
	return fmt.Sprintf("b2%02d%04d-0000-4000-8000-%012d", kind, n, n)
}

func headerSQL() string {
	return `-- ============================================================
-- 电力电网智能化项目全链路测试数据（自动生成）
-- 10 项目 × 标准/直发/纯服务 三种流程 × 九步工序合规单据
-- 前置：先执行 power-grid-projects.sql 加载项目/批次骨架
-- 用法：go run ./cmd/loadtestdata database/test-data/power-grid-full-chain.sql
-- ============================================================

SET @admin = '` + adminUser + `';
SET @product = (SELECT id FROM products WHERE code = 'PRD-001' LIMIT 1);
SET @mat_shell = (SELECT id FROM materials WHERE code = 'MAT-002' LIMIT 1);
SET @mat_pcb = (SELECT id FROM materials WHERE code = 'MAT-001' LIMIT 1);
SET @wh_raw = (SELECT id FROM warehouses WHERE code IN ('RAW','WH-A') LIMIT 1);
SET @wh_fg = (SELECT id FROM warehouses WHERE code IN ('FG','WH-B') LIMIT 1);
SET @sup1 = (SELECT id FROM suppliers WHERE code IN ('SUP-001','SUP001','SUP-DEMO-001') LIMIT 1);
SET @sup2 = (SELECT id FROM suppliers WHERE code IN ('SUP-002','SUP002') LIMIT 1);

-- 电力行业客户主数据
INSERT IGNORE INTO customers (id, code, name, contact_name, contact_phone, address) VALUES
('d1000001-0000-0000-0000-000000000001', 'CUST-HD', '华东电网有限公司', '陈主任', '021-58000001', '上海市浦东新区'),
('d1000001-0000-0000-0000-000000000002', 'CUST-HB', '华北电力集团', '刘经理', '010-68000002', '北京市西城区'),
('d1000001-0000-0000-0000-000000000003', 'CUST-NF', '南方电网股份有限公司', '黄工', '020-38000003', '广州市天河区'),
('d1000001-0000-0000-0000-000000000004', 'CUST-XB', '西北电网公司', '马主管', '029-88000004', '西安市高新区'),
('d1000001-0000-0000-0000-000000000005', 'CUST-HZ', '华中电网有限公司', '周总', '027-66000005', '武汉市武昌区'),
('d1000001-0000-0000-0000-000000000006', 'CUST-DB', '东北电力股份有限公司', '孙经理', '024-22800006', '沈阳市和平区'),
('d1000001-0000-0000-0000-000000000007', 'CUST-XN', '西南电网集团', '何工', '028-85000007', '成都市武侯区');

-- 清理旧 PWR 全链路业务数据（保留项目/批次骨架）
DELETE FROM payments WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_no LIKE 'INV-PWR-%');
DELETE FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%');
DELETE FROM delivery_confirmations WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%');
DELETE FROM work_reports WHERE order_id IN (SELECT id FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%');
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'IT-PWR-%' OR id LIKE 'b2%';
DELETE FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-%';
DELETE FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-%';
DELETE FROM field_documents WHERE field_doc_no LIKE 'DR-PWR-%' OR field_doc_no LIKE 'INS-PWR-%' OR field_doc_no LIKE 'ACC-PWR-%' OR field_doc_no LIKE 'AST-PWR-%';
DELETE FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%';
DELETE FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%';
DELETE FROM purchase_order_items WHERE order_id IN (SELECT id FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%');
DELETE FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%';
DELETE FROM sales_order_items WHERE order_id IN (SELECT id FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%');
DELETE FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%';
DELETE FROM contracts WHERE contract_no LIKE 'CON-PWR-%';
DELETE FROM invoices WHERE invoice_no LIKE 'INV-PWR-%';
DELETE FROM traceability_events WHERE correlation_id IN (
  SELECT root_correlation_id FROM projects WHERE code LIKE 'PWR-2026-%'
) AND event_type IN ('project_created','stage_advanced','contract_signed');

`
}

func footerSQL() string {
	return `
-- 验证统计
SELECT 'PWR全链路-合同' AS metric, COUNT(*) AS cnt FROM contracts WHERE contract_no LIKE 'CON-PWR-%'
UNION ALL SELECT 'PWR全链路-采购单', COUNT(*) FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%'
UNION ALL SELECT 'PWR全链路-生产单', COUNT(*) FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%'
UNION ALL SELECT 'PWR全链路-质检单', COUNT(*) FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-%'
UNION ALL SELECT 'PWR全链路-出库单', COUNT(*) FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-%'
UNION ALL SELECT 'PWR全链路-发货单', COUNT(*) FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%'
UNION ALL SELECT 'PWR全链路-现场单', COUNT(*) FROM field_documents WHERE field_doc_no LIKE '%-PWR-%'
UNION ALL SELECT 'PWR全链路-发票', COUNT(*) FROM invoices WHERE invoice_no LIKE 'INV-PWR-%'
UNION ALL SELECT 'PWR全链路-追溯事件', COUNT(*) FROM traceability_events WHERE id LIKE 'b2%';

SELECT '电力全链路数据生成完成' AS message, 10 AS projects, 'standard/direct-ship/service-only' AS flow_lines;
`
}

func writeProjectChain(b *strings.Builder, p pwrProject) {
	n := p.Num
	prefix := fmt.Sprintf("PWR-%03d", n)
	stages := stagesForFlow(p.FlowLine)
	if isVSBaseline(p) {
		stages = stagesForFlowVS(p.FlowLine)
	}
	idx := stageIndex(stages, p.Stage)
	totalAmount := float64(p.Qty) * p.UnitPrice

	ids := struct {
		contract, sales, salesItem, po, poi, prd, iqc, fqc, outbound, ship, st1, st2, inv, pay, apr1, apr2, dc string
		dr, ins, acc, ast                                                                                  string
		te1, te2, te3, itIn, itOut, wr1                                                                      string
	}{
		contract:  pwrUUID(1, n),
		sales:     pwrUUID(2, n),
		salesItem: pwrUUID(3, n),
		po:        pwrUUID(4, n),
		poi:       pwrUUID(5, n),
		prd:       pwrUUID(6, n),
		iqc:       pwrUUID(7, n),
		fqc:       pwrUUID(8, n),
		outbound:  pwrUUID(9, n),
		ship:      pwrUUID(10, n),
		st1:       pwrUUID(11, n),
		st2:       pwrUUID(12, n),
		inv:       pwrUUID(13, n),
		pay:       pwrUUID(14, n),
		apr1:      pwrUUID(15, n),
		apr2:      pwrUUID(16, n),
		dc:        pwrUUID(17, n),
		dr:        pwrUUID(18, n),
		ins:       pwrUUID(19, n),
		acc:       pwrUUID(20, n),
		ast:       pwrUUID(21, n),
		te1:       pwrUUID(91, n),
		te2:       pwrUUID(92, n),
		te3:       pwrUUID(93, n),
		itIn:      pwrUUID(81, n),
		itOut:     pwrUUID(82, n),
		wr1:       pwrUUID(83, n),
	}

	fmt.Fprintf(b, "\n-- ========== %s %s [%s / %s] ==========\n", p.Code, p.Name, p.FlowLine, p.Stage)

	// 合同 + 销售（所有项目均有）
	contractStatus := "executing"
	if p.Status == "completed" {
		contractStatus = "completed"
	}
	fmt.Fprintf(b, `INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('%s', 'CON-%s', '%s供货合同', 'sales', 'execution', 'project', '%s', '%s', 'customer', '%s', '%s', '%s', %.2f, 'CNY', '%s', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
`, ids.contract, prefix, p.Name, p.ID, p.CorrID, p.CustomerID, esc(p.Customer), p.ID, totalAmount, contractStatus)

	salesStatus := "confirmed"
	if idx >= stageIndex(stages, "shipping") {
		salesStatus = "shipped"
	}
	if p.Status == "completed" {
		salesStatus = "closed"
	}
	fmt.Fprintf(b, `INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('%s', 'SO-%s', '%s', '%s', '%s', '%s', '%s', %.2f, 'CNY', '%s销售订单', @admin, NOW(3));
`, ids.sales, prefix, p.CustomerID, p.ID, p.BatchID, p.CorrID, salesStatus, totalAmount, p.Code)
	fmt.Fprintf(b, `INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('%s', '%s', @product, %d, %.2f, %.2f);
`, ids.salesItem, ids.sales, p.Qty, p.UnitPrice, totalAmount)

	hasProc := containsStage(stages, "procurement") && idx >= stageIndex(stages, "procurement")
	hasProd := containsStage(stages, "production") && idx >= stageIndex(stages, "production")
	hasQual := containsStage(stages, "quality") && idx >= stageIndex(stages, "quality")
	hasIQC := isVSBaseline(p) && containsStage(stages, "quality_incoming") && idx >= stageIndex(stages, "quality_incoming")
	hasFQC := isVSBaseline(p) && containsStage(stages, "quality_final") && idx >= stageIndex(stages, "quality_final")
	hasOut := containsStage(stages, "outbound") && idx >= stageIndex(stages, "outbound")
	hasShip := containsStage(stages, "shipping") && idx >= stageIndex(stages, "shipping")
	hasDR := containsStage(stages, "delivery-receipt") && idx >= stageIndex(stages, "delivery-receipt")
	hasIns := containsStage(stages, "installation") && idx >= stageIndex(stages, "installation")
	hasAcc := containsStage(stages, "acceptance") && idx >= stageIndex(stages, "acceptance")
	hasAst := containsStage(stages, "assets") && idx >= stageIndex(stages, "assets")

	supplier := "@sup1"
	if n%2 == 0 {
		supplier = "@sup2"
	}

	if hasProc {
		poStatus := poStatusFor(idx, stages)
		poAmount := totalAmount * 0.35
		fmt.Fprintf(b, `INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('%s', 'PO-%s', %s, '%s', '%s', '%s', '%s', '2026-02-01', '2026-02-28', %.2f, 'CNY', '%s元器件采购', @admin, NOW(3));
`, ids.po, prefix, supplier, p.ID, p.BatchID, p.CorrID, poStatus, poAmount, p.Material)
		fmt.Fprintf(b, `INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('%s', '%s', @mat_pcb, %d, %.2f, %.2f, '%s');
`, ids.poi, ids.po, p.Qty, p.UnitPrice*0.35, poAmount, p.LotNo)

		insertIQC := (poStatus == "received" || poStatus == "closed") && (!isVSBaseline(p) || hasIQC)
		if insertIQC {
			fmt.Fprintf(b, `INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('%s', 'QI-%s-IQC', 'IQC', 'purchase_order', '%s', '%s', '%s', '%s', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-%s-IQC.html', '/reports/QI-%s-IQC.pdf', '来料检验合格', NOW(3));
`, ids.iqc, prefix, ids.po, p.ID, p.BatchID, p.CorrID, prefix, prefix)
			fmt.Fprintf(b, `INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('%s', 'IT-PWR-%03d-IN', @mat_pcb, @wh_raw, '%s', 'receipt', %d, 'purchase_order', '%s', 'PO-%s', @admin, '2026-02-15 14:00:00');
`, ids.itIn, n, p.LotNo, p.Qty, ids.po, prefix)
		}
	}

	if hasProd {
		prdStatus := "in_progress"
		actualQty := p.Qty * 70 / 100
		if idx > stageIndex(stages, "production") {
			prdStatus = "completed"
			actualQty = p.Qty
		}
		fmt.Fprintf(b, `INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('%s', 'PRD-%s', @product, '%s', '%s', '%s', '%s', %d, %d, '2026-03-01', '2026-04-15', '%s生产制造', @admin, NOW(3));
`, ids.prd, prefix, p.CorrID, p.ID, p.BatchID, prdStatus, p.Qty, actualQty, p.Material)
		if prdStatus == "completed" || prdStatus == "in_progress" {
			fmt.Fprintf(b, `INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('%s', '%s', 1, %d, '首道工序完成', @admin, '2026-03-10');
`, ids.wr1, ids.prd, actualQty/2+1)
		}
	}

	if hasQual || hasFQC {
		fqcSource := ids.prd
		fqcSourceType := "production_order"
		if p.FlowLine == "direct-ship" || (isVSBaseline(p) && !containsStage(stages, "production")) {
			fqcSource = ids.po
			fqcSourceType = "purchase_order"
		}
		fqcRemark := "成品检验合格"
		if p.VSType == "video_surveillance" {
			fqcRemark = "视频监控系统成品检验合格（含图像质量测试）"
		}
		fmt.Fprintf(b, `INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('%s', 'QI-%s-FQC', 'FQC', '%s', '%s', '%s', '%s', '%s', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-%s-FQC.html', '/reports/QI-%s-FQC.pdf', '%s', NOW(3));
`, ids.fqc, prefix, fqcSourceType, fqcSource, p.ID, p.BatchID, p.CorrID, prefix, prefix, esc(fqcRemark))
	}

	if hasOut {
		outStatus := "draft"
		if idx > stageIndex(stages, "outbound") {
			outStatus = "confirmed"
		}
		fmt.Fprintf(b, `INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('%s', 'OUT-%s', '%s', '%s', '%s', @mat_pcb, @wh_fg, %d, '%s', '%s', '%s成品出库', @admin, NOW(3));
`, ids.outbound, prefix, p.ID, p.BatchID, p.CorrID, p.Qty, p.LotNo, outStatus, p.Material)
		if outStatus == "confirmed" {
			fmt.Fprintf(b, `INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('%s', 'IT-PWR-%03d-OUT', @mat_pcb, @wh_fg, '%s', 'issue', %d, 'outbound_order', '%s', 'OUT-%s', @admin, '2026-04-10 09:00:00');
`, ids.itOut, n, p.LotNo, p.Qty, ids.outbound, prefix)
		}
	}

	if hasShip {
		shipStatus := "shipped"
		if idx >= stageIndex(stages, "delivery-receipt") {
			shipStatus = "delivered"
		}
		fmt.Fprintf(b, `INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('%s', 'SHIP-%s', '%s', '%s', '%s', '%s', '国网物流', 'GW%s2026', '%s', '2026-04-20 08:00:00', '2026-04-25', %s, @admin, NOW(3));
`, ids.ship, prefix, ids.sales, p.ID, p.BatchID, p.CorrID, prefix, shipStatus, nullOrDate(shipStatus == "delivered"))
		fmt.Fprintf(b, `INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('%s', '%s', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('%s', '%s', '%s', '客户现场', '%s', %s);
`, ids.st1, ids.ship, ids.st2, ids.ship, trackStatus(shipStatus), trackDesc(shipStatus), nullOrDate(shipStatus == "delivered"))
		if shipStatus == "delivered" {
			fmt.Fprintf(b, `INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES ('%s', '%s', '现场签收员', '2026-04-25 10:30:00', '货物完好签收', NOW(3));
`, ids.dc, ids.ship)
		}
	}

	if hasDR {
		drStatus := "draft"
		if idx > stageIndex(stages, "delivery-receipt") {
			drStatus = "confirmed"
		}
		drExt := fieldExt("delivery_receipt", p, p.Qty)
		fmt.Fprintf(b, `INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('%s', 'delivery_receipt', 'DR-%s', '%s', '%s', '%s', '%s', %s, '现场签收单', @admin, NOW(3));
`, ids.dr, prefix, p.ID, p.BatchID, p.CorrID, drStatus, drExt)
	}

	if hasIns {
		insStatus := "in_progress"
		if idx > stageIndex(stages, "installation") {
			insStatus = "completed"
		}
		insExt := fieldExt("installation", p, p.Qty)
		fmt.Fprintf(b, `INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('%s', 'installation', 'INS-%s', '%s', '%s', '%s', '%s', %s, '安装调试记录', @admin, NOW(3));
`, ids.ins, prefix, p.ID, p.BatchID, p.CorrID, insStatus, insExt)
	}

	if hasAcc {
		accStatus := "pending"
		if idx > stageIndex(stages, "acceptance") {
			accStatus = "passed"
		}
		accExt := fieldExt("acceptance", p, p.Qty)
		fmt.Fprintf(b, `INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('%s', 'acceptance', 'ACC-%s', '%s', '%s', '%s', '%s', %s, '验收报告', @admin, NOW(3));
`, ids.acc, prefix, p.ID, p.BatchID, p.CorrID, accStatus, accExt)
	}

	if hasAst {
		astExt := fieldExt("asset", p, p.Qty)
		fmt.Fprintf(b, `INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('%s', 'asset', 'AST-%s', '%s', '%s', '%s', 'active', %s, '资产登记', @admin, NOW(3));
`, ids.ast, prefix, p.ID, p.BatchID, p.CorrID, astExt)
	}

	invStatus := "draft"
	if hasShip {
		invStatus = "issued"
	}
	if p.Status == "completed" {
		invStatus = "paid"
	}
	fmt.Fprintf(b, `INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('%s', 'INV-%s', 'sales', 'sales_order', '%s', '%s', '%s', '%s', '%s', %.2f, %.2f, 'CNY', '%s', '2026-04-26', '2026-05-26', @admin, NOW(3));
`, ids.inv, prefix, ids.sales, p.ID, p.BatchID, p.CorrID, p.CustomerID, totalAmount, totalAmount*0.13, invStatus)

	if invStatus == "paid" {
		fmt.Fprintf(b, `INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES ('%s', 'PAY-%s', '%s', %.2f, 'bank_transfer', '2026-05-10 14:00:00', '项目全款到账', @admin, NOW(3));
`, ids.pay, prefix, ids.inv, totalAmount*1.13)
	}

	evtData1, _ := json.Marshal(map[string]interface{}{"code": p.Code, "name": p.Name, "flow_line": p.FlowLine})
	evtData2, _ := json.Marshal(map[string]interface{}{"stage": p.Stage, "status": p.Status, "lot_no": p.LotNo})
	evtData3, _ := json.Marshal(map[string]interface{}{"amount": totalAmount, "customer": p.Customer})
	fmt.Fprintf(b, `INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('%s', '%s', 'project_created', 'project', '%s', '%s', '%s', @admin, '2026-01-05 09:00:00'),
('%s', '%s', 'stage_advanced', 'goods_batch', '%s', '%s', '%s', @admin, '2026-03-01 10:00:00'),
('%s', '%s', 'contract_signed', 'contract', '%s', '%s', '%s', @admin, '2026-01-10 11:00:00');
`, ids.te1, ids.te1, p.ID, p.CorrID, escJSON(string(evtData1)),
		ids.te2, ids.te2, p.BatchID, p.CorrID, escJSON(string(evtData2)),
		ids.te3, ids.te3, ids.contract, p.CorrID, escJSON(string(evtData3)))
}

func writeProjectsSQL(b *strings.Builder, projects []pwrProject) {
	b.WriteString(`-- ============================================================
-- 电力电网智能化项目测试数据（短 ID，自动生成）
-- 用法：go run ./cmd/loadtestdata ../database/test-data/power-grid-projects.sql
-- ============================================================
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

DELETE FROM batch_lineage_events WHERE batch_id IN (SELECT id FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%');
DELETE FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%';
DELETE FROM project_relations WHERE source_project_id IN (SELECT id FROM projects WHERE code LIKE 'PWR-2026-%');
DELETE FROM projects WHERE code LIKE 'PWR-2026-%';

`)

	batchStage := map[int]string{
		101: "procurement", 102: "production", 103: "quality", 104: "outbound",
		105: "shipping", 106: "delivery-receipt", 107: "installation",
		108: "acceptance", 109: "assets", 110: "acceptance",
	}

	for _, p := range projects {
		fmt.Fprintf(b, "SET @p%d_id = '%s';\n", p.Num, p.ID)
		fmt.Fprintf(b, "SET @p%d_corr = '%s';\n", p.Num, p.CorrID)
		fmt.Fprintf(b, `INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p%d_id, '%s', '%s', '%s', '%s', '%s', '%s', @p%d_corr, NOW(3), NOW(3));

`, p.Num, p.Code, esc(p.Name), esc(p.Customer), p.FlowLine, p.Status, p.Stage, p.Num)
	}

	p101 := pwrids.Proj(101)
	fmt.Fprintf(b, `INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, created_at, updated_at)
VALUES ('%s', 'PWR-2026-111', '华东电网储能电站二期扩建', '华东电网有限公司', 'standard', 'planning', 'procurement', '%s', '%s', NOW(3), NOW(3));

`, pwrids.ChildProj(), pwrids.Corr(111), p101)

	fmt.Fprintf(b, `INSERT INTO project_relations (id, source_project_id, target_project_id, relation_type, remark, created_at) VALUES
('f1000001-0000-0000-0000-000000000001', '%s', '%s', 'dependency', '智能调度系统为数字孪生平台提供数据支撑', NOW(3)),
('f1000001-0000-0000-0000-000000000002', '%s', '%s', 'related', '特高压系统与新能源接入系统协同运行', NOW(3));

`, pwrids.Proj(103), pwrids.Proj(110), pwrids.Proj(105), pwrids.Proj(109))

	for _, p := range projects {
		if p.Num == 103 {
			continue
		}
		stage := batchStage[p.Num]
		fmt.Fprintf(b, "SET @b%d_id = '%s';\n", p.Num, pwrids.Bat(p.Num))
		fmt.Fprintf(b, `INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b%d_id, '%s', @p%d_id, '%s', %d, '%s', '%s', 'active', '%s', @p%d_corr, NOW(3), NOW(3));

`, p.Num, p.LotNo, p.Num, esc(p.Material), p.Qty, p.Unit, p.FlowLine, stage, p.Num)
	}

	b1, splitA, splitB := pwrids.Bat(101), pwrids.BatSplitA(), pwrids.BatSplitB()
	fmt.Fprintf(b, `INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, created_at, updated_at) VALUES
('%s', 'LOT-PWR-2026-101-001-A', @p101_id, '500kV变电站智能监控终端-A区', 30, 'pcs', 'standard', 'active', 'production', '%s', '%s', NOW(3), NOW(3)),
('%s', 'LOT-PWR-2026-101-001-B', @p101_id, '500kV变电站智能监控终端-B区', 20, 'pcs', 'standard', 'active', 'quality', '%s', '%s', NOW(3), NOW(3));
UPDATE goods_batches SET lifecycle = 'split' WHERE id = '%s';
INSERT INTO batch_lineage_events (id, batch_id, event_type, source_ids, target_batch_id, stage, remark, created_at)
VALUES ('%s', '%s', 'split', JSON_ARRAY('%s'), '%s', '', '变电站终端拆分为A区30台+B区20台', NOW(3));

`, splitA, pwrids.Corr(0x1a1), b1, splitB, pwrids.Corr(0x1b1), b1, b1, pwrids.Lineage(1), b1, b1, splitA)

	b3, b10, mergeID := pwrids.Bat(103), pwrids.Bat(110), pwrids.BatMerge()
	fmt.Fprintf(b, `INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, merged_from, remark, created_at, updated_at)
VALUES ('%s', 'LOT-PWR-MERGE-001', @p103_id, '智能调度与数字孪生共享服务器', 12, 'set', 'standard', 'active', 'quality', '%s', JSON_ARRAY('%s', '%s'), '调度系统与数字孪生平台服务器资源合并', NOW(3), NOW(3));
UPDATE goods_batches SET lifecycle = 'merged' WHERE id IN ('%s', '%s');
INSERT INTO batch_lineage_events (id, batch_id, event_type, source_ids, target_batch_id, stage, remark, created_at)
VALUES ('%s', '%s', 'merge', JSON_ARRAY('%s', '%s'), '%s', '', '调度系统与数字孪生平台服务器合并共享', NOW(3));

`, mergeID, pwrids.Corr(0xe01), b3, b10, b3, b10, pwrids.Lineage(2), mergeID, b3, b10, mergeID)

	fmt.Fprintf(b, `UPDATE projects SET status = 'executing', current_stage = 'quality' WHERE id = '%s';
UPDATE projects SET status = 'executing', current_stage = 'production' WHERE id = '%s';
UPDATE projects SET status = 'executing', current_stage = 'quality' WHERE id = '%s';
UPDATE projects SET status = 'executing', current_stage = 'outbound' WHERE id = '%s';
UPDATE projects SET status = 'delivering', current_stage = 'shipping' WHERE id = '%s';
UPDATE projects SET status = 'delivering', current_stage = 'delivery-receipt' WHERE id = '%s';
UPDATE projects SET status = 'delivering', current_stage = 'installation' WHERE id = '%s';
UPDATE projects SET status = 'delivering', current_stage = 'acceptance' WHERE id = '%s';
UPDATE projects SET status = 'completed', current_stage = 'assets' WHERE id = '%s';

SELECT 'PWR项目骨架导入完成' AS message, COUNT(*) AS project_count FROM projects WHERE code LIKE 'PWR-2026-%%';
SELECT 'PWR批次数量' AS message, COUNT(*) AS batch_count FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%%';
`, p101, pwrids.Proj(102), pwrids.Proj(103), pwrids.Proj(104), pwrids.Proj(105), pwrids.Proj(106), pwrids.Proj(107), pwrids.Proj(108), pwrids.Proj(109))
}

func headerSQLVS() string {
	return `-- ============================================================
-- 视频监控专项联调全链路数据（PWR-2026-201~210，优化02 V6.0）
-- 前置：power-grid-vs-materials.sql → power-grid-vs-projects.sql
-- 用法：go run ./cmd/loadtestdata database/test-data/power-grid-vs-full-chain.sql
-- ============================================================

SET @admin = '` + adminUser + `';
SET @product = (SELECT id FROM products WHERE code = 'PRD-001' LIMIT 1);
SET @mat_pcb = (SELECT id FROM materials WHERE code = 'MAT-001' LIMIT 1);
SET @mat_cam = (SELECT id FROM materials WHERE code = 'HW-A-CAM' LIMIT 1);
SET @mat_nvr = (SELECT id FROM materials WHERE code = 'HW-A-NVR' LIMIT 1);
SET @wh_raw = (SELECT id FROM warehouses WHERE code IN ('RAW','WH-A') LIMIT 1);
SET @wh_fg = (SELECT id FROM warehouses WHERE code IN ('FG','WH-B') LIMIT 1);
SET @sup1 = (SELECT id FROM suppliers WHERE code IN ('SUP-001','SUP001','SUP-DEMO-001') LIMIT 1);
SET @sup2 = (SELECT id FROM suppliers WHERE code IN ('SUP-002','SUP002') LIMIT 1);

-- 清理 VS 基线业务数据（不影响 PWR-2026-101~110）
DELETE FROM payments WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_no LIKE 'INV-PWR-20%');
DELETE FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%');
DELETE FROM delivery_confirmations WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%');
DELETE FROM work_reports WHERE order_id IN (SELECT id FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-20%');
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'IT-PWR-20%';
DELETE FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-20%';
DELETE FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-20%';
DELETE FROM field_documents WHERE field_doc_no LIKE '%-PWR-20%';
DELETE FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%';
DELETE FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-20%';
DELETE FROM purchase_order_items WHERE order_id IN (SELECT id FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-20%');
DELETE FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-20%';
DELETE FROM sales_order_items WHERE order_id IN (SELECT id FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-20%');
DELETE FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-20%';
DELETE FROM contracts WHERE contract_no LIKE 'CON-PWR-20%';
DELETE FROM invoices WHERE invoice_no LIKE 'INV-PWR-20%';
DELETE FROM traceability_events WHERE correlation_id IN (
  SELECT root_correlation_id FROM projects WHERE code LIKE 'PWR-2026-20%'
) AND event_type IN ('project_created','stage_advanced','contract_signed');

`
}

func footerSQLVS() string {
	return `
-- VS 基线验证统计
SELECT 'VS专项-合同' AS metric, COUNT(*) AS cnt FROM contracts WHERE contract_no LIKE 'CON-PWR-20%'
UNION ALL SELECT 'VS专项-采购单', COUNT(*) FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-20%'
UNION ALL SELECT 'VS专项-生产单', COUNT(*) FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-20%'
UNION ALL SELECT 'VS专项-质检单', COUNT(*) FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-20%'
UNION ALL SELECT 'VS专项-出库单', COUNT(*) FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-20%'
UNION ALL SELECT 'VS专项-发货单', COUNT(*) FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%'
UNION ALL SELECT 'VS专项-现场单', COUNT(*) FROM field_documents WHERE field_doc_no LIKE '%-PWR-20%'
UNION ALL SELECT 'VS专项-发票', COUNT(*) FROM invoices WHERE invoice_no LIKE 'INV-PWR-20%';

SELECT 'VS视频监控专项联调数据导入完成' AS message, 10 AS projects, 'PWR-2026-201~210' AS baseline;
`
}

func writeProjectsSQLVS(b *strings.Builder, projects []pwrProject) {
	b.WriteString(`-- ============================================================
-- 视频监控专项联调项目骨架（PWR-2026-201~210，优化02 V6.0）
-- 前置：power-grid-vs-materials.sql
-- 用法：go run ./cmd/loadtestdata ../database/test-data/power-grid-vs-projects.sql
-- ============================================================
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

DELETE FROM batch_lineage_events WHERE batch_id IN (SELECT id FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-2026-20%');
DELETE FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-2026-20%';
DELETE FROM project_relations WHERE source_project_id IN (SELECT id FROM projects WHERE code LIKE 'PWR-2026-20%');
DELETE FROM projects WHERE code LIKE 'PWR-2026-20%';

`)

	for _, p := range projects {
		remark := ""
		if p.VSType != "" {
			remark = fmt.Sprintf("project_type=%s", p.VSType)
			if p.VsProgress > 0 {
				remark += fmt.Sprintf(";vs_progress=%d", p.VsProgress)
			}
		}
		fmt.Fprintf(b, "SET @p%d_id = '%s';\n", p.Num, p.ID)
		fmt.Fprintf(b, "SET @p%d_corr = '%s';\n", p.Num, p.CorrID)
		if remark != "" {
			fmt.Fprintf(b, `INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p%d_id, '%s', '%s', '%s', '%s', '%s', '%s', @p%d_corr, '%s', NOW(3), NOW(3));

`, p.Num, p.Code, esc(p.Name), esc(p.Customer), p.FlowLine, p.Status, p.Stage, p.Num, esc(remark))
		} else {
			fmt.Fprintf(b, `INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p%d_id, '%s', '%s', '%s', '%s', '%s', '%s', @p%d_corr, NOW(3), NOW(3));

`, p.Num, p.Code, esc(p.Name), esc(p.Customer), p.FlowLine, p.Status, p.Stage, p.Num)
		}
	}

	for _, p := range projects {
		fmt.Fprintf(b, "SET @b%d_id = '%s';\n", p.Num, p.BatchID)
		fmt.Fprintf(b, `INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b%d_id, '%s', @p%d_id, '%s', %d, '%s', '%s', 'active', '%s', @p%d_corr, NOW(3), NOW(3));

`, p.Num, p.LotNo, p.Num, esc(p.Material), p.Qty, p.Unit, p.FlowLine, p.Stage, p.Num)
	}

	fmt.Fprintf(b, `SELECT 'VS项目骨架导入完成' AS message, COUNT(*) AS project_count FROM projects WHERE code LIKE 'PWR-2026-20%%';
SELECT 'VS批次数量' AS message, COUNT(*) AS batch_count FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-2026-20%%';
`)
}

func poStatusFor(idx int, stages []string) string {
	procIdx := stageIndex(stages, "procurement")
	if idx == procIdx {
		return "approved"
	}
	return "received"
}

func containsStage(stages []string, s string) bool {
	for _, x := range stages {
		if x == s {
			return true
		}
	}
	return false
}

func esc(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func escJSON(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func nullOrDate(delivered bool) string {
	if delivered {
		return "'2026-04-25 15:00:00'"
	}
	return "NULL"
}

func trackStatus(shipStatus string) string {
	if shipStatus == "delivered" {
		return "delivered"
	}
	return "in_transit"
}

func trackDesc(shipStatus string) string {
	if shipStatus == "delivered" {
		return "已送达客户现场"
	}
	return "运输途中"
}

func fieldExt(module string, p pwrProject, qty int) string {
	var m map[string]interface{}
	switch module {
	case "delivery_receipt":
		m = map[string]interface{}{
			"signer_name": "现场负责人", "received_qty": qty, "expected_qty": qty,
			"carrier": "国网物流", "transport_type": "陆运", "quality_status": "qualified",
			"shipment_no": fmt.Sprintf("SHIP-PWR-%03d", p.Num),
		}
	case "installation":
		m = map[string]interface{}{
			"technician": "张工", "location": p.Customer + "现场",
			"equipment_type": p.Material, "equipment_count": qty,
			"test_items": []string{"绝缘测试", "通信联调", "保护定值校验"},
			"debug_result": "正常",
		}
		if p.VSType == "video_surveillance" {
			m = map[string]interface{}{
				"technician": "李工", "location": p.Customer + "监控现场",
				"equipment_type": p.Material, "equipment_count": qty,
				"vs_sub_steps": []map[string]interface{}{
					{"code": "VS-1", "name": "现场勘察", "status": "completed", "progress": 100},
					{"code": "VS-2", "name": "基础施工", "status": "completed", "progress": 100},
					{"code": "VS-3", "name": "管线敷设", "status": "completed", "progress": 100},
					{"code": "VS-4", "name": "设备安装", "status": "in_progress", "progress": 70},
					{"code": "VS-5", "name": "系统调试", "status": "pending", "progress": 0},
				},
				"construction_progress": 70,
				"test_items": []string{"摄像机图像质量", "NVR录像回放", "云台控制", "报警联动"},
				"debug_result": "联调中",
				"sn_samples": []string{
					fmt.Sprintf("SN-CAM-PWR%03d-20260619-001", p.Num),
					fmt.Sprintf("SN-NVR-PWR%03d-20260619-001", p.Num),
				},
			}
		}
	case "acceptance":
		m = map[string]interface{}{
			"signoff_by": "业主代表", "acceptance_type": "竣工验收",
			"acceptance_score": 96, "pass_items": 18, "total_items": 20,
			"acceptance_items": []string{"功能测试", "性能测试", "安全测试", "文档移交"},
			"go_live_date": "2026-05-01",
		}
		if p.VSType == "video_surveillance" {
			m["acceptance_standard"] = "DL/T 283.3-2018"
			m["acceptance_items"] = []string{
				"设备安装检查", "实时监视", "录像回放", "报警联动",
				"云台控制", "图像质量", "存储功能", "文档移交",
			}
			m["vs_trial_run_hours"] = 72
			m["installation_checks"] = []map[string]interface{}{
				{"item": "球型摄像机安装", "location": "主变区东侧", "fix_method": "立杆3.8m", "wiring": "规范", "result": "合格"},
				{"item": "枪型摄像机安装", "location": "围墙周界", "fix_method": "立杆+支架", "wiring": "规范", "result": "合格"},
				{"item": "NVR机柜安装", "location": "通信机房", "fix_method": "19英寸机架", "wiring": "规范", "result": "合格"},
				{"item": "防雷接地", "location": "全部前端点位", "fix_method": "接地电阻≤4Ω", "wiring": "规范", "result": "合格"},
			}
			m["function_tests"] = []map[string]interface{}{
				{"item": "实时监视", "method": "平台预览全部摄像机", "expected": "画面正常无黑屏", "actual": "15路画面正常", "result": "合格"},
				{"item": "录像回放", "method": "随机抽取3路回放", "expected": "流畅无丢帧", "actual": "回放流畅", "result": "合格"},
				{"item": "报警联动", "method": "模拟移动侦测报警", "expected": "录像标记+弹窗", "actual": "联动正常", "result": "合格"},
				{"item": "云台控制", "method": "球机远程PTZ操作", "expected": "方向/变焦正常", "actual": "控制正常", "result": "合格"},
			}
			m["image_quality_tests"] = []map[string]interface{}{
				{"point": "主变区球机#1", "resolution": "≥200万像素", "color": "正常", "low_light": "星光级达标", "result": "合格"},
				{"point": "围墙枪机#3", "resolution": "≥200万像素", "color": "正常", "low_light": "红外补光正常", "result": "合格"},
				{"point": "大门枪机#5", "resolution": "≥200万像素", "color": "正常", "low_light": "宽动态正常", "result": "合格"},
			}
			m["storage_tests"] = []map[string]interface{}{
				{"item": "NVR本地存储", "duration": "≥90天", "policy": "循环覆盖", "playback": "流畅", "result": "合格"},
				{"item": "录像完整性", "duration": "72h试运行", "policy": "全时段", "playback": "无中断", "result": "合格"},
			}
		}
	case "asset":
		m = map[string]interface{}{
			"asset_name": p.Material, "asset_code": fmt.Sprintf("AST-%s", p.Code),
			"asset_value": float64(qty) * p.UnitPrice, "depreciation_years": 10,
			"depreciation_method": "straight_line",
			"warranty_start": "2026-05-01", "warranty_end": "2029-05-01",
		}
	}
	raw, _ := json.Marshal(m)
	return fmt.Sprintf("'%s'", escJSON(string(raw)))
}
