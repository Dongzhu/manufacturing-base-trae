package main

import (
	"context"
	"log"
	"time"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	ctx := context.Background()

	log.Println("=== Starting Dashboard Seed Data Initialization ===")

	// 1. 创建项目
	createProjects(ctx, database)

	// 2. 创建采购订单
	createPurchaseOrders(ctx, database)

	// 3. 创建生产工单
	createProductionOrders(ctx, database)

	// 4. 创建质检记录
	createQualityInspections(ctx, database)

	// 5. 创建库存记录
	createInventoryRecords(ctx, database)

	// 6. 创建发货记录
	createShipments(ctx, database)

	// 7. 创建发票记录
	createInvoices(ctx, database)

	// 8. 创建安装调试记录
	createInstallations(ctx, database)

	// 9. 创建合同
	createContracts(ctx, database)

	log.Println("=== Dashboard Seed Data Initialization Completed ===")
}

func createProjects(ctx context.Context, database *gorm.DB) {
	projects := []model.Project{
		{
			ID:                model.NewID("PROJ-001"),
			Code:              "PRJ-2026-001",
			Name:              "医疗器械精密零件生产项目",
			CustomerID:         idPtr(model.NewID("CUST-001")),
			CustomerName:       "Customer A",
			FlowLineID:        "standard",
			Status:            "in_progress",
			CurrentStage:      "production",
			RootCorrelationID: model.NewID("CORR-PRJ-001"),
			Remark:            "主要生产316不锈钢精密零件",
		},
		{
			ID:                model.NewID("PROJ-002"),
			Code:              "PRJ-2026-002",
			Name:              "航空航天复合材料项目",
			CustomerID:         idPtr(model.NewID("CUST-002")),
			CustomerName:       "Customer B",
			FlowLineID:        "standard",
			Status:            "in_progress",
			CurrentStage:      "quality",
			RootCorrelationID: model.NewID("CORR-PRJ-002"),
			Remark:            "碳纤维复合材料零件制造",
		},
		{
			ID:                model.NewID("PROJ-003"),
			Code:              "PRJ-2026-003",
			Name:              "汽车铝合金压铸件项目",
			CustomerID:         idPtr(model.NewID("CUST-003")),
			CustomerName:       "Customer C",
			FlowLineID:        "standard",
			Status:            "planning",
			CurrentStage:      "purchase",
			RootCorrelationID: model.NewID("CORR-PRJ-003"),
			Remark:            "铝合金发动机零件压铸",
		},
		{
			ID:                model.NewID("PROJ-004"),
			Code:              "PRJ-2026-004",
			Name:              "LED智能照明系统项目",
			CustomerID:         idPtr(model.NewID("CUST-004")),
			CustomerName:       "Customer D",
			FlowLineID:        "standard",
			Status:            "completed",
			CurrentStage:      "acceptance",
			RootCorrelationID: model.NewID("CORR-PRJ-004"),
			Remark:            "已完成验收交付",
		},
	}

	for _, p := range projects {
		var existing model.Project
		if err := database.WithContext(ctx).Where("code = ?", p.Code).First(&existing).Error; err == nil {
			log.Printf("Project %s already exists, skipping", p.Code)
			continue
		}
		if err := database.WithContext(ctx).Create(&p).Error; err != nil {
			log.Printf("Failed to create project %s: %v", p.Code, err)
		} else {
			log.Printf("Created project: %s - %s", p.Code, p.Name)
		}
	}
}

func createPurchaseOrders(ctx context.Context, database *gorm.DB) {
	now := time.Now()
	supplierID := model.NewID("SUP-001")

	orders := []model.PurchaseOrder{
		{
			ID:              model.NewID("PO-001"),
			PurchaseOrderNo: "PO-2026-001",
			SupplierID:      supplierID,
			CorrelationID:   model.NewID("CORR-PRJ-001"),
			ProjectID:       idPtr(model.NewID("PROJ-001")),
			Status:          "approved",
			OrderDate:       now.AddDate(0, 0, -10),
			ExpectedDate:    timePtr(now.AddDate(0, 0, 7)),
			TotalAmount:     58000.00,
			Currency:        "CNY",
			Remark:          "316不锈钢板材采购 - 紧急",
		},
		{
			ID:              model.NewID("PO-002"),
			PurchaseOrderNo: "PO-2026-002",
			SupplierID:      supplierID,
			CorrelationID:   model.NewID("CORR-PRJ-002"),
			ProjectID:       idPtr(model.NewID("PROJ-002")),
			Status:          "in_progress",
			OrderDate:       now.AddDate(0, 0, -5),
			ExpectedDate:    timePtr(now.AddDate(0, 0, 10)),
			TotalAmount:     125000.00,
			Currency:        "CNY",
			Remark:          "碳纤维复合材料采购",
		},
		{
			ID:              model.NewID("PO-003"),
			PurchaseOrderNo: "PO-2026-003",
			SupplierID:      model.NewID("SUP-002"),
			CorrelationID:   model.NewID("CORR-PRJ-001"),
			ProjectID:       idPtr(model.NewID("PROJ-001")),
			Status:          "pending",
			OrderDate:       now.AddDate(0, 0, -2),
			ExpectedDate:    timePtr(now.AddDate(0, 0, 14)),
			TotalAmount:     35000.00,
			Currency:        "CNY",
			Remark:          "电子元器件采购",
		},
		{
			ID:              model.NewID("PO-004"),
			PurchaseOrderNo: "PO-2026-004",
			SupplierID:      model.NewID("SUP-003"),
			CorrelationID:   model.NewID("CORR-PRJ-003"),
			ProjectID:       idPtr(model.NewID("PROJ-003")),
			Status:          "draft",
			OrderDate:       now,
			ExpectedDate:    timePtr(now.AddDate(0, 0, 21)),
			TotalAmount:     89000.00,
			Currency:        "CNY",
			Remark:          "铝合金原材料采购 - 待审批",
		},
		{
			ID:              model.NewID("PO-005"),
			PurchaseOrderNo: "PO-2026-005",
			SupplierID:      supplierID,
			CorrelationID:   model.NewID("CORR-PRJ-002"),
			ProjectID:       idPtr(model.NewID("PROJ-002")),
			Status:          "shipped",
			OrderDate:       now.AddDate(0, 0, -15),
			ExpectedDate:    timePtr(now.AddDate(0, 0, -5)),
			TotalAmount:     42000.00,
			Currency:        "CNY",
			Remark:          "PCB电路板采购 - 已发货",
		},
	}

	for _, o := range orders {
		var existing model.PurchaseOrder
		if err := database.WithContext(ctx).Where("purchase_order_no = ?", o.PurchaseOrderNo).First(&existing).Error; err == nil {
			log.Printf("Purchase order %s already exists, skipping", o.PurchaseOrderNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&o).Error; err != nil {
			log.Printf("Failed to create purchase order %s: %v", o.PurchaseOrderNo, err)
		} else {
			log.Printf("Created purchase order: %s - Status: %s, Amount: %.2f", o.PurchaseOrderNo, o.Status, o.TotalAmount)
		}
	}
}

func createProductionOrders(ctx context.Context, database *gorm.DB) {
	now := time.Now()
	productID := model.NewID("PROD-001")

	orders := []model.ProductionOrder{
		{
			ID:                model.NewID("MO-001"),
			ProductionOrderNo: "MO-2026-001",
			ProductID:         productID,
			CorrelationID:     model.NewID("CORR-PRJ-001"),
			ProjectID:         idPtr(model.NewID("PROJ-001")),
			Status:            "in_progress",
			PlannedQty:        500,
			ActualQty:         320,
			StartDate:         timePtr(now.AddDate(0, 0, -7)),
			EndDate:           timePtr(now.AddDate(0, 0, 7)),
			Remark:            "精密齿轮组件生产中",
		},
		{
			ID:                model.NewID("MO-002"),
			ProductionOrderNo: "MO-2026-002",
			ProductID:         model.NewID("PROD-002"),
			CorrelationID:     model.NewID("CORR-PRJ-001"),
			ProjectID:         idPtr(model.NewID("PROJ-001")),
			Status:            "planned",
			PlannedQty:        200,
			ActualQty:         0,
			StartDate:         timePtr(now.AddDate(0, 0, 3)),
			EndDate:           timePtr(now.AddDate(0, 0, 20)),
			Remark:            "电子控制板 - 待排产",
		},
		{
			ID:                model.NewID("MO-003"),
			ProductionOrderNo: "MO-2026-003",
			ProductID:         model.NewID("PROD-003"),
			CorrelationID:     model.NewID("CORR-PRJ-002"),
			ProjectID:         idPtr(model.NewID("PROJ-002")),
			Status:            "in_progress",
			PlannedQty:        150,
			ActualQty:         85,
			StartDate:         timePtr(now.AddDate(0, 0, -5)),
			EndDate:           timePtr(now.AddDate(0, 0, 10)),
			Remark:            "塑料外壳组件生产中",
		},
		{
			ID:                model.NewID("MO-004"),
			ProductionOrderNo: "MO-2026-004",
			ProductID:         model.NewID("PROD-004"),
			CorrelationID:     model.NewID("CORR-PRJ-003"),
			ProjectID:         idPtr(model.NewID("PROJ-003")),
			Status:            "planned",
			PlannedQty:        300,
			ActualQty:         0,
			StartDate:         timePtr(now.AddDate(0, 0, 7)),
			EndDate:           timePtr(now.AddDate(0, 0, 25)),
			Remark:            "钣金外壳 - 待材料到货",
		},
		{
			ID:                model.NewID("MO-005"),
			ProductionOrderNo: "MO-2026-005",
			ProductID:         model.NewID("PROD-005"),
			CorrelationID:     model.NewID("CORR-PRJ-002"),
			ProjectID:         idPtr(model.NewID("PROJ-002")),
			Status:            "completed",
			PlannedQty:        100,
			ActualQty:         100,
			StartDate:         timePtr(now.AddDate(0, 0, -20)),
			EndDate:           timePtr(now.AddDate(0, 0, -10)),
			Remark:            "碳纤维支架 - 已完成",
		},
	}

	for _, o := range orders {
		var existing model.ProductionOrder
		if err := database.WithContext(ctx).Where("production_order_no = ?", o.ProductionOrderNo).First(&existing).Error; err == nil {
			log.Printf("Production order %s already exists, skipping", o.ProductionOrderNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&o).Error; err != nil {
			log.Printf("Failed to create production order %s: %v", o.ProductionOrderNo, err)
		} else {
			log.Printf("Created production order: %s - Status: %s, Progress: %d/%d", o.ProductionOrderNo, o.Status, o.ActualQty, o.PlannedQty)
		}
	}
}

func createQualityInspections(ctx context.Context, database *gorm.DB) {
	now := time.Now()

	inspections := []model.QualityInspection{
		{
			ID:              model.NewID("QI-001"),
			InspectionNo:    "QI-2026-001",
			InspectionType:  "ipqc",
			SourceType:     "production_order",
			SourceID:       model.NewID("MO-001"),
			CorrelationID:   idPtr(model.NewID("CORR-PRJ-001")),
			ProjectID:       idPtr(model.NewID("PROJ-001")),
			Result:         "pending",
			InspectionDate: now.AddDate(0, 0, -1),
			Remark:         "精密齿轮组件 - IPQC巡检",
		},
		{
			ID:              model.NewID("QI-002"),
			InspectionNo:    "QI-2026-002",
			InspectionType:  "final",
			SourceType:     "production_order",
			SourceID:       model.NewID("MO-003"),
			CorrelationID:   idPtr(model.NewID("CORR-PRJ-002")),
			ProjectID:       idPtr(model.NewID("PROJ-002")),
			Result:         "pending",
			InspectionDate: now,
			Remark:         "塑料外壳组件 - 成品终检",
		},
		{
			ID:              model.NewID("QI-003"),
			InspectionNo:    "QI-2026-003",
			InspectionType:  "material",
			SourceType:     "purchase_order",
			SourceID:       model.NewID("PO-005"),
			CorrelationID:   idPtr(model.NewID("CORR-PRJ-002")),
			ProjectID:       idPtr(model.NewID("PROJ-002")),
			Result:         "passed",
			InspectionDate: now.AddDate(0, 0, -3),
			Remark:         "PCB来料检验 - 合格",
		},
		{
			ID:              model.NewID("QI-004"),
			InspectionNo:    "QI-2026-004",
			InspectionType:  "ipqc",
			SourceType:     "production_order",
			SourceID:       model.NewID("MO-001"),
			CorrelationID:   idPtr(model.NewID("CORR-PRJ-001")),
			ProjectID:       idPtr(model.NewID("PROJ-001")),
			Result:         "passed",
			InspectionDate: now.AddDate(0, 0, -2),
			DefectCount:    2,
			Remark:         "精密齿轮 - 过程巡检合格",
		},
		{
			ID:              model.NewID("QI-005"),
			InspectionNo:    "QI-2026-005",
			InspectionType:  "material",
			SourceType:     "purchase_order",
			SourceID:       model.NewID("PO-001"),
			CorrelationID:   idPtr(model.NewID("CORR-PRJ-001")),
			ProjectID:       idPtr(model.NewID("PROJ-001")),
			Result:         "pending",
			InspectionDate: now,
			Remark:         "不锈钢板材 - 待检",
		},
	}

	for _, qi := range inspections {
		var existing model.QualityInspection
		if err := database.WithContext(ctx).Where("inspection_no = ?", qi.InspectionNo).First(&existing).Error; err == nil {
			log.Printf("Quality inspection %s already exists, skipping", qi.InspectionNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&qi).Error; err != nil {
			log.Printf("Failed to create quality inspection %s: %v", qi.InspectionNo, err)
		} else {
			log.Printf("Created quality inspection: %s - Type: %s, Result: %s", qi.InspectionNo, qi.InspectionType, qi.Result)
		}
	}
}

func createInventoryRecords(ctx context.Context, database *gorm.DB) {
	records := []model.Inventory{
		{
			ID:          model.NewID("INV-001"),
			MaterialID:   model.NewID("MAT-001"),
			WarehouseID:  model.NewID("WH-001"),
			Quantity:     50,
			LotNo:       "LOT-2026-001",
		},
		{
			ID:          model.NewID("INV-002"),
			MaterialID:   model.NewID("MAT-002"),
			WarehouseID:  model.NewID("WH-002"),
			Quantity:     200,
			LotNo:       "LOT-2026-002",
		},
		{
			ID:          model.NewID("INV-003"),
			MaterialID:   model.NewID("MAT-003"),
			WarehouseID:  model.NewID("WH-001"),
			Quantity:     8,
			LotNo:       "LOT-2026-003",
		},
		{
			ID:          model.NewID("INV-004"),
			MaterialID:   model.NewID("MAT-004"),
			WarehouseID:  model.NewID("WH-002"),
			Quantity:     500,
			LotNo:       "LOT-2026-004",
		},
		{
			ID:          model.NewID("INV-005"),
			MaterialID:   model.NewID("MAT-007"),
			WarehouseID:  model.NewID("WH-001"),
			Quantity:     1200,
			LotNo:       "LOT-2026-005",
		},
		{
			ID:          model.NewID("INV-006"),
			MaterialID:   model.NewID("MAT-008"),
			WarehouseID:  model.NewID("WH-001"),
			Quantity:     45,
			LotNo:       "LOT-2026-006",
		},
	}

	for _, inv := range records {
		var existing model.Inventory
		if err := database.WithContext(ctx).Where("lot_no = ?", inv.LotNo).First(&existing).Error; err == nil {
			log.Printf("Inventory %s already exists, skipping", inv.LotNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&inv).Error; err != nil {
			log.Printf("Failed to create inventory %s: %v", inv.LotNo, err)
		} else {
			log.Printf("Created inventory: %s - Material: %s, Quantity: %f", inv.LotNo, inv.MaterialID.String(), inv.Quantity)
		}
	}
}

func createShipments(ctx context.Context, database *gorm.DB) {
	now := time.Now()

	shipments := []model.Shipment{
		{
			ID:             model.NewID("SHIP-001"),
			ShipmentNo:     "SHIP-2026-001",
			CorrelationID:  model.NewID("CORR-PRJ-004"),
			ProjectID:      idPtr(model.NewID("PROJ-004")),
			Carrier:        "顺丰速运",
			TrackingNo:     "SF1234567890",
			Status:         "in_transit",
			ShippingDate:   timePtr(now.AddDate(0, 0, -2)),
			EstimatedArrival: timePtr(now.AddDate(0, 0, 2)),
			Remark:        "LED散热器 - 运输中",
		},
		{
			ID:             model.NewID("SHIP-002"),
			ShipmentNo:     "SHIP-2026-002",
			CorrelationID:  model.NewID("CORR-PRJ-001"),
			ProjectID:      idPtr(model.NewID("PROJ-001")),
			Carrier:        "德邦物流",
			TrackingNo:     "DB9876543210",
			Status:         "shipped",
			ShippingDate:   timePtr(now.AddDate(0, 0, -5)),
			EstimatedArrival: timePtr(now.AddDate(0, 0, 5)),
			Remark:        "精密齿轮组件 - 已发货",
		},
		{
			ID:             model.NewID("SHIP-003"),
			ShipmentNo:     "SHIP-2026-003",
			CorrelationID:  model.NewID("CORR-PRJ-002"),
			ProjectID:      idPtr(model.NewID("PROJ-002")),
			Carrier:        "中通快递",
			TrackingNo:     "ZT555666777",
			Status:         "created",
			ShippingDate:   timePtr(now.AddDate(0, 0, 1)),
			EstimatedArrival: timePtr(now.AddDate(0, 0, 8)),
			Remark:        "碳纤维支架 - 待发货",
		},
		{
			ID:             model.NewID("SHIP-004"),
			ShipmentNo:     "SHIP-2026-004",
			CorrelationID:  model.NewID("CORR-PRJ-004"),
			ProjectID:      idPtr(model.NewID("PROJ-004")),
			Carrier:        "京东物流",
			TrackingNo:     "JD111222333",
			Status:         "delivered",
			ShippingDate:   timePtr(now.AddDate(0, 0, -10)),
			EstimatedArrival: timePtr(now.AddDate(0, 0, -5)),
			ActualArrival:    timePtr(now.AddDate(0, 0, -5)),
			Remark:        "智能传感器模块 - 已签收",
		},
	}

	for _, s := range shipments {
		var existing model.Shipment
		if err := database.WithContext(ctx).Where("shipment_no = ?", s.ShipmentNo).First(&existing).Error; err == nil {
			log.Printf("Shipment %s already exists, skipping", s.ShipmentNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&s).Error; err != nil {
			log.Printf("Failed to create shipment %s: %v", s.ShipmentNo, err)
		} else {
			log.Printf("Created shipment: %s - Status: %s, Carrier: %s", s.ShipmentNo, s.Status, s.Carrier)
		}
	}
}

func createInvoices(ctx context.Context, database *gorm.DB) {
	invoices := []model.Invoice{
		{
			ID:           model.NewID("INV-2026-001"),
			InvoiceNo:    "INV-2026-001",
			InvoiceType:  "sales",
			InvoiceKind:  "digital_normal",
			SourcePlatform: "manufacturing_system",
			ReferenceType: "project",
			CorrelationID: idPtr(model.NewID("CORR-PRJ-004")),
			Status:       "draft",
			TotalAmount:  85000.00,
			AmountExclTax: 85000.00,
			BuyerName:    "Customer D",
			SellerName:    "Manufacturing Co., Ltd.",
			Remark:       "LED照明系统 - 发票草稿",
		},
		{
			ID:           model.NewID("INV-2026-002"),
			InvoiceNo:    "INV-2026-002",
			InvoiceType:  "sales",
			InvoiceKind:  "digital_normal",
			SourcePlatform: "manufacturing_system",
			ReferenceType: "project",
			CorrelationID: idPtr(model.NewID("CORR-PRJ-001")),
			Status:       "sent",
			TotalAmount:  58000.00,
			AmountExclTax: 58000.00,
			BuyerName:    "Customer A",
			SellerName:    "Manufacturing Co., Ltd.",
			Remark:       "医疗器械零件 - 已发送",
		},
		{
			ID:           model.NewID("INV-2026-003"),
			InvoiceNo:    "INV-2026-003",
			InvoiceType:  "sales",
			InvoiceKind:  "digital_normal",
			SourcePlatform: "manufacturing_system",
			ReferenceType: "project",
			CorrelationID: idPtr(model.NewID("CORR-PRJ-002")),
			Status:       "draft",
			TotalAmount:  125000.00,
			AmountExclTax: 125000.00,
			BuyerName:    "Customer B",
			SellerName:    "Manufacturing Co., Ltd.",
			Remark:       "航空航天复合材料 - 待发送",
		},
		{
			ID:           model.NewID("INV-2026-004"),
			InvoiceNo:    "INV-2026-004",
			InvoiceType:  "sales",
			InvoiceKind:  "digital_normal",
			SourcePlatform: "manufacturing_system",
			ReferenceType: "project",
			CorrelationID: idPtr(model.NewID("CORR-PRJ-004")),
			Status:       "paid",
			TotalAmount:  45000.00,
			AmountExclTax: 45000.00,
			BuyerName:    "Customer D",
			SellerName:    "Manufacturing Co., Ltd.",
			Remark:       "传感器模块 - 已收款",
		},
	}

	for _, inv := range invoices {
		var existing model.Invoice
		if err := database.WithContext(ctx).Where("invoice_no = ?", inv.InvoiceNo).First(&existing).Error; err == nil {
			log.Printf("Invoice %s already exists, skipping", inv.InvoiceNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&inv).Error; err != nil {
			log.Printf("Failed to create invoice %s: %v", inv.InvoiceNo, err)
		} else {
			log.Printf("Created invoice: %s - Status: %s, Amount: %.2f", inv.InvoiceNo, inv.Status, inv.AmountExclTax)
		}
	}
}

func createInstallations(ctx context.Context, database *gorm.DB) {
	installations := []model.FieldDocument{
		{
			ID:          model.NewID("INST-001"),
			ModuleType:  "installation",
			FieldDocNo:  "INST-2026-001",
			CorrelationID: model.NewID("CORR-PRJ-004"),
			ProjectID:    idPtr(model.NewID("PROJ-004")),
			Status:      "in_progress",
			Remark:      "LED照明系统现场安装中 - 进度60%",
		},
		{
			ID:          model.NewID("INST-002"),
			ModuleType:  "installation",
			FieldDocNo:  "INST-2026-002",
			CorrelationID: model.NewID("CORR-PRJ-004"),
			ProjectID:    idPtr(model.NewID("PROJ-004")),
			Status:      "pending",
			Remark:      "智能传感器模块 - 待安装",
		},
		{
			ID:          model.NewID("INST-003"),
			ModuleType:  "installation",
			FieldDocNo:  "INST-2026-003",
			CorrelationID: model.NewID("CORR-PRJ-001"),
			ProjectID:    idPtr(model.NewID("PROJ-001")),
			Status:      "pending",
			Remark:      "医疗器械精密零件 - 待安装",
		},
		{
			ID:          model.NewID("INST-004"),
			ModuleType:  "installation",
			FieldDocNo:  "INST-2025-001",
			CorrelationID: model.NewID("CORR-PRJ-OLD-001"),
			Status:      "completed",
			Remark:      "已完成的历史安装记录",
		},
	}

	for _, inst := range installations {
		var existing model.FieldDocument
		if err := database.WithContext(ctx).Where("field_doc_no = ?", inst.FieldDocNo).First(&existing).Error; err == nil {
			log.Printf("Installation %s already exists, skipping", inst.FieldDocNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&inst).Error; err != nil {
			log.Printf("Failed to create installation %s: %v", inst.FieldDocNo, err)
		} else {
			log.Printf("Created installation: %s - Status: %s", inst.FieldDocNo, inst.Status)
		}
	}
}

func createContracts(ctx context.Context, database *gorm.DB) {
	now := time.Now()

	contracts := []model.Contract{
		{
			ID:           model.NewID("CONTRACT-001"),
			ContractNo:   "CTR-2026-001",
			Title:       "医疗器械精密零件采购合同",
			ContractType: "purchase",
			Stage:       "executing",
			CorrelationID: model.NewID("CORR-PRJ-001"),
			ProjectID:    idPtr(model.NewID("PROJ-001")),
			TotalAmount:  580000.00,
			Currency:     "CNY",
			Status:       "active",
			SignDate:     timePtr(now.AddDate(0, -1, 0)),
			EffectiveDate: timePtr(now.AddDate(0, -1, 0)),
			Remark:       "主要采购合同 - 执行中",
		},
		{
			ID:           model.NewID("CONTRACT-002"),
			ContractNo:   "CTR-2026-002",
			Title:       "碳纤维复合材料供应合同",
			ContractType: "purchase",
			Stage:       "draft",
			CorrelationID: model.NewID("CORR-PRJ-002"),
			ProjectID:    idPtr(model.NewID("PROJ-002")),
			TotalAmount:  1250000.00,
			Currency:     "CNY",
			Status:       "draft",
			Remark:       "待签约",
		},
		{
			ID:           model.NewID("CONTRACT-003"),
			ContractNo:   "CTR-2026-003",
			Title:       "LED照明系统销售合同",
			ContractType: "sales",
			Stage:       "closed",
			CorrelationID: model.NewID("CORR-PRJ-004"),
			ProjectID:    idPtr(model.NewID("PROJ-004")),
			TotalAmount:  850000.00,
			Currency:     "CNY",
			Status:       "closed",
			SignDate:     timePtr(now.AddDate(0, -2, 0)),
			EffectiveDate: timePtr(now.AddDate(0, -2, 0)),
			ExpiryDate:   timePtr(now.AddDate(1, 0, 0)),
			Remark:       "已完成交付",
		},
		{
			ID:           model.NewID("CONTRACT-004"),
			ContractNo:   "CTR-2026-004",
			Title:       "汽车铝合金压铸件合同",
			ContractType: "sales",
			Stage:       "draft",
			CorrelationID: model.NewID("CORR-PRJ-003"),
			ProjectID:    idPtr(model.NewID("PROJ-003")),
			TotalAmount:  890000.00,
			Currency:     "CNY",
			Status:       "draft",
			Remark:       "待双方签约",
		},
	}

	for _, c := range contracts {
		var existing model.Contract
		if err := database.WithContext(ctx).Where("contract_no = ?", c.ContractNo).First(&existing).Error; err == nil {
			log.Printf("Contract %s already exists, skipping", c.ContractNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&c).Error; err != nil {
			log.Printf("Failed to create contract %s: %v", c.ContractNo, err)
		} else {
			log.Printf("Created contract: %s - %s, Status: %s, Amount: %.2f", c.ContractNo, c.Title, c.Status, c.TotalAmount)
		}
	}
}

// Helper function to get *time.Time pointer
func timePtr(t time.Time) *time.Time {
	return &t
}

// Helper function to get *ID pointer
func idPtr(id model.ID) *model.ID {
	return &id
}
