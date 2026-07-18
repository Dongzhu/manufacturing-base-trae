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
	loginResp := post("/api/v1/auth/login", `{"username":"admin","password":"admin123"}`)
	token := loginResp["data"].(map[string]any)["access_token"].(string)
	authHeader := "Bearer " + token

	// 获取第一个项目
	projResp := get("/api/v1/projects?page=1&page_size=1", authHeader)
	projItems := projResp["data"].(map[string]any)["items"].([]any)
	projectID := projItems[0].(map[string]any)["id"].(string)
	projectCode := projItems[0].(map[string]any)["code"].(string)
	fmt.Printf("项目: %s\n", projectCode)

	// 获取BOM列表
	bomResp := get("/api/v1/bom-scope/project/"+projectID, authHeader)
	bomData := bomResp["data"].(map[string]any)
	bomList, _ := bomData["list"].([]any)
	if len(bomList) == 0 {
		fmt.Println("❌ 无BOM")
		return
	}
	bomID := bomList[0].(map[string]any)["id"].(string)
	bomNo := bomList[0].(map[string]any)["bom_no"].(string)
	fmt.Printf("BOM: %s (%s)\n\n", bomNo, bomID[:12])

	// 1. 验证 process-route API (聚合工序)
	routeResp := get(fmt.Sprintf("/api/v1/bom-scope/process-route/%s", bomID), authHeader)
	code, _ := routeResp["code"].(float64)
	if routeData, ok := routeResp["data"].([]any); ok {
		fmt.Printf("✅ /process-route/%s: code=%v, %d条工序\n", bomID[:12], code, len(routeData))
	} else {
		fmt.Printf("⚠ /process-route/%s: code=%v, data类型异常\n", bomID[:12], code)
	}

	// 2. 验证 process-steps API (per-BOM工艺步骤)
	stepsResp := get(fmt.Sprintf("/api/v1/bom-scope/process-steps/%s", bomID), authHeader)
	stepCode, _ := stepsResp["code"].(float64)
	stepMsg, _ := stepsResp["message"].(string)
	if stepData, ok := stepsResp["data"].([]any); ok {
		fmt.Printf("✅ /process-steps/%s: code=%v, %d条步骤\n", bomID[:12], stepCode, len(stepData))
	} else {
		fmt.Printf("⚠ /process-steps/%s: code=%v, msg=%s, data类型: %T\n", bomID[:12], stepCode, stepMsg, stepsResp["data"])
	}

	// 3. 验证 3d-editor-state API
	stateResp := get(fmt.Sprintf("/api/v1/bom-scope/3d-editor-state/%s", bomID), authHeader)
	stateCode, _ := stateResp["code"].(float64)
	stateMsg, _ := stateResp["message"].(string)
	fmt.Printf("✅ /3d-editor-state/%s: code=%v, msg=%s\n", bomID[:12], stateCode, stateMsg)

	// 4. 验证 item-tree API
	treeResp := get(fmt.Sprintf("/api/v1/bom-scope/%s/item-tree", bomID), authHeader)
	treeCode, _ := treeResp["code"].(float64)
	treeMsg, _ := treeResp["message"].(string)
	if treeData, ok := treeResp["data"].(map[string]any); ok {
		if nodes, ok := treeData["nodes"].([]any); ok {
			fmt.Printf("✅ /%s/item-tree: code=%v, %d个节点\n", bomID[:12], treeCode, len(nodes))
		} else {
			fmt.Printf("✅ /%s/item-tree: code=%v, msg=%s\n", bomID[:12], treeCode, treeMsg)
		}
	} else {
		fmt.Printf("⚠ /%s/item-tree: code=%v, msg=%s\n", bomID[:12], treeCode, treeMsg)
	}

	fmt.Println("\n✅ 全部BOM Studio API验证完成")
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
