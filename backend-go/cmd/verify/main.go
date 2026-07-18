package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// 综合多角度验证测试
const (
	baseURL = "http://localhost:15055/api/v1"
)

type TestResult struct {
	Name    string
	Passed  bool
	Message string
}

var results []TestResult

func httpReq(method, path, token string, body interface{}) (*http.Response, []byte) {
	var reqBody io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(b)
	}
	req, _ := http.NewRequest(method, baseURL+path, reqBody)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func addResult(name string, passed bool, msg string) {
	results = append(results, TestResult{name, passed, msg})
	icon := "✓"
	if !passed {
		icon = "✗"
	}
	fmt.Printf("  %s %s: %s\n", icon, name, msg)
}

func mustOK(name string, resp *http.Response, data []byte) {
	if resp != nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		addResult(name, true, fmt.Sprintf("HTTP %d", resp.StatusCode))
	} else {
		code := 0
		if resp != nil {
			code = resp.StatusCode
		}
		addResult(name, false, fmt.Sprintf("HTTP %d, Body: %s", code, string(data)))
	}
}

func main() {
	fmt.Println("============================================================")
	fmt.Println(" 智能制造全链路管控系统 - 多角度综合验证测试")
	fmt.Println("============================================================")
	fmt.Println()

	// ============ 阶段1：认证与权限数据流 ============
	fmt.Println("【阶段1】认证与权限数据流")
	fmt.Println("------------------------------------------------")

	// 1.1 未授权访问应被拒绝
	{
		resp, data := httpReq("GET", "/auth/me", "", nil)
		if resp != nil && resp.StatusCode == 401 {
			addResult("未授权访问 /auth/me 被拒绝", true, "HTTP 401")
		} else {
			code := 0
			if resp != nil {
				code = resp.StatusCode
			}
			addResult("未授权访问 /auth/me 被拒绝", false, fmt.Sprintf("HTTP %d, %s", code, string(data)))
		}
	}

	// 1.2 错误密码应被拒绝
	{
		resp, data := httpReq("POST", "/auth/login", "", map[string]string{"username": "admin", "password": "wrongpass"})
		if resp != nil && resp.StatusCode == 401 {
			addResult("错误密码登录被拒绝", true, "HTTP 401")
		} else {
			code := 0
			if resp != nil {
				code = resp.StatusCode
			}
			addResult("错误密码登录被拒绝", false, fmt.Sprintf("HTTP %d, %s", code, string(data)))
		}
	}

	// 1.3 正确登录
	var token string
	{
		resp, data := httpReq("POST", "/auth/login", "", map[string]string{"username": "admin", "password": "admin123"})
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Code int `json:"code"`
				Data struct {
					AccessToken string `json:"access_token"`
					User        struct {
						ID       string `json:"id"`
						Username string `json:"username"`
					} `json:"user"`
				} `json:"data"`
			}
			if err := json.Unmarshal(data, &d); err == nil && d.Data.AccessToken != "" {
				token = d.Data.AccessToken
				addResult("管理员登录成功", true, fmt.Sprintf("Token长度=%d, User=%s", len(token), d.Data.User.Username))
			} else {
				addResult("管理员登录成功", false, fmt.Sprintf("解析失败: %s", string(data)))
			}
		} else {
			addResult("管理员登录成功", false, string(data))
		}
	}

	// 1.4 携带token获取当前用户
	{
		resp, data := httpReq("GET", "/auth/me", token, nil)
		if resp != nil && resp.StatusCode == 200 {
			addResult("获取当前用户", true, string(data)[:min(80, len(data))])
		} else {
			addResult("获取当前用户", false, string(data))
		}
	}

	// ============ 阶段2：业务流 - 项目→批次→现场作业→质量检验 ============
	fmt.Println()
	fmt.Println("【阶段2】完整业务流：项目→批次→签收→安装→验收")
	fmt.Println("------------------------------------------------")

	// 2.1 创建项目
	timestamp := time.Now().Format("20060102150405")
	var projectID string
	{
		body := map[string]interface{}{
			"code":     fmt.Sprintf("E2E-%s", timestamp),
			"name":     fmt.Sprintf("E2E验证项目-%s", timestamp),
			"customer": "61000001-0000-0000-0000-000000000001",
			"remark":   "端到端测试",
		}
		resp, data := httpReq("POST", "/projects", token, body)
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Data struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			json.Unmarshal(data, &d)
			projectID = d.Data.ID
			addResult("创建项目", true, fmt.Sprintf("ID=%s", projectID))
		} else {
			addResult("创建项目", false, string(data))
		}
	}

	// 2.2 验证项目能正确查询
	{
		resp, data := httpReq("GET", "/projects/"+projectID, token, nil)
		mustOK("查询新建项目", resp, data)
	}

	// 2.3 验证项目能按 project_id 过滤
	{
		resp, data := httpReq("GET", "/projects?project_id="+projectID, token, nil)
		if resp != nil && resp.StatusCode == 200 && bytes.Contains(data, []byte(projectID)) {
			addResult("按project_id过滤项目", true, "包含新建项目ID")
		} else {
			addResult("按project_id过滤项目", false, string(data)[:min(120, len(data))])
		}
	}

	// 2.4 采购订单 CRUD
	var purchaseOrderID string
	{
		body := map[string]interface{}{
			"project_id":  projectID,
			"supplier_id": "550e8400-e29b-41d4-a716-446655440001",
			"items": []map[string]interface{}{
				{"material_id": "550e8400-e29b-41d4-a716-446655440004", "quantity": 5, "unit_price": 100.0},
			},
		}
		resp, data := httpReq("POST", "/purchase/orders", token, body)
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Data struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			json.Unmarshal(data, &d)
			purchaseOrderID = d.Data.ID
			if purchaseOrderID == "" {
				var d2 struct {
					ID string `json:"id"`
				}
				json.Unmarshal(data, &d2)
				purchaseOrderID = d2.ID
			}
			addResult("创建采购订单", true, fmt.Sprintf("ID=%s", purchaseOrderID))
		} else {
			addResult("创建采购订单", false, string(data)[:min(200, len(data))])
		}
	}

	// 2.5 按 project_id 过滤采购订单
	{
		resp, data := httpReq("GET", "/purchase/orders?project_id="+projectID, token, nil)
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Data struct {
					Items []map[string]interface{} `json:"items"`
					Total int                      `json:"total"`
				} `json:"data"`
			}
			json.Unmarshal(data, &d)
			if d.Data.Total > 0 {
				addResult("按project_id过滤采购订单", true, fmt.Sprintf("total=%d", d.Data.Total))
			} else {
				addResult("按project_id过滤采购订单", false, "total=0")
			}
		} else {
			addResult("按project_id过滤采购订单", false, string(data))
		}
	}

	// 2.6 创建签收记录（现场模块）
	var deliveryID string
	{
		body := map[string]interface{}{
			"project_id":   projectID,
			"status":       "draft",
			"remark":       "E2E测试签收",
			"doc_no":       fmt.Sprintf("DR-E2E-%s", timestamp),
			"received_qty": 5,
			"material_id":  "550e8400-e29b-41d4-a716-446655440008",
		}
		resp, data := httpReq("POST", "/field/delivery-receipts", token, body)
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Data struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			json.Unmarshal(data, &d)
			deliveryID = d.Data.ID
			addResult("创建签收记录", true, fmt.Sprintf("ID=%s", deliveryID))
		} else {
			addResult("创建签收记录", false, string(data)[:min(200, len(data))])
		}
	}

	// 2.7 按 project_id 过滤签收记录
	{
		resp, data := httpReq("GET", "/field/delivery-receipts?project_id="+projectID, token, nil)
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Data struct {
					Total int `json:"total"`
				} `json:"data"`
			}
			json.Unmarshal(data, &d)
			if d.Data.Total > 0 {
				addResult("按project_id过滤签收记录", true, fmt.Sprintf("total=%d", d.Data.Total))
			} else {
				addResult("按project_id过滤签收记录", false, "total=0")
			}
		} else {
			addResult("按project_id过滤签收记录", false, string(data))
		}
	}

	// 2.8 创建资产记录
	{
		body := map[string]interface{}{
			"project_id": projectID,
			"status":     "draft",
			"doc_no":     fmt.Sprintf("AST-E2E-%s", timestamp),
			"asset_no":   fmt.Sprintf("ASSET-%s", timestamp),
			"name":       "E2E测试资产",
		}
		resp, data := httpReq("POST", "/field/assets", token, body)
		if resp != nil && resp.StatusCode == 200 {
			addResult("创建资产记录", true, "200 OK")
		} else {
			addResult("创建资产记录", false, string(data)[:min(200, len(data))])
		}
	}

	// ============ 阶段3：CRUD 一致性 ============
	fmt.Println()
	fmt.Println("【阶段3】CRUD 数据一致性")
	fmt.Println("------------------------------------------------")

	// 3.1 客户 CRUD
	{
		body := map[string]interface{}{"code": fmt.Sprintf("CUST-E2E-%s", timestamp), "name": "E2E测试客户"}
		resp, data := httpReq("POST", "/logistics/customers", token, body)
		var customerID string
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Data struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			json.Unmarshal(data, &d)
			customerID = d.Data.ID
			if customerID == "" {
				var d2 struct {
					ID string `json:"id"`
				}
				json.Unmarshal(data, &d2)
				customerID = d2.ID
			}
			addResult("创建客户", true, customerID)
		} else {
			addResult("创建客户", false, string(data))
		}

		if customerID != "" {
			resp, data = httpReq("GET", "/logistics/customers/"+customerID, token, nil)
			mustOK("读取客户", resp, data)

			resp, data = httpReq("PUT", "/logistics/customers/"+customerID, token, map[string]string{"name": "E2E客户(已修改)"})
			mustOK("更新客户", resp, data)

			resp, data = httpReq("DELETE", "/logistics/customers/"+customerID, token, nil)
			mustOK("删除客户", resp, data)

			resp, data = httpReq("GET", "/logistics/customers/"+customerID, token, nil)
			if resp != nil && resp.StatusCode == 404 {
				addResult("删除后查询客户返回404", true, "404 OK")
			} else {
				code := 0
				if resp != nil {
					code = resp.StatusCode
				}
				addResult("删除后查询客户返回404", false, fmt.Sprintf("HTTP %d", code))
			}
		}
	}

	// 3.2 项目 更新 → 读取 → 删除
	{
		resp, data := httpReq("PUT", "/projects/"+projectID, token, map[string]string{"remark": "E2E更新测试"})
		mustOK("更新项目", resp, data)

		resp, data = httpReq("GET", "/projects/"+projectID, token, nil)
		if resp != nil && resp.StatusCode == 200 && bytes.Contains(data, []byte("E2E更新测试")) {
			addResult("项目更新后能读取新值", true, "包含新remark")
		} else {
			addResult("项目更新后能读取新值", false, string(data)[:min(200, len(data))])
		}
	}

	// ============ 阶段4：工作上下文过滤联动 ============
	fmt.Println()
	fmt.Println("【阶段4】工作上下文过滤联动")
	fmt.Println("------------------------------------------------")

	// 4.1 不带参数时返回全局数据
	{
		resp, data := httpReq("GET", "/projects", token, nil)
		if resp != nil && resp.StatusCode == 200 {
			var d struct {
				Data struct {
					Total int `json:"total"`
				} `json:"data"`
			}
			json.Unmarshal(data, &d)
			addResult("无过滤查询项目", true, fmt.Sprintf("total=%d", d.Data.Total))
		} else {
			addResult("无过滤查询项目", false, string(data))
		}
	}

	// 4.2 业务上下文组合过滤：project_id+batch_id
	{
		resp, data := httpReq("GET", "/field/delivery-receipts?project_id="+projectID+"&page=1&page_size=10", token, nil)
		if resp != nil && resp.StatusCode == 200 {
			addResult("project_id组合过滤", true, "200 OK")
		} else {
			addResult("project_id组合过滤", false, string(data)[:min(200, len(data))])
		}
	}

	// 4.3 列表各模块的过滤能力测试
	modules := []struct {
		api   string
		label string
	}{
		{"/logistics/sales-orders?project_id=" + projectID, "销售订单按项目过滤"},
		{"/production/orders?project_id=" + projectID, "生产工单按项目过滤"},
		{"/finance/invoices?project_id=" + projectID, "发票按项目过滤"},
		{"/logistics/shipments?project_id=" + projectID, "发货单按项目过滤"},
		{"/quality/inspections?project_id=" + projectID, "质检按项目过滤"},
		{"/purchase/orders?project_id=" + projectID, "采购订单按项目过滤"},
		{"/warehouse/outbound?project_id=" + projectID, "出库单按项目过滤"},
		{"/contracts?project_id=" + projectID, "合同按项目过滤"},
		{"/field/installations?project_id=" + projectID, "安装记录按项目过滤"},
		{"/field/acceptances?project_id=" + projectID, "验收记录按项目过滤"},
		{"/field/assets?project_id=" + projectID, "资产按项目过滤"},
	}
	for _, m := range modules {
		resp, data := httpReq("GET", m.api, token, nil)
		if resp != nil && resp.StatusCode == 200 {
			addResult(m.label, true, "200 OK")
		} else {
			code := 0
			if resp != nil {
				code = resp.StatusCode
			}
			addResult(m.label, false, fmt.Sprintf("HTTP %d, %s", code, string(data)[:min(80, len(data))]))
		}
	}

	// ============ 阶段5：清理测试数据 ============
	fmt.Println()
	fmt.Println("【阶段5】清理测试数据")
	fmt.Println("------------------------------------------------")

	// 5.1 删除签收记录
	if deliveryID != "" {
		resp, data := httpReq("DELETE", "/field/delivery-receipts/"+deliveryID, token, nil)
		mustOK("删除签收记录", resp, data)
	}

	// 5.2 删除项目
	if projectID != "" {
		resp, data := httpReq("DELETE", "/projects/"+projectID, token, nil)
		mustOK("删除项目", resp, data)
	}

	// ============ 阶段6：前端代理联调 ============
	fmt.Println()
	fmt.Println("【阶段6】前端代理联调")
	fmt.Println("------------------------------------------------")

	// 6.1 前端代理 15057 → 15055
	{
		req, _ := http.NewRequest("POST", "http://localhost:15057/api/v1/auth/login", bytes.NewBuffer([]byte(`{"username":"admin","password":"admin123"}`)))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			addResult("前端代理登录", false, err.Error())
		} else {
			_, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 {
				addResult("前端代理登录", true, "HTTP 200")
			} else {
				addResult("前端代理登录", false, fmt.Sprintf("HTTP %d", resp.StatusCode))
			}
		}
	}

	{
		req, _ := http.NewRequest("GET", "http://localhost:15057/api/v1/health", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			addResult("前端代理健康检查", false, err.Error())
		} else {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 {
				addResult("前端代理健康检查", true, fmt.Sprintf("HTTP 200, %s", string(body)[:min(80, len(body))]))
			} else {
				addResult("前端代理健康检查", false, fmt.Sprintf("HTTP %d", resp.StatusCode))
			}
		}
	}

	// ============ 汇总 ============
	fmt.Println()
	fmt.Println("============================================================")
	pass, fail := 0, 0
	for _, r := range results {
		if r.Passed {
			pass++
		} else {
			fail++
		}
	}
	fmt.Printf("测试结果：%d 个用例，通过 %d，失败 %d\n", pass+fail, pass, fail)
	if fail > 0 {
		fmt.Println()
		fmt.Println("=== 失败用例详情 ===")
		for _, r := range results {
			if !r.Passed {
				fmt.Printf("  ✗ %s: %s\n", r.Name, r.Message)
			}
		}
	}
	fmt.Println("============================================================")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
