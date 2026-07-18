package main

import (
	"context"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	ctx := context.Background()

	fmt.Println("=== 数据精度修正 ===")
	fmt.Println()

	// 修正1: bom_items 表 - quantity 根据单位决定是否为整数
	fmt.Println("【修正1】bom_items.quantity 整数字段修正")
	var bomItems []struct {
		ID       uint
		Quantity float64
		Unit     string
	}
	db.WithContext(ctx).Table("bom_items").Select("id, quantity, unit").Find(&bomItems)

	integerUnits := map[string]bool{
		"个": true, "件": true, "台": true, "套": true, "组": true, "对": true, "双": true,
		"张": true, "本": true, "册": true, "份": true, "批": true, "箱": true,
		"袋": true, "包": true, "桶": true, "卷": true, "盒": true,
		"辆": true, "艘": true, "架": true, "列": true, "部": true,
		"pcs": true, "set": true, "unit": true, "item": true, "pc": true,
	}

	fixedCount := 0
	for _, item := range bomItems {
		unit := item.Unit
		if unit == "" {
			unit = "pcs"
		}
		isInt := integerUnits[unit]
		var newQty interface{}

		if isInt {
			if item.Quantity != float64(int64(item.Quantity)) {
				newQty = gorm.Expr("ROUND(quantity, 0)")
				fixedCount++
			}
		} else {
			newQty = gorm.Expr("ROUND(quantity, 2)")
			fixedCount++
		}

		if newQty != nil {
			db.WithContext(ctx).Table("bom_items").Where("id = ?", item.ID).Update("quantity", newQty)
		}
	}
	fmt.Printf("  - 修正 bom_items 数量: %d 条\n", fixedCount)

	// 修正2: inventory 表 - quantity 应为整数
	fmt.Println("\n【修正2】inventory.quantity 整数字段修正")
	result := db.WithContext(ctx).Table("inventory").
		Where("quantity != ROUND(quantity, 0)").
		Updates(map[string]interface{}{
			"quantity": gorm.Expr("ROUND(quantity, 0)"),
			"reserved_qty": gorm.Expr("ROUND(reserved_qty, 0)"),
		})
	fmt.Printf("  - 修正 inventory 数量字段: %d 条\n", result.RowsAffected)

	// 修正3: inventory_transactions 表
	fmt.Println("\n【修正3】inventory_transactions 数量字段修正")
	db.WithContext(ctx).Table("inventory_transactions").
		Where("quantity != ROUND(quantity, 0) OR before_qty != ROUND(before_qty, 0) OR after_qty != ROUND(after_qty, 0)").
		Updates(map[string]interface{}{
			"quantity":   gorm.Expr("ROUND(quantity, 0)"),
			"before_qty": gorm.Expr("ROUND(before_qty, 0)"),
			"after_qty":  gorm.Expr("ROUND(after_qty, 0)"),
		})
	fmt.Printf("  - 修正 inventory_transactions 数量字段\n")

	// 修正4: production_orders 表 - planned_qty 和 actual_qty 应为整数
	fmt.Println("\n【修正4】production_orders 数量字段修正")
	db.WithContext(ctx).Table("production_orders").
		Where("planned_qty != ROUND(planned_qty, 0)").
		Updates(map[string]interface{}{
			"planned_qty": gorm.Expr("ROUND(planned_qty, 0)"),
		})
	db.WithContext(ctx).Table("production_orders").
		Where("actual_qty != ROUND(actual_qty, 0)").
		Updates(map[string]interface{}{
			"actual_qty": gorm.Expr("ROUND(actual_qty, 0)"),
		})
	fmt.Printf("  - 修正 production_orders 数量字段\n")

	// 修正5: projects 表 - quantity 应为整数
	fmt.Println("\n【修正5】projects.quantity 整数字段修正")
	db.WithContext(ctx).Table("projects").
		Where("quantity != ROUND(quantity, 0)").
		Updates(map[string]interface{}{
			"quantity": gorm.Expr("ROUND(quantity, 0)"),
		})
	fmt.Printf("  - 修正 projects.quantity 为整数\n")

	// 修正6: work_reports 表 - qty 应为整数
	fmt.Println("\n【修正6】work_reports.qty 整数字段修正")
	db.WithContext(ctx).Table("work_reports").
		Where("qty != ROUND(qty, 0)").
		Updates(map[string]interface{}{
			"qty": gorm.Expr("ROUND(qty, 0)"),
		})
	fmt.Printf("  - 修正 work_reports.qty 为整数\n")

	// 修正7: contract_items 数量字段
	fmt.Println("\n【修正7】contract_items 数量字段修正")
	db.WithContext(ctx).Table("contract_items").
		Where("quantity != ROUND(quantity, 0)").
		Updates(map[string]interface{}{
			"quantity": gorm.Expr("ROUND(quantity, 0)"),
		})
	fmt.Printf("  - 修正 contract_items.quantity 为整数\n")

	// 修正8: purchase_order_items 数量字段
	fmt.Println("\n【修正8】purchase_order_items 数量字段修正")
	db.WithContext(ctx).Table("purchase_order_items").
		Where("quantity != ROUND(quantity, 0)").
		Updates(map[string]interface{}{
			"quantity": gorm.Expr("ROUND(quantity, 0)"),
		})
	fmt.Printf("  - 修正 purchase_order_items.quantity 为整数\n")

	// 修正9: sales_order_items 数量字段
	fmt.Println("\n【修正9】sales_order_items 数量字段修正")
	db.WithContext(ctx).Table("sales_order_items").
		Where("quantity != ROUND(quantity, 0)").
		Updates(map[string]interface{}{
			"quantity": gorm.Expr("ROUND(quantity, 0)"),
		})
	fmt.Printf("  - 修正 sales_order_items.quantity 为整数\n")

	// 修正10: goods_batches 表 - 批次数量应为整数
	fmt.Println("\n【修正10】goods_batches.quantity 整数字段修正")
	db.WithContext(ctx).Table("goods_batches").
		Where("quantity != ROUND(quantity, 0)").
		Updates(map[string]interface{}{
			"quantity": gorm.Expr("ROUND(quantity, 0)"),
		})
	fmt.Printf("  - 修正 goods_batches.quantity 为整数\n")

	// 修正11: invoice_items 数量和金额字段
	fmt.Println("\n【修正11】invoice_items 数量和金额字段修正")
	db.WithContext(ctx).Table("invoice_items").
		Where("quantity != ROUND(quantity, 0)").
		Updates(map[string]interface{}{
			"quantity": gorm.Expr("ROUND(quantity, 0)"),
		})
	db.WithContext(ctx).Table("invoice_items").
		Where("unit_price != ROUND(unit_price, 2)").
		Update("unit_price", gorm.Expr("ROUND(unit_price, 2)"))
	db.WithContext(ctx).Table("invoice_items").
		Where("amount != ROUND(amount, 2)").
		Update("amount", gorm.Expr("ROUND(amount, 2)"))
	db.WithContext(ctx).Table("invoice_items").
		Where("tax_amount != ROUND(tax_amount, 2)").
		Update("tax_amount", gorm.Expr("ROUND(tax_amount, 2)"))
	fmt.Printf("  - 修正 invoice_items 数量和金额字段\n")

	// 修正12: invoices 金额字段
	fmt.Println("\n【修正12】invoices 金额字段修正")
	db.WithContext(ctx).Table("invoices").
		Where("total_amount != ROUND(total_amount, 2)").
		Update("total_amount", gorm.Expr("ROUND(total_amount, 2)"))
	db.WithContext(ctx).Table("invoices").
		Where("tax_amount != ROUND(tax_amount, 2)").
		Update("tax_amount", gorm.Expr("ROUND(tax_amount, 2)"))
	db.WithContext(ctx).Table("invoices").
		Where("amount_excl_tax != ROUND(amount_excl_tax, 2)").
		Update("amount_excl_tax", gorm.Expr("ROUND(amount_excl_tax, 2)"))
	fmt.Printf("  - 修正 invoices 金额字段\n")

	// 修正13: contract_items 金额字段
	fmt.Println("\n【修正13】contract_items 金额字段修正")
	db.WithContext(ctx).Table("contract_items").
		Where("unit_price != ROUND(unit_price, 2)").
		Update("unit_price", gorm.Expr("ROUND(unit_price, 2)"))
	db.WithContext(ctx).Table("contract_items").
		Where("amount != ROUND(amount, 2)").
		Update("amount", gorm.Expr("ROUND(amount, 2)"))
	db.WithContext(ctx).Table("contract_items").
		Where("tax_amount != ROUND(tax_amount, 2)").
		Update("tax_amount", gorm.Expr("ROUND(tax_amount, 2)"))
	db.WithContext(ctx).Table("contract_items").
		Where("total_amount != ROUND(total_amount, 2)").
		Update("total_amount", gorm.Expr("ROUND(total_amount, 2)"))
	fmt.Printf("  - 修正 contract_items 金额字段\n")

	// 修正14: contracts 金额字段
	fmt.Println("\n【修正14】contracts 金额字段修正")
	db.WithContext(ctx).Table("contracts").
		Where("total_amount != ROUND(total_amount, 2)").
		Update("total_amount", gorm.Expr("ROUND(total_amount, 2)"))
	fmt.Printf("  - 修正 contracts.total_amount\n")

	// 修正15: purchase_order_items 金额字段
	fmt.Println("\n【修正15】purchase_order_items 金额字段修正")
	db.WithContext(ctx).Table("purchase_order_items").
		Where("unit_price != ROUND(unit_price, 2)").
		Update("unit_price", gorm.Expr("ROUND(unit_price, 2)"))
	db.WithContext(ctx).Table("purchase_order_items").
		Where("amount != ROUND(amount, 2)").
		Update("amount", gorm.Expr("ROUND(amount, 2)"))
	fmt.Printf("  - 修正 purchase_order_items 金额字段\n")

	// 修正16: purchase_orders 金额字段
	fmt.Println("\n【修正16】purchase_orders 金额字段修正")
	db.WithContext(ctx).Table("purchase_orders").
		Where("total_amount != ROUND(total_amount, 2)").
		Update("total_amount", gorm.Expr("ROUND(total_amount, 2)"))
	fmt.Printf("  - 修正 purchase_orders.total_amount\n")

	// 修正17: sales_order_items 金额字段
	fmt.Println("\n【修正17】sales_order_items 金额字段修正")
	db.WithContext(ctx).Table("sales_order_items").
		Where("unit_price != ROUND(unit_price, 2)").
		Update("unit_price", gorm.Expr("ROUND(unit_price, 2)"))
	db.WithContext(ctx).Table("sales_order_items").
		Where("amount != ROUND(amount, 2)").
		Update("amount", gorm.Expr("ROUND(amount, 2)"))
	fmt.Printf("  - 修正 sales_order_items 金额字段\n")

	// 修正18: sales_orders 金额字段
	fmt.Println("\n【修正18】sales_orders 金额字段修正")
	db.WithContext(ctx).Table("sales_orders").
		Where("total_amount != ROUND(total_amount, 2)").
		Update("total_amount", gorm.Expr("ROUND(total_amount, 2)"))
	fmt.Printf("  - 修正 sales_orders.total_amount\n")

	// 修正19: cash_receipts 金额字段（用户截图显示的已付款金额）
	fmt.Println("\n【修正19】cash_receipts 金额字段修正")
	db.WithContext(ctx).Table("cash_receipts").
		Where("amount != ROUND(amount, 2)").
		Update("amount", gorm.Expr("ROUND(amount, 2)"))
	db.WithContext(ctx).Table("cash_receipts").
		Where("amount_base != ROUND(amount_base, 2)").
		Update("amount_base", gorm.Expr("ROUND(amount_base, 2)"))
	fmt.Printf("  - 修正 cash_receipts 金额字段\n")

	// 修正20: cash_receipt_write_offs 金额字段
	fmt.Println("\n【修正20】cash_receipt_write_offs 金额字段修正")
	db.WithContext(ctx).Table("cash_receipt_write_offs").
		Where("write_off_amount != ROUND(write_off_amount, 2)").
		Update("write_off_amount", gorm.Expr("ROUND(write_off_amount, 2)"))
	fmt.Printf("  - 修正 cash_receipt_write_offs 金额字段\n")

	// 修正21: cash_receipt_summaries 金额字段
	fmt.Println("\n【修正21】cash_receipt_summaries 金额字段修正")
	db.WithContext(ctx).Table("cash_receipt_summaries").
		Where("total_amount != ROUND(total_amount, 2)").
		Update("total_amount", gorm.Expr("ROUND(total_amount, 2)"))
	db.WithContext(ctx).Table("cash_receipt_summaries").
		Where("reconciled_amount != ROUND(reconciled_amount, 2)").
		Update("reconciled_amount", gorm.Expr("ROUND(reconciled_amount, 2)"))
	db.WithContext(ctx).Table("cash_receipt_summaries").
		Where("pending_amount != ROUND(pending_amount, 2)").
		Update("pending_amount", gorm.Expr("ROUND(pending_amount, 2)"))
	fmt.Printf("  - 修正 cash_receipt_summaries 金额字段\n")

	// 修正22: payments 金额字段
	fmt.Println("\n【修正22】payments 金额字段修正")
	db.WithContext(ctx).Table("payments").
		Where("amount != ROUND(amount, 2)").
		Update("amount", gorm.Expr("ROUND(amount, 2)"))
	fmt.Printf("  - 修正 payments 金额字段\n")

	// 修正23: customs_payment_certificates 金额字段
	fmt.Println("\n【修正23】customs_payment_certificates 金额字段修正")
	db.WithContext(ctx).Table("customs_payment_certificates").
		Where("dutiable_value != ROUND(dutiable_value, 2)").
		Update("dutiable_value", gorm.Expr("ROUND(dutiable_value, 2)"))
	db.WithContext(ctx).Table("customs_payment_certificates").
		Where("customs_duty != ROUND(customs_duty, 2)").
		Update("customs_duty", gorm.Expr("ROUND(customs_duty, 2)"))
	db.WithContext(ctx).Table("customs_payment_certificates").
		Where("import_vat != ROUND(import_vat, 2)").
		Update("import_vat", gorm.Expr("ROUND(import_vat, 2)"))
	fmt.Printf("  - 修正 customs_payment_certificates 金额字段\n")

	fmt.Println("\n=== 数据精度修正完成 ===")
}
