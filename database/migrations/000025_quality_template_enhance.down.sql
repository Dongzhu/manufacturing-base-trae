-- 回滚 000025: 检验模板增强

DROP INDEX IF EXISTS idx_quality_templates_is_active ON quality_templates;
DROP INDEX IF EXISTS idx_quality_templates_is_preset ON quality_templates;
DROP INDEX IF EXISTS idx_quality_templates_category ON quality_templates;

ALTER TABLE quality_templates
  DROP COLUMN IF EXISTS tags,
  DROP COLUMN IF EXISTS is_active,
  DROP COLUMN IF EXISTS is_preset,
  DROP COLUMN IF EXISTS html_template,
  DROP COLUMN IF EXISTS layout_config,
  DROP COLUMN IF EXISTS category,
  DROP COLUMN IF EXISTS description;
