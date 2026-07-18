package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	baseURL := "http://localhost:8080/api/v1"
	client := &http.Client{Timeout: 10 * time.Second}

	loginBody := map[string]string{
		"username": "admin",
		"password": "admin123",
	}
	loginJSON, _ := json.Marshal(loginBody)
	loginResp, err := client.Post(baseURL+"/auth/login", "application/json", bytes.NewReader(loginJSON))
	if err != nil {
		fmt.Printf("[FAIL] 登录失败: %v\n", err)
		return
	}
	defer loginResp.Body.Close()

	var loginResult struct {
		Code int `json:"code"`
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	json.NewDecoder(loginResp.Body).Decode(&loginResult)
	if loginResult.Code != 0 || loginResult.Data.AccessToken == "" {
		bodyBytes, _ := io.ReadAll(loginResp.Body)
		fmt.Printf("[FAIL] 登录响应异常: %s\n", string(bodyBytes))
		return
	}
	token := loginResult.Data.AccessToken
	fmt.Println("[OK] 登录成功，获取Token")

	authReq := func(method, path string, body interface{}) *http.Request {
		var bodyReader io.Reader
		if body != nil {
			jsonData, _ := json.Marshal(body)
			bodyReader = bytes.NewReader(jsonData)
		}
		req, _ := http.NewRequest(method, baseURL+path, bodyReader)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		return req
	}

	testCount := 0
	passCount := 0

	testAPI := func(name string, req *http.Request, expectCode int) bool {
		testCount++
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("[FAIL] %s: 请求错误 %v\n", name, err)
			return false
		}
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != expectCode {
			fmt.Printf("[FAIL] %s: 状态码 %d (期望%d), 响应: %s\n", name, resp.StatusCode, expectCode, string(bodyBytes))
			return false
		}
		var result struct {
			Code int `json:"code"`
		}
		json.Unmarshal(bodyBytes, &result)
		if result.Code != 0 {
			fmt.Printf("[FAIL] %s: 业务码 %d, 响应: %s\n", name, result.Code, string(bodyBytes))
			return false
		}
		fmt.Printf("[OK] %s\n", name)
		passCount++
		return true
	}

	testAPI("获取工序配置", authReq("GET", "/mes/operations", nil), 200)
	testAPI("获取不良代码", authReq("GET", "/mes/defect-codes", nil), 200)
	testAPI("获取产线列表", authReq("GET", "/mes/production-lines", nil), 200)
	testAPI("获取工位列表", authReq("GET", "/mes/workstations", nil), 200)
	testAPI("获取看板统计", authReq("GET", "/mes/dashboard", nil), 200)

	genSNReq := map[string]interface{}{
		"product_id":        "TEST-PROD-001",
		"product_code":      "CAM-IPC-2000",
		"product_name":      "200万像素网络摄像机",
		"quantity":          5,
		"line_code":         "ASSY-L01",
		"project_id":        "",
		"batch_id":          "",
		"production_order_no": "PO-TEST-001",
	}
	testAPI("批量生成SN", authReq("POST", "/mes/sn/generate", genSNReq), 200)

	testAPI("查询SN列表", authReq("GET", "/mes/sn?page=1&page_size=10", nil), 200)

	testAPI("创建测试日志", authReq("POST", "/mes/test-logs", map[string]interface{}{
		"test_type":       "fct",
		"workstation":     "ASSY-L01-ST05",
		"equipment_id":    "FCT-101",
		"test_result":     "pass",
		"total_items":     20,
		"pass_items":      20,
		"fail_items":      0,
		"operator_id":     "admin",
		"operator_name":   "系统管理员",
		"test_program":    "CAM-IPC-V2.1",
		"duration_seconds": 45,
	}), 200)

	testAPI("查询测试日志", authReq("GET", "/mes/test-logs?page=1&page_size=10", nil), 200)

	testAPI("获取生产统计", authReq("GET", "/mes/stats?days=7", nil), 200)

	fmt.Printf("\n=== 测试结果: %d/%d 通过 ===\n", passCount, testCount)
	if passCount == testCount {
		fmt.Println("所有WMS/MES API测试通过!")
	} else {
		fmt.Printf("有 %d 个测试失败\n", testCount-passCount)
	}
}
