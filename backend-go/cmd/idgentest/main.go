package main

import (
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
)

func main() {
	fmt.Println("=== ID生成器测试 ===")
	fmt.Println("\n【ID编码规则说明】")
	fmt.Println("  格式: [前缀][日期][随机码]")
	fmt.Println("  前缀: 2-4位大写字母，标识模块类型")
	fmt.Println("  日期: 6位数字，格式为YYMMDD")
	fmt.Println("  随机码: 2-6位十六进制字符")
	fmt.Println()

	fmt.Println("=== 1. 各模块ID生成测试 ===")
	
	modules := []string{
		"project", "goods_batch", "material", "product", "bom", "bom_item",
		"purchase_order", "sales_order", "production_order", "shipment",
		"invoice", "payment", "warehouse", "customer", "supplier",
		"contract", "delivery_receipt", "installation", "acceptance", "asset",
	}
	
	for _, module := range modules {
		id := idgen.GenerateByModule(module)
		fmt.Printf("  %-20s -> %s (长度: %d)\n", module, id, len(id))
	}

	fmt.Println("\n=== 2. ID验证测试 ===")
	
	testCases := []string{
		"PRJ260619abcd",    // 有效ID
		"BOM260619123",     // 有效ID
		"MAT261301abcd",    // 无效月份
		"PRJ260632abcd",    // 无效日期
		"prj260619abcd",    // 小写前缀
		"P260619abcd",      // 前缀太短
		"TOOLONG260619abcd", // 前缀太长
		"PRJ260619",        // 缺少随机部分
		"PRJ260619ab",      // 有效，最短随机码
	}
	
	for _, tc := range testCases {
		result := idgen.ValidateID(tc)
		status := "✅"
		if !result.Valid {
			status = "❌"
		}
		fmt.Printf("  %s %-20s -> %s\n", status, tc, result.Message)
		if result.Valid {
			fmt.Printf("       模块类型: %s, 日期: %s, 随机码: %s\n", 
				result.ModuleType, result.Date, result.Random)
		}
	}

	fmt.Println("\n=== 3. 模块前缀映射 ===")
	prefixes := idgen.GetModulePrefixes()
	for module, prefix := range prefixes {
		fmt.Printf("  %-20s -> %s\n", module, prefix)
	}

	fmt.Println("\n=== 测试完成 ===")
}
