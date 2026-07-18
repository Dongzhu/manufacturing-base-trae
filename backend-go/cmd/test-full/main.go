package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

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

type TestCase struct {
	Name       string
	Method     string
	Path       string
	Body       string
	NeedAuth   bool
	StatusCode int
	Success    bool
}

func main() {
	fmt.Println("=== 智能制造全链路管控系统 - 全面功能测试 ===")

	baseURL := "http://localhost:15055/api/v1"
	feURL := "http://localhost:15057/api/v1"

	var token string
	var testsPassed, testsFailed int

	fmt.Println("【阶段1】认证模块测试")
	fmt.Println("===================")

	// 测试登录
	loginBody := strings.NewReader(`{"username":"admin","password":"admin123"}`)
	resp, err := http.Post(baseURL+"/auth/login", "application/json", loginBody)
	if err != nil {
		fmt.Printf("✗ 登录请求失败: %v\n", err)
		return
	}
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()

	var loginResp LoginResp
	json.Unmarshal(body, &loginResp)
	if loginResp.Code == 0 && loginResp.Data.AccessToken != "" {
		token = loginResp.Data.AccessToken
		fmt.Printf("✓ 登录成功 (Token长度: %d)\n", len(token))
		testsPassed++
	} else {
		fmt.Printf("✗ 登录失败: %s\n", loginResp.Message)
		testsFailed++
	}

	// 测试获取当前用户
	req, _ := http.NewRequest("GET", baseURL+"/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	r, err := client.Do(req)
	if err != nil {
		fmt.Printf("✗ 获取当前用户失败: %v\n", err)
		testsFailed++
	} else {
		body, _ := ioutil.ReadAll(r.Body)
		r.Body.Close()
		var apiResp APIResp
		json.Unmarshal(body, &apiResp)
		if apiResp.Code == 0 {
			fmt.Println("✓ 获取当前用户成功")
			testsPassed++
		} else {
			fmt.Printf("✗ 获取当前用户失败: %s\n", apiResp.Message)
			testsFailed++
		}
	}

	fmt.Println("\n【阶段2】核心API接口测试")
	fmt.Println("=====================")

	testCases := []TestCase{
		{"仪表盘汇总", "GET", "/dashboard/summary", "", true, 200, true},
		{"能力实体列表", "GET", "/capabilities/entities", "", true, 200, true},
		{"系统设置", "GET", "/settings", "", true, 200, true},
		{"客户列表", "GET", "/logistics/customers", "", true, 200, true},
		{"供应商列表", "GET", "/purchase/suppliers", "", true, 200, true},
		{"项目列表", "GET", "/projects", "", true, 200, true},
		{"采购订单列表", "GET", "/purchase/orders", "", true, 200, true},
		{"生产订单列表", "GET", "/production/orders", "", true, 200, true},
		{"销售订单列表", "GET", "/logistics/sales-orders", "", true, 200, true},
		{"物料列表", "GET", "/purchase/materials", "", true, 200, true},
		{"仓库列表", "GET", "/warehouse/warehouses", "", true, 200, true},
		{"库存列表", "GET", "/warehouse/inventory", "", true, 200, true},
		{"出库单列表", "GET", "/warehouse/outbound", "", true, 200, true},
		{"合同列表", "GET", "/contracts", "", true, 200, true},
		{"质检列表", "GET", "/quality/inspections", "", true, 200, true},
		{"产品列表", "GET", "/production/products", "", true, 200, true},
		{"发货单列表", "GET", "/logistics/shipments", "", true, 200, true},
		{"发票列表", "GET", "/finance/invoices", "", true, 200, true},
		{"付款列表", "GET", "/finance/payments", "", true, 200, true},
		{"验收记录", "GET", "/field/acceptances", "", true, 200, true},
		{"安装记录", "GET", "/field/installations", "", true, 200, true},
		{"资产列表", "GET", "/field/assets", "", true, 200, true},
		{"用户列表", "GET", "/auth/users", "", true, 200, true},
	}

	for _, tc := range testCases {
		req, _ := http.NewRequest(tc.Method, baseURL+tc.Path, nil)
		if tc.NeedAuth {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		r, err := client.Do(req)
		if err != nil {
			fmt.Printf("✗ %-16s: 请求失败 - %v\n", tc.Name, err)
			testsFailed++
			continue
		}

		body, _ := ioutil.ReadAll(r.Body)
		r.Body.Close()

		var apiResp APIResp
		json.Unmarshal(body, &apiResp)

		if r.StatusCode == tc.StatusCode && apiResp.Code == 0 {
			fmt.Printf("✓ %-16s: [OK]\n", tc.Name)
			testsPassed++
		} else {
			fmt.Printf("✗ %-16s: [%d] %s\n", tc.Name, r.StatusCode, apiResp.Message)
			testsFailed++
		}
	}

	fmt.Println("\n【阶段3】前端代理联调测试")
	fmt.Println("=====================")

	// 通过前端代理登录
	feLoginBody := strings.NewReader(`{"username":"admin","password":"admin123"}`)
	feResp, err := http.Post(feURL+"/auth/login", "application/json", feLoginBody)
	if err != nil {
		fmt.Printf("✗ 前端代理登录失败: %v\n", err)
		testsFailed++
	} else {
		body, _ := ioutil.ReadAll(feResp.Body)
		feResp.Body.Close()
		var feLoginResp LoginResp
		json.Unmarshal(body, &feLoginResp)
		if feLoginResp.Code == 0 {
			fmt.Println("✓ 前端代理登录成功")
			testsPassed++
		} else {
			fmt.Printf("✗ 前端代理登录失败: %s\n", feLoginResp.Message)
			testsFailed++
		}
	}

	// 前端代理健康检查
	feHealth, _ := http.Get("http://localhost:15057/health")
	if feHealth != nil {
		body, _ := ioutil.ReadAll(feHealth.Body)
		feHealth.Body.Close()
		fmt.Printf("✓ 前端代理健康检查: %s\n", string(body)[:min(80, len(body))])
		testsPassed++
	}

	fmt.Println("\n【阶段4】业务流程测试")
	fmt.Println("===================")

	// 测试创建项目（使用时间戳确保唯一性）
	timestamp := time.Now().Format("20060102150405")
	createProjectBody := fmt.Sprintf(`{
		"name": "测试项目-%s",
		"code": "TEST-AUTO-%s",
		"customer": "00000000-0000-0000-0000-000000000001",
		"remark": "自动化测试创建的项目"
	}`, timestamp, timestamp)
	req, _ = http.NewRequest("POST", baseURL+"/projects", bytes.NewBufferString(createProjectBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	r, err = client.Do(req)
	if err != nil {
		fmt.Printf("✗ 创建项目失败: %v\n", err)
		testsFailed++
	} else {
		body, _ := ioutil.ReadAll(r.Body)
		r.Body.Close()
		var apiResp APIResp
		json.Unmarshal(body, &apiResp)
		if apiResp.Code == 0 {
			fmt.Println("✓ 创建项目成功")
			testsPassed++
		} else {
			fmt.Printf("✗ 创建项目失败: %s\n", apiResp.Message)
			testsFailed++
		}
	}

	// 测试创建销售订单
	createSalesOrderBody := `{
		"customer_id": "61000001-0000-0000-0000-000000000001",
		"items": [
			{
				"product_id": "550e8400-e29b-41d4-a716-446655440009",
				"quantity": 10,
				"unit_price": 100.00
			}
		]
	}`
	req, _ = http.NewRequest("POST", baseURL+"/logistics/sales-orders", bytes.NewBufferString(createSalesOrderBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	r, err = client.Do(req)
	if err != nil {
		fmt.Printf("✗ 创建销售订单失败: %v\n", err)
		testsFailed++
	} else {
		body, _ := ioutil.ReadAll(r.Body)
		r.Body.Close()
		var apiResp APIResp
		json.Unmarshal(body, &apiResp)
		if apiResp.Code == 0 {
			fmt.Println("✓ 创建销售订单成功")
			testsPassed++
		} else {
			fmt.Printf("✗ 创建销售订单失败: %s\n", apiResp.Message)
			testsFailed++
		}
	}

	fmt.Println("\n【阶段5】安全测试")
	fmt.Println("===============")

	// 测试未授权访问
	req, _ = http.NewRequest("GET", baseURL+"/auth/me", nil)
	r, err = client.Do(req)
	if err != nil {
		fmt.Printf("✗ 未授权测试失败: %v\n", err)
		testsFailed++
	} else {
		if r.StatusCode == 401 {
			fmt.Println("✓ 未授权访问被拒绝 (401)")
			testsPassed++
		} else {
			fmt.Printf("✗ 未授权访问未被正确拒绝: %d\n", r.StatusCode)
			testsFailed++
		}
		r.Body.Close()
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("测试完成: 通过=%d, 失败=%d, 总计=%d\n", testsPassed, testsFailed, testsPassed+testsFailed)

	if testsFailed == 0 {
		fmt.Println("✓ 所有测试通过！")
	} else {
		fmt.Printf("✗ 存在 %d 个失败测试，需要排查\n", testsFailed)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
