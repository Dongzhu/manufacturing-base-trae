package main

import (
	"context"
	"log"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	database := db.MustConnect(cfg.DBDSN)
	ctx := context.Background()

	log.Println("========================================")
	log.Println("开始修复空单号数据...")
	log.Println("========================================")

	// 1. 修复现场单据（资产、交付、验收、安装）
	fixFieldDocuments(ctx, database)

	// 2. 修复销售订单
	fixSalesOrders(ctx, database)

	// 3. 修复生产工单
	fixProductionOrders(ctx, database)

	// 4. 修复采购订单
	fixPurchaseOrders(ctx, database)

	// 5. 修复出库单
	fixOutboundOrders(ctx, database)

	log.Println("========================================")
	log.Println("✓ 单号修复完成！")
	log.Println("========================================")
}

func fixFieldDocuments(ctx context.Context, db *gorm.DB) {
	var docs []model.FieldDocument
	db.WithContext(ctx).Where("field_doc_no = '' OR field_doc_no IS NULL").Find(&docs)

	if len(docs) == 0 {
		log.Println("✓ 现场单据：无需修复")
		return
	}

	log.Printf("发现 %d 条现场单据单号为空，开始修复...", len(docs))

	fixed := 0
	for _, doc := range docs {
		prefix := docno.FieldModulePrefix(doc.ModuleType)
		docNo, err := docno.Sequential(ctx, db, prefix, &model.FieldDocument{}, "field_doc_no")
		if err != nil {
			log.Printf("✗ 生成单号失败 (ID=%s): %v", doc.ID, err)
			continue
		}

		if err := db.WithContext(ctx).Model(&doc).Update("field_doc_no", docNo).Error; err != nil {
			log.Printf("✗ 更新单号失败 (ID=%s): %v", doc.ID, err)
			continue
		}
		log.Printf("  ✓ 修复现场单据 [%s]: %s → %s", doc.ModuleType, doc.ID, docNo)
		fixed++
	}
	log.Printf("✓ 现场单据修复完成: %d/%d", fixed, len(docs))
}

func fixSalesOrders(ctx context.Context, db *gorm.DB) {
	var orders []model.SalesOrder
	db.WithContext(ctx).Where("sales_order_no = '' OR sales_order_no IS NULL").Find(&orders)

	if len(orders) == 0 {
		log.Println("✓ 销售订单：无需修复")
		return
	}

	log.Printf("发现 %d 条销售订单单号为空，开始修复...", len(orders))

	fixed := 0
	for _, order := range orders {
		docNo, err := docno.Sequential(ctx, db, "SO", &model.SalesOrder{}, "sales_order_no")
		if err != nil {
			log.Printf("✗ 生成单号失败 (ID=%s): %v", order.ID, err)
			continue
		}

		if err := db.WithContext(ctx).Model(&order).Update("sales_order_no", docNo).Error; err != nil {
			log.Printf("✗ 更新单号失败 (ID=%s): %v", order.ID, err)
			continue
		}
		log.Printf("  ✓ 修复销售订单: %s → %s", order.ID, docNo)
		fixed++
	}
	log.Printf("✓ 销售订单修复完成: %d/%d", fixed, len(orders))
}

func fixProductionOrders(ctx context.Context, db *gorm.DB) {
	var orders []model.ProductionOrder
	db.WithContext(ctx).Where("production_order_no = '' OR production_order_no IS NULL").Find(&orders)

	if len(orders) == 0 {
		log.Println("✓ 生产工单：无需修复")
		return
	}

	log.Printf("发现 %d 条生产工单单号为空，开始修复...", len(orders))

	fixed := 0
	for _, order := range orders {
		docNo, err := docno.Sequential(ctx, db, "MO", &model.ProductionOrder{}, "production_order_no")
		if err != nil {
			log.Printf("✗ 生成单号失败 (ID=%s): %v", order.ID, err)
			continue
		}

		if err := db.WithContext(ctx).Model(&order).Update("production_order_no", docNo).Error; err != nil {
			log.Printf("✗ 更新单号失败 (ID=%s): %v", order.ID, err)
			continue
		}
		log.Printf("  ✓ 修复生产工单: %s → %s", order.ID, docNo)
		fixed++
	}
	log.Printf("✓ 生产工单修复完成: %d/%d", fixed, len(orders))
}

func fixPurchaseOrders(ctx context.Context, db *gorm.DB) {
	var orders []model.PurchaseOrder
	db.WithContext(ctx).Where("purchase_order_no = '' OR purchase_order_no IS NULL").Find(&orders)

	if len(orders) == 0 {
		log.Println("✓ 采购订单：无需修复")
		return
	}

	log.Printf("发现 %d 条采购订单单号为空，开始修复...", len(orders))

	fixed := 0
	for _, order := range orders {
		docNo, err := docno.Sequential(ctx, db, "PO", &model.PurchaseOrder{}, "purchase_order_no")
		if err != nil {
			log.Printf("✗ 生成单号失败 (ID=%s): %v", order.ID, err)
			continue
		}

		if err := db.WithContext(ctx).Model(&order).Update("purchase_order_no", docNo).Error; err != nil {
			log.Printf("✗ 更新单号失败 (ID=%s): %v", order.ID, err)
			continue
		}
		log.Printf("  ✓ 修复采购订单: %s → %s", order.ID, docNo)
		fixed++
	}
	log.Printf("✓ 采购订单修复完成: %d/%d", fixed, len(orders))
}

func fixOutboundOrders(ctx context.Context, db *gorm.DB) {
	var orders []model.OutboundOrder
	db.WithContext(ctx).Where("outbound_order_no = '' OR outbound_order_no IS NULL").Find(&orders)

	if len(orders) == 0 {
		log.Println("✓ 出库单：无需修复")
		return
	}

	log.Printf("发现 %d 条出库单单号为空，开始修复...", len(orders))

	fixed := 0
	for _, order := range orders {
		docNo, err := docno.Sequential(ctx, db, "OB", &model.OutboundOrder{}, "outbound_order_no")
		if err != nil {
			log.Printf("✗ 生成单号失败 (ID=%s): %v", order.ID, err)
			continue
		}

		if err := db.WithContext(ctx).Model(&order).Update("outbound_order_no", docNo).Error; err != nil {
			log.Printf("✗ 更新单号失败 (ID=%s): %v", order.ID, err)
			continue
		}
		log.Printf("  ✓ 修复出库单: %s → %s", order.ID, docNo)
		fixed++
	}
	log.Printf("✓ 出库单修复完成: %d/%d", fixed, len(orders))
}
