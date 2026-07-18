// applyseed applies the 000056_bom_template_library_seed.up.sql to the DB
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN not set")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	// 提取 INSERT INTO bom_config_templates 语句（含跨行 JSON）
	lines := strings.Split(string(data), "\n")
	var currentSQL strings.Builder
	insideInsert := false
	success, fail := 0, 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") || trimmed == "" {
			continue
		}
		currentSQL.WriteString(line)
		currentSQL.WriteString("\n")
		// 检测语句结束（行尾 ;）
		if strings.HasSuffix(trimmed, ";") {
			s := strings.TrimSpace(currentSQL.String())
			currentSQL.Reset()
			if s == "" {
				continue
			}
			// 仅执行 INSERT/UPDATE/DELETE
			upper := strings.ToUpper(s)
			if !strings.HasPrefix(upper, "INSERT") && !strings.HasPrefix(upper, "UPDATE") && !strings.HasPrefix(upper, "DELETE") {
				continue
			}
			insideInsert = false
			if _, err := db.Exec(s); err != nil {
				fmt.Printf("FAIL: %s\nERR: %v\n\n", truncate(s, 80), err)
				fail++
			} else {
				success++
			}
		} else if strings.HasPrefix(strings.ToUpper(trimmed), "INSERT") {
			insideInsert = true
		}
	}
	_ = insideInsert
	fmt.Printf("\nDone: %d success, %d fail\n", success, fail)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
