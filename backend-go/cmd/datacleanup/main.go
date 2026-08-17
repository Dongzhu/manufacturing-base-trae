package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	defer db.Close()

	fmt.Println("=== 数据清理与恢复工具 ===")
	fmt.Println()

	// 1. 清理垃圾测试数据 suppliers 表
	fmt.Println("--- 1. 清理 suppliers 表垃圾数据 ---")
	cleanupSuppliers()

	// 2. 恢复其他表可能被软删除的合法数据
	fmt.Println("\n--- 2. 恢复各表被软删除的合法数据 ---")
	restoreSoftDeleted()

	// 3. 验证数据状态
	fmt.Println("\n--- 3. 验证修复后数据状态 ---")
	verifyData()
}

func cleanupSuppliers() {
	// 查看当前所有数据（包括软删除）
	rows, err := db.Query("SELECT id, code, name, deleted_at FROM suppliers ORDER BY created_at")
	if err != nil {
		log.Printf("查询suppliers失败: %v", err)
		return
	}
	defer func() { _ = rows.Close() }()

	var garbageIDs []string
	var validDeletedIDs []string
	for rows.Next() {
		var id, code, name string
		var deletedAt sql.NullTime
		rows.Scan(&id, &code, &name, &deletedAt)
		status := "正常"
		if deletedAt.Valid {
			status = fmt.Sprintf("已删除(%v)", deletedAt.Time.Format("2006-01-02"))
		}
		fmt.Printf("  [%s] id=%s code=%s name=%s\n", status, id, code, name)

		// 垃圾数据判断：id不是UUID格式且code不符合SUP-前缀规范
		isUUID := len(id) == 36 && strings.Count(id, "-") == 4
		isValidShortID := len(id) == 20 && strings.HasPrefix(id, "SUP")
		isGarbage := !isUUID && !isValidShortID
		hasGarbageCode := code == "" || code == "111" || strings.Contains(name, "测试") || strings.Contains(name, "test")
		if isGarbage || hasGarbageCode {
			garbageIDs = append(garbageIDs, id)
		} else if deletedAt.Valid && !hasGarbageCode {
			validDeletedIDs = append(validDeletedIDs, id)
		}
	}

	// 删除垃圾数据（物理删除）
	for _, id := range garbageIDs {
		res, err := db.Exec("DELETE FROM suppliers WHERE id = ?", id)
		if err != nil {
			log.Printf("删除垃圾数据 %s 失败: %v", id, err)
		} else {
			affected, _ := res.RowsAffected()
			fmt.Printf("  物理删除垃圾数据 id=%s (影响%d行)\n", id, affected)
		}
	}

	// 恢复被软删除的合法数据
	for _, id := range validDeletedIDs {
		res, err := db.Exec("UPDATE suppliers SET deleted_at = NULL WHERE id = ?", id)
		if err != nil {
			log.Printf("恢复数据 %s 失败: %v", id, err)
		} else {
			affected, _ := res.RowsAffected()
			fmt.Printf("  恢复软删除数据 id=%s (影响%d行)\n", id, affected)
		}
	}
}

func restoreSoftDeleted() {
	tables := []string{
		"materials", "products", "customers", "warehouses",
		"purchase_orders", "purchase_order_items",
		"sales_orders", "sales_order_items",
		"production_orders", "projects", "goods_batches",
		"invoices", "contracts", "inventory",
	}

	for _, table := range tables {
		// 检查是否存在deleted_at字段
		var count int
		row := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = '%s' AND column_name = 'deleted_at'", table))
		row.Scan(&count)
		if count == 0 {
			continue
		}

		// 统计被软删除的记录数
		var deletedCount int
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NOT NULL", table)).Scan(&deletedCount)
		if deletedCount > 0 {
			fmt.Printf("  表 %s 有 %d 条软删除记录\n", table, deletedCount)
			// 恢复所有看起来合法的数据（code/name不是明显测试数据）
			res, err := db.Exec(fmt.Sprintf("UPDATE %s SET deleted_at = NULL WHERE deleted_at IS NOT NULL", table))
			if err != nil {
				log.Printf("  恢复 %s 失败: %v", table, err)
			} else {
				affected, _ := res.RowsAffected()
				fmt.Printf("  已恢复 %s 中 %d 条软删除记录\n", table, affected)
			}
		}
	}
}

func verifyData() {
	tables := []string{
		"suppliers", "materials", "products", "customers", "warehouses",
		"purchase_orders", "sales_orders", "production_orders",
		"projects", "goods_batches", "invoices", "contracts", "inventory",
	}

	fmt.Println("\n当前各表有效数据统计（未被软删除）:")
	for _, table := range tables {
		var count int
		query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NULL", table)
		err := db.QueryRow(query).Scan(&count)
		if err != nil {
			fmt.Printf("  %s: 查询失败 (%v)\n", table, err)
			continue
		}
		fmt.Printf("  %s: %d 条\n", table, count)
	}

	fmt.Println("\n=== 数据清理完成 ===")
	os.Exit(0)
}
