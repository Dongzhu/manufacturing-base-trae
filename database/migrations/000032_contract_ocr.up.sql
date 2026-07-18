-- M6: 纸质合同扫描 + OCR 结构化
-- 依据《电子文件归档与电子档案管理规范》GB/T 18894-2016

-- ===== 合同 OCR 结构化结果表 =====
CREATE TABLE contract_ocr_results (
    id              VARCHAR(36)  PRIMARY KEY,
    contract_id     VARCHAR(20)  NOT NULL COMMENT '关联合同ID',
    original_id     VARCHAR(36)  NULL COMMENT '关联原件ID',
    file_url        VARCHAR(500) NULL COMMENT '扫描件文件URL',
    file_hash       VARCHAR(64)  NULL COMMENT '文件哈希（SHA-256）',
    ocr_source      VARCHAR(30)  NOT NULL DEFAULT 'python' COMMENT 'OCR来源: python/tencent/aliyun/baidu',
    raw_text        LONGTEXT     NULL COMMENT 'OCR原始文本',
    structured_data JSON         NULL COMMENT '结构化抽取结果（parties/items/dates/amounts等）',
    confidence      DECIMAL(5,2) NOT NULL DEFAULT 0 COMMENT '置信度 0-100',
    ocr_status      VARCHAR(20)  NOT NULL DEFAULT 'pending' COMMENT 'pending/processing/completed/failed',
    error_message   TEXT         NULL COMMENT '失败原因',
    processed_at    DATETIME     NULL COMMENT '处理完成时间',
    created_by      VARCHAR(36)  NULL,
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_cor_contract (contract_id),
    INDEX idx_cor_original (original_id),
    INDEX idx_cor_status (ocr_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合同OCR结构化结果';
