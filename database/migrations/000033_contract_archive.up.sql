-- M7: 合同归档 + 电子档案管理
-- 依据 GB/T 18894-2016《电子文件归档与电子档案管理规范》（四性: 真实性/完整性/可用性/安全性）
-- 依据 GB/T 33190-2016《OFD 电子文件存储与交换格式》（长期保存版式）
-- 依据 GM/T 0031-2014 SM2 电子印章、GB/T 39786-2021 SM2 数字签名

-- ===== 合同归档元数据表 =====
CREATE TABLE contract_archives (
    id                VARCHAR(36)  PRIMARY KEY,
    contract_id       VARCHAR(20)  NOT NULL COMMENT '关联合同ID',
    archive_no        VARCHAR(50)  NOT NULL COMMENT '档号（全宗号-年度-分类号-件号）',
    fond_code         VARCHAR(30)  NOT NULL COMMENT '全宗号',
    category_code     VARCHAR(30)  NOT NULL COMMENT '分类号',
    year              INT          NOT NULL COMMENT '归档年度',
    sequence_no       INT          NOT NULL COMMENT '件号',
    archive_format    VARCHAR(20)  NOT NULL DEFAULT 'ofd' COMMENT '归档格式: ofd/pdf/xml',
    archive_file_url  VARCHAR(500) NULL COMMENT '归档文件URL（OFD/PDF）',
    integrity_hash    VARCHAR(64)  NOT NULL COMMENT '完整性哈希（SHA-256，含正文+附件+签章）',
    retention_period  INT          NOT NULL DEFAULT 10 COMMENT '保管期限（年）',
    retention_until   DATE         NULL COMMENT '保管期限截止日',
    archive_status    VARCHAR(20)  NOT NULL DEFAULT 'archived' COMMENT 'archived/destroyed/transferred',
    -- 四性检测
    authenticity_verified TINYINT(1) NOT NULL DEFAULT 0 COMMENT '真实性验证',
    integrity_verified    TINYINT(1) NOT NULL DEFAULT 0 COMMENT '完整性验证',
    usability_verified    TINYINT(1) NOT NULL DEFAULT 0 COMMENT '可用性验证',
    security_verified     TINYINT(1) NOT NULL DEFAULT 0 COMMENT '安全性验证',
    verify_at             DATETIME     NULL COMMENT '四性检测时间',
    verify_result         TEXT         NULL COMMENT '四性检测结果（JSON）',
    -- 元数据
    archive_metadata  JSON         NULL COMMENT '归档元数据（合同要素快照）',
    -- SM2 数字签名（长期保存包签名 GB/T 39786-2021）
    signature_value   TEXT         NULL COMMENT 'SM2 签名值',
    signature_cert    VARCHAR(300) NULL COMMENT '签名证书 DN',
    signed_at         DATETIME     NULL COMMENT '签名时间',
    archived_by       VARCHAR(36)  NULL,
    archived_at       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    destroyed_by      VARCHAR(36)  NULL,
    destroyed_at      DATETIME     NULL,
    destroy_reason    TEXT         NULL,
    created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_ca_archive_no (archive_no),
    INDEX idx_ca_contract (contract_id),
    INDEX idx_ca_fond (fond_code, year, category_code),
    INDEX idx_ca_status (archive_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合同归档元数据（电子档案管理）';

-- ===== 合同归档附件表（归档包内的文件清单） =====
CREATE TABLE contract_archive_files (
    id              VARCHAR(36)  PRIMARY KEY,
    archive_id      VARCHAR(36)  NOT NULL COMMENT '关联归档记录ID',
    file_name       VARCHAR(200) NOT NULL COMMENT '文件名',
    file_type       VARCHAR(30)  NOT NULL COMMENT '文件类型: main_body/attachment/signature/seal/ocr_result',
    file_url        VARCHAR(500) NOT NULL COMMENT '文件URL',
    file_hash       VARCHAR(64)  NOT NULL COMMENT '文件哈希（SHA-256）',
    file_size       BIGINT       NOT NULL DEFAULT 0 COMMENT '文件大小（字节）',
    file_format     VARCHAR(20)  NOT NULL COMMENT '文件格式: ofd/pdf/xml/html/png',
    sort_order      INT          NOT NULL DEFAULT 0,
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_caf_archive (archive_id),
    INDEX idx_caf_type (archive_id, file_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合同归档附件（归档包内文件清单）';
