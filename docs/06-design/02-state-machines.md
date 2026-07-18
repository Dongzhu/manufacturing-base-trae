# 02 状态机

> 14 业务域, 30+ 状态机

## 1. 通用规则

- 状态字段: `state` (枚举) 或 `status` (VARCHAR)
- 转换函数: `XXXService.Transition(ctx, entity, from, to)`
- 转换前: 校验前置条件 + 写 `traceability_events`
- 转换失败: 抛 `apperr.CodeConflict`

## 2. 主要状态机

### 2.1 采购订单

```
draft → submitted → approved → received → completed
            ↓           ↓
         rejected   cancelled
            ↓
         (退回到 draft 或 cancel)
```

### 2.2 生产订单

```
draft → in_plan → in_progress → completed
              ↓          ↓
           on_hold   cancelled
              ↑
        (可恢复)
```

### 2.3 质量检验

```
pending → in_progress → passed
                    ↓
                  failed
                    ↓
              (返工后 → pending)
```

### 2.4 入库单

```
draft → confirmed → received
   ↓        ↓
cancel  cancel
```

### 2.5 出库单

```
draft → confirmed → dispatched → signed
   ↓        ↓           ↓
cancel  cancel     (退回到 confirmed)
```

### 2.6 销售订单

```
draft → confirmed → shipped → signed → closed
   ↓        ↓
cancel  cancel
```

### 2.7 现场单据

```
draft → in_progress → signed → archived
   ↓        ↓           ↓
cancel  cancel     (退回到 signed)
```

### 2.8 合同

```
draft → reviewing → approved → signed → archived
            ↓           ↓
         rejected   cancelled
```

### 2.9 发票

```
draft → issued → certified → paid
   ↓       ↓         ↓
cancel  cancel    (退回到 issued)
```

### 2.10 模板 (v1.5+)

```
draft → active → deprecated
            ↓         ↓
        archived (终态)
```

## 3. 转换矩阵 (示例)

purchase_order.transitions:

```yaml
draft → submitted:
  pre: items.length > 0, supplier_id != null
submitted → approved:
  pre: current_user.has_role('manager')
  post: inventory.update_plan()
approved → received:
  trigger: warehouse_inbound.approved
received → completed:
  pre: all items received
```

## 4. 退回到历史状态

仅允许有限场景:

- rejected → draft (合同/订单)
- signed → confirmed (出库/现场)
- completed → in_progress (生产/检验) — **不推荐**

不允许:

- archived → 任何
- cancelled → 任何 (业务取消即终态)

## 5. 转换事件

每次转换写:

```json
{
  "event_type": "purchase_order.state.changed",
  "from_state": "submitted",
  "to_state": "approved",
  "operator": "U0001",
  "occurred_at": "2026-06-21T10:30:00Z",
  "payload": { "comment": "审批通过" }
}
```
