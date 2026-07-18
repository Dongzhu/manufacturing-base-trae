// Load test data SQL into the database
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Overload(p)
	}

	cfg := config.Load()
	if fileDSN := readEnvFileDSN(); fileDSN != "" {
		cfg.DBDSN = fileDSN
	}
	fmt.Printf("目标数据库: %s\n", dsn.MustDBName(cfg.DBDSN))
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	sqlFile := "database/test_data_to_run.sql"
	if len(os.Args) > 1 {
		sqlFile = os.Args[1]
	}

	data, err := os.ReadFile(sqlFile)
	if err != nil {
		log.Fatalf("读取SQL文件失败: %v", err)
	}

	sqlDB, err := database.DB()
	if err != nil {
		log.Fatalf("获取DB实例失败: %v", err)
	}

	fmt.Printf("正在执行SQL文件: %s (大小: %d 字节)\n", sqlFile, len(data))

	// Strip line comments and split into statements
	content := stripComments(string(data))
	stmts := splitStatements(content)
	fmt.Printf("共 %d 条SQL语句，逐条执行\n", len(stmts))

	success := 0
	skipped := 0
	for i, stmt := range stmts {
		s := strings.TrimSpace(stmt)
		if s == "" {
			continue
		}
		if _, err := sqlDB.Exec(s); err != nil {
			if strings.Contains(err.Error(), "Duplicate entry") {
				skipped++
				continue
			}
			log.Fatalf("第 %d 条SQL执行失败:\n%s\n错误: %v", i+1, truncate(s, 200), err)
		}
		success++
	}
	if skipped > 0 {
		fmt.Printf("SQL执行完成：成功 %d 条，跳过重复 %d 条。\n", success, skipped)
	} else {
		fmt.Printf("SQL执行成功！共 %d 条语句已执行。\n", success)
	}
}

func stripComments(s string) string {
	// Remove -- line comments
	re := regexp.MustCompile(`(?m)^\s*--.*$`)
	return re.ReplaceAllString(s, "")
}

func splitStatements(s string) []string {
	// Naive splitter on semicolons that are not inside quotes
	var stmts []string
	var buf strings.Builder
	inSingle := false
	inDouble := false
	inBacktick := false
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
	if strings.TrimSpace(buf.String()) != "" {
		stmts = append(stmts, buf.String())
	}
	return stmts
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func readEnvFileDSN() string {
	wd, _ := os.Getwd()
	for _, p := range []string{
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "..", ".env"),
		".env", "../.env",
	} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "DB_DSN=") {
				return strings.Trim(strings.TrimPrefix(line, "DB_DSN="), `"'`)
			}
		}
	}
	return ""
}
