package main

import (
	"database/sql"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
)

const admin = "00000000-0000-0000-0000-000000000001"

type projectRow struct {
	ID, Code, Name, CustomerID, CorrID string
	No                                  int
}

type batchRow struct {
	ID, LotNo, MaterialName, Unit string
	Qty                           float64
}

func main() {
	db, err := sql.Open("mysql", dsn.Load())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	productID := mustFirst(db, "SELECT id FROM products ORDER BY created_at LIMIT 1")
	materialID := mustFirst(db, "SELECT id FROM materials ORDER BY created_at LIMIT 1")
	rawWh := mustFirst(db, "SELECT id FROM warehouses WHERE code IN ('RAW','WH-A') ORDER BY code LIMIT 1")
	fgWh := mustFirst(db, "SELECT id FROM warehouses WHERE code IN ('FG','WH-B') ORDER BY code LIMIT 1")
	if rawWh == "" {
		rawWh = mustFirst(db, "SELECT id FROM warehouses ORDER BY created_at LIMIT 1")
	}
	if fgWh == "" {
		fgWh = rawWh
	}
	supplierID := mustFirst(db, "SELECT id FROM suppliers ORDER BY created_at LIMIT 1")

	projects := loadProjects(db)
	if len(projects) == 0 {
		log.Fatal("未找到 PWR-2026 项目")
	}

	for _, p := range projects {
		n := p.No
		b := ensureBatch(db, p, n, materialID)
		amount := b.Qty * 10000
		if amount <= 0 {
			amount = 10000
		}
		custID := ensureCustomer(db, p.Name, n)
		exec(db, "UPDATE projects SET customer_id=? WHERE id=? AND (customer_id IS NULL OR customer_id='')", custID, p.ID)

		poID := upsertPurchase(db, p, b, n, supplierID, materialID, amount)
		prdID := upsertProduction(db, p, b, n, productID)
		soID := upsertSales(db, p, b, n, custID, productID, amount)
		upsertQuality(db, p, b, n, poID, prdID)
		outID := upsertOutbound(db, p, b, n, materialID, fgWh)
		shipID := upsertShipment(db, p, b, n, soID)
		upsertFieldDocs(db, p, b, n, shipID, amount)
		invID := upsertInvoicePayment(db, p, b, n, soID, custID, amount)
		upsertInventory(db, p, b, n, poID, prdID, outID, materialID, rawWh, fgWh)
		upsertTrace(db, p, b, n, poID, prdID, outID, shipID, invID)
	}

	fmt.Printf("已补全 %d 个 PWR 项目的完整链路记录。\n", len(projects))
}

func loadProjects(db *sql.DB) []projectRow {
	rows, err := db.Query(`SELECT id, code, name, COALESCE(customer_id,''), COALESCE(root_correlation_id,'')
		FROM projects WHERE deleted_at IS NULL ORDER BY code`)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []projectRow
	i := 1
	for rows.Next() {
		var p projectRow
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.CustomerID, &p.CorrID); err != nil {
			log.Fatal(err)
		}
		p.No = projectNo(p.Code)
		if !strings.HasPrefix(p.Code, "PWR-2026-") || p.No == 0 {
			p.No = 900 + i
		}
		if p.CorrID == "" {
			p.CorrID = fmt.Sprintf("fix-corr-%03d", p.No)
			exec(db, "UPDATE projects SET root_correlation_id=? WHERE id=?", p.CorrID, p.ID)
		}
		out = append(out, p)
		i++
	}
	return out
}

func ensureBatch(db *sql.DB, p projectRow, n int, materialID string) batchRow {
	var b batchRow
	err := db.QueryRow(`SELECT id, lot_no, quantity, COALESCE(unit,'pcs')
		FROM goods_batches WHERE project_id=? ORDER BY created_at LIMIT 1`, p.ID).
		Scan(&b.ID, &b.LotNo, &b.Qty, &b.Unit)
	if err == nil {
		b.MaterialName = p.Name
		return b
	}
	b = batchRow{
		ID: fmt.Sprintf("fix-bat-%03d", n), LotNo: fmt.Sprintf("LOT-PWR-2026-%03d-001", n),
		MaterialName: p.Name, Qty: 1, Unit: "set",
	}
	exec(db, `INSERT INTO goods_batches
		(id, lot_no, project_id, material_id, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'standard', 'active', 'procurement', ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE project_id=VALUES(project_id), updated_at=NOW(3)`,
		b.ID, b.LotNo, p.ID, materialID, b.Qty, b.Unit, p.CorrID)
	return b
}

func ensureCustomer(db *sql.DB, name string, n int) string {
	if name == "" {
		name = fmt.Sprintf("PWR客户%03d", n)
	}
	id := first(db, "SELECT id FROM customers WHERE name=? LIMIT 1", name)
	if id != "" {
		return id
	}
	id = fmt.Sprintf("fix-cust-%03d", n)
	exec(db, `INSERT INTO customers (id, code, name, contact_name, contact_phone, address, created_at)
		VALUES (?, ?, ?, '项目负责人', '13800000000', '客户现场', NOW(3))
		ON DUPLICATE KEY UPDATE name=VALUES(name)`, id, fmt.Sprintf("CUST-PWR-%03d", n), name)
	return id
}

func upsertPurchase(db *sql.DB, p projectRow, b batchRow, n int, supplierID, materialID string, amount float64) string {
	id := existingOr(db, "purchase_orders", "purchase_order_no", fmt.Sprintf("PO-PWR-%03d", n), p.ID, fmt.Sprintf("fix-po-%03d", n))
	exec(db, `INSERT INTO purchase_orders
		(id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, approved_by, approved_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'received', '2026-01-05 09:00:00', '2026-01-15', ?, 'CNY', ?, ?, ?, '2026-01-06 09:00:00', NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE purchase_order_no=VALUES(purchase_order_no), project_id=VALUES(project_id), batch_id=VALUES(batch_id), status='received', updated_at=NOW(3)`,
		id, fmt.Sprintf("PO-PWR-%03d", n), supplierID, p.ID, b.ID, p.CorrID, amount*0.35, p.Name+"采购单", admin, admin)
	itemID := fmt.Sprintf("fix-poi-%03d", n)
	exec(db, `INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, '2026-01-15', NOW(3))
		ON DUPLICATE KEY UPDATE order_id=VALUES(order_id), quantity=VALUES(quantity), amount=VALUES(amount)`,
		itemID, id, materialID, b.Qty, amount*0.35/b.Qty, amount*0.35, b.LotNo)
	return id
}

func upsertProduction(db *sql.DB, p projectRow, b batchRow, n int, productID string) string {
	id := existingOr(db, "production_orders", "production_order_no", fmt.Sprintf("PRD-PWR-%03d", n), p.ID, fmt.Sprintf("fix-prd-%03d", n))
	exec(db, `INSERT INTO production_orders
		(id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'completed', ?, ?, '2026-01-16 09:00:00', '2026-01-25 18:00:00', ?, ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE production_order_no=VALUES(production_order_no), project_id=VALUES(project_id), batch_id=VALUES(batch_id), status='completed', actual_qty=VALUES(actual_qty), updated_at=NOW(3)`,
		id, fmt.Sprintf("PRD-PWR-%03d", n), productID, p.CorrID, p.ID, b.ID, int(b.Qty), int(b.Qty), p.Name+"生产工单", admin)
	steps := []string{"首件装配完成", "过程调试完成", "包装入库完成"}
	for i, remark := range steps {
		exec(db, `INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
			VALUES (?, ?, ?, ?, ?, ?, DATE_ADD('2026-01-18 09:00:00', INTERVAL ? DAY))
			ON DUPLICATE KEY UPDATE order_id=VALUES(order_id), qty=VALUES(qty), reported_at=VALUES(reported_at)`,
			fmt.Sprintf("fix-wr-%03d-%d", n, i+1), id, i+1, int(b.Qty), remark, admin, i)
	}
	return id
}

func upsertSales(db *sql.DB, p projectRow, b batchRow, n int, customerID, productID string, amount float64) string {
	id := existingOr(db, "sales_orders", "sales_order_no", fmt.Sprintf("SO-PWR-%03d", n), p.ID, fmt.Sprintf("fix-so-%03d", n))
	exec(db, `INSERT INTO sales_orders
		(id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'closed', ?, 'CNY', ?, ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE sales_order_no=VALUES(sales_order_no), project_id=VALUES(project_id), batch_id=VALUES(batch_id), status='closed', updated_at=NOW(3)`,
		id, fmt.Sprintf("SO-PWR-%03d", n), customerID, p.ID, b.ID, p.CorrID, amount, p.Name+"销售订单", admin)
	exec(db, `INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
		VALUES (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE order_id=VALUES(order_id), amount=VALUES(amount)`,
		fmt.Sprintf("fix-soi-%03d", n), id, productID, b.Qty, amount/b.Qty, amount)
	return id
}

func upsertQuality(db *sql.DB, p projectRow, b batchRow, n int, poID, prdID string) {
	type q struct{ suffix, typ, sourceType, sourceID, remark string }
	items := []q{
		{"IQC-1", "IQC", "purchase_order", poID, "来料外观与资料检验合格"},
		{"IQC-2", "IQC", "purchase_order", poID, "来料性能复检合格"},
		{"IPQC", "IPQC", "production_order", prdID, "制程巡检合格"},
		{"FQC", "FQC", "production_order", prdID, "成品终检合格"},
	}
	for i, it := range items {
		no := fmt.Sprintf("QI-PWR-%03d-%s", n, it.suffix)
		id := first(db, "SELECT id FROM quality_inspections WHERE inspection_no=? LIMIT 1", no)
		if id == "" && (it.suffix == "IQC-1" || it.suffix == "FQC") {
			id = first(db, "SELECT id FROM quality_inspections WHERE project_id=? AND inspection_type=? ORDER BY created_at LIMIT 1", p.ID, it.typ)
		}
		if id == "" {
			id = fmt.Sprintf("fix-qi-%03d-%d", n, i+1)
		}
		exec(db, `INSERT INTO quality_inspections
			(id, inspection_no, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pass', '{"外观":"合格","性能":"合格","资料":"齐全"}', 0, ?, DATE_ADD('2026-01-16 09:00:00', INTERVAL ? DAY), 1, ?, ?, ?, NOW(3), NOW(3))
			ON DUPLICATE KEY UPDATE inspection_no=VALUES(inspection_no), source_type=VALUES(source_type), source_id=VALUES(source_id), project_id=VALUES(project_id), batch_id=VALUES(batch_id), result='pass', updated_at=NOW(3)`,
			id, no, it.typ, it.sourceType, it.sourceID, p.CorrID, p.ID, b.ID, admin, i*2, "/reports/"+no+".html", "/reports/"+no+".pdf", it.remark)
	}
}

func upsertOutbound(db *sql.DB, p projectRow, b batchRow, n int, materialID, whID string) string {
	id := existingOr(db, "outbound_orders", "outbound_order_no", fmt.Sprintf("OUT-PWR-%03d", n), p.ID, fmt.Sprintf("fix-out-%03d", n))
	exec(db, `INSERT INTO outbound_orders
		(id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'confirmed', ?, ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE outbound_order_no=VALUES(outbound_order_no), project_id=VALUES(project_id), batch_id=VALUES(batch_id), status='confirmed', updated_at=NOW(3)`,
		id, fmt.Sprintf("OUT-PWR-%03d", n), p.ID, b.ID, p.CorrID, materialID, whID, b.Qty, b.LotNo, p.Name+"成品出库", admin)
	return id
}

func upsertShipment(db *sql.DB, p projectRow, b batchRow, n int, soID string) string {
	id := existingOr(db, "shipments", "shipment_no", fmt.Sprintf("SHIP-PWR-%03d", n), p.ID, fmt.Sprintf("fix-ship-%03d", n))
	exec(db, `INSERT INTO shipments
		(id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, '国网物流', ?, 'delivered', '2026-01-28 09:00:00', '2026-02-01', '2026-02-01 15:00:00', ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE shipment_no=VALUES(shipment_no), sales_order_id=VALUES(sales_order_id), project_id=VALUES(project_id), batch_id=VALUES(batch_id), status='delivered', updated_at=NOW(3)`,
		id, fmt.Sprintf("SHIP-PWR-%03d", n), soID, p.CorrID, p.ID, b.ID, fmt.Sprintf("GW-PWR-%03d", n), admin)
	tracks := []struct{ st, loc, desc string }{
		{"shipped", "制造基地仓", "已发货"},
		{"in_transit", "区域中转站", "运输中"},
		{"delivered", "客户现场", "已送达并签收"},
	}
	for i, t := range tracks {
		exec(db, `INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
			VALUES (?, ?, ?, ?, ?, DATE_ADD('2026-01-28 09:00:00', INTERVAL ? DAY))
			ON DUPLICATE KEY UPDATE shipment_id=VALUES(shipment_id), status=VALUES(status), tracked_at=VALUES(tracked_at)`,
			fmt.Sprintf("fix-st-%03d-%d", n, i+1), id, t.st, t.loc, t.desc, i)
	}
	exec(db, `INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
		VALUES (?, ?, '现场负责人', '2026-02-01 15:00:00', '货物完好签收', NOW(3))
		ON DUPLICATE KEY UPDATE shipment_id=VALUES(shipment_id), signed_at=VALUES(signed_at)`,
		fmt.Sprintf("fix-dc-%03d", n), id)
	return id
}

func upsertFieldDocs(db *sql.DB, p projectRow, b batchRow, n int, shipID string, amount float64) {
	docs := []struct{ module, prefix, status, remark, ext string }{
		{"delivery_receipt", "DR", "confirmed", "现场签收单", fmt.Sprintf(`{"shipment_id":"%s","received_qty":%.0f,"result":"签收确认"}`, shipID, b.Qty)},
		{"installation", "INS", "completed", "安装调试记录", fmt.Sprintf(`{"equipment":"%s","qty":%.0f,"debug_result":"正常","sub_steps":["基础检查","设备安装","系统调试"]}`, jsonEsc(b.MaterialName), b.Qty)},
		{"acceptance", "ACC", "passed", "验收报告", `{"acceptance_score":95,"result":"验收通过","items":["功能测试","性能测试","资料移交"]}`},
		{"asset", "AST", "active", "资产登记", fmt.Sprintf(`{"asset_code":"AST-PWR-%03d","asset_name":"%s","asset_value":%.2f}`, n, jsonEsc(b.MaterialName), amount)},
	}
	for _, d := range docs {
		no := fmt.Sprintf("%s-PWR-%03d", d.prefix, n)
		id := first(db, "SELECT id FROM field_documents WHERE field_doc_no=? LIMIT 1", no)
		if id == "" {
			id = first(db, "SELECT id FROM field_documents WHERE project_id=? AND module_type=? ORDER BY created_at LIMIT 1", p.ID, d.module)
		}
		if id == "" {
			id = fmt.Sprintf("fix-%s-%03d", strings.ToLower(d.prefix), n)
		}
		exec(db, `INSERT INTO field_documents
			(id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?, NOW(3), NOW(3))
			ON DUPLICATE KEY UPDATE field_doc_no=VALUES(field_doc_no), project_id=VALUES(project_id), batch_id=VALUES(batch_id), status=VALUES(status), ext_data=VALUES(ext_data), updated_at=NOW(3)`,
			id, d.module, no, p.ID, b.ID, p.CorrID, d.status, d.ext, d.remark, admin)
	}
}

func upsertInvoicePayment(db *sql.DB, p projectRow, b batchRow, n int, soID, customerID string, amount float64) string {
	id := existingOr(db, "invoices", "invoice_no", fmt.Sprintf("INV-PWR-%03d", n), p.ID, fmt.Sprintf("fix-inv-%03d", n))
	exec(db, `INSERT INTO invoices
		(id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
		VALUES (?, ?, 'sales', 'sales_order', ?, ?, ?, ?, ?, ?, ?, 'CNY', 'paid', '2026-02-02', '2026-03-02', ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE invoice_no=VALUES(invoice_no), reference_id=VALUES(reference_id), project_id=VALUES(project_id), batch_id=VALUES(batch_id), status='paid', updated_at=NOW(3)`,
		id, fmt.Sprintf("INV-PWR-%03d", n), soID, p.CorrID, p.ID, b.ID, customerID, amount, amount*0.13, admin)
	exec(db, `INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
		VALUES (?, ?, ?, ?, 'bank_transfer', '2026-02-10 09:00:00', '项目回款完成', ?, NOW(3))
		ON DUPLICATE KEY UPDATE invoice_id=VALUES(invoice_id), amount=VALUES(amount), paid_at=VALUES(paid_at)`,
		fmt.Sprintf("fix-pay-%03d", n), fmt.Sprintf("PAY-PWR-%03d", n), id, amount*1.13, admin)
	return id
}

func upsertInventory(db *sql.DB, p projectRow, b batchRow, n int, poID, prdID, outID, materialID, rawWh, fgWh string) {
	txns := []struct{ suffix, typ, wh, sourceType, sourceID, ref string }{
		{"IN", "receipt", rawWh, "purchase_order", poID, fmt.Sprintf("PO-PWR-%03d", n)},
		{"ISSUE-PROD", "issue", rawWh, "production_order", prdID, fmt.Sprintf("PRD-PWR-%03d", n)},
		{"FG-IN", "receipt", fgWh, "production_order", prdID, fmt.Sprintf("PRD-PWR-%03d", n)},
		{"OUT", "issue", fgWh, "outbound_order", outID, fmt.Sprintf("OUT-PWR-%03d", n)},
	}
	for i, t := range txns {
		exec(db, `INSERT INTO inventory_transactions
			(id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, project_id, batch_id, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, DATE_ADD('2026-01-16 09:00:00', INTERVAL ? DAY))
			ON DUPLICATE KEY UPDATE project_id=VALUES(project_id), batch_id=VALUES(batch_id), source_id=VALUES(source_id)`,
			fmt.Sprintf("fix-it-%03d-%d", n, i+1), fmt.Sprintf("IT-PWR-%03d-%s", n, t.suffix), materialID, t.wh, b.LotNo, t.typ, b.Qty, b.Qty, t.sourceType, t.sourceID, t.ref, p.ID, b.ID, admin, i)
	}
}

func upsertTrace(db *sql.DB, p projectRow, b batchRow, n int, poID, prdID, outID, shipID, invID string) {
	events := []struct{ typ, agg, id string }{
		{"purchase_received", "purchase_order", poID},
		{"production_started", "production_order", prdID},
		{"production_completed", "production_order", prdID},
		{"quality_iqc_passed", "quality_inspection", fmt.Sprintf("QI-PWR-%03d-IQC-1", n)},
		{"quality_ipqc_passed", "quality_inspection", fmt.Sprintf("QI-PWR-%03d-IPQC", n)},
		{"quality_fqc_passed", "quality_inspection", fmt.Sprintf("QI-PWR-%03d-FQC", n)},
		{"outbound_confirmed", "outbound_order", outID},
		{"shipment_delivered", "shipment", shipID},
		{"field_delivery_confirmed", "field_document", fmt.Sprintf("DR-PWR-%03d", n)},
		{"field_installation_completed", "field_document", fmt.Sprintf("INS-PWR-%03d", n)},
		{"field_acceptance_passed", "field_document", fmt.Sprintf("ACC-PWR-%03d", n)},
		{"asset_registered", "field_document", fmt.Sprintf("AST-PWR-%03d", n)},
		{"invoice_paid", "invoice", invID},
	}
	for i, e := range events {
		id := fmt.Sprintf("fix-te-%03d-%02d", n, i+1)
		exec(db, `INSERT INTO traceability_events
			(id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, DATE_ADD('2026-01-15 09:00:00', INTERVAL ? DAY))
			ON DUPLICATE KEY UPDATE aggregate_id=VALUES(aggregate_id), occurred_at=VALUES(occurred_at)`,
			id, id, e.typ, e.agg, e.id, p.CorrID, fmt.Sprintf(`{"project_code":"%s","lot_no":"%s","status":"completed"}`, p.Code, b.LotNo), admin, i)
	}
}

func existingOr(db *sql.DB, table, noCol, no, projectID, fallback string) string {
	id := first(db, fmt.Sprintf("SELECT id FROM %s WHERE %s=? LIMIT 1", table, noCol), no)
	if id != "" {
		return id
	}
	id = first(db, fmt.Sprintf("SELECT id FROM %s WHERE project_id=? ORDER BY created_at LIMIT 1", table), projectID)
	if id != "" {
		return id
	}
	return fallback
}

func first(db *sql.DB, query string, args ...any) string {
	var s sql.NullString
	if err := db.QueryRow(query, args...).Scan(&s); err != nil || !s.Valid {
		return ""
	}
	return s.String
}

func mustFirst(db *sql.DB, query string, args ...any) string {
	v := first(db, query, args...)
	if v == "" {
		log.Fatalf("缺少必要主数据: %s", query)
	}
	return v
}

func exec(db *sql.DB, query string, args ...any) {
	if _, err := db.Exec(query, args...); err != nil {
		log.Fatalf("SQL执行失败: %v\n%s", err, query)
	}
}

func projectNo(code string) int {
	re := regexp.MustCompile(`(\d+)$`)
	m := re.FindStringSubmatch(code)
	if len(m) == 0 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func jsonEsc(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`)
}
