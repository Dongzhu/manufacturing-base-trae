package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	baseURL := "http://localhost:15055"

	fmt.Println("=== 视频监控项目数据查询 ===")

	// 1. 查询所有项目
	fmt.Println("1. 项目列表 (projects)")
	fmt.Println("   --------------------")
	resp, err := http.Get(baseURL + "/api/v1/projects?page=1&page_size=50")
	if err != nil {
		fmt.Println("   API请求失败:", err)
		os.Exit(1)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var result map[string]interface{}
	json.Unmarshal(body, &result)

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		fmt.Println("   数据格式错误")
		os.Exit(1)
	}

	items, ok := data["items"].([]interface{})
	if !ok {
		fmt.Println("   无项目数据")
	} else {
		fmt.Printf("   共 %d 个项目:\n", len(items))
		for _, item := range items {
			p := item.(map[string]interface{})
			code := p["code"]
			name := p["name"]
			stage := p["current_stage"]
			flow := p["flow_line_id"]
			fmt.Printf("   - [%s] %s\n", code, name)
			fmt.Printf("     阶段: %s | 流程线: %s\n", stage, flow)
		}
	}

	// 2. 查询物料
	fmt.Println("\n2. 物料主数据 (materials)")
	fmt.Println("   -----------------------")
	resp2, _ := http.Get(baseURL + "/api/v1/materials?page=1&page_size=100")
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()

	var matResult map[string]interface{}
	json.Unmarshal(body2, &matResult)

	matData, _ := matResult["data"].(map[string]interface{})
	matItems, _ := matData["items"].([]interface{})
	fmt.Printf("   共 %d 个物料:\n", len(matItems))

	// 分类显示视频监控物料
	videoCategories := map[string][]string{
		"视频设备":   {},
		"存储设备":   {},
		"网络设备":   {},
		"安装设备":   {},
		"防雷设备":   {},
		"服务器":    {},
		"电源设备":   {},
		"通信设备":   {},
		"线缆":     {},
		"安装配件":   {},
	}

	for _, item := range matItems {
		m := item.(map[string]interface{})
		cat := m["category"].(string)
		for k := range videoCategories {
			if strings.Contains(cat, k) || strings.Contains(m["name"].(string), "摄像机") ||
				strings.Contains(m["name"].(string), "NVR") ||
				strings.Contains(m["name"].(string), "交换机") ||
				strings.Contains(m["name"].(string), "立杆") ||
				strings.Contains(m["name"].(string), "防雷") {
				fmt.Printf("   - [%s] %s | %s\n", m["code"], m["name"], cat)
				break
			}
		}
	}

	// 3. 查询采购订单
	fmt.Println("\n3. 采购订单 (purchase_orders)")
	fmt.Println("   --------------------------")
	resp3, _ := http.Get(baseURL + "/api/v1/purchase-orders?page=1&page_size=50")
	body3, _ := io.ReadAll(resp3.Body)
	resp3.Body.Close()

	var poResult map[string]interface{}
	json.Unmarshal(body3, &poResult)

	poData, _ := poResult["data"].(map[string]interface{})
	poItems, _ := poData["items"].([]interface{})
	fmt.Printf("   共 %d 个采购订单:\n", len(poItems))
	for i, item := range poItems {
		if i >= 10 {
			fmt.Printf("   ... 还有 %d 个订单\n", len(poItems)-10)
			break
		}
		p := item.(map[string]interface{})
		fmt.Printf("   - [%s] 供应商: %s | 金额: %.2f | 状态: %s\n",
			p["order_no"], p["supplier_id"], p["total_amount"], p["status"])
	}

	// 4. 查询销售订单
	fmt.Println("\n4. 销售订单 (sales_orders)")
	fmt.Println("   ------------------------")
	resp4, _ := http.Get(baseURL + "/api/v1/sales-orders?page=1&page_size=50")
	body4, _ := io.ReadAll(resp4.Body)
	resp4.Body.Close()

	var soResult map[string]interface{}
	json.Unmarshal(body4, &soResult)

	soData, _ := soResult["data"].(map[string]interface{})
	soItems, _ := soData["items"].([]interface{})
	fmt.Printf("   共 %d 个销售订单:\n", len(soItems))
	for i, item := range soItems {
		if i >= 10 {
			fmt.Printf("   ... 还有 %d 个订单\n", len(soItems)-10)
			break
		}
		s := item.(map[string]interface{})
		fmt.Printf("   - [%s] 客户: %s | 金额: %.2f | 状态: %s\n",
			s["order_no"], s["customer_id"], s["total_amount"], s["status"])
	}

	// 5. 查询合同
	fmt.Println("\n5. 合同 (contracts)")
	fmt.Println("   -----------------")
	resp5, _ := http.Get(baseURL + "/api/v1/contracts?page=1&page_size=50")
	body5, _ := io.ReadAll(resp5.Body)
	resp5.Body.Close()

	var conResult map[string]interface{}
	json.Unmarshal(body5, &conResult)

	conData, _ := conResult["data"].(map[string]interface{})
	conItems, _ := conData["items"].([]interface{})
	fmt.Printf("   共 %d 个合同:\n", len(conItems))
	for i, item := range conItems {
		if i >= 10 {
			fmt.Printf("   ... 还有 %d 个合同\n", len(conItems)-10)
			break
		}
		c := item.(map[string]interface{})
		fmt.Printf("   - [%s] %s | 金额: %.2f | 状态: %s\n",
			c["contract_no"], c["title"], c["total_amount"], c["status"])
	}

	// 6. 查询批次
	fmt.Println("\n6. 批次 (goods_batches)")
	fmt.Println("   ---------------------")
	resp6, _ := http.Get(baseURL + "/api/v1/batches?page=1&page_size=50")
	body6, _ := io.ReadAll(resp6.Body)
	resp6.Body.Close()

	var batchResult map[string]interface{}
	json.Unmarshal(body6, &batchResult)

	batchData, _ := batchResult["data"].(map[string]interface{})
	batchItems, _ := batchData["items"].([]interface{})
	fmt.Printf("   共 %d 个批次:\n", len(batchItems))
	for i, item := range batchItems {
		if i >= 10 {
			fmt.Printf("   ... 还有 %d 个批次\n", len(batchItems)-10)
			break
		}
		b := item.(map[string]interface{})
		fmt.Printf("   - [%s] %s | 数量: %v | 阶段: %s\n",
			b["lot_no"], b["material_name"], b["quantity"], b["current_stage"])
	}

	// 7. 查询质检记录
	fmt.Println("\n7. 质检记录 (quality_inspections)")
	fmt.Println("   -----------------------------")
	resp7, _ := http.Get(baseURL + "/api/v1/quality/inspections?page=1&page_size=50")
	body7, _ := io.ReadAll(resp7.Body)
	resp7.Body.Close()

	var qiResult map[string]interface{}
	json.Unmarshal(body7, &qiResult)

	qiData, _ := qiResult["data"].(map[string]interface{})
	qiItems, _ := qiData["items"].([]interface{})
	fmt.Printf("   共 %d 条质检记录:\n", len(qiItems))
	for i, item := range qiItems {
		if i >= 5 {
			fmt.Printf("   ... 还有 %d 条记录\n", len(qiItems)-5)
			break
		}
		q := item.(map[string]interface{})
		fmt.Printf("   - [%s] 类型: %s | 结果: %s | 缺陷: %v\n",
			q["inspection_no"], q["inspection_type"], q["result"], q["defect_count"])
	}

	// 8. 查询现场文档
	fmt.Println("\n8. 现场文档 (field_documents)")
	fmt.Println("   --------------------------")
	resp8, _ := http.Get(baseURL + "/api/v1/field/documents?page=1&page_size=50")
	body8, _ := io.ReadAll(resp8.Body)
	resp8.Body.Close()

	var fdResult map[string]interface{}
	json.Unmarshal(body8, &fdResult)

	fdData, _ := fdResult["data"].(map[string]interface{})
	fdItems, _ := fdData["items"].([]interface{})
	fmt.Printf("   共 %d 条现场文档:\n", len(fdItems))
	for _, item := range fdItems {
		f := item.(map[string]interface{})
		fmt.Printf("   - [%s] 类型: %s | 状态: %s | 项目: %s\n",
			f["field_doc_no"], f["module_type"], f["status"], f["project_id"])
	}

	// 9. 查询供应商
	fmt.Println("\n9. 供应商 (suppliers)")
	fmt.Println("   ------------------")
	resp9, _ := http.Get(baseURL + "/api/v1/suppliers?page=1&page_size=50")
	body9, _ := io.ReadAll(resp9.Body)
	resp9.Body.Close()

	var supResult map[string]interface{}
	json.Unmarshal(body9, &supResult)

	supData, _ := supResult["data"].(map[string]interface{})
	supItems, _ := supData["items"].([]interface{})
	fmt.Printf("   共 %d 个供应商:\n", len(supItems))
	for _, item := range supItems {
		s := item.(map[string]interface{})
		rating := s["rating"]
		if rating == nil {
			rating = "N/A"
		}
		fmt.Printf("   - [%s] %s | 评级: %v | 状态: %s\n",
			s["code"], s["name"], rating, s["status"])
	}

	// 10. 查询库存
	fmt.Println("\n10. 库存 (inventory)")
	fmt.Println("   -----------------")
	resp10, _ := http.Get(baseURL + "/api/v1/warehouse/inventory?page=1&page_size=50")
	body10, _ := io.ReadAll(resp10.Body)
	resp10.Body.Close()

	var invResult map[string]interface{}
	json.Unmarshal(body10, &invResult)

	invData, _ := invResult["data"].(map[string]interface{})
	invItems, _ := invData["items"].([]interface{})
	fmt.Printf("   共 %d 条库存记录:\n", len(invItems))
	for i, item := range invItems {
		if i >= 10 {
			fmt.Printf("   ... 还有 %d 条记录\n", len(invItems)-10)
			break
		}
		in := item.(map[string]interface{})
		fmt.Printf("   - 物料: %s | 仓库: %s | 数量: %v | 批次: %s\n",
			in["material_id"], in["warehouse_id"], in["quantity"], in["lot_no"])
	}

	fmt.Println("\n=== 查询完成 ===")
}
