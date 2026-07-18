package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

// Test the frontend Vite proxy: requests go to localhost:15057/api/v1/*
// and get proxied to the backend at localhost:15055.

type LoginResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		AccessToken string `json:"access_token"`
	} `json:"data"`
}

type APIResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func main() {
	feURL := "http://localhost:15057"
	beURL := "http://localhost:15055"

	fmt.Println("=== 前端 Vite 代理联调测试 ===")

	// 1. Login through Vite proxy
	fmt.Println("【1】通过 Vite 代理登录（15057 -> 15055）")
	loginBody := strings.NewReader(`{"username":"admin","password":"admin123"}`)
	resp, err := http.Post(feURL+"/api/v1/auth/login", "application/json", loginBody)
	if err != nil {
		fmt.Printf("✗ 前端代理请求失败: %v\n", err)
		return
	}
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	var loginResp LoginResp
	json.Unmarshal(body, &loginResp)
	if loginResp.Code != 0 {
		fmt.Printf("✗ 登录失败: %s\n", loginResp.Message)
		return
	}
	token := loginResp.Data.AccessToken
	fmt.Printf("✓ 登录成功 (前端代理 → 后端 OK)\n")
	fmt.Printf("  Token长度: %d\n\n", len(token))

	// 2. Health check
	fmt.Println("【2】健康检查（通过 Vite 代理）")
	resp, _ = http.Get(feURL + "/health")
	healthBody, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  /health 响应: %s\n", string(healthBody))

	// 3. Direct backend test for comparison
	fmt.Println("\n【3】直连后端对比测试")
	beResp, _ := http.Get(beURL + "/health")
	beBody, _ := ioutil.ReadAll(beResp.Body)
	beResp.Body.Close()
	fmt.Printf("  直连 /health 响应: %s\n", string(beBody))

	// 4. Test multiple endpoints through Vite proxy
	fmt.Println("\n【4】核心业务接口（通过 Vite 代理）")
	tests := []struct {
		name   string
		path   string
		method string
	}{
		{"当前用户", "/api/v1/auth/me", "GET"},
		{"系统设置", "/api/v1/settings", "GET"},
		{"客户列表", "/api/v1/logistics/customers", "GET"},
		{"项目列表", "/api/v1/projects", "GET"},
		{"采购订单", "/api/v1/purchase/orders", "GET"},
		{"销售订单", "/api/v1/logistics/sales-orders", "GET"},
		{"库存", "/api/v1/warehouse/inventory", "GET"},
		{"合同", "/api/v1/contracts", "GET"},
		{"出库单", "/api/v1/warehouse/outbound", "GET"},
		{"仪表盘", "/api/v1/dashboard/summary", "GET"},
	}

	pass, fail := 0, 0
	for _, t := range tests {
		req, _ := http.NewRequest(t.method, feURL+t.path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		client := &http.Client{}
		r, err := client.Do(req)
		if err != nil {
			fmt.Printf("✗ %-12s: %v\n", t.name, err)
			fail++
			continue
		}
		body, _ := ioutil.ReadAll(r.Body)
		r.Body.Close()
		var apiResp APIResp
		json.Unmarshal(body, &apiResp)
		if r.StatusCode >= 400 || apiResp.Code != 0 {
			fmt.Printf("✗ %-12s: [%d] %s\n", t.name, r.StatusCode, apiResp.Message)
			fail++
		} else {
			fmt.Printf("✓ %-12s: [%d] %s\n", t.name, r.StatusCode, apiResp.Message)
			pass++
		}
	}

	fmt.Printf("\n=== 联调结果 ===\n")
	fmt.Printf("通过: %d / 失败: %d / 总计: %d\n", pass, fail, pass+fail)
	if fail == 0 {
		fmt.Println("✓ 前后端联调全部通过")
	} else {
		fmt.Println("✗ 存在失败接口，需要排查")
	}
}
