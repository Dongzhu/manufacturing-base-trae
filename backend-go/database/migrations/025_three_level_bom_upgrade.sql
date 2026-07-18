-- =====================================================
-- 三级 BOM 管理系统升级迁移 (Migration 025)
-- 目标：项目级 / 批次级 / 产品级 BOM 精细化、组态化、智能化
-- 创建时间：2026-07-06
-- =====================================================

-- 1. 三级 BOM 同步规则表
CREATE TABLE IF NOT EXISTS bom_sync_rules (
  id            VARCHAR(20) PRIMARY KEY,
  source_bom_id VARCHAR(20) NOT NULL,
  source_scope  VARCHAR(20) NOT NULL,
  target_bom_id VARCHAR(20) NOT NULL,
  target_scope  VARCHAR(20) NOT NULL,
  sync_direction VARCHAR(20) NOT NULL DEFAULT 'downward',
  sync_strategy  VARCHAR(30) NOT NULL DEFAULT 'incremental',
  conflict_rule  VARCHAR(30) DEFAULT 'source_wins',
  auto_notify    TINYINT(1) DEFAULT 1,
  is_active      TINYINT(1) DEFAULT 1,
  last_sync_at   DATETIME,
  remark         TEXT,
  created_by     VARCHAR(20),
  created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_source_bom (source_bom_id),
  INDEX idx_target_bom (target_bom_id),
  INDEX idx_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2. 变更通知表
CREATE TABLE IF NOT EXISTS bom_change_notifications (
  id              VARCHAR(20) PRIMARY KEY,
  bom_id          VARCHAR(20) NOT NULL,
  bom_scope       VARCHAR(20) NOT NULL,
  change_type     VARCHAR(30) NOT NULL,
  affected_items  JSON,
  related_boms    JSON,
  old_value       JSON,
  new_value       JSON,
  severity        VARCHAR(20) DEFAULT 'info',
  status          VARCHAR(20) DEFAULT 'pending',
  notified_at     DATETIME,
  acknowledged_by VARCHAR(20),
  acknowledged_at DATETIME,
  remark          TEXT,
  changed_by      VARCHAR(20),
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_bom_id (bom_id),
  INDEX idx_status (status),
  INDEX idx_severity (severity),
  INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 3. 组态配置模板表
CREATE TABLE IF NOT EXISTS bom_config_templates (
  id               VARCHAR(20) PRIMARY KEY,
  name             VARCHAR(100) NOT NULL,
  code             VARCHAR(50) NOT NULL UNIQUE,
  description      TEXT,
  industry_type    VARCHAR(30) NOT NULL DEFAULT 'manufacturing',
  scope            VARCHAR(20) NOT NULL DEFAULT 'product',
  template_data    JSON NOT NULL,
  formulas         JSON,
  reference_rules  JSON,
  is_active        TINYINT(1) DEFAULT 1,
  usage_count      INT DEFAULT 0,
  tags             VARCHAR(255),
  version          VARCHAR(20) DEFAULT '1.0',
  created_by       VARCHAR(20),
  created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_scope (scope),
  INDEX idx_industry (industry_type),
  INDEX idx_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 4. 组态规则表
CREATE TABLE IF NOT EXISTS bom_config_rules (
  id            VARCHAR(20) PRIMARY KEY,
  template_id   VARCHAR(20) NOT NULL,
  name          VARCHAR(100) NOT NULL,
  rule_type     VARCHAR(30) NOT NULL,
  priority      INT DEFAULT 0,
  `condition`   JSON,
  `action`      JSON,
  formula       TEXT,
  target_field  VARCHAR(50),
  description   TEXT,
  is_active     TINYINT(1) DEFAULT 1,
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_template_id (template_id),
  INDEX idx_rule_type (rule_type),
  INDEX idx_priority (priority)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 5. 批量操作记录表
CREATE TABLE IF NOT EXISTS bom_batch_operations (
  id             VARCHAR(20) PRIMARY KEY,
  operation_type VARCHAR(30) NOT NULL,
  target_type    VARCHAR(30) NOT NULL,
  total_count    INT NOT NULL,
  success_count  INT DEFAULT 0,
  failed_count   INT DEFAULT 0,
  payload        JSON,
  result         JSON,
  status         VARCHAR(20) DEFAULT 'processing',
  error_log      TEXT,
  duration_ms    BIGINT DEFAULT 0,
  created_by     VARCHAR(20),
  created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  completed_at   DATETIME,
  INDEX idx_status (status),
  INDEX idx_target_type (target_type),
  INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 6. 优化 bom_items 索引（N+1 查询加速）
CREATE INDEX idx_bom_items_bom_level ON bom_items(bom_id, level);
CREATE INDEX idx_bom_items_material ON bom_items(material_id);
CREATE INDEX idx_bom_items_parent ON bom_items(parent_item_id);

-- 7. 优化 boms 索引（按层级 + 状态 + 项目快速过滤）
CREATE INDEX idx_boms_scope_status ON boms(bom_scope, status);
CREATE INDEX idx_boms_project_active ON boms(project_id, is_active);
CREATE INDEX idx_boms_batch_active ON boms(batch_id, is_active);
CREATE INDEX idx_boms_product_active ON boms(product_id, is_active);

-- 8. 优化 bom_inheritances 索引
CREATE INDEX idx_bom_inherit_parent_type ON bom_inheritances(parent_bom_id, inheritance_type);
CREATE INDEX idx_bom_inherit_child_type ON bom_inheritances(child_bom_id, inheritance_type);

-- 9. 优化 bom_overrides 索引
CREATE INDEX idx_bom_overrides_child_type ON bom_overrides(child_bom_id, override_type);

-- 10. 优化 bom_assemblies 索引
CREATE INDEX idx_bom_assemblies_assembly_order ON bom_assemblies(assembly_bom_id, sort_order);

-- =====================================================
-- 种子数据：示例组态模板
-- =====================================================
INSERT IGNORE INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version) VALUES
('bct-power-001', '电力监控组态模板', 'BCT-POWER-V1', '电力监控场景的标准BOM组态规则', 'power', 'product',
 JSON_OBJECT('items', JSON_ARRAY(), 'subsystems', JSON_ARRAY()),
 JSON_ARRAY(JSON_OBJECT('field', 'quantity', 'formula', 'base_qty * 1.2', 'description', '冗余系数')),
 1, '电力,监控,标准', '1.0'),

('bct-mfg-001', '通用制造BOM模板', 'BCT-MFG-STD', '制造业通用BOM结构模板', 'manufacturing', 'product',
 JSON_OBJECT('items', JSON_ARRAY(), 'subsystems', JSON_ARRAY()),
 JSON_ARRAY(),
 1, '通用,制造', '1.0');

INSERT IGNORE INTO bom_config_rules (id, template_id, name, rule_type, priority, `condition`, `action`, formula, target_field, description) VALUES
('bcr-power-001', 'bct-power-001', '关键部件加严', 'condition', 10,
 JSON_OBJECT('field', 'is_key_part', 'op', '=', 'value', true),
 JSON_OBJECT('type', 'add_qc', 'stage', 'incoming_inspection'),
 NULL, NULL, '关键部件自动加入来料检验'),

('bcr-power-002', 'bct-power-001', '数量冗余', 'formula', 20,
 NULL,
 JSON_OBJECT('type', 'apply_formula'),
 'base_qty * 1.2', 'quantity', '电力设备数量冗余系数1.2');
