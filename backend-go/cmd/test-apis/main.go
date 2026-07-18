package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

type LoginResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		AccessToken string `json:"access_token"`
		User        struct {
			Username string   `json:"username"`
			Roles    []string `json:"roles"`
		} `json:"user"`
	} `json:"data"`
}

type APIResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func main() {
	baseURL := "http://localhost:15055"

	fmt.Println("=== 业务 API 联调测试 ===")

	// 1. 登录获取 token
	fmt.Println("【1】登录测试")
	loginBody := strings.NewReader(`{"username":"admin","password":"admin123"}`)
	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", loginBody)
	if err != nil {
		fmt.Printf("登录请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var loginResp LoginResponse
	json.Unmarshal(body, &loginResp)

	if loginResp.Code != 0 {
		fmt.Printf("✗ 登录失败: %s\n", loginResp.Message)
		return
	}
	token := loginResp.Data.AccessToken
	fmt.Printf("✓ 登录成功\n")
	fmt.Printf("  用户名: %s\n", loginResp.Data.User.Username)
	fmt.Printf("  角色: %v\n", loginResp.Data.User.Roles)
	fmt.Printf("  Token长度: %d\n\n", len(token))

	// 2. 测试各个业务 API
	tests := []struct {
		name   string
		path   string
		method string
	}{
		{"获取当前用户信息", "/api/v1/auth/me", "GET"},
		{"获取用户列表", "/api/v1/auth/users", "GET"},
		{"获取仪表盘汇总", "/api/v1/dashboard/summary", "GET"},
		{"获取能力实体列表", "/api/v1/capabilities/entities", "GET"},
		{"获取系统设置", "/api/v1/settings", "GET"},
		{"获取客户列表", "/api/v1/logistics/customers", "GET"},
		{"获取供应商列表", "/api/v1/purchase/suppliers", "GET"},
		{"获取项目列表", "/api/v1/projects", "GET"},
		{"获取采购订单列表", "/api/v1/purchase/orders", "GET"},
		{"获取生产订单列表", "/api/v1/production/orders", "GET"},
		{"获取销售订单列表", "/api/v1/logistics/sales-orders", "GET"},
		{"获取物料列表", "/api/v1/purchase/materials", "GET"},
		{"获取仓库列表", "/api/v1/warehouse/warehouses", "GET"},
		{"获取库存列表", "/api/v1/warehouse/inventory", "GET"},
		{"获取出库单列表", "/api/v1/warehouse/outbound", "GET"},
		{"获取合同列表", "/api/v1/contracts", "GET"},
	}

	passCount := 0
	failCount := 0
	for _, t := range tests {
		req, _ := http.NewRequest(t.method, baseURL+t.path, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("✗ %s (%s): 请求失败: %v\n", t.name, t.path, err)
			failCount++
			continue
		}

		body, _ := ioutil.ReadAll(resp.Body)
		resp.Body.Close()

		var apiResp APIResponse
		json.Unmarshal(body, &apiResp)

		status := "✓"
		if resp.StatusCode >= 400 || apiResp.Code != 0 {
			status = "✗"
			failCount++
		} else {
			passCount++
		}

		msg := apiResp.Message
		if len(msg) > 50 {
			msg = msg[:50] + "..."
		}
		fmt.Printf("%s %s: [%d] %s\n", status, t.name, resp.StatusCode, msg)
	}

	fmt.Printf("\n=== 测试结果 ===\n")
	fmt.Printf("通过: %d\n", passCount)
	fmt.Printf("失败: %d\n", failCount)
	fmt.Printf("总计: %d\n", passCount+failCount)
}
