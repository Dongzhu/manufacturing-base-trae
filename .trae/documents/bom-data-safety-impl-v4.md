# BOM 数据安全机制 — 收尾实施计划 v4.0(延续 v3 剩余工作)

> 配套文档:
> - `.trae/documents/bom-data-safety-impl-v3.md`(v3.0 11 个任务 G1-G11 / T1-T11)
> - **本文件(v4.0)**:聚焦 v3 后续实施 — 完成剩余 3 个单测 + 前端视图/路由补全 + e2e + 文档
>
> 编写日期:2026-07-09
> 状态:待审批

---

## 0. 现状盘点(基于文件实际读取)

### 0.1 v3 已完成 ✅

- 8 个后端 service(bomguard/audit_log|backup|risk|session|approval|staging|commit|rollback)
- 5 个单测文件 ✅(audit_log / backup / risk / session / approval)
- 17 端点 handler + router 注册
- 6 张数据库表(032 migration)
- 前端 9 个 Vue 组件 + Pinia store + 类型/API 封装
- product-bom.vue + batch-bom.vue 集成 BomGuardIntegration
- approval-center.vue / bom-sandbox-settings.vue **已存在** ✅(早期已建)
- 文档架构大纲已成形

### 0.2 仍需完成(本计划范围)

| # | 任务 | 文件 | 工作量 |
|---|------|------|--------|
| **C1** | staging_service_test.go | `backend-go/internal/service/bomguard/` | 1.5h |
| **C2** | commit_service_test.go | `backend-go/internal/service/bomguard/` | 1.5h |
| **C3** | rollback_service_test.go | `backend-go/internal/service/bomguard/` | 1.5h |
| **C4** | project-bom.vue 嵌入 BomGuardIntegration(对应 v3 G1) | `frontend-vue/src/views/bom/` | 20min |
| **C5** | 后端 SandboxStats + RebuildSandbox + sandbox.Rebuild() + router(v3 G3) | `backend-go/internal/api/` | 1h |
| **C6** | 后端 e2e_bom_guard.ps1(v3 G7)5 场景 | `backend-go/scripts/` | 2h |
| **C7** | 前端 e2e/bom-guard.spec.ts(v3 G8)5 路径 | `frontend-vue/e2e/` | 1.5h |
| **C8** | 3 个文档 + CHANGELOG(v3 G9)+ project_memory(v3 G10) | `docs/` | 1h |
| **C9** | 路由 + 导航(v3 G4+G5) | `frontend-vue/src/` | 15min |
| **C10** | 验证 .env BOM_SANDBOX_DSN(v3 G11) | `.env` | 5min |

---

## 1. C1-C3 — 完成 3 个剩余单测

### 1.1 C1 — `staging_service_test.go`

**测试目标:**
- `ApplyToSandbox` 写入沙箱库 + 生成 report
- FK 校验失败时 staging 不通过
- quantity 负值校验
- 自引用/循环引用检测
- diffPreview 返回合理 diff

**测试策略:**
- 由于 StagingService 需要 sandbox client(真实 MySQL 沙箱库),需要 mock
- 方案:为 sandbox.Client 抽象一个接口,或使用 SQLite 模拟沙箱
- 简化方案:测试只覆盖不依赖外部 MySQL 的纯逻辑(checkForeignKeys/checkQuantityNonNegative/checkNoOrphanItems),完整 ApplyToSandbox 集成测试放入 e2e
- 备选:为 entityToTable / buildInsert / diffPreview 等纯函数加表驱动测试

**新建文件:** `backend-go/internal/service/bomguard/staging_service_test.go`

**关键用例:**
```go
func TestEntityToTable(t *testing.T) {
    cases := map[string]string{
        "bom": "boms",
        "bom_item": "bom_items",
        "bom_subsystem": "bom_subsystems",
        "bom_substitute": "bom_item_substitutes",
        "bom_inheritance": "bom_inheritances",
        "bom_assembly": "bom_assemblies",
        "unknown": "",
    }
    for in, want := range cases {
        got := entityToTable(in)
        if got != want {
            t.Errorf("entityToTable(%q) = %q, want %q", in, got, want)
        }
    }
}

func TestBuildInsert(t *testing.T) {
    cols, vals := buildInsert("boms", map[string]interface{}{
        "id": "b1", "name": "X", "qty": 3,
    })
    if len(cols) != 3 || len(vals) != 3 {
        t.Errorf("expected 3 cols/vals")
    }
    if cols[0] != "`id`" || vals[0] != "'b1'" {
        t.Errorf("unexpected format")
    }
}

func TestStagingService_CheckFK_AllValid(t *testing.T) {
    // 单独验证 FK check 函数返回 results
    // 依赖 staging service 实例 + sandDB
    // 思路:staging 实例直接传 sand=mainDB(用 SQLite)
}

func TestStagingService_CheckQuantityNonNegative(t *testing.T) {
    // 在 SQLite 创建 boms + bom_items,插入 1 条负 qty
    // 验证 check 返回 passed=false
}

func TestStagingService_ApplyEditToSandbox_Create(t *testing.T) {
    // SQLite 当 sand,执行 insert
}
```

### 1.2 C2 — `commit_service_test.go`

**测试目标:**
- `Commit` 事务原子性:任一子步骤失败整体回滚
- 写主库后 audit log 同步记录
- snapshot consumed_at 被标记
- 审批未通过时拒绝 commit
- session 状态不对时拒绝 commit
- request 与 session 不匹配时拒绝

**关键用例:**
```go
func TestCommitService_Rejects_WhenApprovalNotApproved(t *testing.T) {
    // seedApprovalRequest 状态 pending
    // 调 Commit → 期望报错
}

func TestCommitService_Rejects_WhenSessionMismatch(t *testing.T) {
    // 审批 approved,session id 不一致 → 期望报错
}

func TestCommitService_AppliesEditsToMainDB(t *testing.T) {
    // 准备 session editing → staged 状态
    // 准备审批 approved
    // 调 Commit → 期望 edits 应用到主库
}

func TestCommitService_MarksSnapshotsConsumed(t *testing.T) {
    // 调 Commit 后查询 snapshot consumed_at
}

func TestCommitService_RollsBackOnFailure(t *testing.T) {
    // 构造会导致主库写失败的 edit(违反 FK)
    // 调 Commit → 期望返回 error
    // 验证主库未变更 + snapshot 仍存在
}
```

### 1.3 C3 — `rollback_service_test.go`

**测试目标:**
- `RollbackBySession` 按快照还原
- `RollbackToSnapshot` 单快照还原
- snapshot hash 校验失败时拒绝回滚
- audit log 记录 rollback / restore
- session 状态转换到 rolled_back
- snapshot 标记 consumed

**关键用例:**
```go
func TestRollbackService_RollbackBySession_NoSnapshots(t *testing.T) {
    // 无快照时返回错误
}

func TestRollbackService_RollbackBySession_HashMismatch(t *testing.T) {
    // 篡改 snapshot hash → 拒绝回滚
}

func TestRollbackService_RollbackBySession_RestoresRows(t *testing.T) {
    // seed snapshot with 1 row
    // 删除主库对应行
    // 调 RollbackBySession → 验证行已恢复
}

func TestRollbackService_RollbackToSnapshot_SingleTable(t *testing.T) {
    // 调 RollbackToSnapshot 单个 snapshot
}

func TestRollbackService_RestoreTableTx_AllTables(t *testing.T) {
    // 表驱动测试 6 张表(boms / bom_items / bom_subsystems /
    //   bom_item_substitutes / bom_inheritances / bom_assemblies)
}

func TestUnmarshalRows(t *testing.T) { ... }
func TestMapKeysUnion(t *testing.T) { ... }
```

### 1.4 验证

```powershell
cd d:\dev\manufacturing-base-trae\backend-go
go test ./internal/service/bomguard/... -v -count=1
```

**目标:** 8 个 _test.go 全过(原 5 + 新 3)。

---

## 2. C4 — `project-bom.vue` 嵌入 BomGuardIntegration

**文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\project-bom.vue`

**变更:**(参考 product-bom.vue 现有写法)
1. 在 `<n-space vertical>` 内插入 `<BomGuardIntegration :bom-id="currentBomId" bom-scope="project" />`
2. `<script setup>` 中追加:
   ```ts
   import BomGuardIntegration from './components/BomGuardIntegration.vue'
   import { useBomGuardStore } from '@/stores/bomGuardStore'
   const bomGuardStore = useBomGuardStore()
   const currentBomId = computed(() => {
     if (checkedRowKeys.value.length > 0) return String(checkedRowKeys.value[0])
     return ''
   })
   ```

**验证:** HMR 后访问项目级 BOM 路由 → 工具栏出现 🛡️ 开启沙箱 按钮。

---

## 3. C5 — 后端 SandboxStats + RebuildSandbox 端点

### 3.1 sandbox client 补 `Rebuild` 方法

**文件:** `d:\dev\manufacturing-base-trae\backend-go\internal\pkg\sandbox\client.go`

**新增:**
```go
// Rebuild 重建沙箱库(DROP+CREATE+apply migrations)
func (c *Client) Rebuild(ctx context.Context) error {
    return c.rebuild(ctx)
}

func (c *Client) rebuild(ctx context.Context) error {
    // 1) 关闭现有连接
    // 2) DROP DATABASE IF EXISTS manufacturing_sandbox
    // 3) CREATE DATABASE manufacturing_sandbox
    // 4) 重新打开连接 + 套用 migrations 0*.sql
    return c.applyMigrations(ctx)
}
```

### 3.2 handler 补 2 端点

**文件:** `d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\bom_guard_handler.go` 末尾追加:
```go
// SandboxStats GET /bom-guard/admin/sandbox-stats
func (h *BOMGuardHandler) SandboxStats(c *gin.Context) { ... }

// RebuildSandbox POST /bom-guard/admin/sandbox-rebuild
func (h *BOMGuardHandler) RebuildSandbox(c *gin.Context) { ... }
```

### 3.3 router 注册

**文件:** `d:\dev\manufacturing-base-trae\backend-go\internal\api\router\router.go` L668 之后:
```go
adminGroup := bg.Group("/admin")
adminGroup.Use(middleware.RequirePermission(authSvc, "system:admin"))
{
    adminGroup.GET("/sandbox-stats", bomGuardHandler.SandboxStats)
    adminGroup.POST("/sandbox-rebuild", bomGuardHandler.RebuildSandbox)
}
```

**验证:** `go build ./...` 通过 + `curl GET /api/v1/bom-guard/admin/sandbox-stats` 返回 200。

---

## 4. C6 — `e2e_bom_guard.ps1` 5 场景

**新文件:** `d:\dev\manufacturing-base-trae\backend-go\scripts\e2e_bom_guard.ps1`

**5 场景:**

| 场景 | 验证点 |
|------|--------|
| 1. 正常链路 | open session → 3 次 edit → backup → submitApproval(1 级)→ step → staging → report(pass)→ commit → 主库有变更 + audit log |
| 2. 回滚 | 复用场景 1 的 snapshot → rollbackToSnapshot → 主库恢复 |
| 3. 高危三重审批 | open product → submitApproval(delete)→ 期望 required_levels=3 → step 2 次拒绝 → status=rejected |
| 4. staging 失败 | edit FK 冲突 → pushStaging → overall=fail + violations |
| 5. 密码错误 | submitStep with wrong password → 期望 401/403 |

**实现:**
- 头部加载 `.env` + 启动 `cmd/server` 后台进程
- 用 `Invoke-RestMethod` 调用 17 端点
- 退出码:0=全过,1=有失败
- 末尾 kill 后台进程

**验证:** `pwsh ./scripts/e2e_bom_guard.ps1` 返回 0。

---

## 5. C7 — 前端 e2e/bom-guard.spec.ts

**新文件:** `d:\dev\manufacturing-base-trae\frontend-vue\e2e\bom-guard.spec.ts`

**Playwright 5 路径:**
1. 登录 → `/bom/approval-center` → 看到空态或列表
2. `/production/products` → 选中一行 → 看到 🛡️ 开启沙箱 按钮
3. 点击开启沙箱 → dialog → 确认 → 工具栏变"编辑中"
4. 💾 创建快照 → 工具栏变"已备份"
5. 📋 提交审核 → BomApprovalDialog → 选 action=update → 提交
6. 审批中心"我提交的"有记录
7. 模拟审批人账号 → "待我审核" → 批准

**验证:** `pnpm e2e:bom-guard` 5 路径全过 + 截图存档 `e2e/screenshots/bom-guard/`。

---

## 6. C8 — 3 个文档 + CHANGELOG + project_memory

### 6.1 架构文档

**新文件:** `d:\dev\manufacturing-base-trae\docs\01-architecture\07-bom-data-safety-architecture.md`

**内容大纲:**
- 架构目标与适用范围
- 8 层防护链图
- 数据流(写 vs 读)
- 数据库表关系图
- 与 v2 (bom_safety.go) 并存说明
- 风险等级矩阵
- 事务边界图
- 沙箱库重建流程

### 6.2 API 文档

**新文件:** `d:\dev\manufacturing-base-trae\docs\03-api\08-bom-guard-api.md`

**内容大纲:**
- 17+ 端点总表
- 每个端点:curl 示例 + 响应 JSON + 错误码
- 完整调用链示例(场景 1 全链路)
- 字段长度限制

### 6.3 CHANGELOG

**修改:** `d:\dev\manufacturing-base-trae\docs\CHANGELOG.md`

**追加 v3.2 条目**(2026-07-09)

### 6.4 project_memory 更新

**修改:** `c:\Users\Pheobus\.trae-cn\memory\projects\-d-dev-manufacturing-base-trae\project_memory.md`

**追加:** "已完成的 BOM 数据安全机制(v3.2)" 摘要

---

## 7. C9 — 路由 + 导航

**C9.1 router 注册 2 路由**
**文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\router\index.ts`

在 L193-197 之间插入:
```ts
{ path: 'bom/approval-center', name: 'bom-approval-center', component: () => import('@/views/bom/approval-center.vue'), meta: { requiresAuth: true, module: 'production' } },
{ path: 'settings/bom-sandbox', name: 'settings-bom-sandbox', component: () => import('@/views/settings/bom-sandbox-settings.vue'), meta: { requiresAuth: true, module: 'system' } },
```

**C9.2 AppShell 导航加 2 入口**
**文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\layouts\AppShell.vue`

- 生产管理分组:`🔒 BOM 审批中心`
- 系统设置分组:`🛡️ 沙箱设置`(仅 admin 可见)

---

## 8. C10 — .env 验证

**文件:** `d:\dev\manufacturing-base-trae\.env`

**检查:** 包含 `BOM_SANDBOX_DSN`

**缺失追加:**
```ini
# BOM 安全沙箱
BOM_SANDBOX_DSN=root:123456@tcp(localhost:3306)/manufacturing_sandbox?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true
BOM_SANDBOX_REFRESH_INTERVAL=3600
BOM_PRE_SNAPSHOT_TTL_DAYS=30
```

---

## 9. 实施顺序

按依赖排序,无依赖项可并行:

| # | 任务 | 估时 | 依赖 | 文件数 |
|---|------|------|------|--------|
| **S1** | C10 验证 .env | 5 min | — | 1 |
| **S2** | C1 staging_service_test.go | 1.5h | — | 1 |
| **S3** | C2 commit_service_test.go | 1.5h | — | 1 |
| **S4** | C3 rollback_service_test.go | 1.5h | — | 1 |
| **S5** | C4 project-bom.vue 集成 | 20 min | — | 1 |
| **S6** | C5 后端 admin 端点 | 1h | S1 | 3 |
| **S7** | C6 e2e_bom_guard.ps1 | 2h | S6 | 1 |
| **S8** | C7 前端 e2e | 1.5h | S5, C9 | 1 |
| **S9** | C9 路由 + 导航 | 15min | — | 2 |
| **S10** | C8 文档归档 | 1h | S1-S9 | 4 |

**总计:** ~10.7h / 1.3 人日

---

## 10. 验证与完成判定(DoD)

- [ ] S1:`.env` 含 `BOM_SANDBOX_DSN`
- [ ] S2-S4:`go test ./internal/service/bomguard/...` 8 个 _test.go 全过
- [ ] S5:`/bom/project` 工具栏出现 🛡️ 开启沙箱 按钮
- [ ] S6:`go build ./...` 无 error;`GET /api/v1/bom-guard/admin/sandbox-stats` 返回 200
- [ ] S7:`pwsh ./scripts/e2e_bom_guard.ps1` 5 场景全过(返回码 0)
- [ ] S8:`pnpm e2e:bom-guard` 5 路径全过 + 截图存档
- [ ] S9:2 个新路由已注册 + AppShell 可见 2 个入口
- [ ] S10:docs/01-architecture/07-...md + docs/03-api/08-...md + CHANGELOG v3.2 + project_memory 摘要全部就位
- [ ] 响应式 1280/1024/768/480 四档在 3 个 BOM 视图 + 审批中心 + 沙箱设置 无溢出
- [ ] 现有 BOM 读/列表接口 0 回归

---

## 11. 关键约束(强制遵守)

- 文档先行:本计划文档即开篇
- 保留原文档/代码不删
- 数值四舍五入保留两位小数(不涉及)
- 响应式优先,严禁 iframe
- 按钮必须有功能绑定和交互反馈
- 测试不引入 mock 框架,直接构造 fixture

---

**批准后立即按 S1→S10 顺序执行。**
