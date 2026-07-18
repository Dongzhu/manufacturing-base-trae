// PWR 测试数据验证：项目/批次 CRUD 与九步工序链路
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"github.com/manufacturing-base/backend-go/internal/testdata/pwrids"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	dbName := dsn.MustDBName(dsnStr)
	fmt.Printf("=== PWR 数据验证（库: %s）===\n\n", dbName)

	if dbName != "manufacturing-new" {
		fmt.Printf("⚠ 警告: 当前库名为 %q，期望 manufacturing-new\n\n", dbName)
	}

	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "数据库连接失败: %v\n", err)
		os.Exit(1)
	}
	ctx := context.Background()
	fail := 0

	check := func(name string, ok bool, detail string) {
		if ok {
			fmt.Printf("✓ %s", name)
			if detail != "" {
				fmt.Printf(" — %s", detail)
			}
			fmt.Println()
		} else {
			fail++
			fmt.Printf("✗ %s", name)
			if detail != "" {
				fmt.Printf(" — %s", detail)
			}
			fmt.Println()
		}
	}

	var projCount int64
	db.WithContext(ctx).Model(&model.Project{}).Where("code LIKE ?", "PWR-2026-%").Count(&projCount)
	check("PWR 项目数量", projCount >= 10, fmt.Sprintf("%d 个", projCount))

	var batchCount int64
	db.WithContext(ctx).Model(&model.GoodsBatch{}).Where("lot_no LIKE ?", "LOT-PWR-%").Count(&batchCount)
	check("PWR 批次数量", batchCount >= 12, fmt.Sprintf("%d 个", batchCount))

	p101 := pwrids.Proj(101)
	var p model.Project
	err = db.WithContext(ctx).First(&p, "id = ?", p101).Error
	check("短 ID 项目 PRJ2606190065", err == nil && p.Code == "PWR-2026-101", p.Name)

	b101 := pwrids.Bat(101)
	var b model.GoodsBatch
	err = db.WithContext(ctx).First(&b, "id = ?", b101).Error
	check("短 ID 批次 BAT2606190065", err == nil, b.LotNo)

	var splitCount int64
	db.WithContext(ctx).Model(&model.GoodsBatch{}).Where("parent_batch_id = ?", b101).Count(&splitCount)
	check("批次拆分子批次", splitCount == 2, fmt.Sprintf("%d 个子批次", splitCount))

	mergeID := pwrids.BatMerge()
	var merge model.GoodsBatch
	err = db.WithContext(ctx).First(&merge, "id = ?", mergeID).Error
	check("合并批次 BAT260619e001", err == nil, merge.LotNo)

	stages := []string{"procurement", "production", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"}
	stageHits := map[string]int64{}
	for _, st := range stages {
		var c int64
		db.WithContext(ctx).Model(&model.GoodsBatch{}).Where("lot_no LIKE ? AND current_stage = ?", "LOT-PWR-%", st).Count(&c)
		stageHits[st] = c
	}
	covered := 0
	for _, st := range stages {
		if stageHits[st] > 0 {
			covered++
		}
	}
	check("九步工序覆盖", covered >= 7, fmt.Sprintf("%d/9 工序有批次", covered))

	var poCount, prdCount, qiCount, outCount, shipCount int64
	db.WithContext(ctx).Table("purchase_orders").Where("purchase_order_no LIKE ?", "PO-PWR-%").Count(&poCount)
	db.WithContext(ctx).Table("production_orders").Where("production_order_no LIKE ?", "PRD-PWR-%").Count(&prdCount)
	db.WithContext(ctx).Table("quality_inspections").Where("inspection_no LIKE ?", "QI-PWR-%").Count(&qiCount)
	db.WithContext(ctx).Table("outbound_orders").Where("outbound_order_no LIKE ?", "OUT-PWR-%").Count(&outCount)
	db.WithContext(ctx).Table("shipments").Where("shipment_no LIKE ?", "SHIP-PWR-%").Count(&shipCount)
	check("全链路-采购单", poCount >= 6, fmt.Sprintf("%d", poCount))
	check("全链路-生产单", prdCount >= 5, fmt.Sprintf("%d", prdCount))
	check("全链路-质检单", qiCount >= 10, fmt.Sprintf("%d", qiCount))
	check("全链路-出库单", outCount >= 5, fmt.Sprintf("%d", outCount))
	check("全链路-发货单", shipCount >= 4, fmt.Sprintf("%d", shipCount))

	var fdCount int64
	db.WithContext(ctx).Table("field_documents").Where("field_doc_no LIKE ?", "%-PWR-%").Count(&fdCount)
	check("全链路-现场单据", fdCount >= 10, fmt.Sprintf("%d", fdCount))

	var relCount int64
	db.WithContext(ctx).Model(&model.ProjectRelation{}).Count(&relCount)
	check("项目关系", relCount >= 2, fmt.Sprintf("%d", relCount))

	fmt.Println()
	if fail > 0 {
		fmt.Printf("验证未通过: %d 项失败\n", fail)
		os.Exit(1)
	}
	fmt.Println("✅ PWR 短 ID 数据验证全部通过")
}
