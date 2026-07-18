# 04 数据模型设计

## 1. 设计原则

1. **可追溯**: 关键表加 `created_at` / `updated_at` / `created_by` / `updated_by`
2. **软删除**: 业务表一律 `deleted_at`
3. **业务编号唯一**: `xxx_no UNIQUE`
4. **UUID 主键**: 业务表 `VARCHAR(36)`,小表可自增
5. **JSON 字段**: 灵活扩展,反范式辅助字段
6. **状态外置**: 状态机定义在 service 层

## 2. 范式 vs 反范式

- 主表: 3NF
- 列表/详情 API 用到的展示字段: 反范式 (template_name, supplier_name …)
- 报告/导出: 同上,减少 JOIN

## 3. 关键表 (按 14 业务域)

### 3.1 采购

- `suppliers`: 供应商
- `materials`: 物料
- `purchase_orders`: 采购订单 (含 `report_template_id`, v1.6)
- `purchase_order_items`: 明细

### 3.2 生产

- `products`: 产品
- `boms`: BOM
- `bom_items`: BOM 明细
- `production_orders`: 生产订单 (含 `report_template_id`, v1.6)
- `production_processes`: 工序
- `production_reports`: 工序报工

### 3.3 质量

- `quality_templates`: 质检模板
- `quality_inspections`: 检验单 (用 `entity_type` 区分 IQC/IPQC/FQC/OQC)
- `quality_items`: 检验项
- `quality_results`: 检验结果

### 3.4 仓储

- `goods_batches`: 货物批次 (含 `report_template_id`, v1.6)
- `warehouse_inbound`: 入库单
- `warehouse_outbound`: 出库单
- `warehouse_stock`: 库存

### 3.5 物流

- `sales_orders`: 销售订单
- `shipments`: 发货单 (含 `report_template_id`, v1.6)
- `customers`: 客户

### 3.6 现场

- `field_documents`: 现场单据 (含 `report_template_id`, v1.6)

### 3.7 文档/财务

- `contracts`: 合同
- `contract_templates`: 合同模板
- `contract_signatures`: 签署
- `invoices`: 发票
- `invoice_templates`: 发票模板
- `payments`: 付款
- `customs_payments`: 海关付汇

### 3.8 模板与报告 (v1.5+1.6)

- `custom_templates`: 自定义模板
- `custom_template_versions`: 模板版本
- `quality_templates`: 质检模板
- `entity_types`: 实体类型字典 (v1.6 新)
- `template_bindings`: 业务-模板绑定 (v1.6 新)
- `template_required_fields`: 必填字段 (v1.6 新)
- `business_object_reports`: 报告历史 (v1.6 新)

### 3.9 基础

- `users`, `roles`, `permissions`, `user_roles`, `role_permissions`
- `work_scopes`
- `audit_logs`
- `system_settings`
- `traceability_events`
- `navigation_config`

## 4. v1.6 新表与字段

详见 `01-architecture/03-report-template-engine.md` §4 与 `02-development/03-data-model.md` §6。
