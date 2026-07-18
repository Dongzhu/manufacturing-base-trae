# v3.1 BOM 数据模型

## 1. 迁移文件清单

| 文件 | 作用 | 状态 |
| ---- | ---- | ---- |
| `000053_bom_v31_hardening.up.sql` | v3.1 表结构加固 | ✅ |
| `000054_bom_v31_performance_indexes.up.sql` | 性能索引 | ✅ |
| `000055_bom_items_keyset_index.up.sql` | Keyset 分页索引 | ✅ |

## 2. 关键索引

```sql
-- 000055: Keyset 分页专用索引
CREATE INDEX idx_bom_items_bom_created_id
  ON bom_items(bom_id, created_at DESC, id DESC);

-- 000054: 性能优化索引
CREATE INDEX idx_bom_items_bom_material
  ON bom_items(bom_id, material_id);

CREATE INDEX idx_bom_sync_rules_source_target
  ON bom_sync_rules(source_bom_id, target_bom_id);

CREATE INDEX idx_bom_change_notifications_bom_status
  ON bom_change_notifications(bom_id, status, created_at DESC);
```

## 3. 实体关系图（ER）

```
┌──────────────┐       ┌──────────────────┐
│   products   │1────∞│      boms        │∞────1┌──────────┐
│   (产品)     │       │ (BOM 主表)       │       │ projects │
└──────────────┘       │ bom_scope: ENUM  │       │ (项目)   │
                       └────────┬─────────┘       └──────────┘
                                │ 1
                                │
                                ▼ ∞
                       ┌──────────────────┐
                       │    bom_items     │
                       │  (BOM 物料项)    │
                       └────────┬─────────┘
                                │ ∞
                                ▼
┌──────────────────┐    ┌──────────────────┐
│  bom_versions    │∞──1│  bom_inheritances│
│  (版本快照)      │    │   (继承关系)     │
└──────────────────┘    └──────────────────┘

┌──────────────────┐    ┌──────────────────┐
│ bom_sync_rules   │    │ bom_item_substitutes│
│  (同步规则)      │    │   (替代件)        │
└──────────────────┘    └──────────────────┘

┌──────────────────────────┐    ┌──────────────────┐
│ bom_change_notifications │    │ bom_assemblies   │
│   (变更通知)             │    │  (组装关系)      │
└──────────────────────────┘    └──────────────────┘
```

## 4. 字段索引矩阵

| 表 | 常用查询 | 索引 |
| ---- | -------- | ---- |
| bom_items | WHERE bom_id = ? AND created_at < ? | idx_bom_items_bom_created_id |
| bom_items | WHERE bom_id = ? AND material_id = ? | idx_bom_items_bom_material |
| bom_sync_rules | WHERE source_bom_id = ? OR target_bom_id = ? | idx_bom_sync_rules_source_target |
| bom_change_notifications | WHERE bom_id = ? AND status = ? ORDER BY created_at | idx_bom_change_notifications_bom_status |
| bom_versions | WHERE bom_id = ? ORDER BY created_at DESC | idx_bom_versions_bom_created |
| bom_item_substitutes | WHERE bom_item_id = ? ORDER BY priority DESC | idx_bom_subs_item_priority |
| bom_inheritances | WHERE parent_bom_id = ? OR child_bom_id = ? | idx_bom_inh_parent_child |

## 5. 数据保留策略

| 表 | 保留期 | 归档策略 |
| ---- | ------ | -------- |
| boms | 永久 | 仅软删除 |
| bom_items | 永久 | 仅软删除 |
| bom_versions | 1 年 | 1 年后归档到 bom_versions_archive |
| bom_change_notifications | 90 天 | 已读后 90 天清理 |
| bom_sync_rules | 永久 | 仅软删除 |

## 6. 软删除与审计

- 所有 BOM 相关表包含 `deleted_at` 字段
- 软删除后保留数据 30 天，超期物理删除
- 关键操作（创建/更新/删除/同步）写入 `bom_audit_logs` 表
