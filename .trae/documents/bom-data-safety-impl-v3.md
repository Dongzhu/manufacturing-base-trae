# BOM 数据安全机制 — 收尾实施计划 v3.0

> 配套文档:
> - `.trae/documents/bom-data-safety-impl-v1.md`(v1.0 总计划 7 个 Sprint)
> - `.trae/documents/bom-data-safety-sprint7-impl-v2.md`(Sprint 7 + 收尾拆分)
> - **本文件(v3.0)**:聚焦**当前未完成的剩余工作**
>
> 编写日期:2026-07-09
> 状态:待用户审批 → 通过后立即执行

---

## 0. 现状盘点(基于实际文件读取)

### 0.1 已完成 ✅

| 类别 | 文件 | 状态 |
|------|------|------|
| 数据库 | `database/migrations/032_bom_guard_schema.sql`(6 张表 + 风险规则种子) | ✅ |
| 模型 | `internal/model/bom_guard.go`(6 个 BOMGuard\* 模型 + 常量) | ✅ |
| 沙箱 | `internal/pkg/sandbox/client.go` | ✅ |
| 服务 | `internal/service/bomguard/{audit_log,backup,risk,session,approval,staging,commit,rollback}_service.go` 8 个 | ✅ |
| 处理器 | `internal/api/handler/bom_guard_handler.go`(17 端点) | ✅ |
| 路由 | `internal/api/router/router.go` L633-668(`/api/v1/bom-guard/*`) | ✅ |
| 注册 | `cmd/server/main.go` L84-91(6 个 BOMGuard\* 模型已注册) | ✅ |
| 修复 | 032 迁移 `bom_guard_risk_rules` 表名已对齐 | ✅ |
| 修复 | `bom_safety.go` 顶部已加并存说明注释 | ✅ |
| 前端类型 | `frontend-vue/src/types/bom-guard.ts`(167 行,完整类型) | ✅ |
| 前端 API | `frontend-vue/src/api/bom-guard.ts`(17 端点封装) | ✅ |
| 前端 Store | `frontend-vue/src/stores/bomGuardStore.ts`(254 行,组合式 API) | ✅ |
| 前端组件 | 9 个组件全部存在(BomGuardToolbar/SessionDialog/Integration + BomApproval/StepDialog + BomStagingReportDialog + BomOperationLogPanel + BomSnapshotPanel + BomRiskBadge) | ✅ |
| 视图集成 | `product-bom.vue` + `batch-bom.vue` 已嵌入 `<BomGuardIntegration />` | ✅ |

### 0.2 未完成 ❌(本计划范围)

| # | 缺口 | 影响 |
|---|------|------|
| **G1** | `project-bom.vue` 未嵌入 `<BomGuardIntegration />`(只 product 和 batch 集成) | 项目级 BOM 编辑不受安全机制保护 |
| **G2** | `frontend-vue/src/views/bom/approval-center.vue` **不存在** | 审批中心页面缺失,`router.push('/bom/approval-center')` 会跳 404 |
| **G3** | `frontend-vue/src/views/settings/bom-sandbox-settings.vue` **不存在** | 沙箱库状态/重建页缺失 |
| **G4** | `router/index.ts` 未注册 `/bom/approval-center` 和 `/settings/bom-sandbox` 两条路由 | 上方两个页面无法访问 |
| **G5** | `AppShell.vue` 导航无"BOM 审批中心"和"沙箱设置"入口 | 用户找不到页面 |
| **G6** | 8 个后端 service 单测文件**全部缺失**(`*_test.go`) | 覆盖率 0%,回归无保护 |
| **G7** | `backend-go/scripts/e2e_bom_guard.ps1` 不存在 | 5 场景 E2E 无法跑 |
| **G8** | `frontend-vue/e2e/bom-guard.spec.ts` 不存在 | 前端冒烟测试缺失 |
| **G9** | 3 个文档(`docs/01-architecture/07-...md` / `docs/03-api/08-...md` / `docs/CHANGELOG.md`)缺失 | 架构/API 参考/版本记录缺失 |
| **G10** | `project_memory.md` 未追加"已完成 BOM 安全机制 7 sprint"摘要 | 跨会话上下文丢失 |
| **G11** | `.env` 是否含 `BOM_SANDBOX_DSN` 未验证 | 沙箱 init 失败风险 |

---

## 1. 前端视图/路由/导航补全(G1-G5)

### 1.1 G1 — `project-bom.vue` 嵌入 `BomGuardIntegration`

**文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\project-bom.vue`

**变更**(对照 `product-bom.vue` 已有的写法):
1. 第 3-7 行 `<n-space vertical>` 内插入:
   ```vue
   <BomGuardIntegration
     :bom-id="currentBomId"
     bom-scope="project"
   />
   ```
2. 第 48-60 行 `<script setup>` 中追加 import:
   ```ts
   import { computed } from 'vue'
   import BomGuardIntegration from './components/BomGuardIntegration.vue'
   import { useBomGuardStore } from '@/stores/bomGuardStore'
   const store = useBomGuardStore()
   const currentBomId = computed(() => {
     if (checkedRowKeys.value.length > 0) return String(checkedRowKeys.value[0])
     return ''
   })
   ```

**验证:** HMR 后访问 `/bom/project`(或对应路由)→ 工具栏出现 🛡️ 开启沙箱 按钮。

### 1.2 G2 — 新建 `views/bom/approval-center.vue`

**新文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\approval-center.vue`

**实现要点:**
- 顶部 NPageHeader:标题"🔒 BOM 审批中心",副标题"管理 BOM 安全编辑的审批请求"
- 主体 NSpace vertical:
  - NTabs(三栏):
    - Tab 1 "待我审核" → 调 `bomGuardAPI.approvalListPending()` → NDataTable,行操作=批准/驳回(弹 `<BomApprovalStepDialog>`)
    - Tab 2 "我提交的" → 调 `bomGuardAPI.approvalListMine()` → NDataTable(只读,显示当前状态/进度)
    - Tab 3 "已完成" → 同一 API 加 `?status=approved/rejected` 过滤
- 行展开:显示 `<BomApprovalStepDialog>` 触发器(已完成项禁用)
- 数据刷新:onMounted 拉取 + 每 30s 轮询(用 setInterval)
- 响应式:≥1280px 三列内容;<1280px 折叠;768px 以下 NDrawer 弹出详情

**关键依赖(均已存在):**
- `bomGuardAPI.approvalListPending/Mine/Status/Step`
- `useBomGuardStore` 状态(可选展示当前活动会话)
- `BomApprovalStepDialog` 组件

**长度预估:** ~250 行 Vue SFC

### 1.3 G3 — 新建 `views/settings/bom-sandbox-settings.vue`

**新文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\views\settings\bom-sandbox-settings.vue`

**实现要点:**
- 顶部 NPageHeader:标题"🛡️ BOM 沙箱设置",副标题"查看与维护沙箱库"
- NDescriptions(只读,展示):
  - 沙箱 DSN(脱敏:`***@tcp(host:port)/manufacturing_sandbox?***`)
  - 最近一次重建时间
  - 6 张 guard 表行数(调新增的 `GET /bom-guard/operations/snapshots` 估算,或新增 `GET /bom-guard/admin/sandbox-stats` 端点 — 见 1.3.1)
  - 沙箱库连接状态(绿点/红点,后端 health check)
- 按钮区(仅 admin 可见):
  - "🔄 手动重建沙箱" → 弹 `<NPopconfirm>` → 调新端点(见 1.3.1)→ 成功后 toast
  - "🧹 清理过期快照" → 同上
- 响应式:NGrid 2 列;<768px 单列

**1.3.1 需要新增的后端端点**(无,旧实现未提供)

**文件:** `d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\bom_guard_handler.go` 末尾追加:
```go
// SandboxStats GET /bom-guard/admin/sandbox-stats
//   仅 system:admin 可见
func (h *BOMGuardHandler) SandboxStats(c *gin.Context) {
    ctx := c.Request.Context()
    tables := []string{"bom_guard_pre_snapshots", "bom_guard_operation_logs",
        "bom_guard_approval_requests", "bom_guard_approval_steps",
        "bom_guard_sandbox_sessions", "bom_guard_risk_rules"}
    stats := gin.H{"tables": gin.H{}, "dsn_masked": "***", "last_rebuild_at": nil}
    for _, t := range tables {
        var n int64
        h.db.WithContext(ctx).Table(t).Count(&n)
        stats["tables"].(gin.H)[t] = n
    }
    response.OK(c, stats)
}

// RebuildSandbox POST /bom-guard/admin/sandbox-rebuild
func (h *BOMGuardHandler) RebuildSandbox(c *gin.Context) {
    // 委托 sandbox client 跑 schema 重建(套用 migrations 001~032)
    if err := h.sandboxCli.Rebuild(ctx); err != nil {
        response.Error(c, 500, "重建失败: "+err.Error())
        return
    }
    response.OK(c, gin.H{"rebuilt_at": time.Now()})
}
```

**SandboxStats 需要 sandbox client 提供 `Rebuild` 方法**,检查 `internal/pkg/sandbox/client.go` 是否已有;若没有,新增:
```go
func (c *Client) Rebuild(ctx context.Context) error {
    // 1) DROP DATABASE manufacturing_sandbox
    // 2) CREATE DATABASE manufacturing_sandbox
    // 3) 按顺序执行 migrations/0*.sql
    return c.applyMigrations(ctx)
}
```

**文件:** `d:\dev\manufacturing-base-trae\backend-go\internal\api\router\router.go` L668 之后追加:
```go
adminGroup := bg.Group("/admin")
adminGroup.Use(middleware.RequirePermission(authSvc, "system:admin"))
{
    adminGroup.GET("/sandbox-stats", bomGuardHandler.SandboxStats)
    adminGroup.POST("/sandbox-rebuild", bomGuardHandler.RebuildSandbox)
}
```

**长度预估:**
- 前端页面 ~180 行
- 后端 handler 追加 ~50 行 + sandbox client ~40 行 + router 8 行

### 1.4 G4 — `router/index.ts` 注册新路由

**文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\router\index.ts`

**位置:** L193-197 之间(`settings/users` 之后、`settings/roles` 之前或之后)插入:
```ts
// BOM 安全机制
{ path: 'bom/approval-center', name: 'bom-approval-center', component: () => import('@/views/bom/approval-center.vue'), meta: { requiresAuth: true, module: 'production' } },
{ path: 'settings/bom-sandbox', name: 'settings-bom-sandbox', component: () => import('@/views/settings/bom-sandbox-settings.vue'), meta: { requiresAuth: true, module: 'system' } },
```

### 1.5 G5 — `AppShell.vue` 导航入口

**文件:** `d:\dev\manufacturing-base-trae\frontend-vue\src\layouts\AppShell.vue`

**实现要点:**
- 在"生产管理"分组内(若有,或新建"BOM 安全"分组)追加 2 个 menu-item:
  ```vue
  <n-menu-item key="bom-approval-center" @click="$router.push('/bom/approval-center')">
    🔒 BOM 审批中心
  </n-menu-item>
  ```
- 在"系统设置"分组内追加:
  ```vue
  <n-menu-item key="settings-bom-sandbox" @click="$router.push('/settings/bom-sandbox')">
    🛡️ 沙箱设置
  </n-menu-item>
  ```
- 用 `v-if="auth.permissions?.includes('production:*') || auth.permissions?.includes('system:admin')"` 权限控制显示

**注意:** 实际菜单数据结构按 AppShell.vue 现有写法调整(可能用 `menuOptions` 数组 + renderMenu)。

---

## 2. 后端单测与 E2E(G6-G8)

### 2.1 G6 — 8 个后端 service 单测

**新建文件**(全部位于 `backend-go/internal/service/bomguard/`):

| # | 文件 | 关键测试点 |
|---|------|-----------|
| 1 | `audit_log_service_test.go` | Record 入库 / List 按 actor+action 过滤 / 失败 result 也入库 |
| 2 | `backup_service_test.go` | CreateSnapshot 全表 JSON round-trip / Hash 一致性 / 过期清理 |
| 3 | `risk_service_test.go` | Evaluate 矩阵正确性(load/delete→high) / GetRequiredLevels 与 risk_level 对应 |
| 4 | `session_service_test.go` | Open/ApplyEdit/Transition 状态机 / expire_at 24h |
| 5 | `approval_service_test.go` | 1/2/3 级审批通过/拒绝 / 密码错误 / approve 后状态变 approved |
| 6 | `staging_service_test.go` | 写入沙箱库 + 校验报告 / FK 失败时 staging 失败 |
| 7 | `commit_service_test.go` | 事务原子性(子步骤失败整体回滚) / 写主库后 audit log 同步 |
| 8 | `rollback_service_test.go` | 按快照还原 / 跨表还原 / 还原后 audit log 记录 restore |

**测试技术:**
- 数据库:用 `glebarez/sqlite` 内存库(`file::memory:?cache=shared`),无需 MySQL
- 哈希:用同一份 `crypto/sha256`
- bcrypt:`golang.org/x/crypto/bcrypt` cost=4(快)
- mock:不引入 mock 框架,直接构造 fixture 数据

**验证命令:**
```powershell
cd d:\dev\manufacturing-base-trae\backend-go
go test ./internal/service/bomguard/... -v -count=1
```

**目标:** 8 文件全过,覆盖率 ≥ 70%(因 staging/rollback 涉及真实 MySQL 难以 100% 覆盖)

### 2.2 G7 — `e2e_bom_guard.ps1`

**新文件:** `d:\dev\manufacturing-base-trae\backend-go\scripts\e2e_bom_guard.ps1`

**5 个场景(对齐 v1.0 §8.2):**

```powershell
# 场景 1:正常链路
#   1) 登录获取 JWT
#   2) 打开 project 级 BOM 沙箱
#   3) applyEdit 3 次(create/update/delete 物料)
#   4) validate + backup
#   5) submitApproval (action=update, 1 级密码)
#   6) submitStep (level=1, 密码=test1234)
#   7) pushStaging
#   8) stagingReport (断言 overall=pass)
#   9) commit
#   10) 验证主库 boms/bom_items 真的有变更 + audit log 有 commit success

# 场景 2:回滚
#   1) 复用场景 1 留下的 snapshot id
#   2) rollbackToSnapshot
#   3) 验证主库恢复

# 场景 3:高危三重审批
#   1) 打开 product 级沙箱
#   2) submitApproval (action=delete, 期望 required_levels=3)
#   3) submitStep 2 次拒绝 → 期望 status=rejected

# 场景 4:staging 失败
#   1) 提交一个 FK 冲突的 edit(不存在的 bom_id)
#   2) pushStaging → 期望 overall=fail + violations 非空

# 场景 5:密码错误
#   1) submitStep with wrong password → 期望 401/403
#   2) 连续 3 次 → 锁定(若实现)
```

**实现注意:**
- 头部加载 `.env` + 启动 `cmd/server` 后台进程
- 用 `Invoke-RestMethod` 调用 17 端点
- 退出码:0=全过,1=有失败
- 末尾 kill 后台进程

### 2.3 G8 — `frontend-vue/e2e/bom-guard.spec.ts`

**新文件:** `d:\dev\manufacturing-base-trae\frontend-vue\e2e\bom-guard.spec.ts`

**Playwright 冒烟用例:**
1. 登录 → 进入 `/bom/approval-center` → 看到空态或列表
2. 进入 `/production/products` → 选中一行 → 看到 🛡️ 开启沙箱 按钮
3. 点击开启沙箱 → 弹 dialog → 确认 → 工具栏变 "编辑中"
4. 点 💾 创建快照 → 工具栏变 "已备份"
5. 点 📋 提交审核 → 弹 BomApprovalDialog → 选 action=update → 提交
6. 进入审批中心 → 看到"我提交的"有记录
7. 模拟审批人账号登录 → 看到"待我审核" → 批准

**目标:** 5 关键路径,跑通 + 截图存档到 `e2e/screenshots/bom-guard/`

---

## 3. 文档归档(G9-G10)

### 3.1 G9 — 3 个文档

**新文件 1:** `d:\dev\manufacturing-base-trae\docs\01-architecture\07-bom-data-safety-architecture.md`

**内容大纲(基于 v1.0 §2-3 + 0.2 节 bug 修复记录):**
- 架构目标与适用范围
- 8 层防护链图(READ → SANDBOX → VALIDATE → BACKUP → PERMISSION → APPROVAL → STAGING → COMMIT)
- 数据流(写操作 vs 读操作)
- 数据库表关系图(bom_guard_* 6 张表 ER)
- 与 v2 (bom_safety.go) 的并存说明
- 风险等级矩阵(action × scope → risk_level + required_levels)
- 事务边界图解
- 沙箱库重建流程

**新文件 2:** `d:\dev\manufacturing-base-trae\docs\03-api\08-bom-guard-api.md`

**内容大纲:**
- 17 端点总表(method/path/权限/说明)
- 每个端点:curl 示例 + 响应 JSON 片段 + 错误码
- 完整调用链示例(场景 1 全链路 curl 拼接)
- 字段长度限制、必填项

**新文件 3:** 修改 `d:\dev\manufacturing-base-trae\docs\CHANGELOG.md`

**追加条目:**
```markdown
## v3.2 (2026-07-09) — BOM 数据安全编辑与数据保护机制

### 新增
- BOM 安全沙箱(独立 MySQL 库 `manufacturing_sandbox`)
- 操作前全表 JSON 快照(bom_guard_pre_snapshots)
- 多级审批流(1/2/3 级 + bcrypt 密码)
- 测试库验证(manufacturing_sandbox 写入 + 一致性校验)
- 一键回滚(按快照 / 按会话)
- 操作日志(读取/编辑/测试/审核/写回/回滚/备份全覆盖)
- 8 个 Vue 组件 + Pinia store + 17 API 端点
- 6 张 guard 数据库表

### 修改
- 无侵入(现有 12+ BOM 写接口读路径零变更,写路径走 guard 链路)
- 文档:bom-data-safety-design-v1 / impl-v1 / sprint7-impl-v2 / impl-v3

### 已修复
- BOMGuard\* 模型未注册到 AutoMigrate(导致 6 张表未创建)
- 032 迁移 `bom_risk_rules` 表名错配(应为 bom_guard_risk_rules)
- 旧版 bom_safety.go 与新版 bom_guard.go 概念重叠已加并存注释
```

### 3.2 G10 — `project_memory.md` 更新

**文件:** `c:\Users\Pheobus\.trae-cn\memory\projects\-d-dev-manufacturing-base-trae\project_memory.md`

**追加条目(在"BOM Studio 组件化迁移计划"之后):**
```markdown
## 已完成的 BOM 数据安全机制(v3.2,2026-07-09)
- 8 层防护链:读 → 沙箱 → 校验 → 备份 → 权限 → 审核 → staging → 提交
- 独立 MySQL 沙箱库 manufacturing_sandbox(套用全部 migrations)
- 6 张新表:bom_guard_pre_snapshots/operation_logs/approval_requests/approval_steps/sandbox_sessions/risk_rules
- 8 个后端 service(bomguard 目录)+ 17 端点(/api/v1/bom-guard/*)
- 9 个前端组件 + Pinia store + 类型/API 封装
- 3 BOM 视图全部接入(项目级/批次级/产品级)
- 审批中心 + 沙箱设置页
- 风险等级矩阵:delete/sync/rollback 必 3 级;batch 2 级;其他 1 级
- 操作日志覆盖读/编辑/测试/审核/写回/备份/回滚
- 写主库走单一事务,失败自动回滚到操作前快照
- 测试:8 个 _test.go + e2e_bom_guard.ps1 5 场景 + 前端 Playwright
- 文档:docs/01-architecture/07-...md + docs/03-api/08-...md + CHANGELOG v3.2
```

---

## 4. .env 验证(G11)

**文件:** `d:\dev\manufacturing-base-trae\.env`

**验证内容:** 包含 `BOM_SANDBOX_DSN=...` 键

**缺失处理:** 在文件末尾追加(不修改既有键):
```ini
# BOM 安全沙箱
BOM_SANDBOX_DSN=root:123456@tcp(localhost:3306)/manufacturing_sandbox?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true
BOM_SANDBOX_REFRESH_INTERVAL=3600
BOM_PRE_SNAPSHOT_TTL_DAYS=30
```

(若 `DB_PASSWORD` 与沙箱 DSN 中的密码不一致,需根据实际 root 密码调整)

---

## 5. 实施顺序(2 个工作日,11 个子任务)

按依赖排序,前置任务阻塞后续:

| # | 任务 | 估时 | 依赖 | 文件数 |
|---|------|------|------|--------|
| **T1** | G11 验证 .env + 缺则追加 | 5 min | — | 1 |
| **T2** | G1 project-bom.vue 集成(嵌入 BomGuardIntegration) | 10 min | — | 1 |
| **T3** | 后端补 SandboxStats + RebuildSandbox 端点 + sandbox.Rebuild() + router 注册 | 45 min | T1 | 3 |
| **T4** | G2 新建 approval-center.vue(3 栏 + 轮询 + dialog) | 1.5h | — | 1 |
| **T5** | G3 新建 bom-sandbox-settings.vue(统计 + 重建) | 1h | T3 | 1 |
| **T6** | G4 router 注册 2 个新路由 | 5 min | T4, T5 | 1 |
| **T7** | G5 AppShell.vue 导航加 2 入口(权限控制) | 20 min | T6 | 1 |
| **T8** | G6 8 个后端 service 单测 | 3h | — | 8 |
| **T9** | G7 e2e_bom_guard.ps1 5 场景 | 2h | T3 | 1 |
| **T10** | G8 frontend e2e/bom-guard.spec.ts | 1.5h | T2, T4, T5, T6 | 1 |
| **T11** | G9 + G10 3 文档 + CHANGELOG + project_memory | 1h | T2-T10 | 4 |

**总计:** ~11 工作小时 / 1.4 人日

---

## 6. 验证与完成判定(DoD)

- [ ] **T1**:`.env` 含 `BOM_SANDBOX_DSN`
- [ ] **T2**:`/bom/project` 路由下工具栏显示 🛡️ 开启沙箱 按钮;HMR 无 TS 报错
- [ ] **T3**:`go build ./...` 无 error;`GET /api/v1/bom-guard/admin/sandbox-stats` 返回 200 + 6 张表行数
- [ ] **T4**:`/bom/approval-center` 路由可访问;三栏 tab 可切换;待我审核/我提交的 数据从后端拉取成功
- [ ] **T5**:`/settings/bom-sandbox` 可访问;DSN 脱敏显示;6 张表行数正确;admin 角色可见"重建"按钮
- [ ] **T6**:两条新路由 `bom-approval-center` / `settings-bom-sandbox` 已注册
- [ ] **T7**:AppShell 侧栏可见 2 个新入口;非 admin 角色不显示"沙箱设置"
- [ ] **T8**:`go test ./internal/service/bomguard/...` 8 个 _test.go 全过
- [ ] **T9**:`pwsh ./scripts/e2e_bom_guard.ps1` 5 场景全过(返回码 0)
- [ ] **T10**:`pnpm e2e:bom-guard`(或 npm) 5 路径全过 + 截图存档
- [ ] **T11**:`docs/01-architecture/07-...md` + `docs/03-api/08-...md` + `CHANGELOG.md` v3.2 条目 + `project_memory.md` 摘要全部就位
- [ ] 响应式 1280/1024/768/480 四档在 3 个 BOM 视图 + 审批中心 + 沙箱设置 无溢出
- [ ] 数值四舍五入保留两位小数(用户硬约束)
- [ ] 不引入 iframe(用户硬约束)
- [ ] 现有 BOM 读/列表接口 0 回归(只测 1 个冒烟用例即可)

---

## 7. 风险与回退

| 风险 | 应对 |
|------|------|
| SandboxStats 端点实施时 sandbox client 缺 Rebuild 方法 | 优先实现 Rebuild()(套用 migrations 即可,~40 行) |
| e2e_bom_guard.ps1 启动后端耗时长 | 提前启动 + 复用;最后 cleanup |
| 前端 Playwright 缺浏览器二进制 | 用 `npx playwright install chromium` 前置;若失败改用 VRT 截图对比 |
| 8 个单测全用 sqlite 可能与 MySQL 行为有差(GORM tag) | staging/rollback 用 mysql tag 跳过(`t.Skip("需要 MySQL")`) 或在 testutil 抽公用 |
| project_memory.md 写入可能与系统冲突 | 用 Read 工具先读后 Edit;保留所有旧内容 |
| 用户拒绝整页改动 | 本计划已尽量最小侵入,每个 .vue 都只是 import + 1 段 JSX;G5 导航也只是加 2 项 |

---

## 8. 关键约束(项目硬约束,实施时强制遵守)

- 文档先行:本计划文档即开篇;完成后所有变更同步到本文件 + .trae/documents
- 保留原文档/代码不删:bom_safety.go 已加注释说明并存,不删除
- 外部工具集成最小侵入:bom-guard 是独立子模块,不修改现有 BOM 写接口路径
- 数值四舍五入保留两位小数:不涉及数值,无需关注
- 响应式优先,严禁 iframe:approval-center / sandbox-settings 均用 NGrid + Flexbox
- BOM Studio 不允许 iframe 宿主:9 个新组件全部 Vue SFC,无 iframe
- 按钮必须有功能绑定和交互反馈:9 个新组件都接 store / dialog,均有 hover/click 反馈

---

**批准后立即按 T1→T11 顺序执行。**
