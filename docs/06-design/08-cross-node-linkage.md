# 08 交叉节点与联动

## 1. 联动场景

| 源 | 触发 | 目标 |
|----|------|------|
| PO approved | → | 物料备货计划 |
| 物料到货 IQC PASS | → | warehouse_inbound 自动确认 |
| PPO completed | → | goods_batch 创建 |
| 发货签收 | → | 现场交付单据 |
| 现场安装完成 | → | asset 登记 |
| 现场签收 | → | sales_order 关闭 |
| 客户验收 | → | contract.close |
| 付款到账 | → | invoice.paid |

## 2. 实现方式

- **同步 (内联)**: 业务事务内直接调下游 service
  - 例: PPO 完成 → 创建 goods_batch
- **事件 (异步)**: 发 traceability_events,消费者处理
  - 例: 发货签收 → 通知销售

## 3. 联动的幂等性

- 所有联动必须幂等
- 通过 `(source_type, source_id, target_type, target_id)` 唯一键
- 重复消费跳过

## 4. 失败处理

- 内联失败 → 业务回滚
- 异步失败 → 重试 3 次 → 死信 → 人工

## 5. 配置化

`cross_node_rules` 表 (v2.0 规划):

```sql
rule_id, source_event, target_action, enabled
```

运维可灵活启停联动,无需改代码。

## 6. 监控

- `cross_node_lag`: 联动延迟 P99
- `cross_node_failures`: 失败数
- 失败率 > 1% 告警
