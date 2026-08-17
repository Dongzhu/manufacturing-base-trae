package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Migrations to fix missing columns
var migrations = []struct {
	name string
	up   string
	down string
}{
	{
		name: "add_customer_name_to_projects",
		up: `ALTER TABLE projects 
              ADD COLUMN IF NOT EXISTS customer_name VARCHAR(200) NULL 
              AFTER customer_id`,
		down: `ALTER TABLE projects DROP COLUMN IF EXISTS customer_name`,
	},
	{
		name: "add_material_name_to_goods_batches",
		up: `ALTER TABLE goods_batches 
              ADD COLUMN IF NOT EXISTS material_name VARCHAR(200) NOT NULL DEFAULT '' 
              AFTER material_id`,
		down: `ALTER TABLE goods_batches DROP COLUMN IF EXISTS material_name`,
	},
	{
		name: "add_party_name_to_contracts",
		up: `ALTER TABLE contracts 
              ADD COLUMN IF NOT EXISTS party_name VARCHAR(200) NULL 
              AFTER party_id`,
		down: `ALTER TABLE contracts DROP COLUMN IF EXISTS party_name`,
	},
	{
		name: "add_material_name_to_contracts",
		up: `ALTER TABLE contracts 
              ADD COLUMN IF NOT EXISTS material_name VARCHAR(200) NULL 
              AFTER material_id`,
		down: `ALTER TABLE contracts DROP COLUMN IF EXISTS material_name`,
	},
}

func main() {
	fmt.Println("=== Fix Projects Customer Name Migration ===")
	fmt.Println()

	_ = godotenv.Load(".env")
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Printf("Connected to database\n\n")

	// Execute each migration
	for _, m := range migrations {
		fmt.Printf("Running: %s\n", m.name)

		// Try to execute the migration
		if err := db.Exec(m.up).Error; err != nil {
			// Check if it's because column already exists (MySQL doesn't support IF NOT EXISTS for columns in older versions)
			if isColumnExistsError(err) {
				fmt.Printf("  ⏭️  Skipped (column may already exist)\n")
			} else {
				fmt.Printf("  ⚠️  Warning: %v\n", err)
			}
		} else {
			fmt.Printf("  ✅ Success\n")
		}
	}

	// Create index for projects.customer_name
	fmt.Printf("\nCreating index: idx_projects_customer_name\n")
	if err := db.Exec("CREATE INDEX idx_projects_customer_name ON projects(customer_name)").Error; err != nil {
		if isDuplicateKeyError(err) {
			fmt.Printf("  ⏭️  Skipped (index already exists)\n")
		} else {
			fmt.Printf("  ⚠️  Warning: %v\n", err)
		}
	} else {
		fmt.Printf("  ✅ Success\n")
	}

	// Verify the columns exist
	fmt.Printf("\n=== Verification ===\n")
	
	var colCount int64
	
	db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'projects' AND COLUMN_NAME = 'customer_name'").Scan(&colCount)
	if colCount > 0 {
		fmt.Printf("  ✅ projects.customer_name exists\n")
	} else {
		fmt.Printf("  ❌ projects.customer_name NOT FOUND\n")
	}
	
	db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'goods_batches' AND COLUMN_NAME = 'material_name'").Scan(&colCount)
	if colCount > 0 {
		fmt.Printf("  ✅ goods_batches.material_name exists\n")
	} else {
		fmt.Printf("  ❌ goods_batches.material_name NOT FOUND\n")
	}
	
	db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contracts' AND COLUMN_NAME = 'party_name'").Scan(&colCount)
	if colCount > 0 {
		fmt.Printf("  ✅ contracts.party_name exists\n")
	} else {
		fmt.Printf("  ❌ contracts.party_name NOT FOUND\n")
	}
	
	db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contracts' AND COLUMN_NAME = 'material_name'").Scan(&colCount)
	if colCount > 0 {
		fmt.Printf("  ✅ contracts.material_name exists\n")
	} else {
		fmt.Printf("  ❌ contracts.material_name NOT FOUND\n")
	}

	fmt.Println("\n=== Migration Complete ===")
}

// isColumnExistsError checks if the error is due to column already existing
func isColumnExistsError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "Duplicate column name") || contains(errStr, "1060")
}

// isDuplicateKeyError checks if the error is due to duplicate key
func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "Duplicate key name") || contains(errStr, "1061")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
