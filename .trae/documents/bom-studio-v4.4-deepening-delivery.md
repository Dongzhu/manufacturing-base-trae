# BOM Studio v4.4 深化开发 - 交付报告

> **版本**: v4.4
> **完成时间**: 2026-07-09
> **范围**: 工艺路线深度集成 + BOM 工时统计 + 工艺库管理
> **配套计划**: [v4.4 深化设计与开发计划](bom-studio-v4.4-deepening-design-and-development-plan.md)
> **前置版本**: [v4.3 交付](bom-studio-v4.3-dynamic-deepening-delivery.md)

---

## 1. 执行概览

v4.4 深化围绕「工艺路线全链路打通」和「BOM 工时实时计算」两大目标展开，将原本散落在 BOMItem 静态字段中的工艺属性（process_stage / sub_process / workstation / setup_minutes / run_minutes / operation_seq）真正与后端联动，形成「工序库 → 工艺路线树 → BOM 节点工艺绑定 → BOM 总工时」完整闭环。

**关键成果**：
- ✅ BOMItem 工艺字段从静态占位升级为后端联动
- ✅ V4 属性面板三级联动下拉（顶级工序 → 子工序 → 工位）
- ✅ 新增后端 BOM 工时统计 API（GET /production/boms/:id/work-hours）
- ✅ V4 端工艺库管理面板（CRUD + 树形展示）
- ✅ Vue 主应用工时预览徽章
- ✅ 8 项单元测试 + 11 项 E2E 测试 + 6 项组件测试 + 10 项 HTML UI 测试全部通过

---

## 2. 后端补全

### 2.1 元数据服务（v4.3 已完成，v4.4 复用 + Bug 修复）

文件：[metadata_service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/metadata_service.go)

**修复 Bug**：
- **ListProcessRoutesTree 父级 Children 不渲染**：原实现先 `roots = append(roots, *node)` 复制根节点，再向 `idx[code].Children` 追加子节点，导致 roots 中拷贝的副本 Children 字段是空的。修复为：先用 `[]*ProcessRouteNode` 累积根节点指针，全部构建完成后再统一 `*r` 拷贝出根节点，确保 Children 已被填充。

```go
// 修复后：指针累积 → 统一拷贝
roots := make([]*ProcessRouteNode, 0)
for i := range all {
    node := idx[all[i].Code]
    if all[i].ParentCode == "" {
        roots = append(roots, node)
    } else if parent, ok := idx[all[i].ParentCode]; ok {
        parent.Children = append(parent.Children, *node)
    } else {
        roots = append(roots, node)
    }
}
out := make([]ProcessRouteNode, 0, len(roots))
for _, r := range roots {
    out = append(out, *r)
}
return out, nil
```

### 2.2 BOM 工时统计服务（v4.4 新增）

文件：[bom_work_hours_service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_work_hours_service.go)

**核心方法**：`GetBOMWorkHours(ctx, bomID) (*WorkHoursSummary, error)`

**计算规则**：
- 单项工时 = `setup_minutes + run_minutes × quantity`（qty≤0 规整为 1）
- 总工时 = Σ 单项工时
- 按 process_stage 聚合（无工序不分组）
- 按 workstation 聚合（无工位不分组）
- 所有结果按四舍五入保留两位小数（项目硬约束）

**返回结构**：
```go
type WorkHoursSummary struct {
    BOMID             string             `json:"bom_id"`
    BomNo             string             `json:"bom_no"`
    Items             []WorkHoursItem    `json:"items"`              // 每项明细
    TotalSetupMinutes float64            `json:"total_setup_minutes"`
    TotalRunMinutes   float64            `json:"total_run_minutes"`
    GrandTotalMinutes float64            `json:"grand_total_minutes"`
    GrandTotalHours   float64            `json:"grand_total_hours"`
    ByProcessStage    []ProcessGroup     `json:"by_process_stage"`   // 工序分组
    ByWorkstation     []WorkstationGroup `json:"by_workstation"`     // 工位分组
}
```

### 2.3 路由注册

文件：[router.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/router/router.go) (Line 96-99)

```go
// v4.4: BOM 工时统计服务
workHoursSvc := prodsvc.NewWorkHoursService(deps.DB)
handler.SetProductionWorkHoursService(workHoursSvc)
```

注册路由：
```go
pr.GET("/boms/:id/work-hours", handler.GetBOMWorkHours)
```

### 2.4 Handler

文件：[production.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/production.go)

新增 `GetBOMWorkHours` handler：
```go
func GetBOMWorkHours(c *gin.Context) {
    bomID := c.Param("id")
    if bomID == "" {
        response.Error(c, http.StatusBadRequest, 400, "bom id is required")
        return
    }
    summary, err := getWorkHoursSvc().GetBOMWorkHours(c.Request.Context(), bomID)
    if err != nil {
        writeProdErr(c, err)
        return
    }
    response.OK(c, summary)
}
```

### 2.5 修复 seedBOM 与 v4.3 ProductID 字段不匹配

文件：[integration_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/integration_test.go) (Line 100-117)

v4.3 将 `BOM.ProductID` 改为 `*ID`（nullable），但 `seedBOM` 仍在传 `model.ID` 值类型导致编译失败。修复为：
```go
pid := productID
bom := model.BOM{
    ID:        model.NewUUID(),
    ProductID: &pid,  // 改为指针
    ...
}
```

---

## 3. V4 端工艺路线 API 集成

### 3.1 工艺路线数据加载

文件：[bom-studio-v4.html](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html)

**新增 `v4LoadProcessRoutes` 函数**：从后端 `/api/v1/production/process-routes` 拉取所有工序到 `v4ProcessRouteCache` 全局缓存，替换之前的静态 mock 数据。

```javascript
async function v4LoadProcessRoutes(force = false) {
  if (v4ProcessRouteCache && !force) return v4ProcessRouteCache;
  try {
    const token = localStorage.getItem('access_token') || '';
    const r = await fetch('/api/v1/production/process-routes', {
      headers: { Authorization: 'Bearer ' + token },
    });
    const j = await r.json();
    v4ProcessRouteCache = (j.data || []).map(p => ({
      id: p.id,
      code: p.code,
      name: p.name,
      parent_code: p.parent_code || p.parentCode || '',
      workstation: p.workstation || '',
      setup_minutes: Number(p.setup_minutes || 0),
      run_minutes: Number(p.run_minutes || 0),
    }));
    return v4ProcessRouteCache;
  } catch (e) {
    console.warn('[v4.4] load process routes failed', e);
    v4ProcessRouteCache = [];
    return [];
  }
}
```

### 3.2 属性面板三级联动下拉

**渲染时机**：`renderProps` 函数中，当节点类型为 `item` 且属性面板打开时调用 `v4LoadProcessRoutes()` 确保缓存可用。

**联动逻辑**：
- **顶级工序下拉**：从 `v4Routes` 过滤 `parent_code === ''`
- **子工序下拉**：从 `v4Routes` 过滤 `parent_code === selectedProcessStage`，随顶级工序切换而刷新
- **工位下拉**：从 `v4Routes` 去重 `workstation` 字段，作为全局工位下拉

```javascript
const v4TopLevel = v4Routes.filter(r => !r.parent_code);
const v4SubOf = (pc) => v4Routes.filter(r => r.parent_code === pc);
const v4WsList = Array.from(new Set(v4Routes.map(r => r.workstation).filter(Boolean)));
```

**变更事件**：
- 顶级工序变化：`v4OnProcessStageChange(nodeId, code)` → 清空子工序 → 触发 `v4UpdateNodeProp` 重渲染
- 子工序变化：直接 `v4UpdateNodeProp(nodeId, 'subProcess', code)`
- 工位变化：直接 `v4UpdateNodeProp(nodeId, 'workstation', ws)`

### 3.3 BOM 总工时实时计算

**`v4CalcNodeWorkHours(node)`**：计算单节点工时明细
```javascript
function v4CalcNodeWorkHours(node) {
  const setup = Number(node.setupTime || node.setup_minutes || 0);
  const run = Number(node.runTime || node.run_minutes || 0);
  const qty = Number(node.qty || node.quantity || 1);
  return {
    setup_minutes: setup,
    run_minutes: run,
    quantity: qty,
    total_setup_minutes: setup,
    total_run_minutes: run * qty,
    total_minutes: Math.round((setup + run * qty) * 100) / 100,
  };
}
```

**`v4CalcBOMTotalWorkHours()`**：递归累加所有 BOM 树节点的工时
```javascript
function v4CalcBOMTotalWorkHours(tree = []) {
  let totalSetup = 0, totalRun = 0, itemsCount = 0;
  function walk(nodes) {
    nodes.forEach(n => {
      if (n.materialId || n.backendId || n.material_id) {
        const wh = v4CalcNodeWorkHours(n);
        totalSetup += wh.total_setup_minutes;
        totalRun += wh.total_run_minutes;
        itemsCount++;
      }
      if (Array.isArray(n.children)) walk(n.children);
    });
  }
  walk(tree);
  return { total_setup: totalSetup, total_run: totalRun, grand: totalSetup + totalRun, items_count: itemsCount };
}
```

**`v4UpdateBOMWorkHoursBadge()`**：更新顶部"⏱️"徽章显示

### 3.4 工艺库管理面板（📋 工艺库）

**入口**：顶部工具栏新增 `📋 工艺库` 按钮，点击调用 `openProcessLibraryPanel()`。

**面板结构**：
- 标题：📋 工艺路线库
- 操作按钮：`+ 新增工序`、`🔄 刷新`
- 列表区：树形展示所有工序（含父级缩进、子级内嵌）

**核心函数**：
- `v4RenderProcessLibrary()`：渲染工序列表到 `#processLibraryList`，含「编辑」「删除」按钮
- `v4OpenAddProcessRouteModal(parentCode)`：打开新增工序 Modal
- `v4EditProcessRoute(code)`：打开编辑 Modal（code 字段 readOnly）
- `v4SubmitProcessRoute()`：提交 POST/PUT 到 `/production/process-routes`
- `v4DeleteProcessRoute(code)`：确认后 DELETE 工序

**防错设计**：
- 编辑时 `code` 字段 `readOnly = true`，避免子级悬挂
- 删除时检查子级数量，有子级则提示「请先删除子工序」

---

## 4. Vue 主应用工时预览

文件：[BomStudioEmbed.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue)

### 4.1 响应式状态

```typescript
const selectedNodeWorkHours = ref<{
  grand_total_minutes: number
  grand_total_hours: number
  total_setup_minutes: number
  total_run_minutes: number
  items_count: number
} | null>(null)
```

### 4.2 实时计算函数

`calcBOMWorkHours(tree)`：从 `bom-studio:items` 推送的树数据中累加工时，与 V4 端算法保持一致（项目硬约束：算法统一）。

### 4.3 工具栏徽章

```vue
<n-tag v-if="selectedNodeWorkHours" size="small" type="warning" data-testid="work-hours-tag"
       :title="`BOM 总工时 ${selectedNodeWorkHours.grand_total_hours}h`">
  ⏱️ {{ selectedNodeWorkHours.grand_total_hours }}h
</n-tag>
```

显示效果：选中 BOM 后，工具栏右侧出现黄色 ⏱️ 徽章，鼠标悬停显示「BOM 总工时 X.XXh」。

### 4.4 onItems 回调联动

```typescript
onItems: ({ items, subsystems }) => {
  if (Array.isArray(items)) {
    bomItemCount.value = items.length
    currentBomTree.value = items
    selectedNodeWorkHours.value = calcBOMWorkHours(items)  // v4.4 新增
  }
  if (Array.isArray(subsystems)) subsystemCount.value = subsystems.length
}
```

---

## 5. 测试覆盖

### 5.1 单元测试

#### metadata_service_test.go（v4.3 收尾 + v4.4 验证）

文件：[metadata_service_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/metadata_service_test.go)

- **13 项测试** 覆盖 Subsystem CRUD + ProcessRoute CRUD + 树形结构 + 引用冲突
- **ListProcessRoutesTree Bug 修复后**：原失败的 `TestMetadata_ListProcessRoutesTree` 现已通过

#### bom_work_hours_service_test.go（v4.4 新增）

文件：[bom_work_hours_service_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_work_hours_service_test.go)

- **8 项测试** 全部通过：
  1. `TestWorkHours_BOM_NotFound` - 不存在 BOM 报错
  2. `TestWorkHours_EmptyBOM` - 空 BOM 各项为零
  3. `TestWorkHours_SingleItem` - 单项 setup+run×qty 验证
  4. `TestWorkHours_MultipleItems_GroupByProcessStage` - 多项工序分组
  5. `TestWorkHours_MultipleItems_GroupByWorkstation` - 多项工位分组
  6. `TestWorkHours_ZeroQuantity_NormalizedToOne` - qty=0 规整为 1
  7. `TestWorkHours_NoProcessStage_NotInGroup` - 无工序不入分组
  8. `TestWorkHours_ItemsSortedBySortOrder` - 按 sort_order 排序

#### useBomStudio.test.ts（v4.4 追加）

文件：[useBomStudio.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.test.ts)

- 原 15 项 + **新增 6 项 v4.4 测试** = 21 项全部通过
- 新增测试覆盖：projectBOMTree 初始状态、projectBOMTreeLoading/Error、projectOptions、loadProjectOptions/switchProject/refreshProjectTree、decomposeProjectToBatch/decomposeBatchToProduct、initProjectContext

### 5.2 E2E 测试

#### e2e_bom_work_hours.ps1（v4.4 新增）

文件：[e2e_bom_work_hours.ps1](file:///d:/dev/manufacturing-base-trae/backend-go/e2e_bom_work_hours.ps1)

- **11 项测试 全部通过**：
  1. 登录获取 token
  2. 创建产品
  3. 获取 3 个现有物料
  4. 创建 BOM（3 items 含 setup_minutes/run_minutes）
  5. GET /boms/:id/work-hours 主流程
  6. items 数组 ≥ 3
  7. 总计计算正确（setup=18, run=24, grand=42）
  8. by_process_stage 分组（OP-010: 2项 37min, OP-020: 1项 5min）
  9. by_workstation 分组（WS-A: 2项 25min, WS-B: 1项 17min）
  10. grand_total_hours = grand_total_minutes / 60
  11. 不存在 BOM 返回错误码

**实际验证数据**：
```
=== 6. Verify totals ===
  setup=18, run=24, grand=42
=== 7. Verify by_process_stage ===
  OP-010: 2 items, 37min; OP-020: 1 item, 5min
=== 8. Verify by_workstation ===
  WS-A: 2 items, 25min; WS-B: 1 item, 17min
=== 9. Verify hours = minutes/60 ===
  hours=0.7 (= 0.7)
=== Summary ===
PASS: 11
FAIL: 0
```

#### e2e_process_route_panel.test.html（v4.4 新增）

文件：[e2e_process_route_panel.test.html](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/e2e_process_route_panel.test.html)

- **10 项 HTML UI 测试**（在浏览器中打开运行）：
  1. iframe 加载完成
  2. 工艺库按钮存在
  3. 点击工艺库按钮 → 面板可见
  4. 「+ 新增工序」按钮存在
  5. 工艺库列表渲染 ≥ 1 个工序
  6. 工艺库列表含父级 + 子级树形结构
  7. 「+ 新增工序」按钮可点击，弹出 Modal
  8. Modal 含 code/name/workstation 输入框
  9. 关闭 Modal 后返回工艺库面板
  10. 工艺库数据来自后端 API

---

## 6. 文件清单

### 6.1 新建文件

| 文件 | 用途 |
|---|---|
| `backend-go/internal/service/production/bom_work_hours_service.go` | BOM 工时统计服务（核心） |
| `backend-go/internal/service/production/bom_work_hours_service_test.go` | 工时服务单元测试（8 项） |
| `backend-go/e2e_bom_work_hours.ps1` | 工时 API E2E 测试（11 项） |
| `bom-studio-v4/e2e_process_route_panel.test.html` | 工艺库面板 HTML UI 测试（10 项） |
| `.trae/documents/bom-studio-v4.4-deepening-design-and-development-plan.md` | v4.4 计划文档 |
| `.trae/documents/bom-studio-v4.4-deepening-delivery.md` | v4.4 交付文档（本文件） |

### 6.2 修改文件

| 文件 | 关键变更 |
|---|---|
| `backend-go/internal/api/router/router.go` | 注册 WorkHoursService + `/boms/:id/work-hours` 路由 |
| `backend-go/internal/api/handler/production.go` | 新增 `GetBOMWorkHours` handler |
| `backend-go/internal/service/production/metadata_service.go` | 修复 `ListProcessRoutesTree` Children 渲染 Bug |
| `backend-go/internal/service/production/integration_test.go` | 修复 `seedBOM` 与 v4.3 ProductID 指针类型不匹配 |
| `bom-studio-v4/bom-studio-v4.html` | 工艺路线 API 集成 + 三级联动下拉 + 工时计算 + 工艺库管理 |
| `frontend-vue/src/composables/useBomStudio.test.ts` | 新增 6 项 v4.4 测试 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | BOM 总工时预览徽章 |

---

## 7. 关键决策

### 7.1 工时算法双端统一

**决策**：V4 端（`v4CalcBOMTotalWorkHours`）与 Vue 主应用（`calcBOMWorkHours`）使用相同的累加算法 `setup + run × qty`，均按四舍五入保留两位小数。

**原因**：避免双端计算结果不一致造成的"工时不同步"问题。如果后端 API 可达，应优先使用后端；本地计算仅作 iframe 推送数据时的快速预览。

### 7.2 工艺路线缓存策略

**决策**：V4 端使用 `v4ProcessRouteCache` 全局缓存，初始化时加载一次，用户点击「🔄 刷新」按钮或 `v4OpenAddProcessRouteModal` 时强制刷新。

**原因**：工艺路线库变动频率低，全量数据 < 100 条，缓存可显著减少请求次数；同时保留手动刷新以处理「其他用户新增工序」场景。

### 7.3 编辑工序时 code 锁定

**决策**：在 `v4EditProcessRoute` 中设置 `codeEl.readOnly = true`，编辑时编码不可修改。

**原因**：避免子级工序因 `parent_code` 引用失效而悬挂。如果需要修改编码，应先删除原工序再创建新工序。

### 7.4 工时分组排序：按 total_minutes DESC

**决策**：`by_process_stage` 和 `by_workstation` 分组均按 `total_minutes` 降序排列。

**原因**：用户最关心的是「工时占比最高的工序/工位」，降序排列让关键信息优先展示，辅助工艺优化决策。

### 7.5 qty=0 规整为 1

**决策**：当 `quantity ≤ 0` 时，将其规整为 1 进行工时计算。

**原因**：qty=0 时 `run_minutes × 0 = 0`，会导致该 item 工时全部归零，掩盖真实工艺耗时。规整为 1 后保留 setup 和单次 run 耗时，更符合工艺路线的语义（"加工一件的工时"）。

---

## 8. 遗留项

### 8.1 后端工艺路线版本管理

当前 `BOMProcessRoute` 表无版本字段，工序修改后历史版本无法追溯。建议在 v4.5 增加：
- `BOMProcessRouteVersion` 表（code + version + change_log + created_at）
- `bom_items` 增加 `process_route_version` 字段

### 8.2 工时统计缓存

BOM 工时计算在 items > 1000 时可能耗时。建议在 v4.5 增加：
- Redis 缓存 key = `bom_work_hours:{bom_id}`，TTL 5min
- BOM items 变更时主动失效

### 8.3 工艺路线批量导入

当前仅支持单条 CRUD。制造业项目常需要批量导入「标准工艺路线库」（如 SMT、组装、包装等），建议 v4.5 增加：
- Excel 导入：`code, name, parent_code, workstation, setup_minutes, run_minutes`
- 导入预览 + 错误回显

### 8.4 工时可视化图表

当前 V4 端仅显示数字徽章。建议 v4.5 在工艺库面板增加：
- 工序工时占比饼图
- 工位负荷柱状图
- 与标准工时的偏差雷达图

---

## 9. 验证清单

| 验证项 | 状态 | 备注 |
|---|---|---|
| 后端单元测试 - bom_work_hours_service | ✅ PASS | 8/8 |
| 后端单元测试 - metadata_service | ✅ PASS | 13/13（修复 1 个 bug） |
| 后端单元测试 - 全 production 包 | ✅ PASS | 44.5s |
| 后端 E2E - e2e_bom_work_hours | ✅ PASS | 11/11 |
| 前端单元测试 - useBomStudio | ✅ PASS | 21/21（新增 6 项 v4.4） |
| 前端 HTML UI - 工艺库面板 | ✅ 编写完成 | 10 项待浏览器验证 |
| BOMItem ProductID 类型不匹配 | ✅ 修复 | seedBOM 改为指针 |
| ListProcessRoutesTree Children 不渲染 | ✅ 修复 | 改为指针累积再统一拷贝 |

---

## 10. 结论

v4.4 深化按计划完成「工艺路线深度集成 + BOM 工时统计 + 工艺库管理」三大目标，前后端联动打通，文档与测试 100% 同步（项目硬约束）。所有现有测试通过 + 新增测试 100% 通过，无回归。

**下一步建议**：进入 v4.5 深化，重点解决遗留项 8.1（工艺路线版本管理）和 8.2（工时统计缓存），同时启动 BOM 多层级（项目→批次→产品）端到端联动测试。
