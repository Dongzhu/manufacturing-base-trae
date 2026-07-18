package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const base = "http://localhost:15055"

func main() {
	// 1. 登录
	loginResp := post("/api/v1/auth/login", `{"username":"admin","password":"admin123"}`)
	token := loginResp["data"].(map[string]any)["access_token"].(string)
	fmt.Printf("✅ 登录成功\n\n")

	authHeader := "Bearer " + token

	// 2. 获取前5个项目
	projResp := get("/api/v1/projects?page=1&page_size=5", authHeader)
	projItems := projResp["data"].(map[string]any)["items"].([]any)

	for _, pi := range projItems {
		pm := pi.(map[string]any)
		projectID := pm["id"].(string)
		projectCode := pm["code"].(string)
		projectName := pm["name"].(string)
		fmt.Printf("━━━ 项目: %s - %s ━━━\n", projectCode, projectName)

		// 获取BOM列表
		bomResp := get("/api/v1/bom-scope/project/"+projectID, authHeader)
		bomData := bomResp["data"].(map[string]any)
		bomList, _ := bomData["list"].([]any)
		bomTotal, _ := bomData["total"].(float64)
		fmt.Printf("  BOM总数: %d\n", int64(bomTotal))

		for _, bi := range bomList {
			bm := bi.(map[string]any)
			bomID := bm["id"].(string)
			scope, _ := bm["bom_scope"].(string)
			bomNo, _ := bm["bom_no"].(string)

			// 获取工序路由
			routeResp := get(fmt.Sprintf("/api/v1/bom-scope/process-route/%s", bomID), authHeader)
			code, _ := routeResp["code"].(float64)
			if code != 0 {
				fmt.Printf("  ❌ %s [%s] BOM工序路由查询失败: code=%v\n", bomNo, scope, code)
				continue
			}
			// data 可能是数组也可能是对象
			var stageCount int
			switch d := routeResp["data"].(type) {
			case []any:
				stageCount = len(d)
			case map[string]any:
				if s, ok := d["stages"].([]any); ok {
					stageCount = len(s)
				}
			}
			status := "✅"
			if stageCount == 0 {
				status = "⚠"
			}
			fmt.Printf("  %s [%s] %s → %d条工序\n", status, scope, bomNo, stageCount)
		}
		fmt.Println()
	}

	// 3. 验证BOM Guard风险规则
	guardResp := get("/api/v1/bom-guard/risk-rules", authHeader)
	guardData, _ := guardResp["data"].(map[string]any)
	if guardData != nil {
		rules, _ := guardData["items"].([]any)
		fmt.Printf("✅ BOM Guard风险规则: %d条\n", len(rules))
		for _, r := range rules {
			m := r.(map[string]any)
			action, _ := m["action"].(string)
			risk, _ := m["risk_level"].(string)
			level := 0
			if lv, ok := m["required_levels"].(float64); ok {
				level = int(lv)
			}
			fmt.Printf("   - %-20s → 风险%-6s, 审核%d级\n", action, risk, level)
		}
	}
}

func get(path, auth string) map[string]any {
	req, _ := http.NewRequest("GET", base+path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]any
	json.Unmarshal(body, &result)
	return result
}

func post(path, body string) map[string]any {
	req, _ := http.NewRequest("POST", base+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	var result map[string]any
	json.Unmarshal(respBody, &result)
	return result
}
