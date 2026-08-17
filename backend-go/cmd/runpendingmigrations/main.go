package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("Ping失败: %v", err)
	}
	fmt.Println("✓ MySQL连接成功")

	migrationsDir := "../database/migrations"
	migrations := []string{
		"000059_fix_projects_customer_name.up.sql",
		"000060_add_bom_items_unique_constraint.up.sql",
		"000061_add_soft_delete_critical_tables.up.sql",
		"000062_add_equipment_process_workreport.up.sql",
	}

	success, skip, warn := 0, 0, 0

	for _, m := range migrations {
		path := filepath.Join(migrationsDir, m)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			fmt.Printf("⏭ 跳过 %s (文件不存在)\n", m)
			continue
		}

		content, err := ioutil.ReadFile(path)
		if err != nil {
			log.Printf("读取 %s 失败: %v", m, err)
			continue
		}

		fmt.Printf("\n=== 应用: %s ===\n", m)
		// 清理注释
		cleaned := cleanSQL(string(content))
		// 按 ; 分割语句（跳过 DELIMITER 之类的块）
		stmts := splitStatements(cleaned)
		for i, stmt := range stmts {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			// 跳过注释语句
			upper := strings.ToUpper(stmt)
			if strings.HasPrefix(upper, "--") || strings.HasPrefix(upper, "/*") || strings.HasPrefix(upper, "SET @") {
				continue
			}

			// 处理 MySQL 不支持的 IF NOT EXISTS
			stmt = fixMySQLSyntax(stmt)

			_, err := db.Exec(stmt)
			if err != nil {
				if isIgnorable(err) {
					skip++
					fmt.Printf("  [%d] ⏭ 已存在\n", i+1)
				} else {
					warn++
					fmt.Printf("  [%d] ⚠ %s\n", i+1, errStr(err))
				}
			} else {
				success++
				fmt.Printf("  [%d] ✓\n", i+1)
			}
		}
	}

	fmt.Printf("\n✅ 迁移完成! 成功:%d 跳过:%d 警告:%d\n", success, skip, warn)
}

func cleanSQL(content string) string {
	var lines []string
	inBlock := false
	for _, line := range strings.Split(content, "\n") {
		lt := strings.TrimSpace(line)
		if strings.HasPrefix(lt, "/*") {
			inBlock = true
			continue
		}
		if lt == "*/" || strings.HasPrefix(lt, "*/") {
			inBlock = false
			continue
		}
		if inBlock || strings.HasPrefix(lt, "--") {
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func splitStatements(content string) []string {
	var result []string
	var cur strings.Builder
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		cur.WriteString(trimmed)
		cur.WriteString(" ")
		if strings.HasSuffix(trimmed, ";") {
			stmt := strings.TrimSpace(cur.String())
			stmt = strings.TrimSuffix(stmt, ";") + ";"
			result = append(result, stmt)
			cur.Reset()
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		if !strings.HasSuffix(s, ";") {
			s += ";"
		}
		result = append(result, s)
	}
	return result
}

func fixMySQLSyntax(stmt string) string {
	upper := strings.ToUpper(stmt)
	// MySQL 不支持 ADD COLUMN IF NOT EXISTS
	if strings.Contains(upper, "ADD COLUMN IF NOT EXISTS") {
		return "-- SKIP: " + stmt
	}
	// MySQL 8.0.29+ 才支持 CREATE INDEX IF NOT EXISTS
	if strings.Contains(upper, "CREATE INDEX IF NOT EXISTS") {
		return "-- SKIP: " + stmt
	}
	return stmt
}

func isIgnorable(err error) bool {
	s := err.Error()
	return strings.Contains(s, "1062") ||
		strings.Contains(s, "1060") ||
		strings.Contains(s, "1061") ||
		strings.Contains(s, "1213") ||
		strings.Contains(s, "1205") ||
		strings.Contains(s, "already exists")
}

func errStr(err error) string {
	s := err.Error()
	if idx := strings.Index(s, ":"); idx >= 0 {
		return strings.TrimSpace(s[idx+2:])
	}
	return s
}
