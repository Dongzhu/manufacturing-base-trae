package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const baseURL = "http://localhost:8080/api/v1"

// ────────────────────────────────────────────────────────────
// Types
// ────────────────────────────────────────────────────────────

type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type TestResult struct {
	Module string
	Op     string
	Passed bool
	Detail string
}

var results []TestResult
var outputLines []string

func logLine(line string) {
	fmt.Println(line)
	outputLines = append(outputLines, line)
}

func record(module, op string, passed bool, detail string) {
	results = append(results, TestResult{Module: module, Op: op, Passed: passed, Detail: detail})
	tag := "PASS"
	if !passed {
		tag = "FAIL"
	}
	line := fmt.Sprintf("  [%s] %s - %s", tag, module, op)
	if detail != "" {
		line += fmt.Sprintf("  (%s)", detail)
	}
	logLine(line)
}

// ────────────────────────────────────────────────────────────
// HTTP helpers
// ────────────────────────────────────────────────────────────

func doRequest(method, path, token string, body interface{}) ([]byte, int, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewBuffer(raw)
	}
	req, err := http.NewRequest(method, baseURL+path, reader)
	if err != nil {
		return nil, 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return respBody, resp.StatusCode, nil
}

func parseAPI(raw []byte) (*apiResponse, error) {
	var r apiResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func dataAsMap(raw []byte) map[string]interface{} {
	r, _ := parseAPI(raw)
	if r == nil {
		return nil
	}
	var m map[string]interface{}
	_ = json.Unmarshal(r.Data, &m)
	return m
}

func dataAsSlice(raw []byte) []interface{} {
	r, _ := parseAPI(raw)
	if r == nil {
		return nil
	}
	var s []interface{}
	_ = json.Unmarshal(r.Data, &s)
	return s
}

func getFirstID(raw []byte) string {
	// Try {"data":{"items":[...]}} first
	m := dataAsMap(raw)
	if m != nil {
		if items, ok := m["items"].([]interface{}); ok && len(items) > 0 {
			if item, ok := items[0].(map[string]interface{}); ok {
				if id, ok := item["id"].(string); ok {
					return id
				}
			}
		}
		// Try {"data":{"list":[...]}}
		if list, ok := m["list"].([]interface{}); ok && len(list) > 0 {
			if item, ok := list[0].(map[string]interface{}); ok {
				if id, ok := item["id"].(string); ok {
					return id
				}
			}
		}
	}
	// Try {"data":[...]} directly
	s := dataAsSlice(raw)
	if len(s) > 0 {
		if item, ok := s[0].(map[string]interface{}); ok {
			if id, ok := item["id"].(string); ok {
				return id
			}
		}
	}
	return ""
}

func getIDFromData(raw []byte) string {
	m := dataAsMap(raw)
	if m == nil {
		return ""
	}
	if id, ok := m["id"].(string); ok {
		return id
	}
	return ""
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// ────────────────────────────────────────────────────────────
// Login
// ────────────────────────────────────────────────────────────

func login() (string, bool) {
	body := map[string]string{"username": "admin", "password": "admin123"}
	raw, status, err := doRequest("POST", "/auth/login", "", body)
	if err != nil {
		record("Auth", "Login", false, fmt.Sprintf("请求失败: %v", err))
		return "", false
	}
	if status != 200 {
		record("Auth", "Login", false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 200)))
		return "", false
	}
	r, _ := parseAPI(raw)
	if r == nil || r.Code != 0 {
		record("Auth", "Login", false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message))
		return "", false
	}
	var dm map[string]interface{}
	_ = json.Unmarshal(r.Data, &dm)
	token := ""
	if t, ok := dm["access_token"].(string); ok && t != "" {
		token = t
	} else if t, ok := dm["token"].(string); ok && t != "" {
		token = t
	}
	if token == "" {
		record("Auth", "Login", false, "未找到token字段")
		return "", false
	}
	record("Auth", "Login", true, fmt.Sprintf("token=%s...", trunc(token, 24)))
	return token, true
}

// ────────────────────────────────────────────────────────────
// Reference ID helpers
// ────────────────────────────────────────────────────────────

func getProjectID(token string) string {
	raw, status, err := doRequest("GET", "/projects?page=1&page_size=1", token, nil)
	if err != nil || status != 200 {
		return ""
	}
	return getFirstID(raw)
}

func getSupplierID(token string) string {
	raw, status, err := doRequest("GET", "/purchase/suppliers?page=1&page_size=1", token, nil)
	if err != nil || status != 200 {
		return ""
	}
	return getFirstID(raw)
}

func getMaterialID(token string) string {
	raw, status, err := doRequest("GET", "/purchase/materials?page=1&page_size=1", token, nil)
	if err != nil || status != 200 {
		return ""
	}
	return getFirstID(raw)
}

func getCustomerID(token string) string {
	raw, status, err := doRequest("GET", "/logistics/customers?page=1&page_size=1", token, nil)
	if err != nil || status != 200 {
		return ""
	}
	return getFirstID(raw)
}

func getProductID(token string) string {
	raw, status, err := doRequest("GET", "/production/products?page=1&page_size=1", token, nil)
	if err != nil || status != 200 {
		return ""
	}
	return getFirstID(raw)
}

func getWarehouseID(token string) string {
	raw, status, err := doRequest("GET", "/warehouse/warehouses?page=1&page_size=1", token, nil)
	if err != nil || status != 200 {
		return ""
	}
	return getFirstID(raw)
}

func genCorrelationID() string {
	return fmt.Sprintf("crud-test-%d", time.Now().UnixNano())
}

// ────────────────────────────────────────────────────────────
// Generic CRUD test
// ────────────────────────────────────────────────────────────

func testCRUD(module, path string, createBody map[string]interface{}, updateBody map[string]interface{}, token string) {
	// ── Create ──
	raw, status, err := doRequest("POST", path, token, createBody)
	if err != nil {
		record(module, "Create", false, fmt.Sprintf("请求失败: %v", err))
		return
	}
	if status != 200 && status != 201 {
		record(module, "Create", false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 200)))
		return
	}
	r, _ := parseAPI(raw)
	if r == nil || r.Code != 0 {
		record(module, "Create", false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message))
		return
	}
	createdID := getIDFromData(raw)
	if createdID == "" {
		record(module, "Create", false, "返回数据中未找到id")
		return
	}
	record(module, "Create", true, fmt.Sprintf("id=%s", trunc(createdID, 16)))

	// ── Read ──
	raw, status, err = doRequest("GET", path+"/"+createdID, token, nil)
	if err != nil {
		record(module, "Read", false, fmt.Sprintf("请求失败: %v", err))
		return
	}
	if status != 200 {
		record(module, "Read", false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 200)))
		return
	}
	r, _ = parseAPI(raw)
	if r == nil || r.Code != 0 {
		record(module, "Read", false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message))
		return
	}
	readID := getIDFromData(raw)
	if readID != createdID {
		record(module, "Read", false, fmt.Sprintf("id不匹配: 期望=%s 实际=%s", trunc(createdID, 16), trunc(readID, 16)))
		return
	}
	record(module, "Read", true, fmt.Sprintf("id=%s 一致", trunc(readID, 16)))

	// ── Update ──
	raw, status, err = doRequest("PUT", path+"/"+createdID, token, updateBody)
	if err != nil {
		record(module, "Update", false, fmt.Sprintf("请求失败: %v", err))
		return
	}
	if status != 200 {
		record(module, "Update", false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 200)))
		return
	}
	r, _ = parseAPI(raw)
	if r == nil || r.Code != 0 {
		record(module, "Update", false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message))
		return
	}
	record(module, "Update", true, "")

	// ── Delete ──
	raw, status, err = doRequest("DELETE", path+"/"+createdID, token, nil)
	if err != nil {
		record(module, "Delete", false, fmt.Sprintf("请求失败: %v", err))
		return
	}
	if status != 200 {
		record(module, "Delete", false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 200)))
		return
	}
	r, _ = parseAPI(raw)
	if r == nil || r.Code != 0 {
		record(module, "Delete", false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message))
		return
	}
	record(module, "Delete", true, "")
}

// ────────────────────────────────────────────────────────────
// Module tests
// ────────────────────────────────────────────────────────────

func testContract(token, projectID string) {
	corrID := genCorrelationID()
	ts := time.Now().Format("2006-01-02")
	code := fmt.Sprintf("CT%014d", time.Now().UnixMilli())
	createBody := map[string]interface{}{
		"contract_no":    code,
		"title":          "CRUD测试合同",
		"contract_type":  "sales",
		"stage":          "draft",
		"reference_type": "project",
		"reference_id":   projectID,
		"correlation_id": corrID,
		"project_id":     projectID,
		"total_amount":   10000.00,
		"currency":       "CNY",
		"status":         "draft",
		"sign_method":    "electronic_reliable",
		"archive_status": "active",
	}
	updateBody := map[string]interface{}{
		"title":  "CRUD测试合同-已更新",
		"remark": "更新于" + ts,
	}
	testCRUD("Contract", "/contracts", createBody, updateBody, token)
}

func testSupplier(token string) {
	code := fmt.Sprintf("SUP%012d", time.Now().UnixMilli())
	createBody := map[string]interface{}{
		"code":          code,
		"name":          "CRUD测试供应商",
		"contact_name":  "测试联系人",
		"contact_phone": "13800138000",
		"contact_email": "test@supplier.com",
		"address":       "测试地址",
		"rating":        4.5,
		"status":        "active",
	}
	updateBody := map[string]interface{}{
		"name":         "CRUD测试供应商-已更新",
		"contact_name": "更新的联系人",
	}
	testCRUD("Supplier", "/purchase/suppliers", createBody, updateBody, token)
}

func testMaterial(token string) {
	code := fmt.Sprintf("MAT%012d", time.Now().UnixMilli())
	createBody := map[string]interface{}{
		"code":          code,
		"name":          "CRUD测试物料",
		"spec":          "规格A",
		"unit":          "pcs",
		"category":      "raw_material",
		"material_type": "purchased_part",
		"make_or_buy":   "buy",
		"unit_price":    25.50,
		"lead_time_days": 7,
	}
	updateBody := map[string]interface{}{
		"name":    "CRUD测试物料-已更新",
		"spec":    "规格B",
	}
	testCRUD("Material", "/purchase/materials", createBody, updateBody, token)
}

func testCustomer(token string) {
	code := fmt.Sprintf("CUS%012d", time.Now().UnixMilli())
	createBody := map[string]interface{}{
		"code":          code,
		"name":          "CRUD测试客户",
		"contact_name":  "客户联系人",
		"contact_phone": "13900139000",
		"contact_email": "test@customer.com",
		"address":       "客户地址",
	}
	updateBody := map[string]interface{}{
		"name":         "CRUD测试客户-已更新",
		"contact_name": "更新客户联系人",
	}
	testCRUD("Customer", "/logistics/customers", createBody, updateBody, token)
}

func testProduct(token string) {
	code := fmt.Sprintf("PRD%012d", time.Now().UnixMilli())
	createBody := map[string]interface{}{
		"code":     code,
		"name":     "CRUD测试产品",
		"spec":     "规格1.0",
		"unit":     "pcs",
		"category": "finished",
	}
	updateBody := map[string]interface{}{
		"name": "CRUD测试产品-已更新",
		"spec": "规格2.0",
	}
	testCRUD("Product", "/production/products", createBody, updateBody, token)
}

func testPurchaseOrder(token, projectID, supplierID, materialID string) {
	ts := time.Now().Format("2006-01-02")
	createBody := map[string]interface{}{
		"supplier_id": supplierID,
		"project_id":  projectID,
		"remark":      "CRUD测试采购订单",
		"items": []map[string]interface{}{
			{
				"material_id": materialID,
				"quantity":    100.0,
				"unit_price":  50.00,
			},
		},
	}
	updateBody := map[string]interface{}{
		"remark": "采购订单更新于" + ts,
	}
	testCRUD("PurchaseOrder", "/purchase/orders", createBody, updateBody, token)
}

func testSalesOrder(token, projectID, customerID, productID string) {
	ts := time.Now().Format("2006-01-02")
	createBody := map[string]interface{}{
		"customer_id": customerID,
		"project_id":  projectID,
		"remark":      "CRUD测试销售订单",
		"items": []map[string]interface{}{
			{
				"product_id": productID,
				"quantity":   10,
				"unit_price": 800.00,
			},
		},
	}
	updateBody := map[string]interface{}{
		"remark": "销售订单更新于" + ts,
	}
	testCRUD("SalesOrder", "/logistics/sales-orders", createBody, updateBody, token)
}

func testProductionOrder(token, projectID, productID string) {
	ts := time.Now().Format("2006-01-02")
	createBody := map[string]interface{}{
		"product_id":  productID,
		"project_id":  projectID,
		"planned_qty": 100,
		"remark":      "CRUD测试生产订单",
	}
	updateBody := map[string]interface{}{
		"remark":      "生产订单更新于" + ts,
		"planned_qty": 200,
	}
	testCRUD("ProductionOrder", "/production/orders", createBody, updateBody, token)
}

func testQualityInspection(token, projectID, materialID string) {
	corrID := genCorrelationID()
	code := fmt.Sprintf("QI%014d", time.Now().UnixMilli())
	ts := time.Now().Format("2006-01-02")
	createBody := map[string]interface{}{
		"inspection_no":   code,
		"inspection_type": "incoming",
		"source_type":     "purchase_order",
		"source_id":       materialID,
		"correlation_id":  corrID,
		"project_id":      projectID,
		"result":          "pending",
		"inspection_date": ts,
	}
	updateBody := map[string]interface{}{
		"remark": "质检单更新于" + ts,
	}
	testCRUD("QualityInspection", "/quality/inspections", createBody, updateBody, token)
}

func testWarehouse(token string) {
	code := fmt.Sprintf("WHT%09d", time.Now().UnixMilli()%1000000000)
	createBody := map[string]interface{}{
		"code":      code,
		"name":      "CRUD测试仓库",
		"type":      "raw",
		"is_active": true,
	}
	updateBody := map[string]interface{}{
		"code": code,
		"name": "CRUD测试仓库-已更新",
	}
	testCRUD("Warehouse", "/warehouse/warehouses", createBody, updateBody, token)
}

func testInvoice(token, projectID, customerID string) {
	corrID := genCorrelationID()
	code := fmt.Sprintf("INV%013d", time.Now().UnixMilli())
	createBody := map[string]interface{}{
		"invoice_no":        code,
		"invoice_type":      "sales",
		"reference_type":    "sales_order",
		"reference_id":      customerID,
		"correlation_id":    corrID,
		"project_id":        projectID,
		"customer_id":       customerID,
		"total_amount":      8000.00,
		"tax_rate":          0.13,
		"tax_amount":        1040.00,
		"amount_excl_tax":   9040.00,
		"currency":          "CNY",
		"status":            "draft",
		"invoice_kind":      "digital_normal",
		"invoice_direction": "sales",
	}
	updateBody := map[string]interface{}{
		"remark": "发票更新于" + time.Now().Format("2006-01-02"),
	}
	testCRUD("Invoice", "/finance/invoices", createBody, updateBody, token)
}

func testBOM(token, projectID, productID, materialID string) {
	ts := time.Now().Format("2006-01-02")
	createBody := map[string]interface{}{
		"product_id": productID,
		"project_id": projectID,
		"version":    "1.0",
		"is_active":  false,
		"remark":     "CRUD测试BOM",
		"items": []map[string]interface{}{
			{
				"material_id": materialID,
				"quantity":    1.0,
				"unit":        "pcs",
			},
		},
	}
	updateBody := map[string]interface{}{
		"product_id": productID,
		"remark":     "BOM更新于" + ts,
		"items": []map[string]interface{}{
			{
				"material_id": materialID,
				"quantity":    2.0,
				"unit":        "pcs",
			},
		},
	}
	testCRUD("BOM", "/production/boms", createBody, updateBody, token)
}

func testFieldDocument(token, projectID string) {
	corrID := genCorrelationID()
	code := fmt.Sprintf("FD%013d", time.Now().UnixMilli())
	createBody := map[string]interface{}{
		"doc_no":         code,
		"project_id":     projectID,
		"correlation_id": corrID,
		"status":         "draft",
		"ext_data": map[string]interface{}{
			"field1": "value1",
			"field2": "value2",
		},
	}
	updateBody := map[string]interface{}{
		"remark": "现场单据更新于" + time.Now().Format("2006-01-02"),
		"ext_data": map[string]interface{}{
			"field1": "updated1",
			"field2": "updated2",
		},
	}
	testCRUD("FieldDocument", "/field/delivery", createBody, updateBody, token)
}

// ────────────────────────────────────────────────────────────
// Summary
// ────────────────────────────────────────────────────────────

func printSummary() {
	logLine("")
	logLine("================================================================")
	logLine("                        CRUD 测试结果汇总                         ")
	logLine("================================================================")
	logLine(fmt.Sprintf("%-4s %-8s %-22s %-8s %s", "#", "结果", "模块", "操作", "详情"))
	logLine(strings.Repeat("-", 78))

	passed := 0
	failed := 0
	idx := 0
	for _, r := range results {
		idx++
		tag := "FAIL"
		if r.Passed {
			tag = "PASS"
			passed++
		} else {
			failed++
		}
		logLine(fmt.Sprintf("%-4d %-8s %-22s %-8s %s", idx, tag, r.Module, r.Op, r.Detail))
	}
	logLine(strings.Repeat("-", 78))
	total := passed + failed
	logLine(fmt.Sprintf("总计: %d 通过 / %d 失败 / %d 项 (%.1f%%)", passed, failed, total, float64(passed)/float64(total)*100))
	logLine("================================================================")

	if failed > 0 {
		logLine("")
		logLine("失败详情:")
		for _, r := range results {
			if !r.Passed {
				logLine(fmt.Sprintf("  [%s] %s - %s", r.Module, r.Op, r.Detail))
			}
		}
	}
}

func saveResult() {
	content := strings.Join(outputLines, "\n")
	os.WriteFile("d:\\dev\\manufacturing-base-trae\\crud_test_result.txt", []byte(content), 0644)
	fmt.Printf("\n测试结果已保存到: d:\\dev\\manufacturing-base-trae\\crud_test_result.txt\n")
}

// ────────────────────────────────────────────────────────────
// Main
// ────────────────────────────────────────────────────────────

func main() {
	logLine("================================================================")
	logLine("  制造业管理系统 — 13模块 CRUD 测试工具")
	logLine("  目标: " + baseURL)
	logLine("================================================================")
	logLine("")

	// ── 1. 登录 ──
	logLine("【步骤 1】登录获取 Token")
	token, ok := login()
	if !ok {
		logLine("")
		logLine("登录失败，终止测试。")
		printSummary()
		saveResult()
		os.Exit(1)
	}
	logLine("")

	// ── 2. 获取关联 ID ──
	logLine("【步骤 2】获取关联数据 ID")
	projectID := getProjectID(token)
	if projectID == "" {
		logLine("  ⚠ 未获取到 project_id，部分模块测试可能失败")
	} else {
		logLine(fmt.Sprintf("  ✓ project_id = %s", trunc(projectID, 16)))
	}

	supplierID := getSupplierID(token)
	if supplierID == "" {
		logLine("  ⚠ 未获取到 supplier_id，采购订单测试可能失败")
	} else {
		logLine(fmt.Sprintf("  ✓ supplier_id = %s", trunc(supplierID, 16)))
	}

	materialID := getMaterialID(token)
	if materialID == "" {
		logLine("  ⚠ 未获取到 material_id，质检单测试可能跳过")
	} else {
		logLine(fmt.Sprintf("  ✓ material_id = %s", trunc(materialID, 16)))
	}

	customerID := getCustomerID(token)
	if customerID == "" {
		logLine("  ⚠ 未获取到 customer_id，销售订单/发票测试可能失败")
	} else {
		logLine(fmt.Sprintf("  ✓ customer_id = %s", trunc(customerID, 16)))
	}

	productID := getProductID(token)
	if productID == "" {
		logLine("  ⚠ 未获取到 product_id，生产订单/BOM测试可能失败")
	} else {
		logLine(fmt.Sprintf("  ✓ product_id = %s", trunc(productID, 16)))
	}
	logLine("")

	// ── 3. 逐模块 CRUD 测试 ──
	logLine("【步骤 3】逐模块 CRUD 测试")
	logLine("")

	modules := []struct {
		Index  int
		Name   string
		Fn     func()
	}{
		{1, "Contract", func() { testContract(token, projectID) }},
		{2, "Supplier", func() { testSupplier(token) }},
		{3, "Material", func() { testMaterial(token) }},
		{4, "Customer", func() { testCustomer(token) }},
		{5, "Product", func() { testProduct(token) }},
		{6, "PurchaseOrder", func() { testPurchaseOrder(token, projectID, supplierID, materialID) }},
		{7, "SalesOrder", func() { testSalesOrder(token, projectID, customerID, productID) }},
		{8, "ProductionOrder", func() { testProductionOrder(token, projectID, productID) }},
		{9, "QualityInspection", func() { testQualityInspection(token, projectID, materialID) }},
		{10, "Warehouse", func() { testWarehouse(token) }},
		{11, "Invoice", func() { testInvoice(token, projectID, customerID) }},
		{12, "BOM", func() { testBOM(token, projectID, productID, materialID) }},
		{13, "FieldDocument", func() { testFieldDocument(token, projectID) }},
	}

	for _, m := range modules {
		logLine(fmt.Sprintf("── %d. %s ──", m.Index, m.Name))
		m.Fn()
		logLine("")
	}

	// ── 4. 汇总 ──
	printSummary()
	saveResult()
}