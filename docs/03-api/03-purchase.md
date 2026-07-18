# 03 采购订单 API

| Method | Path | 说明 |
|--------|------|------|
| GET | `/purchase/orders` | 列表, `?project_id=&supplier_id=&state=&date_from=&date_to=&search=` |
| GET | `/purchase/orders/:id` | 详情 |
| POST | `/purchase/orders` | 创建 |
| PUT | `/purchase/orders/:id` | 更新 (仅 draft) |
| DELETE | `/purchase/orders/:id` | 删除 (仅 draft) |
| POST | `/purchase/orders/:id/submit` | 提交审批 |
| POST | `/purchase/orders/:id/approve` | 审批通过 |
| POST | `/purchase/orders/:id/reject` | 审批拒绝, body `{reason}` |
| POST | `/purchase/orders/:id/cancel` | 取消 |
| GET | `/purchase/orders/:id/items` | 明细 |
| PUT | `/purchase/orders/:id/items` | 改明细 |
| GET | `/purchase/orders/:id/inbound` | 关联入库单 |
| GET | `/purchase/orders/:id/reports` | 关联报告 (binding 模式用) |
| POST | `/purchase/orders/:id/report-template` | 设置 `report_template_id` (回写模式用) |
| GET | `/purchase/orders/:id/preview-report` | 触发 binding 预览 (前端友好) |
| GET | `/purchase/orders/:id/generate-report` | 触发 binding 生成 (前端友好) |

## Schema: PurchaseOrder

```yaml
PurchaseOrder:
  type: object
  properties:
    id: { type: string }
    order_no: { type: string }
    project_id: { type: string }
    supplier_id: { type: string }
    state: { type: string, enum: [draft, submitted, approved, rejected, received, completed, cancelled] }
    total_amount: { type: number }
    currency: { type: string }
    expected_date: { type: string, format: date }
    remarks: { type: string }
    report_template_id: { type: string, description: "v1.6: 业务表回写模板" }
    last_report_at: { type: string, format: date-time }
    items:
      type: array
      items: { $ref: '#/components/schemas/PurchaseOrderItem' }
    created_at: { type: string, format: date-time }
    updated_at: { type: string, format: date-time }
```

## 状态机

```
draft → submitted → approved → received → completed
                       ↓
                    rejected → draft (or cancel)
                  cancelled (from any)
```
