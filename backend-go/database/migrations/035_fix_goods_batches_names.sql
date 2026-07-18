-- 修复 goods_batches 表的 material_name 和 project_name 字段
-- 允许为空字符串，避免旧代码插入时因字段NOT NULL无默认值报错

USE manufacturing;

-- 检查并修复 material_name 字段
SET @dbname = DATABASE();
SET @tablename = 'goods_batches';
SET @columnname = 'material_name';
SET @preparedStatement = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename)
      AND (column_name = @columnname)
  ) > 0,
  'SELECT ''Column material_name exists''',
  'ALTER TABLE goods_batches ADD COLUMN material_name VARCHAR(200) NOT NULL DEFAULT '''''
));
PREPARE alterIfNotExists FROM @preparedStatement;
EXECUTE alterIfNotExists;
DEALLOCATE PREPARE alterIfNotExists;

-- 修改 material_name 字段允许空字符串默认值
ALTER TABLE goods_batches MODIFY COLUMN material_name VARCHAR(200) NOT NULL DEFAULT '';

-- 检查并修复 project_name 字段
SET @columnname2 = 'project_name';
SET @preparedStatement2 = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename)
      AND (column_name = @columnname2)
  ) > 0,
  'SELECT ''Column project_name exists''',
  'ALTER TABLE goods_batches ADD COLUMN project_name VARCHAR(200) NOT NULL DEFAULT '''''
));
PREPARE alterIfNotExists2 FROM @preparedStatement2;
EXECUTE alterIfNotExists2;
DEALLOCATE PREPARE alterIfNotExists2;

-- 修改 project_name 字段允许空字符串默认值
ALTER TABLE goods_batches MODIFY COLUMN project_name VARCHAR(200) NOT NULL DEFAULT '';

-- 将历史NULL数据更新为空字符串
UPDATE goods_batches SET material_name = '' WHERE material_name IS NULL;
UPDATE goods_batches SET project_name = '' WHERE project_name IS NULL;

SELECT 'Schema fix completed' AS status;
