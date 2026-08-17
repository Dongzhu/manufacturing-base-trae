package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

func main() {
	fmt.Println("Running full AutoMigrate for all models...")
	_ = godotenv.Load(".env")
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	gdb := db.MustConnect(dsn)

	models := []interface{}{
		&model.Invoice{}, &model.InvoiceItem{}, &model.InvoiceRedLetter{},
		&model.InvoiceVerification{}, &model.InvoiceAttachment{},
		&model.InvoiceCertification{}, &model.InvoiceOCRResult{},
		&model.CustomsPaymentCertificate{},
		&model.Payment{},
		&model.CashReceipt{}, &model.CashReceiptWriteOff{}, &model.CashReceiptSummary{},
		&model.GoodsSettlement{}, &model.ProjectSettlement{},
		&model.Shipment{}, &model.ShipmentTrack{},
		&model.DeliveryReceipt{}, &model.DeliveryConfirmation{},
		&model.FieldDocument{},
		&model.OutboundOrder{},
		&model.SalesOrder{}, &model.SalesOrderItem{},
		&model.PurchaseOrder{}, &model.PurchaseOrderItem{},
		&model.QualityInspection{},
		&model.Inventory{},
		&model.Contract{},
		// BOM Studio v4.7 模型
		&model.BOMProcessStep{},
		&model.BOM3DEditorState{},
		// BOM 深层模型
		&model.BOMAuditLog{},
	}

	for _, m := range models {
		if err := gdb.AutoMigrate(m); err != nil {
			fmt.Printf("  ERROR migrating %T: %v\n", m, err)
		} else {
			fmt.Printf("  Migrated %T OK\n", m)
		}
	}
	fmt.Println("\n✅ Migration complete!")
	os.Exit(0)
}
