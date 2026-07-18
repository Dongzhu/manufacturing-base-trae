// 验证脚本: 全链路 API 联通性 + 数据完整性验证
// 使用 Go 替代 PowerShell，避免 quoting 噩梦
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
		r.Err = string(bodyBytes[:min(100, len(bodyBytes))])
	}
	return r
}

func min(a, b int) int {
	if a < b {
		return a
	}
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
	} else {
		fmt.Printf("[LOGIN NO TOKEN] %s\n", string(b))
	}
	return token
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  Manufacturing Base - 全链路 API 验证")
	fmt.Println("============================================")

	// 1. 健康
	results = append(results, testEndpoint("health", "GET", "/health", "", ""))

	token := login()
	if token == "" {
		fmt.Println("[ABORT] 无法获取 token,跳过所有受保护端点")
		return
	}

	// 2. 业务核心数据
	checks := []struct{ name, path string }{
		{"projects", "/projects?page=1&page_size=5"},
		{"customers", "/customers?page=1&page_size=5"},
		{"suppliers", "/suppliers?page=1&page_size=5"},
		{"materials", "/materials?page=1&page_size=5"},
		{"contracts", "/contracts?page=1&page_size=5"},
		{"production-orders", "/production-orders?page=1&page_size=5"},
		{"purchase-orders", "/purchase-orders?page=1&page_size=5"},
		{"sales-orders", "/sales-orders?page=1&page_size=5"},
		{"boms", "/boms?page=1&page_size=5"},
		{"shipments", "/shipments?page=1&page_size=5"},
		{"invoices", "/invoices?page=1&page_size=5"},
		{"inventory", "/inventory?page=1&page_size=5"},
		{"quality-inspections", "/quality-inspections?page=1&page_size=5"},
		{"products", "/products?page=1&page_size=5"},
		{"processes", "/processes?page=1&page_size=5"},
		{"batches", "/batches?page=1&page_size=5"},
		{"workflows", "/workflows?page=1&page_size=5"},
		{"workflows-stats", "/workflows/stats/summary"},
		{"notifications", "/notifications?page=1&page_size=5"},
		{"files", "/files?page=1&page_size=5"},
		{"reports", "/reports?page=1&page_size=5"},
		{"audit-logs", "/audit-logs?page=1&page_size=5"},
		{"audit-logs-stats", "/audit-logs/stats"},
		{"audit-snapshots", "/audit-logs/snapshots?resource_type=project"},
		{"bom-guard-ops", "/bom-guard/operations/logs?page=1&page_size=5"},
		{"users-me", "/users/me"},
		{"system-params", "/system/params"},
		{"roles", "/roles"},
		{"permissions", "/permissions"},
		{"dashboard-stats", "/dashboard/stats"},
		{"bom-stats", "/boms/stats/summary"},
	}
	for _, c := range checks {
		results = append(results, testEndpoint(c.name, "GET", c.path, token, ""))
	}

	// 输出
	fmt.Println()
	fmt.Printf("%-25s %-6s %-50s %-8s %-6s %s\n", "MODULE", "METHOD", "PATH", "STATUS", "CODE", "COUNT")
	fmt.Println(strings.Repeat("─", 110))
	ok, fail := 0, 0
	for _, r := range results {
		count := "-"
		if r.Count != nil {
			count = fmt.Sprintf("%v", r.Count)
		}
		fmt.Printf("%-25s %-6s %-50s %-8s %-6d %s\n", r.Module, r.Method, r.Path, r.Status, r.Code, count)
		if r.Status == "OK" {
			ok++
		} else {
			fail++
		}
	}
	fmt.Println(strings.Repeat("─", 110))
	fmt.Printf("\n[Summary] Total=%d  OK=%d  FAIL=%d\n\n", len(results), ok, fail)

	if fail > 0 {
		fmt.Println("[FAIL Details]")
		for _, r := range results {
			if r.Status == "FAIL" {
				fmt.Printf("  - %s %s: %s\n", r.Module, r.Path, r.Err)
			}
		}
	}
}
