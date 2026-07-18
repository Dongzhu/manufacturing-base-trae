package main

import (
	"fmt"
	"log"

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

	// 扩宽 contract_project_relations 的列 (varchar(20) -> varchar(36))
	alters := []struct {
		table   string
		column  string
		newType string
	}{
		{"contract_project_relations", "id", "varchar(36)"},
		{"contract_project_relations", "contract_id", "varchar(36)"},
		{"contract_project_relations", "project_id", "varchar(36)"},
	}

	for _, a := range alters {
		sql := fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `%s` %s NOT NULL", a.table, a.column, a.newType)
		fmt.Printf("Executing: %s\n", sql)
		if err := database.Exec(sql).Error; err != nil {
			// Try without NOT NULL
			sql2 := fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `%s` %s", a.table, a.column, a.newType)
			log.Printf("  Retry: %s", sql2)
			if err2 := database.Exec(sql2).Error; err2 != nil {
				log.Printf("  WARN: %v", err2)
			} else {
				fmt.Printf("  OK (nullable)\n")
			}
		} else {
			fmt.Printf("  OK\n")
		}
	}

	fmt.Println("\n=== Column fixes v4 complete ===")
}