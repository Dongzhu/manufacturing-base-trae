-- ============================================================
-- 迁移 000042: 合同多项目关联表
-- ============================================================
-- 目的：支持一份合同绑定多个项目，实现合同合并与多项目关联
-- 创建日期：2026-06-22
-- Fixed: 外键列类型与引用表一致（contracts.id和projects.id均为VARCHAR(20)）

CREATE TABLE contract_project_relations (
  id VARCHAR(20) PRIMARY KEY,
  contract_id VARCHAR(20) NOT NULL COMMENT '合同ID',
  project_id VARCHAR(20) NOT NULL COMMENT '项目ID',
  allocated_amount DECIMAL(18,4) DEFAULT 0 COMMENT '该项目分配的合同金额',
  settlement_ratio DECIMAL(5,2) DEFAULT 0 COMMENT '结算比例(%)',
  settled_amount DECIMAL(18,4) DEFAULT 0 COMMENT '已结算金额',
  remark VARCHAR(500) COMMENT '备注',
  sort_order INT DEFAULT 0 COMMENT '排序',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_contract_project (contract_id, project_id),
  INDEX idx_project_id (project_id),
  INDEX idx_contract_id (contract_id),
  CONSTRAINT fk_cpr_contract FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE CASCADE,
  CONSTRAINT fk_cpr_project FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='合同项目关联表';
