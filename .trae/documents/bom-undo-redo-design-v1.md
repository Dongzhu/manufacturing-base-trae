# BOM 撤销/重做 设计文档（v1.0）

> 本版本基于 BOM Studio P2 收尾计划（2026-07-08）的实现要点整理而成；与 [undo_stack.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/undo_stack.go) 实现保持一致。
> 修订记录：v1.0.2026-07-08: 初版发布，覆盖环形缓冲、TTL、并发安全、PostMessage 协议

## 1. 设计目标

BOM Studio 编辑过程中，工程师经常出现误操作（误删物料、误改数量、误覆盖关联）。传统的"撤销"语义对 BOM 业务有特殊要求：

1. **粒度细**：BOM 由 BOM 头 + 多条 BOMItem 组成，每次操作可能影响多条记录
2. **跨表同步**：撤销一次操作时，必须同时回滚 BOM 表、BOMItem 表、AuditLog 表
3. **作用域**：每用户每 BOM 独立栈（不同用户同时编辑不互相干扰）
4. **可恢复性**：撤销后必须能重做，且不能因为新操作丢失 redo 历史

## 2. 架构概览

```
┌──────────────────────────────────────────────────────────┐
│                  UndoStackService                         │
│   ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│   │ stackBuffer  │  │ stackBuffer  │  │ stackBuffer  │  │
│   │  bom=A, u=U1 │  │  bom=A, u=U2 │  │  bom=B, u=U1 │  │
│   │  undo[50]    │  │  undo[20]    │  │  undo[10]    │  │
│   │  redo[3]     │  │  redo[0]     │  │  redo[5]     │  │
│   └──────────────┘  └──────────────┘  └──────────────┘  │
│                                                          │
│   map[key]*stackBuffer  key = "bomID|userID"            │
│   map[key]*sync.Mutex  每键独立锁                        │
│   map[key]time.Time     lastActive (用于 TTL 清理)      │
└──────────────────────────────────────────────────────────┘
```

## 3. 关键参数

| 参数 | 值 | 说明 |
|---|---|---|
| `undoStackCapacity` | 50 | 单栈最大容量（超过则丢弃最早的） |
| `undoStackTTL` | 30 min | 栈空闲超时（超时后清空，避免内存泄漏） |
| 存储位置 | 内存 | 服务重启即清空，session-scoped |
| 数据持久化 | 否 | 与"0 新表"决策一致 |

> 用户需求："支持至少 20 步操作历史记录"，当前实现 50 步，超额 2.5×。

## 4. 核心数据结构

```go
type UndoOpType string
const (
    UndoOpCreate UndoOpType = "create"
    UndoOpUpdate UndoOpType = "update"
    UndoOpDelete UndoOpType = "delete"
)

type UndoEntityType string
const (
    UndoEntityBOM       UndoEntityType = "bom"
    UndoEntityBOMItem   UndoEntityType = "bom_item"
    UndoEntityBOMSub    UndoEntityType = "bom_subsystem"
    UndoEntityBOMSubst  UndoEntityType = "bom_item_substitute"
)

type UndoOp struct {
    ID         string         // uuid
    BOMID      string
    UserID     string
    EntityType UndoEntityType
    EntityID   string
    Action     UndoOpType
    OldValue   string    // JSON 序列化的旧值
    NewValue   string    // JSON 序列化的新值
    CreatedAt  time.Time
    Reverted   bool      // redo 标志
}
```

## 5. 核心方法

### 5.1 Push 记录一次操作

```go
func (u *UndoStackService) Push(op UndoOp)
```

**语义**：
1. 自动填充 ID（uuid）和 CreatedAt
2. 自动清空 redo 栈（标准撤销语义）
3. 容量检查：超过 50 则丢弃最早的
4. TTL 检查：30 分钟无活动则清空栈

### 5.2 PopUndo 弹出最近一次可撤销

```go
func (u *UndoStackService) PopUndo(bomID, userID string) (UndoOp, bool)
```

**返回**：
- op: 撤销操作单元（包含 OldValue）
- ok: 是否成功

**副作用**：
- 标记 op.Reverted = true
- 推入 redo 栈
- 更新 lastActive

### 5.3 PopRedo 弹出最近一次可重做

```go
func (u *UndoStackService) PopRedo(bomID, userID string) (UndoOp, bool)
```

**返回**：op（标记 Reverted=false），ok

### 5.4 Snapshot 获取栈状态

```go
func (u *UndoStackService) Snapshot(bomID, userID string, includeOps bool, limit int) UndoSnapshot
```

**用途**：UI 显示"可撤销 / 可重做"按钮状态、列表预览。

## 6. 并发安全

- 全局 `mu sync.RWMutex` 保护 stacks / locks / lastActive 三个 map
- 每键独立 `sync.Mutex`（避免全局锁瓶颈）
- Push/Pop/Snapshot 都先获取键锁再获取全局锁
- 锁顺序：键锁 → 全局锁（无死锁风险，因为全局锁内的临界区不获取键锁）

## 7. 与 audit log 的协同

- 每次 `Push` 时，**不立即写 audit log**
- 只有真正执行 undo/redo 后，service 层才写 audit log
- audit log 的 Action 字段为 `"undo"` 或 `"redo"`，与正常 create/update/delete 区分
- OldValue/NewValue 在 audit log 中也保留（双重保险）

## 8. PostMessage 协议（前端通信）

`bom-scope` 页面 → iframe BOM Studio：
```js
{ type: 'undo', bomId, userId }
{ type: 'redo', bomId, userId }
```

iframe → `bom-scope`：
```js
{ type: 'undo:result', op: UndoOp, applied: boolean }
{ type: 'undo:stack', undoCount, redoCount, canUndo, canRedo }
```

## 9. 未覆盖场景（已知限制）

| 场景 | 当前行为 | 后续增强方向 |
|---|---|---|
| 跨 BOM 撤销 | 不支持 | 引入 batch_id 关联多个 op |
| 长时间编辑（>30min） | 栈被清空 | 引入持久化（SQLite / Redis） |
| 服务重启 | 栈清空 | 同上 |
| 并发冲突时的 undo | 按到达顺序处理 | 引入 op 锁或优先级 |
| 撤销他人操作 | 不允许 | 通过 userID 校验 |

## 10. 测试覆盖

- [bom_scope_undo_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_scope_undo_test.go)（7 个用例）
  - PushPop 基本语义
  - Push 清空 redo
  - TTL 过期清理
  - 容量 50 上限
  - Undo → Redo 重新应用
  - 并发安全
  - 多 (bom, user) 键互不影响

## 11. 相关文件

- 实现：[undo_stack.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/undo_stack.go)
- 服务端 handler（待接入）：[bom_scope_handler.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_scope_handler.go)
- 前端 composable：[useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts)
- 前端组件：[BomStudioEmbed.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue)
- 测试：[bom_scope_undo_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_scope_undo_test.go)
