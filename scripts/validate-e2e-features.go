// 最终验证: 验证快照服务、BOM Guard 8层防护、审计日志端到端工作
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "http://localhost:15055/api/v1"

func post(token, path, body string) (int, string) {
	req, _ := http.NewRequest("POST", baseURL+path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func get(token, path string) (int, string) {
	req, _ := http.NewRequest("GET", baseURL+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  端到端功能验证: 快照 + 审计 + BOM Guard")
	fmt.Println("============================================")

	// 登录
	loginBody := `{"username":"admin","password":"admin123"}`
	code, b := post("", "/auth/login", loginBody)
	if code != 200 {
		fmt.Printf("[FAIL Login] %d %s\n", code, b)
		return
	}
	fmt.Printf("[Login response] %s\n", b)
	var lr map[string]interface{}
	json.Unmarshal([]byte(b), &lr)
	dataMap := lr["data"].(map[string]interface{})
	var token string
	if t, ok := dataMap["token"].(string); ok && t != "" {
		token = t
	} else if t, ok := dataMap["access_token"].(string); ok && t != "" {
		token = t
	} else {
		fmt.Printf("[FAIL Login] no token in data: %v\n", dataMap)
		return
	}
	fmt.Printf("[OK Login] token=%s...\n", token[:20])

	// 1. 创建项目快照
	fmt.Println("\n--- 1. 创建项目快照 (POST /audit-logs/snapshots) ---")
	createBody := `{"resource_type":"project","resource_id":"","action":"test","reason":"端到端验证: 创建测试快照"}`
	code, b = post(token, "/audit-logs/snapshots", createBody)
	fmt.Printf("  HTTP %d\n  %s\n", code, truncate(b, 300))
	var snap map[string]interface{}
	if code == 200 {
		json.Unmarshal([]byte(b), &snap)
		if data, ok := snap["data"].(map[string]interface{}); ok {
			if sid, ok := data["snapshot_id"].(string); ok {
				fmt.Printf("  [OK] Snapshot created: %s\n", sid)
				fmt.Printf("  [OK] Row count: %v\n", data["row_count"])
				fmt.Printf("  [OK] Tables: %v\n", data["table_counts"])

				// 2. 列出快照
				fmt.Println("\n--- 2. 列出项目快照 (GET /audit-logs/snapshots?resource_type=project) ---")
				code2, b2 := get(token, "/audit-logs/snapshots?resource_type=project")
				fmt.Printf("  HTTP %d\n  %s\n", code2, truncate(b2, 250))

				// 3. 验证快照数据存在
				fmt.Println("\n--- 3. 验证快照已被记录到 audit_logs ---")
				code3, b3 := get(token, "/audit-logs?action=snapshot&page=1&page_size=3")
				fmt.Printf("  HTTP %d\n", code3)
				if code3 == 200 {
					var auditList map[string]interface{}
					json.Unmarshal([]byte(b3), &auditList)
					if data, ok := auditList["data"].(map[string]interface{}); ok {
						if total, ok := data["total"]; ok {
							fmt.Printf("  [OK] audit_logs 中已有 %v 条 snapshot 记录\n", total)
						}
					}
				}
			}
		}
	}

	// 4. 测试 BOM Guard - 列出风险规则
	fmt.Println("\n--- 4. BOM Guard 风险规则 (GET /bom-guard/risk-rules) ---")
	code, b = get(token, "/bom-guard/risk-rules")
	fmt.Printf("  HTTP %d\n", code)
	if code == 200 {
		var rules map[string]interface{}
		json.Unmarshal([]byte(b), &rules)
		if data, ok := rules["data"].([]interface{}); ok {
			fmt.Printf("  [OK] 加载了 %d 条风险规则\n", len(data))
		} else if data, ok := rules["data"].(map[string]interface{}); ok {
			if items, ok := data["items"].([]interface{}); ok {
				fmt.Printf("  [OK] 加载了 %d 条风险规则\n", len(items))
			} else {
				fmt.Printf("  [OK] 风险规则响应: %s\n", truncate(b, 200))
			}
		}
	}

	// 5. 测试 BOM Guard - 操作日志
	fmt.Println("\n--- 5. BOM Guard 操作日志 (GET /bom-guard/operations/logs) ---")
	code, b = get(token, "/bom-guard/operations/logs?page=1&page_size=3")
	fmt.Printf("  HTTP %d\n  %s\n", code, truncate(b, 200))

	// 6. 测试 BOM Guard 沙箱状态
	fmt.Println("\n--- 6. BOM Guard 沙箱统计 (GET /bom-guard/admin/sandbox-stats) ---")
	code, b = get(token, "/bom-guard/admin/sandbox-stats")
	fmt.Printf("  HTTP %d\n  %s\n", code, truncate(b, 250))

	// 7. 数据库健康
	fmt.Println("\n--- 7. 数据库健康检查 ---")
	code, b = get(token, "/health")
	fmt.Printf("  HTTP %d\n  %s\n", code, truncate(b, 200))

	// 8. 关键业务数据
	fmt.Println("\n--- 8. 关键业务数据量统计 ---")
	endpoints := []struct{ name, path string }{
		{"项目", "/projects?page=1&page_size=1"},
		{"BOM", "/production/boms?page=1&page_size=1"},
		{"采购订单", "/purchase/orders?page=1&page_size=1"},
		{"生产工单", "/production/orders?page=1&page_size=1"},
		{"合同", "/contracts?page=1&page_size=1"},
		{"发票", "/finance/invoices?page=1&page_size=1"},
		{"客户", "/logistics/customers?page=1&page_size=1"},
		{"供应商", "/purchase/suppliers?page=1&page_size=1"},
		{"物料", "/purchase/materials?page=1&page_size=1"},
		{"3D模型", "/model-assets?page=1&page_size=1"},
	}
	for _, e := range endpoints {
		code, b := get(token, e.path)
		if code == 200 {
			var m map[string]interface{}
			json.Unmarshal([]byte(b), &m)
			if data, ok := m["data"].(map[string]interface{}); ok {
				if total, ok := data["total"]; ok {
					fmt.Printf("  %s: %v 条\n", e.name, total)
				} else {
					fmt.Printf("  %s: 已加载 (结构无 total)\n", e.name)
				}
			}
		}
	}

	fmt.Println("\n============================================")
	fmt.Println("  [DONE] 端到端验证完成")
	fmt.Println("============================================")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
