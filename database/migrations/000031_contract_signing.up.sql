-- M5: 合同模板增强 + 合同编辑器 + 电子签署
-- 依据《民法典》合同编第四百七十条（合同八要素）、《电子签名法》第十三条（可靠电子签名）、
-- GM/T 0031-2014（SM2 电子印章）、GB/T 35276-2017（SM2 密码算法签名）

-- ===== 1. 扩展 contracts 主表 =====
ALTER TABLE contracts
    ADD COLUMN template_id        VARCHAR(20)   NULL COMMENT '关联模板ID',
    ADD COLUMN template_version   INT           NULL COMMENT '模板版本快照',
    ADD COLUMN subject            TEXT          NULL COMMENT '标的文本（合同八要素之一）',
    ADD COLUMN body_html          LONGTEXT      NULL COMMENT '合同正文 HTML（编辑器产出）',
    ADD COLUMN signing_location   VARCHAR(200)  NULL COMMENT '签署地点',
    ADD COLUMN sign_method        VARCHAR(30)   NOT NULL DEFAULT 'electronic_reliable' COMMENT '签署方式: electronic_reliable/electronic_simple/paper',
    ADD COLUMN archive_status     VARCHAR(20)   NOT NULL DEFAULT 'active' COMMENT '归档状态: active/archived/destroyed',
    ADD COLUMN retention_until    DATE          NULL COMMENT '保管期限截止日',
    ADD COLUMN version            INT           NOT NULL DEFAULT 1 COMMENT '合同版本号',
    ADD COLUMN parent_contract_id VARCHAR(20)   NULL COMMENT '主合同ID（补充协议/变更时指向原合同）';

ALTER TABLE contracts ADD INDEX idx_contracts_template (template_id);
ALTER TABLE contracts ADD INDEX idx_contracts_parent (parent_contract_id);
ALTER TABLE contracts ADD INDEX idx_contracts_archive (archive_status);

-- ===== 2. 扩展 contract_templates 表 =====
ALTER TABLE contract_templates
    ADD COLUMN body_html LONGTEXT     NULL COMMENT '模板正文 HTML（含变量占位符）',
    ADD COLUMN body_ofd  VARCHAR(500) NULL COMMENT '模板 OFD 版式文件路径',
    ADD COLUMN status    VARCHAR(20)  NOT NULL DEFAULT 'draft' COMMENT '模板状态: draft/active/deprecated';

ALTER TABLE contract_templates ADD INDEX idx_ct_status (status);

-- ===== 3. 合同模板变量字典 =====
CREATE TABLE contract_template_vars (
    id            VARCHAR(36)  PRIMARY KEY,
    template_id   VARCHAR(20)  NOT NULL,
    var_key       VARCHAR(100) NOT NULL COMMENT '变量键 如 system.company.name / entity.supplier.name / custom.project_name',
    var_label     VARCHAR(100) NOT NULL COMMENT '变量显示名',
    var_type      VARCHAR(20)  NOT NULL DEFAULT 'string' COMMENT 'string/number/date/select/text',
    var_options   JSON         NULL COMMENT 'select 类型的选项列表',
    default_value TEXT         NULL COMMENT '默认值',
    required      TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否必填',
    var_group     VARCHAR(30)  NOT NULL DEFAULT 'other' COMMENT '分组: 主体/标的/价款/履约/违约/争议/其他',
    sort_order    INT          NOT NULL DEFAULT 0,
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_template_var (template_id, var_key),
    INDEX idx_ctv_template (template_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合同模板变量字典';

-- ===== 4. 合同签约方（多方签约） =====
CREATE TABLE contract_parties (
    id                  VARCHAR(36)  PRIMARY KEY,
    contract_id         VARCHAR(20)  NOT NULL,
    party_role          VARCHAR(30)  NOT NULL COMMENT '角色: buyer/seller/supplier/buyer_agent/seller_agent/third_party',
    party_type          VARCHAR(20)  NOT NULL DEFAULT 'organization' COMMENT 'organization/individual',
    party_name          VARCHAR(200) NOT NULL COMMENT '名称',
    tax_no              VARCHAR(30)  NULL COMMENT '统一社会信用代码/身份证号',
    legal_representative VARCHAR(50) NULL COMMENT '法定代表人',
    agent               VARCHAR(50)  NULL COMMENT '授权代理人',
    agent_id            VARCHAR(36)  NULL COMMENT '代理人用户ID',
    contact_phone       VARCHAR(30)  NULL,
    contact_email       VARCHAR(100) NULL,
    bank_name           VARCHAR(100) NULL,
    bank_account        VARCHAR(50)  NULL,
    address             VARCHAR(300) NULL,
    sign_order          INT          NOT NULL DEFAULT 1 COMMENT '签署顺序',
    sign_status         VARCHAR(20)  NOT NULL DEFAULT 'pending' COMMENT 'pending/signing/signed/rejected',
    signed_at           DATETIME     NULL,
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_cp_contract (contract_id),
    INDEX idx_cp_sign_order (contract_id, sign_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合同签约方（多方签约）';

-- ===== 5. 合同标的清单 =====
CREATE TABLE contract_items (
    id           VARCHAR(36)  PRIMARY KEY,
    contract_id  VARCHAR(20)  NOT NULL,
    line_no      INT          NOT NULL DEFAULT 1,
    item_type    VARCHAR(20)  NOT NULL DEFAULT 'goods' COMMENT 'goods/service/workload/labor/device',
    item_name    VARCHAR(200) NOT NULL COMMENT '标的名称',
    spec_model   VARCHAR(200) NULL COMMENT '规格型号',
    unit         VARCHAR(20)  NULL,
    quantity     DECIMAL(15,4) NOT NULL DEFAULT 0,
    unit_price   DECIMAL(15,4) NOT NULL DEFAULT 0,
    amount       DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '金额（不含税）',
    tax_rate     DECIMAL(5,4)  NOT NULL DEFAULT 0 COMMENT '税率',
    tax_amount   DECIMAL(15,2) NOT NULL DEFAULT 0,
    total_amount DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '价税合计',
    remark       TEXT         NULL,
    created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_ci_contract (contract_id),
    INDEX idx_ci_line (contract_id, line_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合同标的清单';

-- ===== 6. 合同签署记录（电子签名合规） =====
-- 依据《电子签名法》第十三条（可靠电子签名四要件）、GM/T 0031-2014（SM2 电子印章）
CREATE TABLE contract_signatures (
    id              VARCHAR(36)  PRIMARY KEY,
    contract_id     VARCHAR(20)  NOT NULL,
    party_id        VARCHAR(36)  NULL COMMENT '关联签约方ID',
    sign_role       VARCHAR(30)  NOT NULL COMMENT '签署角色: buyer/seller/supplier/agent',
    sign_method     VARCHAR(30)  NOT NULL DEFAULT 'electronic_reliable' COMMENT 'electronic_reliable/electronic_simple/paper',
    sign_service    VARCHAR(50)  NULL COMMENT '签署服务商: esign/fadada/cfca/self_built',
    sign_flow_id    VARCHAR(100) NULL COMMENT '第三方签署流程ID',
    cert_serial     VARCHAR(100) NULL COMMENT 'CA 证书序列号',
    cert_subject    VARCHAR(300) NULL COMMENT '证书主体 DN',
    sign_image_url  VARCHAR(500) NULL COMMENT '签章图片URL',
    seal_image_hash VARCHAR(64)  NULL COMMENT '印章图像哈希（SHA-256）',
    signed_at       DATETIME     NULL COMMENT '签署时间（CA 时间戳）',
    tsa_token       TEXT         NULL COMMENT '时间戳 TSA Token',
    verify_status   VARCHAR(20)  NOT NULL DEFAULT 'pending' COMMENT 'pending/verified/invalid/revoked',
    verify_at       DATETIME     NULL,
    verify_result   TEXT         NULL,
    sign_order      INT          NOT NULL DEFAULT 1,
    sign_status     VARCHAR(20)  NOT NULL DEFAULT 'pending' COMMENT 'pending/signing/signed/failed',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_csig_contract (contract_id),
    INDEX idx_csig_flow (sign_flow_id),
    INDEX idx_csig_party (party_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合同签署记录（电子签名合规）';
