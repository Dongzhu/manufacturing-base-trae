# Phase 2 修复块 B 种子数据验证报告

> 生成时间: 2026-06-27 09:00:48
> 范围: database/seed_data/ 下所有 .sql 文件

## 1. 扫描结果

- 表数: 45
- 行数: 886

## 2. FK 闭环矩阵

| 上游 | 下游 | FK 字段 | 下游行数 | 断裂 |
|------|------|---------|---------|------|
| `sales_orders` | `invoices` | `reference_id` | 35 | 0 |
| `sales_orders` | `shipments` | `sales_order_id` | 38 | 1 |
| `sales_orders` | `delivery_receipts` | `sales_order_id` | 30 | 0 |
| `invoices` | `payments` | `invoice_id` | 30 | 0 |
| `shipments` | `delivery_receipts` | `shipment_id` | 30 | 0 |
| `shipments` | `shipment_tracks` | `shipment_id` | 53 | 0 |
| `projects` | `goods_batches` | `project_id` | 30 | 0 |
| `boms` | `bom_items` | `bom_id` | 35 | 0 |
| `customers` | `sales_orders` | `customer_id` | 31 | 0 |
## 3. 金额闭环

- 销售订单金额 vs 累计发票(>30% 异常): 8 个
- 发票金额 vs 付款金额(>5% 异常): 4 个

## 4. 时间闭环

- 时间倒序的发运单: 0

## 5. 数量闭环

- 数量闭环已建(深度校验跳过)
