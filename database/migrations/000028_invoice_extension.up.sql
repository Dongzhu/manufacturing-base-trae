-- 发票模块扩展：依据数电票规范补充字段 + 明细行/红字/验真/附件表
-- 规范依据：国家税务总局数电票规范、国务院令第728号《发票管理办法》

-- 1. 扩展 invoices 表字段
ALTER TABLE invoices
    ADD COLUMN IF NOT EXISTS invoice_code VARCHAR(20) COMMENT '数电票不再使用发票代码，保留兼容老式电票',
    ADD COLUMN IF NOT EXISTS invoice_kind VARCHAR(20) NOT NULL DEFAULT 'digital_normal' COMMENT 'digital_normal|digital_special|paper_special|foreign_commercial|foreign_proforma|customs_vat',
    ADD COLUMN IF NOT EXISTS invoice_direction VARCHAR(10) NOT NULL DEFAULT 'sales' COMMENT 'sales(销项)|purchase(进项)',
    ADD COLUMN IF NOT EXISTS source_platform VARCHAR(50) COMMENT '开票平台',
    ADD COLUMN IF NOT EXISTS period VARCHAR(7) COMMENT '所属税费期间 YYYY-MM',
    ADD COLUMN IF NOT EXISTS exchange_rate DECIMAL(18,8) COMMENT '折算汇率',
    ADD COLUMN IF NOT EXISTS amount_excl_tax DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '不含税金额',
    ADD COLUMN IF NOT EXISTS buyer_name VARCHAR(200) COMMENT '购买方名称',
    ADD COLUMN IF NOT EXISTS buyer_tax_no VARCHAR(30) COMMENT '购买方统一社会信用代码',
    ADD COLUMN IF NOT EXISTS buyer_address_phone VARCHAR(200) COMMENT '购买方地址、电话',
    ADD COLUMN IF NOT EXISTS buyer_bank_account VARCHAR(200) COMMENT '购买方开户行、账号',
    ADD COLUMN IF NOT EXISTS seller_name VARCHAR(200) COMMENT '销售方名称',
    ADD COLUMN IF NOT EXISTS seller_tax_no VARCHAR(30) COMMENT '销售方统一社会信用代码',
    ADD COLUMN IF NOT EXISTS seller_address_phone VARCHAR(200) COMMENT '销售方地址、电话',
    ADD COLUMN IF NOT EXISTS seller_bank_account VARCHAR(200) COMMENT '销售方开户行、账号',
    ADD COLUMN IF NOT EXISTS payee VARCHAR(50) COMMENT '收款人',
    ADD COLUMN IF NOT EXISTS reviewer VARCHAR(50) COMMENT '复核人',
    ADD COLUMN IF NOT EXISTS drawer VARCHAR(50) COMMENT '开票人',
    ADD COLUMN IF NOT EXISTS source_type VARCHAR(30) COMMENT '触发源：sales_order/purchase_order/shipment/manual',
    ADD COLUMN IF NOT EXISTS source_id VARCHAR(20) COMMENT '触发源单据ID',
    ADD COLUMN IF NOT EXISTS red_letter_no VARCHAR(30) COMMENT '红字发票信息表编号',
    ADD COLUMN IF NOT EXISTS original_invoice_id VARCHAR(20) COMMENT '原蓝字发票ID（红冲时关联）',
    ADD COLUMN IF NOT EXISTS is_red TINYINT NOT NULL DEFAULT 0 COMMENT '是否红字发票 0/1',
    ADD COLUMN IF NOT EXISTS verify_status VARCHAR(20) COMMENT 'unverified|verified|inconsistent',
    ADD COLUMN IF NOT EXISTS verify_at DATETIME COMMENT '最近一次验真时间';

-- 2. 发票明细行表
CREATE TABLE IF NOT EXISTS invoice_items (
    id VARCHAR(20) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL,
    line_no INT NOT NULL COMMENT '行号',
    goods_name VARCHAR(200) NOT NULL COMMENT '货物或应税劳务名称',
    spec_model VARCHAR(100) COMMENT '规格型号',
    unit VARCHAR(20) COMMENT '单位',
    quantity DECIMAL(15,4) NOT NULL COMMENT '数量',
    unit_price DECIMAL(15,6) NOT NULL COMMENT '单价',
    amount DECIMAL(15,2) NOT NULL COMMENT '不含税金额',
    tax_rate DECIMAL(5,4) NOT NULL COMMENT '税率（如0.1300）',
    tax_amount DECIMAL(15,2) NOT NULL COMMENT '税额',
    tax_classification_code VARCHAR(20) COMMENT '税收分类编码',
    discount_flag TINYINT DEFAULT 0 COMMENT '是否折扣行 0/1',
    discount_amount DECIMAL(15,2) COMMENT '折扣额（负数行）',
    zero_tax_flag VARCHAR(20) COMMENT 'zero_rate|exempt|no_tax',
    material_id VARCHAR(20) COMMENT '关联物料档案',
    product_id VARCHAR(20) COMMENT '关联产品档案',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_invoice_items_invoice (invoice_id)
);

-- 3. 红字发票信息表
CREATE TABLE IF NOT EXISTS invoice_red_letters (
    id VARCHAR(20) PRIMARY KEY,
    info_no VARCHAR(30) NOT NULL COMMENT '红字发票信息表编号',
    original_invoice_id VARCHAR(20) NOT NULL COMMENT '原蓝字发票ID',
    reason VARCHAR(30) NOT NULL COMMENT 'sales_return|invoice_error|discount_adjustment|service_termination',
    apply_type VARCHAR(10) NOT NULL COMMENT 'buyer_apply|seller_apply',
    apply_organization VARCHAR(20) COMMENT '申请方',
    total_amount DECIMAL(15,2) NOT NULL COMMENT '红字金额',
    tax_amount DECIMAL(15,2) NOT NULL COMMENT '红字税额',
    status VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT 'draft|submitted|confirmed|red_issued',
    submitted_at DATETIME COMMENT '提交时间',
    red_invoice_id VARCHAR(20) COMMENT '生成的红字发票ID',
    created_by VARCHAR(36),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE INDEX idx_invoice_red_letters_no (info_no),
    INDEX idx_invoice_red_letters_original (original_invoice_id)
);

-- 4. 验真记录表
CREATE TABLE IF NOT EXISTS invoice_verifications (
    id VARCHAR(20) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL,
    verify_channel VARCHAR(30) NOT NULL COMMENT 'platform|platform_dedicated|integrated_service',
    verify_at DATETIME NOT NULL COMMENT '验真时间',
    verify_result VARCHAR(20) NOT NULL COMMENT 'consistent|inconsistent|not_found',
    platform_data JSON COMMENT '平台返回的票面信息',
    operator_id VARCHAR(36) COMMENT '操作人',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_invoice_verifications_invoice (invoice_id)
);

-- 5. 发票附件表
CREATE TABLE IF NOT EXISTS invoice_attachments (
    id VARCHAR(20) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL,
    file_kind VARCHAR(20) NOT NULL COMMENT 'ofd|pdf|xml|paper_scan|customs_declaration',
    file_url VARCHAR(500) NOT NULL COMMENT '对象存储路径',
    file_hash VARCHAR(128) NOT NULL COMMENT 'SHA-256完整性校验',
    signature_cert_no VARCHAR(100) COMMENT '签名证书编号（SM2证书）',
    signed_at DATETIME COMMENT '签名时间',
    is_long_term_archive TINYINT NOT NULL DEFAULT 0 COMMENT '0/1是否进入长期保存',
    archive_at DATETIME COMMENT '归档时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_invoice_attachments_invoice (invoice_id)
);

-- 6. 为 invoices 表添加新索引
CREATE INDEX IF NOT EXISTS idx_invoices_direction ON invoices(invoice_direction);
CREATE INDEX IF NOT EXISTS idx_invoices_kind ON invoices(invoice_kind);
CREATE INDEX IF NOT EXISTS idx_invoices_period ON invoices(period);
CREATE INDEX IF NOT EXISTS idx_invoices_is_red ON invoices(is_red);
CREATE INDEX IF NOT EXISTS idx_invoices_source ON invoices(source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_invoices_verify_status ON invoices(verify_status);
