# BOM 乐观锁与冲突解决 设计文档（v1.0）

> 本版本基于 BOM Studio P2 收尾计划（2026-07-08）实现整理。
> 修订记录：v1.0.2026-07-08: 初版发布，覆盖 lock_version 语义、conflict diff 格式、客户端三选一、409 响应 schema

## 1. 设计目标

BOM 在多人协同编辑场景下，**乐观锁 + 冲突检测 + 三选一解决**机制：

1. **检测并发修改**：A 和 B 同时基于 v0 编辑，B 先保存后 A 再保存，A 必须收到冲突提示
2. **不丢数据**：A 可以选择保留本地修改（强制覆盖）或放弃（重新加载）
3. **可观测**：冲突时返回字段级 + 物料项级 diff，UI 可视化
4. **可追溯**：每次覆盖操作记录 audit log，包括冲突原因

## 2. lock_version 语义

### 2.1 字段定义

在 `boms` 表和 `bom_items` 表都增加 `lock_version` 字段：

| 表 | 字段 | 类型 | 默认值 | 用途 |
|---|---|---|---|---|
| `boms` | `lock_version` | INT | 0 | BOM 头并发控制 |
| `bom_items` | `lock_version` | INT | 0 | BOMItem 行并发控制 |

### 2.2 版本号规则

- 创建 BOM 时 lock_version = 0
- 每次更新时 lock_version = old + 1
- 跨表更新：BOM 头更新时，所有关联 BOMItem 也应递增（按业务决定）
- 单表更新：只更新对应表

## 3. 冲突检测流程

### 3.1 客户端流程

```
┌─────────────────┐   1. GET /bom-scope/{bomId}/lock    ┌──────────────┐
│  BomStudioEmbed │ ──────────────────────────────────────▶ │   Backend    │
│                 │ ◀────────────────────────────────────── │              │
│                 │   { lock_version: 5, state: 'synced' }  │              │
│  localLockVer=5 │                                         └──────────────┘
└────────┬────────┘
         │ 2. 用户编辑（BOM 头 quantity 6→8）
         ▼
┌─────────────────┐  3. POST /bom-scope/{bomId}/conflict/check
│  POST {bomId}   │     body: { expected_version: 5, payload: {...} }
│  expected=5     │ ──────────────────────────────────────▶ 检测版本
│                 │ ◀────────────────────────────────────── 返回 200 / 409
└─────────────────┘
```

### 3.2 服务端检测

```go
// pseudocode
func CheckConflict(bomID, expectedVersion, payload) {
    current := boms.lock_version  // e.g. 6
    if current == expectedVersion {
        // 无冲突，执行 payload
        execute(bomID, payload)
        boms.lock_version = current + 1
        return 200
    } else {
        // 冲突：返回 diff
        return 409 {
            current_version: current,
            your_version: expectedVersion,
            fields: [...],   // 字段级 diff
            items: [...],    // 物料项级 diff
        }
    }
}
```

## 4. 409 响应 Schema

```json
{
  "code": 409,
  "message": "BOM 已被他人修改",
  "data": {
    "current_version": 6,
    "your_version": 5,
    "fields": [
      { "field": "name", "old": "原名称", "new": "新名称" },
      { "field": "remark", "old": "", "new": "新备注" }
    ],
    "items": [
      {
        "item_id": "BOMI260101001",
        "fields": [
          { "field": "quantity", "old": 10, "new": 12 }
        ]
      }
    ],
    "server_time": "2026-07-08T10:30:00Z"
  }
}
```

## 5. 客户端三选一（force / reload / discard）

### 5.1 选项语义

| 选项 | 行为 | 风险 | 适用场景 |
|---|---|---|---|
| **force**（强制覆盖） | 保留本地修改，bump lock_version，可能覆盖他人 | 高（覆盖他人） | 明确知道是最新意图 |
| **reload**（重新加载） | 放弃本地，从服务端拉取 v6 | 无 | 协作中、应让出 |
| **discard**（放弃修改） | 关闭弹窗，保留本地草稿，下次保存再检测 | 无 | 想稍后再决定 |

### 5.2 UI 交互

`ConflictResolutionModal.vue` 提供三 radio 选项 + 字段/物料项 diff 折叠面板。

## 6. force 模式下的二次校验

`force=true` 时，服务端**不再次校验** expected_version，直接覆盖并 bump lock_version。
但仍然记录 audit log：

```go
bom_audit_logs {
    action: 'force_update',
    change_reason: 'user forced override from v5 to v6',
    old_value: { version: 5, ... },
    new_value: { version: 7, ... },
    changed_by: userID,
}
```

## 7. 与撤销栈的协同

- 冲突解决（force 或 reload）后，**清空当前 (bom, user) 的 undo/redo 栈**
  - 原因：服务器状态已变，本地栈中的 OldValue 已失效
- reload 模式不写 audit log（视为放弃）
- force 模式写 audit log（视为一次更新）

## 8. 边界情况

| 场景 | 处理 |
|---|---|
| 同一用户两个标签页同时编辑 | 共享 lock_version，A 端保存成功会 bump 锁，B 端下一次保存会冲突 |
| 冲突解决期间又发生新修改 | 不处理（业务罕见），由 next save 再次触发冲突 |
| 服务端在响应 409 期间又收到新写 | 不处理（避免循环） |
| lock_version 单调递增超过 INT_MAX | INT32 上限 21 亿，按每天 1 万次更新可支撑 60 年 |

## 9. 测试覆盖

- 后端 handler 测试：[bom_scope_handler_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_scope_handler_test.go)
  - 401/200/400/404/409 全路径
- 前端组件测试：
  - [ConflictResolutionModal.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/ConflictResolutionModal.test.ts)
  - [BomStudioEmbed.conflict.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.conflict.test.ts)

## 10. 相关文件

- 迁移：[027_bom_lock_version.sql](file:///d:/dev/manufacturing-base-trae/backend-go/database/migrations/027_bom_lock_version.sql)
- 字段定义：[bom_v2.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/bom_v2.go)
- 服务端逻辑：[bom_scope.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_scope.go) LockVersion
- API handler：[bom_scope_handler.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_scope_handler.go)
- 前端组件：[ConflictResolutionModal.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/ConflictResolutionModal.vue)
- 前端 API：[bom-scope.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/bom-scope.ts) `getBOMLock` / `checkBOMConflict`
- composable：[useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts) `resolveConflict` / `clearConflict`
