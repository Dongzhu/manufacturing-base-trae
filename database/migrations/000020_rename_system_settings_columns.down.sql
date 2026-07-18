ALTER TABLE system_settings
  CHANGE COLUMN setting_key `key` VARCHAR(100) NOT NULL,
  CHANGE COLUMN setting_value `value` TEXT NOT NULL;
