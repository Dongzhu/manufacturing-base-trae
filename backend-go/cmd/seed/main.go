package main

import (
	"context"
	"log"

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

	log.Println("=== Starting seed data initialization ===")

	createSuppliers(ctx, database)
	createMaterials(ctx, database)
	createProducts(ctx, database)
	createCustomers(ctx, database)
	createQualityTemplates(ctx, database)
	createWarehouses(ctx, database)
	createFieldDocuments(ctx, database)

	log.Println("=== Seed data initialization completed ===")
}

func createSuppliers(ctx context.Context, database *gorm.DB) {
	suppliers := []model.Supplier{
		{ID: model.NewID("SUP-001"), Code: "SUP-A001", Name: "精密金属材料有限公司", ContactName: "张经理", ContactPhone: "13800138001", Status: "active"},
		{ID: model.NewID("SUP-002"), Code: "SUP-A002", Name: "电子元器件供应商", ContactName: "李总", ContactPhone: "13800138002", Status: "active"},
		{ID: model.NewID("SUP-003"), Code: "SUP-A003", Name: "塑料原料贸易公司", ContactName: "王经理", ContactPhone: "13800138003", Status: "active"},
		{ID: model.NewID("SUP-004"), Code: "SUP-A004", Name: "复合材料科技有限公司", ContactName: "赵工", ContactPhone: "13800138004", Status: "active"},
		{ID: model.NewID("SUP-005"), Code: "SUP-A005", Name: "医疗器械配件厂", ContactName: "陈经理", ContactPhone: "13800138005", Status: "active"},
	}

	for _, sup := range suppliers {
		var existing model.Supplier
		if err := database.WithContext(ctx).Where("code = ?", sup.Code).First(&existing).Error; err == nil {
			log.Printf("Supplier %s already exists, skipping", sup.Code)
			continue
		}
		if err := database.WithContext(ctx).Create(&sup).Error; err != nil {
			log.Printf("Failed to create supplier %s: %v", sup.Code, err)
		} else {
			log.Printf("Created supplier: %s", sup.Name)
		}
	}
}

func createMaterials(ctx context.Context, database *gorm.DB) {
	materials := []model.Material{
		{ID: model.NewID("MAT-001"), Code: "MAT-001", Name: "不锈钢板材", Spec: "304, 2mm", Unit: "PCS", Category: "metal"},
		{ID: model.NewID("MAT-002"), Code: "MAT-002", Name: "铝合金型材", Spec: "6063-T5", Unit: "PCS", Category: "metal"},
		{ID: model.NewID("MAT-003"), Code: "MAT-003", Name: "铜合金棒料", Spec: "H62, φ20mm", Unit: "PCS", Category: "metal"},
		{ID: model.NewID("MAT-004"), Code: "MAT-004", Name: "ABS塑料粒子", Spec: "PA-750", Unit: "KG", Category: "plastic"},
		{ID: model.NewID("MAT-005"), Code: "MAT-005", Name: "PC塑料粒子", Spec: "2805", Unit: "KG", Category: "plastic"},
		{ID: model.NewID("MAT-006"), Code: "MAT-006", Name: "硅胶原料", Spec: "HT-8828", Unit: "KG", Category: "rubber"},
		{ID: model.NewID("MAT-007"), Code: "MAT-007", Name: "电子线束", Spec: "AWG24", Unit: "PCS", Category: "electronics"},
		{ID: model.NewID("MAT-008"), Code: "MAT-008", Name: "PCB电路板", Spec: "FR-4", Unit: "PCS", Category: "electronics"},
		{ID: model.NewID("MAT-009"), Code: "MAT-009", Name: "传感器芯片", Spec: "STM32F103", Unit: "PCS", Category: "electronics"},
		{ID: model.NewID("MAT-010"), Code: "MAT-010", Name: "碳纤维复合材料", Spec: "T300", Unit: "KG", Category: "composite"},
	}

	for _, mat := range materials {
		var existing model.Material
		if err := database.WithContext(ctx).Where("code = ?", mat.Code).First(&existing).Error; err == nil {
			log.Printf("Material %s already exists, skipping", mat.Code)
			continue
		}
		if err := database.WithContext(ctx).Create(&mat).Error; err != nil {
			log.Printf("Failed to create material %s: %v", mat.Code, err)
		} else {
			log.Printf("Created material: %s", mat.Name)
		}
	}
}

func createProducts(ctx context.Context, database *gorm.DB) {
	products := []model.Product{
		{ID: model.NewID("PROD-001"), Code: "PRD-001", Name: "精密齿轮组件", Spec: "模数2, 齿数36", Unit: "PCS", Category: "machinery"},
		{ID: model.NewID("PROD-002"), Code: "PRD-002", Name: "电子控制板", Spec: "v2.1", Unit: "PCS", Category: "electronics"},
		{ID: model.NewID("PROD-003"), Code: "PRD-003", Name: "塑料外壳组件", Spec: "ABS注塑", Unit: "PCS", Category: "plastic"},
		{ID: model.NewID("PROD-004"), Code: "PRD-004", Name: "钣金外壳", Spec: "1.5mm冷轧板", Unit: "PCS", Category: "metal"},
		{ID: model.NewID("PROD-005"), Code: "PRD-005", Name: "碳纤维支架", Spec: "3K编织", Unit: "PCS", Category: "composite"},
		{ID: model.NewID("PROD-006"), Code: "PRD-006", Name: "汽车零部件", Spec: "铝合金压铸", Unit: "PCS", Category: "auto"},
		{ID: model.NewID("PROD-007"), Code: "PRD-007", Name: "医疗器械配件", Spec: "316不锈钢", Unit: "PCS", Category: "medical"},
		{ID: model.NewID("PROD-008"), Code: "PRD-008", Name: "航空航天零件", Spec: "Ti-6Al-4V", Unit: "PCS", Category: "aerospace"},
		{ID: model.NewID("PROD-009"), Code: "PRD-009", Name: "LED散热器", Spec: "铝合金挤压", Unit: "PCS", Category: "lighting"},
		{ID: model.NewID("PROD-010"), Code: "PRD-010", Name: "智能传感器模块", Spec: "集成式", Unit: "PCS", Category: "sensor"},
	}

	for _, prod := range products {
		var existing model.Product
		if err := database.WithContext(ctx).Where("code = ?", prod.Code).First(&existing).Error; err == nil {
			log.Printf("Product %s already exists, skipping", prod.Code)
			continue
		}
		if err := database.WithContext(ctx).Create(&prod).Error; err != nil {
			log.Printf("Failed to create product %s: %v", prod.Code, err)
		} else {
			log.Printf("Created product: %s", prod.Name)
		}
	}
}

func createCustomers(ctx context.Context, database *gorm.DB) {
	customers := []model.Customer{
		{ID: model.NewID("CUST-001"), Code: "CUS-A001", Name: "Customer A", ContactName: "刘总", ContactPhone: "13900139001", Address: "北京市朝阳区"},
		{ID: model.NewID("CUST-002"), Code: "CUS-A002", Name: "Customer B", ContactName: "孙经理", ContactPhone: "13900139002", Address: "上海市浦东新区"},
		{ID: model.NewID("CUST-003"), Code: "CUS-A003", Name: "Customer C", ContactName: "马工", ContactPhone: "13900139003", Address: "广州市天河区"},
		{ID: model.NewID("CUST-004"), Code: "CUS-A004", Name: "Customer D", ContactName: "周总", ContactPhone: "13900139004", Address: "深圳市南山区"},
		{ID: model.NewID("CUST-005"), Code: "CUS-A005", Name: "Customer E", ContactName: "吴经理", ContactPhone: "13900139005", Address: "杭州市西湖区"},
		{ID: model.NewID("CUST-006"), Code: "CUS-A006", Name: "Customer F", ContactName: "郑总", ContactPhone: "13900139006", Address: "南京市鼓楼区"},
		{ID: model.NewID("CUST-007"), Code: "CUS-A007", Name: "Customer G", ContactName: "冯工", ContactPhone: "13900139007", Address: "成都市高新区"},
		{ID: model.NewID("CUST-008"), Code: "CUS-A008", Name: "Customer H", ContactName: "陈经理", ContactPhone: "13900139008", Address: "武汉市洪山区"},
		{ID: model.NewID("CUST-009"), Code: "CUS-A009", Name: "Customer I", ContactName: "杨总", ContactPhone: "13900139009", Address: "西安市雁塔区"},
	}

	for _, cust := range customers {
		var existing model.Customer
		if err := database.WithContext(ctx).Where("code = ?", cust.Code).First(&existing).Error; err == nil {
			log.Printf("Customer %s already exists, skipping", cust.Code)
			continue
		}
		if err := database.WithContext(ctx).Create(&cust).Error; err != nil {
			log.Printf("Failed to create customer %s: %v", cust.Code, err)
		} else {
			log.Printf("Created customer: %s", cust.Name)
		}
	}
}

func createQualityTemplates(ctx context.Context, database *gorm.DB) {
	templates := []model.QualityTemplate{
		{ID: model.NewID("QT-001"), TemplateCode: "QT-IPQC-001", TemplateName: "IPQC巡检模板", Description: "生产过程巡检标准", TemplateType: "ipqc"},
		{ID: model.NewID("QT-002"), TemplateCode: "QT-FINAL-001", TemplateName: "成品终检模板", Description: "成品最终检验标准", TemplateType: "final"},
		{ID: model.NewID("QT-003"), TemplateCode: "QT-IQC-001", TemplateName: "来料检验模板", Description: "原材料来料检验标准", TemplateType: "material"},
		{ID: model.NewID("QT-004"), TemplateCode: "QT-SPC-001", TemplateName: "SPC控制图模板", Description: "统计过程控制模板", TemplateType: "spc"},
		{ID: model.NewID("QT-005"), TemplateCode: "QT-FAI-001", TemplateName: "首件检验模板", Description: "新产品首件检验标准", TemplateType: "fai"},
	}

	for _, tmpl := range templates {
		var existing model.QualityTemplate
		if err := database.WithContext(ctx).Where("template_code = ?", tmpl.TemplateCode).First(&existing).Error; err == nil {
			log.Printf("Quality template %s already exists, skipping", tmpl.TemplateCode)
			continue
		}
		if err := database.WithContext(ctx).Create(&tmpl).Error; err != nil {
			log.Printf("Failed to create quality template %s: %v", tmpl.TemplateCode, err)
		} else {
			log.Printf("Created quality template: %s", tmpl.TemplateName)
		}
	}
}

func createWarehouses(ctx context.Context, database *gorm.DB) {
	warehouses := []model.Warehouse{
		{ID: model.NewID("WH-001"), Code: "WH-A001", Name: "主仓库", Type: "raw"},
		{ID: model.NewID("WH-002"), Code: "WH-A002", Name: "原材料仓", Type: "raw"},
		{ID: model.NewID("WH-003"), Code: "WH-A003", Name: "成品仓", Type: "finished"},
		{ID: model.NewID("WH-004"), Code: "WH-A004", Name: "危险品仓", Type: "hazardous"},
	}

	for _, wh := range warehouses {
		var existing model.Warehouse
		if err := database.WithContext(ctx).Where("code = ?", wh.Code).First(&existing).Error; err == nil {
			log.Printf("Warehouse %s already exists, skipping", wh.Code)
			continue
		}
		if err := database.WithContext(ctx).Create(&wh).Error; err != nil {
			log.Printf("Failed to create warehouse %s: %v", wh.Code, err)
		} else {
			log.Printf("Created warehouse: %s", wh.Name)
		}
	}
}

func createFieldDocuments(ctx context.Context, database *gorm.DB) {
	docs := []model.FieldDocument{
		{ID: model.NewID("ASSET-001"), ModuleType: "asset", FieldDocNo: "ASSET-2026-001", CorrelationID: model.NewID("CORR-001"), Status: "confirmed", Remark: "生产设备A - CNC加工中心"},
		{ID: model.NewID("ASSET-002"), ModuleType: "asset", FieldDocNo: "ASSET-2026-002", CorrelationID: model.NewID("CORR-002"), Status: "draft", Remark: "测试设备B - 三坐标测量仪"},
		{ID: model.NewID("ASSET-003"), ModuleType: "asset", FieldDocNo: "ASSET-2026-003", CorrelationID: model.NewID("CORR-003"), Status: "pending", Remark: "运输设备C - 叉车"},
		{ID: model.NewID("ASSET-004"), ModuleType: "asset", FieldDocNo: "ASSET-2026-004", CorrelationID: model.NewID("CORR-004"), Status: "completed", Remark: "办公设备D - 服务器"},
		{ID: model.NewID("ASSET-005"), ModuleType: "asset", FieldDocNo: "ASSET-2026-005", CorrelationID: model.NewID("CORR-005"), Status: "in_progress", Remark: "检测设备E - 光谱分析仪"},
		{ID: model.NewID("ASSET-006"), ModuleType: "asset", FieldDocNo: "ASSET-2026-006", CorrelationID: model.NewID("CORR-006"), Status: "active", Remark: "生产线设备F - 自动化组装线"},
	}

	for _, doc := range docs {
		var existing model.FieldDocument
		if err := database.WithContext(ctx).Where("field_doc_no = ?", doc.FieldDocNo).First(&existing).Error; err == nil {
			log.Printf("Field document %s already exists, skipping", doc.FieldDocNo)
			continue
		}
		if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
			log.Printf("Failed to create field document %s: %v", doc.FieldDocNo, err)
		} else {
			log.Printf("Created field document: %s", doc.FieldDocNo)
		}
	}
}