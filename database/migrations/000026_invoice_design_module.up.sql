-- 发票模板和设计模块迁移
-- 支持国家税务局统一电子发票格式和外国发票模板

-- 发票模板表
CREATE TABLE invoice_templates (
    id VARCHAR(20) PRIMARY KEY,
    template_code VARCHAR(50) UNIQUE NOT NULL,
    template_name VARCHAR(100) NOT NULL,
    template_type VARCHAR(20) NOT NULL, -- 'china_vat_normal', 'china_vat_special', 'foreign'
    country_code VARCHAR(10), -- 国家代码，用于外国发票
    template_schema JSON NOT NULL, -- 模板字段定义
    layout_config JSON, -- 布局配置
    is_active BOOLEAN DEFAULT TRUE,
    is_default BOOLEAN DEFAULT FALSE,
    version INT DEFAULT 1,
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    remark TEXT
);

-- 发票设计表（存储发票的具体设计内容）
CREATE TABLE invoice_designs (
    id VARCHAR(20) PRIMARY KEY,
    design_no VARCHAR(50) UNIQUE NOT NULL,
    template_id VARCHAR(20) NOT NULL REFERENCES invoice_templates(id),
    invoice_id VARCHAR(20) REFERENCES invoices(id),
    design_data JSON NOT NULL, -- 设计数据（字段值、样式等）
    design_status VARCHAR(20) DEFAULT 'draft', -- 'draft', 'approved', 'archived'
    version INT DEFAULT 1,
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    approved_by VARCHAR(36),
    approved_at TIMESTAMP
);

-- 发票字段映射表（用于数据导入导出）
CREATE TABLE invoice_field_mappings (
    id VARCHAR(36) PRIMARY KEY,
    template_id VARCHAR(20) NOT NULL REFERENCES invoice_templates(id),
    source_field VARCHAR(100) NOT NULL,
    target_field VARCHAR(100) NOT NULL,
    transform_rule VARCHAR(50),
    is_required BOOLEAN DEFAULT FALSE,
    validation_rule VARCHAR(200),
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 发票打印历史表
CREATE TABLE invoice_print_history (
    id VARCHAR(36) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL REFERENCES invoices(id),
    design_id VARCHAR(20) REFERENCES invoice_designs(id),
    print_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    print_by VARCHAR(36),
    print_count INT DEFAULT 1,
    print_format VARCHAR(20), -- 'pdf', 'paper'
    file_path VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 发票合规检查记录表
CREATE TABLE invoice_compliance_checks (
    id VARCHAR(36) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL REFERENCES invoices(id),
    check_type VARCHAR(30) NOT NULL, -- 'vat_format', 'tax_rate', 'required_fields'
    check_result VARCHAR(20) NOT NULL, -- 'pass', 'fail', 'warning'
    check_details JSON,
    checked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    checked_by VARCHAR(36)
);

-- 创建索引
CREATE INDEX idx_invoice_templates_type ON invoice_templates(template_type);
CREATE INDEX idx_invoice_templates_country ON invoice_templates(country_code);
CREATE INDEX idx_invoice_designs_template ON invoice_designs(template_id);
CREATE INDEX idx_invoice_designs_invoice ON invoice_designs(invoice_id);
CREATE INDEX idx_invoice_field_mappings_template ON invoice_field_mappings(template_id);
CREATE INDEX idx_invoice_print_history_invoice ON invoice_print_history(invoice_id);
CREATE INDEX idx_invoice_compliance_checks_invoice ON invoice_compliance_checks(invoice_id);