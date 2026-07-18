# 数据记录补全与 ID/单号合规检查计划

## 一、现状分析

### 1.1 测试数据现状（已完成）
`test_data_to_run.sql` 已覆盖所有核心业务表：
| 模块 | 表名 | 数据量 | 状态 |
|------|------|--------|------|
| 项目 | projects | 3 | ✅ |
| 批次 | goods_batches | 5 | ✅ |
| 现场记录 | field_documents | 21 (签收7+安装7+验收7+资产7) | ✅ |
| 采购 | purchase_orders + items | 4 + 8 | ✅ |
| 生产 | production_orders + work_reports | 5 + 4 | ✅ |
| 销售 | sales_orders + items | 3 + 3 | ✅ |
| 合同 | contracts | 6 | ✅ |
| 发货 | shipments + tracks | 3 + 10 | ✅ |
| 签收 | delivery_receipts | 2 | ✅ |
| 发票 | invoices + items | 3 + 3 | ✅ |
| 付款 | payments | 3 | ✅ |
| 出库 | outbound_orders | 3 | ✅ |
| 质检 | quality_inspections | 4 | ✅ |
| 库存 | inventory_transactions | 6 | ✅ |
| BOM | boms + subsystems + items + routes | 5 + 3 + 9 + 3 | ✅ |

### 1.2 ID/单号格式规范

| 实体 | ID 前缀 | 格式示例 | 单号前缀 | 单号格式示例 |
|------|---------|----------|----------|-------------|
| 项目 | PRJ | PRJ260101a1b2 | PROJ- | PROJ-2026-001 |
| 批次 | BAT | BAT260115g7h8 | LOT- | LOT-2026-0115-A |
| 采购单 | PO | PO260110a1b2 | PO | PO202601100001 |
| 生产单 | MO | MO260115a1b2 | MO | MO202601150001 |
| 销售单 | SO | SO260120a1b2 | SO | SO202601200001 |
| 合同 | CT | CT260110a1b2 | PC/SC | PC202601100001 |
| 发货单 | SHP | SHP260122a1b2 | SHP | SHP202601220001 |
| 签收回单 | DR | DR260124a1b2 | DR | DR202601240001 |
| 发票 | INV | INV260125a1b2 | INV | INV202601250001 |
| 付款单 | PAY | PAY260130a1b2 | PAY | PAY202601300001 |
| 出库单 | OO | OO260122a1b2 | OB | OB202601220001 |
| 质检单 | QI | QI260120a1b2 | QI | QI202601200001 |
| 库存流水 | IT | IT260120a1b2 | IT | IT202601200001 |
| BOM | BOM | BOM260115a1b2 | BOM- | BOM-20260115-001 |
| 现场记录 | FD | FD260120q7r8 | DR/INS/ACC/AST | 按模块区分 |

### 1.3 前端 `formatLinkCode` 使用情况

**已合规（使用 formatLinkCode 短码显示）的详情页：**
- ✅ `ContractDetailView.vue` — `formatLinkCode(contract.correlation_id)`
- ✅ `FieldRecordDetailView.vue` — `formatLinkCode(record.correlation_id)`
- ✅ `OutboundDetailView.vue` — `formatLinkCode(order.correlation_id)`
- ✅ `PurchaseOrderDetailView.vue` — `formatLinkCode(order.correlation_id)`
- ✅ `InvoiceDetailView.vue` — `formatLinkCode(invoice.correlation_id)`
- ✅ `ProjectDetailView.vue` — `formatLinkCode(project.root_correlation_id)`
- ✅ `BatchDetailView.vue` — `formatLinkCode(batch.correlation_id)`

**未合规（直接显示原始 UUID）的详情页：**
- ❌ `ProductionOrderDetailView.vue` (L187) — `{{ order.correlation_id }}` 直接显示 36 位 UUID
- ❌ `BOMDetailView.vue` (L65-66) — `{{ bom.id }}` 和 `{{ bom.product_id }}` 直接显示原始 ID

**无 correlation_id 显示字段（无需修改）：**
- `SalesOrderDetailView.vue` — 无 correlation_id 展示字段
- `DeliveryReceiptDetailView.vue` — correlation_id 仅用于跳转追溯，不在描述列表中展示
- `ShipmentDetailView.vue` — 同上
- `InspectionDetailView.vue` — 同上
- `CashReceiptDetailView.vue` — 无 correlation_id
- `ProductDetailView.vue` — 无 correlation_id

## 二、实施方案

### 阶段 1：修复前端 ID 显示不合规问题

#### 1.1 修复 `ProductionOrderDetailView.vue`
- **文件**：`frontend-vue/src/views/production/ProductionOrderDetailView.vue`
- **问题**：第 187 行直接显示 `{{ order.correlation_id }}`，显示 36 位 UUID
- **修复**：
  1. 添加 `import { formatLinkCode } from '@/config/displayLabels'`
  2. 将 `{{ order.correlation_id }}` 改为 `{{ formatLinkCode(order.correlation_id) }}`

#### 1.2 修复 `BOMDetailView.vue`
- **文件**：`frontend-vue/src/views/production/BOMDetailView.vue`
- **问题**：第 65-66 行直接显示 `{{ bom.id }}` 和 `{{ bom.product_id }}`
- **修复**：
  1. 添加 `import { formatLinkCode } from '@/config/displayLabels'`
  2. 将 `BOM ID` 标签改为 `BOM 编码`，值改为 `{{ formatLinkCode(bom.id) }}`
  3. 将 `产品ID` 标签改为 `产品编码`，值改为 `{{ formatLinkCode(bom.product_id) }}`
  4. 增加 `bom.bom_no` 显示（单号字段更直观）

#### 1.3 补充 `SalesOrderDetailView.vue` 链路标识显示
- **文件**：`frontend-vue/src/views/logistics/SalesOrderDetailView.vue`
- **问题**：销售订单详情页缺少链路标识展示
- **修复**：先读取文件确认其描述列表中是否有 correlation_id 字段，若无则评估是否需要添加

#### 1.4 补充 `DeliveryReceiptDetailView.vue` 链路标识显示
- **文件**：`frontend-vue/src/views/logistics/DeliveryReceiptDetailView.vue`
- **问题**：签收详情页描述列表中未展示链路标识
- **修复**：在签收信息 NDescriptions 中添加链路标识行，使用 `formatLinkCode`

#### 1.5 补充 `ShipmentDetailView.vue` 链路标识显示
- **文件**：`frontend-vue/src/views/logistics/ShipmentDetailView.vue`
- **问题**：发货详情页描述列表中未展示链路标识
- **修复**：在基本信息 NDescriptions 中添加链路标识行

#### 1.6 补充 `InspectionDetailView.vue` 链路标识显示
- **文件**：`frontend-vue/src/views/quality/InspectionDetailView.vue`
- **问题**：质检详情页无独立描述列表展示链路标识
- **修复**：评估是否需要在检验数据卡片中添加链路标识行

### 阶段 2：加载测试数据并验证

1. 执行 `go run cmd/loadtestdata/main.go` 加载测试数据
2. 重启后端服务
3. 逐页访问前端各详情页，验证：
   - 所有 ID 字段以 8 位短码显示
   - 所有单号字段完整显示（不截断）
   - 链路标识统一使用 `formatLinkCode` 格式化

### 阶段 3：检查列表页 ID/单号显示

检查各列表页的 NDataTable 列定义，确认：
- ID 列是否使用短码或隐藏
- 单号列显示完整单号
- 链路标识列使用 `LinkageSummaryChip` 组件

## 三、关键文件清单

| 文件 | 操作 |
|------|------|
| `frontend-vue/src/views/production/ProductionOrderDetailView.vue` | 修改：添加 formatLinkCode |
| `frontend-vue/src/views/production/BOMDetailView.vue` | 修改：添加 formatLinkCode，优化 ID 显示 |
| `frontend-vue/src/views/logistics/SalesOrderDetailView.vue` | 检查/补充链路标识 |
| `frontend-vue/src/views/logistics/DeliveryReceiptDetailView.vue` | 检查/补充链路标识 |
| `frontend-vue/src/views/logistics/ShipmentDetailView.vue` | 检查/补充链路标识 |
| `frontend-vue/src/views/quality/InspectionDetailView.vue` | 检查/补充链路标识 |
| `backend-go/database/test_data_to_run.sql` | 已补全，无需修改 |

## 四、验证步骤

1. 执行 `go run cmd/loadtestdata/main.go` 加载新测试数据
2. 重启后端服务
3. 逐页访问前端，截图验证各模块数据展示
4. 检查 ID/单号字段是否合规显示：
   - 详情页链路标识 → 8 位短码
   - 详情页单号 → 完整单号
   - 列表页 ID 列 → 短码或隐藏
   - 列表页单号列 → 完整单号
