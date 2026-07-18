# 03 追溯体系与状态机

## 1. 核心表: traceability_events

```sql
CREATE TABLE traceability_events (
  id VARCHAR(36) PRIMARY KEY,
  event_type VARCHAR(64) NOT NULL,        -- purchase_order.state.changed
  entity_type VARCHAR(64) NOT NULL,        -- purchase_order
  entity_id VARCHAR(64) NOT NULL,
  from_state VARCHAR(32),
  to_state VARCHAR(32),
  operator_user VARCHAR(64),
  payload JSON,
  occurred_at DATETIME(3) NOT NULL,
  KEY idx_entity (entity_type, entity_id, occurred_at),
  KEY idx_type_time (event_type, occurred_at)
);
```

## 2. 写事件

```go
func (s *Service) Transition(ctx context.Context, po *PurchaseOrder, to string, op string, comment string) error {
    from := po.State
    if !validTransitions[from][to] {
        return apperr.New(apperr.CodeConflict, fmt.Sprintf("invalid %s → %s", from, to))
    }
    po.State = to
    if err := s.db.WithContext(ctx).Save(po).Error; err != nil {
        return err
    }
    return s.db.Create(&TraceabilityEvent{
        ID: uuid.NewString(),
        EventType: "purchase_order.state.changed",
        EntityType: "purchase_order",
        EntityID: po.ID,
        FromState: from,
        ToState: to,
        OperatorUser: op,
        Payload: datatypes.JSON(fmt.Sprintf(`{"comment":%q}`, comment)),
        OccurredAt: time.Now(),
    }).Error
}
```

## 3. 查询 API

| Method | Path | 说明 |
|--------|------|------|
| GET | `/trace/timeline/:type/:id` | 单实体时间线 |
| GET | `/trace/forward/:type/:id` | 正向追溯 (这条往下游走了什么) |
| GET | `/trace/backward/:type/:id` | 反向追溯 (这批从哪来) |
| GET | `/trace/graph/:type/:id` | 完整图 |
| GET | `/trace/entity/:type/:id` | 单实体当前状态 |

## 4. 跨实体追溯

物料 → PO → 收货 → 批次 → PPO → 工序 → 检验 → 入库 → 发货 → 现场 → 资产

通过 `entity_id + entity_type` 在 `traceability_events` 中串起整条链。

## 5. 性能

- 事件表是 append-only
- 7 天前的事件可压缩到月表 (`traceability_events_2026_06`)
- 关键查询走覆盖索引 `(entity_type, entity_id, occurred_at DESC)`
