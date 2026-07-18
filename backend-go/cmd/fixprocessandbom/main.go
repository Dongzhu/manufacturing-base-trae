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
)

type ProcessStage struct {
	Code string
	Name string
	Type string
}

var allProcessStages = []ProcessStage{
	{"OP-010", "现场勘测", "设计类"},
	{"OP-020", "深化设计", "设计类"},
	{"OP-025", "施工图设计", "设计类"},
	{"OP-030", "物料采购", "采购类"},
	{"OP-033", "物料到货检验", "验收类"},
	{"OP-036", "仓储管理", "采购类"},
	{"OP-040", "集成装配", "安装类"},
	{"OP-043", "设备老化测试", "调试类"},
	{"OP-046", "工厂验收(FAT)", "验收类"},
	{"OP-050", "包装发货", "安装类"},
	{"OP-053", "物流运输", "采购类"},
	{"OP-056", "现场开箱验收", "验收类"},
	{"OP-060", "基础施工", "安装类"},
	{"OP-063", "线缆敷设", "安装类"},
	{"OP-066", "设备安装", "安装类"},
	{"OP-070", "设备接线", "安装类"},
	{"OP-073", "系统上电", "调试类"},
	{"OP-076", "单机调试", "调试类"},
	{"OP-080", "系统联调", "调试类"},
	{"OP-083", "联调测试", "调试类"},
	{"OP-086", "现场验收(SAT)", "验收类"},
	{"OP-090", "试运行", "调试类"},
	{"OP-095", "竣工验收", "验收类"},
	{"OP-098", "培训交付", "验收类"},
	{"OP-100", "售后服务", "验收类"},
}

var targetBatches = []string{
	"LOT-PWR-2026-028-A",
	"LOT-PWR-2026-025-A",
	"LOT-PWR-2026-004-A",
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  工序和BOM修复工具")
	fmt.Println("============================================")

	_ = godotenv.Load(".env")
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:12345678@tcp(127.0.0.1:13306)/ry-vue?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	}

	gdb, err := connectDB(dsn)
	if err != nil {
		fmt.Printf("ERROR: 数据库连接失败: %v\n", err)
		os.Exit(1)
	}

	rand.Seed(time.Now().UnixNano())

	if err := fixProcessStages(gdb); err != nil {
		fmt.Printf("ERROR: 修复工序失败: %v\n", err)
		os.Exit(1)
	}

	if err := fixMissingProductBOMs(gdb); err != nil {
		fmt.Printf("ERROR: 修复产品BOM失败: %v\n", err)
		os.Exit(1)
	}

	if err := verifyAndPrintSummary(gdb); err != nil {
		fmt.Printf("ERROR: 验证失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ 工序和BOM修复完成!")
}

func connectDB(dsn string) (*gorm.DB, error) {
	candidates := []string{
		dsn,
		"root:12345678@tcp(127.0.0.1:13306)/ry-vue?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		"root:123456@tcp(127.0.0.1:3306)/ry-vue?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		"root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
	}

	for _, candidate := range candidates {
		gdb, err := gorm.Open(mysql.Open(candidate), &gorm.Config{})
		if err != nil {
			fmt.Printf("  尝试连接 %s 失败: %v\n", candidate, err)
			continue
		}
		var dbName string
		gdb.Raw("SELECT DATABASE()").Scan(&dbName)
		fmt.Printf("  成功连接数据库: %s\n", dbName)
		return gdb, nil
	}

	return nil, fmt.Errorf("无法连接到任何数据库")
}

func fixProcessStages(gdb *gorm.DB) error {
	now := time.Now()

	fmt.Println("\n[1/3] 查询当前工序数据...")
	var existingStages []string
	if err := gdb.Raw("SELECT DISTINCT process_stage FROM bom_items WHERE process_stage LIKE 'OP-%'").Scan(&existingStages).Error; err != nil {
		return fmt.Errorf("查询现有工序失败: %w", err)
	}
	fmt.Printf("  当前distinct OP-工序数量: %d\n", len(existingStages))

	standardSet := make(map[string]ProcessStage)
	for _, ps := range allProcessStages {
		standardSet[ps.Code] = ps
	}

	var nonStandardStages []string
	for _, s := range existingStages {
		if _, ok := standardSet[s]; !ok && s != "" {
			nonStandardStages = append(nonStandardStages, s)
		}
	}
	fmt.Printf("  发现 %d 个非标准工序: %v\n", len(nonStandardStages), nonStandardStages)

	fmt.Println("\n[2/3] 将非标准工序更新为标准工序...")
	if len(nonStandardStages) > 0 {
		var nonStandardItems []model.BOMItem
		if err := gdb.Where("process_stage IN ? AND level = ?", nonStandardStages, 3).Find(&nonStandardItems).Error; err == nil {
			fmt.Printf("  找到 %d 个使用非标准工序的level=3 BOMItem\n", len(nonStandardItems))
			for _, item := range nonStandardItems {
				ps := allProcessStages[rand.Intn(len(allProcessStages))]
				setupMin, setupMax, runMin, runMax := getWorkMinutesRange(ps.Type)
				setupMinutes := setupMin + rand.Float64()*(setupMax-setupMin)
				runMinutes := runMin + rand.Float64()*(runMax-runMin)
				laborMinutes := runMinutes

				updates := map[string]interface{}{
					"process_stage": ps.Code,
					"setup_minutes": setupMinutes,
					"run_minutes":   runMinutes,
					"labor_minutes": laborMinutes,
					"updated_at":    now,
				}
				gdb.Model(&model.BOMItem{}).Where("id = ?", item.ID).Updates(updates)
			}
		}

		var nonStandardItemsAll []model.BOMItem
		if err := gdb.Where("process_stage IN ?", nonStandardStages).Find(&nonStandardItemsAll).Error; err == nil {
			for _, item := range nonStandardItemsAll {
				ps := allProcessStages[rand.Intn(len(allProcessStages))]
				gdb.Model(&model.BOMItem{}).Where("id = ?", item.ID).Update("process_stage", ps.Code)
			}
		}
		fmt.Println("  非标准工序已更新")
	}

	fmt.Println("\n[3/3] 确保每个标准工序都有20-50个BOMItem...")

	for _, ps := range allProcessStages {
		var currentCount int64
		gdb.Model(&model.BOMItem{}).Where("process_stage = ? AND level = ?", ps.Code, 3).Count(&currentCount)

		if currentCount >= 20 {
			continue
		}

		targetCount := rand.Intn(31) + 20
		needCount := int(targetCount) - int(currentCount)
		if needCount <= 0 {
			continue
		}
		if needCount > 100 {
			needCount = 50
		}

		fmt.Printf("  工序 %s (%s) 当前 %d 个，补充 %d 个\n", ps.Code, ps.Name, currentCount, needCount)
		setupMin, setupMax, runMin, runMax := getWorkMinutesRange(ps.Type)

		var candidates []model.BOMItem
		gdb.Where("level = ? AND id NOT IN (SELECT id FROM bom_items WHERE process_stage = ?)", 3, ps.Code).
			Order("RAND()").Limit(needCount).Find(&candidates)

		for _, item := range candidates {
			setupMinutes := setupMin + rand.Float64()*(setupMax-setupMin)
			runMinutes := runMin + rand.Float64()*(runMax-runMin)
			laborMinutes := runMinutes

			updates := map[string]interface{}{
				"process_stage": ps.Code,
				"setup_minutes": setupMinutes,
				"run_minutes":   runMinutes,
				"labor_minutes": laborMinutes,
				"updated_at":    now,
			}
			gdb.Model(&model.BOMItem{}).Where("id = ?", item.ID).Updates(updates)
		}
	}

	return nil
}

func getWorkMinutesRange(stageType string) (setupMin, setupMax, runMin, runMax float64) {
	switch stageType {
	case "安装类":
		return 15, 60, 120, 480
	case "调试类":
		return 30, 90, 240, 960
	case "设计类":
		return 30, 120, 480, 1440
	case "采购类":
		return 10, 30, 60, 240
	case "验收类":
		return 15, 45, 120, 360
	default:
		return 15, 60, 120, 480
	}
}

func copyBOMItemsFromSource(gdb *gorm.DB, srcBOMID model.ID, targetBOMID model.ID, targetCount int, now time.Time) int {
	copied := 0

	var srcItems []model.BOMItem
	if err := gdb.Where("bom_id = ?", srcBOMID).Limit(targetCount * 3).Find(&srcItems).Error; err != nil {
		return 0
	}

	if len(srcItems) == 0 {
		return 0
	}

	rand.Shuffle(len(srcItems), func(i, j int) {
		srcItems[i], srcItems[j] = srcItems[j], srcItems[i]
	})

	for _, srcItem := range srcItems {
		if copied >= targetCount {
			break
		}

		psCode := srcItem.ProcessStage
		if psCode == "" {
			psCode = allProcessStages[rand.Intn(len(allProcessStages))].Code
		}

		var ps *ProcessStage
		for _, p := range allProcessStages {
			if p.Code == psCode {
				ps = &p
				break
			}
		}
		if ps == nil {
			ps = &allProcessStages[rand.Intn(len(allProcessStages))]
			psCode = ps.Code
		}

		setupMinutes := srcItem.SetupMinutes
		runMinutes := srcItem.RunMinutes
		laborMinutes := srcItem.LaborMinutes
		if setupMinutes == 0 && runMinutes == 0 {
			sMin, sMax, rMin, rMax := getWorkMinutesRange(ps.Type)
			setupMinutes = sMin + rand.Float64()*(sMax-sMin)
			runMinutes = rMin + rand.Float64()*(rMax-rMin)
			laborMinutes = runMinutes
		}

		newItem := model.BOMItem{
			ID:                    model.ID(uuid.NewString()),
			BOMID:                 targetBOMID,
			SubsystemID:           nil,
			MaterialID:            srcItem.MaterialID,
			ParentItemID:          nil,
			Level:                 3,
			Spec:                  srcItem.Spec,
			ItemType:              srcItem.ItemType,
			ItemNo:                srcItem.ItemNo,
			DrawingNo:             srcItem.DrawingNo,
			MaterialVersion:       srcItem.MaterialVersion,
			MakeOrBuy:             srcItem.MakeOrBuy,
			IsVirtual:             srcItem.IsVirtual,
			IsAuxiliary:           srcItem.IsAuxiliary,
			IsCritical:            srcItem.IsCritical,
			IsKeyPart:             srcItem.IsKeyPart,
			LeadTimeDays:          srcItem.LeadTimeDays,
			ProcessStage:          psCode,
			SubProcess:            srcItem.SubProcess,
			Workstation:           srcItem.Workstation,
			OperationSeq:          copied + 1,
			SetupMinutes:          setupMinutes,
			RunMinutes:            runMinutes,
			LaborMinutes:          laborMinutes,
			ToolingCode:           srcItem.ToolingCode,
			PositionNo:            srcItem.PositionNo,
			SortOrder:             copied + 1,
			Quantity:              srcItem.Quantity,
			Unit:                  srcItem.Unit,
			ScrapRate:             srcItem.ScrapRate,
			ConstructionScrapRate: srcItem.ConstructionScrapRate,
			UnitPrice:             srcItem.UnitPrice,
			TotalPrice:            srcItem.TotalPrice,
			UnitPriceQuoted:       srcItem.UnitPriceQuoted,
			SupplierID:            srcItem.SupplierID,
			InstallationPoint:     srcItem.InstallationPoint,
			PointCode:             srcItem.PointCode,
			CableLength:           srcItem.CableLength,
			CableSpec:             srcItem.CableSpec,
			CustomFields:          srcItem.CustomFields,
			Model3D:               srcItem.Model3D,
			MaterialType:          srcItem.MaterialType,
			Remark:                srcItem.Remark,
			LockVersion:           0,
			CreatedAt:             now,
			UpdatedAt:             now,
		}

		if err := gdb.Create(&newItem).Error; err != nil {
			continue
		}
		copied++
	}
	return copied
}

func fixMissingProductBOMs(gdb *gorm.DB) error {
	now := time.Now()

	fmt.Println("\n[3/3] 修复缺失产品BOM的批次...")

	for _, batchNo := range targetBatches {
		fmt.Printf("\n  处理批次: %s\n", batchNo)

		var batch model.GoodsBatch
		if err := gdb.Where("lot_no = ?", batchNo).First(&batch).Error; err != nil {
			fmt.Printf("    警告: 未找到批次 %s: %v\n", batchNo, err)
			continue
		}
		fmt.Printf("    批次ID: %s, 项目ID: %s, 关联ID: %s\n", batch.ID, batch.ProjectID, batch.CorrelationID)

		var productBOM model.BOM
		needCreateBOM := true
		needCreateInheritance := true
		needCreateSubsystems := true
		needCopyItems := true

		err := gdb.Where("batch_id = ? AND bom_type = ? AND bom_scope = ?", batch.ID, "product", "product").First(&productBOM).Error
		if err == nil {
			fmt.Printf("    该批次已有产品BOM: %s\n", productBOM.BomNo)
			needCreateBOM = false

			var existingItemCount int64
			gdb.Model(&model.BOMItem{}).Where("bom_id = ?", productBOM.ID).Count(&existingItemCount)
			if existingItemCount >= 5 {
				fmt.Printf("    已有 %d 个BOMItem，无需补充\n", existingItemCount)
				needCopyItems = false
			} else {
				fmt.Printf("    仅有 %d 个BOMItem，需要补充\n", existingItemCount)
			}

			var existingSubCount int64
			gdb.Model(&model.BOMSubsystem{}).Where("bom_id = ?", productBOM.ID).Count(&existingSubCount)
			if existingSubCount >= 2 {
				needCreateSubsystems = false
			}

			var existingInheritance model.BOMInheritance
			if err := gdb.Where("child_bom_id = ?", productBOM.ID).First(&existingInheritance).Error; err == nil {
				needCreateInheritance = false
			}
		}

		var batchBOM model.BOM
		if err := gdb.Where("batch_id = ? AND bom_scope = ?", batch.ID, "batch").First(&batchBOM).Error; err != nil {
			fmt.Printf("    警告: 未找到该批次的批次级BOM: %v\n", err)
			continue
		}
		fmt.Printf("    批次级BOM ID: %s\n", batchBOM.ID)

		if needCreateBOM {
			var product model.Product
			if err := gdb.Order("id ASC").First(&product).Error; err != nil {
				fmt.Printf("    警告: 未找到任何产品: %v\n", err)
				continue
			}
			fmt.Printf("    选用产品: %s (%s)\n", product.Name, product.ID)

			projID := batch.ProjectID
			corrID := batch.CorrelationID
			productBOM = model.BOM{
				ID:            model.ID(uuid.NewString()),
				BomNo:         fmt.Sprintf("BOM-PRD-%s-1", batch.LotNo),
				BomType:       "product",
				BomScope:      "product",
				ProjectID:     &projID,
				BatchID:       &batch.ID,
				CorrelationID: &corrID,
				ProductID:     &product.ID,
				Version:       "1.0",
				Status:        "released",
				IsActive:      true,
				CreatedAt:     now,
				UpdatedAt:     now,
			}

			if err := gdb.Create(&productBOM).Error; err != nil {
				fmt.Printf("    错误: 创建产品BOM失败: %v\n", err)
				continue
			}
			fmt.Printf("    创建产品BOM成功: %s (ID: %s)\n", productBOM.BomNo, productBOM.ID)
		}

		if needCreateInheritance {
			inheritance := model.BOMInheritance{
				ID:              model.ID(uuid.NewString()),
				ParentBOMID:     batchBOM.ID,
				ChildBOMID:      productBOM.ID,
				InheritanceType: "batch_to_product",
				CreatedAt:       now,
			}
			if err := gdb.Create(&inheritance).Error; err != nil {
				fmt.Printf("    警告: 创建BOM继承关系失败: %v\n", err)
			} else {
				fmt.Printf("    创建BOM继承关系成功\n")
			}
		}

		if needCopyItems {
			itemCount := rand.Intn(6) + 5
			fmt.Printf("    计划复制 %d 个BOMItem\n", itemCount)

			copied := copyBOMItemsFromSource(gdb, batchBOM.ID, productBOM.ID, itemCount, now)
			fmt.Printf("    从批次级BOM复制了 %d 个BOMItem\n", copied)

			if copied < itemCount {
				remaining := itemCount - copied

				var projBOM model.BOM
				if err := gdb.Where("project_id = ? AND bom_scope = ?", batch.ProjectID, "project").First(&projBOM).Error; err == nil {
					more := copyBOMItemsFromSource(gdb, projBOM.ID, productBOM.ID, remaining, now)
					copied += more
					remaining -= more
					fmt.Printf("    从项目级BOM复制了 %d 个BOMItem\n", more)
				}

				if copied < itemCount {
					var allBOMs []model.BOM
					gdb.Where("id != ? AND id != ?", productBOM.ID, batchBOM.ID).
						Order("RAND()").Limit(20).Find(&allBOMs)

					for _, srcBOM := range allBOMs {
						if copied >= itemCount {
							break
						}
						more := copyBOMItemsFromSource(gdb, srcBOM.ID, productBOM.ID, remaining, now)
						copied += more
						remaining -= more
					}
				}
				fmt.Printf("    总共复制 %d 个BOMItem\n", copied)
			}
		}

		if needCreateSubsystems {
			var existingSubs []model.BOMSubsystem
			gdb.Where("bom_id = ?", productBOM.ID).Find(&existingSubs)
			if len(existingSubs) == 0 {
				subsystemCount := rand.Intn(2) + 2
				fmt.Printf("    创建 %d 个子系统\n", subsystemCount)
				subsystemNames := []string{"一次系统", "二次系统", "控制系统", "通信系统", "电源系统", "辅助系统"}
				for i := 0; i < subsystemCount; i++ {
					subName := subsystemNames[i%len(subsystemNames)]
					sub := model.BOMSubsystem{
						ID:        model.ID(uuid.NewString()),
						BOMID:     productBOM.ID,
						Code:      fmt.Sprintf("SUB-%s-%02d", "PWR", i+1),
						Name:      subName,
						SortOrder: i + 1,
						CreatedAt: now,
						UpdatedAt: now,
					}
					if err := gdb.Create(&sub).Error; err != nil {
						fmt.Printf("      警告: 创建子系统 %s 失败: %v\n", subName, err)
					}
				}
			}
		}
	}

	return nil
}

func verifyAndPrintSummary(gdb *gorm.DB) error {
	fmt.Println("\n========== 最终验证 ==========")

	var opCount int64
	if err := gdb.Raw("SELECT COUNT(DISTINCT process_stage) FROM bom_items WHERE process_stage LIKE 'OP-%'").Scan(&opCount).Error; err != nil {
		return fmt.Errorf("验证工序数量失败: %w", err)
	}
	fmt.Printf("  OP-工序distinct数量: %d (目标: 25)\n", opCount)
	if opCount == 25 {
		fmt.Println("  ✅ 工序数量正确")
	} else {
		fmt.Printf("  ⚠️  工序数量不匹配，当前: %d\n", opCount)
	}

	var stages []string
	gdb.Raw("SELECT DISTINCT process_stage FROM bom_items WHERE process_stage LIKE 'OP-%' ORDER BY process_stage").Scan(&stages)
	fmt.Printf("  当前工序列表: %v\n", stages)

	var totalBatches int64
	if err := gdb.Model(&model.GoodsBatch{}).Count(&totalBatches).Error; err != nil {
		return fmt.Errorf("统计批次总数失败: %w", err)
	}
	fmt.Printf("\n  批次总数: %d\n", totalBatches)

	var batchesWithProductBOM int64
	if err := gdb.Raw(`
		SELECT COUNT(DISTINCT gb.id) FROM goods_batches gb
		INNER JOIN boms b ON b.batch_id = gb.id AND b.bom_type = 'product' AND b.bom_scope = 'product'
	`).Scan(&batchesWithProductBOM).Error; err != nil {
		return fmt.Errorf("统计有产品BOM的批次失败: %w", err)
	}
	fmt.Printf("  有产品BOM的批次: %d\n", batchesWithProductBOM)

	var batchesWithoutProductBOM []model.GoodsBatch
	if err := gdb.Raw(`
		SELECT gb.* FROM goods_batches gb
		LEFT JOIN boms b ON b.batch_id = gb.id AND b.bom_type = 'product' AND b.bom_scope = 'product'
		WHERE b.id IS NULL
	`).Scan(&batchesWithoutProductBOM).Error; err != nil {
		return fmt.Errorf("查询无产品BOM的批次失败: %w", err)
	}

	if len(batchesWithoutProductBOM) == 0 {
		fmt.Println("  ✅ 所有批次都有对应的产品BOM")
	} else {
		fmt.Printf("  ⚠️  仍有 %d 个批次没有产品BOM:\n", len(batchesWithoutProductBOM))
		for _, b := range batchesWithoutProductBOM {
			fmt.Printf("    - %s\n", b.LotNo)
		}
	}

	fmt.Println("\n========== 统计汇总 ==========")
	var totalBOMItems, totalBOMs, totalInheritances, totalSubsystems int64
	gdb.Model(&model.BOMItem{}).Count(&totalBOMItems)
	gdb.Model(&model.BOM{}).Count(&totalBOMs)
	gdb.Model(&model.BOMInheritance{}).Count(&totalInheritances)
	gdb.Model(&model.BOMSubsystem{}).Count(&totalSubsystems)

	fmt.Printf("  BOMItem总数: %d\n", totalBOMItems)
	fmt.Printf("  BOM总数: %d\n", totalBOMs)
	fmt.Printf("  BOM继承关系数: %d\n", totalInheritances)
	fmt.Printf("  BOM子系统数: %d\n", totalSubsystems)

	for _, batchNo := range targetBatches {
		var batch model.GoodsBatch
		if err := gdb.Where("lot_no = ?", batchNo).First(&batch).Error; err == nil {
			var b model.BOM
			if err := gdb.Where("batch_id = ? AND bom_type = ? AND bom_scope = ?", batch.ID, "product", "product").First(&b).Error; err == nil {
				var itemCount int64
				gdb.Model(&model.BOMItem{}).Where("bom_id = ?", b.ID).Count(&itemCount)
				var subCount int64
				gdb.Model(&model.BOMSubsystem{}).Where("bom_id = ?", b.ID).Count(&subCount)
				fmt.Printf("  批次 %s: 产品BOM=%s, BOMItem数=%d, 子系统数=%d\n", batchNo, b.BomNo, itemCount, subCount)
			}
		}
	}

	return nil
}
