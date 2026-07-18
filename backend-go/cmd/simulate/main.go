// 大规模全链路模拟：10 项目 × 100 轮次，每轮在某一环节注入变化并跑完九步流程。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	matShell = "10000000-0000-0000-0000-000000000001"
	matPCB   = "10000000-0000-0000-0000-000000000002"
	matScrew = "10000000-0000-0000-0000-000000000003"
	product  = "20000000-0000-0000-0000-000000000001"
	customer = "40000000-0000-0000-0000-000000000001"
)

var flowLines = []string{"standard", "direct-ship", "service-only"}

var stages = []string{
	"procurement", "production", "quality", "outbound", "shipping",
	"delivery-receipt", "installation", "acceptance", "assets",
}

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type Issue struct {
	Project     int    `json:"project"`
	Round       int    `json:"round"`
	Stage       string `json:"stage"`
	Variation   string `json:"variation"`
	Step        string `json:"step"`
	Error       string `json:"error"`
	Severity    string `json:"severity"`
	Suggestion  string `json:"suggestion,omitempty"`
}

type Report struct {
	StartedAt    string  `json:"started_at"`
	FinishedAt   string  `json:"finished_at"`
	Projects     int     `json:"projects"`
	Rounds       int     `json:"rounds_per_project"`
	TotalRuns    int     `json:"total_runs"`
	Passed       int     `json:"passed"`
	Failed       int     `json:"failed"`
	Issues       []Issue `json:"issues"`
	Optimizations []string `json:"optimizations"`
}

type RoundCtx struct {
	Round        int
	Stage        string
	Name         string
	FlowLine     string
	POQty        float64
	POUnitPrice  float64
	PlannedQty   int
	ReceivedQty  float64
	MultiMaterial bool
	SkipProduction bool
	DelayMs      int
}

type Client struct {
	base   string
	token  string
	http   *http.Client
}

func main() {
	baseURL := flag.String("url", "http://localhost:8088/api/v1", "API base URL")
	projects := flag.Int("projects", 10, "项目数量")
	rounds := flag.Int("rounds", 100, "每项目轮次")
	out := flag.String("out", "simulate-report.json", "报告输出路径")
	quick := flag.Bool("quick", false, "快速模式：1 项目 3 轮")
	flag.Parse()

	if *quick {
		*projects, *rounds = 1, 3
	}

	report := Report{
		StartedAt: time.Now().Format(time.RFC3339),
		Projects:  *projects,
		Rounds:    *rounds,
	}

	c := &Client{base: strings.TrimRight(*baseURL, "/"), http: &http.Client{Timeout: 30 * time.Second}}

	if err := c.login("admin", "admin123"); err != nil {
		fmt.Fprintf(os.Stderr, "登录失败: %v\n", err)
		os.Exit(1)
	}
	if _, err := c.get("health", nil); err != nil {
		fmt.Fprintf(os.Stderr, "后端不可用: %v\n", err)
		os.Exit(1)
	}

	supplierID, err := c.firstSupplierID()
	if err != nil {
		fmt.Fprintf(os.Stderr, "获取供应商失败: %v\n", err)
		os.Exit(1)
	}
	bomID, err := c.firstBOMID(product)
	if err != nil {
		fmt.Fprintf(os.Stderr, "获取 BOM 失败: %v\n", err)
		os.Exit(1)
	}

	variations := buildVariations()

	for pi := 1; pi <= *projects; pi++ {
		flowLine := flowLines[(pi-1)%len(flowLines)]
		code := fmt.Sprintf("SIM-P%02d-%d", pi, time.Now().Unix()%100000)
		proj, err := c.post("projects", map[string]interface{}{
			"code": code, "name": fmt.Sprintf("模拟项目 %02d", pi),
			"customer": fmt.Sprintf("客户-%02d", pi), "flow_line_id": flowLine,
			"remark": "mass simulation",
		})
		if err != nil {
			report.Issues = append(report.Issues, Issue{
				Project: pi, Round: 0, Stage: "setup", Variation: "create_project",
				Step: "create_project", Error: err.Error(), Severity: "critical",
			})
			continue
		}
		projectID := str(proj, "id")
		fmt.Printf("[项目 %02d/%d] %s flow=%s\n", pi, *projects, code, flowLine)

		for ri := 1; ri <= *rounds; ri++ {
			report.TotalRuns++
			v := variations[(ri-1)%len(variations)]
			v.Round = ri
			v.FlowLine = flowLine

			if err := c.runRound(pi, projectID, supplierID, bomID, v); err != nil {
				report.Failed++
				report.Issues = append(report.Issues, Issue{
					Project: pi, Round: ri, Stage: v.Stage, Variation: v.Name,
					Step: errStep(err), Error: err.Error(), Severity: classifySeverity(err),
					Suggestion: suggestFix(err),
				})
				if report.Failed <= 5 {
					fmt.Printf("  ✗ 轮次 %03d [%s] %s: %s\n", ri, v.Stage, v.Name, err)
				}
			} else {
				report.Passed++
				if ri%20 == 0 || *quick {
					fmt.Printf("  ✓ 轮次 %03d [%s] %s\n", ri, v.Stage, v.Name)
				}
			}
		}
	}

	report.FinishedAt = time.Now().Format(time.RFC3339)
	report.Optimizations = dedupeOptimizations(report.Issues)
	writeReport(*out, report)

	fmt.Printf("\n=== 模拟完成 ===\n通过: %d / %d  失败: %d\n报告: %s\n",
		report.Passed, report.TotalRuns, report.Failed, *out)
	if report.Failed > 0 {
		os.Exit(1)
	}
}

func buildVariations() []RoundCtx {
	var out []RoundCtx
	// 每工序 11 种变化 ≈ 99 种 + 1 综合压测
	perStage := 11
	for si, stage := range stages {
		for vi := 0; vi < perStage; vi++ {
			rc := RoundCtx{
				Stage: stage,
				Name:  fmt.Sprintf("%s变体-%02d", stageLabel(stage), vi+1),
			}
			switch stage {
			case "procurement":
				rc.POQty = float64(1 + vi%5)
				rc.POUnitPrice = 100 + float64(vi*10)
				rc.MultiMaterial = vi%3 == 0
			case "production":
				rc.PlannedQty = 1 + vi%3
				rc.SkipProduction = false
			case "quality":
				rc.POQty = float64(2 + vi%4)
				rc.PlannedQty = 1 + vi%2
			case "outbound":
				rc.PlannedQty = 1 + vi%4
			case "shipping":
				rc.PlannedQty = 1
				rc.DelayMs = vi * 10
			case "delivery-receipt":
				rc.ReceivedQty = float64(1 + vi%10)
			case "installation", "acceptance", "assets":
				rc.PlannedQty = 1
				rc.ReceivedQty = float64(5 + vi%5)
			}
			_ = si
			out = append(out, rc)
		}
	}
	out = append(out, RoundCtx{
		Stage: "cross", Name: "综合压测-大批量",
		POQty: 10, PlannedQty: 5, ReceivedQty: 10, MultiMaterial: true,
	})
	return out
}

func stageLabel(s string) string {
	m := map[string]string{
		"procurement": "采购", "production": "生产", "quality": "质检",
		"outbound": "出库", "shipping": "发货", "delivery-receipt": "签收",
		"installation": "安装", "acceptance": "验收", "assets": "资产",
	}
	if l, ok := m[s]; ok {
		return l
	}
	return s
}

func (c *Client) runRound(pi int, projectID, supplierID, bomID string, v RoundCtx) error {
	if v.DelayMs > 0 {
		time.Sleep(time.Duration(v.DelayMs) * time.Millisecond)
	}

	lotNo := fmt.Sprintf("SIM-P%02d-R%03d", pi, v.Round)
	batch, err := c.post("projects/batches", map[string]interface{}{
		"project_id": projectID, "lot_no": lotNo, "material_name": "模拟批次物料",
		"material_id": matPCB, "quantity": v.POQty, "unit": "pcs",
		"flow_line_id": v.FlowLine, "remark": v.Name,
	})
	if err != nil {
		return fmt.Errorf("create_batch: %w", err)
	}
	batchID := str(batch, "id")
	corrID := str(batch, "correlation_id")

	// --- 采购 ---
	poItems := poItemsFor(v)
	po, err := c.post("purchase/orders", map[string]interface{}{
		"supplier_id": supplierID, "project_id": projectID, "batch_id": batchID,
		"remark": fmt.Sprintf("sim round %d: %s", v.Round, v.Name),
		"items": poItems,
	})
	if err != nil {
		return fmt.Errorf("create_po: %w", err)
	}
	poID := str(po, "id")
	for _, act := range []string{"submit", "approve", "ship", "receive"} {
		if _, err = c.post(fmt.Sprintf("purchase/orders/%s/%s", poID, act), nil); err != nil {
			return fmt.Errorf("po_%s: %w", act, err)
		}
	}

	// --- IQC ---
	if err = c.passInspection(corrID, "IQC"); err != nil {
		return fmt.Errorf("iqc: %w", err)
	}

	// --- 生产 ---
	if !v.SkipProduction && v.FlowLine != "service-only" {
		mo, err := c.post("production/orders", map[string]interface{}{
			"product_id": product, "bom_id": bomID, "project_id": projectID,
			"batch_id": batchID, "planned_qty": max(1, v.PlannedQty),
			"remark": v.Name,
		})
		if err != nil {
			return fmt.Errorf("create_mo: %w", err)
		}
		moID := str(mo, "id")
		for _, act := range []string{"release", "start", "inspect", "complete"} {
			if _, err = c.post(fmt.Sprintf("production/orders/%s/%s", moID, act), nil); err != nil {
				return fmt.Errorf("mo_%s: %w", act, err)
			}
		}
		if err = c.passInspection(corrID, "FQC"); err != nil {
			return fmt.Errorf("fqc: %w", err)
		}
	}

	// --- 出库 ---
	time.Sleep(50 * time.Millisecond)
	ob, err := c.findOutbound(corrID, batchID)
	if err != nil {
		return fmt.Errorf("outbound_find: %w", err)
	}
	if str(ob, "status") == "draft" {
		if _, err = c.post(fmt.Sprintf("warehouse/outbound/%s/confirm", str(ob, "id")), nil); err != nil {
			return fmt.Errorf("outbound_confirm: %w", err)
		}
	}

	// --- 发货 ---
	time.Sleep(50 * time.Millisecond)
	ship, err := c.findShipment(corrID)
	if err != nil {
		return fmt.Errorf("shipment_find: %w", err)
	}
	shID := str(ship, "id")
	for _, act := range []string{"shipped", "in_transit", "delivered"} {
		st := str(ship, "status")
		if st == "delivered" {
			break
		}
		if act == "shipped" && st != "created" {
			continue
		}
		if act == "in_transit" && st != "shipped" && st != "created" {
			continue
		}
		ship, err = c.post(fmt.Sprintf("logistics/shipments/%s/%s", shID, act), nil)
		if err != nil {
			return fmt.Errorf("shipment_%s: %w", act, err)
		}
	}

	// --- 销售单（触发开票链路）---
	_, _ = c.post("logistics/sales-orders", map[string]interface{}{
		"customer_id": customer, "project_id": projectID, "batch_id": batchID,
		"correlation_id": corrID,
		"items": []map[string]interface{}{{"product_id": product, "quantity": 1, "unit_price": 999.9}},
	})

	// --- 现场：签收 → 安装 → 验收 ---
	time.Sleep(50 * time.Millisecond)
	if err = c.confirmField(corrID, "delivery-receipts", v.ReceivedQty); err != nil {
		return fmt.Errorf("delivery_receipt: %w", err)
	}
	if err = c.confirmField(corrID, "installations", 0); err != nil {
		return fmt.Errorf("installation: %w", err)
	}
	if err = c.confirmField(corrID, "acceptances", 0); err != nil {
		return fmt.Errorf("acceptance: %w", err)
	}

	// --- 验证最终状态 ---
	time.Sleep(50 * time.Millisecond)
	batchFinal, err := c.get(fmt.Sprintf("projects/batches/%s", batchID), nil)
	if err != nil {
		return fmt.Errorf("verify_batch: %w", err)
	}
	stage := str(batchFinal, "current_stage")
	if stage != "assets" && stage != "acceptance" {
		return fmt.Errorf("verify_batch: expected assets/acceptance, got %s", stage)
	}
	assets, err := c.get("field/assets", map[string]string{"correlation_id": corrID, "page_size": "5"})
	if err != nil {
		return fmt.Errorf("verify_assets: %w", err)
	}
	if num(assets, "total") < 1 {
		return fmt.Errorf("verify_assets: no asset record created")
	}
	return nil
}

func poItemsFor(v RoundCtx) []map[string]interface{} {
	qty := v.POQty
	if qty < 1 {
		qty = 2
	}
	price := v.POUnitPrice
	if price < 1 {
		price = 250
	}
	if v.MultiMaterial {
		return []map[string]interface{}{
			{"material_id": matShell, "quantity": qty, "unit_price": price * 0.5, "lot_no": fmt.Sprintf("LOT-S-%d", v.Round)},
			{"material_id": matPCB, "quantity": qty, "unit_price": price, "lot_no": fmt.Sprintf("LOT-P-%d", v.Round)},
			{"material_id": matScrew, "quantity": qty * 4, "unit_price": 1, "lot_no": fmt.Sprintf("LOT-C-%d", v.Round)},
		}
	}
	return []map[string]interface{}{
		{"material_id": matPCB, "quantity": qty, "unit_price": price, "lot_no": fmt.Sprintf("LOT-%d", v.Round)},
		{"material_id": matScrew, "quantity": qty * 4, "unit_price": 1, "lot_no": fmt.Sprintf("LOT-C-%d", v.Round)},
	}
}

func (c *Client) passInspection(corrID, inspType string) error {
	list, err := c.get("quality/inspections", map[string]string{
		"correlation_id": corrID, "page_size": "20",
	})
	if err != nil {
		return err
	}
	items, _ := list["items"].([]interface{})
	for _, it := range items {
		m, _ := it.(map[string]interface{})
		if str(m, "inspection_type") == inspType && str(m, "result") == "pending" {
			_, err = c.post(fmt.Sprintf("quality/inspections/%s/submit", str(m, "id")), map[string]interface{}{
				"measurements": map[string]interface{}{"dimension": 10.0, "appearance": "良好"},
				"remark":       "simulate auto pass",
			})
			return err
		}
	}
	// 可能已通过
	for _, it := range items {
		m, _ := it.(map[string]interface{})
		if str(m, "inspection_type") == inspType && str(m, "result") == "pass" {
			return nil
		}
	}
	return fmt.Errorf("no pending %s inspection", inspType)
}

func (c *Client) findOutbound(corrID, batchID string) (map[string]interface{}, error) {
	list, err := c.get("warehouse/outbound", map[string]string{
		"correlation_id": corrID, "batch_id": batchID, "page_size": "10",
	})
	if err != nil {
		return nil, err
	}
	items, _ := list["items"].([]interface{})
	if len(items) == 0 {
		return nil, fmt.Errorf("no outbound order")
	}
	m, _ := items[0].(map[string]interface{})
	return m, nil
}

func (c *Client) findShipment(corrID string) (map[string]interface{}, error) {
	list, err := c.get("logistics/shipments", map[string]string{
		"correlation_id": corrID, "page_size": "10",
	})
	if err != nil {
		return nil, err
	}
	items, _ := list["items"].([]interface{})
	if len(items) == 0 {
		return nil, fmt.Errorf("no shipment")
	}
	m, _ := items[0].(map[string]interface{})
	return m, nil
}

func (c *Client) confirmField(corrID, module string, receivedQty float64) error {
	list, err := c.get(fmt.Sprintf("field/%s", module), map[string]string{
		"correlation_id": corrID, "page_size": "10",
	})
	if err != nil {
		return err
	}
	items, _ := list["items"].([]interface{})
	var doc map[string]interface{}
	for _, it := range items {
		m, _ := it.(map[string]interface{})
		st := str(m, "status")
		if st == "draft" || st == "pending" || st == "planned" || st == "in_progress" {
			doc = m
			break
		}
	}
	if doc == nil {
		// 可能已确认
		for _, it := range items {
			m, _ := it.(map[string]interface{})
			st := str(m, "status")
			if st == "confirmed" || st == "completed" || st == "passed" || st == "received" || st == "active" {
				return nil
			}
		}
		return fmt.Errorf("no pending %s document", module)
	}
	id := str(doc, "id")
	if module == "delivery-receipts" && receivedQty > 0 {
		qty := receivedQty
		if rq, ok := doc["received_qty"].(float64); ok && rq == 0 {
			_, err = c.put(fmt.Sprintf("field/delivery-receipts/%s", id), map[string]interface{}{
				"received_qty": qty, "signer_name": "模拟签收员",
			})
			if err != nil {
				return err
			}
		}
	}
	_, err = c.post(fmt.Sprintf("field/%s/%s/confirm", module, id), nil)
	return err
}

func (c *Client) login(user, pass string) error {
	data, err := c.postRaw("auth/login", map[string]string{"username": user, "password": pass})
	if err != nil {
		return err
	}
	var login map[string]interface{}
	json.Unmarshal(data, &login)
	c.token = str(login, "access_token")
	return nil
}

func (c *Client) firstSupplierID() (string, error) {
	list, err := c.get("purchase/suppliers", map[string]string{"page_size": "5"})
	if err != nil {
		return "", err
	}
	items, _ := list["items"].([]interface{})
	if len(items) == 0 {
		return "", fmt.Errorf("no suppliers")
	}
	m, _ := items[0].(map[string]interface{})
	return str(m, "id"), nil
}

func (c *Client) firstBOMID(productID string) (string, error) {
	raw, err := c.do("GET", fmt.Sprintf("production/products/%s/boms", productID), nil, nil)
	if err != nil {
		return "", err
	}
	var arr []map[string]interface{}
	if err := json.Unmarshal(raw, &arr); err != nil {
		return "", fmt.Errorf("parse boms: %w", err)
	}
	if len(arr) == 0 {
		return "", fmt.Errorf("no boms for product")
	}
	return str(arr[0], "id"), nil
}

func (c *Client) get(path string, query map[string]string) (map[string]interface{}, error) {
	raw, err := c.do("GET", path, query, nil)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	json.Unmarshal(raw, &m)
	return m, nil
}

func (c *Client) post(path string, body interface{}) (map[string]interface{}, error) {
	raw, err := c.do("POST", path, nil, body)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	json.Unmarshal(raw, &m)
	return m, nil
}

func (c *Client) put(path string, body interface{}) (map[string]interface{}, error) {
	raw, err := c.do("PUT", path, nil, body)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	json.Unmarshal(raw, &m)
	return m, nil
}

func (c *Client) postRaw(path string, body interface{}) (json.RawMessage, error) {
	return c.do("POST", path, nil, body)
}

func (c *Client) do(method, path string, query map[string]string, body interface{}) (json.RawMessage, error) {
	url := c.base + "/" + strings.TrimPrefix(path, "/")
	if len(query) > 0 {
		parts := make([]string, 0, len(query))
		for k, v := range query {
			parts = append(parts, fmt.Sprintf("%s=%s", k, v))
		}
		url += "?" + strings.Join(parts, "&")
	}
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, rdr)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var wrap apiResp
	if err := json.Unmarshal(b, &wrap); err != nil {
		return nil, fmt.Errorf("%s %s: invalid JSON: %s", method, path, string(b[:min(200, len(b))]))
	}
	if wrap.Code != 0 {
		return nil, fmt.Errorf("%s %s: %s", method, path, wrap.Message)
	}
	return wrap.Data, nil
}

func str(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%.0f", t)
	default:
		return fmt.Sprintf("%v", t)
	}
}

func num(m map[string]interface{}, key string) float64 {
	if m == nil {
		return 0
	}
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	default:
		return 0
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func errStep(err error) string {
	s := err.Error()
	if idx := strings.Index(s, ":"); idx > 0 {
		return strings.TrimSpace(s[:idx])
	}
	return "unknown"
}

func classifySeverity(err error) string {
	s := err.Error()
	if strings.Contains(s, "库存") || strings.Contains(s, "stock") || strings.Contains(s, "insufficient") {
		return "high"
	}
	if strings.Contains(s, "verify") {
		return "medium"
	}
	return "high"
}

func suggestFix(err error) string {
	s := err.Error()
	switch {
	case strings.Contains(s, "mo_start") || strings.Contains(s, "领料"):
		return "生产开工前确保 RAW 仓库存充足；采购收货应覆盖 BOM 全部物料"
	case strings.Contains(s, "outbound"):
		return "FQC 通过后应自动创建出库单；检查 workflow.OnInspectionPassed"
	case strings.Contains(s, "shipment"):
		return "出库确认后应自动创建发货单；检查 workflow.OnOutboundConfirmed"
	case strings.Contains(s, "delivery_receipt") || strings.Contains(s, "installation"):
		return "发货 delivered 后应自动创建现场单据；检查 workflow.OnShipmentDelivered"
	case strings.Contains(s, "verify_assets"):
		return "验收通过后应自动创建资产登记；检查 workflow.OnAcceptancePassed"
	case strings.Contains(s, "verify_batch"):
		return "各工序完成后 batch stage 应同步推进；检查 project.AdvanceBatchStage"
	default:
		return ""
	}
}

func dedupeOptimizations(issues []Issue) []string {
	seen := map[string]bool{}
	var out []string
	for _, iss := range issues {
		if iss.Suggestion != "" && !seen[iss.Suggestion] {
			seen[iss.Suggestion] = true
			out = append(out, iss.Suggestion)
		}
	}
	return out
}

func writeReport(path string, r Report) {
	b, _ := json.MarshalIndent(r, "", "  ")
	_ = os.WriteFile(path, b, 0644)
}
