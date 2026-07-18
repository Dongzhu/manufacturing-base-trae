package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const admin = "00000000-0000-0000-0000-000000000001"

type tpl struct {
	id, code, name, entityType, legacyType, category, tableName, pk, content string
	sort                                                                     int
}

func main() {
	dsnStr := dsn.Load()
	db, err := sql.Open("mysql", dsnStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	createReportWorkspaceTables(db)

	gdb, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := gdb.AutoMigrate(
		&model.EntityType{},
		&model.TemplateBinding{},
		&model.TemplateRequiredField{},
		&model.BusinessObjectReport{},
		&model.TemplateVersion{},
	); err != nil {
		log.Fatal(err)
	}

	ensureReportColumns(db)
	templates := templates()
	for _, t := range templates {
		upsertEntityType(db, t)
		upsertTemplate(db, t)
		upsertBinding(db, t)
		upsertRequiredFields(db, t)
		upsertSample(db, t)
		upsertTemplateFieldsAndBindings(db, t)
		upsertLegacyMappings(db, t)
	}
	upsertDataSources(db)
	upsertBusinessReports(db, templates)
	fmt.Printf("已补齐模板工作台持久化数据：实体类型 %d、默认模板 %d、绑定规则 %d、样例 %d，并为 PWR 项目业务对象写入报告历史。\n", len(templates), len(templates), len(templates), len(templates))
}

func createReportWorkspaceTables(db *sql.DB) {
	exec(db, `CREATE TABLE IF NOT EXISTS report_template_samples (
		id VARCHAR(36) PRIMARY KEY,
		template_id VARCHAR(36) NOT NULL,
		binding_id VARCHAR(36) NULL,
		sample_code VARCHAR(64) NOT NULL UNIQUE,
		sample_name VARCHAR(128) NOT NULL,
		description TEXT,
		content_override LONGTEXT,
		css_override LONGTEXT,
		style_override JSON,
		variable_override JSON,
		version INT NOT NULL DEFAULT 1,
		revision INT NOT NULL DEFAULT 1,
		status VARCHAR(20) NOT NULL DEFAULT 'draft',
		source VARCHAR(20) NOT NULL DEFAULT 'user',
		source_ref VARCHAR(128) NULL,
		created_by VARCHAR(36),
		updated_by VARCHAR(36),
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		deleted_at DATETIME(3) NULL,
		KEY idx_rts_template (template_id, deleted_at),
		KEY idx_rts_binding (binding_id, deleted_at),
		KEY idx_rts_status (status, deleted_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	exec(db, `CREATE TABLE IF NOT EXISTS report_template_fields (
		id VARCHAR(36) PRIMARY KEY,
		template_id VARCHAR(36) NULL,
		sample_id VARCHAR(36) NULL,
		field_key VARCHAR(64) NOT NULL,
		field_label VARCHAR(128) NOT NULL,
		field_type VARCHAR(20) NOT NULL DEFAULT 'string',
		default_value TEXT,
		is_required BOOLEAN NOT NULL DEFAULT FALSE,
		is_custom BOOLEAN NOT NULL DEFAULT FALSE,
		validation JSON,
		placeholder VARCHAR(255),
		help_text VARCHAR(500),
		group_name VARCHAR(64) DEFAULT '默认',
		sort_order INT NOT NULL DEFAULT 0,
		formula TEXT,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		deleted_at DATETIME(3) NULL,
		UNIQUE KEY uk_sample_key (sample_id, field_key, deleted_at),
		UNIQUE KEY uk_template_key (template_id, field_key, deleted_at),
		KEY idx_rtf_type (field_type)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	exec(db, `CREATE TABLE IF NOT EXISTS report_field_data_sources (
		id VARCHAR(36) PRIMARY KEY,
		source_code VARCHAR(64) NOT NULL UNIQUE,
		source_name VARCHAR(128) NOT NULL,
		description TEXT,
		source_type VARCHAR(20) NOT NULL,
		config JSON NOT NULL,
		cache_ttl_seconds INT NOT NULL DEFAULT 60,
		enabled BOOLEAN NOT NULL DEFAULT TRUE,
		created_by VARCHAR(36),
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		deleted_at DATETIME(3) NULL,
		KEY idx_rfds_type (source_type, enabled, deleted_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	exec(db, `CREATE TABLE IF NOT EXISTS report_field_bindings (
		id VARCHAR(36) PRIMARY KEY,
		field_id VARCHAR(36) NOT NULL,
		data_source_id VARCHAR(36) NOT NULL,
		binding_type VARCHAR(20) NOT NULL DEFAULT 'auto',
		source_path VARCHAR(128),
		target_path VARCHAR(128) NOT NULL DEFAULT '$',
		transform TEXT,
		trigger_field VARCHAR(64),
		parameters JSON,
		priority INT NOT NULL DEFAULT 100,
		overwrite BOOLEAN NOT NULL DEFAULT TRUE,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		deleted_at DATETIME(3) NULL,
		UNIQUE KEY uk_field_ds (field_id, data_source_id, deleted_at),
		KEY idx_rfb_field (field_id, deleted_at),
		KEY idx_rfb_ds (data_source_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	exec(db, `CREATE TABLE IF NOT EXISTS report_sample_revisions (
		id VARCHAR(36) PRIMARY KEY,
		sample_id VARCHAR(36) NOT NULL,
		revision INT NOT NULL,
		diff JSON NOT NULL,
		snapshot JSON NOT NULL,
		change_summary VARCHAR(500),
		change_type VARCHAR(20) NOT NULL DEFAULT 'edit',
		changed_by VARCHAR(36),
		changed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		KEY idx_rsr_sample (sample_id, revision DESC)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
}

func templates() []tpl {
	base := "<!doctype html><html><head><meta charset=\"utf-8\"><title>{{.Title}}</title></head><body><h1>{{.Title}}</h1><p>项目：{{.ProjectName}}</p><p>单号：{{.DocNo}}</p><p>状态：{{.Status}}</p><p>生成时间：{{.GeneratedAt}}</p></body></html>"
	return []tpl{
		{"tpl-pwr-iqc", "PWR-IQC-DEFAULT", "PWR 来料检验报告模板", "quality.iqc", "quality_report", "quality", "quality_inspections", "id", base, 100},
		{"tpl-pwr-ipqc", "PWR-IPQC-DEFAULT", "PWR 过程检验报告模板", "quality.ipqc", "quality_report", "quality", "quality_inspections", "id", base, 101},
		{"tpl-pwr-fqc", "PWR-FQC-DEFAULT", "PWR 成品检验报告模板", "quality.fqc", "quality_report", "quality", "quality_inspections", "id", base, 102},
		{"tpl-pwr-prd", "PWR-PRD-DEFAULT", "PWR 生产工单报告模板", "production.order", "production_order", "production", "production_orders", "id", base, 200},
		{"tpl-pwr-po", "PWR-PO-DEFAULT", "PWR 采购订单报告模板", "purchase.order", "purchase_order", "purchase", "purchase_orders", "id", base, 300},
		{"tpl-pwr-so", "PWR-SO-DEFAULT", "PWR 销售订单报告模板", "sales.order", "sales_order", "sales", "sales_orders", "id", base, 400},
		{"tpl-pwr-ship", "PWR-SHIP-DEFAULT", "PWR 发货单报告模板", "shipment", "logistics_shipment", "shipment", "shipments", "id", base, 500},
		{"tpl-pwr-batch", "PWR-BATCH-DEFAULT", "PWR 批次追溯报告模板", "goods.batch", "goods_batch", "production", "goods_batches", "id", base, 600},
		{"tpl-pwr-dr", "PWR-DR-DEFAULT", "PWR 现场签收单模板", "field.delivery", "delivery_receipt", "field", "field_documents", "id", base, 800},
		{"tpl-pwr-ins", "PWR-INS-DEFAULT", "PWR 安装记录模板", "field.installation", "installation", "field", "field_documents", "id", base, 801},
		{"tpl-pwr-acc", "PWR-ACC-DEFAULT", "PWR 验收报告模板", "field.acceptance", "acceptance_report", "field", "field_documents", "id", base, 802},
		{"tpl-pwr-ast", "PWR-AST-DEFAULT", "PWR 资产登记模板", "field.asset", "asset", "field", "field_documents", "id", base, 803},
		{"tpl-pwr-inv", "PWR-INV-DEFAULT", "PWR 销售发票模板", "invoice.vat_normal", "invoice_vat_normal", "invoice", "invoices", "id", base, 1000},
	}
}

func ensureReportColumns(db *sql.DB) {
	customCols := []struct{ name, ddl string }{
		{"description", "ALTER TABLE custom_templates ADD COLUMN description TEXT NULL"},
		{"category", "ALTER TABLE custom_templates ADD COLUMN category VARCHAR(50) NOT NULL DEFAULT 'custom'"},
		{"tags", "ALTER TABLE custom_templates ADD COLUMN tags VARCHAR(255) NULL"},
		{"status", "ALTER TABLE custom_templates ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'draft'"},
		{"last_published_at", "ALTER TABLE custom_templates ADD COLUMN last_published_at DATETIME(3) NULL"},
		{"last_published_by", "ALTER TABLE custom_templates ADD COLUMN last_published_by VARCHAR(36) NULL"},
		{"created_by", "ALTER TABLE custom_templates ADD COLUMN created_by VARCHAR(36) NULL"},
	}
	for _, c := range customCols {
		if !hasColumn(db, "custom_templates", c.name) {
			exec(db, c.ddl)
		}
	}
	tables := []string{"production_orders", "purchase_orders", "shipments", "goods_batches", "materials", "field_documents", "quality_inspections", "outbound_orders", "sales_orders", "invoices"}
	for _, table := range tables {
		if !hasColumn(db, table, "report_template_id") {
			exec(db, fmt.Sprintf("ALTER TABLE %s ADD COLUMN report_template_id VARCHAR(36) NULL", table))
		}
		if !hasColumn(db, table, "last_report_at") {
			exec(db, fmt.Sprintf("ALTER TABLE %s ADD COLUMN last_report_at DATETIME(3) NULL", table))
		}
	}
}

func upsertEntityType(db *sql.DB, t tpl) {
	exec(db, `INSERT INTO entity_types
		(id, entity_key, legacy_keys, label, category, table_ref, pk_column, has_report, has_template, has_process, sort_order, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, 1, 1, ?, 1, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE legacy_keys=VALUES(legacy_keys), label=VALUES(label), category=VALUES(category), table_ref=VALUES(table_ref), has_report=1, has_template=1, updated_at=NOW(3)`,
		"ent-"+safeID(t.id), t.entityType, `["`+t.legacyType+`"]`, t.name, t.category, t.tableName, t.pk, t.sort)
}

func upsertTemplate(db *sql.DB, t tpl) {
	exec(db, `INSERT INTO custom_templates
		(id, template_code, template_name, description, entity_type, category, tags, template_type, content, data_mapping, version, is_default, status, last_published_at, last_published_by, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'html', ?, ?, 1, 1, 'active', NOW(3), ?, ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE template_name=VALUES(template_name), entity_type=VALUES(entity_type), category=VALUES(category), content=VALUES(content), data_mapping=VALUES(data_mapping), is_default=1, status='active', updated_at=NOW(3)`,
		t.id, t.code, t.name, t.name+"，用于业务对象报告生成与单据预览。", t.entityType, t.category, "PWR,默认,报告,单据", t.content,
		`{"Title":"title","ProjectName":"project_name","DocNo":"doc_no","Status":"status","GeneratedAt":"generated_at"}`, admin, admin)
}

func upsertBinding(db *sql.DB, t tpl) {
	id := "bd-" + safeID(t.id)
	exec(db, `INSERT INTO template_bindings
		(id, entity_type, binding_scope, scope_value, template_id, template_source, priority, is_active, remark, created_by, created_at, updated_at)
		VALUES (?, ?, 'default', '', ?, 'custom', ?, 1, ?, ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE template_id=VALUES(template_id), priority=VALUES(priority), is_active=1, updated_at=NOW(3)`,
		id, t.entityType, t.id, 1000+t.sort, "PWR 默认模板绑定", admin)
}

func upsertRequiredFields(db *sql.DB, t tpl) {
	fields := [][]string{
		{"Title", "报告标题", "calculated.title"},
		{"ProjectName", "项目名称", "projects.name"},
		{"DocNo", "业务单号", t.tableName + "." + t.pk},
		{"Status", "状态", t.tableName + ".status"},
		{"GeneratedAt", "生成时间", "calculated.generated_at"},
	}
	for i, f := range fields {
		exec(db, `INSERT INTO template_required_fields
			(id, template_id, template_source, field_key, field_label, data_source, is_required, fallback_value, sort_order)
			VALUES (?, ?, 'custom', ?, ?, ?, 1, '', ?)
			ON DUPLICATE KEY UPDATE field_label=VALUES(field_label), data_source=VALUES(data_source), sort_order=VALUES(sort_order)`,
			fmt.Sprintf("rf-%s-%02d", safeID(t.id), i+1), t.id, f[0], f[1], f[2], i+1)
	}
}

func upsertSample(db *sql.DB, t tpl) {
	exec(db, `INSERT INTO report_template_samples
		(id, template_id, binding_id, sample_code, sample_name, description, version, revision, status, source, source_ref, created_by, updated_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 1, 1, 'active', 'preset', ?, ?, ?, NOW(3), NOW(3))
		ON DUPLICATE KEY UPDATE sample_name=VALUES(sample_name), status='active', updated_at=NOW(3)`,
		"smp-"+safeID(t.id), t.id, "bd-"+safeID(t.id), "SMP-"+t.code, t.name+"样例", "预置样例，已绑定数据源和字段。", t.code, admin, admin)
}

func upsertTemplateFieldsAndBindings(db *sql.DB, t tpl) {
	sampleID := "smp-" + safeID(t.id)
	fields := [][]string{
		{"Title", "报告标题", "string", "ds-const-report"},
		{"ProjectName", "项目名称", "string", "ds-pwr-projects"},
		{"DocNo", "业务单号", "string", "ds-" + safeID(t.entityType)},
		{"Status", "状态", "string", "ds-" + safeID(t.entityType)},
		{"GeneratedAt", "生成时间", "datetime", "ds-const-report"},
	}
	for i, f := range fields {
		fieldID := fmt.Sprintf("fld-%s-%02d", safeID(t.id), i+1)
		exec(db, `INSERT INTO report_template_fields
			(id, sample_id, field_key, field_label, field_type, default_value, is_required, is_custom, group_name, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, '', 1, 0, '基础字段', ?, NOW(3), NOW(3))
			ON DUPLICATE KEY UPDATE field_label=VALUES(field_label), field_type=VALUES(field_type), sort_order=VALUES(sort_order), updated_at=NOW(3)`,
			fieldID, sampleID, f[0], f[1], f[2], i+1)
		exec(db, `INSERT INTO report_field_bindings
			(id, field_id, data_source_id, binding_type, source_path, target_path, parameters, priority, overwrite, created_at, updated_at)
			VALUES (?, ?, ?, 'auto', ?, '$', ?, 100, 1, NOW(3), NOW(3))
			ON DUPLICATE KEY UPDATE data_source_id=VALUES(data_source_id), source_path=VALUES(source_path), parameters=VALUES(parameters), updated_at=NOW(3)`,
			fmt.Sprintf("fb-%s-%02d", safeID(t.id), i+1), fieldID, f[3], strings.ToLower(f[0]), `{"entity_type":"`+t.entityType+`"}`)
	}
}

func upsertLegacyMappings(db *sql.DB, t tpl) {
	maps := [][]string{{"id", "DocNo"}, {"status", "Status"}, {"created_at", "GeneratedAt"}}
	for i, m := range maps {
		exec(db, `INSERT INTO template_field_mappings
			(id, entity_type, source_field, target_field, transform_rule, is_required, sort_order, created_at)
			VALUES (?, ?, ?, ?, '', 1, ?, NOW(3))
			ON DUPLICATE KEY UPDATE target_field=VALUES(target_field), sort_order=VALUES(sort_order)`,
			fmt.Sprintf("map-%s-%02d", safeID(t.id), i+1), t.entityType, m[0], m[1], i+1)
	}
}

func upsertDataSources(db *sql.DB) {
	dataSources := [][]string{
		{"ds-const-report", "const.report", "报告公共变量", "constant", `{"values":{"title":"PWR业务报告","generated_at":"$DATETIME$"}}`},
		{"ds-pwr-projects", "db.pwr_projects", "PWR项目数据源", "db_table", `{"table":"projects","columns":["id","code","name","status","current_stage"],"where":"deleted_at IS NULL"}`},
	}
	for _, ds := range dataSources {
		exec(db, `INSERT INTO report_field_data_sources
			(id, source_code, source_name, description, source_type, config, cache_ttl_seconds, enabled, created_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, CAST(? AS JSON), 300, 1, ?, NOW(3), NOW(3))
			ON DUPLICATE KEY UPDATE source_name=VALUES(source_name), config=VALUES(config), enabled=1, updated_at=NOW(3)`,
			ds[0], ds[1], ds[2], ds[2], ds[3], ds[4], admin)
	}
	for _, t := range templates() {
		id := "ds-" + safeID(t.entityType)
		cfg := fmt.Sprintf(`{"table":"%s","columns":["id","status","created_at"],"where":"deleted_at IS NULL"}`, t.tableName)
		exec(db, `INSERT INTO report_field_data_sources
			(id, source_code, source_name, description, source_type, config, cache_ttl_seconds, enabled, created_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'db_table', CAST(? AS JSON), 300, 1, ?, NOW(3), NOW(3))
			ON DUPLICATE KEY UPDATE source_name=VALUES(source_name), config=VALUES(config), enabled=1, updated_at=NOW(3)`,
			id, "db."+strings.ReplaceAll(t.entityType, ".", "_"), t.name+"数据源", t.tableName+"业务表数据源", cfg, admin)
	}
}

func upsertBusinessReports(db *sql.DB, templates []tpl) {
	for _, t := range templates {
		rows, err := db.Query(fmt.Sprintf(`SELECT id FROM %s WHERE project_id IN (SELECT id FROM projects WHERE deleted_at IS NULL) ORDER BY id LIMIT 500`, t.tableName))
		if err != nil {
			continue
		}
		i := 1
		for rows.Next() {
			var entityID string
			_ = rows.Scan(&entityID)
			id := fmt.Sprintf("bor-%s-%04d", safeID(t.id), i)
			exec(db, `INSERT INTO business_object_reports
				(id, entity_type, entity_id, template_id, template_source, binding_id, binding_rule, format, report_url, pdf_report_url, file_size, generated_by, generated_at)
				VALUES (?, ?, ?, ?, 'custom', ?, 'default', 'html', ?, ?, 0, ?, NOW(3))
				ON DUPLICATE KEY UPDATE template_id=VALUES(template_id), binding_id=VALUES(binding_id), generated_at=NOW(3)`,
				id, t.entityType, entityID, t.id, "bd-"+safeID(t.id), "/reports/"+id+".html", "/reports/"+id+".pdf", admin)
			i++
		}
		rows.Close()
	}
}

func hasColumn(db *sql.DB, table, column string) bool {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME=? AND COLUMN_NAME=?`, table, column).Scan(&n)
	return err == nil && n > 0
}

func exec(db *sql.DB, query string, args ...any) {
	if _, err := db.Exec(query, args...); err != nil {
		log.Fatalf("SQL执行失败: %v\n%s", err, query)
	}
}

func safeID(s string) string {
	r := strings.NewReplacer(".", "-", "_", "-", ":", "-", "/", "-", " ", "-")
	s = r.Replace(strings.ToLower(s))
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}
