-- 三级BOM体系：为BOM表添加显式scope字段，明确标识BOM所属层级
-- 版本：V1.0 BOM Scope Level
-- 日期：2026-07-06

-- 为BOM表添加bom_scope字段
ALTER TABLE boms
  ADD COLUMN bom_scope VARCHAR(20) NOT NULL DEFAULT 'product',
  ADD INDEX idx_boms_scope (bom_scope);

-- bom_scope枚举值说明：
-- project(项目级BOM)：仅关联ProjectID，定义项目总体结构
-- batch(批次级BOM)：关联ProjectID+BatchID，继承项目BOM并可覆盖
-- product(产品级BOM)：关联ProjectID+BatchID+ProductID，继承批次BOM并可细化

-- 为现有BOM回填bom_scope（根据关联字段推断）
UPDATE boms 
SET bom_scope = CASE
  WHEN project_id IS NOT NULL AND batch_id IS NULL THEN 'project'
  WHEN project_id IS NOT NULL AND batch_id IS NOT NULL AND product_id IS NULL THEN 'batch'
  WHEN product_id IS NOT NULL THEN 'product'
  ELSE 'product'
END
WHERE bom_scope = 'product';
