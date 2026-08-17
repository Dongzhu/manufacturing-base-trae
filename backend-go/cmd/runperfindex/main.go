package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

// Run a single migration file directly (DELIMITER-aware).
func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: runperfindex <file.sql>")
	}
	file := os.Args[1]

	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("ping: %v", err)
	}
	fmt.Println("✓ MySQL connected")

	content, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatalf("read file: %v", err)
	}

	// Convert DELIMITER blocks to single-statement blocks suitable for multiStatements.
	stmts := splitMySQL(string(content))
	success, skip, warn := 0, 0, 0
	for i, stmt := range stmts {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if strings.HasPrefix(strings.ToUpper(stmt), "--") {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			if isIgnorable(err) {
				skip++
				fmt.Printf("  [%d] ⏭ 已存在: %s\n", i+1, errStr(err))
			} else {
				warn++
				fmt.Printf("  [%d] ⚠ %s\n", i+1, errStr(err))
			}
		} else {
			success++
			fmt.Printf("  [%d] ✓\n", i+1)
		}
	}
	fmt.Printf("\n✅ 迁移完成! 成功:%d 跳过:%d 警告:%d\n", success, skip, warn)
}

// splitMySQL splits SQL into statements respecting DELIMITER directives.
func splitMySQL(content string) []string {
	delim := ";"
	var out []string
	var buf strings.Builder
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		upper := strings.ToUpper(trim)
		if strings.HasPrefix(upper, "DELIMITER ") {
			delim = strings.TrimSpace(trim[len("DELIMITER "):])
			if buf.Len() > 0 {
				out = append(out, buf.String())
				buf.Reset()
			}
			continue
		}
		buf.WriteString(line)
		buf.WriteString("\n")
		if strings.HasSuffix(trim, delim) {
			stmt := strings.TrimSpace(buf.String())
			// strip trailing delimiter
			stmt = strings.TrimSuffix(stmt, delim)
			stmt = strings.TrimSpace(stmt)
			if delim != ";" {
				// custom delimiter — leave whole block as one statement
				stmt = strings.TrimSpace(buf.String())
			}
			if stmt != "" {
				out = append(out, stmt)
			}
			buf.Reset()
		}
	}
	if buf.Len() > 0 {
		out = append(out, strings.TrimSpace(buf.String()))
	}
	return out
}

func isIgnorable(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "Duplicate") ||
		strings.Contains(s, "already exists") ||
		strings.Contains(s, "1060") ||
		strings.Contains(s, "1061") ||
		strings.Contains(s, "1091")
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}
	return msg
}
