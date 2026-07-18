-- 合同管理模块扩展迁移
-- 支持合同编辑、样板生成、原件处理、版本控制和修改追踪

-- 合同模板表
CREATE TABLE contract_templates (
    id VARCHAR(20) PRIMARY KEY,
    template_code VARCHAR(50) UNIQUE NOT NULL,
    template_name VARCHAR(100) NOT NULL,
    contract_type VARCHAR(30) NOT NULL, -- 'purchase', 'sales', 'service', 'other'
    template_content TEXT NOT NULL, -- 合同文本内容
    template_vars JSON, -- 可替换变量定义
    clause_library JSON, -- 条款库配置
    is_active BOOLEAN DEFAULT TRUE,
    is_default BOOLEAN DEFAULT FALSE,
    version INT DEFAULT 1,
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    legal_review_status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'approved', 'rejected'
    legal_review_by VARCHAR(36),
    legal_review_at TIMESTAMP,
    remark TEXT
);

-- 合同版本历史表
CREATE TABLE contract_versions (
    id VARCHAR(36) PRIMARY KEY,
    contract_id VARCHAR(20) NOT NULL REFERENCES contracts(id),
    version_number INT NOT NULL,
    version_content TEXT NOT NULL,
    change_summary TEXT,
    change_type VARCHAR(20) NOT NULL, -- 'create', 'edit', 'approve', 'sign'
    changed_by VARCHAR(36) NOT NULL,
    changed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_current BOOLEAN DEFAULT FALSE,
    metadata JSON
);

-- 合同修改追踪表
CREATE TABLE contract_change_tracks (
    id VARCHAR(36) PRIMARY KEY,
    contract_id VARCHAR(20) NOT NULL REFERENCES contracts(id),
    version_id VARCHAR(36) REFERENCES contract_versions(id),
    field_name VARCHAR(100) NOT NULL,
    old_value TEXT,
    new_value TEXT,
    change_reason TEXT,
    changed_by VARCHAR(36) NOT NULL,
    changed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    approval_status VARCHAR(20) DEFAULT 'pending',
    approved_by VARCHAR(36),
    approved_at TIMESTAMP
);

-- 合同原件处理表
CREATE TABLE contract_originals (
    id VARCHAR(36) PRIMARY KEY,
    contract_id VARCHAR(20) NOT NULL REFERENCES contracts(id),
    original_file_id VARCHAR(36) REFERENCES document_files(id),
    ocr_status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'processing', 'completed', 'failed'
    ocr_result JSON, -- OCR识别结果
    ocr_confidence DECIMAL(5,2), -- OCR置信度
    scan_quality VARCHAR(20), -- 'high', 'medium', 'low'
    is_signed BOOLEAN DEFAULT FALSE,
    sign_status VARCHAR(20), -- 'unsigned', 'partial', 'complete'
    archive_status VARCHAR(20) DEFAULT 'active', -- 'active', 'archived', 'destroyed'
    archive_location VARCHAR(200),
    retention_period INT, -- 保留期限（年）
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    archived_by VARCHAR(36),
    archived_at TIMESTAMP
);

-- 合同条款库表
CREATE TABLE contract_clause_library (
    id VARCHAR(36) PRIMARY KEY,
    clause_code VARCHAR(50) UNIQUE NOT NULL,
    clause_name VARCHAR(100) NOT NULL,
    clause_category VARCHAR(50) NOT NULL, -- 'payment', 'delivery', 'quality', 'liability', 'termination'
    clause_content TEXT NOT NULL,
    clause_vars JSON, -- 条款变量
    is_mandatory BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    legal_approved BOOLEAN DEFAULT FALSE,
    approved_by VARCHAR(36),
    approved_at TIMESTAMP,
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    usage_count INT DEFAULT 0
);

-- 合同审批流程表
CREATE TABLE contract_approval_flows (
    id VARCHAR(36) PRIMARY KEY,
    contract_id VARCHAR(20) NOT NULL REFERENCES contracts(id),
    flow_type VARCHAR(30) NOT NULL, -- 'internal', 'external', 'legal'
    current_step INT DEFAULT 1,
    total_steps INT NOT NULL,
    flow_status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'processing', 'completed', 'rejected'
    flow_config JSON, -- 流程配置
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

-- 合同审批步骤表
CREATE TABLE contract_approval_steps (
    id VARCHAR(36) PRIMARY KEY,
    flow_id VARCHAR(36) NOT NULL REFERENCES contract_approval_flows(id),
    step_number INT NOT NULL,
    step_name VARCHAR(100) NOT NULL,
    approver_type VARCHAR(30) NOT NULL, -- 'user', 'role', 'department'
    approver_id VARCHAR(36),
    approval_action VARCHAR(20), -- 'approve', 'reject', 'delegate'
    approval_comment TEXT,
    approved_at TIMESTAMP,
    is_required BOOLEAN DEFAULT TRUE,
    deadline TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 合同关联文档表
CREATE TABLE contract_related_documents (
    id VARCHAR(36) PRIMARY KEY,
    contract_id VARCHAR(20) NOT NULL REFERENCES contracts(id),
    document_type VARCHAR(30) NOT NULL, -- 'attachment', 'reference', 'supplementary'
    document_file_id VARCHAR(36) REFERENCES document_files(id),
    document_name VARCHAR(200),
    document_desc TEXT,
    is_required BOOLEAN DEFAULT FALSE,
    upload_by VARCHAR(36),
    upload_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX idx_contract_templates_type ON contract_templates(contract_type);
CREATE INDEX idx_contract_versions_contract ON contract_versions(contract_id);
CREATE INDEX idx_contract_change_tracks_contract ON contract_change_tracks(contract_id);
CREATE INDEX idx_contract_originals_contract ON contract_originals(contract_id);
CREATE INDEX idx_contract_clause_library_category ON contract_clause_library(clause_category);
CREATE INDEX idx_contract_approval_flows_contract ON contract_approval_flows(contract_id);
CREATE INDEX idx_contract_approval_steps_flow ON contract_approval_steps(flow_id);
CREATE INDEX idx_contract_related_documents_contract ON contract_related_documents(contract_id);