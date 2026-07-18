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

	tables := []string{
		"bom_changes", "bom_installation_points", "bom_where_used",
		"bom_cost_breakdown", "bom_versions", "bom_item_models",
		"bom_item_processes", "bom_routes", "bom_route_operations",
		"bom_operation_materials", "bom_point_devices",
	}

	for _, table := range tables {
		fmt.Printf("\n=== %s ===\n", table)
		var cols []struct {
			Field      string
			Type       string
			Null       string
			Key        string
			Default    *string
			Extra      string
		}
		if err := database.Raw("SHOW COLUMNS FROM " + table).Scan(&cols).Error; err != nil {
			fmt.Printf("  ERROR: %v\n", err)
			continue
		}
		for _, c := range cols {
			fmt.Printf("  %-30s %-30s %s\n", c.Field, c.Type, c.Key)
		}
	}
}