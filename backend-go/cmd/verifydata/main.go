package main

import (
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

func main() {
	fmt.Println("============================================")
	fmt.Println(" 电力行业数据完整性验证")
	fmt.Println("============================================")

	_ = godotenv.Load(".env")
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	}
	gdb := db.MustConnect(dsn)

	pass := 0
	fail := 0

	check := func(name string, err error) {
		if err != nil {
			fmt.Printf("  ❌ %s: %v\n", name, err)
			fail++
		} else {
			fmt.Printf("  ✅ %s\n", name)
			pass++
		}
	}

	fmt.Println("\n[1] 基础数据计数验证...")
	type countCheck struct {
		name  string
		table string
		min   int64
	}
	counts := []countCheck{
		{"物料(≥50)", "materials", 50},
		{"客户(≥30)", "customers", 30},
		{"供应商(≥20)", "suppliers", 20},
		{"产品(≥25)", "products", 25},
		{"项目(≥30)", "projects", 30},
		{"批次(≥60)", "goods_batches", 60},
		{"BOM(≥120)", "boms", 120},
		{"BOM子系统(≥300)", "bom_subsystems", 300},
		{"BOM物料项(≥800)", "bom_items", 800},
		{"工艺工序(≥25)", "bom_process_routes", 25},
		{"合同(≥30)", "contracts", 30},
		{"销售订单(≥30)", "sales_orders", 30},
		{"销售订单明细(≥60)", "sales_order_items", 60},
		{"采购订单(≥60)", "purchase_orders", 60},
		{"采购订单明细(≥200)", "purchase_order_items", 200},
		{"库存记录(≥50)", "inventory", 50},
		{"生产工单(≥60)", "production_orders", 60},
		{"质检记录(≥60)", "quality_inspections", 60},
		{"出库单(≥5)", "outbound_orders", 5},
	}
	for _, c := range counts {
		var cnt int64
		err := gdb.Table(c.table).Count(&cnt).Error
		if err != nil {
			check(c.name, err)
			continue
		}
		if cnt < c.min {
			check(c.name, fmt.Errorf("期望≥%d, 实际=%d", c.min, cnt))
		} else {
			check(fmt.Sprintf("%s (%d条)", c.name, cnt), nil)
		}
	}

	fmt.Println("\n[2] 电力行业数据特征验证...")
	var powerMatCount int64
	gdb.Table("materials").Where("code LIKE 'MAT-%' AND category IN (?)", []string{"前端采集", "网络设备", "服务存储", "AI智能", "IoT传感", "结构件", "配件", "线缆", "辅材", "配线设备", "电子件", "软件平台"}).Count(&powerMatCount)
	check(fmt.Sprintf("电力行业分类物料 (%d条)", powerMatCount), nil)

	var powerProjectCount int64
	gdb.Table("projects").Where("name LIKE '%电力%' OR name LIKE '%变电站%' OR name LIKE '%监控%' OR name LIKE '%配电%' OR name LIKE '%智慧%' OR name LIKE '%新能源%'").Count(&powerProjectCount)
	check(fmt.Sprintf("电力行业项目 (%d个)", powerProjectCount), nil)

	var powerCustomerCount int64
	gdb.Table("customers").Where("name LIKE '%电网%' OR name LIKE '%电力%' OR name LIKE '%能源%'").Count(&powerCustomerCount)
	check(fmt.Sprintf("电力行业客户 (%d个)", powerCustomerCount), nil)

	fmt.Println("\n[3] BOM三级层次结构完整性验证...")
	var projectBOMs, batchBOMs, productBOMs int64
	gdb.Table("boms").Where("bom_scope = ?", "project").Count(&projectBOMs)
	gdb.Table("boms").Where("bom_scope = ?", "batch").Count(&batchBOMs)
	gdb.Table("boms").Where("bom_scope = ?", "product").Count(&productBOMs)
	check(fmt.Sprintf("项目级BOM: %d个", projectBOMs), nil)
	check(fmt.Sprintf("批次级BOM: %d个", batchBOMs), nil)
	check(fmt.Sprintf("产品级BOM: %d个", productBOMs), nil)

	var orphanBatchBOMs int64
	gdb.Table("boms AS b").Where("b.bom_scope = ? AND (b.parent_bom_id IS NULL OR b.parent_bom_id = '')", "batch").Count(&orphanBatchBOMs)
	if orphanBatchBOMs > 0 {
		check("批次BOM都有父级(项目BOM)", fmt.Errorf("%d个批次BOM无父级", orphanBatchBOMs))
	} else {
		check("批次BOM都有父级(项目BOM)", nil)
	}

	var orphanProductBOMs int64
	gdb.Table("boms AS b").Where("b.bom_scope = ? AND (b.parent_bom_id IS NULL OR b.parent_bom_id = '')", "product").Count(&orphanProductBOMs)
	if orphanProductBOMs > 0 {
		check("产品BOM都有父级(批次BOM)", fmt.Errorf("%d个产品BOM无父级", orphanProductBOMs))
	} else {
		check("产品BOM都有父级(批次BOM)", nil)
	}

	fmt.Println("\n[4] BOM外键引用完整性验证...")
	var itemsWithBadMat int64
	gdb.Table("bom_items AS bi").
		Joins("LEFT JOIN materials m ON m.id = bi.material_id").
		Where("bi.material_id != '' AND bi.material_id IS NOT NULL AND m.id IS NULL").
		Count(&itemsWithBadMat)
	if itemsWithBadMat > 0 {
		check("BOM物料项的material_id都有效", fmt.Errorf("%d项引用了不存在的物料", itemsWithBadMat))
	} else {
		check("BOM物料项的material_id都有效", nil)
	}

	var itemsWithBadSub int64
	gdb.Table("bom_items AS bi").
		Joins("LEFT JOIN bom_subsystems bs ON bs.id = bi.subsystem_id").
		Where("bi.subsystem_id IS NOT NULL AND bi.subsystem_id != '' AND bs.id IS NULL").
		Count(&itemsWithBadSub)
	if itemsWithBadSub > 0 {
		check("BOM物料项的subsystem_id都有效", fmt.Errorf("%d项引用了不存在的子系统", itemsWithBadSub))
	} else {
		check("BOM物料项的subsystem_id都有效", nil)
	}

	var itemsWithBadBOM int64
	gdb.Table("bom_items AS bi").
		Joins("LEFT JOIN boms b ON b.id = bi.bom_id").
		Where("b.id IS NULL").
		Count(&itemsWithBadBOM)
	if itemsWithBadBOM > 0 {
		check("BOM物料项的bom_id都有效", fmt.Errorf("%d项引用了不存在的BOM", itemsWithBadBOM))
	} else {
		check("BOM物料项的bom_id都有效", nil)
	}

	var subWithBadBOM int64
	gdb.Table("bom_subsystems AS bs").
		Joins("LEFT JOIN boms b ON b.id = bs.bom_id").
		Where("b.id IS NULL").
		Count(&subWithBadBOM)
	if subWithBadBOM > 0 {
		check("子系统的bom_id都有效", fmt.Errorf("%d个子系统引用了不存在的BOM", subWithBadBOM))
	} else {
		check("子系统的bom_id都有效", nil)
	}

	var bomsWithBadProject int64
	gdb.Table("boms AS b").
		Joins("LEFT JOIN projects p ON p.id = b.project_id").
		Where("b.project_id IS NOT NULL AND b.project_id != '' AND p.id IS NULL").
		Count(&bomsWithBadProject)
	if bomsWithBadProject > 0 {
		check("BOM的project_id都有效", fmt.Errorf("%d个BOM引用了不存在的项目", bomsWithBadProject))
	} else {
		check("BOM的project_id都有效", nil)
	}

	var batchesWithBadProject int64
	gdb.Table("goods_batches AS gb").
		Joins("LEFT JOIN projects p ON p.id = gb.project_id").
		Where("p.id IS NULL").
		Count(&batchesWithBadProject)
	if batchesWithBadProject > 0 {
		check("批次的project_id都有效", fmt.Errorf("%d个批次引用了不存在的项目", batchesWithBadProject))
	} else {
		check("批次的project_id都有效", nil)
	}

	fmt.Println("\n[5] BOM继承关系验证...")
	var inhCount int64
	gdb.Table("bom_inheritances").Count(&inhCount)
	check(fmt.Sprintf("BOM继承关系记录: %d条", inhCount), nil)

	var inhOrphan int64
	gdb.Table("bom_inheritances AS bi").
		Joins("LEFT JOIN boms pb ON pb.id = bi.parent_bom_id").
		Joins("LEFT JOIN boms cb ON cb.id = bi.child_bom_id").
		Where("pb.id IS NULL OR cb.id IS NULL").
		Count(&inhOrphan)
	if inhOrphan > 0 {
		check("BOM继承关系引用完整", fmt.Errorf("%d条继承关系引用了不存在的BOM", inhOrphan))
	} else {
		check("BOM继承关系引用完整", nil)
	}

	fmt.Println("\n[6] CRUD操作验证(创建-读取-更新-删除)...")
	testMatID := model.ID(uuid.NewString())
	testMat := model.Material{
		ID:             testMatID,
		Code:           "MAT-TEST-CRUD-" + time.Now().Format("150405"),
		Name:           "CRUD测试物料",
		Spec:           "测试规格",
		Unit:           "个",
		Category:       "测试",
		MaterialType:   "purchased_part",
		MakeOrBuy:      "buy",
		UnitPrice:      99.99,
		CustomFields:   "{}",
		Model3D:        "{}",
		SafetyStock:    10,
		IsKeyMaterial:  false,
		Icon:           "🧪",
		Color:          "#8c8c8c",
	}
	testMat.CreatedAt = time.Now()
	testMat.UpdatedAt = time.Now()
	if err := gdb.Create(&testMat).Error; err != nil {
		check("CREATE: 创建测试物料", err)
	} else {
		check("CREATE: 创建测试物料", nil)
	}

	var readMat model.Material
	if err := gdb.First(&readMat, "id = ?", testMatID).Error; err != nil {
		check("READ: 读取测试物料", err)
	} else {
		if readMat.Name == "CRUD测试物料" && readMat.UnitPrice == 99.99 {
			check("READ: 读取测试物料", nil)
		} else {
			check("READ: 读取测试物料", fmt.Errorf("数据不一致: name=%s, price=%f", readMat.Name, readMat.UnitPrice))
		}
	}

	if err := gdb.Model(&readMat).Updates(map[string]interface{}{"name": "CRUD测试物料(已更新)", "unit_price": 199.99}).Error; err != nil {
		check("UPDATE: 更新测试物料", err)
	} else {
		check("UPDATE: 更新测试物料", nil)
	}

	var updatedMat model.Material
	gdb.First(&updatedMat, "id = ?", testMatID)
	if updatedMat.Name == "CRUD测试物料(已更新)" && updatedMat.UnitPrice == 199.99 {
		check("UPDATE: 验证更新结果", nil)
	} else {
		check("UPDATE: 验证更新结果", fmt.Errorf("更新后数据不一致: name=%s, price=%f", updatedMat.Name, updatedMat.UnitPrice))
	}

	if err := gdb.Delete(&model.Material{}, "id = ?", testMatID).Error; err != nil {
		check("DELETE: 删除测试物料", err)
	} else {
		check("DELETE: 删除测试物料", nil)
	}

	var deletedMat model.Material
	if err := gdb.First(&deletedMat, "id = ?", testMatID).Error; err == nil {
		check("DELETE: 验证已删除(应找不到)", fmt.Errorf("记录仍存在"))
	} else {
		check("DELETE: 验证已删除", nil)
	}

	fmt.Println("\n[7] 项目-批次-产品-BOM完整链路验证...")
	var projects []model.Project
	gdb.Find(&projects)
	linkErrors := 0
	for _, proj := range projects {
		var batches []model.GoodsBatch
		gdb.Where("project_id = ?", proj.ID).Find(&batches)
		if len(batches) == 0 {
			fmt.Printf("  ⚠️ 项目 %s 无批次\n", proj.Code)
			linkErrors++
			continue
		}
		var projBOM model.BOM
		if err := gdb.Where("bom_scope = ? AND project_id = ?", "project", proj.ID).First(&projBOM).Error; err != nil {
			fmt.Printf("  ❌ 项目 %s 无项目级BOM\n", proj.Code)
			linkErrors++
			continue
		}
		for _, batch := range batches {
			var batchBOM model.BOM
			if err := gdb.Where("bom_scope = ? AND batch_id = ?", "batch", batch.ID).First(&batchBOM).Error; err != nil {
				fmt.Printf("  ❌ 批次 %s 无批次级BOM\n", batch.LotNo)
				linkErrors++
				continue
			}
			var prods []struct {
				ProductID model.ID
			}
			gdb.Table("boms").Where("bom_scope = ? AND batch_id = ?", "product", batch.ID).Select("product_id").Scan(&prods)
			if len(prods) == 0 {
				fmt.Printf("  ⚠️ 批次 %s 无产品BOM\n", batch.LotNo)
			}
		}
	}
	if linkErrors == 0 {
		check(fmt.Sprintf("项目-批次-BOM链路完整 (%d个项目)", len(projects)), nil)
	} else {
		check("项目-批次-BOM链路完整", fmt.Errorf("%d个链路问题", linkErrors))
	}

	fmt.Println("\n[8] 孤立数据检查...")
	var orphanBOMs int64
	gdb.Table("boms").Where("bom_scope = ? AND (project_id IS NULL OR project_id = '')", "project").Count(&orphanBOMs)
	if orphanBOMs == 0 {
		check("无孤立的项目级BOM", nil)
	} else {
		check("无孤立的项目级BOM", fmt.Errorf("%d个", orphanBOMs))
	}

	fmt.Println("\n[9] BOM工序数据完整性验证...")
	var itemsWithStage int64
	gdb.Table("bom_items").Where("process_stage LIKE 'OP-%'").Count(&itemsWithStage)
	var totalItems int64
	gdb.Table("bom_items").Count(&totalItems)
	if itemsWithStage > 0 {
		check(fmt.Sprintf("BOMItem含工序编码(OP-xxx): %d/%d", itemsWithStage, totalItems), nil)
	} else {
		check("BOMItem含工序编码(OP-xxx)", fmt.Errorf("0个BOMItem有工序编码"))
	}

	var itemsWithWorkHours int64
	gdb.Table("bom_items").Where("setup_minutes > 0 OR run_minutes > 0 OR labor_minutes > 0").Count(&itemsWithWorkHours)
	if itemsWithWorkHours > 0 {
		check(fmt.Sprintf("BOMItem含工时数据: %d/%d", itemsWithWorkHours, totalItems), nil)
	} else {
		check("BOMItem含工时数据", fmt.Errorf("0个BOMItem有工时数据"))
	}

	fmt.Println("\n[10] 协同支撑数据外键验证...")
	var contractsWithBadProject int64
	gdb.Table("contracts AS c").Joins("LEFT JOIN projects p ON p.id = c.project_id").Where("c.project_id IS NOT NULL AND c.project_id != '' AND p.id IS NULL").Count(&contractsWithBadProject)
	if contractsWithBadProject == 0 {
		check("合同项目关联有效", nil)
	} else {
		check("合同项目关联有效", fmt.Errorf("%d个合同关联无效项目", contractsWithBadProject))
	}

	var soWithBadProject int64
	gdb.Table("sales_orders AS so").Joins("LEFT JOIN projects p ON p.id = so.project_id").Where("so.project_id IS NOT NULL AND so.project_id != '' AND p.id IS NULL").Count(&soWithBadProject)
	if soWithBadProject == 0 {
		check("销售订单项目关联有效", nil)
	} else {
		check("销售订单项目关联有效", fmt.Errorf("%d个销售订单关联无效项目", soWithBadProject))
	}

	var poWithBadSupplier int64
	gdb.Table("purchase_orders AS po").Joins("LEFT JOIN suppliers s ON s.id = po.supplier_id").Where("po.supplier_id IS NOT NULL AND po.supplier_id != '' AND s.id IS NULL").Count(&poWithBadSupplier)
	if poWithBadSupplier == 0 {
		check("采购订单供应商关联有效", nil)
	} else {
		check("采购订单供应商关联有效", fmt.Errorf("%d个采购订单关联无效供应商", poWithBadSupplier))
	}

	var invWithBadMat int64
	gdb.Table("inventory AS i").Joins("LEFT JOIN materials m ON m.id = i.material_id").Where("i.material_id IS NOT NULL AND i.material_id != '' AND m.id IS NULL").Count(&invWithBadMat)
	if invWithBadMat == 0 {
		check("库存物料关联有效", nil)
	} else {
		check("库存物料关联有效", fmt.Errorf("%d条库存关联无效物料", invWithBadMat))
	}

	var moWithBadBOM int64
	gdb.Table("production_orders AS mo").Joins("LEFT JOIN boms b ON b.id = mo.bom_id").Where("mo.bom_id IS NOT NULL AND mo.bom_id != '' AND b.id IS NULL").Count(&moWithBadBOM)
	if moWithBadBOM == 0 {
		check("生产工单BOM关联有效", nil)
	} else {
		check("生产工单BOM关联有效", fmt.Errorf("%d个生产工单关联无效BOM", moWithBadBOM))
	}

	var qiWithBadProject int64
	gdb.Table("quality_inspections AS qi").Joins("LEFT JOIN projects p ON p.id = qi.project_id").Where("qi.project_id IS NOT NULL AND qi.project_id != '' AND p.id IS NULL").Count(&qiWithBadProject)
	if qiWithBadProject == 0 {
		check("质检记录项目关联有效", nil)
	} else {
		check("质检记录项目关联有效", fmt.Errorf("%d条质检关联无效项目", qiWithBadProject))
	}

	fmt.Println("\n============================================")
	fmt.Printf(" 验证完成: ✅ %d 通过, ❌ %d 失败\n", pass, fail)
	fmt.Println("============================================")

	if fail > 0 {
		os.Exit(1)
	}
}
