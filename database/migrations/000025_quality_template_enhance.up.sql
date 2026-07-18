-- 000025: 检验模板增强 - 支持拖放布局、HTML源码定制、预置模板库、安全防护
-- 扩展 quality_templates 表，增加描述/分类/布局配置/HTML模板/预置标记/启用状态/标签

ALTER TABLE quality_templates
  ADD COLUMN description TEXT NULL COMMENT '模板描述/用途说明' AFTER template_type,
  ADD COLUMN category VARCHAR(50) NOT NULL DEFAULT 'custom' COMMENT '分类: preset(预置)/custom(自定义)' AFTER description,
  ADD COLUMN layout_config JSON NULL COMMENT '拖放布局配置(JSON): 组件树/栅格/样式' AFTER schema_definition,
  ADD COLUMN html_template LONGTEXT NULL COMMENT 'HTML源码模板(支持HTML标签/元素/内联样式)' AFTER layout_config,
  ADD COLUMN is_preset TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否系统预置模板(预置模板不可删除)' AFTER is_default,
  ADD COLUMN is_active TINYINT(1) NOT NULL DEFAULT 1 COMMENT '启用状态(0=停用/1=启用)' AFTER is_preset,
  ADD COLUMN tags VARCHAR(255) NULL COMMENT '标签(逗号分隔): 如 电子,机加工,焊接' AFTER is_active;

-- 添加索引
CREATE INDEX idx_quality_templates_category ON quality_templates(category);
CREATE INDEX idx_quality_templates_is_preset ON quality_templates(is_preset);
CREATE INDEX idx_quality_templates_is_active ON quality_templates(is_active);

-- 更新现有模板的分类为 custom
UPDATE quality_templates SET category = 'custom', is_active = 1 WHERE category = 'custom' OR category IS NULL;
