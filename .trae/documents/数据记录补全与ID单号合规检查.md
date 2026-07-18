# 数据记录补全与 ID/单号合规检查

## Context

当前系统数据库中仅有基础种子数据（供应商/物料/产品/客户/仓库/质检模板）和少量 SQL 测试数据（3 个项目、5 个批次、24 个现场单据）。**核心业务环节（采购/生产/销售/合同/发票/付款/发货/出库/质检）完全缺少测试数据**，导致前端各模块页面展示为空或不完整。同时，ID 和单号字段在不同实体间存在命名和格式不一致的问题。

## 现状分析

### ID 体系
| 实体 | ID 格式 | 长度 | 示例 |
|------|---------|------|------|
| Project | `PRJ` + YYMMDD + 4hex | 12 | `PRJ260101a1b2` |
| GoodsBatch | `BAT` + YYMMDD + 4hex | 12 | `BAT260115g7h8` |
| Material | `MAT` + YYMMDD + 4hex | 12 | `MAT260101a1b2` |
| Supplier | 手动设定 | 可变 | `SUP-001` |
| Customer | 手动设定 | 可变 | `CUST-001` |
| Product | 手动设定 | 可变 | `PROD-001` |
| CorrelationID | UUID v4 | 36 | `c1234567-...` |

### 单号体系
| 实体 | 字段名 | 格式 | 前缀 |
|------|--------|------|------|
| PurchaseOrder | `order_no` | `PO` + yyyyMMdd + 4位 | PO |
| ProductionOrder | `order_no` | `MO` + yyyyMMdd + 4位 | MO |
| SalesOrder | `order_no` | `SO` + yyyyMMdd + 4位 | SO |
| Contract | `contract_no` | 类型前缀 + yyyyMMdd + 4位 | PC/SC/SV/IN/AC/FW/FC |
| Invoice | `invoice_no` | 自定义前缀 + yyyyMMdd + 4位 | 按类型 |
| Payment | `payment_no` | `PAY` + yyyyMMdd + 4位 | PAY |
| Shipment | `shipment_no` | `SHP` + yyyyMMdd + 4位 | SHP |
| DeliveryReceipt | `receipt_no` | `DR` + yyyyMMdd + 4位 | DR |
| OutboundOrder | `outbound_order_no` | `OB` + yyyyMMdd + 4位 | OB |
| QualityInspection | `inspection_no` | `QI` + yyyyMMdd + 4位 | QI |
| FieldDocument | `field_doc_no` | 模块前缀 + yyyyMMdd + 4位 | DR/INS/ACC/AST |
| CashReceipt | `receipt_no` | `CR` + yyyyMMdd + 4位 | CR |

### 数据缺口
- **3 个项目** 各有不同流程线（standard/direct-ship/service-only），但只有现场单据，缺少采购/生产/销售/合同/发票/付款/发货/出库/质检记录
- **Dashboard 显示** 采购订单 13、生产工单 1 等数据来自 E2E 测试项目 `PRJ-CHAIN-01`，非 SQL 测试数据
- **Project.customer_name** 字段在测试数据中未填充

## 实施方案

### 第一步：补全 SQL 测试数据

在 `backend-go/database/test_data_to_run.sql` 末尾追加以下实体的测试数据，覆盖 3 个项目的全链路环节：

**1. 采购订单 + 明细**（每个项目 1-2 单）
- PurchaseOrder: 关联 supplier_id, project_id, batch_id, correlation_id
- PurchaseOrderItem: 关联 order_id, material_id

**2. 生产工单 + 报工**（standard 流程项目）
- ProductionOrder: 关联 product_id, project_id, batch_id
- WorkReport: 关联 order_id

**3. 销售订单 + 明细**（每个项目 1 单）
- SalesOrder: 关联 customer_id, project_id, batch_id
- SalesOrderItem: 关联 order_id, product_id

**4. 合同**（每个项目 1-2 份，覆盖采购/销售类型）
- Contract: 关联 project_id, batch_id, correlation_id

**5. 质检记录**（来料检 + 成品检）
- QualityInspection: 关联 project_id, batch_id, template_id

**6. 发货单 + 轨迹**（direct-ship/standard 项目）
- Shipment: 关联 sales_order_id, project_id, batch_id
- ShipmentTrack: 关联 shipment_id

**7. 出库单**
- OutboundOrder: 关联 project_id, batch_id, material_id

**8. 发票 + 明细**（每个项目 1 张）
- Invoice: 关联 project_id, batch_id, customer_id
- InvoiceItem: 关联 invoice_id

**9. 付款单**
- Payment: 关联 invoice_id

**10. 收付款单**
- CashReceipt: 关联 project_id, batch_id

所有数据使用与现有测试数据一致的 ID 格式（`PRJ`/`BAT` 等短 ID + 日期 + 随机），correlation_id 复用项目已有的 UUID。

### 第二步：检查并统一前端 ID/单号显示

逐页检查以下视图，确保 ID 和单号字段显示合规、简洁：

| 页面 | 检查项 |
|------|--------|
| 项目列表 | code 显示格式、customer_name 是否填充 |
| 项目详情 | root_correlation_id 短码格式、批次 lot_no |
| 批次详情 | correlation_id 显示、关联单据编号 |
| 采购订单列表/详情 | order_no 格式、supplier 名称关联 |
| 生产工单列表/详情 | order_no 格式、product 名称关联 |
| 销售订单列表/详情 | order_no 格式、customer 名称关联 |
| 合同管理 | contract_no 格式、类型标签 |
| 发票管理 | invoice_no 格式、金额显示 |
| 收付款 | receipt_no/payment_no 格式 |
| 物流发货 | shipment_no、tracking_no 格式 |
| 质检记录 | inspection_no 格式、结果标签 |
| 仓储库存 | lot_no、transaction_no 格式 |
| Dashboard | 各环节计数是否准确 |

**统一规则：**
- 列表页：显示业务单号（order_no/contract_no/invoice_no 等），不显示内部 ID
- 详情页：业务单号为主，内部 ID 仅在「技术信息」区域小字显示
- 关联跳转：通过业务单号或 code 展示，点击跳转到对应详情
- correlation_id：使用 `formatLinkCode()` 缩短显示（前 8 位大写）

### 第三步：验证

1. 执行 `go run cmd/loadtestdata/main.go` 加载新测试数据
2. 重启后端服务
3. 逐页访问前端，截图验证各模块数据展示
4. 检查 ID/单号字段是否合规显示

## 关键文件

- `backend-go/database/test_data_to_run.sql` — 追加测试数据
- `backend-go/internal/model/models.go` — 参考实体字段
- `backend-go/internal/model/extended.go` — 参考实体字段
- `backend-go/internal/model/logistics_finance.go` — 参考实体字段
- `backend-go/internal/model/contracts.go` — 参考实体字段
- `frontend-vue/src/views/` — 各模块视图组件
- `frontend-vue/src/config/displayLabels.ts` — `formatLinkCode` 函数
- `frontend-vue/src/domain/project-batch.ts` — TypeScript 类型定义
