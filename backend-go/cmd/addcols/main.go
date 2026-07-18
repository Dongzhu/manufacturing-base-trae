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
	fmt.Println("Adding missing columns via raw SQL...")
	_ = godotenv.Load(".env")
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		fmt.Printf("ERROR: %v\n", err)
		os.Exit(1)
	}

	sqls := []string{
		"ALTER TABLE invoices ADD COLUMN tax_rate decimal(5,4) DEFAULT 0.13",
		"ALTER TABLE invoices ADD COLUMN amount_excl_tax decimal(15,2) DEFAULT 0",
		"ALTER TABLE invoices ADD COLUMN tax_amount decimal(15,2) DEFAULT 0",
		"ALTER TABLE invoices ADD COLUMN invoice_kind varchar(20) DEFAULT 'digital_normal'",
		"ALTER TABLE invoices ADD COLUMN invoice_direction varchar(10) DEFAULT 'sales'",
		"ALTER TABLE invoices ADD COLUMN buyer_name varchar(200) DEFAULT ''",
		"ALTER TABLE invoices ADD COLUMN buyer_tax_no varchar(30) DEFAULT ''",
		"ALTER TABLE invoices ADD COLUMN seller_name varchar(200) DEFAULT ''",
		"ALTER TABLE invoices ADD COLUMN seller_tax_no varchar(30) DEFAULT ''",
		"ALTER TABLE invoices ADD COLUMN reference_type varchar(30) DEFAULT ''",
		"ALTER TABLE invoices ADD COLUMN reference_id varchar(36) DEFAULT ''",
		"ALTER TABLE invoices ADD COLUMN issue_date datetime NULL",
		"ALTER TABLE invoices ADD COLUMN due_date datetime NULL",
		"ALTER TABLE invoices ADD COLUMN customer_id varchar(36) NULL",
		"ALTER TABLE invoices ADD COLUMN correlation_id varchar(36) NULL",
		"ALTER TABLE cash_receipts ADD COLUMN direction varchar(15) NOT NULL DEFAULT 'receivable'",
		"ALTER TABLE cash_receipts ADD COLUMN fund_type varchar(20) NOT NULL DEFAULT 'goods'",
		"ALTER TABLE cash_receipts ADD COLUMN counterparty_name varchar(200) DEFAULT ''",
		"ALTER TABLE cash_receipts ADD COLUMN counterparty_type varchar(20) DEFAULT ''",
		"ALTER TABLE cash_receipts ADD COLUMN counterparty_id varchar(36) NULL",
		"ALTER TABLE cash_receipts ADD COLUMN payment_method varchar(30) DEFAULT 'bank_transfer'",
		"ALTER TABLE cash_receipts ADD COLUMN receipt_date date DEFAULT NULL",
		"ALTER TABLE cash_receipts ADD COLUMN reference_type varchar(30) DEFAULT ''",
		"ALTER TABLE cash_receipts ADD COLUMN reference_id varchar(36) NULL",
		"ALTER TABLE cash_receipts ADD COLUMN summary varchar(200) DEFAULT ''",
		"ALTER TABLE cash_receipts ADD COLUMN correlation_id varchar(36) NULL",
		"ALTER TABLE cash_receipts ADD COLUMN project_id varchar(36) NULL",
		"ALTER TABLE cash_receipts ADD COLUMN batch_id varchar(36) NULL",
		"ALTER TABLE payments ADD COLUMN created_by varchar(36) NULL",
	}

	for _, sql := range sqls {
		if err := gdb.Exec(sql).Error; err != nil {
			fmt.Printf("  Skip: %v\n", err)
		} else {
			fmt.Printf("  OK: %s\n", sql[30:60])
		}
	}

	fmt.Println("\n✅ Done!")
}
