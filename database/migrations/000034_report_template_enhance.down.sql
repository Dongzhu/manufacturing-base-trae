-- 000034: 报告模板深化 - 回滚
DROP TABLE IF EXISTS template_versions;
ALTER TABLE custom_templates
  DROP COLUMN description,
  DROP COLUMN category,
  DROP COLUMN tags,
  DROP COLUMN status,
  DROP COLUMN last_published_at,
  DROP COLUMN last_published_by;
DROP INDEX idx_custom_templates_category ON custom_templates;
DROP INDEX idx_custom_templates_status ON custom_templates;
DROP INDEX idx_custom_templates_tags ON custom_templates;
