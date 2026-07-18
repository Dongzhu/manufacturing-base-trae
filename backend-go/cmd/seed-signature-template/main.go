package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"gorm.io/gorm"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	ctx := context.Background()
	adminID := model.NewID("USER-ADMIN")
	now := time.Now()

	seedSeals(ctx, database, adminID, now)
	seedSignatures(ctx, database, adminID, now)
	seedSignaturePositions(ctx, database, now)
	seedInvoiceTemplatesAndDesigns(ctx, database, adminID, now)
	seedContractTemplates(ctx, database, adminID, now)
	seedTemplateSamples(ctx, database, adminID, now)

	log.Println("=== 种子数据创建完成 ===")
}

func seedSeals(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	log.Println("--- 创建电子印章 (seals) ---")
	var count int64
	db.WithContext(ctx).Model(&model.Seal{}).Count(&count)
	if count > 0 {
		log.Printf("  印章表已有 %d 条数据，跳过", count)
		return
	}

	seals := []model.Seal{
		{SealName: "公司公章", SealType: "company", MimeType: "image/png", FileSize: 2048, IsDefault: true, IsActive: true, Width: 120, Height: 120, PositionX: 450, PositionY: 680, Opacity: 1.0, CreatedBy: &adminID},
		{SealName: "合同专用章", SealType: "company", MimeType: "image/png", FileSize: 2048, IsDefault: false, IsActive: true, Width: 100, Height: 100, PositionX: 500, PositionY: 700, Opacity: 1.0, CreatedBy: &adminID},
		{SealName: "财务专用章", SealType: "department", MimeType: "image/png", FileSize: 1536, IsDefault: false, IsActive: true, Width: 100, Height: 100, PositionX: 480, PositionY: 720, Opacity: 1.0, CreatedBy: &adminID},
		{SealName: "法定代表人人名章", SealType: "personal", MimeType: "image/png", FileSize: 1024, IsDefault: false, IsActive: true, Width: 60, Height: 60, PositionX: 520, PositionY: 760, Opacity: 1.0, CreatedBy: &adminID},
		{SealName: "质检专用章", SealType: "department", MimeType: "image/png", FileSize: 1536, IsDefault: false, IsActive: true, Width: 90, Height: 90, PositionX: 460, PositionY: 690, Opacity: 0.9, CreatedBy: &adminID},
	}

	for i := range seals {
		seals[i].ID = model.NewID("SEAL")
		seals[i].ImageURL = fmt.Sprintf("/storage/seals/%s.png", seals[i].SealName)
		seals[i].CreatedAt = now
		seals[i].UpdatedAt = now
		if err := db.WithContext(ctx).Create(&seals[i]).Error; err != nil {
			log.Printf("  创建印章失败 %s: %v", seals[i].SealName, err)
		} else {
			log.Printf("  创建印章: %s (%s)", seals[i].SealName, seals[i].ID)
		}
	}
}

func seedSignatures(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	log.Println("--- 创建电子签名 (signatures) ---")
	var count int64
	db.WithContext(ctx).Model(&model.Signature{}).Count(&count)
	if count > 0 {
		log.Printf("  签名表已有 %d 条数据，跳过", count)
		return
	}

	signatures := []model.Signature{
		{SignatureName: "张总签批", SignerName: "张建国", SignerTitle: "总经理", SignerID: "EMP-001", MimeType: "image/png", FileSize: 512, IsDefault: true, IsActive: true, Width: 150, Height: 60, PositionX: 50, PositionY: 700, CreatedBy: &adminID},
		{SignatureName: "李经理签批", SignerName: "李明", SignerTitle: "项目经理", SignerID: "EMP-002", MimeType: "image/png", FileSize: 512, IsDefault: false, IsActive: true, Width: 150, Height: 60, PositionX: 50, PositionY: 700, CreatedBy: &adminID},
		{SignatureName: "王工签批", SignerName: "王磊", SignerTitle: "技术总监", SignerID: "EMP-003", MimeType: "image/png", FileSize: 512, IsDefault: false, IsActive: true, Width: 140, Height: 55, PositionX: 50, PositionY: 700, CreatedBy: &adminID},
		{SignatureName: "赵财务签批", SignerName: "赵敏", SignerTitle: "财务总监", SignerID: "EMP-004", MimeType: "image/png", FileSize: 512, IsDefault: false, IsActive: true, Width: 130, Height: 50, PositionX: 50, PositionY: 700, CreatedBy: &adminID},
		{SignatureName: "质检签名", SignerName: "陈强", SignerTitle: "质量主管", SignerID: "EMP-005", MimeType: "image/png", FileSize: 512, IsDefault: false, IsActive: true, Width: 120, Height: 50, PositionX: 50, PositionY: 700, CreatedBy: &adminID},
	}

	for i := range signatures {
		signatures[i].ID = model.NewID("SIGN")
		signatures[i].ImageURL = fmt.Sprintf("/storage/signatures/%s.png", signatures[i].SignerName)
		signatures[i].CreatedAt = now
		signatures[i].UpdatedAt = now
		if err := db.WithContext(ctx).Create(&signatures[i]).Error; err != nil {
			log.Printf("  创建签名失败 %s: %v", signatures[i].SignatureName, err)
		} else {
			log.Printf("  创建签名: %s (%s)", signatures[i].SignatureName, signatures[i].ID)
		}
	}
}

func seedSignaturePositions(ctx context.Context, db *gorm.DB, now time.Time) {
	log.Println("--- 创建签章位置配置 (signature_positions) ---")
	var count int64
	db.WithContext(ctx).Model(&model.SignaturePosition{}).Count(&count)
	if count > 0 {
		log.Printf("  签章位置表已有 %d 条数据，跳过", count)
		return
	}

	// 获取印章和签名ID
	var seals []model.Seal
	db.WithContext(ctx).Find(&seals)
	var sigs []model.Signature
	db.WithContext(ctx).Find(&sigs)

	positions := []model.SignaturePosition{
		{EntityType: "quality_report", DocumentType: "report", PositionX: 480, PositionY: 750, PageNumber: 1, Sequence: 0, IsEnabled: true},
		{EntityType: "quality_report", DocumentType: "report", PositionX: 520, PositionY: 750, PageNumber: 1, Sequence: 1, IsEnabled: true},
		{EntityType: "shipment", DocumentType: "report", PositionX: 450, PositionY: 720, PageNumber: 1, Sequence: 0, IsEnabled: true},
		{EntityType: "purchase_order", DocumentType: "report", PositionX: 500, PositionY: 700, PageNumber: 1, Sequence: 0, IsEnabled: true},
		{EntityType: "acceptance", DocumentType: "report", PositionX: 460, PositionY: 740, PageNumber: 1, Sequence: 0, IsEnabled: true},
		{EntityType: "contract", DocumentType: "report", PositionX: 500, PositionY: 720, PageNumber: 1, Sequence: 0, IsEnabled: true},
		{EntityType: "contract", DocumentType: "report", PositionX: 540, PositionY: 760, PageNumber: 1, Sequence: 1, IsEnabled: true},
		{EntityType: "delivery_receipt", DocumentType: "report", PositionX: 460, PositionY: 730, PageNumber: 1, Sequence: 0, IsEnabled: true},
	}

	if len(seals) >= 3 && len(sigs) >= 3 {
		positions[0].SealID = &seals[0].ID
		positions[0].SignatureID = &sigs[0].ID
		positions[1].SealID = &seals[4].ID
		positions[2].SealID = &seals[1].ID
		positions[2].SignatureID = &sigs[1].ID
		positions[3].SealID = &seals[2].ID
		positions[4].SealID = &seals[0].ID
		positions[4].SignatureID = &sigs[2].ID
		positions[5].SealID = &seals[1].ID
		positions[5].SignatureID = &sigs[0].ID
		positions[6].SealID = &seals[3].ID
		positions[7].SealID = &seals[0].ID
		positions[7].SignatureID = &sigs[1].ID
	}

	for i := range positions {
		positions[i].ID = model.NewID("SIGPOS")
		positions[i].CreatedAt = now
		positions[i].UpdatedAt = now
		if err := db.WithContext(ctx).Create(&positions[i]).Error; err != nil {
			log.Printf("  创建签章位置失败 %s-%s: %v", positions[i].EntityType, positions[i].DocumentType, err)
		} else {
			log.Printf("  创建签章位置: %s/%s (seq=%d)", positions[i].EntityType, positions[i].DocumentType, positions[i].Sequence)
		}
	}
}

func seedInvoiceTemplatesAndDesigns(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	log.Println("--- 创建发票模板和设计 (invoice_templates + invoice_designs) ---")
	var count int64
	db.WithContext(ctx).Model(&model.InvoiceTemplate{}).Count(&count)
	if count > 0 {
		log.Printf("  发票模板表已有 %d 条数据，跳过", count)
	} else {
		// 发票模板
		schema1, _ := json.Marshal(map[string]interface{}{
			"fields": []map[string]string{
				{"name": "invoice_no", "label": "发票号码", "type": "string"},
				{"name": "invoice_date", "label": "开票日期", "type": "date"},
				{"name": "seller_name", "label": "销售方名称", "type": "string"},
				{"name": "buyer_name", "label": "购买方名称", "type": "string"},
				{"name": "amount", "label": "金额", "type": "number"},
				{"name": "tax_rate", "label": "税率", "type": "number"},
				{"name": "tax_amount", "label": "税额", "type": "number"},
				{"name": "total_amount", "label": "价税合计", "type": "number"},
			},
		})
		schema2, _ := json.Marshal(map[string]interface{}{
			"fields": []map[string]string{
				{"name": "invoice_no", "label": "发票号码", "type": "string"},
				{"name": "invoice_date", "label": "开票日期", "type": "date"},
				{"name": "seller_name", "label": "销售方名称", "type": "string"},
				{"name": "buyer_name", "label": "购买方名称", "type": "string"},
				{"name": "amount", "label": "金额", "type": "number"},
				{"name": "tax_rate", "label": "税率", "type": "number"},
				{"name": "tax_amount", "label": "税额", "type": "number"},
				{"name": "total_amount", "label": "价税合计", "type": "number"},
				{"name": "deduction_type", "label": "抵扣类型", "type": "string"},
			},
		})
		layoutConfig, _ := json.Marshal(map[string]interface{}{
			"pageSize":    "A4",
			"orientation": "portrait",
			"margin":      map[string]int{"top": 20, "right": 15, "bottom": 20, "left": 15},
		})

		templates := []model.InvoiceTemplate{
			{TemplateCode: "CN-VAT-NORMAL", TemplateName: "增值税普通发票模板", TemplateType: "china_vat_normal", CountryCode: "CN", TemplateSchema: schema1, LayoutConfig: layoutConfig, IsActive: true, IsDefault: true, Version: 1, CreatedBy: &adminID},
			{TemplateCode: "CN-VAT-SPECIAL", TemplateName: "增值税专用发票模板", TemplateType: "china_vat_special", CountryCode: "CN", TemplateSchema: schema2, LayoutConfig: layoutConfig, IsActive: true, IsDefault: false, Version: 1, CreatedBy: &adminID},
			{TemplateCode: "FOREIGN-INV", TemplateName: "外币发票模板", TemplateType: "foreign", CountryCode: "US", TemplateSchema: schema1, LayoutConfig: layoutConfig, IsActive: true, IsDefault: false, Version: 1, CreatedBy: &adminID},
		}

		for i := range templates {
			templates[i].ID = model.NewID("INVTPL")
			templates[i].CreatedAt = now
			templates[i].UpdatedAt = now
			if err := db.WithContext(ctx).Create(&templates[i]).Error; err != nil {
				log.Printf("  创建发票模板失败 %s: %v", templates[i].TemplateName, err)
			} else {
				log.Printf("  创建发票模板: %s (%s)", templates[i].TemplateName, templates[i].ID)
			}
		}
	}

	// 发票设计
	var designCount int64
	db.WithContext(ctx).Model(&model.InvoiceDesign{}).Count(&designCount)
	if designCount > 0 {
		log.Printf("  发票设计表已有 %d 条数据，跳过", designCount)
		return
	}

	var templates []model.InvoiceTemplate
	db.WithContext(ctx).Find(&templates)
	if len(templates) == 0 {
		log.Println("  没有发票模板，跳过发票设计创建")
		return
	}

	designs := []struct {
		designNo string
		tplIdx   int
		status   string
	}{
		{"DSN-VAT-001", 0, "approved"},
		{"DSN-VAT-002", 0, "draft"},
		{"DSN-VAT-SPEC-001", 1, "approved"},
		{"DSN-VAT-SPEC-002", 1, "draft"},
		{"DSN-FOREIGN-001", 2, "draft"},
	}

	for _, d := range designs {
		if d.tplIdx >= len(templates) {
			continue
		}
		designData, _ := json.Marshal(map[string]interface{}{
			"title":      fmt.Sprintf("发票设计 - %s", templates[d.tplIdx].TemplateName),
			"fontFamily": "SimSun",
			"fontSize":   12,
			"color":      "#000000",
			"logo":       "/storage/logo.png",
		})
		design := model.InvoiceDesign{
			ID:           model.NewID("INVDSN"),
			DesignNo:     d.designNo,
			TemplateID:   templates[d.tplIdx].ID,
			DesignData:   designData,
			DesignStatus: d.status,
			Version:      1,
			CreatedBy:    &adminID,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := db.WithContext(ctx).Create(&design).Error; err != nil {
			log.Printf("  创建发票设计失败 %s: %v", d.designNo, err)
		} else {
			log.Printf("  创建发票设计: %s (status=%s)", d.designNo, d.status)
		}
	}
}

func seedContractTemplates(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	log.Println("--- 创建合同模板 (contract_templates) ---")
	var count int64
	db.WithContext(ctx).Model(&model.ContractTemplate{}).Count(&count)
	if count > 0 {
		log.Printf("  合同模板表已有 %d 条数据，跳过", count)
		return
	}

	templateVars, _ := json.Marshal([]map[string]interface{}{
		{"key": "party_a", "label": "甲方", "type": "string", "required": true},
		{"key": "party_b", "label": "乙方", "type": "string", "required": true},
		{"key": "contract_amount", "label": "合同金额", "type": "number", "required": true},
		{"key": "sign_date", "label": "签订日期", "type": "date", "required": true},
		{"key": "delivery_date", "label": "交付日期", "type": "date", "required": false},
		{"key": "payment_terms", "label": "付款条款", "type": "string", "required": false},
		{"key": "breach_terms", "label": "违约条款", "type": "string", "required": false},
	})

	clauseLibrary, _ := json.Marshal([]map[string]interface{}{
		{"id": "cl-001", "title": "质量保证条款", "content": "乙方保证产品符合国家质量标准..."},
		{"id": "cl-002", "title": "交付条款", "content": "乙方应在合同生效后30日内完成交付..."},
		{"id": "cl-003", "title": "保密条款", "content": "双方对合同内容及履行过程中知悉的商业秘密负有保密义务..."},
		{"id": "cl-004", "title": "争议解决条款", "content": "因本合同引起的争议，双方应友好协商解决..."},
	})

	templates := []model.ContractTemplate{
		{
			TemplateCode:    "CT-PURCHASE-001",
			TemplateName:    "采购合同标准模板",
			ContractType:    "purchase",
			TemplateContent: `<h1>采购合同</h1><p>甲方（采购方）：{{party_a}}</p><p>乙方（供应方）：{{party_b}}</p><p>合同金额：{{contract_amount}}</p><p>签订日期：{{sign_date}}</p><p>交付日期：{{delivery_date}}</p><h2>付款条款</h2><p>{{payment_terms}}</p><h2>违约条款</h2><p>{{breach_terms}}</p>`,
			TemplateVars:    templateVars,
			ClauseLibrary:   clauseLibrary,
			IsActive:        true,
			IsDefault:       true,
			Version:         1,
			Status:          "active",
			CreatedBy:       &adminID,
		},
		{
			TemplateCode:    "CT-SALES-001",
			TemplateName:    "销售合同标准模板",
			ContractType:    "sales",
			TemplateContent: `<h1>销售合同</h1><p>甲方（销售方）：{{party_a}}</p><p>乙方（购买方）：{{party_b}}</p><p>合同金额：{{contract_amount}}</p><p>签订日期：{{sign_date}}</p><p>交付日期：{{delivery_date}}</p><h2>付款条款</h2><p>{{payment_terms}}</p>`,
			TemplateVars:    templateVars,
			ClauseLibrary:   clauseLibrary,
			IsActive:        true,
			IsDefault:       false,
			Version:         1,
			Status:          "active",
			CreatedBy:       &adminID,
		},
		{
			TemplateCode:    "CT-SERVICE-001",
			TemplateName:    "服务合同标准模板",
			ContractType:    "service",
			TemplateContent: `<h1>服务合同</h1><p>甲方（委托方）：{{party_a}}</p><p>乙方（服务方）：{{party_b}}</p><p>合同金额：{{contract_amount}}</p><p>签订日期：{{sign_date}}</p><h2>服务条款</h2><p>{{payment_terms}}</p>`,
			TemplateVars:    templateVars,
			ClauseLibrary:   clauseLibrary,
			IsActive:        true,
			IsDefault:       false,
			Version:         1,
			Status:          "active",
			CreatedBy:       &adminID,
		},
		{
			TemplateCode:    "CT-INSTALL-001",
			TemplateName:    "安装合同模板（电力行业）",
			ContractType:    "installation",
			TemplateContent: `<h1>安装工程合同</h1><p>甲方（业主）：{{party_a}}</p><p>乙方（施工方）：{{party_b}}</p><p>合同金额：{{contract_amount}}</p><p>签订日期：{{sign_date}}</p><h2>工程范围</h2><p>{{payment_terms}}</p><h2>安全条款</h2><p>{{breach_terms}}</p>`,
			TemplateVars:    templateVars,
			ClauseLibrary:   clauseLibrary,
			IsActive:        true,
			IsDefault:       false,
			Version:         1,
			Status:          "active",
			CreatedBy:       &adminID,
		},
		{
			TemplateCode:    "CT-FRAMEWORK-001",
			TemplateName:    "框架协议模板",
			ContractType:    "framework",
			TemplateContent: `<h1>框架协议</h1><p>甲方：{{party_a}}</p><p>乙方：{{party_b}}</p><p>协议金额：{{contract_amount}}</p><p>签订日期：{{sign_date}}</p><h2>合作范围</h2><p>{{payment_terms}}</p><h2>违约责任</h2><p>{{breach_terms}}</p>`,
			TemplateVars:    templateVars,
			ClauseLibrary:   clauseLibrary,
			IsActive:        true,
			IsDefault:       false,
			Version:         1,
			Status:          "draft",
			CreatedBy:       &adminID,
		},
	}

	for i := range templates {
		templates[i].ID = model.NewID("CTTPL")
		templates[i].CreatedAt = now
		templates[i].UpdatedAt = now
		if err := db.WithContext(ctx).Create(&templates[i]).Error; err != nil {
			log.Printf("  创建合同模板失败 %s: %v", templates[i].TemplateName, err)
		} else {
			log.Printf("  创建合同模板: %s (%s, status=%s)", templates[i].TemplateName, templates[i].ID, templates[i].Status)
		}
	}
}

func seedTemplateSamples(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	log.Println("--- 扩充模板样例 (report_template_samples) ---")
	var count int64
	db.WithContext(ctx).Model(&model.ReportTemplateSample{}).Count(&count)
	if count >= 5 {
		log.Printf("  模板样例表已有 %d 条数据，跳过", count)
		return
	}

	// 获取现有模板ID作为关联
	var templates []model.CustomTemplate
	db.WithContext(ctx).Limit(1).Find(&templates)
	if len(templates) == 0 {
		log.Println("  没有模板可关联，跳过模板样例创建")
		return
	}
	templateID := string(templates[0].ID)
	adminIDStr := string(adminID)

	samples := []struct {
		code        string
		name        string
		description string
		content     string
		status      string
	}{
		{
			code: "QUALITY-POWER-001", name: "电力设备质检报告模板",
			status: "published",
			description: "适用于电力设备出厂质检报告的标准模板，包含外观检查、电气性能测试、绝缘测试等检测项目",
			content: `<h1>电力设备质检报告</h1><table><tr><th>检测项目</th><th>标准要求</th><th>检测结果</th><th>判定</th></tr><tr><td>外观检查</td><td>无损伤、无锈蚀</td><td>{{appearance}}</td><td>{{appearance_result}}</td></tr><tr><td>电气性能</td><td>符合GB/T标准</td><td>{{electrical}}</td><td>{{electrical_result}}</td></tr><tr><td>绝缘电阻</td><td>≥100MΩ</td><td>{{insulation}}</td><td>{{insulation_result}}</td></tr></table>`,
		},
		{
			code: "ACCEPTANCE-001", name: "项目验收报告模板",
			status: "published",
			description: "项目竣工验收标准报告模板，涵盖工程概况、验收内容、验收结论等板块",
			content: `<h1>项目竣工验收报告</h1><h2>工程概况</h2><p>项目名称：{{project_name}}</p><p>建设单位：{{company}}</p><h2>验收内容</h2><ul><li>设备安装检查</li><li>系统功能测试</li><li>文档资料审查</li></ul><h2>验收结论</h2><p>{{conclusion}}</p>`,
		},
		{
			code: "SHIPMENT-001", name: "发货单模板",
			status: "published",
			description: "标准发货单模板，包含发货信息、收货信息、货品明细等",
			content: `<h1>发货单</h1><table><tr><th>发货单号</th><td>{{shipment_no}}</td><th>发货日期</th><td>{{shipment_date}}</td></tr><tr><th>收货单位</th><td>{{receiver}}</td><th>发货单位</th><td>{{sender}}</td></tr></table><h2>货品明细</h2><table><tr><th>序号</th><th>品名</th><th>规格</th><th>数量</th><th>备注</th></tr>{{items}}</table>`,
		},
		{
			code: "SUPPLIER-EVAL-001", name: "供应商评估报告模板",
			status: "draft",
			description: "供应商综合评估报告模板，从质量、价格、交付、服务四个维度进行评估",
			content: `<h1>供应商评估报告</h1><p>供应商名称：{{supplier_name}}</p><table><tr><th>评估维度</th><th>权重</th><th>得分</th><th>加权得分</th></tr><tr><td>质量</td><td>30%</td><td>{{quality_score}}</td><td>{{quality_weighted}}</td></tr><tr><td>价格</td><td>25%</td><td>{{price_score}}</td><td>{{price_weighted}}</td></tr><tr><td>交付</td><td>25%</td><td>{{delivery_score}}</td><td>{{delivery_weighted}}</td></tr><tr><td>服务</td><td>20%</td><td>{{service_score}}</td><td>{{service_weighted}}</td></tr></table>`,
		},
		{
			code: "INSTALL-001", name: "设备安装调试记录模板",
			status: "published",
			description: "电力设备安装调试标准记录模板，记录安装过程、调试参数和验收结果",
			content: `<h1>设备安装调试记录</h1><p>设备名称：{{device_name}}</p><p>安装位置：{{location}}</p><p>安装日期：{{install_date}}</p><h2>调试参数</h2><table><tr><th>参数名称</th><th>标准值</th><th>实测值</th><th>偏差</th></tr>{{params}}</table><h2>安装验收</h2><p>{{acceptance}}</p>`,
		},
	}

	for _, s := range samples {
		// 检查是否已存在同名样例
		var existing model.ReportTemplateSample
		err := db.WithContext(ctx).Where("sample_name = ?", s.name).First(&existing).Error
		if err == nil {
			log.Printf("  模板样例 %s 已存在，跳过", s.name)
			continue
		}

		sample := model.ReportTemplateSample{
			ID:              string(model.NewUUID()),
			TemplateID:      templateID,
			SampleCode:      s.code,
			SampleName:      s.name,
			Description:     s.description,
			ContentOverride: s.content,
			Version:         1,
			Revision:        1,
			Status:          s.status,
			Source:          "custom",
			CreatedBy:       &adminIDStr,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := db.WithContext(ctx).Create(&sample).Error; err != nil {
			log.Printf("  创建模板样例失败 %s: %v", s.name, err)
		} else {
			log.Printf("  创建模板样例: %s (status=%s)", s.name, s.status)
		}
	}
}