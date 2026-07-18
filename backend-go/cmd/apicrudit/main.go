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

const baseURL = "http://localhost:15055"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

type TestResult struct {
	Name     string
	Passed   bool
	Detail   string
	Duration time.Duration
}

type apiResponse struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	TraceID   string          `json:"trace_id"`
	Timestamp string          `json:"timestamp"`
}

// ---------------------------------------------------------------------------
// State
// ---------------------------------------------------------------------------

var results []TestResult

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func record(name string, passed bool, detail string, d time.Duration) {
	results = append(results, TestResult{Name: name, Passed: passed, Detail: detail, Duration: d})
	tag := "[FAIL]"
	if passed {
		tag = "[PASS]"
	}
	fmt.Printf("  %s %s  (%.3fs)\n", tag, name, d.Seconds())
	if !passed && detail != "" {
		for _, line := range strings.Split(detail, "\n") {
			fmt.Printf("         %s\n", line)
		}
	}
}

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
	r, err := parseAPI(raw)
	if err != nil {
		return nil
	}
	var m map[string]interface{}
	_ = json.Unmarshal(r.Data, &m)
	return m
}

func dataAsSlice(raw []byte) []interface{} {
	r, err := parseAPI(raw)
	if err != nil {
		return nil
	}
	var s []interface{}
	_ = json.Unmarshal(r.Data, &s)
	return s
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// ---------------------------------------------------------------------------
// Test: Login
// ---------------------------------------------------------------------------

func testLogin() (string, bool) {
	name := "1. Auth-Login 获取JWT Token"
	start := time.Now()
	body := map[string]string{"username": "admin", "password": "admin123"}
	raw, status, err := doRequest("POST", "/api/v1/auth/login", "", body)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return "", false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return "", false
	}
	r, err := parseAPI(raw)
	if err != nil || r.Code != 0 {
		record(name, false, fmt.Sprintf("解析失败或code!=0: %s", trunc(string(raw), 300)), time.Since(start))
		return "", false
	}
	var dm map[string]interface{}
	_ = json.Unmarshal(r.Data, &dm)
	token := ""
	if t, ok := dm["token"].(string); ok && t != "" {
		token = t
	} else if t, ok := dm["access_token"].(string); ok && t != "" {
		token = t
	}
	if token == "" {
		record(name, false, fmt.Sprintf("未找到token字段, data=%s", trunc(string(r.Data), 300)), time.Since(start))
		return "", false
	}
	record(name, true, fmt.Sprintf("token=%s...", trunc(token, 24)), time.Since(start))
	return token, true
}

// ---------------------------------------------------------------------------
// Test: Project CRUD
// ---------------------------------------------------------------------------

func testProjectListRead(token string) (string, bool) {
	name := "2. Project-READ 列表 (验证30个项目)"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/projects?page=1&page_size=5", token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return "", false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return "", false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return "", false
	}
	dm := dataAsMap(raw)
	total, _ := dm["total"].(float64)
	items, _ := dm["items"].([]interface{})
	firstID := ""
	if len(items) > 0 {
		if item, ok := items[0].(map[string]interface{}); ok {
			if id, ok := item["id"].(string); ok {
				firstID = id
			}
		}
	}
	if int64(total) != 30 {
		record(name, false, fmt.Sprintf("期望total=30, 实际total=%d (items=%d)", int64(total), len(items)), time.Since(start))
		return firstID, false
	}
	if firstID == "" {
		record(name, false, "total=30但无法从items[0]提取项目ID", time.Since(start))
		return "", false
	}
	record(name, true, fmt.Sprintf("total=%d, items=%d, first_id=%s", int64(total), len(items), firstID), time.Since(start))
	return firstID, true
}

func testProjectReadOne(token, projectID string) bool {
	name := "3. Project-READONE 单个项目"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/projects/"+projectID, token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	p := dataAsMap(raw)
	id, _ := p["id"].(string)
	code, _ := p["code"].(string)
	pname, _ := p["name"].(string)
	if id == "" || code == "" || pname == "" {
		record(name, false, fmt.Sprintf("字段缺失: id=%q code=%q name=%q", id, code, pname), time.Since(start))
		return false
	}
	record(name, true, fmt.Sprintf("id=%s code=%s name=%s", id, code, pname), time.Since(start))
	return true
}

func testProjectUpdate(token, projectID string) bool {
	name := "4. Project-UPDATE 更新备注"
	start := time.Now()
	body := map[string]string{"remark": "API测试更新备注"}
	raw, status, err := doRequest("PUT", "/api/v1/projects/"+projectID, token, body)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	p := dataAsMap(raw)
	remark, _ := p["remark"].(string)
	if remark != "API测试更新备注" {
		record(name, false, fmt.Sprintf("备注未更新: 期望=%q 实际=%q", "API测试更新备注", remark), time.Since(start))
		return false
	}
	record(name, true, fmt.Sprintf("remark=%s", remark), time.Since(start))
	return true
}

// ---------------------------------------------------------------------------
// Test: BOM CRUD
// ---------------------------------------------------------------------------

func testBOMListRead(token, projectID string) (string, bool) {
	name := "5. BOM-READ 项目BOM列表"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/bom-scope/project/"+projectID, token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return "", false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return "", false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return "", false
	}
	dm := dataAsMap(raw)
	total, _ := dm["total"].(float64)
	// BOM list uses "list" field (not "items")
	list, _ := dm["list"].([]interface{})
	bomID := ""
	if len(list) > 0 {
		if item, ok := list[0].(map[string]interface{}); ok {
			if id, ok := item["id"].(string); ok {
				bomID = id
			}
		}
	}
	if int64(total) == 0 || len(list) == 0 {
		record(name, false, fmt.Sprintf("无BOM数据: total=%d list=%d", int64(total), len(list)), time.Since(start))
		return "", false
	}
	if bomID == "" {
		record(name, false, fmt.Sprintf("有BOM但无法提取bom_id (total=%d)", int64(total)), time.Since(start))
		return "", false
	}
	record(name, true, fmt.Sprintf("total=%d, list=%d, first_bom_id=%s", int64(total), len(list), bomID), time.Since(start))
	return bomID, true
}

func testBOMTreeRead(token, projectID string) bool {
	name := "6. BOM-READ 项目BOM树结构"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/bom-scope/project/"+projectID+"/tree", token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	dm := dataAsMap(raw)
	roots, _ := dm["roots"].([]interface{})
	totalBOMs, _ := dm["total_boms"].(float64)
	if len(roots) == 0 && int64(totalBOMs) == 0 {
		record(name, false, "树结构为空: roots=[] total_boms=0", time.Since(start))
		return false
	}
	record(name, true, fmt.Sprintf("roots=%d, total_boms=%d", len(roots), int64(totalBOMs)), time.Since(start))
	return true
}

func testBOMItemTreeRead(token, bomID string) bool {
	name := "7. BOM-READ BOM物料项树"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/bom-scope/"+bomID+"/item-tree", token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	dm := dataAsMap(raw)
	nodeType, _ := dm["node_type"].(string)
	id, _ := dm["id"].(string)
	children, _ := dm["children"].([]interface{})
	if id == "" && nodeType == "" {
		record(name, false, fmt.Sprintf("物料项树数据异常: %s", trunc(string(r.Data), 200)), time.Since(start))
		return false
	}
	record(name, true, fmt.Sprintf("node_type=%s, id=%s, children=%d", nodeType, trunc(id, 12), len(children)), time.Since(start))
	return true
}

func testBOMProcessRouteRead(token, bomID string) bool {
	name := "8. BOM-READ BOM工艺路线"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/bom-scope/process-route/"+bomID, token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	// process-route returns data as a JSON array of steps
	steps := dataAsSlice(raw)
	record(name, true, fmt.Sprintf("process_steps=%d", len(steps)), time.Since(start))
	return true
}

// ---------------------------------------------------------------------------
// Test: Batch CRUD
// ---------------------------------------------------------------------------

func testBatchRead(token, projectID string) bool {
	name := "9. Batch-READ 项目批次列表"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/projects/batches?project_id="+projectID, token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	dm := dataAsMap(raw)
	total, _ := dm["total"].(float64)
	items, _ := dm["items"].([]interface{})
	if int64(total) == 0 && len(items) == 0 {
		record(name, false, "无批次数据: total=0 items=0", time.Since(start))
		return false
	}
	record(name, true, fmt.Sprintf("total=%d, items=%d", int64(total), len(items)), time.Since(start))
	return true
}

// ---------------------------------------------------------------------------
// Test: Collaborative Data CRUD
// ---------------------------------------------------------------------------

func testCollabGet(name, path, token, projectID string) bool {
	start := time.Now()
	fullPath := path + "?project_id=" + projectID
	raw, status, err := doRequest("GET", fullPath, token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	// Try to extract count info
	dm := dataAsMap(raw)
	total, _ := dm["total"].(float64)
	items, _ := dm["items"].([]interface{})
	if total == 0 && items == nil {
		// data might be a slice or other structure
		slice := dataAsSlice(raw)
		if slice != nil {
			record(name, true, fmt.Sprintf("返回%d条记录 (array)", len(slice)), time.Since(start))
			return true
		}
	}
	record(name, true, fmt.Sprintf("total=%d, items=%d", int64(total), len(items)), time.Since(start))
	return true
}

// ---------------------------------------------------------------------------
// Test: BOM Guard
// ---------------------------------------------------------------------------

func testBOMGuardRiskRules(token string) bool {
	name := "17. BOMGuard-READ 风险规则"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/bom-guard/risk-rules", token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	dm := dataAsMap(raw)
	count, _ := dm["count"].(float64)
	items, _ := dm["items"].([]interface{})
	if int64(count) == 0 && len(items) == 0 {
		record(name, false, "无风险规则: count=0 items=0", time.Since(start))
		return false
	}
	record(name, true, fmt.Sprintf("count=%d, items=%d", int64(count), len(items)), time.Since(start))
	return true
}

func testBOMGuardLogs(token string) bool {
	name := "18. BOMGuard-READ 操作审计日志"
	start := time.Now()
	raw, status, err := doRequest("GET", "/api/v1/bom-guard/operations/logs?page=1&size=5", token, nil)
	if err != nil {
		record(name, false, fmt.Sprintf("请求失败: %v", err), time.Since(start))
		return false
	}
	if status != 200 {
		record(name, false, fmt.Sprintf("HTTP %d: %s", status, trunc(string(raw), 300)), time.Since(start))
		return false
	}
	r, _ := parseAPI(raw)
	if r.Code != 0 {
		record(name, false, fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), time.Since(start))
		return false
	}
	dm := dataAsMap(raw)
	total, _ := dm["total"].(float64)
	items, _ := dm["items"].([]interface{})
	record(name, true, fmt.Sprintf("total=%d, items=%d", int64(total), len(items)), time.Since(start))
	return true
}

// ---------------------------------------------------------------------------
// Summary
// ---------------------------------------------------------------------------

func printSummary() {
	fmt.Println()
	fmt.Println("================================================================")
	fmt.Println("                       测试结果汇总表                            ")
	fmt.Println("================================================================")
	fmt.Printf("%-4s %-8s %-44s %s\n", "#", "结果", "测试名称", "耗时")
	fmt.Println(strings.Repeat("-", 78))
	passed := 0
	failed := 0
	for i, r := range results {
		tag := "[FAIL]"
		if r.Passed {
			tag = "[PASS]"
			passed++
		} else {
			failed++
		}
		fmt.Printf("%-4d %-8s %-44s %.3fs\n", i+1, tag, r.Name, r.Duration.Seconds())
	}
	fmt.Println(strings.Repeat("-", 78))
	fmt.Printf("总计: %d 通过 / %d 失败 / %d 项\n", passed, failed, len(results))
	fmt.Println("================================================================")
	if failed > 0 {
		fmt.Println()
		fmt.Println("失败详情:")
		for i, r := range results {
			if !r.Passed {
				fmt.Printf("  [%d] %s\n", i+1, r.Name)
				if r.Detail != "" {
					for _, line := range strings.Split(r.Detail, "\n") {
						fmt.Printf("      %s\n", line)
					}
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	fmt.Println("================================================================")
	fmt.Println("  API CRUD 测试工具 — http://localhost:15055")
	fmt.Println("  模块: github.com/manufacturing-base/backend-go")
	fmt.Println("================================================================")
	fmt.Println()

	// ── 1. Login ──────────────────────────────────────────────
	fmt.Println("【步骤1】登录获取 JWT Token")
	token, ok := testLogin()
	if !ok {
		fmt.Println("\n登录失败，终止测试。")
		printSummary()
		os.Exit(1)
	}
	fmt.Println()

	// ── 2. Project CRUD ───────────────────────────────────────
	fmt.Println("【步骤2】测试 Project CRUD")
	projectID, _ := testProjectListRead(token)
	if projectID != "" {
		testProjectReadOne(token, projectID)
		testProjectUpdate(token, projectID)
	}
	fmt.Println()

	// ── 3. BOM CRUD ───────────────────────────────────────────
	fmt.Println("【步骤3】测试 BOM CRUD")
	bomID := ""
	if projectID != "" {
		bomID, _ = testBOMListRead(token, projectID)
		testBOMTreeRead(token, projectID)
		if bomID != "" {
			testBOMItemTreeRead(token, bomID)
			testBOMProcessRouteRead(token, bomID)
		} else {
			record("7. BOM-READ BOM物料项树", false, "跳过: 无可用bom_id", 0)
			record("8. BOM-READ BOM工艺路线", false, "跳过: 无可用bom_id", 0)
		}
	} else {
		record("5. BOM-READ 项目BOM列表", false, "跳过: 无可用project_id", 0)
		record("6. BOM-READ 项目BOM树结构", false, "跳过: 无可用project_id", 0)
		record("7. BOM-READ BOM物料项树", false, "跳过: 无可用project_id", 0)
		record("8. BOM-READ BOM工艺路线", false, "跳过: 无可用project_id", 0)
	}
	fmt.Println()

	// ── 4. Batch CRUD ─────────────────────────────────────────
	fmt.Println("【步骤4】测试 Batch CRUD")
	if projectID != "" {
		testBatchRead(token, projectID)
	} else {
		record("9. Batch-READ 项目批次列表", false, "跳过: 无可用project_id", 0)
	}
	fmt.Println()

	// ── 5. Collaborative Data CRUD ────────────────────────────
	fmt.Println("【步骤5】测试 Collaborative Data CRUD")
	if projectID != "" {
		testCollabGet("10. Collab-READ 合同 Contracts", "/api/v1/contracts", token, projectID)
		testCollabGet("11. Collab-READ 采购订单 Purchase Orders", "/api/v1/purchase/orders", token, projectID)
		testCollabGet("12. Collab-READ 生产订单 Production Orders", "/api/v1/production/orders", token, projectID)
		testCollabGet("13. Collab-READ 质量检验 Quality Inspections", "/api/v1/quality/inspections", token, projectID)
		testCollabGet("14. Collab-READ 销售订单 Sales Orders", "/api/v1/logistics/sales-orders", token, projectID)
		testCollabGet("15. Collab-READ 库存 Inventory", "/api/v1/warehouse/inventory", token, projectID)
		testCollabGet("16. Collab-READ 出库单 Outbound Orders", "/api/v1/warehouse/outbound", token, projectID)
	} else {
		for _, n := range []string{"10", "11", "12", "13", "14", "15", "16"} {
			record(n+". Collab-READ (跳过)", false, "跳过: 无可用project_id", 0)
		}
	}
	fmt.Println()

	// ── 6. BOM Guard ──────────────────────────────────────────
	fmt.Println("【步骤6】测试 BOM Guard 端点")
	testBOMGuardRiskRules(token)
	testBOMGuardLogs(token)
	fmt.Println()

	// ── Summary ───────────────────────────────────────────────
	printSummary()

	if failed := countFailed(); failed > 0 {
		os.Exit(1)
	}
}

func countFailed() int {
	n := 0
	for _, r := range results {
		if !r.Passed {
			n++
		}
	}
	return n
}
