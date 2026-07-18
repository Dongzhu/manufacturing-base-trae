package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing-new?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Printf("连接数据库失败: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	sqlFile := "d:/dev/manufacturing-base-trae/database/seed_data/130_complete_full_link_seed.sql"
	content, err := os.ReadFile(sqlFile)
	if err != nil {
		fmt.Printf("读取SQL文件失败: %v\n", err)
		os.Exit(1)
	}

	// 分割SQL语句并执行
	statements := strings.Split(string(content), ";")
	successCount := 0
	errorCount := 0

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		// 跳过空行和注释
		lines := strings.Split(stmt, "\n")
		valid := false
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "--") {
				valid = true
				break
			}
		}
		if !valid {
			continue
		}
		_, err := db.Exec(stmt)
		if err != nil {
			errStr := err.Error()
			// 忽略重复键和外键已存在的错误
			if strings.Contains(errStr, "Duplicate entry") || strings.Contains(errStr, "already exists") {
				successCount++
				continue
			}
			fmt.Printf("执行SQL失败(已跳过): %v\nSQL: %.150s...\n", err, stmt)
			errorCount++
		} else {
			successCount++
		}
	}

	fmt.Printf("导入完成: 成功 %d 条, 失败(已跳过) %d 条\n", successCount, errorCount)
}
