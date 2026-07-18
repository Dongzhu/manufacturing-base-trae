package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/service/production"
	"gorm.io/gorm"
)

type BatchInfo struct {
	BatchID     model.ID
	BatchNo     string
	BatchName   string
	BatchStage  string
	BatchCorrID model.ID
	ProductIDs  []model.ID
	ProdCodes   []string
	Quantity    float64
}

func main() {
	fmt.Println("============================================")
	fmt.Println(" 电力行业数据重置与种子数据工具")
	fmt.Println("============================================")

	_ = godotenv.Load(".env")
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	}
	gdb := db.MustConnect(dsn)
	ctx := context.Background()

	if err := resetAndSeedPowerData(ctx, gdb); err != nil {
		fmt.Printf("ERROR: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ 电力行业数据重置完成!")
}

func resetAndSeedPowerData(ctx context.Context, gdb *gorm.DB) error {
	now := time.Now()
	adminUserID := model.ID("00000000-0000-0000-0000-000000000001")
	defaultWarehouseID := model.ID("WH-00000-0000-0000-0000-000000000001")

	fmt.Println("\n[0/11] 执行AutoMigrate确保表结构与模型一致...")
	migrateModels := []interface{}{
		&model.Material{}, &model.Supplier{}, &model.Customer{}, &model.Product{},
		&model.Project{}, &model.GoodsBatch{}, &model.ProjectRelation{},
		&model.BOM{}, &model.BOMItem{}, &model.BOMSubsystem{}, &model.BOMInheritance{},
		&model.BOMProcessRoute{}, &model.BOMRouteOperation{},
		&model.BOMItemProcess{}, &model.BOMItemSubstitute{},
		&model.BOMVersion{}, &model.BOMCostBreakdown{},
		&model.BOMWhereUsed{}, &model.BOMConfigTemplate{}, &model.BOMConfigRule{},
		&model.BOMChange{}, &model.BOMChangeItem{}, &model.BOMChangeNotification{},
		&model.BOMSyncRule{}, &model.BOMBatchOperation{},
		&model.Inventory{}, &model.InventoryTransaction{}, &model.Warehouse{},
		&model.PurchaseOrder{}, &model.PurchaseOrderItem{},
		&model.ProductionOrder{}, &model.WorkReport{},
		&model.SalesOrder{}, &model.SalesOrderItem{},
		&model.Contract{}, &model.TransferOrder{}, &model.OutboundOrder{},
		&model.FieldDocument{}, &model.QualityInspection{}, &model.BatchLineageEvent{},
		&model.BOMPointDevice{}, &model.BOMInstallationPoint{}, &model.BOMOperationMaterial{},
	}
	for _, m := range migrateModels {
		if err := gdb.AutoMigrate(m); err != nil {
			fmt.Printf("  迁移 %T 警告: %v\n", m, err)
		}
	}
	fmt.Println("  AutoMigrate完成")

	fmt.Println("\n[1/11] 清理旧数据并修复列类型...")
	gdb.Exec("SET FOREIGN_KEY_CHECKS=0")
	tablesToClean := []string{
		"bom_point_devices", "bom_installation_points", "bom_operation_materials",
		"bom_route_operations", "bom_routes", "bom_change_items", "bom_changes",
		"bom_cost_breakdown", "bom_item_processes", "bom_item_substitutes",
		"bom_versions", "bom_where_used", "bom_config_rules", "bom_config_templates",
		"bom_batch_operations", "bom_change_notifications", "bom_sync_rules",
		"bom_process_routes",
		"bom_items", "bom_subsystems", "bom_inheritances", "boms",
		"work_reports", "production_orders", "purchase_order_items", "purchase_orders",
		"inventory_transactions", "inventory", "batch_lineage_events", "goods_batches",
		"project_relations", "projects", "products",
		"sales_order_items", "sales_orders", "contracts", "transfer_orders",
		"outbound_orders", "field_documents", "quality_inspections",
		"materials", "suppliers", "customers", "warehouses",
	}
	for _, table := range tablesToClean {
		gdb.Exec("DELETE FROM " + table)
	}

	wh := model.Warehouse{
		ID:       defaultWarehouseID,
		Code:     "WH-MAIN",
		Name:     "主仓库",
		Type:     "raw",
		IsActive: true,
	}
	wh.CreatedAt = now
	wh.UpdatedAt = now
	gdb.Create(&wh)

	columnFixes := []string{
		"ALTER TABLE bom_items MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE bom_items MODIFY bom_id varchar(36) NOT NULL",
		"ALTER TABLE bom_items MODIFY material_id varchar(36) NOT NULL",
		"ALTER TABLE bom_items MODIFY subsystem_id varchar(36) NULL",
		"ALTER TABLE bom_items MODIFY parent_item_id varchar(36) NULL",
		"ALTER TABLE bom_items MODIFY supplier_id varchar(36) NULL",
		"ALTER TABLE bom_subsystems MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE bom_subsystems MODIFY bom_id varchar(36) NOT NULL",
		"ALTER TABLE bom_inheritances MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE bom_inheritances MODIFY parent_bom_id varchar(36) NOT NULL",
		"ALTER TABLE bom_inheritances MODIFY child_bom_id varchar(36) NOT NULL",
		"ALTER TABLE boms MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE boms MODIFY project_id varchar(36) NULL",
		"ALTER TABLE boms MODIFY batch_id varchar(36) NULL",
		"ALTER TABLE boms MODIFY product_id varchar(36) NULL",
		"ALTER TABLE boms MODIFY parent_bom_id varchar(36) NULL",
		"ALTER TABLE boms MODIFY created_by varchar(36) NULL",
		"ALTER TABLE projects MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE projects MODIFY customer_id varchar(36) NULL",
		"ALTER TABLE projects MODIFY root_correlation_id varchar(36) NOT NULL",
		"ALTER TABLE goods_batches MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE goods_batches MODIFY project_id varchar(36) NOT NULL",
		"ALTER TABLE goods_batches MODIFY correlation_id varchar(36) NOT NULL",
		"ALTER TABLE goods_batches MODIFY parent_batch_id varchar(36) NULL",
		"ALTER TABLE goods_batches MODIFY material_id varchar(36) NULL",
		"ALTER TABLE products MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE materials MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE materials MODIFY preferred_supplier_id varchar(36) NULL",
		"ALTER TABLE suppliers MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE customers MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE production_orders MODIFY id varchar(36) NOT NULL",
		"ALTER TABLE production_orders MODIFY product_id varchar(36) NOT NULL",
		"ALTER TABLE production_orders MODIFY project_id varchar(36) NULL",
		"ALTER TABLE production_orders MODIFY batch_id varchar(36) NULL",
		"ALTER TABLE production_orders MODIFY bom_id varchar(36) NULL",
		"ALTER TABLE production_orders MODIFY correlation_id varchar(36) NOT NULL",
		"ALTER TABLE inventory MODIFY warehouse_id varchar(36) NOT NULL",
		"ALTER TABLE quality_inspections ADD COLUMN IF NOT EXISTS is_report_generated tinyint(1) DEFAULT 0",
		"ALTER TABLE quality_inspections ADD COLUMN IF NOT EXISTS report_url varchar(500) DEFAULT ''",
		"ALTER TABLE quality_inspections ADD COLUMN IF NOT EXISTS pdf_report_url varchar(500) DEFAULT ''",
		"ALTER TABLE outbound_orders MODIFY doc_no varchar(50) NULL DEFAULT ''",
		"ALTER TABLE outbound_orders ADD COLUMN IF NOT EXISTS deleted_at datetime NULL",
	}
	for _, sql := range columnFixes {
		gdb.Exec(sql)
	}
	indexFixes := []string{
		"DROP INDEX IF EXISTS uk_bom_product_version ON boms",
		"DROP INDEX IF EXISTS uk_outbound_doc_no ON outbound_orders",
	}
	for _, sql := range indexFixes {
		gdb.Exec(sql)
	}
	gdb.Exec("SET FOREIGN_KEY_CHECKS=1")
	fmt.Println("  数据清理与列修复完成")

	fmt.Println("\n[2/11] 导入电力行业物料(50+)...")
	powerMaterials := getPowerMaterials()
	matCodeToID := make(map[string]model.ID)
	for _, m := range powerMaterials {
		newMat := model.Material{
			ID:              model.ID(uuid.NewString()),
			Code:            m.Code,
			Name:            m.Name,
			Spec:            m.Spec,
			Unit:            m.Unit,
			Category:        m.Category,
			MaterialType:    m.MaterialType,
			MakeOrBuy:       m.MakeOrBuy,
			UnitPrice:       m.UnitPrice,
			LeadTimeDays:    int(m.LeadTimeDays),
			SafetyStock:     m.SafetyStock,
			IsKeyMaterial:   m.IsKey,
			IsVirtual:       m.IsVirtual,
			IsAuxiliary:     m.IsAux,
			Icon:            m.Icon,
			Color:           m.Color,
			DrawingNo:       "",
			MaterialVersion: "1.0",
			CustomFields:    "{}",
			Model3D:         "{}",
		}
		newMat.CreatedAt = now
		newMat.UpdatedAt = now
		if err := gdb.Create(&newMat).Error; err != nil {
			return fmt.Errorf("创建物料失败 %s: %w", m.Code, err)
		}
		matCodeToID[m.Code] = newMat.ID
	}
	fmt.Printf("  已导入 %d 个电力行业物料\n", len(powerMaterials))

	fmt.Println("\n[3/11] 导入电力行业客户(30+)...")
	powerCustomers := getPowerCustomers()
	custCodeToID := make(map[string]model.ID)
	custCodeToName := make(map[string]string)
	for _, c := range powerCustomers {
		custCodeToName[c.Code] = c.Name
		newCust := model.Customer{
			ID:           model.ID(uuid.NewString()),
			Code:         c.Code,
			Name:         c.Name,
			ContactName:  c.Contact,
			ContactPhone: c.Phone,
			ContactEmail: c.Email,
			Address:      c.Addr,
		}
		newCust.CreatedAt = now
		newCust.UpdatedAt = now
		if err := gdb.Create(&newCust).Error; err != nil {
			return fmt.Errorf("创建客户失败 %s: %w", c.Code, err)
		}
		custCodeToID[c.Code] = newCust.ID
	}
	fmt.Printf("  已导入 %d 个电力行业客户\n", len(powerCustomers))

	fmt.Println("\n[4/11] 导入专业供应商(20+)...")
	powerSuppliers := getPowerSuppliers()
	supCodeToID := make(map[string]model.ID)
	for _, s := range powerSuppliers {
		newSup := model.Supplier{
			ID:           model.ID(uuid.NewString()),
			Code:         s.Code,
			Name:         s.Name,
			ContactName:  s.Contact,
			ContactPhone: s.Phone,
			ContactEmail: s.Email,
			Address:      s.Addr,
			Rating:       s.Rating,
			Status:       "active",
			CreatedBy:    &adminUserID,
		}
		newSup.CreatedAt = now
		newSup.UpdatedAt = now
		if err := gdb.Create(&newSup).Error; err != nil {
			return fmt.Errorf("创建供应商失败 %s: %w", s.Code, err)
		}
		supCodeToID[s.Code] = newSup.ID
	}
	matSupplierMap := getMaterialSupplierMap()
	for matCode, supCode := range matSupplierMap {
		if matID, ok := matCodeToID[matCode]; ok {
			if supID, ok := supCodeToID[supCode]; ok {
				gdb.Model(&model.Material{}).Where("id = ?", matID).Update("preferred_supplier_id", supID)
			}
		}
	}
	fmt.Printf("  已导入 %d 个专业供应商\n", len(powerSuppliers))

	fmt.Println("\n[5/11] 导入电力行业产品(25+)...")
	powerProducts := getPowerProducts()
	prodCodeToID := make(map[string]model.ID)
	prodCodeToName := make(map[string]string)
	for _, p := range powerProducts {
		prodCodeToName[p.Code] = p.Name
		newProd := model.Product{
			ID:       model.ID(uuid.NewString()),
			Code:     p.Code,
			Name:     p.Name,
			Spec:     p.Spec,
			Unit:     p.Unit,
			Category: p.Category,
		}
		newProd.CreatedAt = now
		newProd.UpdatedAt = now
		if err := gdb.Create(&newProd).Error; err != nil {
			return fmt.Errorf("创建产品失败 %s: %w", p.Code, err)
		}
		prodCodeToID[p.Code] = newProd.ID
	}
	fmt.Printf("  已导入 %d 个电力行业产品\n", len(powerProducts))

	fmt.Println("\n[6/11] 创建30个电力行业项目及批次...")
	powerProjects := getPowerProjects()
	projCodeToID := make(map[string]model.ID)
	projectBatchMap := make(map[string][]BatchInfo)
	docSeq := 0

	for _, proj := range powerProjects {
		custID := custCodeToID[proj.CustomerCode]
		projID := model.ID(uuid.NewString())
		corrID := model.ID(uuid.NewString())
		newProj := model.Project{
			ID:                projID,
			Code:              proj.Code,
			Name:              proj.Name,
			CustomerID:        &custID,
			CustomerName:      lookupCustomerName(proj.CustomerCode, custCodeToName),
			FlowLineID:        "standard",
			Status:            proj.Status,
			CurrentStage:      proj.Stage,
			RootCorrelationID: corrID,
			Remark:            proj.Remark,
			CreatedBy:         &adminUserID,
		}
		newProj.CreatedAt = now
		newProj.UpdatedAt = now
		if err := gdb.Create(&newProj).Error; err != nil {
			return fmt.Errorf("创建项目失败 %s: %w", proj.Code, err)
		}
		projCodeToID[proj.Code] = projID

		var batchInfos []BatchInfo
		for _, b := range proj.Batches {
			batchID := model.ID(uuid.NewString())
			batchCorrID := model.ID(uuid.NewString())
			newBatch := model.GoodsBatch{
				ID:            batchID,
				LotNo:         b.LotNo,
				ProjectID:     projID,
				ProjectName:   proj.Name,
				MaterialName:  b.MaterialName,
				Quantity:      b.Qty,
				Unit:          "批",
				FlowLineID:    "standard",
				Lifecycle:     "active",
				CurrentStage:  b.Stage,
				CorrelationID: batchCorrID,
			}
			newBatch.CreatedAt = now
			newBatch.UpdatedAt = now
			if err := gdb.Create(&newBatch).Error; err != nil {
				return fmt.Errorf("创建批次失败 %s: %w", b.LotNo, err)
			}

			var prodIDs []model.ID
			var prodCodes []string
			for _, pc := range b.Prods {
				if pid, ok := prodCodeToID[pc]; ok {
					prodIDs = append(prodIDs, pid)
					prodCodes = append(prodCodes, pc)
				}
			}
			batchInfos = append(batchInfos, BatchInfo{
				BatchID:     batchID,
				BatchNo:     b.LotNo,
				BatchName:   b.MaterialName,
				BatchStage:  b.Stage,
				BatchCorrID: batchCorrID,
				ProductIDs:  prodIDs,
				ProdCodes:   prodCodes,
				Quantity:    b.Qty,
			})
		}
		projectBatchMap[proj.Code] = batchInfos
	}
	fmt.Printf("  已创建 %d 个电力行业项目\n", len(powerProjects))

	fmt.Println("\n[7/11] 调用EnsureProjectBOMs并填充三级BOM结构...")
	lineageSvc := production.NewBOMLineageService(gdb)
	productBOMConfig := getProductBOMConfig()
	defaultBOMConfig := getDefaultBOMConfig()

	totalBOMs := 0
	totalBOMItems := 0
	totalSubsystems := 0
	keyMaterialIDs := make(map[model.ID]bool)
	prodBOMMap := make(map[model.ID]model.ID)

	for _, proj := range powerProjects {
		projID := projCodeToID[proj.Code]
		batchInfos := projectBatchMap[proj.Code]

		if err := lineageSvc.EnsureProjectBOMs(ctx, projID); err != nil {
			fmt.Printf("  警告: EnsureProjectBOMs for %s: %v (将尝试手动补建)\n", proj.Code, err)
		}

		var projectBOM model.BOM
		if err := gdb.Where("bom_scope = ? AND project_id = ?", "project", projID).First(&projectBOM).Error; err != nil {
			projectBOM = model.BOM{
				ID:           model.ID(uuid.NewString()),
				BomNo:        fmt.Sprintf("BOM-PRJ-%s", proj.Code),
				BomType:      "mbom",
				BomScope:     "project",
				IndustryType: "engineering",
				ProjectID:    &projID,
				Version:      "1.0",
				IsActive:     true,
				Status:       "active",
				BOMLevel:     "production",
				CreatedBy:    &adminUserID,
				Remark:       "项目级BOM（电力项目）",
			}
			projectBOM.CreatedAt = now
			projectBOM.UpdatedAt = now
			if err := gdb.Create(&projectBOM).Error; err != nil {
				return fmt.Errorf("创建项目级BOM失败 %s: %w", proj.Code, err)
			}
		}
		totalBOMs++

		prodBOMSeq := 0

		for batchIdx, bi := range batchInfos {
			var batchBOM model.BOM
			if err := gdb.Where("bom_scope = ? AND batch_id = ?", "batch", bi.BatchID).First(&batchBOM).Error; err != nil {
				parentID := projectBOM.ID
				batchBomNo := fmt.Sprintf("BOM-BAT-%s", bi.BatchNo)
				var dupBom model.BOM
				if err := gdb.Where("bom_no = ?", batchBomNo).First(&dupBom).Error; err == nil {
					batchBOM = dupBom
					updates := map[string]interface{}{
						"bom_scope":     "batch",
						"project_id":    projID,
						"batch_id":      bi.BatchID,
						"parent_bom_id": parentID,
						"is_active":     true,
						"status":        "active",
					}
					if err := gdb.Model(&batchBOM).Updates(updates).Error; err != nil {
						return fmt.Errorf("修复批次BOM失败 %s: %w", bi.BatchNo, err)
					}
				} else {
					batchBOM = model.BOM{
						ID:           model.ID(uuid.NewString()),
						BomNo:        batchBomNo,
						BomType:      "mbom",
						BomScope:     "batch",
						IndustryType: "engineering",
						ProjectID:    &projID,
						BatchID:      &bi.BatchID,
						Version:      "1.0",
						IsActive:     true,
						Status:       "active",
						ParentBOMID:  &parentID,
						BOMLevel:     "production",
						CreatedBy:    &adminUserID,
						Remark:       "批次级BOM（电力项目）",
					}
					batchBOM.CreatedAt = now
					batchBOM.UpdatedAt = now
					if err := gdb.Create(&batchBOM).Error; err != nil {
						return fmt.Errorf("创建批次级BOM失败 %s: %w", bi.BatchNo, err)
					}
				}

				inhBatch := model.BOMInheritance{
					ID:              model.ID(uuid.NewString()),
					ParentBOMID:     projectBOM.ID,
					ChildBOMID:      batchBOM.ID,
					InheritanceType: "full",
				}
				inhBatch.CreatedAt = now
				var existingInhBatch model.BOMInheritance
				if err := gdb.Where("parent_bom_id = ? AND child_bom_id = ?", projectBOM.ID, batchBOM.ID).First(&existingInhBatch).Error; err != nil {
					if err := gdb.Create(&inhBatch).Error; err != nil {
						fmt.Printf("  警告: 创建批次继承关系失败(可能已存在): %v\n", err)
					}
				}
			}
			if batchBOM.ParentBOMID == nil || *batchBOM.ParentBOMID != projectBOM.ID {
				gdb.Model(&batchBOM).Update("parent_bom_id", projectBOM.ID)
			}
			totalBOMs++

			for prodIdx, prodID := range bi.ProductIDs {
				prodCode := bi.ProdCodes[prodIdx]
				prodBOMSeq++

				var prodBOM model.BOM
				err := gdb.Where("bom_scope = ? AND product_id = ? AND batch_id = ?", "product", prodID, bi.BatchID).First(&prodBOM).Error
				if err != nil {
					err2 := gdb.Where("bom_scope = ? AND product_id = ? AND project_id = ?", "product", prodID, projID).First(&prodBOM).Error
					if err2 == nil {
						updates := map[string]interface{}{
							"batch_id":      bi.BatchID,
							"parent_bom_id": batchBOM.ID,
						}
						if prodBOM.ProjectID == nil || *prodBOM.ProjectID != projID {
							updates["project_id"] = projID
						}
						gdb.Model(&prodBOM).Updates(updates)
					} else {
						err = err2
					}
				}

				if err != nil {
					parentID := batchBOM.ID
					batchSuffix := string(rune('A' + batchIdx))
					prodBomNo := fmt.Sprintf("BOM-PRD-%s-%s-%03d", proj.Code, batchSuffix, prodBOMSeq)
					var dupBom model.BOM
					createNew := true
					if err := gdb.Where("bom_no = ?", prodBomNo).First(&dupBom).Error; err == nil {
						prodBOM = dupBom
						createNew = false
						updates := map[string]interface{}{
							"bom_scope":     "product",
							"project_id":    projID,
							"batch_id":      bi.BatchID,
							"product_id":    prodID,
							"parent_bom_id": parentID,
							"is_active":     true,
							"status":        "active",
						}
						if err := gdb.Model(&prodBOM).Updates(updates).Error; err != nil {
							return fmt.Errorf("修复产品BOM失败 %s: %w", prodCode, err)
						}
					}

					if createNew {
						prodBOM = model.BOM{
							ID:           model.ID(uuid.NewString()),
							BomNo:        prodBomNo,
							BomType:      "mbom",
							BomScope:     "product",
							IndustryType: "engineering",
							ProjectID:    &projID,
							BatchID:      &bi.BatchID,
							ProductID:    &prodID,
							Version:      "1.0",
							IsActive:     true,
							Status:       "active",
							ParentBOMID:  &parentID,
							BOMLevel:     "production",
							CreatedBy:    &adminUserID,
							Remark:       "产品级BOM（电力项目）",
						}
						prodBOM.CreatedAt = now
						prodBOM.UpdatedAt = now
						if err := gdb.Create(&prodBOM).Error; err != nil {
							return fmt.Errorf("创建产品级BOM失败 %s/%s: %w", bi.BatchNo, prodCode, err)
						}
					}

					inhProd := model.BOMInheritance{
						ID:              model.ID(uuid.NewString()),
						ParentBOMID:     batchBOM.ID,
						ChildBOMID:      prodBOM.ID,
						InheritanceType: "full",
					}
					inhProd.CreatedAt = now
					var existingInh model.BOMInheritance
					if err := gdb.Where("parent_bom_id = ? AND child_bom_id = ?", batchBOM.ID, prodBOM.ID).First(&existingInh).Error; err != nil {
						if err := gdb.Create(&inhProd).Error; err != nil {
							fmt.Printf("  警告: 创建产品继承关系失败(可能已存在): %v\n", err)
						}
					}
				} else {
					needsUpdate := false
					updates := map[string]interface{}{}
					if prodBOM.ProductID == nil || *prodBOM.ProductID != prodID {
						updates["product_id"] = prodID
						needsUpdate = true
					}
					if prodBOM.BatchID == nil || *prodBOM.BatchID != bi.BatchID {
						updates["batch_id"] = bi.BatchID
						needsUpdate = true
					}
					if prodBOM.ParentBOMID == nil || *prodBOM.ParentBOMID != batchBOM.ID {
						updates["parent_bom_id"] = batchBOM.ID
						needsUpdate = true
					}
					if needsUpdate {
						gdb.Model(&prodBOM).Updates(updates)
					}
				}
				prodBOMMap[prodID] = prodBOM.ID
				totalBOMs++

				gdb.Where("bom_id = ?", prodBOM.ID).Delete(&model.BOMItem{})
				gdb.Where("bom_id = ?", prodBOM.ID).Delete(&model.BOMSubsystem{})

				bomConfig := productBOMConfig[prodCode]
				if bomConfig == nil {
					bomConfig = defaultBOMConfig
				}

				sortOrder := 0
				for subIdx, subCfg := range bomConfig {
					subSys := model.BOMSubsystem{
						ID:        model.ID(uuid.NewString()),
						BOMID:     prodBOM.ID,
						Code:      fmt.Sprintf("SUB-%03d", subIdx+1),
						Name:      subCfg.Subsystem,
						SortOrder: subIdx,
					}
					subSys.CreatedAt = now
					subSys.UpdatedAt = now
					if err := gdb.Create(&subSys).Error; err != nil {
						return fmt.Errorf("创建BOM子系统失败 %s/%s: %w", prodCode, subCfg.Subsystem, err)
					}
					totalSubsystems++

					subsysRootItem := model.BOMItem{
						ID:           model.ID(uuid.NewString()),
						BOMID:        prodBOM.ID,
						SubsystemID:  &subSys.ID,
						MaterialID:   matCodeToID["MAT-ACC-SCREW-KIT"],
						Level:        2,
						ItemType:     "subsystem",
						ItemNo:       fmt.Sprintf("SUB-%03d", subIdx+1),
						MakeOrBuy:    "make",
						Quantity:     1,
						Unit:         "套",
						SortOrder:    sortOrder,
						IsKeyPart:    false,
						ProcessStage: "OP-070",
						SetupMinutes: 5,
						RunMinutes:   0,
						LaborMinutes: 5,
						PositionNo:   fmt.Sprintf("SYS-%d", subIdx+1),
					}
					subsysRootItem.CreatedAt = now
					subsysRootItem.UpdatedAt = now
					if err := gdb.Create(&subsysRootItem).Error; err != nil {
						return fmt.Errorf("创建子系统根项失败 %s: %w", subCfg.Subsystem, err)
					}
					sortOrder++
					subsysRootID := subsysRootItem.ID

					for _, itemCfg := range subCfg.Items {
						matID := matCodeToID[itemCfg.MatCode]
						var mat model.Material
						if err := gdb.First(&mat, "id = ?", matID).Error; err != nil {
							return fmt.Errorf("查询物料失败 %s: %w", itemCfg.MatCode, err)
						}

						procStage := itemCfg.ProcStage
						setupMins, runMins := getWorkHoursForStage(procStage, itemCfg.Qty)

						var supplierID *model.ID
						if mat.PreferredSupplierID != nil && *mat.PreferredSupplierID != "" {
							supplierID = mat.PreferredSupplierID
						} else {
							if supCode, ok := matSupplierMap[itemCfg.MatCode]; ok {
								if sid, ok := supCodeToID[supCode]; ok {
									supplierID = &sid
								}
							}
						}

						bomItem := model.BOMItem{
							ID:           model.ID(uuid.NewString()),
							BOMID:        prodBOM.ID,
							SubsystemID:  &subSys.ID,
							MaterialID:   matID,
							ParentItemID: &subsysRootID,
							Level:        3,
							ItemType:     itemCfg.ItemType,
							ItemNo:       fmt.Sprintf("ITM-%04d", sortOrder),
							MakeOrBuy:    itemCfg.MakeBuy,
							Quantity:     itemCfg.Qty,
							Unit:         mat.Unit,
							SortOrder:    sortOrder,
							IsKeyPart:    itemCfg.IsKey,
							IsCritical:   itemCfg.IsKey,
							ProcessStage: procStage,
							SetupMinutes: setupMins,
							RunMinutes:   runMins,
							LaborMinutes: setupMins + runMins,
							LeadTimeDays: mat.LeadTimeDays,
							SupplierID:   supplierID,
							MaterialType: mat.MaterialType,
							IsAuxiliary:  mat.IsAuxiliary,
							IsVirtual:    mat.IsVirtual,
							PositionNo:   fmt.Sprintf("P-%03d-%03d", subIdx+1, sortOrder),
						}
						bomItem.CreatedAt = now
						bomItem.UpdatedAt = now
						if err := gdb.Create(&bomItem).Error; err != nil {
							return fmt.Errorf("创建BOM项失败 %s: %w", itemCfg.MatCode, err)
						}
						if itemCfg.IsKey {
							keyMaterialIDs[matID] = true
						}
						sortOrder++
						totalBOMItems++
					}
				}
			}
		}
		fmt.Printf("  项目 %s BOM创建完成\n", proj.Code)
	}
	fmt.Printf("  共创建 %d BOM, %d 子系统, %d BOM物料项\n", totalBOMs, totalSubsystems, totalBOMItems)

	fmt.Println("\n[8/11] 导入标准工艺工序OP-010~OP-100...")
	gdb.Exec("DELETE FROM bom_process_routes WHERE 1=1")
	processRoutes := []struct {
		Code, Name, Parent, Ws string
		Setup, Run, Sort       float64
		Desc                   string
	}{
		{"OP-010", "现场勘测", "", "勘测组", 60, 480, 0, "项目现场实地勘察，测量尺寸、确认环境条件、记录安装点位"},
		{"OP-020", "深化设计", "", "设计部", 120, 1440, 1, "施工图深化设计，BOM细化，点位图、接线图、系统图绘制"},
		{"OP-030", "设备采购", "", "采购部", 30, 10080, 2, "按BOM清单采购设备材料，供应商下单、跟货、到货验收"},
		{"OP-040", "进场施工准备", "", "项目部", 0, 0, 3, "进场前准备工作，施工方案报审、安全交底、临设搭建"},
		{"OP-041", "基础施工", "OP-040", "土建班", 30, 240, 4, "设备基础浇筑、立杆基础、机柜基础、接地网施工"},
		{"OP-042", "线缆敷设", "OP-040", "布线班", 15, 960, 5, "电源线、网线、光纤、控制线敷设，线缆标识、测试"},
		{"OP-043", "设备安装", "OP-040", "安装班", 20, 960, 6, "摄像机、传感器、机柜、设备支架安装固定，设备就位"},
		{"OP-050", "网络调试", "", "网络组", 30, 480, 7, "交换机配置、VLAN划分、IP地址规划、网络连通性测试"},
		{"OP-060", "设备调试", "", "调试组", 60, 0, 8, "各子系统设备单体调试"},
		{"OP-061", "摄像机调试", "OP-060", "视频组", 15, 30, 9, "摄像机角度调整、焦距调节、图像参数设置、夜视测试"},
		{"OP-062", "平台配置", "OP-060", "平台组", 30, 120, 10, "平台软件安装、设备接入、用户权限、录像策略配置"},
		{"OP-063", "传感器校准", "OP-060", "传感组", 15, 20, 11, "温湿度、烟感、水浸、电流等传感器零点校准、量程标定"},
		{"OP-070", "系统联调", "", "集成组", 60, 480, 12, "各子系统联动调试，系统功能联调，联动逻辑验证"},
		{"OP-080", "AI算法配置", "", "AI组", 120, 960, 13, "AI算法部署、模型加载、场景标定、识别率优化调整"},
		{"OP-090", "测试验收", "", "QA组", 60, 0, 14, "系统测试验收阶段"},
		{"OP-091", "单体测试", "OP-090", "QA组", 20, 120, 15, "各设备单体功能测试，性能指标检测，功能项逐一验证"},
		{"OP-092", "联调测试", "OP-090", "QA组", 30, 240, 16, "系统联调测试，场景模拟测试，压力测试，稳定性测试"},
		{"OP-093", "用户验收", "OP-090", "QA组", 60, 480, 17, "用户现场验收，验收文档签署，问题整改确认"},
		{"OP-100", "培训交付", "", "交付组", 30, 240, 18, "用户操作培训，文档资料交付，系统移交，售后交底"},
	}
	opCount := 0
	for _, op := range processRoutes {
		newOp := model.BOMProcessRoute{
			ID:           model.ID(uuid.NewString()),
			Code:         op.Code,
			Name:         op.Name,
			ParentCode:   op.Parent,
			SortOrder:    int(op.Sort),
			Workstation:  op.Ws,
			SetupMinutes: op.Setup,
			RunMinutes:   op.Run,
			Description:  op.Desc,
		}
		newOp.CreatedAt = now
		newOp.UpdatedAt = now
		gdb.Create(&newOp)
		opCount++
	}
	fmt.Printf("  已导入 %d 道标准工序\n", opCount)

	fmt.Println("\n[9/11] 创建协同支撑数据（合同/订单/库存/工单/质检/出库）...")
	docSeq = 0
	contractCount := 0
	soCount := 0
	poCount := 0
	invCount := 0
	moCount := 0
	qiCount := 0
	outCount := 0

	for _, proj := range powerProjects {
		projID := projCodeToID[proj.Code]
		batchInfos := projectBatchMap[proj.Code]
		custID := custCodeToID[proj.CustomerCode]
		corrID := proj.RootCorrelationID

		docSeq++
		contract := model.Contract{
			ID:            model.ID(uuid.NewString()),
			ContractNo:    fmt.Sprintf("CON-PWR-%04d", docSeq),
			Title:         proj.Name + "合同",
			ContractType:  "sales",
			Stage:         proj.Stage,
			ReferenceType: "project",
			ReferenceID:   &projID,
			ProjectID:     &projID,
			CorrelationID: corrID,
			TotalAmount:   proj.ContractAmount,
			Status:        "signed",
			SignDate:      &now,
			Remark:        proj.Remark,
			CreatedBy:     &adminUserID,
		}
		contract.CreatedAt = now
		contract.UpdatedAt = now
		gdb.Create(&contract)
		contractCount++

		docSeq++
		so := model.SalesOrder{
			ID:            model.ID(uuid.NewString()),
			SalesOrderNo:  fmt.Sprintf("SO-PWR-%04d", docSeq),
			CustomerID:    custID,
			ProjectID:     &projID,
			CorrelationID: corrID,
			Status:        "confirmed",
			TotalAmount:   proj.ContractAmount * 0.95,
			CreatedBy:     &adminUserID,
		}
		so.CreatedAt = now
		so.UpdatedAt = now
		gdb.Create(&so)
		soCount++

		var soItemTotal float64
		for _, bi := range batchInfos {
			for piIdx, prodID := range bi.ProductIDs {
				prodPrice := 80000.0 + float64(piIdx*10000)
				prodQty := 1
				soItem := model.SalesOrderItem{
					ID:        model.ID(uuid.NewString()),
					OrderID:   so.ID,
					ProductID: prodID,
					Quantity:  prodQty,
					UnitPrice: prodPrice,
					Amount:    prodPrice * float64(prodQty),
				}
				gdb.Create(&soItem)
				soItemTotal += soItem.Amount
			}
		}
		gdb.Model(&so).Update("total_amount", soItemTotal)

		for _, bi := range batchInfos {
			supCode := proj.SupplierCode
			if supCode == "" {
				supCode = "SUP-VS-HIK"
			}
			supID := supCodeToID[supCode]
			docSeq++
			po := model.PurchaseOrder{
				ID:              model.ID(uuid.NewString()),
				PurchaseOrderNo: fmt.Sprintf("PO-PWR-%04d", docSeq),
				SupplierID:      supID,
				ProjectID:       &projID,
				BatchID:         &bi.BatchID,
				CorrelationID:   bi.BatchCorrID,
				Status:          "placed",
				OrderDate:       now,
				TotalAmount:     bi.Quantity * 35000,
				CreatedBy:       &adminUserID,
			}
			po.CreatedAt = now
			po.UpdatedAt = now
			gdb.Create(&po)
			poCount++

			poItemMatCodes := getBOMItemMaterialCodes(bi.ProductIDs, prodBOMMap, gdb)
			var poTotal float64
			for _, matCode := range poItemMatCodes {
				if matID, ok := matCodeToID[matCode]; ok {
					var mat model.Material
					gdb.First(&mat, "id = ?", matID)
					qty := 1.0
					poi := model.PurchaseOrderItem{
						ID:         model.ID(uuid.NewString()),
						OrderID:    po.ID,
						MaterialID: matID,
						Quantity:   qty,
						UnitPrice:  mat.UnitPrice,
						Amount:     mat.UnitPrice * qty,
					}
					poi.CreatedAt = now
					gdb.Create(&poi)
					poTotal += poi.Amount
				}
			}
			gdb.Model(&po).Update("total_amount", poTotal)

			docSeq++
			qi := model.QualityInspection{
				ID:             model.ID(uuid.NewString()),
				InspectionNo:   fmt.Sprintf("QI-PWR-%04d", docSeq),
				InspectionType: "incoming",
				SourceType:     "batch",
				SourceID:       bi.BatchID,
				ProjectID:      &projID,
				BatchID:        &bi.BatchID,
				Result:         "pass",
				InspectionDate: now,
				Remark:         "批次来料检验合格",
			}
			qi.CreatedAt = now
			qi.UpdatedAt = now
			gdb.Create(&qi)
			qiCount++

			if proj.Stage == "shipped" || proj.Stage == "completed" || proj.Stage == "implementation" {
				for _, prodID := range bi.ProductIDs {
					if pbomID, ok := prodBOMMap[prodID]; ok {
						var bomItems []model.BOMItem
						gdb.Where("bom_id = ? AND level = 3 AND is_key_part = ?", pbomID, true).Find(&bomItems)
						for _, item := range bomItems {
							docSeq++
							ob := model.OutboundOrder{
								ID:              model.ID(uuid.NewString()),
								OutboundOrderNo: fmt.Sprintf("OUT-PWR-%04d", docSeq),
								ProjectID:       &projID,
								BatchID:         &bi.BatchID,
								CorrelationID:   bi.BatchCorrID,
								MaterialID:      item.MaterialID,
								WarehouseID:     defaultWarehouseID,
								Quantity:        item.Quantity,
								LotNo:           bi.BatchNo,
								Status:          "issued",
								CreatedBy:       &adminUserID,
								Remark:          bi.BatchName + "出库",
							}
							ob.CreatedAt = now
							ob.UpdatedAt = now
							gdb.Create(&ob)
							outCount++
						}
					}
				}
			}

			for prodIdx, prodID := range bi.ProductIDs {
				if pbomID, ok := prodBOMMap[prodID]; ok {
					docSeq++
					prodName := ""
					if prodIdx < len(bi.ProdCodes) {
						prodName = prodCodeToName[bi.ProdCodes[prodIdx]]
					}
					poProd := model.ProductionOrder{
						ID:                model.ID(uuid.NewString()),
						ProductionOrderNo: fmt.Sprintf("MO-PWR-%04d", docSeq),
						ProductID:         prodID,
						ProjectID:         &projID,
						BatchID:           &bi.BatchID,
						BOMID:             &pbomID,
						CorrelationID:     bi.BatchCorrID,
						Status:            "in_progress",
						PlannedQty:        1,
						CreatedBy:         &adminUserID,
						Remark:            prodName + "生产工单",
					}
					poProd.CreatedAt = now
					poProd.UpdatedAt = now
					gdb.Create(&poProd)
					moCount++
				}
			}
		}
	}

	for matID := range keyMaterialIDs {
		var mat model.Material
		gdb.First(&mat, "id = ?", matID)
		inv := model.Inventory{
			ID:          model.ID(uuid.NewString()),
			MaterialID:  matID,
			WarehouseID: defaultWarehouseID,
			Quantity:    mat.SafetyStock * 2,
			ReservedQty: 0,
		}
		inv.UpdatedAt = now
		gdb.Create(&inv)
		invCount++
	}

	fmt.Printf("  合同: %d, 销售订单: %d, 采购订单: %d, 库存: %d, 生产工单: %d, 质检: %d, 出库单: %d\n",
		contractCount, soCount, poCount, invCount, moCount, qiCount, outCount)

	fmt.Println("\n[10/11] 验证数据完整性并打印统计...")
	var matCount, custCount, supCount, prodCount int64
	var projCount, batchCount, bomCount, bomItemCount, subSysCount int64
	gdb.Model(&model.Material{}).Count(&matCount)
	gdb.Model(&model.Customer{}).Count(&custCount)
	gdb.Model(&model.Supplier{}).Count(&supCount)
	gdb.Model(&model.Product{}).Count(&prodCount)
	gdb.Model(&model.Project{}).Count(&projCount)
	gdb.Model(&model.GoodsBatch{}).Count(&batchCount)
	gdb.Model(&model.BOM{}).Count(&bomCount)
	gdb.Model(&model.BOMItem{}).Count(&bomItemCount)
	gdb.Model(&model.BOMSubsystem{}).Count(&subSysCount)

	fmt.Println("  ========== 数据统计 ==========")
	fmt.Printf("  物料: %d\n", matCount)
	fmt.Printf("  客户: %d\n", custCount)
	fmt.Printf("  供应商: %d\n", supCount)
	fmt.Printf("  产品: %d\n", prodCount)
	fmt.Printf("  项目: %d\n", projCount)
	fmt.Printf("  批次: %d\n", batchCount)
	fmt.Printf("  BOM: %d\n", bomCount)
	fmt.Printf("  BOM子系统: %d\n", subSysCount)
	fmt.Printf("  BOM物料项: %d\n", bomItemCount)
	fmt.Printf("  合同: %d\n", contractCount)
	fmt.Printf("  库存记录: %d\n", invCount)
	fmt.Println("  ==============================")

	fmt.Println("\n[11/11] 完成!")

	return nil
}

func lookupCustomerName(code string, m map[string]string) string {
	if name, ok := m[code]; ok {
		return name
	}
	return ""
}

func getWorkHoursForStage(stage string, qty float64) (setup, run float64) {
	baseHours := map[string]struct{ s, r float64 }{
		"OP-010": {60, 480},
		"OP-020": {120, 1440},
		"OP-030": {30, 10080},
		"OP-041": {30, 240},
		"OP-042": {15, 960},
		"OP-043": {20, 960},
		"OP-050": {30, 480},
		"OP-061": {15, 30},
		"OP-062": {30, 120},
		"OP-063": {15, 20},
		"OP-070": {60, 480},
		"OP-080": {120, 960},
		"OP-091": {20, 120},
		"OP-092": {30, 240},
		"OP-093": {60, 480},
		"OP-100": {30, 240},
	}
	if h, ok := baseHours[stage]; ok {
		return h.s, h.r * qty
	}
	return 10, 60 * qty
}

func getBOMItemMaterialCodes(prodIDs []model.ID, prodBOMMap map[model.ID]model.ID, gdb *gorm.DB) []string {
	codes := make(map[string]bool)
	for _, prodID := range prodIDs {
		if bomID, ok := prodBOMMap[prodID]; ok {
			var items []model.BOMItem
			gdb.Where("bom_id = ? AND level = 3", bomID).Find(&items)
			for _, item := range items {
				if item.IsKeyPart {
					var mat model.Material
					gdb.First(&mat, "id = ?", item.MaterialID)
					codes[mat.Code] = true
				}
			}
		}
	}
	result := make([]string, 0, len(codes))
	for code := range codes {
		result = append(result, code)
	}
	return result
}

func getPowerMaterials() []struct {
	Code, Name, Spec, Unit, Category, MaterialType, MakeOrBuy, Icon, Color string
	UnitPrice, LeadTimeDays, SafetyStock                                   float64
	IsKey, IsVirtual, IsAux                                                bool
} {
	return []struct {
		Code, Name, Spec, Unit, Category, MaterialType, MakeOrBuy, Icon, Color string
		UnitPrice, LeadTimeDays, SafetyStock                                   float64
		IsKey, IsVirtual, IsAux                                                bool
	}{
		{"MAT-VS-CAM-4K-DOME", "4K高清红外球型摄像机", "4K·H.265·红外30m·IP67·PoE", "台", "前端采集", "purchased_part", "buy", "📹", "#1890ff", 3800.00, 14, 50, true, false, false},
		{"MAT-VS-CAM-4K-BULLET", "4K高清红外枪型摄像机", "4K·镜头2.8-12mm·PoE·IP66", "台", "前端采集", "purchased_part", "buy", "📷", "#1890ff", 2600.00, 14, 80, true, false, false},
		{"MAT-VS-CAM-PTZ", "高清云台摄像机", "200万像素·30倍光学变焦·IP66", "台", "前端采集", "purchased_part", "buy", "🎥", "#1890ff", 8500.00, 21, 20, true, false, false},
		{"MAT-VS-CAM-THERMAL-DUAL", "双光谱热成像摄像机", "可见光+热成像·测温·烟火识别", "台", "前端采集", "purchased_part", "buy", "🌡️", "#f5222d", 28600.00, 30, 10, true, false, false},
		{"MAT-VS-CAM-FACE", "人脸识别摄像机", "200万·AI人脸·双目活体·宽动态", "台", "前端采集", "purchased_part", "buy", "👤", "#eb2f96", 5800.00, 21, 25, true, false, false},
		{"MAT-VS-NVR-128", "128路NVR", "128路·16盘位·RAID·4K·GB28181", "台", "存储设备", "purchased_part", "buy", "💾", "#52c41a", 28000.00, 21, 10, true, false, false},
		{"MAT-VS-HDD-8T", "监控级硬盘8TB", "8TB·7200RPM·256MB·CMR", "块", "存储设备", "purchased_part", "buy", "💿", "#52c41a", 1280.00, 7, 100, false, false, false},
		{"MAT-VS-SVR", "视频监控管理服务器", "2U·至强银牌·128GB·双电源·GPU支持", "台", "中心设备", "purchased_part", "buy", "🖥️", "#722ed1", 45000.00, 30, 10, true, false, false},
		{"MAT-VS-VMS-LIC", "视频平台软件授权", "GB28181·Onvif·100路授权", "套", "软件授权", "purchased_part", "buy", "🔑", "#722ed1", 38000.00, 7, 5, true, false, false},
		{"MAT-IOT-TEMP", "智能温湿度传感器", "SHT30·RS485·-40~125°C·Modbus", "只", "传感件", "purchased_part", "buy", "🌡️", "#13c2c2", 380.00, 14, 200, false, false, false},
		{"MAT-IOT-SMOKE", "烟雾报警器", "光电式·DC12-24V·继电器输出", "只", "传感件", "purchased_part", "buy", "🚨", "#f5222d", 260.00, 14, 150, true, false, false},
		{"MAT-IOT-WATER", "水浸传感器", "电极式·RS485·开关量输出", "只", "传感件", "purchased_part", "buy", "💧", "#1890ff", 180.00, 14, 100, true, false, false},
		{"MAT-IOT-CT", "智能电流互感器", "CT 1000/5·精度0.2级·IEC61850", "只", "传感件", "purchased_part", "buy", "⚡", "#faad14", 680.00, 21, 80, false, false, false},
		{"MAT-IOT-GAS-SF6", "SF6气体监测传感器", "红外·SF6/O2双气体·泄漏报警", "只", "传感件", "purchased_part", "buy", "💨", "#722ed1", 2800.00, 21, 30, true, false, false},
		{"MAT-IOT-GW-EDGE", "边缘计算网关", "ARM·Linux·Docker·4G/5G·AI推理", "台", "传输设备", "purchased_part", "buy", "📡", "#52c41a", 8600.00, 21, 20, true, false, false},
		{"MAT-IOT-RTU", "智能RTU远程终端", "16AI/16DI/8DO·RS485·4G·Modbus", "台", "传输设备", "purchased_part", "buy", "📟", "#1890ff", 3200.00, 21, 40, true, false, false},
		{"MAT-NET-SW-24G-POE", "24口千兆PoE交换机", "24GE PoE+·4SFP·二层网管·370W", "台", "传输设备", "purchased_part", "buy", "🔀", "#1890ff", 3600.00, 14, 60, true, false, false},
		{"MAT-NET-SW-10G", "万兆核心交换机", "48×10GE·8×100GE·VXLAN·堆叠", "台", "核心交换", "purchased_part", "buy", "🔀", "#722ed1", 58000.00, 30, 5, true, false, false},
		{"MAT-NET-SW-8G-POE", "8口千兆PoE交换机", "8GE PoE+·2SFP·二层·150W·工业级", "台", "传输设备", "purchased_part", "buy", "🔀", "#1890ff", 1800.00, 14, 80, false, false, false},
		{"MAT-NET-UTP-CAT6", "六类网线", "CAT6·UTP·305m/箱·LSZH", "箱", "线缆", "purchased_part", "buy", "🧵", "#fa8c16", 780.00, 7, 100, false, false, false},
		{"MAT-NET-RACK-42U", "42U服务器机柜", "600×1100·42U·含PDU·风扇", "台", "机房设备", "purchased_part", "buy", "🗄️", "#595959", 4200.00, 14, 20, false, false, false},
		{"MAT-NET-UPS-10K", "在线式UPS 10KVA", "10KVA/9KW·在线式·后备1小时·并机", "台", "电源设备", "purchased_part", "buy", "🔋", "#faad14", 28000.00, 30, 8, true, false, false},
		{"MAT-NET-SPD-3IN1", "三合一防雷器", "电源/视频/控制·1000Mbps", "套", "防雷设备", "purchased_part", "buy", "⚡", "#f5222d", 380.00, 14, 200, true, false, false},
		{"MAT-IT-SVR-2U", "2U双路机架式服务器", "双路至强Gold·256GB·8盘位·冗余电源", "台", "中心设备", "purchased_part", "buy", "🖥️", "#722ed1", 58000.00, 30, 25, true, false, false},
		{"MAT-IT-SVR-4U-GPU", "4U GPU服务器", "双路至强·512GB·8×GPU·10×NVMe", "台", "算力设备", "purchased_part", "buy", "💻", "#eb2f96", 168000.00, 45, 8, true, false, false},
		{"MAT-IT-FW", "工业防火墙", "千兆·工业级·OT/IT隔离·等级保护", "台", "安全设备", "purchased_part", "buy", "🛡️", "#f5222d", 38000.00, 30, 15, true, false, false},
		{"MAT-AI-EDGE-ORIN", "AI边缘计算盒Orin", "Jetson Orin NX·16路视频·200TOPS", "台", "智能化设备", "purchased_part", "buy", "🤖", "#722ed1", 18600.00, 30, 30, true, false, false},
		{"MAT-AI-ROBOT-INSPECT", "智能巡检机器人", "SLAM导航·激光雷达·续航8h·自动回充", "台", "智能化设备", "purchased_part", "buy", "🤖", "#eb2f96", 285000.00, 60, 10, true, false, false},
		{"MAT-AI-DRONE", "无人机巡检系统", "4K可见光·热成像·续航45min·自动机场", "套", "智能化设备", "purchased_part", "buy", "🛸", "#722ed1", 280000.00, 45, 5, true, false, false},
		{"MAT-NE-PV-PANEL", "光伏组件550W", "单晶硅·550W·21.5%效率·双玻", "块", "新能源设备", "purchased_part", "buy", "☀️", "#faad14", 1280.00, 21, 200, true, false, false},
		{"MAT-NE-INVERTER-100K", "组串式逆变器100KW", "100KW·MPPT·98.8%效率·三相", "台", "新能源设备", "purchased_part", "buy", "⚡", "#faad14", 28000.00, 30, 15, true, false, false},
		{"MAT-NE-ENERGY-STORAGE", "储能电池柜1MWh", "磷酸铁锂·1MWh·EMS·BMS·液冷", "套", "新能源设备", "purchased_part", "buy", "🔋", "#52c41a", 850000.00, 45, 3, true, false, false},
		{"MAT-ACC-POLE-6M", "监控立杆6米", "6米·热镀锌·含基础法兰·横臂", "根", "结构件", "purchased_part", "buy", "🪧", "#8c8c8c", 1680.00, 14, 100, false, false, false},
		{"MAT-ACC-JB", "室外防水接线箱", "300×400·IP65·含端子排", "个", "配件", "purchased_part", "buy", "📦", "#8c8c8c", 280.00, 7, 200, false, false, false},
		{"MAT-ACC-CAB-RVV3", "RVV3×2.5电源线", "RVV·3×2.5mm²·国标·100m/卷", "卷", "线缆", "purchased_part", "buy", "🔌", "#fa8c16", 680.00, 7, 200, false, false, false},
		{"MAT-ACC-SCREW-KIT", "安装螺丝套件", "膨胀螺栓·螺丝·螺母·垫片·成套", "套", "辅材", "purchased_part", "buy", "🔩", "#8c8c8c", 35.00, 7, 500, false, false, true},
		{"MAT-ACC-GROUNDING", "接地套件", "接地棒·接地线·铜排·接地端子", "套", "辅材", "purchased_part", "buy", "⏚", "#8c8c8c", 380.00, 14, 100, true, false, false},
		{"MAT-ACC-TIE", "尼龙扎带", "国标·4×200·白色·100根/包", "包", "辅材", "purchased_part", "buy", "🎀", "#8c8c8c", 15.00, 7, 500, false, false, true},
		{"MAT-SEC-ACCESS-CONTROL", "门禁控制器", "四门·TCP/IP·韦根·消防联动", "台", "安防设备", "purchased_part", "buy", "🚪", "#1890ff", 2200.00, 14, 40, false, false, false},
		{"MAT-SEC-ALARM-HOST", "报警主机", "8防区·TCP/IP·电话线·APP推送", "台", "安防设备", "purchased_part", "buy", "🚨", "#f5222d", 2800.00, 14, 30, true, false, false},
		{"MAT-ENERGY-TRANSFORMER", "电力变压器监测终端", "变压器油温/绕组/局放·IEC61850", "台", "电力设备", "purchased_part", "buy", "⚡", "#faad14", 12800.00, 30, 20, true, false, false},
		{"MAT-ENERGY-SWITCHGEAR", "高压开关柜智能监测装置", "触头温度/机械特性/局放在线监测", "台", "电力设备", "purchased_part", "buy", "⚡", "#f5222d", 18600.00, 30, 15, true, false, false},
		{"MAT-ENERGY-METER-THREE", "三相智能电表", "0.5S级·RS485·DLT645·双向计量", "只", "电力设备", "purchased_part", "buy", "⚡", "#faad14", 680.00, 14, 200, false, false, false},
		{"MAT-ENERGY-PROTECT", "微机保护装置", "线路/变压器/电容器保护·IEC61850", "台", "电力设备", "purchased_part", "buy", "🛡️", "#f5222d", 8500.00, 21, 30, true, false, false},
		{"MAT-ENERGY-DC-SCREEN", "直流屏电源系统", "220V·100AH·高频开关·蓄电池组", "套", "电力设备", "purchased_part", "buy", "🔋", "#faad14", 38000.00, 30, 10, true, false, false},
		{"MAT-ENERGY-ARRESTER", "避雷器在线监测器", "泄漏电流·动作次数·雷击计数", "只", "电力设备", "purchased_part", "buy", "⚡", "#f5222d", 1280.00, 21, 100, true, false, false},
		{"MAT-ENERGY-INSULATOR", "绝缘子污秽监测装置", "泄漏电流·温湿度·等值盐密", "套", "电力设备", "purchased_part", "buy", "🧪", "#13c2c2", 4200.00, 21, 50, false, false, false},
		{"MAT-ENERGY-CABLE-MONITOR", "电缆局部放电监测", "高频CT·UHF·分布式光纤测温", "套", "电力设备", "purchased_part", "buy", "🔌", "#faad14", 28000.00, 30, 20, true, false, false},
		{"MAT-ENERGY-SCADA-LIC", "SCADA系统软件授权", "IEC61850·四遥·五防·顺控·5000点", "套", "软件授权", "purchased_part", "buy", "💻", "#722ed1", 280000.00, 30, 3, true, false, false},
		{"MAT-ENERGY-WIND-MONITOR", "风电塔筒监测系统", "振动/倾斜/基础沉降·4G回传", "套", "新能源设备", "purchased_part", "buy", "💨", "#13c2c2", 45000.00, 30, 15, true, false, false},
		{"MAT-ENERGY-HYDRO-GOV", "水轮机调速器监控", "转速/开度/有功·PID调节·通信", "套", "新能源设备", "purchased_part", "buy", "💧", "#1890ff", 85000.00, 45, 5, true, false, false},
		{"MAT-ENERGY-PCS", "储能变流器PCS", "500KW·双向·并网/离网·低电压穿越", "台", "新能源设备", "purchased_part", "buy", "⚡", "#52c41a", 128000.00, 45, 8, true, false, false},
		{"MAT-ENERGY-BMS", "电池管理系统BMS", "主动均衡·SOC/SOH估算·CAN通信", "套", "新能源设备", "purchased_part", "buy", "🔋", "#52c41a", 45000.00, 30, 10, true, false, false},
		{"MAT-ENERGY-TRACKER", "光伏跟踪支架控制器", "双轴跟踪·天文算法·大风保护", "台", "新能源设备", "purchased_part", "buy", "☀️", "#faad14", 8500.00, 21, 50, false, false, false},
	}
}

func getPowerCustomers() []struct {
	Code, Name, Contact, Phone, Email, Addr string
} {
	return []struct {
		Code, Name, Contact, Phone, Email, Addr string
	}{
		{"CUS-PWR-GRID-BJ", "国家电网北京市电力公司", "李建国", "010-63123456", "l*******@*******", "北京市西城区西长安街86号"},
		{"CUS-PWR-GRID-SH", "国家电网上海市电力公司", "张卫国", "021-23123456", "z******@*******", "上海市黄浦区南京东路200号"},
		{"CUS-PWR-GRID-GZ", "国家电网广州市供电局", "王志强", "020-87123456", "w******@*******", "广州市越秀区东风中路268号"},
		{"CUS-PWR-GRID-SZ", "深圳供电局有限公司", "陈伟明", "0755-88123457", "c*******@*******", "深圳市罗湖区深南东路4020号"},
		{"CUS-PWR-GRID-HZ", "国家电网杭州市供电公司", "周建华", "0571-51123456", "z******@*******", "杭州市上城区建国中路219号"},
		{"CUS-PWR-GRID-NJ", "国家电网南京市供电公司", "吴德才", "025-84123456", "w*@*******", "南京市鼓楼区中山北路251号"},
		{"CUS-PWR-GRID-CD", "国家电网成都市供电公司", "郑永兴", "028-68123456", "z******@*******", "成都市锦江区东风路17号"},
		{"CUS-PWR-GRID-WH", "国家电网武汉市供电公司", "孙光明", "027-82123456", "s******@*******", "武汉市江岸区解放大道1529号"},
		{"CUS-PWR-GRID-XA", "国家电网西安市供电公司", "赵秦生", "029-86123456", "z**@*******", "西安市新城区尚德路79号"},
		{"CUS-PWR-GRID-CQ", "国家电网重庆市电力公司", "黄渝生", "023-63123456", "h**@*******", "重庆市渝中区中山三路21号"},
		{"CUS-PWR-GRID-TJ", "国家电网天津市电力公司", "刘海涛", "022-24123456", "l**@*******", "天津市河北区五经路39号"},
		{"CUS-PWR-GRID-JN", "国家电网济南市供电公司", "陈鲁宁", "0531-80123456", "c**@*******", "济南市经二路158号"},
		{"CUS-PWR-GRID-SY", "国家电网沈阳市供电公司", "马振东", "024-23123456", "m*@*******", "沈阳市和平区八经街94号"},
		{"CUS-PWR-GRID-CC", "国家电网长春市供电公司", "韩松长", "0431-88123456", "h*@*******", "长春市南关区人民大街4966号"},
		{"CUS-PWR-GRID-HRB", "国家电网哈尔滨市供电公司", "杨雪松", "0451-84123456", "y**@*******", "哈尔滨市道里区尚志大街188号"},
		{"CUS-PWR-GRID-KM", "中国南方电网云南电网", "李滇云", "0871-63123456", "l**@*******", "昆明市拓东路73号"},
		{"CUS-PWR-GRID-GX", "中国南方电网广西电网", "黄壮乡", "0771-5612345", "h**@*******", "南宁市民主路6号"},
		{"CUS-PWR-GRID-GD", "中国南方电网广东电网", "王粤海", "020-85123456", "w**@*******", "广州市越秀区东风中路268号"},
		{"CUS-GEN-HUANENG", "中国华能集团有限公司", "刘能元", "010-63123456", "l**@***********", "北京市西城区复兴门南大街2号"},
		{"CUS-GEN-DATANG", "中国大唐集团有限公司", "赵庆波", "010-66123456", "z**@***********", "北京市西城区广宁伯街1号"},
		{"CUS-GEN-HUADIAN", "中国华电集团有限公司", "陈建华", "010-83123456", "c**@***********", "北京市西城区宣武门内大街2号"},
		{"CUS-GEN-CPIC", "国家电力投资集团", "孙力斌", "010-66123457", "s**@****", "北京市西城区金融大街28号"},
		{"CUS-GEN-YANGTZE", "中国长江三峡集团", "吴三峡", "010-57123456", "w*@**********", "北京市海淀区玉渊潭南路1号"},
		{"CUS-EPC-POWERCHINA", "中国电力建设集团", "郑电建", "010-58123458", "z**@*********", "北京市海淀区车公庄西路22号"},
		{"CUS-EPC-ENERGYCHINA", "中国能源建设集团", "林能建", "010-59123456", "l**@***********", "北京市朝阳区西大望路甲22号"},
		{"CUS-SUBWAY-BJ", "北京地铁运营有限公司", "马轨道", "010-68345678", "m*@************", "北京市西城区西直门外大街2号"},
		{"CUS-SUBWAY-SH", "上海申通地铁集团", "孙申通", "021-63123456", "s**@************", "上海市黄浦区中山南路28号"},
		{"CUS-SUBWAY-GZ", "广州地铁集团", "黄羊城", "020-83123456", "h**@************", "广州市海珠区新港东路1238号"},
		{"CUS-AIRPORT-PEK", "首都机场集团", "周空港", "010-64541111", "z**@***************", "北京市顺义区机场西路"},
		{"CUS-AIRPORT-PVG", "上海机场集团浦东机场", "吴云海", "021-68341000", "w*@**************", "上海市浦东新区启航路900号"},
		{"CUS-AIRPORT-HGH", "杭州萧山国际机场", "钱空港", "0571-86661234", "q*@********", "杭州市萧山区机场大道"},
		{"CUS-AIRPORT-BAIYUN", "广州白云国际机场", "白云港", "020-36066999", "b*@************", "广州市花都区机场大道东888号"},
		{"CUS-SMART-CITY", "智慧城市建设发展集团", "高智城", "0755-88123456", "g**@******************", "深圳市南山区科技园南区"},
		{"CUS-SMART-PARK", "中关村科技园区建设", "卢创新", "010-88123456", "l*@****************", "北京市海淀区中关村大街1号"},
		{"CUS-SMART-HOSPITAL", "协和医院信息中心", "张医者", "010-69151234", "z*@************", "北京市东城区帅府园1号"},
		{"CUS-COAL-SHENHUA", "国家能源集团神东煤炭", "高安全", "0912-8123456", "g*@**********", "陕西省榆林市神木市大柳塔镇"},
		{"CUS-PORT-SH", "上海国际港务集团", "沈海港", "021-55123456", "s**@*******", "上海市虹口区东大名路358号"},
	}
}

func getPowerSuppliers() []struct {
	Code, Name, Contact, Phone, Email, Addr string
	Rating                                  float64
} {
	return []struct {
		Code, Name, Contact, Phone, Email, Addr string
		Rating                                  float64
	}{
		{"SUP-VS-HIK", "杭州海康威视数字技术股份有限公司", "方海康", "0571-88123456", "f**@***********", "杭州市滨江区阡陌路555号", 4.9},
		{"SUP-VS-DAHUA", "浙江大华技术股份有限公司", "沈大华", "0571-87123456", "s**@************", "杭州市滨江区滨安路1187号", 4.8},
		{"SUP-VS-UNIVIEW", "浙江宇视科技有限公司", "余宇视", "0571-86123456", "y*@**********", "杭州市滨江区江汉路1785号", 4.7},
		{"SUP-NET-H3C", "新华三技术有限公司", "马华三", "0571-86123456", "m*@*******", "杭州市滨江区长河路466号", 4.9},
		{"SUP-NET-HW", "华为技术有限公司", "徐华为", "0755-28123456", "x*@*******", "深圳市龙岗区坂田华为基地", 4.9},
		{"SUP-NET-ZTE", "中兴通讯股份有限公司", "朱中兴", "0755-26123456", "z*@*******", "深圳市南山区科技南路55号", 4.7},
		{"SUP-NET-RUIJIE", "锐捷网络股份有限公司", "胡锐捷", "0591-83123456", "h*@**********", "福州市仓山区金山大道618号", 4.6},
		{"SUP-IT-LENOVO", "联想集团", "曹联想", "010-58123456", "c**@*******", "北京市海淀区上地创业路6号", 4.7},
		{"SUP-IT-INSPUR", "浪潮电子信息产业股份有限公司", "韩浪潮", "0531-88123456", "h*@*******", "济南市浪潮路1036号", 4.7},
		{"SUP-IT-SUGON", "曙光信息产业有限公司", "贾曙光", "010-56123456", "j*@********", "北京市海淀区东北旺西路8号", 4.6},
		{"SUP-IT-DELL", "戴尔(中国)有限公司", "戴戴尔", "0592-8123456", "d**@****", "厦门市金尚路2388号", 4.8},
		{"SUP-AI-NVIDIA", "英伟达半导体科技(上海)", "黄英伟", "021-61123456", "j***@*******", "上海市浦东新区张东路1387号", 4.9},
		{"SUP-AI-HORIZON", "地平线信息技术有限公司", "余地平线", "010-88123456", "y*@************", "北京市海淀区中关村软件园", 4.7},
		{"SUP-IOT-ZLG", "广州致远电子有限公司", "廖致远", "020-28123456", "l**@*****", "广州市天河区软件园建中路61号", 4.5},
		{"SUP-IOT-MOXA", "摩莎科技(上海)", "摩莎工", "021-61123457", "m***@********", "上海市闵行区陈行公路2388号", 4.6},
		{"SUP-CAB-TIANJIN", "天津电缆厂", "白天津", "022-27123456", "b**@**********", "天津市南开区黄河道519号", 4.6},
		{"SUP-CAB-FAR-EAST", "远东电缆有限公司", "蒋远东", "0510-87123456", "j**@**************", "宜兴市高塍镇远东大道8号", 4.7},
		{"SUP-SEC-QI-ANXIN", "奇安信科技集团股份有限公司", "汤奇安", "010-88123456", "t**@*********", "北京市西城区西直门外南路1号", 4.8},
		{"SUP-SEC-VENUSTECH", "启明星辰信息技术集团", "齐启明", "010-82123456", "q*@*************", "北京市海淀区东北旺西路8号", 4.7},
		{"SUP-SEC-SANGFOR", "深信服科技股份有限公司", "何深服", "0755-86123456", "h*@***********", "深圳市南山区学苑大道1001号", 4.7},
		{"SUP-NE-LONGI", "隆基绿能科技股份有限公司", "李振国", "029-81123456", "l**@**********", "西安市长安区航天基地", 4.8},
		{"SUP-NE-SUNGROW", "阳光电源股份有限公司", "曹阳光", "0551-65123456", "c**@**********", "合肥市高新区习友路1699号", 4.8},
		{"SUP-NE-CATL", "宁德时代新能源科技", "曾宁德", "0593-8123456", "z**@*******", "宁德市蕉城区漳湾镇新港路2号", 4.9},
		{"SUP-ENERGY-XD", "中国西电集团", "秦高压", "029-84123456", "q*@*****", "西安市唐兴路7号", 4.7},
		{"SUP-ENERGY-TBEA", "特变电工股份有限公司", "张特变", "0994-2123456", "z****@******", "新疆昌吉市北京南路189号", 4.6},
	}
}

func getMaterialSupplierMap() map[string]string {
	return map[string]string{
		"MAT-VS-CAM-4K-DOME":      "SUP-VS-HIK",
		"MAT-VS-CAM-4K-BULLET":    "SUP-VS-DAHUA",
		"MAT-VS-CAM-PTZ":          "SUP-VS-HIK",
		"MAT-VS-CAM-THERMAL-DUAL": "SUP-VS-DAHUA",
		"MAT-VS-NVR-128":          "SUP-VS-HIK",
		"MAT-VS-SVR":              "SUP-IT-INSPUR",
		"MAT-NET-SW-24G-POE":      "SUP-NET-H3C",
		"MAT-NET-SW-10G":          "SUP-NET-HW",
		"MAT-IT-SVR-2U":           "SUP-IT-LENOVO",
		"MAT-IT-SVR-4U-GPU":       "SUP-IT-INSPUR",
		"MAT-IT-FW":               "SUP-SEC-QI-ANXIN",
		"MAT-AI-EDGE-ORIN":        "SUP-AI-HORIZON",
		"MAT-AI-ROBOT-INSPECT":    "SUP-VS-DAHUA",
		"MAT-AI-DRONE":            "SUP-VS-HIK",
		"MAT-IOT-RTU":             "SUP-IOT-MOXA",
		"MAT-ACC-CAB-RVV3":        "SUP-CAB-TIANJIN",
		"MAT-NE-PV-PANEL":         "SUP-NE-LONGI",
		"MAT-NE-INVERTER-100K":    "SUP-NE-SUNGROW",
		"MAT-NE-ENERGY-STORAGE":   "SUP-NE-CATL",
		"MAT-SEC-ALARM-HOST":      "SUP-VS-HIK",
		"MAT-ENERGY-TRANSFORMER":  "SUP-ENERGY-XD",
		"MAT-ENERGY-PROTECT":      "SUP-ENERGY-XD",
		"MAT-ENERGY-DC-SCREEN":    "SUP-ENERGY-TBEA",
		"MAT-ENERGY-PCS":          "SUP-NE-SUNGROW",
		"MAT-ENERGY-BMS":          "SUP-NE-CATL",
	}
}

func getPowerProducts() []struct {
	Code, Name, Spec, Unit, Category string
} {
	return []struct {
		Code, Name, Spec, Unit, Category string
	}{
		{"PRD-VS-SUB110", "110kV变电站视频监控系统", "VS-2026-SUB110·GB/T28181·30天存储·16路", "套", "视频监控"},
		{"PRD-VS-SUB220", "220kV变电站视频监控系统", "VS-2026-SUB220·32路·AI分析·无人机巡检联动", "套", "视频监控"},
		{"PRD-VS-SUB500", "500kV超高压变电站视频监控系统", "VS-2026-SUB500·64路·全景拼接·智能巡检", "套", "视频监控"},
		{"PRD-VS-LINE", "输电线路在线监测系统", "VS-2026-LINE·多传感器·4G/5G回传·微气象·覆冰舞动", "套", "视频监控"},
		{"PRD-VS-STATION", "车站/枢纽视频监控系统", "VS-2026-STATION·大规模·人脸/车牌识别·多业务联动", "套", "视频监控"},
		{"PRD-VS-AIRPORT", "机场智能视频监控系统", "VS-2026-AIRPORT·全景监控·飞机跟踪·周界雷达融合", "套", "视频监控"},
		{"PRD-IOT-PD", "智能配电房监控系统", "IoT-2026-PD·温湿度/水浸/烟感·LoRaWAN·24/7无人值守", "套", "物联网"},
		{"PRD-IOT-ENV", "变电站环境监测系统", "IoT-2026-ENV·六合一传感器·SCADA集成·IEC61850", "套", "物联网"},
		{"PRD-IOT-CABLE", "电缆隧道监测系统", "IoT-2026-CABLE·温感/烟感/水位·机器人巡检·防火", "套", "物联网"},
		{"PRD-BD-PWR", "电力大数据分析平台", "BD-2026-PWR·12节点·PB级·Spark/Flink·AI/ML", "套", "大数据平台"},
		{"PRD-BD-DATA", "电网运行数据中台", "BD-2026-DATA·多源接入·实时处理·BI可视化·数据治理", "套", "大数据平台"},
		{"PRD-IA-ROBOT", "变电站智能巡检系统", "IA-2026-ROBOT·2台机器人·全覆盖·AI缺陷检测·表计识别", "套", "智能化"},
		{"PRD-IA-AIVS", "AI视频智能分析系统", "IA-2026-AIVS·烟火/人员/违章/安全帽检测·99%准确率", "套", "智能化"},
		{"PRD-IA-THERMAL", "电力红外热成像监测系统", "IA-2026-THERMAL·热缺陷诊断·温度预警·热像图库·趋势分析", "套", "智能化"},
		{"PRD-IA-UAV", "无人机智能巡检系统", "IA-2026-UAV·自动机场·航线规划·AI缺陷识别·一键报告", "套", "智能化"},
		{"PRD-IT-SCADA", "变电站综合自动化系统", "IT-2026-SCADA·IEC61850·四遥·五防闭锁·顺控", "套", "信息化平台"},
		{"PRD-IT-ICS", "工业控制安全防护平台", "IT-2026-ICS·OT/IT隔离·威胁检测·等保2.0三级合规", "套", "信息化平台"},
		{"PRD-NE-PV", "光伏电站智能化系统", "NE-2026-PV·组件监控·逆变器管理·功率预测·AGC/AVC", "套", "新能源"},
		{"PRD-NE-WIND", "风电场智能化监控系统", "NE-2026-WIND·风机SCADA·振动监测·功率预测·偏航优化", "套", "新能源"},
		{"PRD-NE-STORAGE", "储能电站能量管理系统", "NE-2026-STORAGE·EMS·BMS·PCS协调·峰谷套利·需量控制", "套", "新能源"},
		{"PRD-NE-HYDRO", "水电站智能化监控系统", "NE-2026-HYDRO·机组监控·状态检修·水情测报·优化调度", "套", "新能源"},
		{"PRD-SEC-ZHOUJIE", "智能周界安防系统", "SEC-2026-ZHOUJIE·雷达+视频+AI·零误报·全天候·电子地图", "套", "安防"},
		{"PRD-SMART-CITY", "智慧城市运营管理平台", "SMART-2026-CITY·城市大脑·事件分拨·AI调度·领导驾驶舱", "套", "智慧城市"},
		{"PRD-SMART-PARK", "智慧园区综合管理平台", "SMART-2026-PARK·门禁/停车/能耗/视频/物业·一屏统管", "套", "智慧园区"},
		{"PRD-XUELIANG", "雪亮工程视频联网平台", "SEC-2026-XUELIANG·万级视频接入·综治网格·群众参与·AI研判", "套", "雪亮工程"},
		{"PRD-COAL-SAFETY", "煤矿安全监控系统", "SAF-2026-COAL·瓦斯/一氧化碳/人员定位·KJ系统·防爆", "套", "安全监控"},
		{"PRD-PORT-SMART", "智慧港口管控平台", "PORT-2026·岸桥/场桥/集卡·无人驾驶·智能理货·AIS", "套", "智慧港口"},
		{"PRD-ENERGY-SUB-MONITOR", "变电站智能辅助监控系统", "PWR-2026-SUB·视频/环境/消防/安全一体化·DL/T 283", "套", "电力监控"},
	}
}

func getPowerProjects() []struct {
	Code, Name, CustomerCode, SupplierCode, Status, Stage, Remark string
	ContractAmount                                                float64
	Batches                                                       []struct {
		LotNo, MaterialName string
		Qty                 float64
		Stage               string
		Prods               []string
	}
	RootCorrelationID model.ID
} {
	projects := []struct {
		Code, Name, CustomerCode, SupplierCode, Status, Stage, Remark string
		ContractAmount                                                float64
		Batches                                                       []struct {
			LotNo, MaterialName string
			Qty                 float64
			Stage               string
			Prods               []string
		}
		RootCorrelationID model.ID
	}{
		{
			"PRJ-PWR-2026-001", "BJ-110kV城西变电站视频监控及环境监测项目", "CUS-PWR-GRID-BJ", "SUP-VS-HIK",
			"in_progress", "implementation", "北京城西110kV变电站新建工程配套视频监控、环境监测、门禁、周界防范一体化系统",
			2680000, nil, "",
		},
		{
			"PRJ-PWR-2026-002", "GD-500kV珠三角输电线路可视化监测工程", "CUS-PWR-GRID-GD", "SUP-VS-HIK",
			"in_progress", "implementation", "广东电网珠三角地区500kV输电线路在线监测系统，含视频、覆冰、舞动、微气象",
			8600000, nil, "",
		},
		{
			"PRJ-PWR-2026-003", "SH-城市轨道交通15号线弱电智能化集成项目", "CUS-SUBWAY-SH", "SUP-NET-HW",
			"in_progress", "design", "上海地铁15号线视频监控、门禁、乘客信息、安检智能化大集成项目",
			12800000, nil, "",
		},
		{
			"PRJ-PWR-2026-004", "PKX-大兴机场能源管理智能化项目", "CUS-AIRPORT-PEK", "SUP-NET-H3C",
			"completed", "shipped", "北京大兴国际机场能源管控中心智能化升级，含能耗监测、AI优化调度",
			5800000, nil, "",
		},
		{
			"PRJ-PWR-2026-005", "HZ-亚运村智慧配电房改造项目", "CUS-PWR-GRID-HZ", "SUP-VS-DAHUA",
			"in_progress", "implementation", "杭州亚运村区域30座配电房智能化改造，机器人巡检、AI分析、远程运维",
			4200000, nil, "",
		},
		{
			"PRJ-PWR-2026-006", "CD-高铁牵引变电站工业网络安全防护项目", "CUS-EPC-ENERGYCHINA", "SUP-SEC-QI-ANXIN",
			"in_progress", "design", "成渝高铁沿线20座牵引变电站工控安全防护、等保2.0三级达标",
			3800000, nil, "",
		},
		{
			"PRJ-PWR-2026-007", "SH-220kV浦东变电站智能化升级项目", "CUS-PWR-GRID-SH", "SUP-NET-HW",
			"in_progress", "implementation", "上海浦东220kV变电站智慧化升级，智能巡检机器人、一键顺控、辅控一体化",
			4800000, nil, "",
		},
		{
			"PRJ-PWR-2026-008", "GZ-广州地铁18号线智慧车站项目", "CUS-SUBWAY-GZ", "SUP-VS-HIK",
			"in_progress", "implementation", "广州地铁18号线智慧车站示范线，AI客服、无感安检、智能运维",
			16800000, nil, "",
		},
		{
			"PRJ-PWR-2026-009", "PVG-浦东机场智能视频监控系统", "CUS-AIRPORT-PVG", "SUP-VS-HIK",
			"completed", "shipped", "上海浦东国际机场T3航站楼视频监控系统，全景监控、飞机跟踪、AI行为分析",
			12000000, nil, "",
		},
		{
			"PRJ-PWR-2026-010", "NJ-华能江苏光伏电站智能化项目", "CUS-GEN-HUANENG", "SUP-NE-LONGI",
			"in_progress", "implementation", "华能江苏盐城200MW光伏电站智能化系统，组件级监控、无人机巡检、功率预测",
			6800000, nil, "",
		},
		{
			"PRJ-PWR-2026-011", "NM-大唐内蒙古风电智能化项目", "CUS-GEN-DATANG", "SUP-NE-SUNGROW",
			"in_progress", "design", "大唐内蒙古乌兰察布500MW风电场智能化，风机SCADA、振动监测、故障诊断",
			7800000, nil, "",
		},
		{
			"PRJ-PWR-2026-012", "ZJ-华电浙江储能电站EMS系统", "CUS-GEN-HUADIAN", "SUP-NE-CATL",
			"in_progress", "implementation", "华电浙江宁波100MW/200MWh储能电站能量管理系统，AGC、峰谷套利、需量控制",
			5200000, nil, "",
		},
		{
			"PRJ-PWR-2026-013", "CQ-500kV渝北变电站智能巡检机器人项目", "CUS-PWR-GRID-CQ", "SUP-VS-DAHUA",
			"in_progress", "procurement", "重庆渝北500kV变电站轨道式+轮式智能巡检机器人全覆盖，AI表计识别、热缺陷检测",
			3500000, nil, "",
		},
		{
			"PRJ-PWR-2026-014", "SZ-深圳雪亮工程四期视频联网项目", "CUS-PWR-GRID-SZ", "SUP-NET-HW",
			"in_progress", "integration", "深圳市雪亮工程四期，5万路视频接入、AI研判、综治网格联动",
			28000000, nil, "",
		},
		{
			"PRJ-PWR-2026-015", "WH-华中电网特高压换流站辅助监控项目", "CUS-PWR-GRID-WH", "SUP-VS-HIK",
			"in_progress", "testing", "华中电网特高压换流站辅助监控系统，阀厅红外测温、消防联动、周界安防",
			9200000, nil, "",
		},
		{
			"PRJ-PWR-2026-016", "XA-西北电网330kV输电线路无人机巡检", "CUS-PWR-GRID-XA", "SUP-VS-HIK",
			"in_progress", "procurement", "西北电网330kV输电线路无人机自动机场巡检系统，10个机场覆盖500公里线路",
			15800000, nil, "",
		},
		{
			"PRJ-PWR-2026-017", "TJ-天津智慧港口岸电智能化项目", "CUS-PORT-SH", "SUP-NE-SUNGROW",
			"in_progress", "implementation", "天津港集装箱码头岸电智能化系统，船舶岸电接入、能耗监测、智能调度",
			4500000, nil, "",
		},
		{
			"PRJ-PWR-2026-018", "JN-山东电网配电自动化终端全覆盖项目", "CUS-PWR-GRID-JN", "SUP-NET-H3C",
			"in_progress", "implementation", "山东电网济南地区配电自动化终端全覆盖，三遥、故障定位、自愈重构",
			6500000, nil, "",
		},
		{
			"PRJ-PWR-2026-019", "SY-东北电网66kV变电站综合自动化改造", "CUS-PWR-GRID-SY", "SUP-NET-HW",
			"completed", "completed", "沈阳供电公司20座66kV变电站综合自动化改造，IEC61850、无人值守",
			8800000, nil, "",
		},
		{
			"PRJ-PWR-2026-020", "KM-南方电网云南水电站智能化项目", "CUS-PWR-GRID-KM", "SUP-NE-SUNGROW",
			"in_progress", "design", "云南金沙江流域水电站智能化监控，机组状态检修、水情测报、优化调度",
			12000000, nil, "",
		},
		{
			"PRJ-PWR-2026-021", "CC-长春地铁6号线弱电系统集成", "CUS-SUBWAY-BJ", "SUP-VS-HIK",
			"in_progress", "procurement", "长春地铁6号线弱电系统总承包，视频监控、门禁、PIS、安检集成",
			18000000, nil, "",
		},
		{
			"PRJ-PWR-2026-022", "HRB-哈尔滨冰雪大世界智慧园区项目", "CUS-SMART-PARK", "SUP-VS-DAHUA",
			"completed", "shipped", "哈尔滨冰雪大世界智慧园区管理系统，人流监测、智能疏导、应急指挥",
			3200000, nil, "",
		},
		{
			"PRJ-PWR-2026-023", "GX-广西电网电缆隧道机器人巡检项目", "CUS-PWR-GRID-GX", "SUP-VS-DAHUA",
			"in_progress", "implementation", "南宁市区电缆隧道智能巡检机器人，防火、测温、水位监测、应急通信",
			5600000, nil, "",
		},
		{
			"PRJ-PWR-2026-024", "GD-神华神东煤矿安全监控升级项目", "CUS-COAL-SHENHUA", "SUP-SEC-QI-ANXIN",
			"in_progress", "integration", "神东煤炭大柳塔煤矿安全监控系统升级，瓦斯、人员定位、视频AI联动",
			7200000, nil, "",
		},
		{
			"PRJ-PWR-2026-025", "HGH-杭州萧山机场弱电信息集成项目", "CUS-AIRPORT-HGH", "SUP-NET-H3C",
			"in_progress", "design", "杭州萧山机场T4航站楼弱电信息集成，航班显示、安检、视频、广播统一平台",
			22000000, nil, "",
		},
		{
			"PRJ-PWR-2026-026", "NJ-南京智慧医院后勤一体化平台", "CUS-SMART-HOSPITAL", "SUP-NET-HW",
			"in_progress", "testing", "南京协和医院后勤智慧平台，设备监控、能耗管理、物流、安防一体化",
			2800000, nil, "",
		},
		{
			"PRJ-PWR-2026-027", "CD-成都天府新区智慧城市大脑项目", "CUS-SMART-CITY", "SUP-NET-HW",
			"in_progress", "procurement", "成都天府新区智慧城市运营管理中心，城市大脑、AI调度、领导驾驶舱",
			35000000, nil, "",
		},
		{
			"PRJ-PWR-2026-028", "CAN-广州白云机场周界安防雷达项目", "CUS-AIRPORT-BAIYUN", "SUP-VS-HIK",
			"in_progress", "implementation", "广州白云机场飞行区周界安防系统，毫米波雷达+视频融合、零误报",
			6800000, nil, "",
		},
		{
			"PRJ-PWR-2026-029", "CPIC-国家电投黄河上游水电储能项目", "CUS-GEN-CPIC", "SUP-NE-CATL",
			"in_progress", "design", "国家电投黄河上游水电200MW/400MWh共享储能电站，EMS、AGC、调频辅助服务",
			18000000, nil, "",
		},
		{
			"PRJ-PWR-2026-030", "TG-三峡集团长江流域水文监测智能化", "CUS-GEN-YANGTZE", "SUP-AI-HORIZON",
			"completed", "completed", "三峡集团长江流域水文监测智能化升级，水位/流量/水质AI预测、防洪调度",
			15000000, nil, "",
		},
	}

	batchConfigs := []struct {
		Stage    string
		Products []string
	}{
		{"design", []string{"PRD-VS-SUB110"}},
		{"procurement", []string{"PRD-VS-SUB220", "PRD-IOT-ENV"}},
		{"implementation", []string{"PRD-IA-ROBOT", "PRD-VS-SUB110", "PRD-IOT-PD"}},
		{"integration", []string{"PRD-IA-AIVS", "PRD-BD-PWR"}},
		{"testing", []string{"PRD-IA-AIVS", "PRD-SEC-ZHOUJIE"}},
		{"shipped", []string{"PRD-VS-SUB110", "PRD-IOT-ENV"}},
		{"completed", []string{"PRD-VS-SUB220", "PRD-IT-SCADA", "PRD-BD-DATA"}},
	}

	for i := range projects {
		proj := &projects[i]
		proj.RootCorrelationID = model.ID(uuid.NewString())

		stage := proj.Stage
		batchCount := 2
		if i%3 == 0 {
			batchCount = 3
		}

		var batches []struct {
			LotNo, MaterialName string
			Qty                 float64
			Stage               string
			Prods               []string
		}

		prodSet := []string{"PRD-VS-SUB110", "PRD-IOT-ENV", "PRD-IA-ROBOT", "PRD-BD-PWR", "PRD-IT-SCADA"}
		if proj.Name != "" {
			if containsStr(proj.Name, "光伏") {
				prodSet = []string{"PRD-NE-PV", "PRD-IA-UAV", "PRD-BD-PWR"}
			} else if containsStr(proj.Name, "风电") {
				prodSet = []string{"PRD-NE-WIND", "PRD-IA-UAV"}
			} else if containsStr(proj.Name, "储能") {
				prodSet = []string{"PRD-NE-STORAGE", "PRD-NE-PV"}
			} else if containsStr(proj.Name, "地铁") || containsStr(proj.Name, "轨道") {
				prodSet = []string{"PRD-VS-STATION", "PRD-SEC-ZHOUJIE", "PRD-BD-DATA"}
			} else if containsStr(proj.Name, "机场") {
				prodSet = []string{"PRD-VS-AIRPORT", "PRD-SEC-ZHOUJIE"}
			} else if containsStr(proj.Name, "雪亮") {
				prodSet = []string{"PRD-XUELIANG", "PRD-BD-PWR", "PRD-IA-AIVS"}
			} else if containsStr(proj.Name, "煤矿") {
				prodSet = []string{"PRD-COAL-SAFETY", "PRD-IA-AIVS"}
			} else if containsStr(proj.Name, "港口") {
				prodSet = []string{"PRD-PORT-SMART", "PRD-SEC-ZHOUJIE"}
			} else if containsStr(proj.Name, "智慧") {
				prodSet = []string{"PRD-SMART-CITY", "PRD-SMART-PARK", "PRD-BD-DATA"}
			} else if containsStr(proj.Name, "水电") {
				prodSet = []string{"PRD-NE-HYDRO", "PRD-BD-PWR"}
			} else if containsStr(proj.Name, "医院") {
				prodSet = []string{"PRD-SMART-PARK", "PRD-IOT-ENV"}
			}
		}

		for b := 0; b < batchCount; b++ {
			prodsForBatch := prodSet
			if b == 1 {
				if len(prodSet) > 1 {
					prodsForBatch = prodSet[1:]
				}
			} else if b == 2 {
				if len(prodSet) > 2 {
					prodsForBatch = prodSet[2:]
				}
			}
			if len(prodsForBatch) == 0 {
				prodsForBatch = prodSet[:1]
			}
			if len(prodsForBatch) > 3 {
				prodsForBatch = prodsForBatch[:3]
			}

			batchStage := stage
			if b > 0 {
				for _, sc := range batchConfigs {
					if sc.Stage == stage {
						break
					}
				}
			}

			batches = append(batches, struct {
				LotNo, MaterialName string
				Qty                 float64
				Stage               string
				Prods               []string
			}{
				LotNo:        fmt.Sprintf("LOT-PWR-2026-%03d-%c", i+1, 'A'+b),
				MaterialName: fmt.Sprintf("%s-%s批次", proj.Name, string(rune('A'+b))),
				Qty:          1.0,
				Stage:        batchStage,
				Prods:        prodsForBatch,
			})
		}
		proj.Batches = batches
	}

	return projects
}

type BOMItemConfig struct {
	MatCode   string
	ItemType  string
	MakeBuy   string
	Qty       float64
	IsKey     bool
	IsKeyC    bool
	ProcStage string
}

type BOMSubsystemConfig struct {
	Subsystem string
	Items     []BOMItemConfig
}

func getProductBOMConfig() map[string][]BOMSubsystemConfig {
	return map[string][]BOMSubsystemConfig{
		"PRD-VS-SUB110": {
			{"前端采集子系统", []BOMItemConfig{
				{"MAT-VS-CAM-4K-DOME", "component", "buy", 16, true, true, "OP-043"},
				{"MAT-VS-CAM-4K-BULLET", "component", "buy", 8, true, false, "OP-043"},
				{"MAT-VS-CAM-PTZ", "component", "buy", 4, true, true, "OP-043"},
				{"MAT-ACC-POLE-6M", "part", "buy", 28, false, false, "OP-041"},
			}},
			{"传输网络子系统", []BOMItemConfig{
				{"MAT-NET-SW-24G-POE", "component", "buy", 4, true, false, "OP-043"},
				{"MAT-NET-SW-8G-POE", "component", "buy", 6, false, false, "OP-043"},
				{"MAT-NET-UTP-CAT6", "part", "buy", 10, false, false, "OP-042"},
			}},
			{"中心设备子系统", []BOMItemConfig{
				{"MAT-VS-NVR-128", "component", "buy", 1, true, true, "OP-043"},
				{"MAT-VS-HDD-8T", "part", "buy", 16, false, false, "OP-043"},
				{"MAT-VS-SVR", "component", "buy", 1, true, true, "OP-043"},
				{"MAT-NET-RACK-42U", "part", "buy", 1, false, false, "OP-043"},
				{"MAT-NET-UPS-10K", "component", "buy", 1, true, false, "OP-043"},
			}},
			{"平台软件子系统", []BOMItemConfig{
				{"MAT-VS-VMS-LIC", "component", "buy", 1, true, true, "OP-062"},
			}},
			{"辅材配件子系统", []BOMItemConfig{
				{"MAT-ACC-JB", "part", "buy", 30, false, false, "OP-043"},
				{"MAT-ACC-CAB-RVV3", "part", "buy", 20, false, false, "OP-042"},
				{"MAT-ACC-SCREW-KIT", "auxiliary", "buy", 1, false, false, "OP-043"},
				{"MAT-ACC-GROUNDING", "part", "buy", 1, true, false, "OP-041"},
				{"MAT-ACC-TIE", "auxiliary", "buy", 5, false, false, "OP-042"},
			}},
		},
		"PRD-IA-ROBOT": {
			{"机器人本体子系统", []BOMItemConfig{
				{"MAT-AI-ROBOT-INSPECT", "component", "buy", 2, true, true, "OP-043"},
			}},
			{"充电房子系统", []BOMItemConfig{
				{"MAT-ACC-JB", "part", "buy", 2, false, false, "OP-043"},
				{"MAT-NET-UPS-10K", "component", "buy", 1, true, false, "OP-043"},
			}},
			{"平台软件子系统", []BOMItemConfig{
				{"MAT-VS-SVR", "component", "buy", 1, true, false, "OP-043"},
				{"MAT-IT-SVR-2U", "component", "buy", 1, true, true, "OP-080"},
			}},
			{"辅材配件子系统", []BOMItemConfig{
				{"MAT-ACC-SCREW-KIT", "auxiliary", "buy", 1, false, false, "OP-043"},
			}},
		},
		"PRD-NE-PV": {
			{"光伏组件子系统", []BOMItemConfig{
				{"MAT-NE-PV-PANEL", "component", "buy", 364, true, true, "OP-043"},
			}},
			{"逆变升压子系统", []BOMItemConfig{
				{"MAT-NE-INVERTER-100K", "component", "buy", 2, true, true, "OP-043"},
			}},
			{"监控通信子系统", []BOMItemConfig{
				{"MAT-AI-EDGE-ORIN", "component", "buy", 1, true, false, "OP-043"},
				{"MAT-NET-SW-8G-POE", "component", "buy", 2, false, false, "OP-043"},
			}},
			{"辅材配件子系统", []BOMItemConfig{
				{"MAT-ACC-CAB-RVV3", "part", "buy", 5, false, false, "OP-042"},
				{"MAT-ACC-GROUNDING", "part", "buy", 1, true, false, "OP-041"},
				{"MAT-ACC-SCREW-KIT", "auxiliary", "buy", 1, false, false, "OP-043"},
			}},
		},
	}
}

func getDefaultBOMConfig() []BOMSubsystemConfig {
	return []BOMSubsystemConfig{
		{"前端采集子系统", []BOMItemConfig{
			{"MAT-VS-CAM-4K-BULLET", "component", "buy", 8, true, true, "OP-043"},
			{"MAT-IOT-TEMP", "component", "buy", 10, false, false, "OP-043"},
			{"MAT-IOT-SMOKE", "component", "buy", 6, true, false, "OP-043"},
			{"MAT-IOT-WATER", "component", "buy", 4, true, false, "OP-043"},
		}},
		{"传输网络子系统", []BOMItemConfig{
			{"MAT-NET-SW-24G-POE", "component", "buy", 2, true, false, "OP-043"},
			{"MAT-NET-UTP-CAT6", "part", "buy", 5, false, false, "OP-042"},
		}},
		{"中心设备子系统", []BOMItemConfig{
			{"MAT-IT-SVR-2U", "component", "buy", 1, true, true, "OP-043"},
			{"MAT-NET-RACK-42U", "part", "buy", 1, false, false, "OP-043"},
			{"MAT-NET-UPS-10K", "component", "buy", 1, true, false, "OP-043"},
		}},
		{"平台软件子系统", []BOMItemConfig{
			{"MAT-VS-VMS-LIC", "component", "buy", 1, true, true, "OP-062"},
		}},
		{"辅材配件子系统", []BOMItemConfig{
			{"MAT-ACC-JB", "part", "buy", 15, false, false, "OP-043"},
			{"MAT-ACC-CAB-RVV3", "part", "buy", 10, false, false, "OP-042"},
			{"MAT-ACC-SCREW-KIT", "auxiliary", "buy", 1, false, false, "OP-043"},
			{"MAT-ACC-GROUNDING", "part", "buy", 1, true, false, "OP-041"},
			{"MAT-ACC-TIE", "auxiliary", "buy", 3, false, false, "OP-042"},
		}},
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && searchStr(s, substr)
}

func searchStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
