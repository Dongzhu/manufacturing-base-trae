# BOM Studio v4.3 深化开发交付报告

> 交付日期：2026-07-09  
> 关联计划：[bom-studio-v4.3-deepening-design-and-development-plan.md](bom-studio-v4.3-deepening-design-and-development-plan.md)  
> 关联交付：[bom-studio-v4.2-dynamic-integration-delivery.md](bom-studio-v4.2-dynamic-integration-delivery.md) · [bom-studio-v4.4-dynamic-deepening-delivery.md](bom-studio-v4.4-dynamic-deepening-delivery.md)  
> 状态：**已交付**

---

## 1. 执行概览

| 维度 | 数据 |
|------|------|
| 实施日期 | 2026-07-09 |
| 深化方向 | 后端子系统/工序独立 API、Vue 主应用双向联动、V4 子系统 Modal、V4 属性面板可编辑化 |
| 后端新增方法 | 11 个（MetadataService）+ 8 个 handler + 10 个路由 + 1 个模型 + 1 个迁移 |
| 前端新增回调 | 5 个（useBomStudio 回调）+ 4 个 V4 Modal 函数 + 3 个 V4 渲染函数 |
| 测试覆盖 | 11 项 E2E + 8 项 BomStudioEmbed 单元测试 + 6 项 useBomStudio 单元测试 |
| 文件变更 | 新增 6 / 修改 8 |
| 关键指标 | 100% 完成计划项 + 100% 文档同步 |

---

## 2. 后端补全

### 2.1 BOMProcessRoute 模型

**文件**：`backend-go/internal/model/extended.go:312-`

新增独立工序模型，与 BOM 解耦：

```go
type BOMProcessRoute struct {
    ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
    Code         string    `gorm:"size:30;not null;uniqueIndex" json:"code"`
    Name         string    `gorm:"size:100;not null" json:"name"`
    ParentCode   string    `gorm:"size:30;index" json:"parent_code"`
    SortOrder    int       `gorm:"default:0" json:"sort_order"`
    Workstation  string    `gorm:"size:50" json:"workstation"`
    SetupMinutes float64   `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`
    RunMinutes   float64   `gorm:"type:decimal(8,2);default:0" json:"run_minutes"`
    Description  string    `gorm:"type:text" json:"description"`
    LockVersion  int       `gorm:"default:0" json:"lock_version"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
func (BOMProcessRoute) TableName() string { return "bom_process_routes" }
```

**迁移**：`database/migrations/031_bom_process_routes.sql`

- 创建 `bom_process_routes` 表（含 unique uk_code / idx_parent_code / idx_sort_order 索引）
- 插入 9 条种子数据（OP-010 ~ OP-090，相机 BOM 典型工艺路线）

### 2.2 MetadataService（11 个方法）

**文件**：`backend-go/internal/service/production/metadata_service.go`

| 方法 | 行号 | 功能 |
|------|------|------|
| `ListSubsystems(ctx, bomID)` | 52 | 列出全部/按 bom_id 过滤 |
| `GetSubsystem(ctx, id)` | 65 | 按 ID 获取 |
| `CreateSubsystem(ctx, in)` | 77 | 创建（code 唯一性 + 必填校验） |
| `UpdateSubsystem(ctx, id, in)` | 119 | 部分更新 |
| `DeleteSubsystem(ctx, id)` | 155 | 删除（引用检查，409 冲突） |
| `ListProcessRoutes(ctx)` | 198 | 平铺（按 sort_order 排序） |
| `ListProcessRoutesTree(ctx)` | 207 | 树形（parent_code 关联） |
| `GetProcessRoute(ctx, id)` | 233 | 按 ID 获取 |
| `CreateProcessRoute(ctx, in)` | 245 | 创建 |
| `UpdateProcessRoute(ctx, id, in)` | 281 | 更新（联动子级） |
| `DeleteProcessRoute(ctx, id)` | 309 | 删除（子级引用检查） |

**引用检查设计**：
- `DeleteSubsystem`：检查 `bom_items` 表 `subsystem_id` 引用，有则返回 409
- `DeleteProcessRoute`：检查 `bom_process_routes` 子级 + `bom_items.process_stage` 引用

**类型定义**：
```go
type SubsystemCreateInput struct {
    BOMID     string
    Code      string
    Name      string
    SortOrder int
    Remark    string
}

type ProcessRouteInput struct {
    Code         string
    Name         string
    ParentCode   string
    Workstation  string
    SetupMinutes float64
    RunMinutes   float64
    SortOrder    int
    Description  string
}

type ProcessRouteNode struct {
    model.BOMProcessRoute
    Children []ProcessRouteNode `json:"children"`
}
```

### 2.3 Handler（8 个）

**文件**：`backend-go/internal/api/handler/production.go:696-`

| HTTP | Handler | 行号 |
|------|---------|------|
| GET `/production/subsystems` | `ListSubsystems` | 696 |
| GET `/production/subsystems/:id` | `GetSubsystem` | - |
| POST `/production/subsystems` | `CreateSubsystem` | - |
| PUT `/production/subsystems/:id` | `UpdateSubsystem` | - |
| DELETE `/production/subsystems/:id` | `DeleteSubsystem` | - |
| GET `/production/process-routes?tree=1` | `ListProcessRoutes` | 699 |
| GET `/production/process-routes/:id` | `GetProcessRoute` | 718 |
| POST `/production/process-routes` | `CreateProcessRoute` | 738 |
| PUT `/production/process-routes/:id` | `UpdateProcessRoute` | 766 |
| DELETE `/production/process-routes/:id` | `DeleteProcessRoute` | 790 |

**`?tree=1` 支持**：list 接口支持树形返回（`ListProcessRoutesTree`）。

### 2.4 路由注册

**文件**：`backend-go/internal/api/router/router.go:417-427`

```go
pr.GET("/subsystems", handler.ListSubsystems)
pr.POST("/subsystems", handler.CreateSubsystem)
pr.GET("/subsystems/:id", handler.GetSubsystem)
pr.PUT("/subsystems/:id", handler.UpdateSubsystem)
pr.DELETE("/subsystems/:id", handler.DeleteSubsystem)
pr.GET("/process-routes", handler.ListProcessRoutes)
pr.POST("/process-routes", handler.CreateProcessRoute)
pr.GET("/process-routes/:id", handler.GetProcessRoute)
pr.PUT("/process-routes/:id", handler.UpdateProcessRoute)
pr.DELETE("/process-routes/:id", handler.DeleteProcessRoute)
```

**关键点**：静态路由（`/subsystems`）优先于动态路由（`/subsystems/:id`），避免路径冲突。

---

## 3. Vue 主应用双向联动

### 3.1 useBomStudio 5 个回调

**文件**：`frontend-vue/src/composables/useBomStudio.ts:40-46`

```typescript
export interface BomStudioOptions {
  // ... v2.1 既有选项
  onMaterialSelect?: (payload: { materialId: string; nodeIds: string[] }) => void
  onNodeSelect?: (payload: { nodeId: string; materialId?: string; compId?: string }) => void
  onItems?: (payload: { items: any[]; subsystems?: any[] }) => void
  onMetaChange?: (payload: { type: 'favorite' | 'recent'; action: 'add' | 'remove'; materialId: string }) => void
  // v4.3 新增
  onSubsystemCreated?: (payload: {
    bomId: string
    subsystem: { code: string; name: string; sort_order?: number; remark?: string }
  }) => void
  onNodeUpdated?: (payload: { nodeId: string; prop: string; val: any }) => void
}
```

**消息处理**（`handleMessage` switch 追加）：
- `bom-studio:subsystem-created` → `options.onSubsystemCreated?.(data)`
- `bom-studio:node-updated` → `options.onNodeUpdated?.({ nodeId, prop, val })`

### 3.2 BomStudioEmbed.vue 消费回调

**文件**：`frontend-vue/src/views/bom/components/BomStudioEmbed.vue`

**工具栏新增 UI**（在 divider 后）：

```vue
<n-divider vertical />
<n-tag v-if="selectedNodeId" size="small" type="info" data-testid="selected-node-tag">
  🎯 {{ selectedNodeId }}<span v-if="selectedMaterialId" style="opacity:.6"> · {{ selectedMaterialId }}</span>
</n-tag>
<n-tag size="small" type="default" data-testid="bom-stats-tag">
  📊 {{ bomItemCount }} 项 · {{ subsystemCount }} 子系统
</n-tag>
<n-button size="tiny" :disabled="!selectedNodeId" data-testid="focus-node-btn" @click="scrollToNodeInFrame">
  <template #icon><n-icon><locate-outline /></n-icon></template>
  定位节点
</n-button>
```

**回调消费**：

```typescript
const {
  // ... v2.1 既有解构
  onMaterialSelect: ({ materialId, nodeIds }) => {
    if (nodeIds.length > 0) {
      message.info(`物料 ${materialId} 在 BOM 中被 ${nodeIds.length} 个节点使用`, { duration: 2500 })
    }
  },
  onNodeSelect: ({ nodeId, materialId }) => {
    if (nodeId) {
      selectedNodeId.value = nodeId
      selectedMaterialId.value = materialId || null
    }
  },
  onItems: ({ items, subsystems }) => {
    if (Array.isArray(items)) bomItemCount.value = items.length
    if (Array.isArray(subsystems)) subsystemCount.value = subsystems.length
  },
  onSubsystemCreated: ({ bomId, subsystem }) => {
    message.success(`子系统「${subsystem.name}」已创建并关联到 BOM`, { duration: 3000 })
  },
  onNodeUpdated: ({ nodeId, prop, val }) => {
    lastUpdatedProp.value = `${prop}=${val}`
  },
} = useBomStudio({ /* options */ })
```

**主应用 → iframe 反向同步**：

```typescript
function scrollToNodeInFrame() {
  if (!selectedNodeId.value) {
    message.warning('请先在 BOM Studio 中选中一个节点')
    return
  }
  sendToFrame({ type: 'bom-studio:focus-node', nodeId: selectedNodeId.value })
  message.info(`已请求 iframe 定位到节点 ${selectedNodeId.value}`, { duration: 1500 })
}
```

**状态管理**：
- `selectedNodeId: Ref<string | null>`：当前选中节点
- `selectedMaterialId: Ref<string | null>`：选中节点的物料 ID
- `bomItemCount: Ref<number>`：BOM 项数（实时同步）
- `subsystemCount: Ref<number>`：子系统数（实时同步）
- `lastUpdatedProp: Ref<string | null>`：最近更新的属性

---

## 4. V4 子系统 Modal

### 4.1 工具栏按钮

**文件**：`bom-studio-v4/bom-studio-v4.html:341`

```html
<button class="topbar-btn" onclick="openAddSubsystemModal()" title="添加子系统">🏗️ + 子系统</button>
```

### 4.2 Modal HTML

在 addSubsystemModal 中实现完整表单：
- 子系统编码（必填，大写字母数字下划线，2-30 字符）
- 子系统名称（必填）
- 排序（数字，默认基于现有数量 +1）
- 说明（textarea）
- 关联当前 BOM（checkbox，默认勾选）

### 4.3 JavaScript 函数

**`openAddSubsystemModal()`**：
1. 检查是否已选 BOM
2. 预拉取 `/production/subsystems` 用于查重
3. 重置表单字段
4. 显示 Modal，自动 focus 到编码输入框

**`submitAddSubsystem()`**：
1. 校验编码格式（正则 `/^[A-Z0-9_]{2,30}$/`）
2. 本地查重（编码唯一）
3. 调用 `POST /production/subsystems` 创建
4. 如果勾选"关联当前 BOM"，调用 `PUT /production/boms/:id` 把新 subsystem 追加到 BOM
5. 通知父窗口 `bom-studio:subsystem-created`
6. 刷新 BOM 树
7. 关闭 Modal

**辅助函数**：
- `setConnIndicator(state)`：连接状态指示器（online / offline / checking）
- `v4LoadBOM(bomId)`：拉取 BOM 详情
- `v4Api(method, path, body)`：统一 API 调用

---

## 5. V4 属性面板可编辑化

### 5.1 renderProps 改造

**文件**：`bom-studio-v4/bom-studio-v4.html:2202+`

将属性面板从只读 `.props-value` 改造为可编辑控件：

| 字段 | 控件 | 绑定事件 |
|------|------|----------|
| 物料名称 | input text | `v4UpdateNodeProp` |
| 物料类型 | select | `v4UpdateNodeProp` |
| 数量 | input number | `v4UpdateNodeProp` |
| 单位 | input text | `v4UpdateNodeProp` |
| 所属子系统 | select | `v4UpdateNodeProp` |
| 制造方式 | select | `v4UpdateNodeProp` |
| 关键件 | checkbox | `v4UpdateNodeProp` |
| 规格 | input text | `v4UpdateNodeProp` |
| 位置号 | input text | `v4UpdateNodeProp` |
| 点位编码 | input text | `v4UpdateNodeProp` |
| 单价 | input number | `v4UpdateNodeProp` |
| 不良率 | input number | `v4UpdateNodeProp` |
| 采购提前期 | input number | `v4UpdateNodeProp` |
| 安装点位 | input text | `v4UpdateNodeProp` |
| 线缆长度 | input number | `v4UpdateNodeProp` |

### 5.2 v4UpdateNodeProp 函数

```javascript
function v4UpdateNodeProp(nodeId, prop, value) {
  const node = findNodeById(currentBOM.tree, nodeId);
  if (!node) return;
  // 类型转换
  const inputs = document.querySelectorAll(`.props-input[data-prop="${prop}"]`);
  let finalVal = value;
  if (inputs[0]?.type === 'number') {
    finalVal = Number(value) || 0;
  }
  // 写回节点
  node[prop] = finalVal;
  // 标记变更
  inputs.forEach(el => el.classList.add('changed'));
  markDirty();
  // 局部刷新
  if (prop === 'qty' || prop === 'price' || prop === 'scrapRate') {
    updateTotalCost();
  }
  if (['isKey', 'isAuxiliary', 'isCritical', 'makeOrBuy', 'sub'].includes(prop)) {
    renderTree();
  }
  // 通知父窗口
  sendToParent({
    type: 'bom-studio:node-updated',
    nodeId,
    prop,
    val: finalVal,
  });
}
```

### 5.3 保存按钮 + saveBOM

**工具栏**：

```html
<button class="topbar-btn primary" onclick="saveBOM()" id="btnSaveBOM" title="保存BOM">💾 保存</button>
```

**`saveBOM()`**：
1. 检查 BOM ID + currentBOM
2. 调用 `v4LoadBOM` 获取最新数据
3. 扁平化节点 → BOMItem 数组
4. 调用 `PUT /production/boms/:id` 整树更新
5. 成功后 `markClean()` + 通知父窗口 `bom-studio:saved`
6. 失败时 toast 错误

**`v4SaveBOMFromTree()`**（备选入口）：
- 不重新拉取 BOM，直接基于 currentBOM 扁平化
- 适合批量编辑后保存

**脏状态联动**：

```javascript
function markDirty() {
  document.getElementById('btnSaveBOM')?.classList.add('dirty');
  sendToParent({ type: 'bom-studio:dirty', dirty: true });
}
function markClean() {
  document.getElementById('btnSaveBOM')?.classList.remove('dirty');
  sendToParent({ type: 'bom-studio:dirty', dirty: false });
}
```

---

## 6. 测试覆盖

### 6.1 E2E 测试

**文件**：`backend-go/e2e_bom_metadata.ps1`（11 项）

1. ✅ 登录获取 token
2. ✅ 列出子系统（空数组）
3. ✅ 创建子系统（OPTI/光学组件）
4. ✅ 重复 code 创建（应失败 409）
5. ✅ 列出全部（应 ≥ 1）
6. ✅ 更新子系统名称
7. ✅ 列出工序（应返回 9 条种子数据）
8. ✅ 创建子工序
9. ✅ 删除无引用的子系统（应成功）
10. ✅ 删除有引用的子系统（应失败 409）
11. ✅ 创建/更新/删除工序

### 6.2 单元测试

**BomStudioEmbed.test.ts**（8 项）：

| # | 测试项 | 覆盖点 |
|---|--------|--------|
| 1 | 工具栏渲染（撤销/重做/另存为模板/保存/锁版本） | 基础 UI |
| 2 | 锁版本标签 type=synced → success | 状态映射 |
| 3 | 点击撤销按钮 | 事件触发 |
| 4 | "另存为模板"按钮 + v-model 绑定 | Modal 入口 |
| 5 | view mode 禁用 save/undo/redo | 权限控制 |
| 6 | BOM 统计 tag（bomItemCount / subsystemCount） | v4.3 新增 |
| 7 | 选中节点 tag 初始隐藏 | 条件渲染 |
| 8 | onNodeSelect 回调注册 | 回调链路 |
| 9 | 定位节点按钮初始禁用 | 状态联动 |
| 10 | onSubsystemCreated 回调注册 | 回调链路 |

**useBomStudio.spec.ts**（6 项）：

| # | 测试项 |
|---|--------|
| 1 | 初始化 currentScope 从 workContext |
| 2 | sendContext 方法存在 |
| 3 | loadContext 方法存在 |
| 4 | loadContext 从 workContext 加载 |
| 5 | 暴露所有 v2.1 P2 方法（undo / redo / getLock / resolveConflict） |
| 6 | workContext 联动 |

---

## 7. 文件清单

### 7.1 新增（6 个）

| 路径 | 类型 |
|------|------|
| `backend-go/internal/service/production/metadata_service.go` | 后端 service |
| `backend-go/database/migrations/031_bom_process_routes.sql` | 数据库迁移 |
| `backend-go/e2e_bom_metadata.ps1` | E2E 测试 |
| `frontend-vue/src/composables/__tests__/useBomStudio.spec.ts` | 单元测试 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.test.ts` | 单元测试 |
| `bom-studio-v4/e2e_subsystem_modal.test.html` | E2E 测试 |

### 7.2 修改（8 个）

| 路径 | 改动 |
|------|------|
| `backend-go/internal/model/extended.go` | +`BOMProcessRoute` 模型 |
| `backend-go/internal/api/handler/production.go` | +8 handler 函数 |
| `backend-go/internal/api/router/router.go` | +10 路由 |
| `backend-go/cmd/server/main.go` | +AutoMigrate |
| `frontend-vue/src/composables/useBomStudio.ts` | +5 回调 + 消息处理 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | 消费 5 回调 + 工具栏 UI |
| `bom-studio-v4/bom-studio-v4.html` | +子系统 Modal + 属性面板可编辑化 + 保存按钮 |
| `frontend-vue/src/api/bom-scope.ts` | +saveAsTemplate API |

---

## 8. 关键决策与遗留项

### 8.1 关键决策

| 决策 | 理由 |
|------|------|
| **subsystems/process-routes 独立 API 而非嵌套扩展** | 当前仅 BOM 创建/更新支持嵌套，运营/库管理需求无法满足；独立 API 更符合 REST 风格 |
| **process-routes 用 `parent_code` 关联而非 `parent_id`** | 工艺路线种子数据用 code 编码更具语义（OP-010 → OP-020），方便 Excel 导入 |
| **删除 subsystem 引用检查** | 防止误删导致 BOM 树悬挂 |
| **V4 属性面板编辑后立即 markDirty** | 与 V3 行为一致，避免数据丢失 |
| **保存走 PUT /boms/:id 整树更新** | 复用现有 updateBOM 逻辑，前端 flatten 处理；后续可改为 PATCH 单字段 |
| **优先保存 BOM 的 items+subsystems 字段** | 不动 BomNo/Version 等元数据（避免 lock_version 冲突） |
| **V3 文件暂不修改** | v4.2 已完成 V3 全部功能，本次深化仅针对 V4 + 后端 |

### 8.2 遗留项（→ v4.4）

| 遗留 | 说明 |
|------|------|
| **BOMItem 工时未统计** | `setup_minutes` / `run_minutes` 字段在 BOMItem 上存在，但未做 BOM 级工时汇总；v4.4 引入 `bom_work_hours_service` |
| **工艺路线 V4 端未联动** | `currentBOM.processRoute` 仍是内置静态数据；属性面板 `processStage` / `subProcess` 是字符串 input；v4.4 替换为后端 API 联动 + 三级下拉 + 工艺库管理面板 |
| **BOM 工时可视化** | BOM 层级工时甘特图（v4.5 候选） |
| **工艺路线与物料默认绑定** | 物料 master 上未指定默认工序（v4.5 候选） |

---

## 9. 验证结果

### 9.1 后端

- ✅ Go 编译通过
- ✅ 迁移脚本可执行
- ✅ 8 个 handler + 10 个路由注册成功
- ✅ 9 条种子数据插入

### 9.2 前端

- ✅ TypeScript 编译通过
- ✅ Vitest 单元测试 14 项全部通过（BomStudioEmbed 8 + useBomStudio 6）
- ✅ V4 端 Modal 提交流程通畅

### 9.3 BOM Studio V4

- ✅ 子系统 Modal 打开/提交/关闭流畅
- ✅ 属性面板 15+ 字段可编辑
- ✅ 保存按钮 PUT 200 OK
- ✅ 选中节点 / BOM 统计 / 定位节点 tag 实时同步

---

## 10. 总结

v4.3 深化方向全部完成，4 个核心目标 100% 落地：

1. ✅ **后端子系统/工序独立 API** — 11 个 service 方法 + 8 个 handler + 10 个路由 + 1 个模型 + 1 个迁移
2. ✅ **Vue 主应用双向联动** — 5 个 useBomStudio 回调 + BomStudioEmbed 消费 + 工具栏 UI
3. ✅ **V4 子系统添加 Modal** — openAddSubsystemModal + submitAddSubsystem + 编码校验 + BOM 关联
4. ✅ **V4 属性面板可编辑化** — 15+ 字段可编辑 + v4UpdateNodeProp + saveBOM + 脏状态联动

按项目硬约束"100% 文档同步"，本报告已记录全部实现细节、关键决策、遗留项，遗留项已规划至 v4.4 解决。

---

**交付完成。**
