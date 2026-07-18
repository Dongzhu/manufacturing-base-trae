package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var stageOrder = map[string]int{
	"contract_signed":     1,
	"design":              2,
	"procurement":         3,
	"incoming_inspection": 4,
	"quality_incoming":    4,
	"production":          5,
	"testing":             6,
	"final_inspection":    6,
	"quality_final":       6,
	"outbound":            7,
	"shipped":             8,
	"shipping":            8,
	"delivered":           9,
	"implementation":      10,
	"integration":         10,
	"installation":        10,
	"accepted":            11,
	"acceptance":          11,
	"completed":           12,
	"assets":              12,
}

func stageAtLeast(current, target string) bool {
	if current == "" {
		return false
	}
	curOrder, curOk := stageOrder[current]
	targetOrder, targetOk := stageOrder[target]
	if !curOk {
		return true
	}
	if !targetOk {
		return false
	}
	return curOrder >= targetOrder
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  全链路数据完整同步工具 (增强版)")
	fmt.Println("============================================")

	_ = godotenv.Load(".env")

	candidates := []string{
		"root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		"root:123456@tcp(127.0.0.1:3306)/ry-vue?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
	}

	var gdb *gorm.DB
	var err error
	for _, dsn := range candidates {
		gdb, err = connectDB(dsn)
		if err == nil {
			var dbName string
			gdb.Raw("SELECT DATABASE()").Scan(&dbName)
			fmt.Printf("  已连接到数据库: %s\n", dbName)
			break
		}
	}
	if gdb == nil {
		fmt.Printf("ERROR: 无法连接到任何数据库\n")
		os.Exit(1)
	}

	if err := fullSyncAllData(gdb); err != nil {
		fmt.Printf("ERROR: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ 全链路数据完整同步完成!")
}

func connectDB(dsn string) (*gorm.DB, error) {
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	return gdb, nil
}

func getMaxSeq(gdb *gorm.DB, table, column, prefix string) int {
	var maxNo *string
	gdb.Raw(fmt.Sprintf("SELECT MAX(%s) FROM %s WHERE %s LIKE ?", column, table, column), prefix+"%").Scan(&maxNo)
	if maxNo == nil || *maxNo == "" {
		return 0
	}
	var num int
	fmt.Sscanf(*maxNo, prefix+"%d", &num)
	return num
}

func fullSyncAllData(gdb *gorm.DB) error {
	now := time.Now()
	rand.Seed(now.UnixNano())

	fmt.Println("\n[1/12] 准备基础数据并修复表结构...")
	gdb.Exec("SET FOREIGN_KEY_CHECKS=0")
	financeModels := []interface{}{
		&model.Invoice{}, &model.InvoiceItem{}, &model.InvoiceRedLetter{},
		&model.InvoiceVerification{}, &model.InvoiceAttachment{},
		&model.Payment{}, &model.CashReceipt{}, &model.CashReceiptWriteOff{},
		&model.Shipment{}, &model.ShipmentTrack{},
		&model.DeliveryReceipt{}, &model.DeliveryConfirmation{},
		&model.FieldDocument{}, &model.OutboundOrder{},
		&model.QualityInspection{},
	}
	for _, m := range financeModels {
		gdb.AutoMigrate(m)
	}
	gdb.Exec("ALTER TABLE cash_receipts MODIFY COLUMN id varchar(36) NOT NULL")
	gdb.Exec("ALTER TABLE cash_receipts MODIFY COLUMN project_id varchar(36) NULL")
	gdb.Exec("ALTER TABLE cash_receipts MODIFY COLUMN correlation_id varchar(36) NULL")
	gdb.Exec("ALTER TABLE cash_receipts MODIFY COLUMN batch_id varchar(36) NULL")
	gdb.Exec("ALTER TABLE cash_receipts MODIFY COLUMN reference_id varchar(36) NULL")
	gdb.Exec("ALTER TABLE invoices MODIFY COLUMN id varchar(36) NOT NULL")
	gdb.Exec("ALTER TABLE invoices MODIFY COLUMN project_id varchar(36) NULL")
	gdb.Exec("ALTER TABLE payments MODIFY COLUMN id varchar(36) NOT NULL")
	gdb.Exec("ALTER TABLE payments MODIFY COLUMN project_id varchar(36) NULL")
	tryAddColumn(gdb, "invoices", "tax_rate", "decimal(5,4) DEFAULT 0.13")
	tryAddColumn(gdb, "invoices", "amount_excl_tax", "decimal(15,2) DEFAULT 0")
	tryAddColumn(gdb, "invoices", "tax_amount", "decimal(15,2) DEFAULT 0")
	tryAddColumn(gdb, "invoices", "invoice_kind", "varchar(20) DEFAULT 'digital_normal'")
	tryAddColumn(gdb, "invoices", "invoice_direction", "varchar(10) DEFAULT 'sales'")
	tryAddColumn(gdb, "invoices", "buyer_name", "varchar(200) DEFAULT ''")
	tryAddColumn(gdb, "invoices", "buyer_tax_no", "varchar(30) DEFAULT ''")
	tryAddColumn(gdb, "invoices", "seller_name", "varchar(200) DEFAULT ''")
	tryAddColumn(gdb, "invoices", "seller_tax_no", "varchar(30) DEFAULT ''")
	tryAddColumn(gdb, "invoices", "reference_type", "varchar(30) DEFAULT ''")
	tryAddColumn(gdb, "invoices", "reference_id", "varchar(36) DEFAULT ''")
	tryAddColumn(gdb, "invoices", "issue_date", "datetime NULL")
	tryAddColumn(gdb, "invoices", "due_date", "datetime NULL")
	tryAddColumn(gdb, "invoices", "customer_id", "varchar(36) NULL")
	tryAddColumn(gdb, "invoices", "correlation_id", "varchar(36) NULL")
	tryAddColumn(gdb, "invoices", "project_id", "varchar(36) NULL")
	tryAddColumn(gdb, "invoices", "batch_id", "varchar(36) NULL")
	fmt.Println("  表结构修复完成")

	var adminUserID model.ID
	var user model.User
	if err := gdb.Order("id ASC").First(&user).Error; err == nil {
		adminUserID = user.ID
	} else {
		adminUserID = model.ID("00000000-0000-0000-0000-000000000001")
	}

	var customers []model.Customer
	gdb.Find(&customers)
	var products []model.Product
	gdb.Find(&products)
	fmt.Printf("  现有: %d个客户, %d个产品\n", len(customers), len(products))

	fmt.Println("\n[2/12] 查询所有项目...")
	var projects []model.Project
	if err := gdb.Find(&projects).Error; err != nil {
		return fmt.Errorf("查询项目失败: %w", err)
	}
	fmt.Printf("  找到 %d 个项目\n", len(projects))

	globalSOSeq := getMaxSeq(gdb, "sales_orders", "sales_order_no", "SO-PWR-")
	globalSISeq := getMaxSeq(gdb, "invoices", "invoice_no", "INV-SI-")
	globalPISeq := getMaxSeq(gdb, "invoices", "invoice_no", "INV-PI-")
	globalPAYSeq := getMaxSeq(gdb, "payments", "payment_no", "PAY-PWR-")
	globalCR_RSeq := getMaxSeq(gdb, "cash_receipts", "receipt_no", "CR-REC-")
	globalCR_PSeq := getMaxSeq(gdb, "cash_receipts", "receipt_no", "CR-PAY-")
	globalINSSeq := getMaxSeq(gdb, "field_documents", "field_doc_no", "INS-PWR-")

	fmt.Println("\n[3/12] 同步销售订单...")
	soCount := int64(0)
	for _, proj := range projects {
		var existingSO model.SalesOrder
		if err := gdb.Where("project_id = ?", proj.ID).First(&existingSO).Error; err == nil {
			continue
		}
		amount := 500000.0 + rand.Float64()*49500000.0
		corrID := proj.RootCorrelationID
		if corrID == "" {
			corrID = proj.ID
		}
		customerID := model.ID("")
		if proj.CustomerID != nil {
			customerID = *proj.CustomerID
		}
		if customerID == "" && len(customers) > 0 {
			customerID = customers[rand.Intn(len(customers))].ID
		}
		projID := proj.ID
		globalSOSeq++
		so := model.SalesOrder{
			ID:            model.ID(uuid.NewString()),
			SalesOrderNo:  fmt.Sprintf("SO-PWR-%04d", globalSOSeq),
			CustomerID:    customerID,
			ProjectID:     &projID,
			CorrelationID: corrID,
			Status:        "confirmed",
			TotalAmount:   amount,
			Currency:      "CNY",
			Remark:        proj.Name + "销售订单",
			CreatedBy:     &adminUserID,
		}
		so.CreatedAt = now
		so.UpdatedAt = now
		if err := gdb.Create(&so).Error; err != nil {
			continue
		}
		productID := model.ID("")
		if len(products) > 0 {
			productID = products[rand.Intn(len(products))].ID
		}
		qty := 1 + rand.Intn(20)
		unitPrice := amount / float64(qty)
		soItem := model.SalesOrderItem{
			ID:        model.ID(uuid.NewString()),
			OrderID:   so.ID,
			ProductID: productID,
			Quantity:  qty,
			UnitPrice: unitPrice,
			Amount:    amount,
		}
		gdb.Create(&soItem)
		soCount++
	}
	fmt.Printf("  已创建 %d 条销售订单\n", soCount)

	fmt.Println("\n[4/12] 关联发货单到销售订单...")
	linkedShip := int64(0)
	var shipments []model.Shipment
	gdb.Where("sales_order_id IS NULL").Find(&shipments)
	for _, ship := range shipments {
		if ship.ProjectID == nil {
			continue
		}
		var so model.SalesOrder
		if err := gdb.Where("project_id = ?", *ship.ProjectID).First(&so).Error; err == nil {
			gdb.Model(&ship).Update("sales_order_id", so.ID)
			linkedShip++
		}
	}
	fmt.Printf("  已关联 %d 条发货单\n", linkedShip)

	fmt.Println("\n[5/12] 同步安装记录...")
	installCount := int64(0)
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "delivered") {
			continue
		}
		projID := proj.ID
		var existingInst int64
		gdb.Raw("SELECT COUNT(*) FROM field_documents WHERE project_id = ? AND module_type = 'installation'", proj.ID).Scan(&existingInst)
		if existingInst > 0 {
			continue
		}
		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)
		for _, batch := range batches {
			var recv model.DeliveryReceipt
			if err := gdb.Where("batch_id = ?", batch.ID).First(&recv).Error; err != nil {
				continue
			}
			corrID := batch.CorrelationID
			if corrID == "" {
				corrID = batch.ID
			}
			batchID := batch.ID
			globalINSSeq++
			extData := fmt.Sprintf(`{"install_team":"%s","install_location":"%s","device_count":%d}`,
				"工程安装组", proj.Name+"现场", 1+rand.Intn(20))
			fd := model.FieldDocument{
				ID:            model.ID(uuid.NewString()),
				ModuleType:    "installation",
				FieldDocNo:    fmt.Sprintf("INS-PWR-%04d", globalINSSeq),
				ProjectID:     &projID,
				BatchID:       &batchID,
				CorrelationID: corrID,
				Status:        "completed",
				ExtData:       []byte(extData),
				Remark:        batch.MaterialName + "安装调试完成",
				CreatedBy:     &adminUserID,
			}
			fd.CreatedAt = now
			fd.UpdatedAt = now
			if err := gdb.Create(&fd).Error; err == nil {
				installCount++
			}
		}
	}
	fmt.Printf("  已创建 %d 条安装记录\n", installCount)

	fmt.Println("\n[6/12] 同步销售发票...")
	siCount := int64(0)
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "shipped") {
			continue
		}
		projID := proj.ID
		var existingSI int64
		gdb.Model(&model.Invoice{}).Where("project_id = ? AND invoice_direction = ?", proj.ID, "sales").Count(&existingSI)
		if existingSI > 0 {
			continue
		}
		var so model.SalesOrder
		if err := gdb.Where("project_id = ?", proj.ID).First(&so).Error; err != nil {
			continue
		}
		corrID := model.ID(proj.RootCorrelationID)
		if corrID == "" {
			corrID = proj.ID
		}
		issueDate := now.AddDate(0, -1, 0)
		dueDate := now.AddDate(0, 1, 0)
		totalAmount := so.TotalAmount
		taxRate := 0.13
		taxAmount := totalAmount * taxRate / (1 + taxRate)
		amountExclTax := totalAmount - taxAmount
		customerID := so.CustomerID
		buyerName := ""
		var cust model.Customer
		if gdb.First(&cust, customerID).Error == nil {
			buyerName = cust.Name
		}
		globalSISeq++
		inv := model.Invoice{
			ID:               model.ID(uuid.NewString()),
			InvoiceNo:        fmt.Sprintf("INV-SI-%04d", globalSISeq),
			InvoiceType:      "vat",
			InvoiceKind:      "digital_normal",
			InvoiceDirection: "sales",
			ReferenceType:    "sales_order",
			ReferenceID:      so.ID,
			CorrelationID:    &corrID,
			ProjectID:        &projID,
			CustomerID:       &customerID,
			BuyerName:        buyerName,
			SellerName:       "智造科技有限公司",
			SellerTaxNo:      "91110000MA00000000",
			AmountExclTax:    amountExclTax,
			TaxRate:          taxRate,
			TaxAmount:        taxAmount,
			TotalAmount:      totalAmount,
			Currency:         "CNY",
			Status:           "issued",
			IssueDate:        &issueDate,
			DueDate:          &dueDate,
			CreatedBy:        &adminUserID,
		}
		inv.CreatedAt = now
		inv.UpdatedAt = now
		if err := gdb.Create(&inv).Error; err != nil {
			continue
		}
		item := model.InvoiceItem{
			ID:        model.ID(uuid.NewString()),
			InvoiceID: inv.ID,
			LineNo:    1,
			GoodsName: proj.Name + "设备及服务",
			Unit:      "套",
			Quantity:  1,
			UnitPrice: amountExclTax,
			Amount:    amountExclTax,
			TaxRate:   taxRate,
			TaxAmount: taxAmount,
		}
		item.CreatedAt = now
		gdb.Create(&item)
		siCount++
	}
	fmt.Printf("  已创建 %d 张销售发票\n", siCount)

	fmt.Println("\n[7/12] 同步采购进项发票...")
	piCount := int64(0)
	var purchaseOrders []model.PurchaseOrder
	gdb.Find(&purchaseOrders)
	for _, po := range purchaseOrders {
		var existingPI int64
		gdb.Model(&model.Invoice{}).Where("reference_type = ? AND reference_id = ? AND invoice_direction = ?", "purchase_order", po.ID, "purchase").Count(&existingPI)
		if existingPI > 0 {
			continue
		}
		projID := po.ProjectID
		corrID := po.CorrelationID
		if corrID == "" && projID != nil {
			corrID = *projID
		}
		issueDate := now.AddDate(0, -1, -7)
		totalAmount := po.TotalAmount
		if totalAmount <= 0 {
			totalAmount = 100000 + rand.Float64()*900000
		}
		taxRate := 0.13
		taxAmount := totalAmount * taxRate / (1 + taxRate)
		amountExclTax := totalAmount - taxAmount
		supplierID := po.SupplierID
		supplierName := ""
		var sup model.Supplier
		if gdb.First(&sup, supplierID).Error == nil {
			supplierName = sup.Name
		}
		globalPISeq++
		inv := model.Invoice{
			ID:               model.ID(uuid.NewString()),
			InvoiceNo:        fmt.Sprintf("INV-PI-%04d", globalPISeq),
			InvoiceType:      "vat",
			InvoiceKind:      "digital_normal",
			InvoiceDirection: "purchase",
			ReferenceType:    "purchase_order",
			ReferenceID:      po.ID,
			CorrelationID:    &corrID,
			ProjectID:        projID,
			CustomerID:       &supplierID,
			BuyerName:        "智造科技有限公司",
			BuyerTaxNo:       "91110000MA00000000",
			SellerName:       supplierName,
			AmountExclTax:    amountExclTax,
			TaxRate:          taxRate,
			TaxAmount:        taxAmount,
			TotalAmount:      totalAmount,
			Currency:         "CNY",
			Status:           "verified",
			IssueDate:        &issueDate,
			CreatedBy:        &adminUserID,
		}
		inv.CreatedAt = now
		inv.UpdatedAt = now
		if err := gdb.Create(&inv).Error; err == nil {
			item := model.InvoiceItem{
				ID:        model.ID(uuid.NewString()),
				InvoiceID: inv.ID,
				LineNo:    1,
				GoodsName: "电子元器件及设备",
				Unit:      "批",
				Quantity:  1,
				UnitPrice: amountExclTax,
				Amount:    amountExclTax,
				TaxRate:   taxRate,
				TaxAmount: taxAmount,
			}
			item.CreatedAt = now
			gdb.Create(&item)
			piCount++
		}
	}
	fmt.Printf("  已创建 %d 张采购发票\n", piCount)

	fmt.Println("\n[8/12] 同步付款记录...")
	payCount := int64(0)
	var purchaseInvoices []model.Invoice
	gdb.Where("invoice_direction = ? AND status = ?", "purchase", "verified").Find(&purchaseInvoices)
	for _, inv := range purchaseInvoices {
		var existingPay int64
		gdb.Model(&model.Payment{}).Where("invoice_id = ?", inv.ID).Count(&existingPay)
		if existingPay > 0 {
			continue
		}
		globalPAYSeq++
		paidAt := now.AddDate(0, 0, -rand.Intn(15))
		pay := model.Payment{
			ID:            model.ID(uuid.NewString()),
			PaymentNo:     fmt.Sprintf("PAY-PWR-%04d", globalPAYSeq),
			InvoiceID:     inv.ID,
			Amount:        inv.TotalAmount,
			PaymentMethod: "bank_transfer",
			PaidAt:        paidAt,
			Remark:        inv.SellerName + "货款支付",
			CreatedBy:     &adminUserID,
		}
		pay.CreatedAt = now
		if err := gdb.Create(&pay).Error; err == nil {
			payCount++
		}
	}
	fmt.Printf("  已创建 %d 条付款记录\n", payCount)

	fmt.Println("\n[9/12] 同步收款记录...")
	crRecvCount := int64(0)
	var salesInvoices []model.Invoice
	gdb.Where("invoice_direction = ? AND status = ?", "sales", "issued").Find(&salesInvoices)
	for _, inv := range salesInvoices {
		var existingCR int64
		gdb.Model(&model.CashReceipt{}).Where("reference_id = ? AND direction = ?", inv.ID, "receivable").Count(&existingCR)
		if existingCR > 0 {
			continue
		}
		projID := inv.ProjectID
		corrID := inv.CorrelationID
		paidPct := 0.3 + rand.Float64()*0.7
		amount := inv.TotalAmount * paidPct
		receiptDate := now.AddDate(0, 0, -rand.Intn(20)).Format("2006-01-02")
		customerName := inv.BuyerName
		if customerName == "" && inv.CustomerID != nil {
			var cust model.Customer
			if gdb.First(&cust, *inv.CustomerID).Error == nil {
				customerName = cust.Name
			}
		}
		if customerName == "" {
			customerName = "客户"
		}
		globalCR_RSeq++
		cr := model.CashReceipt{
			ID:               model.ID(uuid.NewString()),
			ReceiptNo:        fmt.Sprintf("CR-REC-%04d", globalCR_RSeq),
			Direction:        model.CashReceivable,
			FundType:         model.FundGoods,
			CounterpartyName: customerName,
			CounterpartyType: "customer",
			Amount:           amount,
			Currency:         "CNY",
			PaymentMethod:    "bank_transfer",
			ReceiptDate:      receiptDate,
			ProjectID:        projID,
			CorrelationID:    corrID,
			ReferenceType:    "invoice",
			ReferenceID:      &inv.ID,
			Status:           model.CashPosted,
			Summary:          customerName + "销售货款",
			Remark:           fmt.Sprintf("%s 到账 %.2f 元", customerName, amount),
			CreatedBy:        &adminUserID,
		}
		cr.CreatedAt = now
		cr.UpdatedAt = now
		if err := gdb.Create(&cr).Error; err == nil {
			crRecvCount++
		}
	}
	fmt.Printf("  已创建 %d 条收款记录\n", crRecvCount)

	fmt.Println("\n[10/12] 同步应付付款记录...")
	crPayCount := int64(0)
	for _, inv := range purchaseInvoices {
		var existingCR int64
		gdb.Model(&model.CashReceipt{}).Where("reference_id = ? AND direction = ?", inv.ID, "payable").Count(&existingCR)
		if existingCR > 0 {
			continue
		}
		projID := inv.ProjectID
		corrID := inv.CorrelationID
		paidPct := 0.5 + rand.Float64()*0.5
		amount := inv.TotalAmount * paidPct
		receiptDate := now.AddDate(0, 0, -rand.Intn(10)).Format("2006-01-02")
		supplierName := inv.SellerName
		if supplierName == "" && inv.CustomerID != nil {
			var sup model.Supplier
			if gdb.First(&sup, *inv.CustomerID).Error == nil {
				supplierName = sup.Name
			}
		}
		if supplierName == "" {
			supplierName = "供应商"
		}
		globalCR_PSeq++
		cr := model.CashReceipt{
			ID:               model.ID(uuid.NewString()),
			ReceiptNo:        fmt.Sprintf("CR-PAY-%04d", globalCR_PSeq),
			Direction:        model.CashPayable,
			FundType:         model.FundGoods,
			CounterpartyName: supplierName,
			CounterpartyType: "supplier",
			Amount:           amount,
			Currency:         "CNY",
			PaymentMethod:    "bank_transfer",
			ReceiptDate:      receiptDate,
			ProjectID:        projID,
			CorrelationID:    corrID,
			ReferenceType:    "invoice",
			ReferenceID:      &inv.ID,
			Status:           model.CashPosted,
			Summary:          supplierName + "采购付款",
			Remark:           fmt.Sprintf("%s 付款 %.2f 元", supplierName, amount),
			CreatedBy:        &adminUserID,
		}
		cr.CreatedAt = now
		cr.UpdatedAt = now
		if err := gdb.Create(&cr).Error; err == nil {
			crPayCount++
		}
	}
	fmt.Printf("  已创建 %d 条应付付款记录\n", crPayCount)

	fmt.Println("\n[11/12] 补全缺失的验收和资产...")
	fixAccept := int64(0)
	fixAsset := int64(0)
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "delivered") {
			continue
		}
		projID := proj.ID
		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)
		for _, batch := range batches {
			batchID := batch.ID
			var recv model.DeliveryReceipt
			if err := gdb.Where("batch_id = ?", batch.ID).First(&recv).Error; err != nil {
				continue
			}
			var existingAccept model.QualityInspection
			if err := gdb.Where("batch_id = ? AND inspection_type = ?", batch.ID, "acceptance").First(&existingAccept).Error; err != nil {
				accept := model.QualityInspection{
					ID:                model.ID(uuid.NewString()),
					InspectionNo:      fmt.Sprintf("AC-PWR-%s-%s", proj.Code, batch.LotNo),
					InspectionType:    "acceptance",
					SourceType:        "batch",
					SourceID:          batch.ID,
					ProjectID:         &projID,
					BatchID:           &batchID,
					Result:            "pass",
					InspectionDate:    now,
					IsReportGenerated: false,
					Remark:            batch.MaterialName + "竣工验收合格",
				}
				accept.CreatedAt = now
				accept.UpdatedAt = now
				gdb.Create(&accept)
				fixAccept++
			}
		}
		if stageAtLeast(proj.CurrentStage, "completed") {
			var existingAsset int64
			gdb.Raw("SELECT COUNT(*) FROM field_documents WHERE project_id = ? AND module_type = 'asset'", proj.ID).Scan(&existingAsset)
			if existingAsset == 0 {
				corrID := proj.RootCorrelationID
				if corrID == "" {
					corrID = proj.ID
				}
				extData := fmt.Sprintf(`{"asset_code":"AS-PWR-%s","asset_name":"%s","original_value":%.2f}`, proj.Code, proj.Name, 1000000.0+rand.Float64()*9000000.0)
				fd := model.FieldDocument{
					ID:            model.ID(uuid.NewString()),
					ModuleType:    "asset",
					FieldDocNo:    fmt.Sprintf("AS-PWR-%s", proj.Code),
					ProjectID:     &projID,
					CorrelationID: corrID,
					Status:        "completed",
					ExtData:       []byte(extData),
					Remark:        proj.Name + "资产卡片",
					CreatedBy:     &adminUserID,
				}
				fd.CreatedAt = now
				fd.UpdatedAt = now
				gdb.Create(&fd)
				fixAsset++
			}
		}
	}
	fmt.Printf("  补全 %d 条验收, %d 条资产\n", fixAccept, fixAsset)

	fmt.Println("\n[12/12] 输出最终统计...")
	gdb.Exec("SET FOREIGN_KEY_CHECKS=1")

	var finalContracts, finalSO, finalPO, finalSI, finalPI, finalPay, finalCR, finalIQ, finalProd, finalInv, finalFQ, finalOut, finalShip, finalRecv, finalInst, finalAccept, finalAsset int64
	gdb.Model(&model.Contract{}).Count(&finalContracts)
	gdb.Model(&model.SalesOrder{}).Count(&finalSO)
	gdb.Model(&model.PurchaseOrder{}).Count(&finalPO)
	gdb.Model(&model.Invoice{}).Where("invoice_direction = ?", "sales").Count(&finalSI)
	gdb.Model(&model.Invoice{}).Where("invoice_direction = ?", "purchase").Count(&finalPI)
	gdb.Model(&model.Payment{}).Count(&finalPay)
	gdb.Model(&model.CashReceipt{}).Count(&finalCR)
	gdb.Model(&model.QualityInspection{}).Where("inspection_type = ?", "incoming").Count(&finalIQ)
	gdb.Model(&model.ProductionOrder{}).Count(&finalProd)
	gdb.Model(&model.Inventory{}).Count(&finalInv)
	gdb.Model(&model.QualityInspection{}).Where("inspection_type = ?", "final").Count(&finalFQ)
	gdb.Model(&model.OutboundOrder{}).Count(&finalOut)
	gdb.Model(&model.Shipment{}).Count(&finalShip)
	gdb.Model(&model.DeliveryReceipt{}).Count(&finalRecv)
	gdb.Model(&model.QualityInspection{}).Where("inspection_type = ?", "acceptance").Count(&finalAccept)
	gdb.Raw("SELECT COUNT(*) FROM field_documents WHERE module_type = 'installation'").Scan(&finalInst)
	gdb.Raw("SELECT COUNT(*) FROM field_documents WHERE module_type = 'asset'").Scan(&finalAsset)

	fmt.Println("\n========== 最终完整统计 ==========")
	fmt.Printf("  合同 (Contracts):             %d\n", finalContracts)
	fmt.Printf("  销售订单 (SalesOrders):       %d\n", finalSO)
	fmt.Printf("  采购订单 (PurchaseOrders):    %d\n", finalPO)
	fmt.Printf("  销售发票 (SalesInvoices):     %d\n", finalSI)
	fmt.Printf("  采购发票 (PurchaseInvoices):  %d\n", finalPI)
	fmt.Printf("  付款记录 (Payments):          %d\n", finalPay)
	fmt.Printf("  收付款单据 (CashReceipts):    %d\n", finalCR)
	fmt.Printf("  来料质检 (IncomingQI):        %d\n", finalIQ)
	fmt.Printf("  生产工单 (ProductionOrders):  %d\n", finalProd)
	fmt.Printf("  库存 (Inventory):             %d\n", finalInv)
	fmt.Printf("  成品质检 (FinalQI):           %d\n", finalFQ)
	fmt.Printf("  出库单 (OutboundOrders):      %d\n", finalOut)
	fmt.Printf("  发货单 (Shipments):           %d\n", finalShip)
	fmt.Printf("  签收单 (DeliveryReceipts):    %d\n", finalRecv)
	fmt.Printf("  安装记录 (Installations):     %d\n", finalInst)
	fmt.Printf("  竣工验收 (AcceptanceQI):      %d\n", finalAccept)
	fmt.Printf("  资产 (Assets):                %d\n", finalAsset)
	fmt.Println("  ====================================")

	return nil
}

func tryAddColumn(gdb *gorm.DB, table, column, definition string) {
	gdb.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition))
}
