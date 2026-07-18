-- M3：进项发票勾选认证表
-- 依据《增值税发票综合服务平台使用规范》及勾选认证流程
-- 状态流：pending(待勾选) → selected(已勾选) → certified(已认证) → revoked(已撤销)

CREATE TABLE IF NOT EXISTS invoice_certifications (
    id VARCHAR(20) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL COMMENT '关联进项发票ID',
    cert_no VARCHAR(30) NOT NULL COMMENT '勾选认证批次号',
    -- 勾选信息
    select_status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending|selected|certified|revoked',
    selected_at DATETIME COMMENT '勾选时间',
    selected_by VARCHAR(36) COMMENT '勾选操作人',
    -- 认证信息
    certify_period VARCHAR(7) COMMENT '认证所属税费期间 YYYY-MM',
    certified_at DATETIME COMMENT '认证时间',
    certified_by VARCHAR(36) COMMENT '认证操作人',
    certify_result VARCHAR(20) COMMENT 'success|failed|expired',
    certify_remark VARCHAR(500) COMMENT '认证备注/失败原因',
    -- 税额抵扣
    deductible_amount DECIMAL(15,2) COMMENT '可抵扣税额',
    -- 平台信息
    platform_serial VARCHAR(50) COMMENT '平台流水号',
    platform_response JSON COMMENT '平台返回数据',
    -- 审计
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE INDEX idx_invoice_certifications_no (cert_no),
    INDEX idx_invoice_certifications_invoice (invoice_id),
    INDEX idx_invoice_certifications_status (select_status),
    INDEX idx_invoice_certifications_period (certify_period)
);

-- 进项发票 OCR 识别结果表（存储 OCR 提取的原始结构化数据）
CREATE TABLE IF NOT EXISTS invoice_ocr_results (
    id VARCHAR(20) PRIMARY KEY,
    invoice_id VARCHAR(20) NOT NULL COMMENT '关联发票ID',
    ocr_source VARCHAR(20) NOT NULL COMMENT 'pdf|ofd|image',
    file_url VARCHAR(500) COMMENT '原始文件路径',
    raw_text TEXT COMMENT 'OCR 原始文本',
    structured_data JSON COMMENT '结构化识别结果',
    confidence DECIMAL(5,2) COMMENT '识别置信度 0-100',
    ocr_status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending|processing|completed|failed',
    processed_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_invoice_ocr_results_invoice (invoice_id),
    INDEX idx_invoice_ocr_results_status (ocr_status)
);
