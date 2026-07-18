# v3.1 BOM 同步引擎

## 1. 概述

BOM 同步引擎（`BOMSyncEngine`）负责在三级 BOM 之间传播变更。
通过声明式规则 + 重试机制 + 冲突解决策略，保证数据一致性。

## 2. 同步规则

### 2.1 规则定义

```go
type BOMSyncRule struct {
  ID            string    `json:"id"`
  SourceBOMID   string    `json:"source_bom_id"`
  TargetBOMID   string    `json:"target_bom_id"`
  Strategy      string    `json:"strategy"` // source_wins | target_wins | manual
  Enabled       bool      `json:"enabled"`
  LastSyncAt    time.Time `json:"last_sync_at"`
  CreatedAt     time.Time `json:"created_at"`
  CreatedBy     string    `json:"created_by"`
}
```

### 2.2 同步策略

| 策略 | 行为 | 适用场景 |
| ---- | ---- | -------- |
| `source_wins` | 源 BOM 字段始终覆盖目标 | 产品级 → 项目级基线 |
| `target_wins` | 目标 BOM 始终保留 | 批次级独立性 |
| `manual` | 差异 > 1% 时更新 | 需要人工确认 |

## 3. 核心实现

```go
// SyncBOMWithRetry 带重试的同步执行
func (e *BOMSyncEngine) SyncBOMWithRetry(
  ctx context.Context,
  ruleID model.ID,
  userID model.ID,
) (*SyncResult, error) {
  const maxRetries = 3
  backoff := []time.Duration{0, 1 * time.Second, 3 * time.Second}

  var lastErr error
  for attempt := 0; attempt < maxRetries; attempt++ {
    if backoff[attempt] > 0 {
      time.Sleep(backoff[attempt])
    }
    result, err := e.SyncBOM(ctx, ruleID, userID)
    if err == nil {
      return result, nil
    }
    lastErr = err
  }
  return nil, fmt.Errorf("同步失败，已重试 %d 次: %w", maxRetries, lastErr)
}
```

## 4. 冲突检测

### 4.1 字段级冲突

```go
type FieldConflict struct {
  Field        string
  SourceValue  interface{}
  TargetValue  interface{}
  ResolvedValue interface{}
  Resolution   string // source_wins / target_wins / manual
}
```

### 4.2 检测时机

- 同步触发时：比对源/目标 BOM 物料项的差异
- 提交时：用户编辑后立即检查是否与同步规则冲突
- 定时任务：每 5 分钟全量扫描可能的冲突

## 5. 通知机制

### 5.1 通知类型

| 类型 | 触发条件 | 优先级 |
| ---- | -------- | ------ |
| sync_success | 同步成功 | low |
| sync_partial | 部分成功 | medium |
| sync_failed | 同步失败 | high |
| conflict_detected | 检测到冲突 | high |
| manual_required | 需人工确认 | urgent |

### 5.2 通知结构

```go
type BOMChangeNotification struct {
  ID         string    `json:"id"`
  BOMID      string    `json:"bom_id"`
  ChangeType string    `json:"change_type"`
  Message    string    `json:"message"`
  Status     string    `json:"status"` // unread | read | acked
  Payload    JSON      `json:"payload"`
  CreatedAt  time.Time `json:"created_at"`
}
```

## 6. 性能指标

- 单次同步 P95 < 2s（包含 1000 条物料）
- 重试间隔：0 → 1s → 3s（指数退避）
- 最大重试：3 次后转人工
- 通知延迟：< 5s

## 7. 错误处理

| 错误 | 处理 |
| ---- | ---- |
| 源 BOM 不存在 | 终止，发送通知 |
| 目标 BOM 不存在 | 终止，发送通知 |
| 数据库连接失败 | 重试 |
| 锁等待超时 | 重试 |
| 循环引用（同步环） | 终止，发送严重通知 |
| 权限不足 | 终止，返回 403 |
