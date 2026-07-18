// 验证脚本 v3: 使用正确的模块前缀路径
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const baseURL = "http://localhost:15055/api/v1"

type Result struct {
	Module string
	Path   string
	Method string
	Status string
	Code   int
	Count  interface{}
	Err    string
}

var results []Result

func testEndpoint(name, method, path, token string, body string) Result {
	url := baseURL + path
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Result{Module: name, Path: path, Method: method, Status: "FAIL", Err: err.Error()[:min(80, len(err.Error()))]}
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)

	var parsed map[string]interface{}
	_ = json.Unmarshal(bodyBytes, &parsed)

	count := interface{}(nil)
	if data, ok := parsed["data"].(map[string]interface{}); ok {
		if items, ok := data["items"].([]interface{}); ok {
			count = len(items)
		} else if total, ok := data["total"]; ok {
			count = total
		} else if c, ok := data["count"]; ok {
			count = c
		}
	}

	r := Result{Module: name, Path: path, Method: method, Code: resp.StatusCode}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		r.Status = "OK"
		r.Count = count
	} else {
		r.Status = "FAIL"
		r.Err = string(bodyBytes[:min(120, len(bodyBytes))])
	}
	return r
}

func min(a, b int) int {
	if a < b { return a }
	return b
}

func login() string {
	body := `{"username":"admin","password":"admin123"}`
	req, _ := http.NewRequest("POST", baseURL+"/auth/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("[LOGIN FAIL] %v\n", err)
		return ""
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var parsed map[string]interface{}
	_ = json.Unmarshal(b, &parsed)
	if resp.StatusCode != 200 {
		fmt.Printf("[LOGIN FAIL] %d %s\n", resp.StatusCode, string(b))
		return ""
	}
	data, _ := parsed["data"].(map[string]interface{})
	token, _ := data["token"].(string)
	if token == "" {
		token, _ = data["access_token"].(string)
	}
	if token != "" {
		fmt.Printf("[OK Login] token prefix: %s...\n", token[:min(20, len(token))])
	}
	return token
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  Manufacturing Base - 全链路 API 验证 v3")
	fmt.Println("============================================")

	results = append(results, testEndpoint("health", "GET", "/health", "", ""))

	token := login()
	if token == "" {
		fmt.Println("[ABORT] 无法获取 token,跳过所有受保护端点")
		return
	}

	// 关键:使用 router.go 中注册的实际路径
	checks := []struct{ name, path string }{
		// 系统
		{"auth-me", "/auth/me"},
		{"auth-users", "/auth/users"},
		{"auth-roles", "/auth/roles"},
		{"settings", "/settings"},
		{"dashboard-summary", "/dashboard/summary"},

		// 项目
		{"projects", "/projects?page=1&page_size=5"},
		{"projects-tree", "/projects/tree"},

		// 采购 (路径前缀 /purchase/...)
		{"purchase-suppliers", "/purchase/suppliers?page=1&page_size=5"},
		{"purchase-materials", "/purchase/materials?page=1&page_size=5"},
		{"purchase-materials-categories", "/purchase/materials/categories"},
		{"purchase-orders", "/purchase/orders?page=1&page_size=5"},

		// 生产 (路径前缀 /production/...)
		{"production-products", "/production/products?page=1&page_size=5"},
		{"production-boms", "/production/boms?page=1&page_size=5"},
		{"production-subsystems", "/production/subsystems?page=1&page_size=5"},
		{"production-process-routes", "/production/process-routes?page=1&page_size=5"},
		{"production-orders", "/production/orders?page=1&page_size=5"},

		// 三级 BOM
		{"bom-scope-projects", "/bom-scope/projects/options"},
		{"bom-scope-sync-rules", "/bom-scope/sync-rules"},
		{"bom-scope-config-templates", "/bom-scope/config-templates"},

		// 质量
		{"quality-templates", "/quality/templates?page=1&page_size=5"},
		{"quality-inspections", "/quality/inspections?page=1&page_size=5"},

		// 仓库
		{"warehouse-warehouses", "/warehouse/warehouses?page=1&page_size=5"},
		{"warehouse-inventory", "/warehouse/inventory?page=1&page_size=5"},
		{"warehouse-transactions", "/warehouse/transactions?page=1&page_size=5"},

		// 现场
		{"field-receipts", "/field/receipts?page=1&page_size=5"},
		{"field-installations", "/field/installations?page=1&page_size=5"},

		// 物流
		{"logistics-customers", "/logistics/customers?page=1&page_size=5"},
		{"logistics-sales-orders", "/logistics/sales-orders?page=1&page_size=5"},
		{"logistics-shipments", "/logistics/shipments?page=1&page_size=5"},
		{"logistics-receipts", "/logistics/receipts?page=1&page_size=5"},

		// 财务
		{"finance-invoices", "/finance/invoices?page=1&page_size=5"},
		{"finance-payments", "/finance/payments?page=1&page_size=5"},
		{"finance-cash-receipts", "/finance/cash-receipts?page=1&page_size=5"},

		// 合同
		{"contracts", "/contracts?page=1&page_size=5"},
		{"contracts-summary", "/contracts/summary"},
		{"contract-templates", "/contract-templates?page=1&page_size=5"},
		{"contract-archives", "/contract-archives"},

		// 报告/模板
		{"templates", "/templates?page=1&page_size=5"},
		{"entity-types", "/entity-types"},
		{"template-bindings", "/template-bindings"},

		// 模型库
		{"model-assets", "/model-assets?page=1&page_size=5"},
		{"model-sources", "/model-sources"},

		// 文件 (需要 entity_type + entity_id)
		{"files", "/files?entity_type=project&entity_id=1"},

		// 搜索
		{"search-quick", "/search/quick?q=项目"},
		{"search-global", "/search/global?q=项目"},

		// 审批
		{"approvals", "/approvals?entity_type=project&entity_id=1"},

		// 数据导入导出
		{"data-entities", "/data/entities"},

		// 审计 + 快照
		{"audit-logs", "/audit-logs?page=1&page_size=5"},
		{"audit-logs-stats", "/audit-logs/stats"},

		// BOM Guard
		{"bom-guard-risk-rules", "/bom-guard/risk-rules"},
		{"bom-guard-approval-pending", "/bom-guard/operations/approval/pending"},
		{"bom-guard-ops-logs", "/bom-guard/operations/logs?page=1&page_size=5"},
		{"bom-guard-snapshots", "/bom-guard/operations/snapshots?bom_id=1"},

		// 回收站 (entity 值必须为支持的实体名: purchase_orders/production_orders/suppliers/...)
		{"recycle-bin", "/recycle/bin?entity=purchase_orders"},

		// WMS/MES
		{"mes-operations", "/mes/operations"},
		{"mes-production-lines", "/mes/production-lines"},
		{"mes-workstations", "/mes/workstations"},
		{"mes-dashboard", "/mes/dashboard"},

		// 配置
		{"config-all", "/config/all"},
		{"config-navigation", "/config/navigation"},
		{"config-capabilities", "/config/capabilities?entity_type=project"},
	}
	for _, c := range checks {
		results = append(results, testEndpoint(c.name, "GET", c.path, token, ""))
	}

	// 输出
	fmt.Println()
	fmt.Printf("%-32s %-6s %-55s %-8s %-6s %s\n", "MODULE", "METHOD", "PATH", "STATUS", "CODE", "COUNT")
	fmt.Println(strings.Repeat("─", 130))
	ok, fail := 0, 0
	for _, r := range results {
		count := "-"
		if r.Count != nil {
			count = fmt.Sprintf("%v", r.Count)
		}
		fmt.Printf("%-32s %-6s %-55s %-8s %-6d %s\n", r.Module, r.Method, r.Path, r.Status, r.Code, count)
		if r.Status == "OK" {
			ok++
		} else {
			fail++
		}
	}
	fmt.Println(strings.Repeat("─", 130))
	fmt.Printf("\n[Summary] Total=%d  OK=%d  FAIL=%d\n\n", len(results), ok, fail)

	if fail > 0 {
		fmt.Println("[FAIL Details]")
		for _, r := range results {
			if r.Status == "FAIL" {
				errMsg := r.Err
				if len(errMsg) > 100 {
					errMsg = errMsg[:100]
				}
				fmt.Printf("  - %-32s %s: %s\n", r.Module, r.Path, errMsg)
			}
		}
	}
}
