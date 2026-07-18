package main

import (
	"fmt"
	"log"
	"sort"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

func init() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
}

func main() {
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 获取所有表名
	var tables []string
	if err := database.Raw("SHOW TABLES").Scan(&tables).Error; err != nil {
		log.Fatalf("Failed to list tables: %v", err)
	}

	sort.Strings(tables)

	type TableInfo struct {
		Name  string
		Count int64
	}

	var results []TableInfo
	emptyTables := []string{}
	lowDataTables := []string{}

	for _, table := range tables {
		var count int64
		if err := database.Table(table).Count(&count).Error; err != nil {
			log.Printf("WARN: Failed to count %s: %v", table, err)
			continue
		}
		results = append(results, TableInfo{Name: table, Count: count})
		if count == 0 {
			emptyTables = append(emptyTables, table)
		} else if count < 3 {
			lowDataTables = append(lowDataTables, table)
		}
	}

	// 输出所有表统计
	fmt.Println("\n========== 数据库表统计 ==========")
	fmt.Printf("%-50s %10s\n", "表名", "记录数")
	fmt.Println("--------------------------------------------------------------")
	for _, r := range results {
		flag := ""
		if r.Count == 0 {
			flag = " [空]"
		} else if r.Count < 3 {
			flag = " [数据不足]"
		}
		fmt.Printf("%-50s %10d%s\n", r.Name, r.Count, flag)
	}
	fmt.Println("--------------------------------------------------------------")
	fmt.Printf("共 %d 张表\n", len(tables))

	// 输出空表
	if len(emptyTables) > 0 {
		fmt.Println("\n========== 空表 (需要补数据) ==========")
		for _, t := range emptyTables {
			fmt.Printf("  - %s\n", t)
		}
	}

	// 输出数据不足的表
	if len(lowDataTables) > 0 {
		fmt.Println("\n========== 数据不足的表 (< 3条) ==========")
		for _, t := range lowDataTables {
			fmt.Printf("  - %s\n", t)
		}
	}
}