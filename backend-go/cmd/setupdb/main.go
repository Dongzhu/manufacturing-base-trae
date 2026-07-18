// 确保目标数据库存在并在空库时导入 init-database.sql
package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsnStr := dsn.Load()
	dbName := dsn.MustDBName(dsnStr)
	fmt.Printf("=== 初始化数据库: %s ===\n", dbName)

	serverDSN := dsn.Server(dsnStr)
	db, err := sql.Open("mysql", serverDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "连接 MySQL 失败: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if _, err := db.Exec("CREATE DATABASE IF NOT EXISTS `" + dbName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		fmt.Fprintf(os.Stderr, "创建数据库失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ 数据库 %s 已就绪\n", dbName)

	target, err := sql.Open("mysql", dsnStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "连接目标库失败: %v\n", err)
		os.Exit(1)
	}
	defer target.Close()

	var tableCount int
	err = target.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_type = 'BASE TABLE'", dbName).Scan(&tableCount)
	if err != nil {
		fmt.Fprintf(os.Stderr, "查询表数量失败: %v\n", err)
		os.Exit(1)
	}

	if !hasCoreTables(target, dbName) {
		if tableCount > 0 {
			fmt.Printf("⚠ 表结构不完整（%d 张表），重建 %s ...\n", tableCount, dbName)
			if _, err := db.Exec("DROP DATABASE `" + dbName + "`"); err != nil {
				fmt.Fprintf(os.Stderr, "删除旧库失败: %v\n", err)
				os.Exit(1)
			}
			if _, err := db.Exec("CREATE DATABASE `" + dbName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
				fmt.Fprintf(os.Stderr, "重建数据库失败: %v\n", err)
				os.Exit(1)
			}
		}
		runInitSQL(target, dbName)
	} else {
		fmt.Printf("✓ 核心表已存在（共 %d 张表）\n", tableCount)
	}

	ensureLineageSchema(target)
}

func hasCoreTables(db *sql.DB, dbName string) bool {
	var c int
	err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name IN ('warehouses','projects','goods_batches','field_documents')`, dbName).Scan(&c)
	return err == nil && c >= 4
}

func runInitSQL(target *sql.DB, dbName string) {
	initPath := findInitSQL()
	fmt.Printf("导入初始化脚本: %s\n", initPath)
	data, err := os.ReadFile(initPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取 init-database.sql 失败: %v\n", err)
		os.Exit(1)
	}

	content := sanitizeInitSQL(string(data), dbName)
	stmts := splitStatements(stripComments(content))
	ok := 0
	for i, s := range stmts {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, err := target.Exec(s); err != nil {
			fmt.Fprintf(os.Stderr, "第 %d 条 SQL 失败: %v\n%s\n", i+1, err, truncate(s, 120))
			os.Exit(1)
		}
		ok++
	}
	fmt.Printf("✓ init-database.sql 执行完成（%d 条语句）\n", ok)
}

// sanitizeInitSQL 去掉 DROP/CREATE/USE manufacturing，避免写入错误库。
func sanitizeInitSQL(sql, targetDB string) string {
	var out strings.Builder
	for _, line := range strings.Split(sql, "\n") {
		trim := strings.TrimSpace(strings.ToLower(line))
		if strings.HasPrefix(trim, "drop database") ||
			strings.HasPrefix(trim, "create database") ||
			strings.HasPrefix(trim, "use manufacturing") {
			continue
		}
		if strings.HasPrefix(trim, "use ") && !strings.Contains(trim, targetDB) {
			continue
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return out.String()
}

func ensureLineageSchema(db *sql.DB) {
	cols := []string{
		"ALTER TABLE batch_lineage_events ADD COLUMN batch_id VARCHAR(20) NULL",
		"ALTER TABLE batch_lineage_events ADD COLUMN parent_batch_id VARCHAR(20) NULL",
		"ALTER TABLE batch_lineage_events ADD COLUMN source_ids JSON NULL",
		"ALTER TABLE batch_lineage_events ADD COLUMN stage VARCHAR(30) NOT NULL DEFAULT ''",
		"ALTER TABLE batch_lineage_events ADD COLUMN operator_id VARCHAR(36) NULL",
		"ALTER TABLE batch_lineage_events ADD COLUMN operator_name VARCHAR(100) NULL",
		"ALTER TABLE batch_lineage_events ADD COLUMN extra JSON NULL",
	}
	for _, q := range cols {
		_, _ = db.Exec(q) // 列已存在则忽略
	}
	_, _ = db.Exec("ALTER TABLE batch_lineage_events MODIFY COLUMN operator_id VARCHAR(36) NULL")
	for _, legacy := range []string{"project_id", "quantity", "created_by", "source_batch_ids"} {
		var cnt int
		_ = db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'batch_lineage_events' AND column_name = ?`, legacy).Scan(&cnt)
		if cnt > 0 {
			_, _ = db.Exec("ALTER TABLE batch_lineage_events DROP COLUMN `" + legacy + "`")
		}
	}
	fmt.Println("✓ batch_lineage_events schema 000023 已对齐")
}

func findInitSQL() string {
	candidates := []string{
		"../database/init-database.sql",
		"../../database/init-database.sql",
		"database/init-database.sql",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	fmt.Fprintln(os.Stderr, "找不到 database/init-database.sql")
	os.Exit(1)
	return ""
}

func stripComments(s string) string {
	re := regexp.MustCompile(`(?m)^\s*--.*$`)
	return re.ReplaceAllString(s, "")
}

func splitStatements(s string) []string {
	var stmts []string
	var buf strings.Builder
	inSingle, inDouble, inBacktick := false, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' && !inDouble && !inBacktick {
			inSingle = !inSingle
		} else if c == '"' && !inSingle && !inBacktick {
			inDouble = !inDouble
		} else if c == '`' && !inSingle && !inDouble {
			inBacktick = !inBacktick
		}
		if c == ';' && !inSingle && !inDouble && !inBacktick {
			stmts = append(stmts, buf.String())
			buf.Reset()
			continue
		}
		buf.WriteByte(c)
	}
	if t := strings.TrimSpace(buf.String()); t != "" {
		stmts = append(stmts, t)
	}
	return stmts
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
