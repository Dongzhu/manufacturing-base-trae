# Phase 2 修复块 A 验证报告 (v2)

> 生成时间: 2026-06-27 06:55:06
> 范围: 25 张核心业务表 CRUD 闭环

## 1. 统计

- 后端路由: 361 method × 254 path
- 数据库迁移表: 99 张
- 前端 API 函数: 310 个

## 2. CRUD 矩阵

| # | 表 | 路径 | C | R | U | D | DB | 前端函数数 | 闭环 | 备注 |
|---|---|------|---|---|---|---|----|--------|------|------|
| 1 | `suppliers` | `/purchase/suppliers` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 2 | `materials` | `/purchase/materials` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 3 | `products` | `/production/products` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 4 | `boms` | `/production/boms` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 5 | `bom_items` | `N/A` | - | - | - | - | Y | 0 | N/A | 随 boms 嵌套 |
| 6 | `warehouses` | `/warehouse/warehouses` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 7 | `inventory` | `/warehouse/inventory` | - | Y | - | - | Y | 0 | R-only | 只读,数据由事务触发(POST /warehouse/receipt /issue /transfer) |
| 8 | `inventory_transactions` | `/warehouse/transactions` | - | Y | - | - | Y | 0 | R-only | 只读,事务流水 |
| 9 | `customers` | `/logistics/customers` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 10 | `sales_orders` | `/logistics/sales-orders` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 11 | `shipments` | `/logistics/shipments` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 12 | `delivery_receipts` | `/logistics/receipts` | Y | Y | - | - | Y | 0 | R-only | 只读+void,创建由 /logistics/shipments/:id/confirm 触发 |
| 13 | `purchase_orders` | `/purchase/orders` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 14 | `production_orders` | `/production/orders` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 15 | `quality_templates` | `/quality/templates` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 16 | `quality_inspections` | `/quality/inspections` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 17 | `projects` | `/projects` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 18 | `goods_batches` | `/projects/batches` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 19 | `field_documents` | `/field/:module` | Y | Y | Y | Y | Y | 0 | CRUD | CRUD 完整,PUT/DELETE 在 :module/:id |
| 20 | `outbound_orders` | `/warehouse/outbound` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 21 | `contracts` | `/contracts` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 22 | `invoices` | `/finance/invoices` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 23 | `payments` | `/finance/payments` | - | Y | - | - | Y | 0 | R-only | 只读,通过 /finance/invoices/:id/pay 等触发 |
| 24 | `cash_receipts` | `/finance/cash-receipts` | Y | Y | Y | Y | Y | 1 | CRUD | - |
| 25 | `traceability_events` | `/traceability/graph` | - | - | - | - | Y | 1 | R-only | 事件追加式,通过 /traceability/* 触发,无直接 CRUD |

## 3. 汇总

- 完全 CRUD 闭环: **19 张**
- 只读 (R-only): **5 张**
- 部分缺失: **0 张**
- 不适用: **1 张**

