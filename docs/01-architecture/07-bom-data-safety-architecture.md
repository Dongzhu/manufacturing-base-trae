# BOM 数据安全编辑与数据保护机制 — 架构文档

> 文档版本: v1.0
> 编写日期: 2026-07-10
> 适用版本: 制造基础平台 v3.2 / Sprint 7
> 配套文档:
> - [API 文档](../03-api/08-bom-guard-api.md)
> - [实施计划 v5](../../.trae/documents/bom-data-safety-impl-v5.md)
> - [实施计划 v4](../../.trae/documents/bom-data-safety-impl-v4.md)

---

## 1. 架构目标与适用范围

### 1.1 目标

BOM(Bill of Materials,物料清单)数据是制造业务的核心数据,直接影响生产、采购、库存、成本等下游环节。本机制为 BOM 数据编辑与修改建立 **8 层防护链**,确保:

1. **数据读取不受影响**:所有现有 BOM 读接口零回归、零延迟。
2. **写操作零风险**:任何编辑/删除/修改/写回均不会直接污染主数据库,先经沙箱验证。
3. **审计可追溯**:每一次操作(读、写、审、回滚)都有完整日志,含操作人、时间、内容、结果。
4. **故障可回滚**:任何操作引发问题时,可在秒级完成数据回滚与恢复。
5. **权限分级**:高危操作(删除、跨项目修改)必须经多级审批,普通操作仅需单级。

### 1.2 适用范围

| 模块 | 适用范围 |
|------|----------|
| 项目级 BOM | 完整 8 层防护 |
| 批次级 BOM | 完整 8 层防护 |
| 产品级 BOM | 完整 8 层防护 |
| BOM 子系统 | 走 BOM 防护链路 |
| BOM 物料项 | 走 BOM 防护链路 |
| BOM 替代件 | 走 BOM 防护链路 |

### 1.3 与 v2 bom_safety.go 的关系

v2 版本中 `internal/service/production/bom_safety.go` 已实现简易的"沙箱+密码"机制。本 v3.2 机制作为增强版:

- **保留**:v2 的 `bom-safety` 端点(向后兼容)。
- **新增**:`bom-guard` 端点(8 层防护)。
- **并存**:v2 用于轻量级操作(批量启停),v3.2 用于高危操作(增删改)。
- **互不干扰**:v2 与 v3.2 的数据模型独立(不同表前缀),审计日志合并展示。

---

## 2. 8 层防护链

### 2.1 防护链总览

```
┌────────────────────────────────────────────────────────────────┐
│  用户操作(打开沙箱 → 编辑 → 校验 → 备份 → 审批 → staging → commit)│
└────────────────────────────────────────────────────────────────┘
        │             │          │          │          │          │
        ▼             ▼          ▼          ▼          ▼          ▼
    ┌────────┐   ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐
    │ L1 读  │   │ L2 沙箱│ │L3 校验 │ │L4 备份 │ │L5 审核 │ │L6 暂存 │
    │ 主库   │   │ 隔离   │ │(FK/数量)│ │(快照) │ │(多级) │ │(沙箱) │
    └────────┘   └────────┘ └────────┘ └────────┘ └────────┘ └────────┘
                                                                       │
                                                                       ▼
                                                              ┌────────┐
                                                              │L7 提交 │
                                                              │(事务)  │
                                                              └────────┘
                                                                       │
                                                                       ▼
                                                              ┌────────┐
                                                              │L8 回滚 │
                                                              │(快照)  │
                                                              └────────┘
```

### 2.2 各层详细

| 层 | 名称 | 触发时机 | 关键服务 | 数据载体 |
|----|------|----------|----------|----------|
| L1 | 数据读取 | 用户查询 BOM | 现有 BOM service | `boms`、`bom_items` 等 |
| L2 | 沙箱隔离 | open session | `SessionService` | `manufacturing_sandbox` 库 |
| L3 | 权限验证 | permission-check | `RiskService` | `bom_guard_risk_rules` |
| L4 | 数据备份 | create backup | `BackupService` | `bom_guard_pre_snapshots` (JSON) |
| L5 | 高危审核 | submit step | `ApprovalService` | `bom_guard_approval_requests` + `bom_guard_approval_steps` |
| L6 | 测试库验证 | push staging | `StagingService` | `manufacturing_sandbox` 库 |
| L7 | 事务提交 | commit | `CommitService` | 主库 + `bom_guard_operation_logs` |
| L8 | 回滚恢复 | rollback | `RollbackService` | `bom_guard_pre_snapshots` 恢复 |

---

## 3. 数据流

### 3.1 写链路(完整流程)

```
用户              Frontend              Backend Services            MySQL
 │                   │                          │                      │
 │ 1.点击"开启沙箱"  │                          │                      │
 ├──────────────────>│ POST /bom-guard/.../open │                      │
 │                   ├─────────────────────────>│ SessionService       │
 │                   │                          ├─────────────────────>│ INSERT bom_guard_sessions
 │                   │<──── session_id ─────────┤                      │
 │<── 显示"编辑中" ──┤                          │                      │
 │                   │                          │                      │
 │ 2.应用编辑        │                          │                      │
 ├──────────────────>│ POST .../edit × N        │                      │
 │                   ├─────────────────────────>│ SessionService       │
 │                   │                          ├─────────────────────>│ UPDATE bom_guard_sessions
 │                   │<──── applied: true ───────┤                      │
 │                   │                          │                      │
 │ 3.校验            │                          │                      │
 ├──────────────────>│ POST .../validate        │                      │
 │                   ├─────────────────────────>│ SessionService       │
 │                   │<──── checks: [...] ───────┤                      │
 │                   │                          │                      │
 │ 4.备份            │                          │                      │
 ├──────────────────>│ POST .../backup          │                      │
 │                   ├─────────────────────────>│ BackupService        │
 │                   │                          ├─────────────────────>│ ① Dump boms/bom_items/...   (主库)
 │                   │                          │                      │ ② INSERT bom_guard_pre_snapshots(JSON)
 │                   │<──── snapshot_ids ───────┤                      │
 │                   │                          │                      │
 │ 5.提交审批        │                          │                      │
 ├──────────────────>│ POST .../approval-req    │                      │
 │                   ├─────────────────────────>│ ApprovalService      │
 │                   │                          ├─────────────────────>│ INSERT bom_guard_approval_requests
 │                   │                          │                      │ INSERT bom_guard_approval_steps (3 级)
 │                   │<──── request_id ──────────┤                      │
 │                   │                          │                      │
 │ 6.三级审批        │                          │                      │
 ├──────────────────>│ POST .../step × 3        │ ApprovalService      │
 │                   ├─────────────────────────>├─────────────────────>│ UPDATE bom_guard_approval_steps
 │                   │                          │                      │ (status=approved)
 │                   │<──── all_approved=true ───┤                      │
 │                   │                          │                      │
 │ 7.推 staging      │                          │                      │
 ├──────────────────>│ POST .../staging         │ StagingService       │
 │                   ├─────────────────────────>├─────────────────────>│ ① Apply edits to manufacturing_sandbox
 │                   │                          │                      │ ② Run FK/数量/自引用 checks
 │                   │                          │                      │ ③ INSERT staging_report
 │                   │<──── passed: true ────────┤                      │
 │                   │                          │                      │
 │ 8.提交主库        │                          │                      │
 ├──────────────────>│ POST .../commit          │ CommitService        │
 │                   ├─────────────────────────>├──── TRANSACTION ────>│ ① Dump staging to main boms/...
 │                   │                          │                      │ ② UPDATE bom_guard_sessions (committed)
 │                   │                          │                      │ ③ INSERT bom_guard_operation_logs
 │                   │                          │                      │ ④ UPDATE bom_guard_pre_snapshots(consumed)
 │                   │<──── committed: true ─────┤                      │
 │<── 显示"已提交" ──┤                          │                      │
```

### 3.2 读链路(简化)

```
用户      Frontend         Backend             MySQL
 │           │                │                  │
 │ 查 BOM ──>│ GET /api/v1/boms/:id              │
 │           ├───────────────>│ boms service     │
 │           │                ├─────────────────>│ SELECT * FROM boms
 │           │                │<──── result ─────┤
 │           │<──── BOM data ──┤                  │
 │           │                │                  │
 │ (后台)    │                │ AuditLogService  │
 │           │                ├─────────────────>│ INSERT bom_guard_operation_logs
 │           │                │                  │ (action=read, result=success)
```

### 3.3 回滚链路(故障兜底)

```
用户      Frontend         Backend              MySQL
 │           │                │                    │
 │ 任意时刻回滚─>│ POST .../rollback        │                  │
 │           ├───────────────>│ RollbackService    │
 │           │                ├──── TRANSACTION ──>│ ① Load bom_guard_pre_snapshots (unconsumed)
 │           │                │                    │ ② DELETE current rows in boms/bom_items/...
 │           │                │                    │ ③ INSERT rows from snapshot
 │           │                │                    │ ④ UPDATE bom_guard_pre_snapshots (consumed)
 │           │                │                    │ ⑤ UPDATE bom_guard_sessions (rolled_back)
 │           │                │                    │ ⑥ INSERT bom_guard_operation_logs (action=rollback)
 │           │<──── restored ──┤                    │
 │<── 恢复提示 ─┤                │                    │
```

---

## 4. 数据库表关系

### 4.1 8 张核心表

```
┌──────────────────────────────┐
│ bom_guard_sessions           │ (会话主表)
│ - id (PK, UUID)              │
│ - user_id                    │
│ - bom_id, bom_scope          │
│ - status (state machine)     │
│ - edits_json (all ops)       │
│ - snapshot_id (FK)           │
│ - expire_at                  │
└──────────┬───────────────────┘
           │ 1:N
           ▼
┌──────────────────────────────┐
│ bom_guard_pre_snapshots      │ (操作前快照)
│ - id (PK, UUID)              │
│ - session_id (FK)            │
│ - bom_id, bom_scope          │
│ - table_name                 │
│ - rows_json (full snapshot)  │
│ - hash (integrity check)     │
│ - consumed_at                │
└──────────────────────────────┘

┌──────────────────────────────┐
│ bom_guard_approval_requests  │ (审批请求)
│ - id (PK, UUID)              │
│ - session_id (FK)            │
│ - requester_id               │
│ - action, risk_level         │
│ - required_levels (1/2/3)    │
│ - status (pending/approved/rejected)
│ - level_password_hashes      │
└──────────┬───────────────────┘
           │ 1:N
           ▼
┌──────────────────────────────┐
│ bom_guard_approval_steps     │ (审批步骤)
│ - id (PK)                    │
│ - request_id (FK)            │
│ - level (1/2/3)              │
│ - reviewer_id                │
│ - password_hash              │
│ - status (pending/approved/rejected)
│ - comment                    │
└──────────────────────────────┘

┌──────────────────────────────┐
│ bom_guard_operation_logs     │ (全链路审计)
│ - id (PK)                    │
│ - session_id (nullable)      │
│ - actor_id                   │
│ - action (open/edit/validate/backup/...)
│ - entity_type, bom_id        │
│ - result (success/fail)      │
│ - ip                         │
│ - payload (json)             │
│ - created_at                 │
└──────────────────────────────┘

┌──────────────────────────────┐
│ bom_guard_risk_rules         │ (风险规则)
│ - id (PK)                    │
│ - action (create/update/delete)│
│ - scope (project/batch/product)│
│ - risk_level (low/mid/high)  │
│ - required_levels (1/2/3)    │
└──────────────────────────────┘

┌──────────────────────────────┐
│ bom_guard_edit_ops (view)    │ (编辑操作,从 sessions.edits_json 提取)
└──────────────────────────────┘
```

### 4.2 表关系图

```
sessions ─┬─ edits_json (jsonb)
          ├─ snapshot_id ─> pre_snapshots
          └─ approval_id ─> approval_requests
                                  │
                                  └─> approval_steps

operation_logs (全局日志,无 FK)
risk_rules (全局规则,无 FK)
```

### 4.3 与主库业务表的关系

主库业务表(`boms`、`bom_items`、`bom_subsystems` 等)与沙箱库同名表 + 8 张 `bom_guard_*` 表共存:

```
manufacturing(主库)
├── boms
├── bom_items
├── bom_subsystems
├── bom_item_substitutes
├── bom_inheritances
├── bom_assemblies
└── ... (业务表)

manufacturing_sandbox(沙箱库)
├── boms (mirror)
├── bom_items (mirror)
├── ... (业务表 mirror,用于 staging 验证)
└── (无 bom_guard_* 表,沙箱库不存守卫数据)

manufacturing(主库)
└── bom_guard_* (守卫表,与业务表同库)
```

---

## 5. 风险等级矩阵

### 5.1 等级定义

| 等级 | 名称 | 审批级数 | 典型操作 |
|------|------|----------|----------|
| low | 低风险 | 1 级 | 产品级 BOM 增/改/启用 |
| mid | 中风险 | 2 级 | 批次级 BOM 改/克隆 |
| high | 高风险 | 3 级 | 项目级 BOM 改、任意 BOM 删除、跨项目修改 |

### 5.2 规则矩阵

| 作用域 \ 动作 | create | update | delete |
|--------------|--------|--------|--------|
| project | mid (2 级) | high (3 级) | high (3 级) |
| batch | mid (2 级) | mid (2 级) | high (3 级) |
| product | low (1 级) | low (1 级) | mid (2 级) |

### 5.3 动态计算

`RiskService.Evaluate(action, scope)` 返回 `(risk_level, required_levels)`,根据 `bom_guard_risk_rules` 表的规则动态确定。

默认规则(可在数据库中修改):

```sql
INSERT INTO bom_guard_risk_rules (action, scope, risk_level, required_levels) VALUES
  ('create', 'project', 'mid', 2),
  ('update', 'project', 'high', 3),
  ('delete', 'project', 'high', 3),
  ('create', 'batch',   'mid', 2),
  ('update', 'batch',   'mid', 2),
  ('delete', 'batch',   'high', 3),
  ('create', 'product', 'low', 1),
  ('update', 'product', 'low', 1),
  ('delete', 'product', 'mid', 2);
```

---

## 6. 事务边界

### 6.1 Session 状态机

```
                 open
                  │
                  ▼
             ┌─────────┐
             │ editing │ ◄── apply edit (×N)
             └────┬────┘
                  │ validate
                  ▼
           ┌──────────────┐
           │ validating   │
           └──────┬───────┘
                  │ pass
                  ▼
           ┌──────────────┐
           │ backed_up    │ ◄── create backup
           └──────┬───────┘
                  │ submit approval
                  ▼
      ┌──────────────────────┐
      │ awaiting_approval    │ ◄── approval-request
      └──────────┬───────────┘
                 │ step (level=1/2/3)
                 ▼
           ┌──────────────┐
           │ approved     │
           └──────┬───────┘
                  │ push staging
                  ▼
           ┌──────────────┐
           │ staging      │ ◄── ApplyToSandbox (FK/数量校验)
           └──────┬───────┘
                  │ commit
                  ▼
           ┌──────────────┐
           │ committed    │ (终态)
           └──────────────┘

       任意状态 ──── rollback ────> rolled_back
       editing  ──── expire   ────> expired
```

### 6.2 事务边界

| 操作 | 事务范围 | 失败回滚 |
|------|----------|----------|
| 备份 | 单事务:Dump 主库 + INSERT snapshot | 整体回滚 |
| 提交审批 | 单事务:INSERT request + INSERT 3 steps | 整体回滚 |
| 审批 step | 单事务:UPDATE step + audit log | 整体回滚 |
| Push staging | 单事务:Apply edits to sandbox + Run checks + INSERT report | checks 失败则沙箱回滚 |
| Commit | 单事务:Apply to main + UPDATE session + INSERT log + UPDATE snapshot | 任一失败 → 主库回滚 + snapshot 保留 |
| Rollback | 单事务:Load snapshot + DELETE current + INSERT snapshot + UPDATE session + INSERT log | 任一失败 → 已变更部分回滚 |

### 6.3 原子性保证

- **GORM 事务**:`db.Transaction(func(tx *gorm.DB) error { ... })`
- **失败即回滚**:任何 panic / error 触发 tx.Rollback()
- **状态机保护**:状态转换前检查 `current_status`,避免非法跃迁

---

## 7. 沙箱库重建流程

### 7.1 沙箱库结构

`manufacturing_sandbox` 是独立 MySQL 数据库,与主库 `manufacturing` 物理隔离。所有 staging 验证在此库执行。

### 7.2 初始化流程

```
1. 启动时:sandbox.Client.Init(db)
   ├─ 检查 manufacturing_sandbox 库是否存在
   ├─ 不存在 → CREATE DATABASE
   └─ 应用 migrations 001~032 (与主库相同)

2. Admin 触发:sandbox.Client.Rebuild(ctx)
   ├─ 关闭现有连接池
   ├─ DROP DATABASE IF EXISTS manufacturing_sandbox
   ├─ CREATE DATABASE manufacturing_sandbox
   ├─ 重新打开连接
   └─ 重新应用 migrations 001~032
```

### 7.3 沙箱库与主库的数据同步

- **不实时同步**:沙箱库是 staging 临时区,数据由 staging 阶段写入。
- **Push staging** 时:`SessionService.GetEdits()` → 转换为 SQL → 写入沙箱库。
- **Commit** 时:沙箱库数据 → 主库(单事务)。

### 7.4 沙箱库自动清理

- 每次 commit 后:沙箱库对应 BOM 的数据保留(便于复盘)。
- Admin 触发重建:DROP + CREATE(全部清空)。
- 7 天未活动的 session:自动清理(后台 cron)。

---

## 8. 多级审批流程

### 8.1 申请阶段

```
用户提交 approval-request
  ↓
RiskService.Evaluate(action, scope) → (risk_level, required_levels)
  ↓
ApprovalService.CreateRequest
  ├─ 计算 password hashes (bcrypt cost=10)
  ├─ INSERT bom_guard_approval_requests (status=pending)
  └─ INSERT bom_guard_approval_steps (3 records, status=pending)
```

### 8.2 审批阶段

```
三级审批人依次提交 step
  ↓
ApprovalService.SubmitStep
  ├─ 验证 password (bcrypt compare)
  ├─ 验证 step level 与 request.required_levels 匹配
  ├─ 验证 approve 字段
  ├─ UPDATE bom_guard_approval_steps (status=approved/rejected)
  ├─ 验证全部通过:
  │   └─ UPDATE bom_guard_approval_requests (status=approved)
  └─ 记录 audit log
```

### 8.3 拒绝处理

```
任一 step 拒绝:
  ├─ UPDATE 该 step (status=rejected)
  ├─ UPDATE request (status=rejected)
  └─ 触发 session 状态转换到 rolled_back
       (不写主库,保留所有 edits 以便复盘)
```

### 8.4 密码锁定

```
ApprovalService.SubmitStep
  ├─ 密码错误 1:返回 401,记录 attempt_count=1
  ├─ 密码错误 2:返回 401,记录 attempt_count=2
  ├─ 密码错误 3:返回 403,request.status=locked
  └─ 锁定后:即使密码正确也拒绝
```

---

## 9. 备份与回滚机制

### 9.1 备份粒度

- **表级**:每个业务表单独一个 snapshot record
- **行级**:每个 snapshot 的 rows_json 包含完整行数据(INSERT 格式)
- **哈希校验**:每个 snapshot 计算 SHA-256 hash,回滚时校验

### 9.2 备份内容

每次 backup 时,涉及以下表:

```
- boms
- bom_items
- bom_subsystems
- bom_item_substitutes
- bom_inheritances
- bom_assemblies
- materials (只读引用,无需备份)
```

### 9.3 备份存储

`bom_guard_pre_snapshots.rows_json`:

```json
[
  {
    "id": "bom-1",
    "name": "OriginalName",
    "project_id": "proj-1",
    "bom_scope": "project"
  }
]
```

### 9.4 回滚类型

| 回滚类型 | 触发 | 行为 |
|----------|------|------|
| Rollback by session | 用户在 session 内回滚 | 恢复该 session 的所有 snapshot |
| Rollback to snapshot | Admin 选择某 snapshot | 恢复单个 snapshot |

### 9.5 回滚事务

```go
db.Transaction(func(tx *gorm.DB) error {
    // 1. 加载 snapshot
    var snap BOMGuardPreSnapshot
    tx.First(&snap, "id = ?", snapshotID)

    // 2. 校验 hash
    if snap.Hash != computeHash(snap.RowsJSON) {
        return errors.New("snapshot hash mismatch")
    }

    // 3. 删除当前数据
    tx.Exec("DELETE FROM " + snap.TableName + " WHERE bom_id = ?", snap.BOMID)

    // 4. 恢复数据
    rows := unmarshalRows(snap.RowsJSON)
    for _, row := range rows {
        tx.Table(snap.TableName).Create(row)
    }

    // 5. 标记 consumed
    tx.Model(&snap).Update("consumed_at", now)

    // 6. 记录 audit
    tx.Create(&BOMGuardOperationLog{
        Action: "rollback",
        Result: "success",
    })

    return nil
})
```

---

## 10. 操作审计

### 10.1 记录范围

所有 BOM 相关操作均记录到 `bom_guard_operation_logs`:

- **读操作**:查询 BOM(可选,可通过配置开关)
- **写操作**:open/edit/validate/backup/approval-request/step/staging/commit/rollback
- **管理操作**:sandbox-stats/sandbox-rebuild

### 10.2 日志字段

| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| session_id | UUID (nullable) | 关联 session |
| actor_id | UUID | 操作人 |
| action | string | 操作类型 |
| entity_type | string | 实体类型(bom/bom_item/...) |
| bom_id | UUID (nullable) | 关联 BOM |
| bom_scope | string (nullable) | project/batch/product |
| result | string | success/fail/locked |
| ip | string | 客户端 IP |
| payload | json | 操作详情 |
| created_at | datetime | 操作时间 |

### 10.3 日志查询 API

```
GET /api/v1/bom-guard/operations/logs?bom_id=xxx&limit=20&offset=0
```

支持按 BOM ID、操作人、时间范围过滤。

---

## 11. 性能与容量

### 11.1 备份大小

单个 BOM 的完整快照约 **1-10 KB**(取决于 BOM 复杂度)。1000 个并发 session 的备份总大小约 **1-10 MB**,可接受。

### 11.2 备份 TTL

默认 30 天(由 `BOM_PRE_SNAPSHOT_TTL_DAYS` 控制)。后台 cron 每天清理过期 snapshot。

### 11.3 沙箱库大小

沙箱库不存历史数据,只有当前 staging 中的 BOM。最大约 **10 MB**。

### 11.4 审计日志保留

审计日志永久保留(无自动清理),建议通过定期归档保持表大小。

---

## 12. 安全考虑

### 12.1 密码存储

- 审批密码使用 **bcrypt** 哈希,`cost=10`(生产) / `cost=4`(测试)
- 不存明文,不返回前端

### 12.2 SQL 注入防护

- 所有用户输入通过 GORM 参数化查询
- 动态表名/列名使用白名单(`entityToTable` 函数)

### 12.3 权限校验

- 所有 BOM Guard 端点需 `production` 模块权限
- Admin 端点需 `system:admin` 权限
- 用户只能操作自己创建的 session

### 12.4 IP 记录

所有操作记录客户端 IP,用于审计追踪。

---

## 13. 部署与运维

### 13.1 环境变量

```ini
# BOM 安全沙箱
BOM_SANDBOX_DSN=root:123456@tcp(localhost:3306)/manufacturing_sandbox?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true
BOM_SANDBOX_REFRESH_INTERVAL=3600
BOM_PRE_SNAPSHOT_TTL_DAYS=30
```

### 13.2 沙箱库创建

```powershell
cd d:\dev\manufacturing-base-trae\backend-go
pwsh ./scripts/create_sandbox_db.ps1
```

### 13.3 监控指标

- `bom_guard_sessions.active_count`:活跃 session 数
- `bom_guard_pre_snapshots.total_size_mb`:快照总大小
- `bom_guard_operation_logs.daily_count`:每日操作数
- `bom_guard_approval_requests.pending_count`:待审批数

### 13.4 故障恢复

- 沙箱库损坏:Admin 触发 `sandbox-rebuild`
- 备份数据损坏:hash 校验失败,跳过该 snapshot
- 审计日志丢失:从操作日志备份恢复

---

## 14. 关键决策与历史

参见:
- [.trae/documents/bom-data-safety-impl-v4.md](../../.trae/documents/bom-data-safety-impl-v4.md):C1-C10 实施记录
- [.trae/documents/bom-data-safety-impl-v5.md](../../.trae/documents/bom-data-safety-impl-v5.md):v5 收尾实施计划
- project_memory.md:`已完成的 BOM 数据安全机制(Sprint 7 / v3.2,2026-07-10)`

### 14.1 关键决策

1. **命名空间**:`bom_guard_*` 前缀,避免与旧 `bom_safety.go` 类型冲突
2. **沙箱库名**:`manufacturing_sandbox`(独立 MySQL DB,非 schema 隔离)
3. **风险矩阵**:action × scope → 1/2/3 级审批
4. **事务边界**:commit_service 单 GORM 事务写主库 + audit log + snapshot consumed
5. **回滚粒度**:按 session(全部快照)/按 snapshot(单个快照)
6. **锁定策略**:3 次错误密码 → session/request 锁定

---

## 15. 后续优化方向

1. **沙箱库性能**:当前 staging 同步用全表 dump,可改为基于 diff 的增量同步。
2. **审批工作流**:支持自定义审批人(目前是固定 3 级)。
3. **可视化回滚**:在 UI 中展示 snapshot 内容,允许选择性回滚某张表。
4. **审计分析**:基于 audit log 提供 BOM 变更统计报表。
5. **跨 BOM 影响分析**:commit 前自动分析该 BOM 的下游影响(生产订单、采购单等)。

---

**文档结束** — 如有疑问或需要补充,请联系 BOM 安全机制 Owner。
