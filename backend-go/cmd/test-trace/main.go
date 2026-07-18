package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

// Trace a purchase order through its full chain:
// purchase order -> production -> warehouse outbound -> quality -> contract linkage
type LoginResp struct {
	Code int `json:"code"`
	Data struct {
		AccessToken string `json:"access_token"`
	} `json:"data"`
}
type APIResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func mustGet(t, url, token string) (APIResp, int) {
	req, _ := http.NewRequest("GET", url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return APIResp{Code: -1, Message: err.Error()}, 0
	}
	body, _ := ioutil.ReadAll(r.Body)
	r.Body.Close()
	var resp APIResp
	json.Unmarshal(body, &resp)
	return resp, r.StatusCode
}

func main() {
	base := "http://localhost:15055"
	fmt.Println("=== 全链路追踪测试 ===")
	fmt.Println(time.Now().Format("2006-01-02 15:04:05"))

	// 登录
	r, _ := http.Post(base+"/api/v1/auth/login", "application/json",
		strings.NewReader(`{"username":"admin","password":"admin123"}`))
	body, _ := ioutil.ReadAll(r.Body)
	r.Body.Close()
	var lr LoginResp
	json.Unmarshal(body, &lr)
	if lr.Code != 0 {
		fmt.Println("登录失败")
		return
	}
	token := lr.Data.AccessToken
	fmt.Println("✓ 登录成功")

	// 1. 找一条采购订单，查其 trace
	fmt.Println("【1】采购订单 trace")
	pResp, _ := mustGet("GET", base+"/api/v1/purchase/orders?limit=1", token)
	var pData struct {
		Items []struct {
			ID         string `json:"id"`
			PurchaseNo string `json:"purchase_order_no"`
		} `json:"items"`
	}
	json.Unmarshal(pResp.Data, &pData)
	if len(pData.Items) == 0 {
		fmt.Println("  无采购订单")
	} else {
		pID := pData.Items[0].ID
		fmt.Printf("  测试订单: %s (ID=%s)\n", pData.Items[0].PurchaseNo, pID)
		trResp, code := mustGet("GET", base+"/api/v1/purchase/orders/"+pID+"/trace", token)
		if code == 200 && trResp.Code == 0 {
			var trace []map[string]interface{}
			json.Unmarshal(trResp.Data, &trace)
			fmt.Printf("  ✓ Trace 事件数: %d\n", len(trace))
		} else {
			fmt.Printf("  ✗ Trace 失败: [%d] %s\n", code, trResp.Message)
		}
	}

	// 2. 客户 trace
	fmt.Println("\n【2】客户列表分页 + 关联查询")
	cResp, _ := mustGet("GET", base+"/api/v1/logistics/customers?limit=3", token)
	var cData struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	json.Unmarshal(cResp.Data, &cData)
	fmt.Printf("  客户数: %d\n", len(cData.Items))
	for _, c := range cData.Items {
		fmt.Printf("    - %s\n", c.Name)
	}

	// 3. 项目 trace
	fmt.Println("\n【3】项目层级")
	prResp, _ := mustGet("GET", base+"/api/v1/projects?limit=3", token)
	fmt.Printf("  项目接口: %d\n", prResp.Code)

	// 4. 合同 trace
	fmt.Println("\n【4】合同列表 + 关联销售/采购")
	ctResp, _ := mustGet("GET", base+"/api/v1/contracts?limit=3", token)
	var ctData struct {
		Items []struct {
			ID     string `json:"id"`
			Number string `json:"contract_no"`
		} `json:"items"`
	}
	json.Unmarshal(ctResp.Data, &ctData)
	fmt.Printf("  合同数: %d\n", len(ctData.Items))
	for _, c := range ctData.Items {
		fmt.Printf("    - %s\n", c.Number)
	}

	// 5. 仪表盘汇总
	fmt.Println("\n【5】仪表盘汇总")
	dResp, _ := mustGet("GET", base+"/api/v1/dashboard/summary", token)
	var dData map[string]interface{}
	json.Unmarshal(dResp.Data, &dData)
	fmt.Printf("  仪表盘数据项: %d\n", len(dData))
	for k := range dData {
		fmt.Printf("    - %s\n", k)
	}

	// 6. 全链路 trace 接口
	fmt.Println("\n【6】Traceability graph")
	gResp, code := mustGet("GET", base+"/api/v1/traceability/graph?aggregate_type=purchase_order", token)
	if code == 200 && gResp.Code == 0 {
		fmt.Println("  ✓ Graph 接口正常")
	} else {
		fmt.Printf("  - Graph: [%d] %s\n", code, gResp.Message)
	}

	fmt.Println("\n=== 全链路测试完成 ===")
}
