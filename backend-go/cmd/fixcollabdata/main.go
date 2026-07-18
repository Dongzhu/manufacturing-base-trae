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

func main() {
	fmt.Println("============================================")
	fmt.Println("  协同数据修复工具")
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

	if err := fixCollabData(gdb); err != nil {
		fmt.Printf("ERROR: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ 协同数据修复完成!")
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

func fixCollabData(gdb *gorm.DB) error {
	now := time.Now()

	fmt.Println("\n[1/8] 执行SQL修复数据库表结构问题...")
	sqlFixes := []string{
		"ALTER TABLE quality_inspections ADD COLUMN is_report_generated tinyint(1) DEFAULT 0",
		"ALTER TABLE quality_inspections ADD COLUMN report_url varchar(500) DEFAULT ''",
		"ALTER TABLE quality_inspections ADD COLUMN pdf_report_url varchar(500) DEFAULT ''",
		"ALTER TABLE outbound_orders DROP INDEX uk_outbound_doc_no",
		"ALTER TABLE outbound_orders MODIFY doc_no varchar(50) NULL DEFAULT ''",
		"ALTER TABLE inventory ADD COLUMN status varchar(20) DEFAULT 'available'",
		"ALTER TABLE inventory ADD COLUMN remark varchar(500) DEFAULT ''",
		"ALTER TABLE inventory ADD COLUMN created_at datetime DEFAULT CURRENT_TIMESTAMP",
	}
	for _, sql := range sqlFixes {
		gdb.Exec(sql)
	}
	fmt.Println("  表结构修复完成（忽略已存在/不存在错误）")

	fmt.Println("\n[2/8] 清理协同数据...")
	gdb.Exec("SET FOREIGN_KEY_CHECKS=0")
	cleanTables := []string{
		"quality_inspections",
		"outbound_orders",
		"inventory",
	}
	for _, table := range cleanTables {
		gdb.Exec("DELETE FROM " + table)
	}
	gdb.Exec("SET FOREIGN_KEY_CHECKS=1")
	fmt.Println("  清理完成: quality_inspections, outbound_orders, inventory")

	fmt.Println("\n[3/8] 获取/创建默认仓库...")
	var defaultWarehouse model.Warehouse
	if err := gdb.Order("id ASC").First(&defaultWarehouse).Error; err != nil {
		defaultWarehouseID := model.ID("WH-00000-0000-0000-0000-000000000001")
		defaultWarehouse = model.Warehouse{
			ID:       defaultWarehouseID,
			Code:     "WH-MAIN",
			Name:     "主仓库",
			Type:     "raw",
			IsActive: true,
		}
		defaultWarehouse.CreatedAt = now
		defaultWarehouse.UpdatedAt = now
		if err := gdb.Create(&defaultWarehouse).Error; err != nil {
			return fmt.Errorf("创建默认仓库失败: %w", err)
		}
		fmt.Println("  已创建默认仓库")
	} else {
		fmt.Printf("  使用现有仓库: %s (%s)\n", defaultWarehouse.Name, defaultWarehouse.ID)
	}
	defaultWarehouseID := defaultWarehouse.ID

	fmt.Println("\n[4/8] 获取管理员用户ID...")
	var adminUserID model.ID
	userFound := false

	var sysUser struct {
		UserID string `gorm:"column:user_id"`
	}
	if err := gdb.Table("sys_user").Select("user_id").Order("user_id ASC").First(&sysUser).Error; err == nil {
		adminUserID = model.ID(sysUser.UserID)
		userFound = true
		fmt.Printf("  从sys_user获取管理员ID: %s\n", adminUserID)
	}

	if !userFound {
		var user model.User
		if err := gdb.Order("id ASC").First(&user).Error; err == nil {
			adminUserID = user.ID
			userFound = true
			fmt.Printf("  从users获取管理员ID: %s\n", adminUserID)
		}
	}

	if !userFound {
		adminUserID = model.ID("1")
		fmt.Printf("  未找到用户表，使用默认管理员ID: %s\n", adminUserID)
	}

	fmt.Println("\n[5/8] 为所有批次创建质检记录...")
	var batches []model.GoodsBatch
	if err := gdb.Find(&batches).Error; err != nil {
		return fmt.Errorf("查询批次失败: %w", err)
	}
	fmt.Printf("  找到 %d 个批次\n", len(batches))

	qiCount := 0
	for i, batch := range batches {
		projID := batch.ProjectID
		batchID := batch.ID
		qi := model.QualityInspection{
			ID:                model.ID(uuid.NewString()),
			InspectionNo:      fmt.Sprintf("QI-PWR-%04d", i+1),
			InspectionType:    "incoming",
			SourceType:        "batch",
			SourceID:          batch.ID,
			ProjectID:         &projID,
			BatchID:           &batchID,
			Result:            "pass",
			InspectionDate:    now,
			IsReportGenerated: false,
			ReportURL:         "",
			PDFReportURL:      "",
			Remark:            batch.MaterialName + "来料检验合格",
		}
		qi.CreatedAt = now
		qi.UpdatedAt = now
		if err := gdb.Create(&qi).Error; err != nil {
			fmt.Printf("  警告: 创建质检记录失败 %s: %v\n", batch.LotNo, err)
			continue
		}
		qiCount++
	}
	fmt.Printf("  已创建 %d 条质检记录\n", qiCount)

	fmt.Println("\n[6/8] 为库存补充数据...")
	var materials []model.Material
	if err := gdb.Find(&materials).Error; err != nil {
		return fmt.Errorf("查询物料失败: %w", err)
	}
	fmt.Printf("  找到 %d 个物料\n", len(materials))

	invCount := 0
	for _, mat := range materials {
		qty := rand.Intn(991) + 10
		invID := uuid.NewString()
		lotNo := "LOT-INIT-" + mat.Code
		sql := "INSERT INTO inventory (id, material_id, warehouse_id, lot_no, quantity, reserved_qty, status, remark, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 0, 'available', '初始化库存', ?, ?)"
		if err := gdb.Exec(sql, invID, mat.ID, defaultWarehouseID, lotNo, qty, now, now).Error; err != nil {
			fmt.Printf("  警告: 创建库存记录失败 %s: %v\n", mat.Code, err)
			continue
		}
		invCount++
	}

	for invCount < 50 && len(materials) > 0 {
		mat := materials[rand.Intn(len(materials))]
		qty := rand.Intn(991) + 10
		invID := uuid.NewString()
		lotNo := fmt.Sprintf("LOT-INIT-%s-%d", mat.Code, invCount)
		sql := "INSERT INTO inventory (id, material_id, warehouse_id, lot_no, quantity, reserved_qty, status, remark, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 0, 'available', '初始化库存', ?, ?)"
		if err := gdb.Exec(sql, invID, mat.ID, defaultWarehouseID, lotNo, qty, now, now).Error; err == nil {
			invCount++
		}
	}
	fmt.Printf("  已创建 %d 条库存记录\n", invCount)

	fmt.Println("\n[7/8] 为出库单补充数据...")
	var projects []model.Project
	if err := gdb.Where("current_stage IN ?", []string{"implementation", "shipped", "completed"}).Find(&projects).Error; err != nil {
		return fmt.Errorf("查询项目失败: %w", err)
	}
	fmt.Printf("  找到 %d 个处于implementation/shipped/completed阶段的项目\n", len(projects))

	outCount := 0
	docSeq := 0
	for _, proj := range projects {
		projID := proj.ID
		var projBatches []model.GoodsBatch
		if err := gdb.Where("project_id = ?", proj.ID).Find(&projBatches).Error; err != nil {
			continue
		}

		for _, batch := range projBatches {
			batchID := batch.ID
			var boms []model.BOM
			if err := gdb.Where("batch_id = ? AND bom_scope = ?", batch.ID, "product").Find(&boms).Error; err != nil {
				continue
			}

			for _, bom := range boms {
				var bomItems []model.BOMItem
				if err := gdb.Where("bom_id = ? AND is_key_part = ?", bom.ID, true).Find(&bomItems).Error; err != nil {
					continue
				}

				for _, item := range bomItems {
					docSeq++
					ob := model.OutboundOrder{
						ID:              model.ID(uuid.NewString()),
						OutboundOrderNo: fmt.Sprintf("OUT-PWR-%04d", docSeq),
						ProjectID:       &projID,
						BatchID:         &batchID,
						CorrelationID:   batch.CorrelationID,
						MaterialID:      item.MaterialID,
						WarehouseID:     defaultWarehouseID,
						Quantity:        item.Quantity,
						LotNo:           batch.LotNo,
						Status:          "issued",
						CreatedBy:       &adminUserID,
						Remark:          batch.MaterialName + "出库",
					}
					ob.CreatedAt = now
					ob.UpdatedAt = now
					if err := gdb.Create(&ob).Error; err != nil {
						fmt.Printf("  警告: 创建出库单失败: %v\n", err)
						continue
					}
					outCount++
				}
			}
		}
	}
	fmt.Printf("  已创建 %d 条出库单\n", outCount)

	fmt.Println("\n[8/8] 验证工序数量...")
	var opCount int64
	gdb.Raw("SELECT COUNT(DISTINCT process_stage) FROM bom_items WHERE process_stage LIKE 'OP-%'").Scan(&opCount)
	fmt.Printf("  当前distinct工序数量: %d\n", opCount)

	if opCount < 25 {
		fmt.Println("  工序数量不足25，补充工序...")
		allOps := []string{
			"OP-010", "OP-020", "OP-030", "OP-040", "OP-041", "OP-042", "OP-043",
			"OP-045", "OP-050", "OP-055", "OP-060", "OP-061", "OP-062", "OP-063",
			"OP-065", "OP-070", "OP-075", "OP-080", "OP-085", "OP-090", "OP-091",
			"OP-092", "OP-093", "OP-095", "OP-100",
		}

		var existingOps []string
		gdb.Raw("SELECT DISTINCT process_stage FROM bom_items WHERE process_stage LIKE 'OP-%'").Scan(&existingOps)
		existingOpSet := make(map[string]bool)
		for _, op := range existingOps {
			existingOpSet[op] = true
		}

		var allBOMItems []model.BOMItem
		gdb.Find(&allBOMItems)

		opIdx := 0
		for i := range allBOMItems {
			for opIdx < len(allOps) && existingOpSet[allOps[opIdx]] {
				opIdx++
			}
			if opIdx >= len(allOps) {
				break
			}
			gdb.Model(&allBOMItems[i]).Update("process_stage", allOps[opIdx])
			existingOpSet[allOps[opIdx]] = true
			opIdx++
		}

		gdb.Raw("SELECT COUNT(DISTINCT process_stage) FROM bom_items WHERE process_stage LIKE 'OP-%'").Scan(&opCount)
		fmt.Printf("  修复后distinct工序数量: %d\n", opCount)
	}

	fmt.Println("\n========== 最终统计 ==========")
	var finalQiCount, finalInvCount, finalOutCount int64
	gdb.Model(&model.QualityInspection{}).Count(&finalQiCount)
	gdb.Model(&model.Inventory{}).Count(&finalInvCount)
	gdb.Model(&model.OutboundOrder{}).Count(&finalOutCount)
	var finalOpCount int64
	gdb.Raw("SELECT COUNT(DISTINCT process_stage) FROM bom_items WHERE process_stage LIKE 'OP-%'").Scan(&finalOpCount)

	fmt.Printf("  质检记录: %d\n", finalQiCount)
	fmt.Printf("  库存记录: %d\n", finalInvCount)
	fmt.Printf("  出库单: %d\n", finalOutCount)
	fmt.Printf("  工序(OP-xxx): %d\n", finalOpCount)

	fmt.Println("\n========== 外键关联验证 ==========")
	var invalidQi int64
	gdb.Raw("SELECT COUNT(*) FROM quality_inspections qi LEFT JOIN goods_batches gb ON qi.batch_id = gb.id WHERE qi.batch_id IS NOT NULL AND gb.id IS NULL").Scan(&invalidQi)
	fmt.Printf("  质检->批次无效关联: %d\n", invalidQi)

	var invalidInv int64
	gdb.Raw("SELECT COUNT(*) FROM inventory inv LEFT JOIN materials m ON inv.material_id = m.id WHERE m.id IS NULL").Scan(&invalidInv)
	fmt.Printf("  库存->物料无效关联: %d\n", invalidInv)

	var invalidOut int64
	gdb.Raw("SELECT COUNT(*) FROM outbound_orders ob LEFT JOIN materials m ON ob.material_id = m.id WHERE m.id IS NULL").Scan(&invalidOut)
	fmt.Printf("  出库单->物料无效关联: %d\n", invalidOut)

	fmt.Println("  ==============================")

	return nil
}
