package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}

	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	fmt.Println("=== 开始数据库自动迁移 ===")
	
	models := []interface{}{
		&model.Organization{},
		&model.User{},
		&model.Role{},
		&model.Permission{},
		&model.Supplier{},
		&model.Material{},
		&model.Product{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderItem{},
		&model.ProductionOrder{},
		&model.WorkReport{},
		&model.Warehouse{},
		&model.Inventory{},
		&model.InventoryTransaction{},
		&model.TransferOrder{},
		&model.Customer{},
		&model.SalesOrder{},
		&model.SalesOrderItem{},
		&model.Shipment{},
		&model.ShipmentTrack{},
		&model.DeliveryReceipt{},
		&model.Invoice{},
		&model.InvoiceItem{},
		&model.Payment{},
		&model.GoodsSettlement{},
		&model.ProjectSettlement{},
		&model.Project{},
		&model.GoodsBatch{},
		&model.FieldDocument{},
		&model.OutboundOrder{},
		&model.TraceabilityEvent{},
		&model.SchemaMigration{},
		&model.BOM{},
		&model.BOMItem{},
		&model.QualityTemplate{},
		&model.QualityInspection{},
		&model.BatchLineageEvent{},
	}
	
	for _, m := range models {
		if err := database.AutoMigrate(m); err != nil {
			log.Printf("迁移 %T 警告: %v", m, err)
		}
	}
	fmt.Println("✓ 数据库表迁移完成")

	adminID := model.ID("00000000-0000-0000-0000-000000000001")

	var userCount int64
	database.Model(&model.User{}).Count(&userCount)
	if userCount == 0 {
		fmt.Println("=== 创建管理员用户 ===")
		adminRole := model.Role{
			ID:          model.ID("10000000-0000-0000-0000-000000000001"),
			Code:        "admin",
			Name:        "系统管理员",
			Description: "拥有所有权限",
		}
		database.Create(&adminRole)
		fmt.Println("✓ 创建admin角色")

		hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("密码哈希失败: %v", err)
		}
		adminUser := model.User{
			ID:           adminID,
			Username:     "admin",
			PasswordHash: string(hash),
			DisplayName:  "系统管理员",
			Email:        "T1T2c@PjXkDek.47v",
			IsActive:     true,
		}
		if err := database.Create(&adminUser).Error; err != nil {
			log.Fatalf("创建admin用户失败: %v", err)
		}
		fmt.Println("✓ 创建admin用户 (密码: admin123)")

		database.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", adminID, adminRole.ID)
		fmt.Println("✓ 用户角色关联完成")
	} else {
		fmt.Println("✓ 用户数据已存在，跳过用户初始化")
	}

	var suppCount int64
	database.Model(&model.Supplier{}).Count(&suppCount)
	if suppCount == 0 {
		fmt.Println("=== 创建演示供应商 ===")
		sup1Id := model.ID("51000001-0000-0000-0000-000000000001")
		suppliers := []model.Supplier{
			{ID: sup1Id, Code: "SUP-DEMO-001", Name: "演示供应商有限公司", ContactName: "张经理", ContactPhone: "138******01", Status: "active", CreatedBy: &adminID},
			{ID: model.NewID("SUP-002"), Code: "SUP-A002", Name: "电子元器件供应商", ContactName: "李总", ContactPhone: "138******02", Status: "active", CreatedBy: &adminID},
		}
		for _, s := range suppliers {
			database.Create(&s)
		}
		fmt.Printf("✓ 创建 %d 个供应商\n", len(suppliers))
	}

	var matCount int64
	database.Model(&model.Material{}).Count(&matCount)
	if matCount == 0 {
		fmt.Println("=== 创建演示物料 ===")
		materials := []model.Material{
			{ID: model.NewID("MAT-001"), Code: "MAT-001", Name: "不锈钢板材", Spec: "304, 2mm", Unit: "PCS", Category: "metal"},
			{ID: model.NewID("MAT-002"), Code: "MAT-002", Name: "铝合金型材", Spec: "6063-T5", Unit: "PCS", Category: "metal"},
			{ID: model.NewID("MAT-003"), Code: "MAT-003", Name: "电子线束", Spec: "AWG24", Unit: "PCS", Category: "electronics"},
		}
		for _, m := range materials {
			database.Create(&m)
		}
		fmt.Printf("✓ 创建 %d 个物料\n", len(materials))
	}

	var prodCount int64
	database.Model(&model.Product{}).Count(&prodCount)
	if prodCount == 0 {
		fmt.Println("=== 创建演示产品 ===")
		products := []model.Product{
			{ID: model.NewID("PROD-001"), Code: "PRD-001", Name: "精密齿轮组件", Spec: "模数2, 齿数36", Unit: "PCS", Category: "machinery"},
			{ID: model.NewID("PROD-002"), Code: "PRD-002", Name: "电子控制板", Spec: "v2.1", Unit: "PCS", Category: "electronics"},
		}
		for _, p := range products {
			database.Create(&p)
		}
		fmt.Printf("✓ 创建 %d 个产品\n", len(products))
	}

	var whCount int64
	database.Model(&model.Warehouse{}).Count(&whCount)
	if whCount == 0 {
		fmt.Println("=== 创建演示仓库 ===")
		warehouses := []model.Warehouse{
			{ID: model.NewID("WH-001"), Code: "WH-A001", Name: "主仓库", Type: "raw", IsActive: true},
			{ID: model.NewID("WH-002"), Code: "WH-A003", Name: "成品仓", Type: "finished", IsActive: true},
		}
		for _, w := range warehouses {
			database.Create(&w)
		}
		fmt.Printf("✓ 创建 %d 个仓库\n", len(warehouses))
	}

	var custCount int64
	database.Model(&model.Customer{}).Count(&custCount)
	if custCount == 0 {
		fmt.Println("=== 创建演示客户 ===")
		custId := model.ID("61000001-0000-0000-0000-000000000001")
		customers := []model.Customer{
			{ID: custId, Code: "CUS-DEMO-001", Name: "演示客户企业", ContactName: "刘总", ContactPhone: "139******01", Address: "北京市朝阳区"},
		}
		for _, c := range customers {
			database.Create(&c)
		}
		fmt.Printf("✓ 创建 %d 个客户\n", len(customers))
	}

	fmt.Println("\n=== 数据库初始化完成 ===")
	fmt.Println("登录信息: admin / admin123")
}
