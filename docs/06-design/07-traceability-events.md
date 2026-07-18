# 07 追溯事件设计

## 1. 事件结构

```json
{
  "id": "evt-xxx",
  "event_type": "purchase_order.state.changed",
  "entity_type": "purchase_order",
  "entity_id": "PO-2026-0001",
  "from_state": "submitted",
  "to_state": "approved",
  "operator_user": "U0001",
  "payload": { "comment": "审批通过" },
  "occurred_at": "2026-06-21T10:30:00Z"
}
```

## 2. 事件类型

| 命名规范 | 例 |
|----------|------|
| `<entity_type>.state.changed` | purchase_order.state.changed |
| `<entity_type>.created` | production_order.created |
| `<entity_type>.attachment.added` | contract.attachment.added |

## 3. 写入策略

- 同步写: 业务事务内 `INSERT traceability_events`
- 不允许: 异步写 (避免丢失)
- 异常: 写失败回滚业务事务

## 4. 查询

```sql
-- 单实体时间线
SELECT * FROM traceability_events
WHERE entity_type = ? AND entity_id = ?
ORDER BY occurred_at DESC;

-- 跨实体血缘
WITH RECURSIVE chain AS (
  SELECT * FROM traceability_events WHERE entity_id = ?
  UNION
  SELECT e.* FROM traceability_events e
  JOIN chain c ON e.entity_id = c.payload->>'source_id'
)
SELECT * FROM chain;
```

## 5. 归档

- 7 天内: 在线表
- 7-90 天: 月表 (partition)
- 90 天+: 冷归档 (OSS, 压缩)

## 6. 消费者 (规划)

- 投影到 ES (追溯图全文检索)
- 投影到 BI (实时指标)
- 推 Kafka 通知
