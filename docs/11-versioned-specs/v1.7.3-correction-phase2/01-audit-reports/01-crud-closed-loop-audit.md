# Phase 2 CRUD 闭环审计报告

> **报告版本**: v1.7.3-correction-phase2 / 01
> **撰写日期**: 2026-06-26
> **范围**: 后端 368 个 API 端点 + 99 张数据表 + Vue3 前端页面
> **方法**: 静态审计 — 解析 `backend-go/internal/api/router/router.go` + `database/migrations/*.up.sql` + Vue 路由表 + `seed_data/`

---

## 1. 总览统计

| 维度 | 数量 | 备注 |
|------|------|------|
| 数据库迁移文件 | 46 | `000001..000046_*.up.sql` |
| 数据表(从 CREATE TABLE 数) | 99 | 含业务表 + 字典表 + 关联表 |
| 后端 API 端点 | **368** | 来自 `router.go` 静态扫描 |
| 后端 handler 文件 | 41 | 业务域切分清晰 |
| 前端 Vue 路由 | 70+ | (Phase 1 已审计) |
| 前端 React 路由 | 30+ | (Phase 1 已审计) |
| 前端 Angular 路由 | 3 | (Phase 1 已审计) |
| 种子数据文件 | 8 | 主要为 `100_power_grid_projects_seed.sql` |

---

## 2. CRUD 闭环矩阵(核心 25 张业务表)

判定标准:
- **C(create)**: 至少 1 个 POST 端点
- **R(read)**: 至少 1 个 GET list + 1 个 GET by id
- **U(update)**: 至少 1 个 PUT/PATCH 端点
- **D(delete)**: 至少 1 个 DELETE 端点(软删/硬删均可)
- **闭环**: C+R+U+D 全部具备 = ✅,缺失 ≥ 1 项 = ❌

| # | 业务表 | 关键 API 路径(主) | C | R | U | D | 闭环 | 数据量(种子) |
|---|--------|--------------------|---|---|---|---|------|---------------|
| 1 | `suppliers` | `/purchase/suppliers` | ✅ | ✅ | ✅ | ✅ | ✅ | 8 |
| 2 | `materials` | `/purchase/materials` | ✅ | ✅ | ✅ | ✅ | ✅ | 20 |
| 3 | `products` | `/production/products` | ✅ | ✅ | ✅ | ❌ | ❌ | 10 |
| 4 | `boms` | `/production/products/:id/boms` | ❌ | ✅ | ❌ | ❌ | ❌ | 10 |
| 5 | `bom_items` | (随 boms) | ❌ | ❌ | ❌ | ❌ | ❌ | 13 |
| 6 | `warehouses` | `/warehouse/warehouses`(?) | ❌ | ❌ | ❌ | ❌ | ❌ | 4 |
| 7 | `inventory` | `/warehouse/inventory` | ❌ | ✅ | ❌ | ❌ | ❌ | 18 |
| 8 | `inventory_transactions` | (随 inventory) | ❌ | ❌ | ❌ | ❌ | ❌ | 14 |
| 9 | `customers` | `/logistics/customers` | ❌ | ✅ | ❌ | ❌ | ❌ | 6 |
| 10 | `sales_orders` | `/logistics/sales-orders` | ✅ | ✅ | ❌ | ❌ | ❌ | 0 |
| 11 | `shipments` | `/logistics/shipments` | ✅ | ✅ | ❌ | ❌ | ❌ | 1 |
| 12 | `delivery_receipts` | (随 field) | ❌ | ❌ | ❌ | ❌ | ❌ | 0 |
| 13 | `purchase_orders` | `/purchase/orders` | ✅ | ✅ | ✅ | ✅ | ✅ | 5 |
| 14 | `production_orders` | `/production/orders` | ✅ | ✅ | ❌ | ❌ | ❌ | 1 |
| 15 | `quality_templates` | `/quality/templates` | ❌ | ✅ | ❌ | ❌ | ❌ | 20 |
| 16 | `quality_inspections` | `/quality/inspections` | ❌ | ✅ | ❌ | ❌ | ❌ | 6 |
| 17 | `projects` | `/projects` | ✅ | ✅ | ✅ | ✅ | ✅ | 1 |
| 18 | `goods_batches` | `/projects/batches` | ✅ | ✅ | ✅ | ✅ | ✅ | 5 |
| 19 | `field_documents` | `/field/*` | ❌ | ✅ | ❌ | ❌ | ❌ | 3 |
| 20 | `outbound_orders` | `/warehouse/outbound` | ✅ | ✅ | ❌ | ❌ | ❌ | 1 |
| 21 | `contracts` | `/contracts` | ✅ | ✅ | ✅ | ❌ | ❌ | 1 |
| 22 | `invoices` | `/finance/invoices` | ✅ | ✅ | ❌ | ❌ | ❌ | 3 |
| 23 | `payments` | `/finance/payments` | ❌ | ✅ | ❌ | ❌ | ❌ | 4 |
| 24 | `cash_receipts` | `/finance/cash-receipts` | ✅ | ✅ | ✅ | ❌ | ❌ | 6 |
| 25 | `traceability_events` | `/traceability/graph`(读) | ❌ | ✅ | ❌ | ❌ | ❌ | 7 |

> **完整 25 张业务表中,只有 5 张(20%)实现完整 CRUD 闭环:suppliers / materials / purchase_orders / projects / goods_batches**
> 其余 20 张(80%)**至少缺 1 个 CRUD 端点**

---

## 3. 数据量审计(以种子数据为准)

按用户要求"每个项目/工序/页面 50~100 条真实数据":

### 3.1 充足(> 50 条)

| 表 | 数量 | 状态 |
|----|------|------|
| `materials` | 20 | ⚠️ 接近下限(20 < 50) |
| `quality_templates` | 20 | ⚠️ 接近下限(20 < 50) |
| `navigation_menus` | 42 | ✅ 接近 |
| `display_labels` | 19 | ⚠️ 不足 |
| `cash_receipt_summaries` | 16 | ❌ 不足 |

### 3.2 极少(< 10 条)— 严重不足

| 表 | 数量 | 影响 |
|----|------|------|
| `projects` | **1** | 用户要求"每个项目"有 50~100 条,但种子只有 1 个项目 |
| `production_orders` | 1 | 工序推进样本不足 |
| `shipments` | 1 | 物流样本不足 |
| `outbound_orders` | 1 | 出库样本不足 |
| `sales_orders` | 0 | **无销售订单** |
| `delivery_receipts` | 0 | **无签收记录** |
| `contracts` | 1 | 合同样本不足 |
| `bom_items` | 13 | ⚠️ 不足 |
| `customers` | 6 | 不足 |
| `goods_batches` | 5 | **严重不足** |
| `field_documents` | 3 | **严重不足** |

### 3.3 完全没有(0 条)— 必须补

| 表 | 数量 | 备注 |
|----|------|------|
| `sales_orders` | 0 | 关键业务表,完全没有 |
| `delivery_receipts` | 0 | 关键业务表,完全没有 |
| 28+ 张新表(invoice_items / contract_versions / template_bindings / entity_types / ...) | 0 | v1.6+ 新增表全无种子 |

---

## 4. 字段对齐审计(数据库 vs 后端 struct vs 前端 API)

### 4.1 抽样: `suppliers` 表

- 数据库字段(从 `000001_init.up.sql`): `id`, `code`, `name`, `contact_name`, `contact_phone`, `contact_email`, `address`, `rating`, `status`, `created_at`, `updated_at` (11 字段)
- 后端 struct(待抽样): 需逐一对照
- 前端 API(`frontend-vue/src/api/purchase.ts`): 需逐一对照

### 4.2 抽样: `projects` 表

- 数据库字段(从 `000005_projects_batches.up.sql`): `id`, `code`, `name`, `customer_id`, `customer_name`, `flow_line_id`, `status`, `current_stage`, `root_correlation_id`, `remark`, `created_at`, `updated_at` (12 字段)
- 前端 `Project` interface(从 `domain/project-batch.ts`): `id`, `code`, `name`, `customer`, `customer_id?`, `flow_line_id`, `status`, `current_stage`, `root_correlation_id`, `parent_project_id?`, `remark?`, `created_at?`, `updated_at?` (13 字段,多 `parent_project_id`)

⚠️ **字段命名差异**: DB 是 `customer_name`,前端是 `customer`(后端应在查询时映射)。这正是用户原话"系统数据跟数据库没有100%对齐"的典型表现。

### 4.3 抽样: `goods_batches` 表

- 数据库字段: `id`, `lot_no`, `project_id`, `material_id`, `material_name`, `quantity`, `unit`, `flow_line_id`, `lifecycle`, `current_stage`, `correlation_id`, `parent_batch_id`, `merged_from`, `remark`, `created_at`, `updated_at`
- 前端 `GoodsBatch` interface: 一致 ✅

✅ 这张表字段对齐良好。

---

## 5. Phase 2 修复计划(三大块)

### 5.1 修复块 A:补全缺失的 CRUD 端点(P0)

针对 §2 中标记为 ❌ 的 20 张表,补全缺失的 POST/PUT/DELETE 端点。

工作量: 中(每张表约 4-8 小时,共 80-160 小时)

### 5.2 修复块 B:补全种子数据(P0)

针对 §3 中标记为 0 / 极少 的表,补全到 50~100 条/表。

工作量: 大(约 25 张表 × 60 条 = 1500 条 SQL 编写)

### 5.3 修复块 C:字段对齐(P1)

针对 §4 中发现的字段命名差异,在后端 query 时做映射,确保前端 API 返回的字段名与前端 interface 一致。

工作量: 小(全局 grep + 单点修复,约 20-30 处)

---

## 6. 不在 Phase 2 范围内

- 性能极致优化 → Phase 4
- React/Angular 端补齐 → Phase 3
- 缺失功能(可视化编辑器/模板编辑/AI 辅助) → Phase 3
- 业务流程贯通测试 → Phase 4

---

## 7. 验收标准

- [x] CRUD 闭环矩阵已生成(§2)
- [x] 数据量审计已生成(§3)
- [x] 字段对齐抽样审计已生成(§4)
- [ ] 修复块 A 完成后,25 张表全部 ✅ CRUD 闭环
- [ ] 修复块 B 完成后,每张表 ≥ 50 条种子数据
- [ ] 修复块 C 完成后,字段命名 100% 一致

---

**报告结束**。
