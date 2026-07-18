-- 000034: 报告模板深化 - 新增 template_versions 快照表 + custom_templates 扩展
-- 升级点：
-- 1. custom_templates 增加 description/category/tags/status/last_published_at/last_published_by
-- 2. 新建 template_versions 通用版本快照表(支持 custom_templates + quality_templates 共用)

ALTER TABLE custom_templates
  ADD COLUMN description TEXT NULL COMMENT '模板描述/用途说明' AFTER template_name,
  ADD COLUMN category VARCHAR(50) NOT NULL DEFAULT 'custom' COMMENT '分类: report/contract/label/import/export/custom' AFTER entity_type,
  ADD COLUMN tags VARCHAR(255) NULL COMMENT '标签(逗号分隔): 如 商务,科技,深色' AFTER category,
  ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态: draft(草稿)/active(已发布)/deprecated(已弃用)/archived(已归档)' AFTER is_default,
  ADD COLUMN last_published_at DATETIME(3) NULL COMMENT '最近发布时间' AFTER status,
  ADD COLUMN last_published_by VARCHAR(36) NULL COMMENT '最近发布人' AFTER last_published_at;

-- 索引
CREATE INDEX idx_custom_templates_category ON custom_templates(category);
CREATE INDEX idx_custom_templates_status ON custom_templates(status);
CREATE INDEX idx_custom_templates_tags ON custom_templates(tags);

-- template_versions 通用版本快照表
-- 通过 template_source ('custom' | 'quality') 区分模板类型
CREATE TABLE template_versions (
  id VARCHAR(36) PRIMARY KEY,
  template_source VARCHAR(20) NOT NULL COMMENT '模板来源: custom(custom_templates) | quality(quality_templates)',
  template_id VARCHAR(36) NOT NULL COMMENT '模板主表ID',
  version_number INT NOT NULL COMMENT '版本号(从1开始自增)',
  snapshot MEDIUMTEXT NOT NULL COMMENT '版本快照(JSON序列化整条模板记录)',
  change_summary VARCHAR(500) NULL COMMENT '本次变更说明',
  change_type VARCHAR(30) NOT NULL DEFAULT 'update' COMMENT '变更类型: create/update/rollback/publish/deprecate',
  changed_by VARCHAR(36) NULL COMMENT '变更人用户ID',
  changed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '变更时间',
  is_current TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否为当前版本(1=是,0=否)',
  UNIQUE KEY uk_template_version (template_source, template_id, version_number),
  KEY idx_tv_template (template_source, template_id, version_number DESC),
  KEY idx_tv_current (template_source, template_id, is_current)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='模板版本快照表(支持任意模板的版本管理与回滚)';
