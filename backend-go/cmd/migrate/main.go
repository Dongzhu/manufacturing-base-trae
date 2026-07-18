package main

import (
	"fmt"
	"os"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"github.com/manufacturing-base/backend-go/internal/service/report"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	fmt.Printf("目标数据库: %s\n\n", dsn.MustDBName(dsnStr))
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "数据库连接失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("=== 幂等补充种子（CI 主数据由 ci_e2e_seed.sql 加载）==")

	adminID := model.ID("00000000-0000-0000-0000-000000000001")

	ensureSupplier(db)
	ensureCustomer(db)
	ensureDraftPO(db, adminID)
	ensureFieldDoc(db, adminID)
	ensureReportTemplates(db, adminID)

	fmt.Println("\n=== 种子完成 ===")
}

func ensureSupplier(db *gorm.DB) {
	var n int64
	db.Model(&model.Supplier{}).Where("code = ?", "SUP-DEMO-001").Count(&n)
	if n > 0 {
		return
	}
	s := model.Supplier{
		ID:     model.ID("51000001-0000-0000-0000-000000000001"),
		Code:   "SUP-DEMO-001",
		Name:   "演示供应商有限公司",
		Status: "active",
	}
	if err := db.Create(&s).Error; err != nil {
		fmt.Fprintf(os.Stderr, "创建供应商失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ 演示供应商 SUP-DEMO-001")
}

func ensureCustomer(db *gorm.DB) {
	var n int64
	db.Model(&model.Customer{}).Where("code = ?", "CUS-DEMO-001").Count(&n)
	if n > 0 {
		return
	}
	c := model.Customer{
		ID:   model.ID("61000001-0000-0000-0000-000000000001"),
		Code: "CUS-DEMO-001",
		Name: "演示客户企业",
	}
	if err := db.Create(&c).Error; err != nil {
		fmt.Fprintf(os.Stderr, "创建客户失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ 演示客户 CUS-DEMO-001")
}

func ensureDraftPO(db *gorm.DB, adminID model.ID) {
	var n int64
	db.Raw("SELECT COUNT(*) FROM purchase_orders WHERE purchase_order_no = ?", "PO202601200003").Scan(&n)
	if n > 0 {
		return
	}
	supplierID := model.ID("f1000001-0000-0000-0000-000000000001")
	orderID := model.ID("p1000001-0000-0000-0000-000000000003")
	corr := model.ID("c1000001-0000-0000-0000-000000000012")
	projectID := "a0000001-0000-0000-0000-000000000001"
	batchID := "b0000001-0000-0000-0000-000000000003"
	err := db.Exec(`INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, correlation_id, project_id, batch_id, status, total_amount, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		orderID, "PO202601200003", supplierID, corr, projectID, batchID, "draft", 800, adminID).Error
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建采购单失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ 草稿采购单 PO202601200003")
}

func ensureFieldDoc(db *gorm.DB, adminID model.ID) {
	var n int64
	db.Raw("SELECT COUNT(*) FROM field_documents WHERE field_doc_no LIKE ?", "DR202601%").Scan(&n)
	if n > 0 {
		return
	}
	id := model.NewUUID()
	corr := model.NewUUID()
	err := db.Exec(`INSERT INTO field_documents (id, module_type, field_doc_no, correlation_id, status, remark, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, "delivery_receipt", "DR202601", corr, "draft", "E2E 签收演示", adminID).Error
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建现场文档失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ 现场文档 DR202601")
}

// ensureReportTemplates 注入系统默认报告模板(QR/PO/SH/AC 四大业务)到 custom_templates。
// 该函数幂等,通过 template_code 唯一索引去重,已存在则跳过,保证重复执行 migrate 不会重复插入。
func ensureReportTemplates(db *gorm.DB, adminID model.ID) {
	specs := report.DefaultDBTemplates()
	inserted := 0
	skipped := 0
	for _, s := range specs {
		var n int64
		db.Model(&model.CustomTemplate{}).Where("template_code = ?", s.Code).Count(&n)
		if n > 0 {
			skipped++
			continue
		}
		// ID 取 20 字符以内的确定性短码,便于联调排查;description 描述模板用途;
		// category=report, status=active 直接进入"已发布"可用状态。
		tpl := model.CustomTemplate{
			ID:              model.ID(templateSeedID(s.Code)),
			TemplateCode:    s.Code,
			TemplateName:    s.Name,
			Description:     builtinTemplateDescription(s.Code),
			EntityType:      s.EntityType,
			Category:        "report",
			Tags:            builtinTemplateTags(s.Code),
			TemplateType:    "html",
			Content:         s.Content,
			Version:         1,
			IsDefault:       true,
			Status:          "active",
			LastPublishedAt: nowPtr(),
			LastPublishedBy: &adminID,
			CreatedBy:       &adminID,
		}
		if err := db.Create(&tpl).Error; err != nil {
			fmt.Fprintf(os.Stderr, "创建报告模板 %s 失败: %v\n", s.Code, err)
			os.Exit(1)
		}
		inserted++
	}
	if inserted > 0 || skipped > 0 {
		fmt.Printf("✓ 报告模板 seed: 新增 %d 个,已存在跳过 %d 个\n", inserted, skipped)
	}
}

// templateSeedID 生成 20 字符以内的确定性 ID,形如 tQR-DEFAULT0000000(便于联调排查)
// custom_templates.id 是 varchar(20) 主键,本函数保证输出不超过 20 字符。
func templateSeedID(code string) string {
	const maxLen = 20
	const prefix = "t"
	out := prefix + code
	if len(out) > maxLen {
		return out[:maxLen]
	}
	for len(out) < maxLen {
		out += "0"
	}
	return out
}

func nowPtr() *time.Time {
	now := time.Now()
	return &now
}

func builtinTemplateDescription(code string) string {
	switch code {
	case "QR-DEFAULT":
		return "标准质量检验报告模板，支持测量数据表格、缺陷统计、合格/不合格状态徽章，适用于 IQC/IPQC/FQC/OQC 全部检验类型。"
	case "PO-DEFAULT":
		return "标准采购订单报告模板，包含订单基本信息、明细清单、合计金额，适用于采购下单后的存档与发送。"
	case "SH-DEFAULT":
		return "标准物流发货单报告模板，含承运商、运单号、客户信息及物流轨迹时间线，适用于发运环节客户告知。"
	case "AC-DEFAULT":
		return "标准现场验收报告模板，含验收项明细、合格/不合格统计、设备信息，适用于到货、安装、调试等阶段验收。"
	}
	return "系统内置报告模板"
}

func builtinTemplateTags(code string) string {
	switch code {
	case "QR-DEFAULT":
		return "质检,内置,标准,IQC,IPQC,FQC,OQC"
	case "PO-DEFAULT":
		return "采购,内置,标准,订单"
	case "SH-DEFAULT":
		return "物流,内置,标准,发货,轨迹"
	case "AC-DEFAULT":
		return "验收,内置,标准,设备,现场"
	}
	return "内置,标准"
}
