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
		fmt.Printf("  [警告] 未知项目阶段: '%s', 默认视为需要同步所有之前阶段\n", current)
		return true
	}
	if !targetOk {
		return false
	}
	return curOrder >= targetOrder
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  全链路数据自动同步工具")
	fmt.Println("============================================")

	_ = godotenv.Load(".env")

	candidates := []string{
		"root:123456@tcp(127.0.0.1:3306)/ry-vue?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		"root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		"root@tcp(127.0.0.1:3306)/ry-vue?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		"root@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		"root:12345678@tcp(127.0.0.1:13306)/ry-vue?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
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
		fmt.Printf("  连接失败: %v\n", err)
	}
	if gdb == nil {
		fmt.Printf("ERROR: 无法连接到任何数据库\n")
		os.Exit(1)
	}

	if err := syncAllCollabData(gdb); err != nil {
		fmt.Printf("ERROR: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ 全链路协同数据同步完成!")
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

func tryExec(gdb *gorm.DB, sql string) {
	gdb.Exec(sql)
}

func syncAllCollabData(gdb *gorm.DB) error {
	now := time.Now()
	rand.Seed(now.UnixNano())

	fmt.Println("\n[1/10] SET FOREIGN_KEY_CHECKS=0 并修复表结构...")
	gdb.Exec("SET FOREIGN_KEY_CHECKS=0")
	tryExec(gdb, "ALTER TABLE outbound_orders DROP INDEX uk_outbound_doc_no")
	tryExec(gdb, "ALTER TABLE outbound_orders MODIFY doc_no varchar(50) NULL DEFAULT ''")
	tryExec(gdb, "ALTER TABLE inventory ADD COLUMN status varchar(20) DEFAULT 'available'")
	tryExec(gdb, "ALTER TABLE inventory ADD COLUMN remark varchar(500) DEFAULT ''")
	tryExec(gdb, "ALTER TABLE inventory ADD COLUMN created_at datetime DEFAULT CURRENT_TIMESTAMP")
	tryExec(gdb, "ALTER TABLE shipments ADD COLUMN remark text NULL")
	tryExec(gdb, "ALTER TABLE shipments ADD COLUMN delivery_proof_url varchar(500) DEFAULT ''")
	tryExec(gdb, "ALTER TABLE shipments ADD COLUMN created_by varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE shipments MODIFY id varchar(36)")
	tryExec(gdb, "ALTER TABLE shipments MODIFY correlation_id varchar(36)")
	tryExec(gdb, "ALTER TABLE shipments MODIFY project_id varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE shipments MODIFY batch_id varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE shipments MODIFY sales_order_id varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY id varchar(36)")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY shipment_id varchar(36)")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY correlation_id varchar(36)")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY project_id varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY batch_id varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY customer_id varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY sales_order_id varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE delivery_receipts MODIFY created_by varchar(36) NULL")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN signer_name varchar(100) DEFAULT '系统管理员'")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN sign_method varchar(30) DEFAULT 'manual'")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN signed_at datetime DEFAULT CURRENT_TIMESTAMP")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN received_quantity decimal(15,4) DEFAULT 1")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN exception_quantity decimal(15,4) DEFAULT 0")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN package_count int DEFAULT 1")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN cargo_condition varchar(30) DEFAULT 'intact'")
	tryExec(gdb, "ALTER TABLE delivery_receipts ADD COLUMN remark varchar(500) DEFAULT ''")
	fmt.Println("  表结构准备完成")

	fmt.Println("\n[2/10] 获取默认仓库和管理员用户...")
	var defaultWarehouse model.Warehouse
	if err := gdb.Order("id ASC").First(&defaultWarehouse).Error; err != nil {
		defaultWarehouse = model.Warehouse{
			ID:       model.ID(uuid.NewString()),
			Code:     "WH-MAIN",
			Name:     "主仓库",
			Type:     "raw",
			IsActive: true,
		}
		defaultWarehouse.CreatedAt = now
		defaultWarehouse.UpdatedAt = now
		gdb.Create(&defaultWarehouse)
		fmt.Println("  已创建默认仓库")
	} else {
		fmt.Printf("  使用现有仓库: %s (%s)\n", defaultWarehouse.Name, defaultWarehouse.ID)
	}
	defaultWarehouseID := defaultWarehouse.ID

	var adminUserID model.ID
	var sysUser struct {
		UserID string `gorm:"column:user_id"`
	}
	if err := gdb.Table("sys_user").Select("user_id").Order("user_id ASC").First(&sysUser).Error; err == nil {
		adminUserID = model.ID(sysUser.UserID)
	} else {
		var user model.User
		if err := gdb.Order("id ASC").First(&user).Error; err == nil {
			adminUserID = user.ID
		} else {
			adminUserID = model.ID("1")
		}
	}
	fmt.Printf("  管理员用户ID: %s\n", adminUserID)

	fmt.Println("\n[3/10] 获取供应商和客户信息...")
	var suppliers []model.Supplier
	gdb.Find(&suppliers)
	var defaultSupplierID model.ID
	if len(suppliers) > 0 {
		defaultSupplierID = suppliers[0].ID
		fmt.Printf("  使用供应商: %s (%s)\n", suppliers[0].Name, suppliers[0].ID)
	} else {
		defaultSupplierID = model.ID(uuid.NewString())
		s := model.Supplier{
			ID:   defaultSupplierID,
			Code: "SUP-MAIN",
			Name: "主供应商",
		}
		s.CreatedAt = now
		s.UpdatedAt = now
		gdb.Create(&s)
		suppliers = append(suppliers, s)
		fmt.Println("  已创建默认供应商")
	}

	fmt.Println("\n[4/10] 查询所有项目及关联数据...")
	var projects []model.Project
	if err := gdb.Find(&projects).Error; err != nil {
		return fmt.Errorf("查询项目失败: %w", err)
	}
	fmt.Printf("  找到 %d 个电力项目\n", len(projects))
	stageCount := make(map[string]int)
	for _, p := range projects {
		stageCount[p.CurrentStage]++
	}
	fmt.Println("  项目阶段分布:")
	for s, c := range stageCount {
		fmt.Printf("    %s: %d个\n", s, c)
	}

	globalQiSeq := getMaxSeq(gdb, "quality_inspections", "inspection_no", "IQ-PWR-")
	globalFQSeq := getMaxSeq(gdb, "quality_inspections", "inspection_no", "FQ-PWR-")
	globalACSeq := getMaxSeq(gdb, "quality_inspections", "inspection_no", "AC-PWR-")
	globalPOSeq := getMaxSeq(gdb, "purchase_orders", "purchase_order_no", "PO-PWR-")
	globalMOSeq := getMaxSeq(gdb, "production_orders", "production_order_no", "MO-PWR-")
	globalOUTSeq := getMaxSeq(gdb, "outbound_orders", "outbound_order_no", "OUT-PWR-")
	globalSHSeq := getMaxSeq(gdb, "shipments", "shipment_no", "SH-PWR-")
	globalDRSeq := getMaxSeq(gdb, "delivery_receipts", "receipt_no", "DR-PWR-")
	globalASSeq := getMaxSeq(gdb, "field_documents", "field_doc_no", "AS-PWR-")
	globalCTSeq := getMaxSeq(gdb, "contracts", "contract_no", "CT-PWR-")
	_ = globalCTSeq

	fmt.Println("\n[5/10] 按阶段同步合同数据 (contract_signed及以后)...")
	contractCount := int64(0)
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "contract_signed") {
			continue
		}
		var existingContract model.Contract
		if err := gdb.Where("project_id = ?", proj.ID).First(&existingContract).Error; err == nil {
			continue
		}

		amount := 500000.0 + rand.Float64()*49500000.0
		signDate := now.AddDate(0, -3, -15)
		corrID := proj.RootCorrelationID
		if corrID == "" {
			corrID = proj.ID
		}
		contract := model.Contract{
			ID:            model.ID(uuid.NewString()),
			ContractNo:    fmt.Sprintf("CT-PWR-%s", proj.Code),
			Title:         proj.Name + "合同",
			ContractType:  "sales",
			CorrelationID: corrID,
			ProjectID:     &proj.ID,
			TotalAmount:   amount,
			Currency:      "CNY",
			Status:        "signed",
			SignDate:      &signDate,
			Remark:        proj.Name + "销售合同",
			CreatedBy:     &adminUserID,
		}
		if proj.CustomerID != nil {
			contract.PartyType = "customer"
			contract.PartyID = proj.CustomerID
		}
		contract.CreatedAt = now
		contract.UpdatedAt = now
		if err := gdb.Create(&contract).Error; err != nil {
			fmt.Printf("  警告: 创建合同失败 %s: %v\n", proj.Code, err)
			continue
		}
		contractCount++
	}
	fmt.Printf("  已创建 %d 条合同记录\n", contractCount)

	fmt.Println("\n[6/10] 按阶段同步采购订单和来料质检 (procurement/incoming_inspection及以后)...")
	poCount := int64(0)
	poItemCount := int64(0)
	iqCount := int64(0)

	for _, proj := range projects {
		var batches []model.GoodsBatch
		if err := gdb.Where("project_id = ?", proj.ID).Find(&batches).Error; err != nil {
			continue
		}

		needPO := stageAtLeast(proj.CurrentStage, "procurement")
		needIQ := stageAtLeast(proj.CurrentStage, "incoming_inspection")

		for _, batch := range batches {
			var boms []model.BOM
			gdb.Where("batch_id = ?", batch.ID).Find(&boms)

			var bomMaterials []model.BOMItem
			for _, bom := range boms {
				var items []model.BOMItem
				gdb.Where("bom_id = ?", bom.ID).Limit(5).Find(&items)
				bomMaterials = append(bomMaterials, items...)
			}
			if len(bomMaterials) == 0 {
				var mats []model.Material
				gdb.Limit(5).Find(&mats)
				for _, m := range mats {
					bomMaterials = append(bomMaterials, model.BOMItem{MaterialID: m.ID, Quantity: 1})
				}
			}

			if needPO {
				var existingPO model.PurchaseOrder
				if err := gdb.Where("batch_id = ?", batch.ID).First(&existingPO).Error; err != nil {
					batchID := batch.ID
					projID := proj.ID
					corrID := batch.CorrelationID
					if corrID == "" {
						corrID = batch.ID
					}
					globalPOSeq++
					po := model.PurchaseOrder{
						ID:              model.ID(uuid.NewString()),
						PurchaseOrderNo: fmt.Sprintf("PO-PWR-%04d", globalPOSeq),
						SupplierID:      defaultSupplierID,
						CorrelationID:   corrID,
						ProjectID:       &projID,
						BatchID:         &batchID,
						Status:          "submitted",
						OrderDate:       now,
						TotalAmount:     100000 + rand.Float64()*4900000,
						Remark:          batch.MaterialName + "物料采购",
						CreatedBy:       &adminUserID,
					}
					po.CreatedAt = now
					po.UpdatedAt = now
					if err := gdb.Create(&po).Error; err == nil {
						poCount++

						itemCount := 3 + rand.Intn(3)
						if itemCount > len(bomMaterials) {
							itemCount = len(bomMaterials)
						}
						totalAmount := 0.0
						for i := 0; i < itemCount; i++ {
							mat := bomMaterials[i]
							qty := 10 + rand.Intn(91)
							price := 100 + rand.Float64()*9900
							amount := float64(qty) * price
							totalAmount += amount
							poItem := model.PurchaseOrderItem{
								ID:         model.ID(uuid.NewString()),
								OrderID:    po.ID,
								MaterialID: mat.MaterialID,
								Quantity:   float64(qty),
								UnitPrice:  price,
								Amount:     amount,
							}
							poItem.CreatedAt = now
							gdb.Create(&poItem)
							poItemCount++
						}
						gdb.Model(&po).Update("total_amount", totalAmount)
					}
				}
			}

			if needIQ {
				var existingQI model.QualityInspection
				batchID := batch.ID
				projID := proj.ID
				if err := gdb.Where("batch_id = ? AND inspection_type = ?", batch.ID, "incoming").First(&existingQI).Error; err != nil {
					globalQiSeq++
					qi := model.QualityInspection{
						ID:                model.ID(uuid.NewString()),
						InspectionNo:      fmt.Sprintf("IQ-PWR-%04d", globalQiSeq),
						InspectionType:    "incoming",
						SourceType:        "batch",
						SourceID:          batch.ID,
						ProjectID:         &projID,
						BatchID:           &batchID,
						Result:            "pass",
						InspectionDate:    now,
						IsReportGenerated: false,
						Remark:            batch.MaterialName + "来料检验合格",
					}
					qi.CreatedAt = now
					qi.UpdatedAt = now
					if err := gdb.Create(&qi).Error; err == nil {
						iqCount++
					}
				}
			}
		}
	}
	fmt.Printf("  已创建 %d 条采购单, %d 条采购明细, %d 条来料质检\n", poCount, poItemCount, iqCount)

	fmt.Println("\n[7/10] 按阶段同步生产工单和库存 (production及以后)...")
	prodOrderCount := int64(0)
	invCount := int64(0)
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "production") {
			continue
		}

		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)

		for _, batch := range batches {
			var productBOMs []model.BOM
			gdb.Where("batch_id = ? AND bom_scope = ?", batch.ID, "product").Find(&productBOMs)

			batchID := batch.ID
			projID := proj.ID

			for _, bom := range productBOMs {
				var existingPO model.ProductionOrder
				productID := model.ID("")
				if bom.ProductID != nil {
					productID = *bom.ProductID
				}
				if productID == "" {
					gdb.Raw("SELECT id FROM products ORDER BY id ASC LIMIT 1").Scan(&productID)
				}
				if productID == "" {
					var mat model.Material
					if gdb.Order("id ASC").First(&mat).Error == nil {
						productID = mat.ID
					}
				}
				bomID := bom.ID
				if err := gdb.Where("batch_id = ? AND bom_id = ?", batch.ID, bom.ID).First(&existingPO).Error; err != nil {
					globalMOSeq++
					po := model.ProductionOrder{
						ID:                model.ID(uuid.NewString()),
						ProductionOrderNo: fmt.Sprintf("MO-PWR-%04d", globalMOSeq),
						ProductID:         productID,
						BOMID:             &bomID,
						CorrelationID:     batch.CorrelationID,
						ProjectID:         &projID,
						BatchID:           &batchID,
						Status:            "completed",
						PlannedQty:        1,
						ActualQty:         1,
						StartDate:         &now,
						EndDate:           &now,
						Remark:            batch.MaterialName + "生产工单",
						CreatedBy:         &adminUserID,
					}
					if batch.Quantity > 0 {
						po.PlannedQty = int(batch.Quantity)
						po.ActualQty = int(batch.Quantity)
					}
					po.CreatedAt = now
					po.UpdatedAt = now
					if err := gdb.Create(&po).Error; err == nil {
						prodOrderCount++
					}
				}
			}

			var allBOMs []model.BOM
			gdb.Where("batch_id = ?", batch.ID).Find(&allBOMs)
			var bomItems []model.BOMItem
			for _, bom := range allBOMs {
				var items []model.BOMItem
				gdb.Where("bom_id = ?", bom.ID).Find(&items)
				bomItems = append(bomItems, items...)
			}

			matSet := make(map[model.ID]bool)
			for _, item := range bomItems {
				if item.MaterialID == "" {
					continue
				}
				if _, exists := matSet[item.MaterialID]; !exists {
					matSet[item.MaterialID] = true
					var existingInv model.Inventory
					if err := gdb.Where("material_id = ? AND warehouse_id = ?", item.MaterialID, defaultWarehouseID).First(&existingInv).Error; err != nil {
						qty := 100 + rand.Intn(901)
						lotNo := "LOT-" + batch.LotNo
						invID := model.ID(uuid.NewString())
						if err := gdb.Exec("INSERT INTO inventory (id, material_id, warehouse_id, lot_no, quantity, reserved_qty, status, remark, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 0, 'available', '项目库存', ?, ?)",
							invID, item.MaterialID, defaultWarehouseID, lotNo, float64(qty), now, now).Error; err == nil {
							invCount++
						}
					} else {
						if existingInv.Quantity < 100 {
							gdb.Model(&existingInv).Update("quantity", gorm.Expr("quantity + ?", 100))
						}
					}
				}
			}
		}
	}
	fmt.Printf("  已创建 %d 条生产工单, %d 条库存记录\n", prodOrderCount, invCount)

	fmt.Println("\n[8/10] 按阶段同步成品检、出库、发货、签收、验收 (final_inspection -> accepted及以后)...")
	fqCount := int64(0)
	outCount := int64(0)
	shipCount := int64(0)
	receiptCount := int64(0)
	acceptCount := int64(0)

	for _, proj := range projects {
		needFQ := stageAtLeast(proj.CurrentStage, "final_inspection")
		needOut := stageAtLeast(proj.CurrentStage, "outbound")
		needShip := stageAtLeast(proj.CurrentStage, "shipped")
		needDeliver := stageAtLeast(proj.CurrentStage, "delivered")
		needAccept := stageAtLeast(proj.CurrentStage, "accepted")

		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)

		for _, batch := range batches {
			batchID := batch.ID
			projID := proj.ID
			corrID := batch.CorrelationID
			if corrID == "" {
				corrID = batch.ID
			}

			if needFQ {
				var productBOMs []model.BOM
				gdb.Where("batch_id = ? AND bom_scope = ?", batch.ID, "product").Find(&productBOMs)
				for _, bom := range productBOMs {
					var existingFQ model.QualityInspection
					if err := gdb.Where("batch_id = ? AND inspection_type = ? AND source_id = ?", batch.ID, "final", bom.ID).First(&existingFQ).Error; err != nil {
						globalFQSeq++
						fq := model.QualityInspection{
							ID:                model.ID(uuid.NewString()),
							InspectionNo:      fmt.Sprintf("FQ-PWR-%04d", globalFQSeq),
							InspectionType:    "final",
							SourceType:        "bom",
							SourceID:          bom.ID,
							ProjectID:         &projID,
							BatchID:           &batchID,
							Result:            "pass",
							InspectionDate:    now,
							IsReportGenerated: false,
							Remark:            batch.MaterialName + "成品检验合格",
						}
						fq.CreatedAt = now
						fq.UpdatedAt = now
						if err := gdb.Create(&fq).Error; err == nil {
							fqCount++
						}
					}
				}
			}

			if needOut {
				var productBOMs []model.BOM
				gdb.Where("batch_id = ? AND bom_scope = ?", batch.ID, "product").Find(&productBOMs)
				if len(productBOMs) == 0 {
					gdb.Where("batch_id = ?", batch.ID).Find(&productBOMs)
				}
				for _, bom := range productBOMs {
					var bomItems []model.BOMItem
					gdb.Where("bom_id = ?", bom.ID).Limit(3).Find(&bomItems)
					for _, item := range bomItems {
						if item.MaterialID == "" {
							continue
						}
						var existingOut model.OutboundOrder
						if err := gdb.Where("batch_id = ? AND material_id = ?", batch.ID, item.MaterialID).First(&existingOut).Error; err != nil {
							globalOUTSeq++
							out := model.OutboundOrder{
								ID:              model.ID(uuid.NewString()),
								OutboundOrderNo: fmt.Sprintf("OUT-PWR-%04d", globalOUTSeq),
								ProjectID:       &projID,
								BatchID:         &batchID,
								CorrelationID:   corrID,
								MaterialID:      item.MaterialID,
								WarehouseID:     defaultWarehouseID,
								Quantity:        1,
								LotNo:           batch.LotNo,
								Status:          "issued",
								CreatedBy:       &adminUserID,
								Remark:          batch.MaterialName + "出库",
							}
							if item.Quantity > 0 {
								out.Quantity = item.Quantity
							}
							out.CreatedAt = now
							out.UpdatedAt = now
							if err := gdb.Create(&out).Error; err == nil {
								outCount++
							}
						}
					}
				}
			}

			if needShip {
				var existingShip model.Shipment
				if err := gdb.Where("batch_id = ?", batch.ID).First(&existingShip).Error; err != nil {
					globalSHSeq++
					shipDate := now
					estArrival := now.AddDate(0, 0, 3)
					ship := model.Shipment{
						ID:               model.ID(uuid.NewString()),
						ShipmentNo:       fmt.Sprintf("SH-PWR-%04d", globalSHSeq),
						CorrelationID:    corrID,
						ProjectID:        &projID,
						BatchID:          &batchID,
						Carrier:          "顺丰物流",
						TrackingNo:       fmt.Sprintf("SF%d%s", time.Now().UnixNano(), proj.Code),
						Status:           "delivered",
						ShippingDate:     &shipDate,
						EstimatedArrival: &estArrival,
						ActualArrival:    &estArrival,
						Remark:           batch.MaterialName + "已发货",
						CreatedBy:        &adminUserID,
					}
					ship.CreatedAt = now
					ship.UpdatedAt = now
					if err := gdb.Create(&ship).Error; err == nil {
						shipCount++

						if needDeliver {
							globalDRSeq++
							signedAt := now.AddDate(0, 0, 4)
							receipt := model.DeliveryReceipt{
								ID:               model.ID(uuid.NewString()),
								ReceiptNo:        fmt.Sprintf("DR-PWR-%04d", globalDRSeq),
								ShipmentID:       ship.ID,
								CorrelationID:    corrID,
								ProjectID:        &projID,
								BatchID:          &batchID,
								CustomerID:       proj.CustomerID,
								Status:           "signed",
								SignMethod:       "manual",
								SignerName:       "客户签收人",
								SignedAt:         signedAt,
								ReceivedQuantity: batch.Quantity,
								PackageCount:     1,
								CargoCondition:   "intact",
								Remark:           batch.MaterialName + "签收完成",
								CreatedBy:        &adminUserID,
							}
							receipt.CreatedAt = now
							receipt.UpdatedAt = now
							if err := gdb.Create(&receipt).Error; err == nil {
								receiptCount++
							}
						}
					}
				}
			}

			if needAccept {
				var existingAccept model.QualityInspection
				if err := gdb.Where("batch_id = ? AND inspection_type = ?", batch.ID, "acceptance").First(&existingAccept).Error; err != nil {
					globalACSeq++
					accept := model.QualityInspection{
						ID:                model.ID(uuid.NewString()),
						InspectionNo:      fmt.Sprintf("AC-PWR-%04d", globalACSeq),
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
					if err := gdb.Create(&accept).Error; err == nil {
						acceptCount++
					}
				}
			}
		}
	}

	fmt.Println("  [补全] 为已完成出库的批次补创建发货单...")
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "shipped") {
			continue
		}
		projID := proj.ID
		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)
		for _, batch := range batches {
			batchID := batch.ID
			corrID := batch.CorrelationID
			if corrID == "" {
				corrID = batch.ID
			}
			var existingShip model.Shipment
			if err := gdb.Where("batch_id = ?", batch.ID).First(&existingShip).Error; err == nil {
				continue
			}
			var hasOutbound int64
			gdb.Model(&model.OutboundOrder{}).Where("batch_id = ?", batch.ID).Count(&hasOutbound)
			if hasOutbound == 0 {
				var hasFQ int64
				gdb.Model(&model.QualityInspection{}).Where("batch_id = ? AND inspection_type = ?", batch.ID, "final").Count(&hasFQ)
				if hasFQ == 0 {
					continue
				}
			}
			globalSHSeq++
			shipDate := now
			estArrival := now.AddDate(0, 0, 3)
			ship := model.Shipment{
				ID:               model.ID(uuid.NewString()),
				ShipmentNo:       fmt.Sprintf("SH-PWR-%04d", globalSHSeq),
				CorrelationID:    corrID,
				ProjectID:        &projID,
				BatchID:          &batchID,
				Carrier:          "顺丰物流",
				TrackingNo:       fmt.Sprintf("SF%04d%s", globalSHSeq, proj.Code),
				Status:           "delivered",
				ShippingDate:     &shipDate,
				EstimatedArrival: &estArrival,
				ActualArrival:    &estArrival,
				Remark:           batch.MaterialName + "已发货",
				CreatedBy:        &adminUserID,
			}
			ship.CreatedAt = now
			ship.UpdatedAt = now
			if err := gdb.Create(&ship).Error; err == nil {
				shipCount++
			}
		}
	}

	fmt.Println("  [补全] 为已有发货单补创建签收单...")
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "delivered") {
			continue
		}
		projID := proj.ID
		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)
		for _, batch := range batches {
			batchID := batch.ID
			corrID := batch.CorrelationID
			if corrID == "" {
				corrID = batch.ID
			}
			var ship model.Shipment
			if err := gdb.Where("batch_id = ?", batch.ID).First(&ship).Error; err != nil {
				continue
			}
			var existingReceipt int64
			gdb.Model(&model.DeliveryReceipt{}).Where("shipment_id = ? OR batch_id = ?", ship.ID, batch.ID).Count(&existingReceipt)
			if existingReceipt > 0 {
				continue
			}
			globalDRSeq++
			signedAt := now.AddDate(0, 0, 4)
			recvQty := batch.Quantity
			if recvQty <= 0 {
				recvQty = 1
			}
			receipt := model.DeliveryReceipt{
				ID:               model.ID(uuid.NewString()),
				ReceiptNo:        fmt.Sprintf("DR-PWR-%04d", globalDRSeq),
				ShipmentID:       ship.ID,
				CorrelationID:    corrID,
				ProjectID:        &projID,
				BatchID:          &batchID,
				CustomerID:       proj.CustomerID,
				Status:           "signed",
				SignMethod:       "manual",
				SignerName:       "客户签收人",
				SignedAt:         signedAt,
				ReceivedQuantity: recvQty,
				PackageCount:     1,
				CargoCondition:   "intact",
				Remark:           batch.MaterialName + "签收完成",
				CreatedBy:        &adminUserID,
			}
			receipt.CreatedAt = now
			receipt.UpdatedAt = now
			if err := gdb.Create(&receipt).Error; err == nil {
				receiptCount++
			}
		}
	}

	fmt.Println("  [补全] 为已交付批次补创建竣工验收记录...")
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "accepted") {
			continue
		}
		projID := proj.ID
		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)
		for _, batch := range batches {
			batchID := batch.ID
			var existingAccept model.QualityInspection
			if err := gdb.Where("batch_id = ? AND inspection_type = ?", batch.ID, "acceptance").First(&existingAccept).Error; err == nil {
				continue
			}
			var hasReceipt int64
			gdb.Model(&model.DeliveryReceipt{}).Where("batch_id = ?", batch.ID).Count(&hasReceipt)
			if hasReceipt == 0 {
				continue
			}
			globalACSeq++
			accept := model.QualityInspection{
				ID:                model.ID(uuid.NewString()),
				InspectionNo:      fmt.Sprintf("AC-PWR-%04d", globalACSeq),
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
			if err := gdb.Create(&accept).Error; err == nil {
				acceptCount++
			}
		}
	}

	fmt.Printf("  已创建 %d 条成品检, %d 条出库单, %d 条发货单, %d 条签收单, %d 条验收记录\n",
		fqCount, outCount, shipCount, receiptCount, acceptCount)

	fmt.Println("\n[9/10] 同步资产记录 (completed及以后)...")
	assetCount := int64(0)
	for _, proj := range projects {
		if !stageAtLeast(proj.CurrentStage, "completed") {
			continue
		}
		projID := proj.ID
		var existingAsset int64
		gdb.Raw("SELECT COUNT(*) FROM field_documents WHERE project_id = ? AND module_type = 'asset'", proj.ID).Scan(&existingAsset)
		if existingAsset > 0 {
			continue
		}
		globalASSeq++
		extData := fmt.Sprintf(`{"asset_code":"AS-PWR-%s","asset_name":"%s","original_value":%.2f}`, proj.Code, proj.Name, 1000000.0+rand.Float64()*9000000.0)
		corrID := proj.RootCorrelationID
		if corrID == "" {
			corrID = proj.ID
		}
		fd := model.FieldDocument{
			ID:            model.ID(uuid.NewString()),
			ModuleType:    "asset",
			FieldDocNo:    fmt.Sprintf("AS-PWR-%04d", globalASSeq),
			ProjectID:     &projID,
			CorrelationID: corrID,
			Status:        "completed",
			ExtData:       []byte(extData),
			Remark:        proj.Name + "资产卡片",
			CreatedBy:     &adminUserID,
		}
		fd.CreatedAt = now
		fd.UpdatedAt = now
		if err := gdb.Create(&fd).Error; err == nil {
			assetCount++
		}
	}
	fmt.Printf("  已创建 %d 条资产记录\n", assetCount)

	fmt.Println("\n[10/10] SET FOREIGN_KEY_CHECKS=1 并输出最终统计...")
	gdb.Exec("SET FOREIGN_KEY_CHECKS=1")

	fmt.Println("\n========== 最终统计 ==========")
	var finalContracts, finalPO, finalPOItems, finalIQ, finalProd, finalInv, finalFQ, finalOut, finalShip, finalReceipt, finalAccept, finalAsset int64
	gdb.Model(&model.Contract{}).Count(&finalContracts)
	gdb.Model(&model.PurchaseOrder{}).Count(&finalPO)
	gdb.Model(&model.PurchaseOrderItem{}).Count(&finalPOItems)
	gdb.Model(&model.QualityInspection{}).Where("inspection_type = ?", "incoming").Count(&finalIQ)
	gdb.Model(&model.ProductionOrder{}).Count(&finalProd)
	gdb.Model(&model.Inventory{}).Count(&finalInv)
	gdb.Model(&model.QualityInspection{}).Where("inspection_type = ?", "final").Count(&finalFQ)
	gdb.Model(&model.OutboundOrder{}).Count(&finalOut)
	gdb.Model(&model.Shipment{}).Count(&finalShip)
	gdb.Model(&model.DeliveryReceipt{}).Count(&finalReceipt)
	gdb.Model(&model.QualityInspection{}).Where("inspection_type = ?", "acceptance").Count(&finalAccept)
	gdb.Raw("SELECT COUNT(*) FROM field_documents WHERE module_type = 'asset'").Scan(&finalAsset)

	fmt.Printf("  合同 (Contracts):           %d\n", finalContracts)
	fmt.Printf("  采购订单 (PurchaseOrders):  %d\n", finalPO)
	fmt.Printf("  采购明细 (POItems):         %d\n", finalPOItems)
	fmt.Printf("  来料质检 (IncomingQI):      %d\n", finalIQ)
	fmt.Printf("  生产工单 (ProductionOrders):%d\n", finalProd)
	fmt.Printf("  库存 (Inventory):           %d\n", finalInv)
	fmt.Printf("  成品质检 (FinalQI):         %d\n", finalFQ)
	fmt.Printf("  出库单 (OutboundOrders):    %d\n", finalOut)
	fmt.Printf("  发货单 (Shipments):         %d\n", finalShip)
	fmt.Printf("  签收单 (DeliveryReceipts):  %d\n", finalReceipt)
	fmt.Printf("  竣工验收 (AcceptanceQI):    %d\n", finalAccept)
	fmt.Printf("  资产 (Assets):              %d\n", finalAsset)
	fmt.Println("  ==============================")

	return nil
}
