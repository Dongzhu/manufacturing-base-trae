-- 对齐 GORM model：setting_key / setting_value（原 key / value）
ALTER TABLE system_settings
  CHANGE COLUMN `key` setting_key VARCHAR(100) NOT NULL,
  CHANGE COLUMN `value` setting_value TEXT NOT NULL;
