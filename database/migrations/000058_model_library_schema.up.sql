-- 000058: BOM 模型库 + 3D 编辑器升级
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS model_assets (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  asset_no VARCHAR(30) NOT NULL,
  name VARCHAR(200) NOT NULL,
  description TEXT NULL,
  category VARCHAR(50) NOT NULL,
  industry VARCHAR(50) NOT NULL DEFAULT 'power',
  manufacturer VARCHAR(200) NULL,
  model_no VARCHAR(200) NULL,
  spec_params JSON NULL,
  thumbnail_url VARCHAR(500) NULL,
  tags JSON NULL,
  source_type VARCHAR(30) NOT NULL DEFAULT 'local',
  source_ref VARCHAR(200) NULL,
  current_version INT NOT NULL DEFAULT 1,
  current_file_id VARCHAR(36) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'active',
  is_public BOOLEAN NOT NULL DEFAULT FALSE,
  created_by VARCHAR(36) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  lock_version INT NOT NULL DEFAULT 0,
  UNIQUE KEY uk_asset_no (asset_no),
  INDEX idx_category_industry (category, industry),
  INDEX idx_manufacturer (manufacturer),
  INDEX idx_status (status),
  INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='BOM 模型资产主表';

CREATE TABLE IF NOT EXISTS model_files (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  asset_id VARCHAR(36) NOT NULL,
  version INT NOT NULL DEFAULT 1,
  format VARCHAR(20) NOT NULL,
  original_name VARCHAR(255) NOT NULL,
  storage_path VARCHAR(500) NOT NULL,
  file_size BIGINT NOT NULL DEFAULT 0,
  mime_type VARCHAR(100) NULL,
  checksum_sha256 CHAR(64) NOT NULL,
  ref_count INT NOT NULL DEFAULT 1,
  preview_path VARCHAR(500) NULL,
  uploaded_by VARCHAR(36) NULL,
  uploaded_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  lock_version INT NOT NULL DEFAULT 0,
  UNIQUE KEY uk_asset_version (asset_id, version),
  INDEX idx_checksum (checksum_sha256, format),
  INDEX idx_asset (asset_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='模型物理文件';

CREATE TABLE IF NOT EXISTS model_versions (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  asset_id VARCHAR(36) NOT NULL,
  version INT NOT NULL,
  file_id VARCHAR(36) NOT NULL,
  change_note VARCHAR(500) NULL,
  change_summary JSON NULL,
  created_by VARCHAR(36) NULL,
  created_by_name VARCHAR(100) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  lock_version INT NOT NULL DEFAULT 0,
  UNIQUE KEY uk_asset_version (asset_id, version),
  INDEX idx_asset (asset_id),
  INDEX idx_file (file_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='模型版本快照';

CREATE TABLE IF NOT EXISTS model_tags (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  name VARCHAR(50) NOT NULL,
  category VARCHAR(50) NOT NULL DEFAULT 'general',
  description VARCHAR(200) NULL,
  usage_count INT NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_name_category (name, category),
  INDEX idx_category (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='模型标签字典';

CREATE TABLE IF NOT EXISTS bom_item_models (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  bom_item_id VARCHAR(20) NOT NULL,
  model_asset_id VARCHAR(36) NOT NULL,
  version INT NOT NULL DEFAULT 1,
  position JSON NULL,
  rotation JSON NULL,
  scale JSON NULL,
  material_overrides JSON NULL,
  color_override VARCHAR(20) NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  bind_note VARCHAR(500) NULL,
  bound_by VARCHAR(36) NULL,
  bound_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  lock_version INT NOT NULL DEFAULT 0,
  UNIQUE KEY uk_bom_item_active (bom_item_id, is_active),
  INDEX idx_bom_item (bom_item_id),
  INDEX idx_model_asset (model_asset_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='BOM 物料绑定模型';

INSERT IGNORE INTO model_tags (id, name, category, description) VALUES
  (UUID(), '高压', 'voltage', '高压设备 >1kV'),
  (UUID(), '中压', 'voltage', '中压设备 1kV-35kV'),
  (UUID(), '低压', 'voltage', '低压设备 <1kV'),
  (UUID(), '变压器', 'general', '变压器类设备'),
  (UUID(), '开关柜', 'general', '开关柜类设备'),
  (UUID(), 'GIS', 'general', '气体绝缘开关设备'),
  (UUID(), '汇控柜', 'general', '汇控柜类设备'),
  (UUID(), '10kV', 'voltage', '10kV 等级'),
  (UUID(), '35kV', 'voltage', '35kV 等级'),
  (UUID(), '110kV', 'voltage', '110kV 等级'),
  (UUID(), 'IP54', 'protection', 'IP54 防护'),
  (UUID(), 'IP65', 'protection', 'IP65 防护');

-- 外键约束（在所有表创建后追加，避免建表顺序问题）
ALTER TABLE model_files ADD CONSTRAINT fk_mf_asset FOREIGN KEY (asset_id) REFERENCES model_assets(id) ON DELETE CASCADE;
ALTER TABLE model_versions ADD CONSTRAINT fk_mv_asset FOREIGN KEY (asset_id) REFERENCES model_assets(id) ON DELETE CASCADE;
ALTER TABLE model_versions ADD CONSTRAINT fk_mv_file FOREIGN KEY (file_id) REFERENCES model_files(id) ON DELETE CASCADE;
ALTER TABLE bom_item_models ADD CONSTRAINT fk_bim_asset FOREIGN KEY (model_asset_id) REFERENCES model_assets(id) ON DELETE RESTRICT;
