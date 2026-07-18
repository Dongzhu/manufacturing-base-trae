# v3.1 三级 BOM 架构设计

## 1. 概述

BOM 系统从单层平铺升级为三级（项目级 / 批次级 / 产品级）分层管理。
每级 BOM 都是一个完整的物料清单，但通过 `bom_level` 字段区分，并通过关系表表达级间联系。

## 2. 层级模型

```
产品级 BOM（product）        ← 标准化基线，跨项目共享
   │  继承
   ▼
项目级 BOM（project）        ← 项目内可调整
   │  引用
   ▼
批次级 BOM（batch）          ← 批次内临时变更
```

### 2.1 各级职责

| 层级 | 创建时机 | 修改频率 | 作用范围 | 典型场景 |
| ---- | -------- | -------- | -------- | -------- |
| 产品级 | 产品定型 | 低 | 跨项目共享 | 标准化配方、基础物料清单 |
| 项目级 | 项目启动 | 中 | 单项目 | 项目特定的物料调整 |
| 批次级 | 批次开始 | 高 | 单批次 | 临时替代料、缺料调整 |

### 2.2 关系类型

| 关系 | 说明 | 用途 |
| ---- | ---- | ---- |
| 继承（inheritance） | 子 BOM 继承父 BOM 全部物料 | 产品级 → 项目级 |
| 组装（assembly） | BOM 包含其他 BOM 作为组件 | 子件复用 |
| 覆盖（override） | 子 BOM 覆盖父 BOM 中特定物料 | 局部调整 |

## 3. 数据模型

### 3.1 核心表

#### `boms`（BOM 主表）

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| id | UUID | 主键 |
| bom_no | VARCHAR(64) | BOM 编号（业务唯一） |
| bom_scope | ENUM('project','batch','product') | BOM 层级 |
| product_id | UUID | 关联产品 |
| project_id | UUID | 关联项目（仅 project/batch 级） |
| batch_id | UUID | 关联批次（仅 batch 级） |
| version | VARCHAR(32) | 当前版本号 |
| status | VARCHAR(16) | draft / active / archived |
| is_active | BOOLEAN | 是否激活 |
| remark | TEXT | 备注 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |
| created_by | UUID | 创建人 |

#### `bom_items`（BOM 物料项）

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| id | UUID | 主键 |
| bom_id | UUID | 所属 BOM |
| material_id | UUID | 物料 ID |
| quantity | DECIMAL(18,4) | 数量 |
| unit | VARCHAR(16) | 单位 |
| unit_price | DECIMAL(18,4) | 单价 |
| position_no | VARCHAR(32) | 位置编号 |
| is_key_part | BOOLEAN | 是否关键件 |
| level | INT | 层级 |
| created_at | TIMESTAMP | 创建时间（Keyset 用） |

### 3.2 关系表

#### `bom_inheritances`（继承关系）

```sql
CREATE TABLE bom_inheritances (
  id UUID PRIMARY KEY,
  parent_bom_id UUID NOT NULL,
  child_bom_id UUID NOT NULL,
  inherit_type VARCHAR(16) NOT NULL, -- full / partial
  created_at TIMESTAMP DEFAULT NOW()
);
```

#### `bom_assemblies`（组装关系）

```sql
CREATE TABLE bom_assemblies (
  id UUID PRIMARY KEY,
  assembly_bom_id UUID NOT NULL,
  component_bom_id UUID NOT NULL,
  quantity DECIMAL(18,4) DEFAULT 1,
  sort_order INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT NOW()
);
```

#### `bom_overrides`（覆盖关系）

```sql
CREATE TABLE bom_overrides (
  id UUID PRIMARY KEY,
  parent_bom_id UUID NOT NULL,
  child_bom_id UUID NOT NULL,
  material_id UUID NOT NULL,
  field VARCHAR(32) NOT NULL,
  override_value JSONB,
  created_at TIMESTAMP DEFAULT NOW()
);
```

### 3.3 业务表

#### `bom_sync_rules`（同步规则）

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| id | UUID | 主键 |
| source_bom_id | UUID | 源 BOM |
| target_bom_id | UUID | 目标 BOM |
| strategy | VARCHAR(16) | source_wins / target_wins / manual |
| enabled | BOOLEAN | 是否启用 |
| last_sync_at | TIMESTAMP | 上次同步时间 |
| created_at | TIMESTAMP | 创建时间 |

#### `bom_change_notifications`（变更通知）

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| id | UUID | 主键 |
| bom_id | UUID | 关联 BOM |
| change_type | VARCHAR(32) | update / create / delete / sync |
| message | TEXT | 通知内容 |
| status | VARCHAR(16) | unread / read / acked |
| created_at | TIMESTAMP | 创建时间 |

#### `bom_versions`（版本快照）

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| id | UUID | 主键 |
| bom_id | UUID | 所属 BOM |
| version | VARCHAR(32) | 版本号 |
| change_note | TEXT | 变更说明 |
| snapshot_data | JSONB | 完整快照 |
| change_summary | JSONB | 变更摘要 |
| created_at | TIMESTAMP | 创建时间 |
| created_by | UUID | 创建人 |

#### `bom_item_substitutes`（替代件）

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| id | UUID | 主键 |
| bom_item_id | UUID | 原物料项 |
| substitute_material_id | UUID | 替代物料 |
| priority | INT | 优先级（1-100） |
| match_score | DECIMAL(5,2) | 匹配度 |
| reason | TEXT | 替代原因 |
| created_at | TIMESTAMP | 创建时间 |

#### `bom_config_templates`（组态模板）

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| id | UUID | 主键 |
| name | VARCHAR(64) | 模板名称 |
| scope | VARCHAR(16) | 适用层级 |
| rules | JSONB | 规则定义 |
| created_at | TIMESTAMP | 创建时间 |

## 4. API 设计

### 4.1 RESTful 端点

```
# CRUD
POST   /api/v1/bom-scope/project            # 创建项目级 BOM
POST   /api/v1/bom-scope/batch              # 创建批次级 BOM
POST   /api/v1/bom-scope/product            # 创建产品级 BOM
GET    /api/v1/bom-scope/list?scope=...     # 列表（支持三级过滤）
GET    /api/v1/bom-scope/:id                # 详情

# 物料项
POST   /api/v1/bom-scope/:bom_id/items/batch   # 批量创建
PUT    /api/v1/bom-scope/items/batch           # 批量更新
DELETE /api/v1/bom-scope/items/batch           # 批量删除
GET    /api/v1/bom-scope/:bom_id/items         # 列表
GET    /api/v1/bom-scope/items-keyset          # Keyset 分页

# 校验
GET    /api/v1/bom-scope/validate/:bom_id        # 综合校验
GET    /api/v1/bom-scope/consistency/:bom_id     # 跨层级一致性

# 同步
POST   /api/v1/bom-scope/sync-rules              # 创建规则
GET    /api/v1/bom-scope/sync-rules              # 列出规则
POST   /api/v1/bom-scope/sync-rules/:id/execute  # 手动执行
GET    /api/v1/bom-scope/notifications           # 变更通知

# 组态
POST   /api/v1/bom-scope/templates               # 创建模板
GET    /api/v1/bom-scope/templates               # 列出模板
POST   /api/v1/bom-scope/templates/:id/apply      # 应用模板

# 版本
GET    /api/v1/bom-scope/versions/:bom_id        # 版本列表
POST   /api/v1/bom-scope/versions/:bom_id/snapshot  # 创建快照
POST   /api/v1/bom-scope/versions/compare         # 对比
POST   /api/v1/bom-scope/versions/rollback        # 回滚

# 替代件
POST   /api/v1/bom-scope/items/:id/substitutes   # 添加
DELETE /api/v1/bom-scope/substitutes/:id         # 删除
GET    /api/v1/bom-scope/items/:id/substitutes   # 列表
GET    /api/v1/bom-scope/substitutes/suggest     # 智能推荐

# 优化
GET    /api/v1/bom-scope/optimize/:bom_id        # 优化建议

# 关系
GET    /api/v1/bom-scope/relations/:bom_id       # BOM 关系

# 导入导出
POST   /api/v1/bom-scope/items/import            # 导入 Excel
GET    /api/v1/bom-scope/items/export            # 导出 Excel
```

## 5. 缓存策略

### 5.1 缓存 key 设计

| 缓存 key | 数据 | TTL |
| -------- | ---- | --- |
| `bom:versions:{bom_id}` | 版本列表 | 5min |
| `bom:optimize:{bom_id}` | 优化建议 | 5min |
| `bom:relations:{bom_id}` | 关系数据 | 5min |
| `bom:tree:{bom_id}` | BOM 树 | 5min |
| `bom:subs:suggest:{material_id}:{qty}` | 替代件推荐 | 5min |

### 5.2 失效机制

```go
func (s *Service) InvalidateBOMExtended(ctx, bomID, materialID) {
    keys := []string{
        fmt.Sprintf("bom:versions:%s", bomID),
        fmt.Sprintf("bom:optimize:%s", bomID),
        fmt.Sprintf("bom:relations:%s", bomID),
        fmt.Sprintf("bom:tree:%s", bomID),
    }
    if !materialID.IsEmpty() {
        keys = append(keys, fmt.Sprintf("bom:subs:suggest:%s:*", materialID))
    }
    s.cache.InvalidatePrefixes(ctx, keys...)
}
```

## 6. 性能策略

| 场景 | 策略 | 期望效果 |
| ---- | ---- | -------- |
| 大数据量列表 | Keyset 分页 | O(log N) 替代 O(N) |
| 热点读 | Redis 缓存 | 命中率 78% |
| 大批量写入 | 分批 + 乐观锁 | 1000 条 < 3s |
| 同步重试 | 指数退避 | 3 次失败后转人工 |

## 7. 错误处理

| 错误码 | 含义 | 处理 |
| ------ | ---- | ---- |
| 400 | 请求参数无效 | 直接返回 |
| 401 | 未授权 | 跳转登录 |
| 403 | 无权限 | 提示 |
| 404 | 资源不存在 | 提示 |
| 409 | 版本冲突（乐观锁） | 提示用户刷新 |
| 422 | 业务校验失败 | 返回详细 issues |
| 500 | 内部错误 | 记录日志 + 提示 |
