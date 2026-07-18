package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	fmt.Println("Running database migrations to add missing columns...")
	_ = godotenv.Load(".env")

	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		fmt.Printf("ERROR: %v\n", err)
		os.Exit(1)
	}

	type colCheck struct {
		table, column, def string
	}

	migrations := []colCheck{
		{"invoices", "tax_rate", "ALTER TABLE invoices ADD COLUMN tax_rate decimal(5,4) DEFAULT 0.13"},
		{"invoices", "amount_excl_tax", "ALTER TABLE invoices ADD COLUMN amount_excl_tax decimal(15,2) DEFAULT 0"},
		{"invoices", "tax_amount", "ALTER TABLE invoices ADD COLUMN tax_amount decimal(15,2) DEFAULT 0"},
		{"invoices", "invoice_kind", "ALTER TABLE invoices ADD COLUMN invoice_kind varchar(20) DEFAULT 'digital_normal'"},
		{"invoices", "invoice_direction", "ALTER TABLE invoices ADD COLUMN invoice_direction varchar(10) DEFAULT 'sales'"},
		{"invoices", "buyer_name", "ALTER TABLE invoices ADD COLUMN buyer_name varchar(200) DEFAULT ''"},
		{"invoices", "buyer_tax_no", "ALTER TABLE invoices ADD COLUMN buyer_tax_no varchar(30) DEFAULT ''"},
		{"invoices", "seller_name", "ALTER TABLE invoices ADD COLUMN seller_name varchar(200) DEFAULT ''"},
		{"invoices", "seller_tax_no", "ALTER TABLE invoices ADD COLUMN seller_tax_no varchar(30) DEFAULT ''"},
		{"invoices", "reference_type", "ALTER TABLE invoices ADD COLUMN reference_type varchar(30) DEFAULT ''"},
		{"invoices", "reference_id", "ALTER TABLE invoices ADD COLUMN reference_id varchar(36) DEFAULT ''"},
		{"invoices", "issue_date", "ALTER TABLE invoices ADD COLUMN issue_date datetime NULL"},
		{"invoices", "due_date", "ALTER TABLE invoices ADD COLUMN due_date datetime NULL"},
		{"invoices", "customer_id", "ALTER TABLE invoices ADD COLUMN customer_id varchar(36) NULL"},
		{"invoices", "correlation_id", "ALTER TABLE invoices ADD COLUMN correlation_id varchar(36) NULL"},
		{"invoices", "project_id", "ALTER TABLE invoices ADD COLUMN project_id varchar(36) NULL"},
		{"invoices", "batch_id", "ALTER TABLE invoices ADD COLUMN batch_id varchar(36) NULL"},
		{"cash_receipts", "direction", "ALTER TABLE cash_receipts ADD COLUMN direction varchar(15) NOT NULL DEFAULT 'receivable'"},
		{"cash_receipts", "fund_type", "ALTER TABLE cash_receipts ADD COLUMN fund_type varchar(20) NOT NULL DEFAULT 'goods'"},
		{"cash_receipts", "counterparty_name", "ALTER TABLE cash_receipts ADD COLUMN counterparty_name varchar(200) DEFAULT ''"},
		{"cash_receipts", "counterparty_type", "ALTER TABLE cash_receipts ADD COLUMN counterparty_type varchar(20) DEFAULT ''"},
		{"cash_receipts", "counterparty_id", "ALTER TABLE cash_receipts ADD COLUMN counterparty_id varchar(36) NULL"},
		{"cash_receipts", "payment_method", "ALTER TABLE cash_receipts ADD COLUMN payment_method varchar(30) DEFAULT 'bank_transfer'"},
		{"cash_receipts", "receipt_date", "ALTER TABLE cash_receipts ADD COLUMN receipt_date date NOT NULL DEFAULT '2026-01-01'"},
		{"cash_receipts", "reference_type", "ALTER TABLE cash_receipts ADD COLUMN reference_type varchar(30) DEFAULT ''"},
		{"cash_receipts", "reference_id", "ALTER TABLE cash_receipts ADD COLUMN reference_id varchar(36) NULL"},
		{"cash_receipts", "status", "ALTER TABLE cash_receipts ADD COLUMN status varchar(20) NOT NULL DEFAULT 'draft'"},
		{"cash_receipts", "summary", "ALTER TABLE cash_receipts ADD COLUMN summary varchar(200) DEFAULT ''"},
		{"cash_receipts", "correlation_id", "ALTER TABLE cash_receipts ADD COLUMN correlation_id varchar(36) NULL"},
		{"cash_receipts", "project_id", "ALTER TABLE cash_receipts ADD COLUMN project_id varchar(36) NULL"},
		{"cash_receipts", "batch_id", "ALTER TABLE cash_receipts ADD COLUMN batch_id varchar(36) NULL"},
		{"payments", "created_by", "ALTER TABLE payments ADD COLUMN created_by varchar(36) NULL"},
	}

	for _, m := range migrations {
		var colName string
		err := gdb.Raw(fmt.Sprintf("SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = '%s' AND COLUMN_NAME = '%s'", m.table, m.column)).Scan(&colName).Error
		if err != nil || colName == "" {
			fmt.Printf("  Adding %s.%s...\n", m.table, m.column)
			if err := gdb.Exec(m.def).Error; err != nil {
				fmt.Printf("    Warning: %v\n", err)
			}
		} else {
			fmt.Printf("  %s.%s already exists\n", m.table, m.column)
		}
	}

	fmt.Println("\n✅ Migration complete!")
}
