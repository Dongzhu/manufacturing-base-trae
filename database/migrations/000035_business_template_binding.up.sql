-- 000035: 业务-模板绑定(深化) - entity_types 字典 + template_bindings 规则
-- 设计: 通用 binding 旁路, 不强求每个业务表加字段
-- 全部字段 NULLABLE / 全为加法, 不破坏现有数据

-- ── 1. 实体类型字典表 ──
CREATE TABLE entity_types (
  id              VARCHAR(36)  PRIMARY KEY,
  entity_key      VARCHAR(60)  NOT NULL UNIQUE COMMENT '实体唯一键, 前后端共用: quality.iqc / production.order',
  legacy_keys     VARCHAR(500) NULL COMMENT '历史/别名 JSON 数组, 兼容 quality_report / purchase_order',
  label           VARCHAR(100) NOT NULL COMMENT '中文显示名',
  category        VARCHAR(50)  NOT NULL COMMENT '质量/合同/发票/采购/销售/发货/生产/物资/现场/通用',
  table_name      VARCHAR(80)  NULL COMMENT '主表名 (production_orders / shipments / goods_batches)',
  pk_column       VARCHAR(40)  NULL DEFAULT 'id',
  has_report      TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否启用报告生成',
  has_template    TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否支持自定义模板',
  has_process     TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否参与工序推进',
  icon            VARCHAR(50)  NULL,
  description     VARCHAR(500) NULL,
  sort_order      INT          NOT NULL DEFAULT 0,
  is_active       TINYINT(1)   NOT NULL DEFAULT 1,
  created_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  KEY idx_entity_types_category (category),
  KEY idx_entity_types_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='实体类型字典表(单一真相源, 解决前后端 entity_type 命名空间分裂)';

-- 种子数据(覆盖 18 个核心实体, 与 template-entity-fields.ts 对齐)
INSERT INTO entity_types (id, entity_key, legacy_keys, label, category, table_name, has_report, has_template, has_process, sort_order) VALUES
  (UUID(), 'quality.iqc',        '["quality_report"]',           'IQC 来料检验',    'quality',    'quality_inspections', 1, 1, 1, 100),
  (UUID(), 'quality.ipqc',       '[]',                            'IPQC 过程检验',   'quality',    'quality_inspections', 1, 1, 1, 101),
  (UUID(), 'quality.fqc',        '[]',                            'FQC 成品检验',    'quality',    'quality_inspections', 1, 1, 1, 102),
  (UUID(), 'quality.oqc',        '[]',                            'OQC 出货检验',    'quality',    'quality_inspections', 1, 1, 1, 103),
  (UUID(), 'production.order',   '["production_order"]',          '生产工单',         'production', 'production_orders',    1, 1, 1, 200),
  (UUID(), 'purchase.order',     '["purchase_order"]',            '采购订单',         'purchase',   'purchase_orders',      1, 1, 1, 300),
  (UUID(), 'sales.order',        '["sales_order"]',               '销售订单',         'sales',      'sales_orders',         1, 1, 1, 400),
  (UUID(), 'shipment',           '["logistics_shipment"]',        '发货单',           'shipment',   'shipments',            1, 1, 1, 500),
  (UUID(), 'goods.batch',        '["goods_batch","material_batch"]','物料批次(磁盘)',  'production', 'goods_batches',        1, 1, 1, 600),
  (UUID(), 'material',           '["material"]',                  '物料主数据',       'purchase',   'materials',            1, 1, 0, 700),
  (UUID(), 'field.acceptance',   '["acceptance_report"]',         '现场验收',         'production', 'field_documents',      1, 1, 1, 800),
  (UUID(), 'field.delivery',     '["delivery_receipt"]',          '现场签收',         'production', 'field_documents',      1, 1, 1, 801),
  (UUID(), 'field.installation', '["installation"]',              '现场安装',         'production', 'field_documents',      1, 1, 1, 802),
  (UUID(), 'field.asset',        '["asset"]',                     '现场资产',         'production', 'field_documents',      1, 1, 1, 803),
  (UUID(), 'contract.purchase',  '["contract_purchase"]',         '采购合同',         'contract',   'contracts',            0, 1, 0, 900),
  (UUID(), 'contract.sales',     '["contract_sales"]',            '销售合同',         'contract',   'contracts',            0, 1, 0, 901),
  (UUID(), 'contract.service',   '["contract_service"]',          '服务合同',         'contract',   'contracts',            0, 1, 0, 902),
  (UUID(), 'invoice.vat_normal', '["invoice_vat_normal"]',        '增值税普通发票',   'invoice',    'invoices',             0, 1, 0, 1000),
  (UUID(), 'invoice.vat_special','["invoice_vat_special"]',       '增值税专用发票',   'invoice',    'invoices',             0, 1, 0, 1001);

-- ── 2. 模板多维绑定规则表 ──
-- 一个 entity_type 可有多个 binding, 按 scope + priority 匹配最佳
CREATE TABLE template_bindings (
  id              VARCHAR(36)  PRIMARY KEY,
  entity_type     VARCHAR(60)  NOT NULL COMMENT 'entity_types.entity_key',
  binding_scope   VARCHAR(20)  NOT NULL DEFAULT 'default' COMMENT 'default | status | category | project | custom',
  scope_value     VARCHAR(500) NULL COMMENT 'scope 匹配值(JSON 字符串)',
  template_id     VARCHAR(36)  NOT NULL,
  template_source VARCHAR(20)  NOT NULL DEFAULT 'custom' COMMENT 'custom | quality',
  priority        INT          NOT NULL DEFAULT 100 COMMENT '数值越大越优先',
  is_active       TINYINT(1)   NOT NULL DEFAULT 1,
  remark          VARCHAR(500) NULL,
  created_by      VARCHAR(36)  NULL,
  created_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  KEY idx_binding_entity (entity_type, is_active, priority DESC),
  KEY idx_binding_template (template_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='模板多维绑定规则表(灵活决定: 某业务对象用哪个模板)';

-- ── 3. 模板必填字段声明表 ──
CREATE TABLE template_required_fields (
  id              VARCHAR(36)  PRIMARY KEY,
  template_id     VARCHAR(36)  NOT NULL,
  template_source VARCHAR(20)  NOT NULL DEFAULT 'custom',
  field_key       VARCHAR(100) NOT NULL,
  field_label     VARCHAR(200) NULL,
  data_source     VARCHAR(200) NULL COMMENT '数据来源: source_table.column 或 calculated',
  is_required     TINYINT(1)   NOT NULL DEFAULT 1,
  fallback_value  TEXT         NULL,
  sort_order      INT          NOT NULL DEFAULT 0,
  UNIQUE KEY uk_tpl_field (template_id, template_source, field_key),
  KEY idx_tpl_req_template (template_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='模板必填字段声明(用于数据不足提示/批量预校验)';

-- ── 4. 业务对象报告历史记录表 ──
CREATE TABLE business_object_reports (
  id              VARCHAR(36)  PRIMARY KEY,
  entity_type     VARCHAR(60)  NOT NULL,
  entity_id       VARCHAR(36)  NOT NULL,
  doc_id          VARCHAR(36)  NULL,
  pdf_doc_id      VARCHAR(36)  NULL,
  template_id     VARCHAR(36)  NULL,
  template_source VARCHAR(20)  NULL,
  binding_id      VARCHAR(36)  NULL,
  binding_rule    VARCHAR(500) NULL,
  format          VARCHAR(20)  NOT NULL DEFAULT 'html',
  report_url      VARCHAR(500) NULL,
  pdf_report_url  VARCHAR(500) NULL,
  file_size       BIGINT       NULL,
  generated_by    VARCHAR(36)  NULL,
  generated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  expires_at      DATETIME(3)  NULL,
  KEY idx_bor_entity (entity_type, entity_id, generated_at DESC),
  KEY idx_bor_template (template_id, template_source)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='业务对象报告生成历史';

-- ── 5. 业务表加速字段(可选, 提升匹配性能) ──
ALTER TABLE production_orders ADD COLUMN report_template_id VARCHAR(36) NULL COMMENT '主用报告模板' AFTER remark;
ALTER TABLE production_orders ADD COLUMN last_report_at      DATETIME(3) NULL AFTER report_template_id;

ALTER TABLE purchase_orders   ADD COLUMN report_template_id VARCHAR(36) NULL AFTER remark;
ALTER TABLE purchase_orders   ADD COLUMN last_report_at      DATETIME(3) NULL AFTER report_template_id;

ALTER TABLE shipments         ADD COLUMN report_template_id VARCHAR(36) NULL AFTER remark;
ALTER TABLE shipments         ADD COLUMN last_report_at      DATETIME(3) NULL AFTER report_template_id;

ALTER TABLE goods_batches     ADD COLUMN report_template_id VARCHAR(36) NULL AFTER remark;
ALTER TABLE goods_batches     ADD COLUMN last_report_at      DATETIME(3) NULL AFTER report_template_id;

ALTER TABLE materials         ADD COLUMN report_template_id VARCHAR(36) NULL AFTER category;
ALTER TABLE materials         ADD COLUMN last_report_at      DATETIME(3) NULL AFTER report_template_id;

ALTER TABLE field_documents   ADD COLUMN report_template_id VARCHAR(36) NULL AFTER remark;
ALTER TABLE field_documents   ADD COLUMN last_report_at      DATETIME(3) NULL AFTER report_template_id;

CREATE INDEX idx_production_orders_rpt  ON production_orders(report_template_id);
CREATE INDEX idx_purchase_orders_rpt    ON purchase_orders(report_template_id);
CREATE INDEX idx_shipments_rpt          ON shipments(report_template_id);
CREATE INDEX idx_goods_batches_rpt      ON goods_batches(report_template_id);
CREATE INDEX idx_materials_rpt          ON materials(report_template_id);
CREATE INDEX idx_field_documents_rpt    ON field_documents(report_template_id);
