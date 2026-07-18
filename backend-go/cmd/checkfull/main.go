package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load("../../.env")
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:root@tcp(127.0.0.1:3306)/manufacturing_base?charset=utf8mb4&parseTime=True&loc=Local"
	}
	gdb := db.MustConnect(dsn)

	fmt.Println("========== 数据库全量数据检查 ==========")
	checkTableCount(gdb, &model.Organization{}, "organizations")
	checkTableCount(gdb, &model.User{}, "users")
	checkTableCount(gdb, &model.Role{}, "roles")
	checkTableCount(gdb, &model.Supplier{}, "suppliers")
	checkTableCount(gdb, &model.Material{}, "materials")
	checkTableCount(gdb, &model.Customer{}, "customers")
	checkTableCount(gdb, &model.Warehouse{}, "warehouses")
	checkTableCount(gdb, &model.Product{}, "products")
	checkTableCount(gdb, &model.Project{}, "projects")
	checkTableCount(gdb, &model.GoodsBatch{}, "goods_batches")
	checkTableCount(gdb, &model.BOM{}, "boms")
	checkTableCount(gdb, &model.BOMSubsystem{}, "bom_subsystems")
	checkTableCount(gdb, &model.BOMItem{}, "bom_items")
	checkTableCount(gdb, &model.BOMInheritance{}, "bom_inheritances")
	checkTableCount(gdb, &model.BOMRoute{}, "bom_routes")
	checkTableCount(gdb, &model.BOMRouteOperation{}, "bom_route_operations")
	checkTableCount(gdb, &model.BOMProcessRoute{}, "bom_process_routes")
	checkTableCount(gdb, &model.PurchaseOrder{}, "purchase_orders")
	checkTableCount(gdb, &model.ProductionOrder{}, "production_orders")
	checkTableCount(gdb, &model.Inventory{}, "inventory")

	fmt.Println("\n========== 物料列表 ==========")
	var mats []model.Material
	gdb.Order("code ASC").Find(&mats)
	for _, m := range mats {
		fmt.Printf("  %s | %s | %s | %.2f %s | type=%s make=%s cat=%s\n",
			m.Code, m.Name, m.Spec, m.UnitPrice, m.Unit, m.MaterialType, m.MakeOrBuy, m.Category)
	}

	fmt.Println("\n========== 项目列表 ==========")
	var projs []model.Project
	gdb.Order("code ASC").Find(&projs)
	for _, p := range projs {
		fmt.Printf("  %s | %s | status=%s stage=%s customer=%s\n", p.Code, p.Name, p.Status, p.CurrentStage, p.CustomerName)
	}

	fmt.Println("\n========== BOM列表 ==========")
	var boms []model.BOM
	gdb.Preload("Project").Preload("Batch").Preload("Product").Order("bom_no ASC").Find(&boms)
	for _, b := range boms {
		scope := b.BomScope
		name := ""
		if b.Project != nil {
			name = b.Project.Name
		}
		if b.Batch != nil {
			name = b.Batch.LotNo
		}
		if b.Product != nil {
			name = b.Product.Name
		}
		fmt.Printf("  %s | scope=%-8s type=%s | %s\n", b.BomNo, scope, b.BomType, name)
	}

	fmt.Println("\n========== BOMItem计数按BOM ==========")
	type itemCount struct {
		BOMID string
		Count int
	}
	var counts []itemCount
	gdb.Table("bom_items").Select("bom_id, count(*) as count").Group("bom_id").Scan(&counts)
	for _, c := range counts {
		shortID := c.BOMID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		fmt.Printf("  BOM %s: %d items\n", shortID, c.Count)
	}
}

func checkTableCount(gdb *gorm.DB, model interface{}, name string) {
	var count int64
	gdb.Model(model).Count(&count)
	fmt.Printf("  %-25s: %d 条\n", name, count)
}
