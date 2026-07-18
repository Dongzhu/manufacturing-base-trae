# 三级BOM同步机制说明文档

## 1. 概述

三级BOM同步机制用于在项目级→批次级→产品级BOM之间保持数据一致性。支持增量同步和全量同步两种模式，具备失败重试和异常告警功能。

## 2. 同步架构

```
┌──────────────┐     ┌──────────────────┐     ┌──────────────┐
│  源BOM (source)│────▶│  BOMSyncEngine   │────▶│ 目标BOM (target)│
│  (父级BOM)    │     │  - 差异检测      │     │  (子级BOM)    │
└──────────────┘     │  - 冲突解决      │     └──────────────┘
                     │  - 物料同步      │
                     │  - 通知生成      │
                     └────────┬─────────┘
                              │
                     ┌────────▼─────────┐
                     │  bom_sync_rules   │
                     │  - 同步策略      │
                     │  - 冲突规则      │
                     │  - 重试状态      │
                     └──────────────────┘
```

## 3. 同步流程图

```
开始
  │
  ▼
加载同步规则 (bom_sync_rules)
  │
  ├── 规则已禁用? ──▶ 返回错误
  │
  ▼
加载源BOM物料项 (sourceItems)
加载目标BOM物料项 (targetItems)
  │
  ▼
构建索引 (material_id → BOMItem)
  │
  ├── 源中存在, 目标不存在 ──▶ 新增到目标
  │
  ├── 双方都存在 ──▶ 冲突检测
  │     │
  │     ├── source_wins ──▶ 用源覆盖目标
  │     ├── target_wins ──▶ 保留目标
  │     └── manual ──▶ 数量差异>1%时更新
  │
  ├── 目标中存在, 源不存在 (仅全量同步) ──▶ 从目标删除
  │
  ▼
记录同步时间, 生成变更通知
  │
  ▼
记录追溯事件 (BOM_SYNC_EXECUTED)
  │
  ▼
返回 SyncResult
```

## 4. 同步策略

### 4.1 增量同步 (incremental)
- 仅同步新增和变更的物料项
- 不删除目标中源没有的物料项
- 适合频繁更新的场景

### 4.2 全量同步 (full)
- 新增、更新、删除全部执行
- 目标BOM与源BOM完全一致
- 适合版本对齐场景

## 5. 冲突解决规则

| 规则 | 行为 | 适用场景 |
|------|------|---------|
| `source_wins` | 源始终覆盖目标 | 上级BOM变更必须向下传递 |
| `target_wins` | 目标保留不变 | 下级BOM允许独立定制 |
| `manual` | 数量差异>1%时更新 | 微小差异容忍，显著差异同步 |

## 6. 重试机制

### 6.1 重试策略
采用指数退避策略，最多重试3次：

| 重试次数 | 等待时间 | 累计时间 |
|---------|---------|---------|
| 第1次 | 1秒 | 1秒 |
| 第2次 | 2秒 | 3秒 |
| 第3次 | 4秒 | 7秒 |

### 6.2 重试状态追踪
每次重试后更新 `bom_sync_rules` 表：
- `sync_retry_count`: 当前重试次数
- `sync_last_error`: 最后一次错误信息
- `sync_next_retry_at`: 下次重试时间

### 6.3 失败告警
最终失败后：
- 创建 `bom_change_notification` 记录（severity=critical, change_type=sync_failed）
- 通知内容包含失败原因和重试次数

## 7. 接口定义

### 7.1 SyncBOM

```go
// 同步引擎核心方法
func (e *BOMSyncEngine) SyncBOM(ctx context.Context, ruleID model.ID, userID model.ID) (*SyncResult, error)
```

**参数**:
- `ruleID`: 同步规则ID
- `userID`: 操作人ID

**返回**:
- `SyncResult`: 包含新增/更新/删除项统计、变更通知、耗时
- `error`: 同步失败原因

### 7.2 SyncBOMWithRetry

```go
// 带重试的同步执行
func (e *BOMSyncEngine) SyncBOMWithRetry(ctx context.Context, ruleID model.ID, userID model.ID) (*SyncResult, error)
```

**功能**:
- 包装 `SyncBOM`，失败时自动重试
- 成功后重置重试计数
- 最终失败后创建告警通知

### 7.3 SyncResult 结构

```go
type SyncResult struct {
    SourceBOMID   model.ID                     // 源BOM ID
    TargetBOMID   model.ID                     // 目标BOM ID
    SyncType      string                       // 同步类型
    AddedItems    []model.BOMItem              // 新增物料项
    UpdatedItems  []model.BOMItem              // 更新物料项
    RemovedItems  []string                     // 删除物料项ID
    Notifications []model.BOMChangeNotification // 变更通知
    Duration      time.Duration                // 同步耗时
}
```

## 8. 变更通知 (BOMChangeNotification)

同步完成后自动生成变更通知：

| 字段 | 说明 |
|------|------|
| change_type | `sync`（同步成功）/ `sync_failed`（同步失败） |
| severity | `info`（成功）/ `critical`（失败） |
| new_value | JSON格式的变更摘要（added/updated/removed数量） |
| status | `pending`（待处理） |

## 9. 同步延迟保障

- 同步操作在事务中执行，确保原子性
- 同步完成后立即更新 `last_sync_at` 时间戳
- 重试间隔 ≤ 7秒，满足 ≤ 5分钟的同步延迟要求
- 批量操作支持单次 1000+ 物料项同步