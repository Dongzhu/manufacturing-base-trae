# 三级BOM数据模型设计文档

## 1. 概述

本文档描述三级BOM系统的数据模型设计，包括实体关系、表结构定义、索引策略和关联关系。

## 2. ER图（文字描述）

```
┌─────────────────┐     ┌──────────────────────┐     ┌─────────────────────┐
│    projects      │     │        boms          │     │   bom_inheritances   │
│─────────────────│     │──────────────────────│     │─────────────────────│
│ id (PK)          │────▶│ project_id (FK)      │     │ id (PK)              │
│ name             │     │ batch_id (FK)        │     │ parent_bom_id (FK)   │
│ code             │     │ product_id (FK)      │     │ child_bom_id (FK)    │
└─────────────────┘     │ bom_scope            │     │ inheritance_type     │
                        │ bom_no               │     │ override_rules       │
┌─────────────────┐     │ version              │     └─────────────────────┘
│  goods_batches   │     │ status               │
│─────────────────│     │ correlation_id       │     ┌─────────────────────┐
│ id (PK)          │────▶│ is_active            │     │   bom_audit_logs     │
│ project_id (FK)  │     └──────────┬───────────┘     │─────────────────────│
│ lot_no           │               │                  │ id (PK)              │
└─────────────────┘               │                  │ entity_type          │
                                   │                  │ entity_id (FK→boms)  │
┌─────────────────┐               │                  │ action               │
│    products      │               │                  │ field_name           │
│─────────────────│               │                  │ old_value            │
│ id (PK)          │───────────────┘                  │ new_value            │
│ name             │                                  │ changed_by           │
│ code             │                                  │ changed_at           │
└─────────────────┘                                  │ change_reason        │
                                                     │ bom_scope            │
                                                     │ project_id           │
                                                     │ batch_id             │
                                                     └─────────────────────┘

┌──────────────────────┐     ┌──────────────────────┐
│   bom_sync_rules      │     │ bom_change_notifications│
│──────────────────────│     │──────────────────────│
│ id (PK)              │     │ id (PK)              │
│ source_bom_id (FK)   │     │ bom_id (FK)          │
│ target_bom_id (FK)   │     │ bom_scope            │
│ sync_strategy        │     │ change_type          │
│ conflict_rule        │     │ severity             │
│ is_active            │     │ status               │
│ sync_retry_count     │     │ old_value            │
│ sync_last_error      │     │ new_value            │
│ sync_next_retry_at   │     │ changed_by           │
└──────────────────────┘     └──────────────────────┘
```

## 3. 核心表结构

### 3.1 bom_audit_logs（审计日志表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | VARCHAR(20) | PK | 主键，UUID |
| entity_type | VARCHAR(50) | NOT NULL | 实体类型：bom, bom_item, bom_override, bom_inheritance, bom_assembly |
| entity_id | VARCHAR(20) | NOT NULL | 实体ID |
| action | VARCHAR(20) | NOT NULL | 操作类型：create, update, delete |
| field_name | VARCHAR(100) | | 变更字段名 |
| old_value | TEXT | | 变更前值（JSON） |
| new_value | TEXT | | 变更后值（JSON） |
| changed_by | VARCHAR(36) | | 操作人ID |
| changed_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 变更时间 |
| change_reason | VARCHAR(255) | | 变更原因 |
| bom_scope | VARCHAR(20) | | BOM层级：project, batch, product |
| project_id | VARCHAR(20) | | 关联项目ID |
| batch_id | VARCHAR(20) | | 关联批次ID |

### 3.2 boms 表（增强索引）

在原有表结构基础上，新增以下多维度复合索引：

| 索引名 | 字段 | 用途 |
|--------|------|------|
| idx_boms_scope_project | (bom_scope, project_id) | 按层级+项目快速查询 |
| idx_boms_scope_batch | (bom_scope, batch_id) | 按层级+批次快速查询 |
| idx_boms_scope_product | (bom_scope, product_id) | 按层级+产品快速查询 |
| idx_boms_correlation | (correlation_id) | 关联ID查询 |
| idx_boms_project_batch | (project_id, batch_id) | 项目+批次关联查询 |

### 3.3 bom_sync_rules 表（增强字段）

新增同步重试相关字段：

| 字段 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| sync_retry_count | INT | 0 | 同步重试次数 |
| sync_last_error | TEXT | | 最后一次同步错误信息 |
| sync_next_retry_at | DATETIME | | 下次重试时间 |

## 4. 数据关联关系

### 4.1 三级BOM层级关联

```
项目级BOM (bom_scope=project)
  │  project_id → projects.id
  │
  ▼ (通过 bom_inheritances: parent_bom_id → child_bom_id)
批次级BOM (bom_scope=batch)
  │  project_id → projects.id
  │  batch_id → goods_batches.id
  │
  ▼ (通过 bom_inheritances: parent_bom_id → child_bom_id)
产品级BOM (bom_scope=product)
  │  project_id → projects.id（从父BOM继承）
  │  batch_id → goods_batches.id（从父BOM继承）
  │  product_id → products.id
```

### 4.2 关键标识关联

- **项目ID (project_id)**: 贯穿三级BOM，实现项目维度数据聚合
- **批次号 (batch_id)**: 批次级和产品级BOM携带，支持批次追溯
- **产品编码 (product_id)**: 产品级BOM独有，关联产品主数据
- **物料编码 (material_id)**: BOM物料项关联物料主数据
- **关联ID (correlation_id)**: 跨层级BOM关联标识

## 5. 审计日志索引设计

| 索引名 | 字段 | 用途 |
|--------|------|------|
| idx_entity | (entity_type, entity_id) | 按实体类型+ID快速查询变更历史 |
| idx_changed_at | (changed_at) | 按时间范围查询 |
| idx_changed_by | (changed_by) | 按操作人查询 |
| idx_bom_scope | (bom_scope) | 按BOM层级筛选 |
| idx_project_id | (project_id) | 按项目筛选 |
| idx_batch_id | (batch_id) | 按批次筛选 |

## 6. 数据一致性保障

### 6.1 事务保障
- 所有BOM创建/更新/删除操作在GORM事务中执行
- 审计日志记录与业务操作在同一事务中（或事务后非阻塞记录）

### 6.2 上下文继承
- 产品级BOM创建时自动从父BOM继承 `project_id` 和 `batch_id`
- 确保反向追溯链路完整

### 6.3 缓存失效
- 所有变更操作后调用 `invalidateProductionCache` 保证缓存一致性
- 缓存键前缀: `production:*`