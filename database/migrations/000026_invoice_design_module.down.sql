-- 回滚发票模板和设计模块迁移
DROP INDEX IF EXISTS idx_invoice_compliance_checks_invoice;
DROP INDEX IF EXISTS idx_invoice_print_history_invoice;
DROP INDEX IF EXISTS idx_invoice_field_mappings_template;
DROP INDEX IF EXISTS idx_invoice_designs_invoice;
DROP INDEX IF EXISTS idx_invoice_designs_template;
DROP INDEX IF EXISTS idx_invoice_templates_country;
DROP INDEX IF EXISTS idx_invoice_templates_type;

DROP TABLE IF EXISTS invoice_compliance_checks;
DROP TABLE IF EXISTS invoice_print_history;
DROP TABLE IF EXISTS invoice_field_mappings;
DROP TABLE IF EXISTS invoice_designs;
DROP TABLE IF EXISTS invoice_templates;