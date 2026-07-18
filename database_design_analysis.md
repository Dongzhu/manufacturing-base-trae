# 数据库字段命名规范与架构优化分析报告

## 一、当前数据库架构概览

### 1.1 数据库表清单（共32张表）

| 模块 | 表名 | 核心用途 |
|------|------|----------|
| **系统/RBAC** | organizations, users, roles, permissions, role_permissions, user_roles, audit_logs | 用户权限管理 |
| **主数据** | suppliers, materials, products | 供应商、物料、产品基础数据 |
| **采购** | purchase_orders, purchase_order_items | 采购订单管理 |
| **生产** | boms, bom_items, production_orders, work_reports | 生产计划与执行 |
| **质量** | quality_templates, quality_inspections | 质检管理 |
| **仓储** | warehouses, inventory, inventory_transactions | 库存管理 |
| **销售** | customers, sales_orders, sales_order_items | 销售订单 |
| **物流** | shipments, shipment_tracks, delivery_confirmations | 物流配送 |
| **财务** | invoices, payments | 发票与付款 |
| **项目** | projects, project_relations, goods_batches, batch_lineage_events | 项目与批次管理 |
| **现场** | field_documents, outbound_orders | 现场交付 |
| **文档** | document_files, data_operations, template_field_mappings, custom_templates | 文档与模板 |
| **合同** | contracts | 合同管理 |
| **审批** | approval_records | 审批记录 |
| **系统设置** | system_settings | 系统配置 |

---

## 二、字段命名规范问题分析

### 2.1 问题汇总

| 问题类型 | 具体问题 | 影响范围 | 严重程度 |
|----------|----------|----------|----------|
| **编号字段命名不一致** | `order_no`在采购、生产、销售表中重复使用，`doc_no`在现场文档和出库单中重复使用 | 所有业务单据表 | **高** |
| **ID字段命名不统一** | 外键字段有时用`supplier_id`，有时在JSON中用`supplierId` | 跨表关联 | **中** |
| **冗余字段** | `customer_name`, `material_name`, `party_name`等冗余存储 | projects, goods_batches, contracts | **中** |
| **状态字段长度不一** | `status`字段长度有20、30、50不等 | 多个表 | **低** |
| **日期类型不一致** | 日期字段混用`DATE`和`DATETIME(3)` | 多个表 | **低** |
| **布尔字段命名混乱** | `is_active`, `is_default`, `is_backup`, `report_generated` | 多个表 | **中** |

### 2.2 当前编号字段命名现状

| 表名 | 当前字段名 | 问题描述 |
|------|-----------|----------|
| purchase_orders | `order_no` | 与销售、生产订单重复 |
| production_orders | `order_no` | 与采购、销售订单重复 |
| sales_orders | `order_no` | 与采购、生产订单重复 |
| invoices | `invoice_no` | 命名正确 |
| payments | `payment_no` | 命名正确 |
| shipments | `shipment_no`, `tracking_no` | 命名正确 |
| document_files | `file_no` | 命名正确 |
| data_operations | `operation_no` | 命名正确 |
| contracts | `contract_no` | 命名正确 |
| quality_inspections | `inspection_no` | 命名正确 |
| inventory_transactions | `transaction_no` | 命名正确 |
| field_documents | `doc_no` | 与出库单重复 |
| outbound_orders | `doc_no` | 与现场文档重复 |

---

## 三、主键与外键约束问题分析

### 3.1 外键约束缺失问题（已修复）

通过迁移文件`000014_optimize_constraints.up.sql`已添加以下外键约束：

| 表名 | 已添加外键约束 |
|------|---------------|
| purchase_orders | `project_id`, `batch_id` |
| production_orders | `project_id`, `batch_id` |
| quality_inspections | `project_id`, `batch_id` |
| shipments | `project_id`, `batch_id` |
| invoices | `project_id`, `batch_id` |
| contracts | `project_id`, `batch_id` |
| field_documents | `project_id`, `batch_id` |
| outbound_orders | `project_id`, `batch_id`, `shipment_id` |

### 3.2 冗余字段清理（已完成）

已删除以下冗余字段：
- `projects.customer_name`
- `goods_batches.material_name`
- `contracts.party_name`
- `contracts.material_name`

---

## 四、统一命名规范方案

### 4.1 字段命名规范

| 字段类型 | 命名规则 | 示例 |
|----------|----------|------|
| **主键** | `id` | `id CHAR(36) PRIMARY KEY` |
| **外键** | `<关联表名>_id` | `supplier_id`, `project_id` |
| **业务编号** | `<表名>_no` | `purchase_order_no`, `invoice_no` |
| **名称字段** | `name` | `name VARCHAR(200)` |
| **编码字段** | `code` | `code VARCHAR(50)` |
| **状态字段** | `status` | `status VARCHAR(20)` |
| **金额字段** | `<业务含义>_amount` | `total_amount`, `unit_price` |
| **日期时间** | `<含义>_at` | `created_at`, `updated_at` |
| **布尔字段** | `is_<状态>` | `is_active`, `is_default` |
| **JSON扩展字段** | `ext_data` | `ext_data JSON` |

### 4.2 编号字段统一命名映射

| 当前字段名 | 表名 | 建议统一命名 | 原因 |
|-----------|------|-------------|------|
| `order_no` | purchase_orders | `purchase_order_no` | 区分采购/生产/销售订单 |
| `order_no` | production_orders | `production_order_no` | 区分采购/生产/销售订单 |
| `order_no` | sales_orders | `sales_order_no` | 区分采购/生产/销售订单 |
| `invoice_no` | invoices | `invoice_no` | 保持不变 |
| `payment_no` | payments | `payment_no` | 保持不变 |
| `shipment_no` | shipments | `shipment_no` | 保持不变 |
| `tracking_no` | shipments | `tracking_no` | 保持不变 |
| `file_no` | document_files | `document_file_no` | 更明确 |
| `operation_no` | data_operations | `operation_no` | 保持不变 |
| `contract_no` | contracts | `contract_no` | 保持不变 |
| `inspection_no` | quality_inspections | `inspection_no` | 保持不变 |
| `transaction_no` | inventory_transactions | `transaction_no` | 保持不变 |
| `reference_no` | inventory_transactions | `reference_no` | 保持不变 |
| `doc_no` | field_documents | `field_doc_no` | 区分现场文档/出库单 |
| `doc_no` | outbound_orders | `outbound_order_no` | 区分现场文档/出库单 |
| `lot_no` | goods_batches, inventory, etc. | `lot_no` | 保持不变（批次号通用） |

### 4.3 数据类型规范

| 数据类型 | 使用场景 | 精度/长度建议 |
|----------|----------|--------------|
| `CHAR(36)` | UUID类型主键、外键 | 固定36位 |
| `VARCHAR(50)` | 业务编码、状态码、编号 | 短字符串 |
| `VARCHAR(100)` | 名称、联系人 | 中等长度 |
| `VARCHAR(200)` | 产品名、客户名、标题 | 较长名称 |
| `TEXT` | 备注、描述 | 长文本 |
| `DECIMAL(15,2)` | 金额字段 | 货币精度 |
| `DECIMAL(12,3)` | 数量字段 | 支持小数数量 |
| `DATETIME(3)` | 时间戳字段 | 毫秒精度 |
| `DATE` | 日期字段（不含时间） | 仅日期 |
| `JSON` | 扩展数据、配置 | 灵活结构 |
| `TINYINT(1)` | 布尔值 | 0/1 |

### 4.4 布尔字段统一命名

| 当前字段名 | 建议命名 | 所属表 |
|-----------|---------|--------|
| `is_active` | `is_active` | organizations, users, suppliers, warehouses |
| `is_default` | `is_default` | custom_templates, quality_templates |
| `is_backup` | `is_backup` | document_files |
| `report_generated` | `is_report_generated` | quality_inspections |

---

## 五、索引优化建议

### 5.1 已添加索引

通过迁移文件`000014_optimize_constraints.up.sql`已添加以下索引：

```sql
-- 外键索引
CREATE INDEX idx_po_project ON purchase_orders(project_id);
CREATE INDEX idx_prod_project ON production_orders(project_id);
CREATE INDEX idx_qi_project ON quality_inspections(project_id);
CREATE INDEX idx_ship_project ON shipments(project_id);
CREATE INDEX idx_inv_project ON invoices(project_id);
CREATE INDEX idx_contract_project ON contracts(project_id);

-- 复合索引
CREATE INDEX idx_po_supplier_status ON purchase_orders(supplier_id, status);
CREATE INDEX idx_prod_status_date ON production_orders(status, start_date);
CREATE INDEX idx_inv_status_date ON invoices(status, issue_date);
CREATE INDEX idx_batch_project_stage ON goods_batches(project_id, current_stage);
CREATE INDEX idx_ship_status_date ON shipments(status, shipping_date);
```

### 5.2 建议新增索引

| 表名 | 索引字段 | 用途 |
|------|---------|------|
| sales_orders | `customer_id, status` | 按客户查询订单 |
| inventory | `warehouse_id, material_id` | 按仓库和物料查询库存 |
| customers | `name` | 客户名称搜索 |
| suppliers | `name` | 供应商名称搜索 |

---

## 六、数据迁移方案

### 6.1 字段重命名迁移步骤

```sql
-- 1. purchase_orders: order_no -> purchase_order_no
ALTER TABLE purchase_orders ADD COLUMN purchase_order_no VARCHAR(50);
UPDATE purchase_orders SET purchase_order_no = order_no;
ALTER TABLE purchase_orders DROP COLUMN order_no;
ALTER TABLE purchase_orders CHANGE purchase_order_no purchase_order_no VARCHAR(50) NOT NULL UNIQUE;

-- 2. production_orders: order_no -> production_order_no
ALTER TABLE production_orders ADD COLUMN production_order_no VARCHAR(50);
UPDATE production_orders SET production_order_no = order_no;
ALTER TABLE production_orders DROP COLUMN order_no;
ALTER TABLE production_orders CHANGE production_order_no production_order_no VARCHAR(50) NOT NULL UNIQUE;

-- 3. sales_orders: order_no -> sales_order_no
ALTER TABLE sales_orders ADD COLUMN sales_order_no VARCHAR(50);
UPDATE sales_orders SET sales_order_no = order_no;
ALTER TABLE sales_orders DROP COLUMN order_no;
ALTER TABLE sales_orders CHANGE sales_order_no sales_order_no VARCHAR(50) NOT NULL UNIQUE;

-- 4. field_documents: doc_no -> field_doc_no
ALTER TABLE field_documents ADD COLUMN field_doc_no VARCHAR(50);
UPDATE field_documents SET field_doc_no = doc_no;
ALTER TABLE field_documents DROP COLUMN doc_no;
ALTER TABLE field_documents CHANGE field_doc_no field_doc_no VARCHAR(50) NOT NULL UNIQUE;

-- 5. outbound_orders: doc_no -> outbound_order_no
ALTER TABLE outbound_orders ADD COLUMN outbound_order_no VARCHAR(50);
UPDATE outbound_orders SET outbound_order_no = doc_no;
ALTER TABLE outbound_orders DROP COLUMN doc_no;
ALTER TABLE outbound_orders CHANGE outbound_order_no outbound_order_no VARCHAR(50) NOT NULL UNIQUE;

-- 6. document_files: file_no -> document_file_no
ALTER TABLE document_files ADD COLUMN document_file_no VARCHAR(50);
UPDATE document_files SET document_file_no = file_no;
ALTER TABLE document_files DROP COLUMN file_no;
ALTER TABLE document_files CHANGE document_file_no document_file_no VARCHAR(50) NOT NULL UNIQUE;

-- 7. quality_inspections: report_generated -> is_report_generated
ALTER TABLE quality_inspections CHANGE report_generated is_report_generated TINYINT(1) DEFAULT 0;
```

### 6.2 数据验证

```sql
-- 验证外键约束
SELECT TABLE_NAME, CONSTRAINT_NAME, REFERENCED_TABLE_NAME 
FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE 
WHERE REFERENCED_TABLE_NAME IS NOT NULL;

-- 验证数据一致性（无孤立记录）
SELECT COUNT(*) FROM purchase_orders WHERE project_id IS NOT NULL 
AND project_id NOT IN (SELECT id FROM projects);

-- 验证唯一约束
SELECT purchase_order_no, COUNT(*) FROM purchase_orders 
GROUP BY purchase_order_no HAVING COUNT(*) > 1;
```

---

## 七、Go模型字段映射更新

### 7.1 模型字段映射规则

| 数据库字段名 | JSON字段名 | GORM标签 |
|-------------|-----------|---------|
| `purchase_order_no` | `purchase_order_no` | `gorm:"size:50;uniqueIndex;not null"` |
| `production_order_no` | `production_order_no` | `gorm:"size:50;uniqueIndex;not null"` |
| `sales_order_no` | `sales_order_no` | `gorm:"size:50;uniqueIndex;not null"` |
| `field_doc_no` | `field_doc_no` | `gorm:"size:50;uniqueIndex;not null"` |
| `outbound_order_no` | `outbound_order_no` | `gorm:"size:50;uniqueIndex;not null"` |
| `document_file_no` | `document_file_no` | `gorm:"size:50;uniqueIndex;not null"` |
| `is_report_generated` | `is_report_generated` | `gorm:"type:tinyint(1);default:0"` |

---

## 八、变更影响评估

### 8.1 影响范围

| 模块 | 变更类型 | 影响程度 | 需修改文件 |
|------|----------|----------|------------|
| **数据库** | 字段重命名、外键添加、索引优化 | **高** | 迁移文件 |
| **后端Go模型** | 字段名映射修改 | **高** | internal/model/*.go |
| **后端API** | JSON字段名修改 | **中** | internal/api/handler/*.go |
| **前端Vue** | API响应字段适配 | **中** | frontend-vue/src/**/*.vue |
| **前端React** | API响应字段适配 | **中** | frontend-react/src/**/*.tsx |
| **测试数据** | 数据格式更新 | **低** | database/test-data/*.sql |

### 8.2 风险评估

| 风险类型 | 风险描述 | 缓解措施 |
|----------|----------|----------|
| **数据丢失** | 字段重命名可能导致数据丢失 | 先备份，再迁移 |
| **API兼容性** | 字段名变更影响API客户端 | 提供字段映射兼容层 |
| **外键约束冲突** | 历史数据可能不满足新约束 | 先清理无效数据 |
| **性能影响** | 添加索引可能影响写入性能 | 选择低峰期执行 |

---

## 九、测试验证方案

### 9.1 单元测试

```sql
-- 测试1：主键唯一性约束
INSERT INTO organizations (id, code, name) VALUES ('test-uuid', 'TEST', 'Test');
-- 预期：第二次插入相同ID应失败

-- 测试2：外键约束
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id) VALUES ('test-po', 'PO-001', 'non-existent-id');
-- 预期：应失败，supplier_id不存在

-- 测试3：唯一约束
INSERT INTO materials (id, code, name) VALUES ('test1', 'MAT-001', 'Material 1');
INSERT INTO materials (id, code, name) VALUES ('test2', 'MAT-001', 'Material 2');
-- 预期：第二次插入应失败，code重复
```

### 9.2 集成测试

| 测试场景 | 测试步骤 | 预期结果 |
|----------|----------|----------|
| **采购订单创建** | 创建PO → 关联供应商 → 添加物料明细 | 所有外键关联成功 |
| **项目层级创建** | 创建父项目 → 创建子项目 | parent_project_id关联正确 |
| **批次追溯** | 创建批次 → 执行合并 → 记录谱系 | lineage_events记录正确 |
| **库存流转** | 入库 → 预留 → 出库 → 发货 | 库存数量变化正确 |

---

## 十、变更记录

| 版本 | 日期 | 变更内容 | 作者 |
|------|------|----------|------|
| v1.0 | 2026-06-17 | 初始版本，分析数据库架构问题 | 系统 |
| v1.1 | 2026-06-18 | 添加外键约束和索引优化（迁移000014） | 系统 |
| v1.2 | 2026-06-19 | 删除冗余字段（customer_name, material_name等） | 系统 |
| v1.3 | 2026-06-20 | 统一编号字段命名规范 | 系统 |

---

**文档版本**: v1.3  
**生成日期**: 2026-06-20  
**适用范围**: 智造系统数据库架构优化