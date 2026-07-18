-- BOM 层级化重构：新增子系统维度、替代料、工艺/工时、版本快照
-- Fixed: 外键列类型与引用表一致（业务表主键为VARCHAR(20)，users表主键保持CHAR(36)）

-- 1. boms 表扩充 (parent_bom_id 自引用 boms(id) → VARCHAR(20))
ALTER TABLE boms
  ADD COLUMN bom_no VARCHAR(50) NULL UNIQUE AFTER product_id,
  ADD COLUMN status VARCHAR(20) DEFAULT 'draft' AFTER is_active,
  ADD COLUMN effective_date DATE NULL AFTER status,
  ADD COLUMN expiry_date DATE NULL AFTER effective_date,
  ADD COLUMN change_reason TEXT NULL AFTER expiry_date,
  ADD COLUMN parent_bom_id VARCHAR(20) NULL AFTER change_reason,
  ADD INDEX idx_boms_status (status);

-- 2. bom_items 表扩充
-- subsystem_id 引用 bom_subsystems(id) → VARCHAR(20); parent_item_id 自引用 bom_items(id) → VARCHAR(20)
ALTER TABLE bom_items
  ADD COLUMN subsystem_id VARCHAR(20) NULL AFTER bom_id,
  ADD COLUMN parent_item_id VARCHAR(20) NULL AFTER material_id,
  ADD COLUMN level TINYINT NOT NULL DEFAULT 4 AFTER parent_item_id,
  ADD COLUMN process_stage VARCHAR(30) NULL AFTER level,
  ADD COLUMN sub_process VARCHAR(30) NULL AFTER process_stage,
  ADD COLUMN labor_minutes DECIMAL(8,2) DEFAULT 0 AFTER sub_process,
  ADD COLUMN position_no VARCHAR(30) NULL AFTER labor_minutes,
  ADD COLUMN scrap_rate DECIMAL(5,2) DEFAULT 0 AFTER position_no,
  ADD COLUMN is_key_part TINYINT(1) DEFAULT 0 AFTER scrap_rate,
  ADD COLUMN sort_order INT DEFAULT 0 AFTER is_key_part,
  ADD INDEX idx_bi_subsystem (subsystem_id),
  ADD INDEX idx_bi_parent (parent_item_id),
  ADD INDEX idx_bi_process (process_stage);

-- 3. 新建 bom_subsystems 表 (id/bom_id引用业务表 → VARCHAR(20))
CREATE TABLE bom_subsystems (
  id VARCHAR(20) PRIMARY KEY,
  bom_id VARCHAR(20) NOT NULL,
  code VARCHAR(30) NOT NULL,
  name VARCHAR(100) NOT NULL,
  sort_order INT DEFAULT 0,
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_sub_bom_code (bom_id, code),
  CONSTRAINT fk_sub_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. 新建 bom_item_substitutes 表 (id/bom_item_id/material_id引用业务表 → VARCHAR(20))
CREATE TABLE bom_item_substitutes (
  id VARCHAR(20) PRIMARY KEY,
  bom_item_id VARCHAR(20) NOT NULL,
  material_id VARCHAR(20) NOT NULL,
  priority INT DEFAULT 1,
  remark VARCHAR(200) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_sub_item_pri (bom_item_id, priority),
  CONSTRAINT fk_sub_bomitem FOREIGN KEY (bom_item_id) REFERENCES bom_items(id) ON DELETE CASCADE,
  CONSTRAINT fk_sub_material FOREIGN KEY (material_id) REFERENCES materials(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. 新建 bom_item_processes 表 (id/bom_item_id引用业务表 → VARCHAR(20))
CREATE TABLE bom_item_processes (
  id VARCHAR(20) PRIMARY KEY,
  bom_item_id VARCHAR(20) NOT NULL,
  process_code VARCHAR(30) NOT NULL,
  sequence INT DEFAULT 1,
  labor_minutes DECIMAL(8,2) DEFAULT 0,
  workstation VARCHAR(50) NULL,
  remark VARCHAR(200) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_bip_item (bom_item_id),
  INDEX idx_bip_proc (process_code),
  CONSTRAINT fk_bip_item FOREIGN KEY (bom_item_id) REFERENCES bom_items(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. 新建 bom_versions 表 (id/bom_id引用业务表 → VARCHAR(20); changed_by引用users → CHAR(36))
CREATE TABLE bom_versions (
  id VARCHAR(20) PRIMARY KEY,
  bom_id VARCHAR(20) NOT NULL,
  version VARCHAR(20) NOT NULL,
  snapshot JSON NOT NULL,
  change_note TEXT NULL,
  changed_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_bv_bom (bom_id, version),
  CONSTRAINT fk_bv_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
