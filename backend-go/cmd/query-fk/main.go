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
		log.Fatalf("Failed to connect: %v", err)
	}

	var fks []map[string]interface{}
	database.Raw("SELECT CONSTRAINT_NAME, COLUMN_NAME, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME FROM information_schema.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA = 'manufacturing' AND TABLE_NAME = 'contract_project_relations' AND REFERENCED_TABLE_NAME IS NOT NULL").Scan(&fks)
	fmt.Println("=== FK constraints ===")
	for _, fk := range fks {
		fmt.Printf("  %v -> %v.%v\n", fk["COLUMN_NAME"], fk["REFERENCED_TABLE_NAME"], fk["REFERENCED_COLUMN_NAME"])
	}

	var contracts []struct{ ID string }
	database.Raw("SELECT id FROM contracts LIMIT 3").Scan(&contracts)
	fmt.Println("=== Contracts (first 3) ===")
	for _, c := range contracts {
		fmt.Printf("  %s (len=%d)\n", c.ID, len(c.ID))
	}

	var projects []struct{ ID string }
	database.Raw("SELECT id FROM projects LIMIT 3").Scan(&projects)
	fmt.Println("=== Projects (first 3) ===")
	for _, p := range projects {
		fmt.Printf("  %s (len=%d)\n", p.ID, len(p.ID))
	}
}