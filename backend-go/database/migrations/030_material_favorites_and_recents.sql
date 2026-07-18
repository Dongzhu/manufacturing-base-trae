-- 030_material_favorites_and_recents.sql
-- 目的：BOM Studio v4.2 动态数据集成 - 物料收藏 + 最近使用
-- 依赖：028_bom_studio_v42_dynamic_fields.sql
-- 数据：默认空表，幂等可重入

CREATE TABLE IF NOT EXISTS material_favorites (
  id          VARCHAR(36)  NOT NULL,
  user_id     VARCHAR(36)  NOT NULL,
  material_id VARCHAR(20)  NOT NULL,
  created_at  DATETIME(3)  DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY idx_uf_user_material (user_id, material_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT '物料收藏（用户级）';

CREATE TABLE IF NOT EXISTS material_recents (
  id          VARCHAR(36)  NOT NULL,
  user_id     VARCHAR(36)  NOT NULL,
  material_id VARCHAR(20)  NOT NULL,
  used_at     DATETIME(3)  DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY idx_mr_user_material (user_id, material_id),
  KEY idx_mr_user_used (user_id, used_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT '物料最近使用（用户级，最多 100 条）';
