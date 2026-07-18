-- M4：海关进口增值税专用缴款书表
-- 依据《海关进口环节增值税管理办法》及《增值税进项税额抵扣管理办法》
-- 进口货物增值税抵扣凭海关进口增值税专用缴款书，非增值税发票

CREATE TABLE IF NOT EXISTS customs_payment_certificates (
    id VARCHAR(20) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL COMMENT '关联 invoices 表（invoice_kind=customs_vat）',
    -- 缴款书信息
    payment_no VARCHAR(30) NOT NULL COMMENT '海关缴款书号码',
    customs_declaration_no VARCHAR(30) COMMENT '报关单编号',
    issue_date DATE COMMENT '填发日期',
    import_port VARCHAR(100) COMMENT '进口口岸（海关名称）',
    customs_code VARCHAR(10) COMMENT '海关代码',
    -- 货物信息
    goods_name VARCHAR(500) COMMENT '货物名称',
    goods_code VARCHAR(20) COMMENT '商品编码（HS编码）',
    origin_country VARCHAR(50) COMMENT '原产国',
    -- 金额信息
    dutiable_value DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '完税价格（人民币）',
    original_currency VARCHAR(3) COMMENT '原始币种',
    original_amount DECIMAL(15,2) COMMENT '原始币种金额',
    exchange_rate DECIMAL(18,8) COMMENT '折算汇率',
    customs_duty DECIMAL(15,2) DEFAULT 0 COMMENT '关税税额',
    import_vat DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '进口环节增值税额',
    import_consumption_tax DECIMAL(15,2) DEFAULT 0 COMMENT '进口环节消费税额',
    -- 抵扣信息
    deductible_status VARCHAR(20) DEFAULT 'pending' COMMENT 'pending|selected|certified|revoked',
    deductible_amount DECIMAL(15,2) COMMENT '可抵扣增值税额',
    certified_period VARCHAR(7) COMMENT '认证抵扣期间',
    certified_at DATETIME COMMENT '认证时间',
    -- 审计
    created_by VARCHAR(36),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE INDEX idx_customs_payment_no (payment_no),
    INDEX idx_customs_payment_invoice (invoice_id),
    INDEX idx_customs_payment_declaration (customs_declaration_no),
    INDEX idx_customs_payment_status (deductible_status)
);
