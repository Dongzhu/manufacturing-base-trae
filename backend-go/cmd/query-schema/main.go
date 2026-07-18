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

	tables := []string{"contract_project_relations", "permission_audit_logs"}
	for _, t := range tables {
		fmt.Printf("=== %s ===\n", t)
		var rows []map[string]interface{}
		database.Raw(fmt.Sprintf("DESCRIBE `%s`", t)).Scan(&rows)
		for _, r := range rows {
			fmt.Printf("  %-25s %-20s %-6s %-6s %-10s\n",
				r["Field"], r["Type"], r["Null"], r["Key"], r["Default"])
		}
		fmt.Println()
	}
}