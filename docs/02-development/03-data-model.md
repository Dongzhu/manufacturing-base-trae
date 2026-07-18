# 03 数据模型

> 全量表结构与迁移规范

## 1. 命名约定

| 对象 | 命名 | 示例 |
|------|------|------|
| 表 | `snake_case`, 复数 | `purchase_orders` |
| 字段 | `snake_case` | `order_no` |
| 主键 | `id` (VARCHAR(36) UUID) 或 业务前缀 | `id` / `pur-0001` |
| 业务编号 | `xxx_no`, UNIQUE | `order_no` |
| 时间 | `created_at` / `updated_at` / `<verb>_at` | `approved_at` |
| 软删除 | `deleted_at` (DATETIME NULL) | |
| 状态 | `state` (枚举) 或 `status` (VARCHAR) | `state` |
| 外键 | `<ref_table_singular>_id` | `project_id` |

## 2. 主键策略

- 业务表统一 `VARCHAR(36)` (UUID v4)
- 字典/小表允许自增 BIGINT
- 复合业务键另加 `UNIQUE (xxx_no, tenant_id)`

## 3. 关键表 (按业务域)

### 3.1 采购 (`purchase_*`)

```
suppliers           供应商
materials           物料
purchase_orders     采购订单
purchase_order_items 采购订单明细
```

### 3.2 生产 (`production_*`)

```
products            产品
boms                BOM 表
bom_items           BOM 明细
production_orders   生产订单
production_processes 工序
production_reports  工序报工
```

### 3.3 质量 (`quality_*`)

```
quality_inspections  检验单 (IQC/IPQC/FQC/OQC 共享表 + entity_type 区分)
quality_templates    质检模板
quality_items        检验项
quality_results      检验结果
```

### 3.4 仓储 (`warehouse_*` / `goods_*`)

```
goods_batches        货物批次
warehouse_inbound    入库单
warehouse_outbound   出库单
warehouse_stock      库存
```

### 3.5 物流 (`shipments` / `sales_*`)

```
sales_orders         销售订单
shipments            发货单
customers            客户
```

### 3.6 现场 (`field_*`)

```
field_documents      现场单据 (验收/交付/安装/资产)
field_processes      现场工序
```

### 3.7 文档 (`contract_*` / `invoice_*` / `payment_*` / `customs_*`)

```
contracts            合同
contract_templates   合同模板
contract_signatures  签署记录
invoices             发票
invoice_templates    发票模板
payments             付款
customs_payments     海关付汇
```

### 3.8 模板与报告 (v1.5/1.6)

```
custom_templates                自定义模板
custom_template_versions        模板版本
quality_templates               质检模板 (与 custom 并存)
entity_types                    实体类型字典
template_bindings               业务-模板绑定
template_required_fields        必填字段声明
business_object_reports         报告历史
```

### 3.8b 模板样例工作台 (v1.7, 000036)

```
report_template_samples         样例主表 (template_id + sample_code UNIQUE)
report_template_fields          样例字段 (8 种类型)
report_field_data_sources       字段数据源 (5 种类型)
report_field_bindings           字段 -> 数据源 映射 (含 path/transform)
report_sample_revisions         修订历史 (含 diff JSON)
```

ER 关系 (与既有表):

```mermaid
erDiagram
  CUSTOM_TEMPLATE ||--o{ REPORT_TEMPLATE_SAMPLE : "instanced by"
  REPORT_TEMPLATE_SAMPLE ||--o{ REPORT_TEMPLATE_FIELD : "has"
  REPORT_TEMPLATE_SAMPLE ||--o{ REPORT_FIELD_BINDING : "has"
  REPORT_FIELD_DATA_SOURCE ||--o{ REPORT_FIELD_BINDING : "fulfills"
  REPORT_TEMPLATE_SAMPLE ||--o{ REPORT_SAMPLE_REVISION : "history"
  TEMPLATE_BINDING ||--o{ REPORT_TEMPLATE_SAMPLE : "scoped by"
```

### 3.9 基础 (`users` / `roles` / `audit_*`)

```
users               用户
roles               角色
user_roles          用户-角色
permissions         权限
role_permissions    角色-权限
work_scopes         工作范围
audit_logs          审计日志
system_settings     系统设置
traceability_events 追溯事件
```

## 4. ER 概览 (核心子集)

```mermaid
erDiagram
  PROJECT ||--o{ BATCH : has
  BATCH ||--o{ PRODUCTION_ORDER : "produces"
  PRODUCTION_ORDER ||--o{ PRODUCTION_REPORT : has
  PRODUCTION_ORDER ||--o{ QUALITY_INSPECTION : "inspected by"
  PURCHASE_ORDER ||--o{ PURCHASE_ORDER_ITEM : contains
  PURCHASE_ORDER ||--o{ WAREHOUSE_INBOUND : "received by"
  WAREHOUSE_INBOUND ||--o{ GOODS_BATCH : "creates"
  GOODS_BATCH ||--o{ SHIPMENT : "shipped in"
  SHIPMENT ||--o{ FIELD_DOCUMENT : "delivered by"
  FIELD_DOCUMENT ||--o{ ASSET : "becomes"
  PRODUCTION_ORDER ||--o{ TEMPLATE_BINDING : "matched by"
  TEMPLATE_BINDING }o--|| CUSTOM_TEMPLATE : "uses"
  CUSTOM_TEMPLATE ||--o{ CUSTOM_TEMPLATE_VERSION : "has"
  TEMPLATE_BINDING ||--o{ BUSINESS_OBJECT_REPORT : "produces"
```

## 5. 索引与约束

| 关键索引 |
|----------|
| 所有 `xxx_no` UNIQUE |
| 所有外键 (`<ref>_id`) 普通索引 |
| 复合: `(project_id, state)`, `(entity_type, entity_id)`, `(entity_type, rendered_at DESC)` |
| 软删除: 在常用查询中加 `deleted_at IS NULL` 条件索引 |

## 6. 详细列结构 (模板与报告, v1.6 重点)

### 6.1 `entity_types`

| 列 | 类型 | 说明 |
|----|------|------|
| id | VARCHAR(36) PK | UUID |
| type_key | VARCHAR(64) UNIQUE | 规范键, 如 `quality.iqc` |
| type_name | VARCHAR(128) | 显示名 |
| table_ref | VARCHAR(128) | 物理表名 |
| category | VARCHAR(64) | 大类: production/quality/... |
| legacy_keys | JSON | 历史键,兼容旧数据 |
| icon | VARCHAR(64) | 图标 |
| sort_order | INT | 排序 |
| enabled | BOOLEAN | 启用 |

### 6.2 `template_bindings`

| 列 | 类型 | 说明 |
|----|------|------|
| id | VARCHAR(36) PK | |
| binding_name | VARCHAR(128) | |
| entity_type | VARCHAR(64) FK | → entity_types.type_key |
| template_id | VARCHAR(64) FK | → custom_templates.id |
| project_id | VARCHAR(64) NULL | |
| project_no | VARCHAR(64) NULL | |
| category | VARCHAR(64) NULL | |
| sub_category | VARCHAR(64) NULL | |
| status | VARCHAR(32) NULL | |
| customer_id | VARCHAR(64) NULL | |
| custom_attrs | JSON NULL | |
| priority | INT | 默认 100 |
| enabled | BOOLEAN | |
| description | TEXT | |

### 6.3 `template_required_fields`

| 列 | 类型 |
|----|------|
| id | VARCHAR(36) PK |
| binding_id | VARCHAR(64) FK |
| field_key | VARCHAR(64) |
| field_label | VARCHAR(128) |
| field_type | VARCHAR(16) |
| required | BOOLEAN |
| default_value | VARCHAR(255) |
| sort_order | INT |

### 6.4 `business_object_reports`

| 列 | 类型 | 说明 |
|----|------|------|
| id | VARCHAR(36) PK | |
| entity_type | VARCHAR(64) | |
| entity_id | VARCHAR(64) | |
| template_id | VARCHAR(64) | |
| template_name | VARCHAR(128) | 反范式,便于显示 |
| binding_id | VARCHAR(64) NULL | |
| report_no | VARCHAR(64) NULL | |
| title | VARCHAR(255) | |
| file_format | VARCHAR(16) | html/pdf/docx/xlsx |
| file_id | VARCHAR(64) | MinIO 文件 ID |
| file_url | VARCHAR(512) | |
| file_size | INT | |
| operator_user | VARCHAR(64) | |
| status | VARCHAR(16) | rendered/archived/failed |
| error_message | TEXT | |
| rendered_at | DATETIME | |

### 6.5 业务表新增列 (v1.6)

为支持"业务表回写模板"模式,以下 6 表加列:

```sql
ALTER TABLE production_orders   ADD COLUMN report_template_id VARCHAR(64) NULL, ADD COLUMN last_report_at DATETIME NULL;
ALTER TABLE purchase_orders     ADD COLUMN report_template_id VARCHAR(64) NULL, ADD COLUMN last_report_at DATETIME NULL;
ALTER TABLE shipments           ADD COLUMN report_template_id VARCHAR(64) NULL, ADD COLUMN last_report_at DATETIME NULL;
ALTER TABLE goods_batches       ADD COLUMN report_template_id VARCHAR(64) NULL, ADD COLUMN last_report_at DATETIME NULL;
ALTER TABLE materials           ADD COLUMN report_template_id VARCHAR(64) NULL, ADD COLUMN last_report_at DATETIME NULL;
ALTER TABLE field_documents     ADD COLUMN report_template_id VARCHAR(64) NULL, ADD COLUMN last_report_at DATETIME NULL;
```

## 7. 软删除

- 所有业务主表 `deleted_at DATETIME NULL`
- GORM 自动加 `WHERE deleted_at IS NULL`
- 物理删除只允许在测试/迁移脚本中
