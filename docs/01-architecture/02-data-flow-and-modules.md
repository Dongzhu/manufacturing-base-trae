# 02 模块依赖与数据流

## 1. 模块依赖图

```mermaid
graph LR
  subgraph 基础
    A[auth/user/role]
  end
  subgraph 主数据
    B[material/supplier/customer]
    C[project/batch/product/bom]
  end
  subgraph 业务
    D[purchase_order]
    E[production_order]
    F[quality]
    G[shipment]
    H[warehouse]
    I[field_record]
  end
  subgraph 文档
    J[contract]
    K[invoice]
  end
  subgraph 模板
    L[custom_templates]
    M[template_bindings]
    N[business_object_reports]
  end
  subgraph 追溯
    O[traceability_events]
  end

  A --> B & C & D & E & F & G & H & I & J & K
  B --> D
  C --> E
  D --> E
  D --> F
  E --> F
  E --> H
  F --> G
  H --> G
  G --> I
  J --> K
  L --> M
  M --> N
  D & E & F & G & H & I -.读取.-> M
  M -.落库.-> N
  D & E & F & G & H & I -.状态变更.-> O
```

## 2. 关键数据流

### 2.1 采购→生产→质量 主流

```
[采购订单创建]
   └─→ purchase_orders (state=draft)
        └─→ 审批 → state=approved
             └─→ 生成 material_in_plan
                  └─→ [生产订单] production_orders.state=in_plan
                       └─→ [工序开工] 写 traceability_events
                            └─→ [报工] 更新 production_orders.state=in_progress
                                 └─→ [质检 IPQC] quality_inspections.result=pass
                                      └─→ [入库] warehouse_inbound
                                           └─→ [生产完成] state=completed
```

### 2.2 模板解析与生成流 (v1.6 新)

```
[详情页加载] 业务实体(PO/Production/Quality/...)
   ↓
[useEntityReport 触发 onPreview/onGenerate]
   ↓
POST /template-bindings/resolve  (entity_type + context)
   ├─→ 查 template_bindings (按 entity_type + project_id/category/status/customer_id)
   │     命中 → 选 priority 最高、enabled=true 的 binding
   ├─→ 未命中 binding → 查 custom_templates.is_default=true
   └─→ 仍未命中 → 查业务表 report_template_id 字段 (兜底)
   ↓
返回 ResolveResult { template_id, match_source, rule_snapshot }
   ↓
[DataLoader] 按 entity_type 加载业务表数据 → map[string]any
   ↓
[Template.RenderAdvanced]  html/template + FuncMap 渲染
   ↓
[BindingRender] 落库 business_object_reports (html 模式) 或 转发 Python 报告服务
   ↓
返回 { html, report_id, match_source }
```

### 2.3 追溯事件流

```
业务状态机驱动
   ↓
[Go service]
   ├─→ 写 traceability_events (id, entity_type, entity_id, event_type, from_state, to_state, payload)
   ├─→ 写 entity 业务表 (state, last_event_id)
   └─→ (可选) 推 Kafka topic
         ↓
      [消费者] 投影到 ES/BI
```

## 3. 跨域调用规范

- **禁止直接读写他域的内部表**: 跨域必须经 `service/<context>/xxx_service.go` 提供的服务方法
- **跨域通过事件**: 业务关键状态变更必须发 `traceability_events`
- **批量调用**: 不允许前端 N+1,后端提供聚合接口
- **缓存策略**: 字典类 (entity_types, system_settings) 5 分钟 Redis 缓存 + 主动失效

## 4. 性能基线

| 接口类型 | P99 目标 | 备注 |
|----------|----------|------|
| 列表 (分页 20) | < 300ms | 含索引 |
| 详情 | < 200ms | 单实体 + 关联 |
| 创建/更新 | < 500ms | 单事务 |
| 模板渲染 | < 1s | html/template |
| 版式报告 (Python) | < 5s | 200ms 内页 |

## 5. 关键索引

| 表 | 索引 |
|----|------|
| purchase_orders | `(project_id, state)`, `(supplier_id, state)`, `doc_no UNIQUE` |
| production_orders | `(project_id, state)`, `(product_id, state)`, `doc_no UNIQUE` |
| quality_inspections | `(entity_type, entity_id)`, `(inspector_id, inspected_at)` |
| custom_templates | `(entity_type, status)`, `(is_default, status)` |
| template_bindings | `(entity_type, project_id, category, status, enabled)` |
| business_object_reports | `(entity_type, entity_id, rendered_at DESC)` |
| traceability_events | `(entity_type, entity_id, occurred_at DESC)`, `(event_type, occurred_at)` |
