-- ============================================================
-- 000036_template_sample_workspace.up.sql
-- v1.7 模板样例工作台
-- 目标: 把"静态预设样例"升级为"可编辑/微调 + 自定义字段 + 数据源绑定"
-- 核心表:
--   1) report_template_samples  : 用户在 custom_templates 之上衍生的"工作样例"
--   2) report_template_fields   : 模板/样例的自定义字段声明 (含数据源绑定)
--   3) report_field_data_sources: 可复用的数据源 (DB 表/SQL/常量/聚合)
--   4) report_field_bindings    : 字段与数据源列的绑定
--   5) report_sample_revisions  : 样例的差异历史 (用于审计/回滚)
-- ============================================================

SET NAMES utf8mb4;

-- ---------- 1. 报告模板样例 ----------
-- 一个"样例"是用户对预设模板或自己模板的具体化实例
-- 区别于 custom_templates: custom_templates 是模板定义;sample 是具体应用配置
CREATE TABLE IF NOT EXISTS report_template_samples (
  id                VARCHAR(36) PRIMARY KEY,
  template_id       VARCHAR(36) NOT NULL COMMENT '关联的 custom_templates.id',
  binding_id        VARCHAR(36) NULL     COMMENT '可选: 关联 template_bindings.id (业务上下文)',
  sample_code       VARCHAR(64) UNIQUE NOT NULL,
  sample_name       VARCHAR(128) NOT NULL,
  description       TEXT,
  -- 微调 (override): 在模板基础上的局部覆盖
  content_override  LONGTEXT          COMMENT '可空,空表示完全继承模板 content',
  css_override      LONGTEXT          COMMENT '可空,空表示继承',
  style_override    JSON              COMMENT '可空,StyleConfig 的覆盖',
  variable_override JSON              COMMENT '可空,FuncMap 局部变量定义',
  -- 元数据
  version           INT NOT NULL DEFAULT 1,
  revision          INT NOT NULL DEFAULT 1,
  status            VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT 'draft/active/archived',
  -- 来源 (预置/克隆/用户新建)
  source            VARCHAR(20) NOT NULL DEFAULT 'user' COMMENT 'preset/clone/user/import',
  source_ref        VARCHAR(128) NULL  COMMENT 'preset id or original sample id',
  -- 审计
  created_by        VARCHAR(36),
  updated_by        VARCHAR(36),
  created_at        DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at        DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at        DATETIME(3) NULL,
  KEY idx_template (template_id, deleted_at),
  KEY idx_binding  (binding_id, deleted_at),
  KEY idx_status   (status, deleted_at),
  KEY idx_sample_code (sample_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报告模板样例(可编辑/微调)';

-- ---------- 2. 自定义字段声明 ----------
-- 模板/样例的字段定义,既可以是模板中用到的{{.X}}占位,也可以是新增字段
CREATE TABLE IF NOT EXISTS report_template_fields (
  id              VARCHAR(36) PRIMARY KEY,
  -- 字段归属: 三选一(用 nullable FK,后端校验互斥)
  template_id     VARCHAR(36) NULL COMMENT '字段属于模板',
  sample_id       VARCHAR(36) NULL COMMENT '字段属于样例',
  field_key       VARCHAR(64) NOT NULL COMMENT '字段名(英文/PascalCase),模板中用 {{.FieldKey}}',
  field_label     VARCHAR(128) NOT NULL COMMENT '显示标签',
  field_type      VARCHAR(20) NOT NULL DEFAULT 'string' COMMENT 'string/number/date/datetime/bool/enum/formula/aggregate',
  -- 默认值与可编辑
  default_value   TEXT,
  is_required     BOOLEAN NOT NULL DEFAULT FALSE,
  is_custom       BOOLEAN NOT NULL DEFAULT FALSE COMMENT 'true=用户新增字段,false=模板自带',
  -- 校验
  validation      JSON COMMENT '{"min":0,"max":100,"pattern":"...","enum":["a","b"]}',
  -- UI 提示
  placeholder     VARCHAR(255),
  help_text       VARCHAR(500),
  -- 排序与分组
  group_name      VARCHAR(64) DEFAULT '默认' COMMENT '字段分组',
  sort_order      INT NOT NULL DEFAULT 0,
  -- 公式字段专用
  formula         TEXT COMMENT 'field_type=formula 时,表达式如: {{.Qty}}*{{.UnitPrice}}',
  -- 审计
  created_at      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at      DATETIME(3) NULL,
  UNIQUE KEY uk_sample_key (sample_id, field_key, deleted_at),
  UNIQUE KEY uk_template_key (template_id, field_key, deleted_at),
  KEY idx_field_type (field_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报告模板/样例的自定义字段';

-- ---------- 3. 数据源定义 ----------
-- 字段绑定到数据源: 静态常量 / DB 表直接拉 / 自定义 SQL / 聚合
CREATE TABLE IF NOT EXISTS report_field_data_sources (
  id                VARCHAR(36) PRIMARY KEY,
  source_code       VARCHAR(64) UNIQUE NOT NULL,
  source_name       VARCHAR(128) NOT NULL,
  description       TEXT,
  source_type       VARCHAR(20) NOT NULL COMMENT 'constant/db_table/db_query/aggregate/api',
  -- 数据源配置
  config            JSON NOT NULL COMMENT '根据 source_type 不同结构不同',
  -- 示例: db_table  : {"table":"materials","columns":["id","code","name"]}
  --       db_query  : {"sql":"SELECT ...", "params":[{"name":"project_id","type":"string"}]}
  --       constant  : {"values":{"key1":"value1"}}
  --       aggregate : {"table":"purchase_order_items","function":"sum","column":"amount","group_by":"order_id"}
  --       api       : {"url":"...","method":"GET","response_path":"data.items"}
  -- 缓存
  cache_ttl_seconds INT NOT NULL DEFAULT 60,
  -- 启用与审计
  enabled           BOOLEAN NOT NULL DEFAULT TRUE,
  created_by        VARCHAR(36),
  created_at        DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at        DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at        DATETIME(3) NULL,
  KEY idx_source_type (source_type, enabled, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='字段数据源';

-- ---------- 4. 字段与数据源的绑定 ----------
CREATE TABLE IF NOT EXISTS report_field_bindings (
  id              VARCHAR(36) PRIMARY KEY,
  field_id        VARCHAR(36) NOT NULL,
  data_source_id  VARCHAR(36) NOT NULL,
  -- 绑定方式
  binding_type    VARCHAR(20) NOT NULL DEFAULT 'auto' COMMENT 'auto/manual/transform',
  -- 字段映射: 数据源返回字段 → 目标字段
  source_path     VARCHAR(128) COMMENT '数据源响应中的字段路径,例 "items.material_name"',
  target_path     VARCHAR(128) NOT NULL DEFAULT '$' COMMENT '目标字段路径,默认根',
  -- 数据转换 (JS 表达式,沙箱内执行)
  transform       TEXT COMMENT '例: Number(value).toFixed(2)',
  -- 触发条件: 该字段值变化时才更新
  trigger_field   VARCHAR(64) COMMENT '指定触发刷新的字段,空=总是',
  -- 关联参数 (把其他字段作为数据源查询参数)
  parameters      JSON COMMENT '[{"name":"project_id","from_field":"project_id","required":true}]',
  -- 排序与覆盖策略
  priority        INT NOT NULL DEFAULT 100,
  overwrite       BOOLEAN NOT NULL DEFAULT TRUE,
  -- 审计
  created_at      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at      DATETIME(3) NULL,
  UNIQUE KEY uk_field_ds (field_id, data_source_id, deleted_at),
  KEY idx_field (field_id, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='字段 ↔ 数据源绑定';

-- ---------- 5. 样例差异历史 ----------
-- 每次保存样例,产生一条差异记录(JSON Patch 风格)
CREATE TABLE IF NOT EXISTS report_sample_revisions (
  id              VARCHAR(36) PRIMARY KEY,
  sample_id       VARCHAR(36) NOT NULL,
  revision        INT NOT NULL,
  -- 差异
  diff            JSON NOT NULL COMMENT '[{"op":"replace","path":"/content_override","value":"..."}, ...]',
  snapshot        JSON NOT NULL COMMENT '完整快照',
  change_summary  VARCHAR(500),
  change_type     VARCHAR(20) NOT NULL DEFAULT 'edit' COMMENT 'edit/micro-adjust/bulk-update/import/rollback',
  changed_by      VARCHAR(36),
  changed_at      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_sample (sample_id, revision DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='样例修改历史';

-- ---------- 6. 预置数据源 (种子) ----------
INSERT IGNORE INTO report_field_data_sources
  (id, source_code, source_name, description, source_type, config, cache_ttl_seconds, enabled)
VALUES
  ('ds-const-now', 'const.now', '当前时间', '服务器当前时间(ISO 8601)', 'constant',
   '{"values":{"now":"$NOW$","date":"$DATE$","datetime":"$DATETIME$"}}', 0, TRUE),
  ('ds-projects', 'db.projects', '项目列表', '所有未归档项目', 'db_table',
   '{"table":"projects","columns":["id","project_no","name","category","status"],"where":"deleted_at IS NULL AND status != \\"archived\\"","order_by":"project_no ASC"}', 300, TRUE),
  ('ds-suppliers', 'db.suppliers', '供应商列表', '所有启用供应商', 'db_table',
   '{"table":"suppliers","columns":["id","supplier_code","name","contact_name","contact_phone"],"where":"deleted_at IS NULL AND enabled = TRUE","order_by":"supplier_code"}', 600, TRUE),
  ('ds-materials', 'db.materials', '物料列表', '物料主数据', 'db_table',
   '{"table":"materials","columns":["id","material_code","name","specification","unit","category"],"where":"deleted_at IS NULL","order_by":"material_code"}', 600, TRUE),
  ('ds-current-user', 'const.current_user', '当前用户', '当前登录用户信息(从上下文注入)', 'constant',
   '{"values":{"$FROM_CONTEXT$":["user_no","username","display_name","department"]}}', 0, TRUE);

-- ============================================================
-- END
-- ============================================================


-- ============================================================
-- 性能索引 (v1.7.1)
-- ============================================================

-- report_template_samples
CREATE INDEX idx_rts_template_status  ON report_template_samples (template_id, status);
CREATE INDEX idx_rts_binding          ON report_template_samples (binding_id);
CREATE INDEX idx_rts_source           ON report_template_samples (source);
CREATE INDEX idx_rts_updated          ON report_template_samples (updated_at DESC);
CREATE INDEX idx_rts_name_search      ON report_template_samples (sample_name(64));

-- report_template_fields
CREATE INDEX idx_rtf_sample_order     ON report_template_fields (sample_id, sort_order);
CREATE INDEX idx_rtf_type             ON report_template_fields (field_type);

-- report_field_data_sources
CREATE INDEX idx_rfds_type_enabled    ON report_field_data_sources (source_type, enabled);
CREATE INDEX idx_rfds_code            ON report_field_data_sources (source_code);

-- report_field_bindings
CREATE INDEX idx_rfb_sample_field     ON report_field_bindings (sample_id, field_key);
CREATE INDEX idx_rfb_data_source      ON report_field_bindings (data_source_id);

-- report_sample_revisions
CREATE INDEX idx_rsr_sample_revision  ON report_sample_revisions (sample_id, revision DESC);
CREATE INDEX idx_rsr_created          ON report_sample_revisions (created_at DESC);
