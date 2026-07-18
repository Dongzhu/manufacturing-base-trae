-- Phase 3: 导航菜单、系统配置、字段模块持久化 (MySQL 8)
-- 将前端硬编码的导航、配置、能力等数据迁移到数据库

-- ========== 导航菜单系统 ==========
CREATE TABLE navigation_menus (
  id CHAR(36) PRIMARY KEY,
  parent_id CHAR(36) NULL,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  path VARCHAR(200) NULL,
  icon VARCHAR(50) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_group TINYINT(1) DEFAULT 0 COMMENT '是否为分组标题',
  is_active TINYINT(1) DEFAULT 1,
  required_permission VARCHAR(100) NULL COMMENT '访问所需权限码',
  meta_json JSON NULL COMMENT '额外元数据(如fieldModuleKey等)',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_nav_parent (parent_id),
  INDEX idx_nav_sort (sort_order),
  INDEX idx_nav_active (is_active),
  CONSTRAINT fk_nav_parent FOREIGN KEY (parent_id) REFERENCES navigation_menus(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 字段模块配置 ==========
CREATE TABLE field_modules (
  id CHAR(36) PRIMARY KEY,
  module_key VARCHAR(50) NOT NULL UNIQUE COMMENT '模块标识如delivery-receipts,installations,acceptances,assets',
  module_name VARCHAR(100) NOT NULL,
  module_type VARCHAR(30) NOT NULL DEFAULT 'field' COMMENT 'field|finance|quality',
  icon VARCHAR(50) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  schema_definition JSON NOT NULL COMMENT '表单字段定义',
  workflow_config JSON NULL COMMENT '工作流配置',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_field_module_type (module_type),
  INDEX idx_field_module_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 实体能力配置 ==========
CREATE TABLE entity_capabilities (
  id CHAR(36) PRIMARY KEY,
  entity_type VARCHAR(50) NOT NULL COMMENT '实体类型如purchase_order,production_order,project',
  capability_key VARCHAR(50) NOT NULL COMMENT '能力标识如trace,revise,approve,export',
  capability_name VARCHAR(100) NOT NULL,
  capability_type VARCHAR(30) NOT NULL DEFAULT 'action' COMMENT 'action|link|tag',
  icon VARCHAR(50) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  config_json JSON NULL COMMENT '能力配置(如API路径、参数等)',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_entity_cap (entity_type, capability_key),
  INDEX idx_entity_type (entity_type),
  INDEX idx_cap_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 实体链接配置 ==========
CREATE TABLE entity_links (
  id CHAR(36) PRIMARY KEY,
  source_entity_type VARCHAR(50) NOT NULL COMMENT '源实体类型',
  target_entity_type VARCHAR(50) NOT NULL COMMENT '目标实体类型',
  link_type VARCHAR(30) NOT NULL COMMENT '关联类型如parent,child,reference',
  link_name VARCHAR(100) NOT NULL,
  display_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  config_json JSON NULL COMMENT '链接配置(如查询API、显示字段等)',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_entity_link (source_entity_type, target_entity_type, link_type),
  INDEX idx_source_entity (source_entity_type),
  INDEX idx_target_entity (target_entity_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 流程配置 ==========
CREATE TABLE process_flows (
  id CHAR(36) PRIMARY KEY,
  flow_key VARCHAR(50) NOT NULL UNIQUE COMMENT '流程标识如standard,power_grid',
  flow_name VARCHAR(100) NOT NULL,
  flow_type VARCHAR(30) NOT NULL DEFAULT 'production' COMMENT 'production|service|mixed',
  stages JSON NOT NULL COMMENT '阶段定义数组',
  transitions JSON NULL COMMENT '阶段转换规则',
  is_default TINYINT(1) DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_flow_default (is_default),
  INDEX idx_flow_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 显示标签配置 ==========
CREATE TABLE display_labels (
  id CHAR(36) PRIMARY KEY,
  entity_type VARCHAR(50) NOT NULL,
  field_name VARCHAR(50) NOT NULL,
  label_text VARCHAR(100) NOT NULL,
  label_type VARCHAR(20) NOT NULL DEFAULT 'field' COMMENT 'field|status|action',
  display_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_display_label (entity_type, field_name),
  INDEX idx_entity_labels (entity_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 导入导出模板配置 ==========
CREATE TABLE import_export_templates (
  id CHAR(36) PRIMARY KEY,
  template_key VARCHAR(50) NOT NULL UNIQUE,
  template_name VARCHAR(100) NOT NULL,
  entity_type VARCHAR(50) NOT NULL,
  template_type VARCHAR(20) NOT NULL COMMENT 'import|export',
  column_config JSON NOT NULL COMMENT '列配置数组',
  validation_rules JSON NULL COMMENT '校验规则',
  default_values JSON NULL COMMENT '默认值映射',
  is_default TINYINT(1) DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_template_entity (entity_type),
  INDEX idx_template_type (template_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 仪表盘配置 ==========
CREATE TABLE dashboard_widgets (
  id CHAR(36) PRIMARY KEY,
  widget_key VARCHAR(50) NOT NULL UNIQUE,
  widget_name VARCHAR(100) NOT NULL,
  widget_type VARCHAR(30) NOT NULL COMMENT 'chart|stat|table|timeline',
  data_source VARCHAR(100) NOT NULL COMMENT '数据来源API或SQL',
  config_json JSON NOT NULL COMMENT '图表/组件配置',
  refresh_interval INT DEFAULT 60 COMMENT '刷新间隔(秒)',
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_widget_active (is_active),
  INDEX idx_widget_sort (sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 状态机配置 ==========
CREATE TABLE state_machine_configs (
  id CHAR(36) PRIMARY KEY,
  entity_type VARCHAR(50) NOT NULL UNIQUE COMMENT '实体类型如purchase_order,production_order',
  states JSON NOT NULL COMMENT '状态定义数组',
  transitions JSON NOT NULL COMMENT '状态转换规则',
  initial_state VARCHAR(30) NOT NULL,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_state_machine_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;