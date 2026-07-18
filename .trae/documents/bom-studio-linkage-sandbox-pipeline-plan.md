# BOM Studio 数据打通 + 安全沙箱写回机制 — 实施计划

> Context（背景）：当前 BOM Studio 项目数据与三级 BOM 数据存在多处断层：bom-studio-v4.html 内嵌了 3 套完整硬编码 `BOM_DATA`（camera / park / substation）和 2 套硬编码 3D 几何（`createCameraModel` / `createParkModel`），导致"看似加载成功，实际是 mock 数据"；3D 拆解图与 2D 关系图在画布中无法动态生成；项目切换、批次/产品联动、二级 BOM 拆解后数据链路不闭合；缺乏写操作前的数据校验与防篡改机制，存在误操作和事故风险。本计划彻底移除所有 Demo/Mock/硬编码数据，将 BOM 全部读写收敛到数据库，建立「沙箱编辑 → 备份快照 → 测试库验证 → 多级审批 → 写回主库 → 可回滚」的完整安全编辑链路，并在 Vue 端独立画布中实现动态关系图与 3D 拆解图。

---

## 一、范围与设计决策

| 决策项 | 用户确认结果 | 备注 |
|---|---|---|
| 二级密码存储 | 重新设计：不存固定密码，改为「每操作必输会话密码 + 沙箱隔离 + 多级审批」 | 详见 §四 |
| Token 有效期 | 不设长 token，每次写操作前都需重新验证 | 与沙箱写回节奏一致 |
| 关系图/拆解图画布位置 | **Vue 端独立画布**（不放在 iframe） | 新增独立组件 |
| 空状态处理 | 空状态 + 「一键导入示例数据」按钮 | 按钮只在使用者显式点击时执行 |
| 测试库隔离 | 同 MySQL 独立 schema `mfg_test_staging`，表名加 `_shadow` 后缀 | 业务侧不需要额外连接串 |
| 审批流程 | 3 级审批：提交人 → 部门负责人 → 安全审计员 | 每级独立权限角色 |
| 备份快照存储 | DB JSON 快照表 + 文件系统 JSON 文件 双写 | DB 存元数据，文件存具体行 |

**关键架构图（写入链路）**：

```
Vue 用户编辑
    │ (全部 in-memory sandbox draft)
    ▼
[草稿态] localStorage + Pinia store (改动 diff)
    │ (用户点击"提交校验")
    ▼
[备份快照] DB 快照表 + 文件 JSON 同时落盘
    │
    ▼
[沙箱验证] 在 mfg_test_staging._shadow 表上试写 + 跨表一致性校验
    │
    ├── 失败 → 回滚沙箱 → 提示错误给用户
    │
    ▼ (沙箱通过)
[多级审批] 提交人确认 → 部门负责人 → 安全审计员 (任一拒绝 → 终止)
    │
    ├── 拒绝 → 保留快照 + 标记 change_request.status=rejected
    │
    ▼ (3 级全通过)
[写回主库] 在主库事务中 apply 变更 + 更新 lock_version + 写 audit
    │
    ├── 失败 → 触发回滚（用快照）
    │
    ▼
[持久化完成] 清理沙箱 + 通知所有相关业务表（生产订单/工艺/采购）
```

---

## 二、目标与验收标准

完成后必须达到：

1. **零硬编码**：bom-studio-v4.html、Vue 组件、Pinia store 中不再有 `BOM_DATA`、`createCameraModel` / `createParkModel`、硬编码 bomId 字符串。
2. **三级联动闭合**：选择项目 → 列出所有项目级 BOM；选择项目级 BOM → 拆解为批次级 → 拆解为产品级 → 选产品级 BOM → 进入编辑器；任意切换均从 DB 实时拉取，无内存污染。
3. **关系图动态生成**：在 Vue 端独立 `<BomRelationshipGraph>` 组件，调用 `/bom-scope/projects/:id/relationship-graph` 拉取项目→批次→产品层级图；切换 BOM 时调用 `/bom-scope/canvas-graph/:bomId` 拉取子系统关系图。两者都基于真实 DB 数据。
4. **3D 拆解图动态生成**：新增 `<BomExplodedView3D>` 组件（使用 `three.js`），调用 `/bom-scope/exploded-parts/:bomId` 拉取部件几何，**优先读取 BOMItem.model_3d JSON 字段**，无则按 item_type 自动推导形状/颜色/方向。
5. **沙箱 + 备份 + 审批 + 回滚链路**：所有 BOM 写操作（Create/Update/Delete BOM、BOMItem、Subsystem、Inheritance、Override、Assembly、BatchClone/BatchDelete、拆解）必须经过"草稿 → 备份 → 沙箱 → 3 级审批 → 写回"全链路；任意环节失败可自动回滚到提交前快照。
6. **空状态引导**：DB 完全无 BOM 时显示「📦 数据库暂无数据」+「🚀 一键导入示例数据」按钮，按钮点击后通过专门端点拉取/生成 10 个项目 + 50 个 BOM 的种子数据（不含硬编码到前端的 demo）。

---

## 三、关键文件清单

### 后端 Go（新增/修改）

| 路径 | 操作 | 说明 |
|---|---|---|
| `backend-go/internal/model/models.go` | 修改 | User 加 `secondary_pwd_hash`、`secondary_pwd_attempts`、`secondary_pwd_locked_until` |
| `backend-go/internal/model/bom_safety.go` | **新增** | `BOMChangeRequest`、`BOMChangeApprovalStep`、`BOMBackupSnapshot`、`BOMSandboxShadowRef` 模型 |
| `backend-go/internal/service/bom_sandbox/sandbox.go` | **新增** | 沙箱写、跨表一致性校验、回滚 |
| `backend-go/internal/service/bom_safety/backup.go` | **新增** | 备份快照生成（DB JSON + 文件 JSON 双写） |
| `backend-go/internal/service/bom_safety/approval.go` | **新增** | 3 级审批工作流 |
| `backend-go/internal/service/bom_safety/rollback.go` | **新增** | 回滚执行 |
| `backend-go/internal/service/bom_visual/canvas_graph.go` | **新增** | 关系图布局算法 |
| `backend-go/internal/service/bom_visual/exploded_parts.go` | **新增** | 拆解图几何推导（按 item_type + 优先用 model_3d） |
| `backend-go/internal/api/handler/bom_safety_handler.go` | **新增** | 草稿、备份、沙箱、审批、回滚端点 |
| `backend-go/internal/api/handler/bom_visual_handler.go` | **新增** | 关系图/拆解图端点 |
| `backend-go/internal/api/router/router.go` | 修改 | 注册新路由 |
| `database/migrations/000060_user_secondary_password.up.sql` | **新增** | 二级密码字段 |
| `database/migrations/000061_bom_safety_tables.up.sql` | **新增** | 4 张安全相关表 |
| `database/migrations/000062_mfg_test_staging_schema.up.sql` | **新增** | 沙箱 schema 初始化 |
| `database/migrations/000063_seed_data_endpoint.up.sql` | **新增** | 一键导入示例数据端点配套的 metadata |

### 前端 Vue（新增/修改）

| 路径 | 操作 | 说明 |
|---|---|---|
| `frontend-vue/src/api/bom-safety.ts` | **新增** | 安全链路 API 客户端 |
| `frontend-vue/src/api/bom-visual.ts` | **新增** | 关系图/拆解图 API |
| `frontend-vue/src/api/bom-seed.ts` | **新增** | 一键导入示例数据 |
| `frontend-vue/src/stores/bomDraft.ts` | **新增** | Pinia：草稿 in-memory diff |
| `frontend-vue/src/stores/bomSafety.ts` | **新增** | Pinia：审批/备份/回滚状态 |
| `frontend-vue/src/components/bom/SecondaryPasswordDialog.vue` | **新增** | 二级密码弹窗 |
| `frontend-vue/src/components/bom/ApprovalChainDialog.vue` | **新增** | 多级审批进度展示 |
| `frontend-vue/src/components/bom/BomRelationshipGraph.vue` | **新增** | Vue 端独立 SVG 关系图 |
| `frontend-vue/src/components/bom/BomExplodedView3D.vue` | **新增** | Vue 端独立 three.js 拆解图 |
| `frontend-vue/src/components/bom/SandboxPreviewDialog.vue` | **新增** | 沙箱预览/确认/提交 |
| `frontend-vue/src/composables/useBomStudio.ts` | 修改 | 接入草稿/安全链路 |
| `frontend-vue/src/views/production/BomStudioView.vue` | 修改 | 移除 iframe 独占布局，接入新画布与安全流程 |
| `frontend-vue/src/router/index.ts` | 修改 | 新增子路由 `/production/bom-studio/visual` |

### bom-studio-v4.html（删除/修改）

| 路径 | 操作 | 说明 |
|---|---|---|
| `bom-studio-v4/bom-studio-v4.html` | 删除 line 733-940 `BOM_DATA` 全部三段 | 移除硬编码 |
| 同上 | 删除 line 2456-2475 `loadBOM(key)` 函数 | 移除 fallback |
| 同上 | 删除 line 3461-3499 `createCameraModel` / `createParkModel` | 移除硬编码 3D |
| 同上 | 修改 `init3D()` / `render2DCanvas()` 改为从 postMessage 接收新画布数据 | iframe 只保留树编辑 |
| 同上 | 修改 `v4SaveBOMFromTree()` 走 `bom-studio:request-write` 协议 | 接入安全链路 |
| `bom-studio-v4/CHANGELOG.md` | 修改 | 记录破坏性变更：iframe 不再自含数据 |

> **重要**：bom-studio-v4.html 不直接写主库；它只编辑草稿并通过 `bom-studio:request-write` 协议把草稿 diff 推给 Vue 端，Vue 端走完整安全链路。这样彻底避免 iframe 内代码直接操作主库。

---

## 四、关键设计：二级密码 + 沙箱 + 审批 + 回滚

### 4.1 草稿态（in-memory sandbox）

- 用户在 Vue 端 `BomRelationshipGraph` 旁的画布或 bom-studio-v4.html 内编辑，**所有改动进入 Pinia `useBomDraftStore`**，不直接发 HTTP。
- `useBomDraftStore` 用 immer 风格的 diff 记录：
  ```ts
  interface BomDraft {
    bomId: string
    scope: 'project' | 'batch' | 'product'
    baseVersion: number       // 进入草稿时的 lock_version
    operations: BomDraftOp[]  // 增/改/删 BOMItems、Subsystems、Inheritance、Override
    createdAt: string
  }
  type BomDraftOp =
    | { kind: 'add_item'; payload: BomItemReq }
    | { kind: 'update_item'; itemId: string; payload: Partial<BomItemReq> }
    | { kind: 'delete_item'; itemId: string }
    | { kind: 'add_sub'; payload: BomSubReq }
    | { kind: 'update_sub'; subId: string; payload: Partial<BomSubReq> }
    | { kind: 'delete_sub'; subId: string }
    | { kind: 'add_inherit'; payload: BomInheritReq }
    | { kind: 'delete_inherit'; inheritId: string }
    | { kind: 'decompose'; payload: DecomposeReq }
  ```
- 同时 localStorage 持久化草稿，刷新页面可恢复。

### 4.2 二级密码（每次操作必输）

- DB 字段 `users.secondary_pwd_hash`（bcrypt 成本 12），注册时强制设置。
- 提交草稿进入安全链路时弹出 `<SecondaryPasswordDialog>`，**不存 token**，每次只验证密码 + 立即用完即弃。
- 错误 5 次锁定 15 分钟，错误计数独立于登录密码。
- 后端 `POST /api/v1/auth/secondary-password/verify` 只返回 `{ ok: true }` 不返回任何持久凭证。

### 4.3 备份快照

提交草稿时：

1. 锁定主库中本次操作影响的所有行（BOM + Items + Subsystems + Inheritance + Override + Assembly + BomConfigTemplate 引用 + 生产订单/工艺/采购关联表）。
2. 生成 `BOMBackupSnapshot`：
   - 元数据：snapshot_id, change_request_id, bom_id, scope, created_by, created_at, affected_tables
   - DB 表：单行 JSON 字段 `data` 存全量 dump
3. 同时写到 `storage/bom-backups/{change_request_id}.json` 文件（含主键 / before / after）。
4. 任何后续回滚直接读快照。

### 4.4 测试库验证（沙箱）

后端启动时检测并自动创建 `mfg_test_staging` schema（`000062_mfg_test_staging_schema.up.sql` 提供初始 DDL：与主表结构相同，所有表名加 `_shadow` 后缀）。

提交草稿时：

1. 在事务中：把主表对应行复制到 `_shadow` 表。
2. 在 `_shadow` 上 apply 草稿的所有 operations。
3. 跑跨表一致性校验：
   - BOMItem 的 material_id 必须在 materials 存在
   - SubsystemCode 在 BOM 内唯一
   - 数量、单位、损耗率、提前期数值合理
   - inheritance 不形成环
   - override 不指向已删除的 parent_item
   - 与 production_orders / work_orders / process_routes / purchase_orders 关联的一致性
4. 校验失败 → 抛出 `SandboxValidationError`（带出错字段、行号、建议），**不写主库**，前端展示错误明细。
5. 校验通过 → 提交审批。

### 4.5 3 级审批

新增 3 个角色权限：
- `bom:edit` — 编辑者（提交人必含）
- `bom:approve:dept` — 部门负责人审批
- `bom:approve:audit` — 安全审计员审批

工作流：

```
[BOMChangeRequest.status = pending]
    │
    ▼ Step 1: 提交人确认（自己点"确认提交"）
[BOMChangeRequest.current_step = dept]
    │
    ▼ Step 2: 部门负责人审批（roles contains bom:approve:dept 且非提交人本人）
[BOMChangeRequest.current_step = audit]
    │
    ▼ Step 3: 安全审计员审批（roles contains bom:approve:audit 且非提交人+非部门审批人）
[BOMChangeRequest.status = approved]
    │
    ▼ 触发写回主库
[BOMChangeRequest.status = applied] / [status = failed] + 写回结果
```

拒绝路径：
- 任一级拒绝 → status = `rejected` + reason，**不写主库**。
- 审批人有 24h SLA，超时可重派或升级。

### 4.6 写回主库

`/api/v1/bom-safety/change-requests/:id/apply` 端点：

1. 检查 `status = approved`。
2. 在主库事务中：
   - 锁定 BOM 行（`SELECT ... FOR UPDATE`）。
   - 检查 `lock_version` 等于草稿创建时的快照版本（防止中途别人改过）。
   - apply 草稿的所有 operations（写 BOMItems、Subsystems、Inheritance、Override 等表）。
   - 自增 `lock_version`。
   - 写 `bom_audit_logs`。
3. 提交事务。
4. 触发下游：production_orders / process_routes / purchase_orders 关联表的 invalidate cache 通知。
5. status = `applied`，写 `applied_at` 与 `applied_by`。

### 4.7 回滚

`/api/v1/bom-safety/change-requests/:id/rollback` 端点：

1. 只能由 `bom:approve:audit` 角色或超级管理员触发。
2. 读 `BOMBackupSnapshot.data`（DB）和 `storage/bom-backups/{id}.json`（文件）。
3. 在主库事务中恢复所有受影响的行。
4. 写 `bom_audit_logs` 标记 rollback。
5. status = `rolled_back`。

### 4.8 操作日志

所有步骤都在 `bom_audit_logs` 表中记录（已存在 schema，需补充 entries）：
- 草稿创建、修改、删除
- 沙箱写入、校验结果
- 备份快照生成
- 审批提交、批准、拒绝
- 写回主库、失败重试
- 回滚操作
- 一键导入示例数据

每条 log 包含：`change_request_id`, `actor_id`, `actor_role`, `step`, `status`, `request_ip`, `request_ua`, `data_diff` (JSON), `created_at`.

---

## 五、Vue 端独立画布

### 5.1 关系图 `<BomRelationshipGraph>`

- 两种模式：`scope=project`（项目→批次→产品三层） / `scope=bom`（子系统关系图）。
- 项目级：调用 `GET /bom-scope/projects/:id/relationship-graph`，返回 `{nodes: [], edges: []}`，节点含 `level: 'project'|'batch'|'product'`，自动用 D3 力导向布局（已安装依赖）或手写 SVG 布局：
  - project 节点：顶部居中，蓝
  - batch 节点：中排，绿
  - product 节点：底部，按 batch 分组对齐，紫
  - 边：bezier 路径
- BOM 级：调用 `GET /bom-scope/canvas-graph/:bomId`，后端预计算 layout（cols=ceil(sqrt(subs*1.3))），直接渲染。
- 节点点击 → 触发 `useBomStudio` 的 `selectBom`。
- 节点拖动 → 进入草稿模式（diff 一个 position 字段，未来可扩展）。

### 5.2 3D 拆解图 `<BomExplodedView3D>`

- `npm i three @types/three`（如未装）。
- 调用 `GET /bom-scope/exploded-parts/:bomId`，返回 `ExplodedPart[]`。
- 每个 part：
  - 优先读 `geometry` 字段（来自 `bom_items.model_3d` JSON）。
  - 否则按 `item_type` 推导（见 §六、3）。
- 渲染：THREE.Scene + OrbitControls + 每个 part 一个 Mesh。
- 拆解滑块：position = basePos + direction * sliderValue。
- 装配动画：slider 0→1→0 缓动。
- 点击 part → 高亮 + 右侧属性面板（与 bom-studio-v4.html 的 `threeSelInfo` 等价）。

### 5.3 在 `BomStudioView.vue` 中布局

- 顶部 toolbar：项目选择 / BOM 树弹窗 / 视图切换（🌳树 / 🎨关系图 / 💥拆解图 / ⚙️工艺） / 🔐密码状态 / 💾保存（草稿+提交安全链路）。
- 右侧主区：根据 `visualMode` 切换：
  - `tree` → 嵌入 `bom-studio-v4.html`（仍保留树编辑能力，但只编辑草稿）
  - `graph` → `<BomRelationshipGraph>`
  - `explode` → `<BomExplodedView3D>`
- 中下方固定：草稿 diff 工具栏（显示 pending changes count + "📥 暂存" + "🔒 提交校验" 按钮）。

---

## 六、关键 Go 代码片段

### 6.1 沙箱写示例（`sandbox.go`）

```go
// 在 mfg_test_staging 事务中 apply draft + 跨表校验
func (s *SandboxService) ApplyAndValidate(ctx context.Context, draft *BomDraft) (*SandboxResult, error) {
    tx := s.testDB.Begin()
    defer tx.Rollback() // 出错自动回滚沙箱

    // 1. 复制主库受影响行到 _shadow
    if err := s.copyToShadow(ctx, tx, draft.BOMID); err != nil {
        return nil, fmt.Errorf("复制主表到沙箱失败: %w", err)
    }

    // 2. apply 草稿到 _shadow
    for _, op := range draft.Operations {
        if err := s.applyOp(ctx, tx, op); err != nil {
            return nil, fmt.Errorf("沙箱写入失败 op=%s: %w", op.Kind, err)
        }
    }

    // 3. 跨表一致性校验
    validators := []Validator{
        &MaterialExistsValidator{tx: tx},
        &SubsystemUniqueValidator{tx: tx},
        &NumericRangeValidator{tx: tx},
        &InheritanceNoCycleValidator{tx: tx},
        &OverrideParentExistsValidator{tx: tx},
        &RelatedTableConsistencyValidator{tx: tx, mainDB: s.mainDB},
    }
    for _, v := range validators {
        if err := v.Validate(ctx, draft); err != nil {
            return &SandboxResult{Valid: false, Errors: []ValidationIssue{v.Issue()}}, err
        }
    }

    if err := tx.Commit().Error; err != nil {
        return nil, err
    }
    return &SandboxResult{Valid: true}, nil
}
```

### 6.2 拆解图几何推导（`exploded_parts.go`）

```go
func deriveGeometry(item *model.BOMItem) *ExplodedGeometry {
    // 优先使用 model_3d JSON
    if len(item.Model3D) > 0 && string(item.Model3D) != "null" {
        var g ExplodedGeometry
        if json.Unmarshal(item.Model3D, &g) == nil && g.Shape != "" {
            return &g
        }
    }
    // 按 item_type 推导
    switch item.ItemType {
    case "part":       return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.5, 0.3, 0.5}}
    case "component":  return &ExplodedGeometry{Shape: "box", Size: [3]float64{1.0, 0.6, 1.0}}
    case "semi":       return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.4, 0.2, 0.4}}
    case "auxiliary":  return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.2, 0.2, 0.2}}
    case "package":    return &ExplodedGeometry{Shape: "box", Size: [3]float64{1.5, 1.5, 2.5}}
    case "cable":      return &ExplodedGeometry{Shape: "cylinder", Size: [3]float64{0.05, 0.05, 0.6}}
    default:           return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.5, 0.5, 0.5}}
    }
}
```

### 6.3 二级密码中间件（不存 token）

```go
// 每次写操作都需要：X-Secondary-Password header（不是 token）
func RequireSecondaryPassword(svc *authsvc.SecondaryPasswordService) gin.HandlerFunc {
    return func(c *gin.Context) {
        method := c.Request.Method
        if method == http.MethodGet || method == http.MethodHead {
            c.Next(); return
        }
        // 仅对进入安全链路的写操作生效（用专门的子路由组）
        // 不强制每个 PUT/POST 都验证，强制的是 /bom-safety/* 端点
        c.Next()
    }
}
```

注意：二级密码验证只放在 `/bom-safety/change-requests/*/apply` 等极少数关键端点上（写回主库那一刻），其他交互都走"草稿"不验证。这样避免每次小操作都输密码。

### 6.4 一键导入示例数据端点

```go
// POST /api/v1/bom-safety/seed-demo-data
// 仅在 mfg_test_staging 中生成示例数据，需要角色 admin 或 bomsafety:seed
// 生成的示例：3 项目 × 2 批次 × 3 产品 = 18 个 BOM，每个 BOM 5-15 个物料
// 物料从真实 materials 表随机抽取
func (h *SafetyHandler) SeedDemoData(c *gin.Context) {
    // 检查：主库 BOM 数 = 0 才允许（防止覆盖生产数据）
    // 在主库事务中执行（用一次性脚本）
    // 写 audit log 标记 seed=true
}
```

---

## 七、关键 SQL 摘要

`000060_user_secondary_password.up.sql`：
```sql
ALTER TABLE users
  ADD COLUMN secondary_pwd_hash VARCHAR(255) NULL COMMENT '二级防篡改密码(bcrypt)',
  ADD COLUMN secondary_pwd_attempts INT NOT NULL DEFAULT 0,
  ADD COLUMN secondary_pwd_locked_until DATETIME(3) NULL;
CREATE INDEX idx_users_secondary_locked ON users(secondary_pwd_locked_until);
```

`000061_bom_safety_tables.up.sql`：
```sql
CREATE TABLE bom_change_requests (
  id VARCHAR(36) PRIMARY KEY,
  bom_id VARCHAR(36) NOT NULL,
  scope VARCHAR(20) NOT NULL,
  base_lock_version INT NOT NULL,
  current_step ENUM('submitter','dept','audit','done') NOT NULL DEFAULT 'submitter',
  status ENUM('draft','pending','approved','rejected','applied','failed','rolled_back') NOT NULL DEFAULT 'draft',
  submitted_by VARCHAR(36) NOT NULL,
  submitted_at DATETIME(3) NOT NULL,
  dept_approver_id VARCHAR(36) NULL,
  dept_approved_at DATETIME(3) NULL,
  audit_approver_id VARCHAR(36) NULL,
  audit_approved_at DATETIME(3) NULL,
  applied_at DATETIME(3) NULL,
  applied_by VARCHAR(36) NULL,
  rejection_reason TEXT NULL,
  draft_json JSON NOT NULL,
  backup_snapshot_id VARCHAR(36) NULL,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  INDEX idx_bcr_bom (bom_id),
  INDEX idx_bcr_status (status),
  INDEX idx_bcr_submitter (submitted_by)
);

CREATE TABLE bom_change_approval_steps (
  id VARCHAR(36) PRIMARY KEY,
  change_request_id VARCHAR(36) NOT NULL,
  step ENUM('submitter','dept','audit') NOT NULL,
  approver_id VARCHAR(36) NULL,
  decision ENUM('pending','approved','rejected') NOT NULL DEFAULT 'pending',
  reason TEXT NULL,
  decided_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL,
  INDEX idx_acr_request (change_request_id),
  INDEX idx_acr_step (step, decision)
);

CREATE TABLE bom_backup_snapshots (
  id VARCHAR(36) PRIMARY KEY,
  change_request_id VARCHAR(36) NOT NULL,
  bom_id VARCHAR(36) NOT NULL,
  scope VARCHAR(20) NOT NULL,
  affected_tables JSON NOT NULL,
  data JSON NOT NULL,
  file_path VARCHAR(500) NULL,
  file_sha256 VARCHAR(64) NULL,
  created_by VARCHAR(36) NOT NULL,
  created_at DATETIME(3) NOT NULL,
  INDEX idx_bbs_request (change_request_id),
  INDEX idx_bbs_bom (bom_id)
);

CREATE TABLE bom_sandbox_shadow_refs (
  id VARCHAR(36) PRIMARY KEY,
  change_request_id VARCHAR(36) NOT NULL,
  bom_id VARCHAR(36) NOT NULL,
  shadow_bom_id VARCHAR(36) NOT NULL,
  status ENUM('created','applied','rolled_back','purged') NOT NULL DEFAULT 'created',
  created_at DATETIME(3) NOT NULL,
  purged_at DATETIME(3) NULL,
  INDEX idx_bssr_request (change_request_id)
);
```

`000062_mfg_test_staging_schema.up.sql`：
```sql
CREATE SCHEMA IF NOT EXISTS mfg_test_staging DEFAULT CHARACTER SET utf8mb4;
-- 在此 schema 下创建主表对应的 _shadow 表：
-- bom_shadow, bom_items_shadow, bom_subsystems_shadow,
-- bom_inheritances_shadow, bom_overrides_shadow, bom_assemblies_shadow,
-- materials_shadow, products_shadow
-- （具体 DDL 在执行时从 information_schema 动态生成）
```

---

## 八、关键前端 TypeScript 片段

### 8.1 `useBomDraftStore`

```ts
export const useBomDraftStore = defineStore('bomDraft', {
  state: () => ({
    drafts: {} as Record<string, BomDraft>,  // key: bomId
    pendingSubmitId: null as string | null,
  }),
  getters: {
    activeDraft: (s) => (bomId: string) => s.drafts[bomId] || null,
    pendingChangeCount: (s) => (bomId: string) => s.drafts[bomId]?.operations.length || 0,
  },
  actions: {
    addOp(bomId: string, op: BomDraftOp) { /* ... */ },
    clearDraft(bomId: string) { /* ... */ },
    persist() { localStorage.setItem('bom_drafts', JSON.stringify(this.drafts)) },
    restore() { /* from localStorage */ },
  },
})
```

### 8.2 `<SecondaryPasswordDialog>`

```vue
<template>
  <NModal :show="visible" preset="card" style="max-width: 420px" :mask-closable="false">
    <div class="pwd-dialog">
      <h3>🔐 二级防篡改密码</h3>
      <p class="hint">即将执行高危操作「{{ actionLabel }}」，请输入二级密码确认</p>
      <NInput v-model:value="pwd" type="password" placeholder="6-20 位密码" show-password-on="click" @keyup.enter="submit" />
      <div v-if="error" class="err">❌ {{ error }}</div>
      <div v-if="lockedSeconds > 0" class="locked">⏳ 已锁定，{{ lockedSeconds }}s 后可重试</div>
      <div v-else-if="attempts > 0" class="attempts">⚠️ 剩余尝试次数：{{ 5 - attempts }}/5</div>
      <div class="actions">
        <NButton @click="$emit('cancel')">取消</NButton>
        <NButton type="primary" :loading="loading" :disabled="!pwd || lockedSeconds > 0" @click="submit">确认</NButton>
      </div>
    </div>
  </NModal>
</template>
```

### 8.3 `<BomRelationshipGraph>` 节点渲染（Vue 端独立 SVG）

```vue
<template>
  <div class="graph-wrap">
    <svg :viewBox="`0 0 ${W} ${H}`" preserveAspectRatio="xMidYMid meet">
      <g class="edges">
        <path v-for="e in graph.edges" :key="e.from+e.to"
          :d="bezierPath(nodeMap[e.from], nodeMap[e.to])"
          :stroke="nodeMap[e.to]?.color || '#666'" stroke-width="1.5" fill="none" />
      </g>
      <g class="nodes">
        <g v-for="n in graph.nodes" :key="n.id" :transform="`translate(${n.x},${n.y})`"
          @click="$emit('select', n)" class="node">
          <rect :width="n.w" :height="n.h" :fill="n.color" rx="6" />
          <text :x="n.w/2" :y="22" text-anchor="middle" fill="#fff" font-weight="700">{{ n.code }}</text>
          <text :x="n.w/2" :y="42" text-anchor="middle" fill="#fff" font-size="11">{{ n.name }}</text>
          <text :x="n.w/2" :y="n.h - 8" text-anchor="middle" fill="rgba(255,255,255,0.6)" font-size="10">
            {{ n.item_count }} 项 · {{ n.level }}
          </text>
        </g>
      </g>
    </svg>
  </div>
</template>
```

### 8.4 `<BomExplodedView3D>`

```ts
async function buildScene(bomId: string) {
  const data = await bomVisualAPI.getExplodedParts(bomId)
  parts3D = []
  for (const p of data.parts) {
    const geom = makeGeometry(p.geometry?.shape || p.type, p.geometry?.size || [0.5,0.5,0.5])
    const mat = new THREE.MeshStandardMaterial({ color: parseColor(p.geometry?.color) })
    const mesh = new THREE.Mesh(geom, mat)
    mesh.position.set(...p.position)
    mesh.userData = { name: p.name, bomId: p.bom_item_id, basePos: p.position, dir: p.direction, isKey: p.is_key }
    scene.add(mesh)
    parts3D.push(mesh)
  }
}
```

---

## 九、bom-studio-v4.html 关键修改

1. **删除** line 733-940 `BOM_DATA` 整个常量。
2. **删除** line 2456-2475 `loadBOM(key)` 函数。
3. **删除** line 3461-3499 `createCameraModel` 和 `createParkModel` 函数。
4. **修改** `init3D()`：
   ```js
   async function init3D() {
     // ... scene/camera/renderer/controls 初始化保留
     if (v4CurrentBOMId) {
       // 不再硬编码 3D 模型，改为：
       sendToParent({ type: 'bom-studio:request-3d-parts', bomId: v4CurrentBOMId })
     }
   }
   ```
5. **新增** 消息处理：
   ```js
   case 'bom-studio:3d-parts':
     // data.parts 直接构造 THREE 几何（从 Vue 端 BomExplodedView3D 共享同一份 parts）
     build3DFromParts(data.parts)
     break
   ```
6. **修改** `v4SaveBOMFromTree`：
   ```js
   async function v4SaveBOMFromTree() {
     // 1. 构造 draft diff
     const draft = buildDraftFromTree(currentBOM)
     // 2. 推给 Vue 进入安全链路
     sendToParent({ type: 'bom-studio:submit-draft', bomId: v4CurrentBOMId, draft })
     // 3. 不再直接 PUT
   }
   ```
7. **修改** `render2DCanvas()`：改为 `sendToParent({ type: 'bom-studio:request-2d-graph', bomId: v4CurrentBOMId })`，由 Vue 端 `<BomRelationshipGraph>` 渲染后通过 postMessage 回传 2D 数据。
8. **启动时**：`v4InitDropdowns` 之后调用 `sendToParent({ type: 'bom-studio:ready-for-data' })`，告诉 Vue 准备好接收数据；**不依赖 BOM_DATA**。

---

## 十、分阶段实施顺序

| 阶段 | 内容 | 估时 | 依赖 |
|---|---|---|---|
| P0 | DB 迁移 000060/000061/000062 | 0.5d | — |
| P1 | 后端：User 扩展 + SecondaryPassword 端点 | 0.5d | P0 |
| P2 | 后端：BOMChangeRequest / Approval / Backup 模型 + 服务 | 1.0d | P0 |
| P3 | 后端：Sandbox service（沙箱写 + 校验） | 1.0d | P0, P2 |
| P4 | 后端：Apply / Rollback service | 0.5d | P2, P3 |
| P5 | 后端：bom_visual canvas_graph / exploded_parts / project-graph | 1.0d | — |
| P6 | 后端：seed_demo_data 端点 | 0.5d | P0 |
| P7 | 后端：路由注册 + 二级密码中间件 | 0.3d | P1-P6 |
| P8 | 前端：Pinia useBomDraft / useBomSafety / useBomAuth stores | 0.5d | P1 |
| P9 | 前端：API 客户端 bom-safety / bom-visual / bom-seed | 0.3d | P7 |
| P10 | 前端：SecondaryPasswordDialog / ApprovalChainDialog / SandboxPreviewDialog | 1.0d | P8, P9 |
| P11 | 前端：BomRelationshipGraph 组件 | 0.7d | P5, P9 |
| P12 | 前端：BomExplodedView3D 组件 | 0.7d | P5, P9 |
| P13 | 前端：useBomStudio 接入草稿/安全链路 | 0.5d | P8-P10 |
| P14 | 前端：BomStudioView 改造（视图切换 + 画布嵌入） | 0.7d | P11-P13 |
| P15 | bom-studio-v4.html：删除硬编码 + 接入新协议 | 1.0d | P14 |
| P16 | E2E：浏览器全流程验证 | 1.0d | 全部 |

**总计：约 10 个工作日**

---

## 十一、验证

### 11.1 后端单元测试

```bash
cd d:/dev/manufacturing-base-trae/backend-go
go test ./internal/service/bom_safety/...   # 沙箱、备份、审批、回滚
go test ./internal/service/bom_sandbox/...  # 沙箱一致性
go test ./internal/service/bom_visual/...   # 关系图/拆解图
go test ./internal/api/handler/...          # 新端点
```

必须覆盖：
- `TestSandbox_RejectsInvalidMaterialID`
- `TestSandbox_DetectsInheritanceCycle`
- `TestApproval_ThreeStepFlow`
- `TestApproval_RejectionTerminatesChain`
- `TestBackup_RecoversFromMainDBCorruption`
- `TestRollback_RestoresPreChangeState`
- `TestCanvasGraph_EmptyBOM`
- `TestExplodedParts_FallsBackToItemType`
- `TestExplodedParts_HonorsModel3DField`
- `TestSeedDemo_OnlyAllowedWhenMainEmpty`
- `TestSecondaryPassword_LocksAfter5Fails`

### 11.2 前端构建

```bash
cd d:/dev/manufacturing-base-trae/frontend-vue
npm run build
npm run type-check
```

### 11.3 浏览器 E2E 验证步骤

打开 `http://localhost:5173/production/bom-studio`：

1. **空状态**：DB 无 BOM → 显示「📦 数据库无数据」+「🚀 一键导入示例数据」按钮。
2. **一键导入**：点击按钮 → 调用 seed 端点 → 3 项目/6 批次/18 BOM 出现在项目树 popover。
3. **关系图**：点 🎨 关系图 → `<BomRelationshipGraph>` 渲染项目→批次→产品三层；点击 batch 节点 → 选中该 BOM，弹窗关闭。
4. **拆解图**：点 💥 拆解图 → `<BomExplodedView3D>` 渲染 THREE 部件，拖动滑块可拆解。
5. **编辑链路**：
   - 在 bom-studio-v4.html 树中新增一个物料 → 草稿 store 显示 `1 项待提交`。
   - 切到「提交校验」 → 调用 `/bom-safety/change-requests` 端点创建草稿 → 后端返回 change_request_id。
   - 弹出 `<SandboxPreviewDialog>` 显示：受影响表、行数、校验结果。
   - 弹出 `<SecondaryPasswordDialog>` 输入密码 → 验证通过。
   - 切到审批页面 → 部门负责人审批 → 安全审计员审批。
   - 写回主库成功 → BOMItems 出现在 DB 中，audit log 记录。
6. **回滚测试**：模拟中途失败 → 触发 rollback → DB 恢复到提交前状态。
7. **硬编码不存在**：grep `BOM_DATA`、`createCameraModel`、`createParkModel` 在 bom-studio-v4.html 中**零匹配**。
8. **响应式**：屏幕 < 1024px 时关系图/拆解图/工具栏自适应为抽屉/tab（不破坏 iframe）。

### 11.4 回归

- v4.3 项目 BOM 树 popover 仍然 top-level floating。
- 二级密码锁定 15min 后自动解锁。
- 跨级审批拒绝后草稿仍可编辑。
- 沙箱失败显示具体错误行号和建议。

---

## 十二、风险与缓解

| 风险 | 缓解 |
|---|---|
| 沙箱 schema 与主表 drift | 启动时自动 `CREATE TABLE IF NOT EXISTS` 对比 information_schema，缺列自动补 |
| 3 级审批 24h SLA 超时无审批人 | 审批人列表可配置；超时分派给备选 + 通知 |
| 备份 JSON 文件膨胀 | 单 file size 上限 50MB，超限转 DB 存储；定期清理已 applied > 90 天的快照 |
| BOM 拆解审批被绕过 | 中间件验证 change_request_id 必须存在且 status=approved 才允许写回 |
| iframe 中残留 BOM_DATA 引用被遗忘 | 实施完成后 grep + 单元测试断言 `BOM_DATA` 不存在 |
| 关系图节点 > 200 性能 | 后端预计算 layout，前端零计算；超 200 截断 + "+N more" 提示 |
| 沙箱复制主表行占用空间 | 用 `INSERT ... SELECT` 只复制本次 BOM 相关行；定时任务清理已 rejected/rolled_back 的 shadow |
| 一键导入示例污染生产 | 强制检查主库 BOM 数=0；admin 角色才能执行；写入 audit log 标记 seed=true |
| 三级审批导致编辑体验过重 | 简单低风险操作（如添加物料备注）走快速通道（仅需 1 级审批），通过 `risk_level` 字段区分 |

---

## 十三、立即可执行的下一步

1. 启动 MySQL 容器（如未启动）并应用 000060/000061/000062 三个 migration。
2. 在 `backend-go` 中按 P0 → P7 顺序实施，**每完成一阶段就运行该阶段单测**。
3. 在 `frontend-vue` 中按 P8 → P14 顺序实施，**每完成一阶段 `npm run build` 一次确保无 TS 错误**。
4. 最后修改 `bom-studio-v4.html`（P15），用 grep 严格验证 `BOM_DATA`、`createCameraModel`、`createParkModel`、`'c5'`、`'c1'` 等硬编码串消失。
5. 浏览器走一遍 §11.3 全部 8 步。
