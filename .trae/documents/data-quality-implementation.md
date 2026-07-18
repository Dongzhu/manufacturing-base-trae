# 数据质量检查与修正 - 实施计划

## 摘要

对制造业管理系统执行全面数据质量治理，包括：统一ID格式为短ID（12字符）、全量重建数据库、前端去Mock化、CRUD测试验证。

## 当前状态分析

### 数据库Schema不一致
- `init-database.sql` 中系统表（organizations, users, roles等）已用 `VARCHAR(20)`
- 业务表（suppliers, materials, purchase_orders等30+张表）仍用 `CHAR(36)`
- 迁移脚本 `000022_optimize_id_format.up.sql` 已将运行时DB改为 `VARCHAR(20)`，但初始脚本未同步

### 初始数据使用UUID
- `init-database.sql` 中的INSERT语句使用UUID格式（如 `550e8400-e29b-41d4-a716-446655440001`）
- 需改为短ID格式（如 `SUP2607060A1B2`）

### 前端Mock数据
- `frontend-vue/src/api/demo/` 包含完整演示模式（adapter.ts, mode.ts, store.ts, projects-store.ts）
- `request.ts` 中demo adapter优先于真实API
- 需完全移除，确保所有请求走真实后端

## 实施步骤

### 步骤1：更新 `init-database.sql` - 业务表ID字段类型

将所有业务表的 `CHAR(36)` 改为 `VARCHAR(20)`，包括：
- 主键ID字段
- 外键引用字段（如 supplier_id, material_id, project_id 等）
- **注意**：用户引用字段（created_by, approved_by, inspector_id, uploaded_by, reported_by）保持 `CHAR(36)` 因为users表已用VARCHAR(20)但引用关系需一致

**具体修改的表**（约30张）：
suppliers, materials, purchase_orders, purchase_order_items, traceability_events, custom_templates, products, boms, bom_items, production_orders, work_reports, quality_templates, quality_inspections, warehouses, inventory, inventory_transactions, customers, sales_orders, sales_order_items, shipments, shipment_tracks, delivery_confirmations, invoices, payments, document_files, data_operations, template_field_mappings, projects, goods_batches, batch_lineage_events, field_documents, outbound_orders, project_relations, contracts, approval_records, system_settings

### 步骤2：更新 `init-database.sql` - 初始数据改为短ID

将INSERT语句中的UUID替换为短ID格式：

| 原UUID | 新短ID | 说明 |
|--------|--------|------|
| 00000000-0000-0000-0000-000000000001 (org) | ORG260101000001 | 默认组织 |
| 00000000-0000-0000-0000-000000000001 (user) | USR260101000001 | admin用户 |
| 00000000-0000-0000-0000-000000000002 (role) | ROL260101000001 | admin角色 |
| 00000000-0000-0000-0000-000000000003 (role) | ROL260101000002 | user角色 |
| 00000000-0000-0000-0000-000000000004-0011 (perms) | PEM260101000001-008 | 权限 |
| 550e8400-...0001-0003 (suppliers) | SUP260101000001-003 | 供应商 |
| 550e8400-...0004-0008 (materials) | MAT260101000001-005 | 物料 |
| 10000000-...0004-0008 (materials) | MAT260101000006-010 | 物料 |
| 550e8400-...0009-0010 (products) | PRD260101000001-002 | 产品 |
| 550e8400-...0011-0013 (warehouses) | WH2601010000001-003 | 仓库 |
| 550e8400-...0014-0015 (customers) | CUS260101000001-002 | 客户 |
| 550e8400-...0016-0027 (settings) | SET260101000001-012 | 系统设置 |
| 550e8400-...0028-0029 (templates) | QTP260101000001-002 | 质检模板 |

### 步骤3：创建完整测试数据脚本

创建 `database/seed_data/050_unified_test_data.sql`：
- 使用短ID格式
- 包含10个完整项目的业务链路数据
- 覆盖所有业务表
- 确保外键关联正确

### 步骤4：前端去Mock化

1. 删除 `frontend-vue/src/api/demo/` 整个目录
2. 更新 `frontend-vue/src/api/request.ts`：
   - 移除 demo adapter 导入和逻辑
   - 移除 backend availability check
   - 简化为直接调用真实API
3. 搜索并清理所有 demo 相关引用

### 步骤5：后端数据模型验证

1. 确认 `model.ID` 类型为 `string`（已是）
2. 确认所有service使用 `idgen.GenerateByModule()` 生成ID
3. 确认 `validate.go` 中的前缀映射覆盖所有模块

### 步骤6：自动化检查工具

创建 `backend-go/cmd/data-quality/` 工具：
- `main.go` - 入口，执行所有检查
- 检查ID格式合规性
- 检查外键关联完整性
- 检查必填字段
- 生成数据质量报告

### 步骤7：CRUD测试

1. 运行现有测试套件
2. 补充缺失的测试用例
3. 验证所有CRUD操作正确性

## 关键文件清单

### 需修改的文件
1. `database/init-database.sql` - 更新ID字段类型和初始数据
2. `frontend-vue/src/api/request.ts` - 移除demo逻辑
3. `frontend-vue/src/api/demo/` - 整个目录删除

### 需创建的文件
1. `database/seed_data/050_unified_test_data.sql` - 统一测试数据
2. `backend-go/cmd/data-quality/main.go` - 数据质量检查工具

### 已确认正确的文件
1. `backend-go/internal/pkg/idgen/idgen.go` - ID生成逻辑正确
2. `backend-go/internal/pkg/idgen/validate.go` - ID验证规则正确
3. `backend-go/internal/model/types.go` - ID类型为string
4. `database/migrations/000022_optimize_id_format.up.sql` - 迁移脚本正确

## 验证方案

1. **Schema验证**：重建数据库后检查所有表的ID字段类型
2. **数据验证**：运行数据质量检查工具
3. **功能验证**：启动前后端，测试关键业务流程
4. **CRUD验证**：运行测试套件

## 验收标准

- ID格式合规率：100%
- 外键关联完整率：100%
- 必填字段完整率：100%
- 前端无Mock数据
- 所有CRUD测试通过
