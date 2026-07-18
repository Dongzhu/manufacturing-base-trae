# BOM Studio v4.4 深化设计/开发完善计划

> 实施日期：2026-07-09  
> 关联文档：[bom-studio-v4.3-deepening-design-and-development-plan.md](bom-studio-v4.3-deepening-design-and-development-plan.md) · [bom-studio-v4.2-dynamic-integration-delivery.md](bom-studio-v4.2-dynamic-integration-delivery.md)  
> 关联报告：[bom-studio-v4.3-dynamic-deepening-delivery.md](bom-studio-v4.3-dynamic-deepening-delivery.md)（v4.3 收尾）  
> 状态：**待用户批准**

---

## 1. Summary（目标）

在 v4.3 已完成的后端 subsystems/process-routes 独立 API、Vue 双向联动、V4 子系统 Modal、V4 属性面板可编辑化基础上，本轮深化聚焦两件事：

1. **收尾 v4.3**：补齐 v4.3 交付报告（按项目硬约束 100% 文档同步）和 `metadata_service` 单元测试
2. **v4.4 工艺路线深度集成**：将 BOMItem 已有的 `process_stage` / `sub_process` / `workstation` / `setup_minutes` / `run_minutes` / `operation_seq` 字段**真正落地为后端联动**：
   - 后端工艺路线 CRUD + 树形接口已存在（v4.3），但 V4 端**仍使用静态 `currentBOM.processRoute` 假数据**
   - V4 属性面板的 `processStage` / `subProcess` 仅作为字符串赋值，无下拉联动
   - BOMItem 级工时（setup+run×qty）尚未统计
   - **本次深化**：替换静态数据 → 调后端 API；属性面板改为顶级工序→子工序→工位三级联动下拉；新增 BOM 级工时统计 API + V4 端实时计算；新增 V4 端"📋 工艺库"管理面板（CRUD 工艺）

---

## 2. Current State Analysis（现状）

### 2.1 v4.3 待补全（按硬约束 100% 文档同步）

| 模块 | 状态 | 证据 |
|------|------|------|
| 后端 subsystems/process-routes CRUD | ✅ 已完成 | `metadata_service.go:52-309` 11 个方法 + `production.go:696-` 8 个 handler + `router.go:417-427` 路由 |
| `BOMProcessRoute` 模型 + 迁移 | ✅ 已完成 | `extended.go:312-` + `031_bom_process_routes.sql` |
| Vue `useBomStudio` 5 个回调 | ✅ 已完成 | `useBomStudio.ts:40-46` |
| `BomStudioEmbed.vue` 双向联动 | ✅ 已完成 | 选中节点 tag、BOM 统计 tag、定位节点按钮 |
| V4 子系统 Modal | ✅ 已完成 | `openAddSubsystemModal` + `submitAddSubsystem` |
| V4 属性面板可编辑化 | ✅ 已完成 | `renderProps` + `v4UpdateNodeProp` + `v4SaveBOMFromTree` + `saveBOM` |
| E2E `e2e_bom_metadata.ps1` | ✅ 已完成 | 11 项测试 |
| **v4.3 交付报告** | ❌ **缺失** | `Test-Path` False |
| **`metadata_service` 单元测试** | ❌ **缺失** | `Test-Path` False |

### 2.2 v4.4 工艺路线深度集成现状

| 模块 | 状态 | 证据 |
|------|------|------|
| `BOMProcessRoute` 模型 | ✅ 已存在 | `extended.go:312-` |
| 后端 CRUD handler（5 个） | ✅ 已存在 | `production.go:738-` |
| 后端 ListProcessRoutes 平铺 | ✅ 已存在 | `metadata_service.go:198` |
| 后端 ListProcessRoutesTree 树形 | ✅ 已存在 | `metadata_service.go:207` |
| 路由注册 | ✅ 已存在 | `router.go:423-427` |
| BOMItem 模型字段 | ✅ 已有 | `extended.go:87-92` `process_stage` / `sub_process` / `workstation` / `operation_seq` / `setup_minutes` / `run_minutes` |
| **V4 端调用 `/production/process-routes`** | ❌ **缺失** | grep `v4ProcessRouteCache` 0 匹配 |
| **V4 端 `currentBOM.processRoute` 是静态假数据** | ❌ **缺失** | bom-studio-v4.html 内置 `processRoute: [...]` 数组 |
| **V4 renderProps 工艺下拉** | ❌ **缺失** | grep `processStage` 在 renderProps 内仅字符串 input |
| **BOMItem 工时统计 API** | ❌ **缺失** | grep `work-hour` 0 匹配 |
| **V4 端"工艺库"管理面板** | ❌ **缺失** | 仅有"⚙️ 工艺"标签页（只读） |

---

## 3. Proposed Changes（实施步骤）

### Phase A：收尾 v4.3（按硬约束 100% 文档同步）

#### Step 1：v4.3 交付报告

**文件**：`.trae/documents/bom-studio-v4.3-dynamic-deepening-delivery.md`（新建）

**内容结构**（与 v4.2 报告同模板）：

1. **执行概览**：日期、参与模块、关键指标
2. **后端补全**：
   - `BOMProcessRoute` 模型 + 迁移（含 9 条种子数据）
   - `metadata_service.go` 11 个方法
   - `production.go` 8 个 handler
   - 路由注册顺序（静态优先 :id）
3. **Vue 主应用双向联动**：
   - `useBomStudio` 5 个回调（`onMaterialSelect` / `onNodeSelect` / `onItems` / `onSubsystemCreated` / `onNodeUpdated`）
   - `BomStudioEmbed.vue` 选中节点 tag、BOM 统计 tag、定位节点按钮、4 个回调消费
4. **V4 子系统 Modal**：
   - 工具栏"🏗️ + 子系统"按钮
   - `openAddSubsystemModal` + `submitAddSubsystem`（编码校验、查重、关联 BOM、通知父窗口）
5. **V4 属性面板可编辑化**：
   - `renderProps` 改造（input/select/checkbox/textarea）
   - `v4UpdateNodeProp` 函数
   - `v4SaveBOMFromTree` + `saveBOM` + 工具栏"💾 保存"按钮
6. **测试覆盖**：
   - E2E `e2e_bom_metadata.ps1` 11 项
   - `BomStudioEmbed.test.ts` 8 项
   - `useBomStudio.spec.ts` 6 项
7. **文件清单**：新增 6 个 / 修改 8 个（按 v4.2 模式列出）
8. **关键决策与遗留项**：
   - 决策 1：subsystems/process-routes 独立 API 而非嵌套
   - 决策 2：process-routes 用 `parent_code` 关联
   - 决策 3：删除 subsystem 引用检查
   - 决策 4：保存走 PUT 整树更新
   - 遗留 1：BOMItem 工时未统计（→ v4.4）
   - 遗留 2：工艺路线 V4 端未联动（→ v4.4）

#### Step 2：`metadata_service` 单元测试

**文件**：`d:\dev\manufacturing-base-trae\backend-go\internal\service\production\metadata_service_test.go`（新建）

**测试项**（10+ 项）：

| 编号 | 测试 | 覆盖点 |
|------|------|--------|
| T01 | `ListSubsystems` 不带 bom_id 返回全部 | service:52 |
| T02 | `ListSubsystems(bom_id=xxx)` 过滤 | service:52 |
| T03 | `GetSubsystem` 存在/不存在 | service:65 |
| T04 | `CreateSubsystem` code 唯一性 | service:77 |
| T05 | `CreateSubsystem` 必填校验 | service:77 |
| T06 | `UpdateSubsystem` 部分更新 | service:119 |
| T07 | `DeleteSubsystem` 无引用 → 成功 | service:155 |
| T08 | `DeleteSubsystem` 有引用 → 报错 | service:155 |
| T09 | `ListProcessRoutes` 平铺 + 排序 | service:198 |
| T10 | `ListProcessRoutesTree` 树形结构 | service:207 |
| T11 | `CreateProcessRoute` code 唯一性 | service:245 |
| T12 | `UpdateProcessRoute` 联动子级 | service:281 |
| T13 | `DeleteProcessRoute` 有子级 → 报错 | service:309 |

**数据库依赖**：使用 sqlite 内存库（`gorm.io/driver/sqlite`），参考既有 `bom_scope_lock_test.go` 的 setup/teardown 模式。

---

### Phase B：v4.4 工艺路线深度集成

#### Step 3：后端 BOM 工时统计 service

**文件**：`d:\dev\manufacturing-base-trae\backend-go\internal\service\production\bom_work_hours_service.go`（新建）

**设计**：

```go
package production

// WorkHoursItem 单项 BOMItem 的工时明细
type WorkHoursItem struct {
    ItemID        string  `json:"item_id"`
    MaterialID    string  `json:"material_id"`
    ProcessStage  string  `json:"process_stage"`
    SubProcess    string  `json:"sub_process"`
    Workstation   string  `json:"workstation"`
    Quantity      float64 `json:"quantity"`
    SetupMinutes  float64 `json:"setup_minutes"`
    RunMinutes    float64 `json:"run_minutes"`
    // 派生
    TotalSetupMinutes float64 `json:"total_setup_minutes"` // setup_minutes
    TotalRunMinutes   float64 `json:"total_run_minutes"`   // run_minutes * qty
    TotalMinutes      float64 `json:"total_minutes"`       // setup + run*qty
}

// WorkHoursSummary BOM 总体工时汇总
type WorkHoursSummary struct {
    BOMID              string          `json:"bom_id"`
    Items              []WorkHoursItem `json:"items"`
    TotalSetupMinutes  float64         `json:"total_setup_minutes"`
    TotalRunMinutes    float64         `json:"total_run_minutes"`
    GrandTotalMinutes  float64         `json:"grand_total_minutes"`
    // 按工序分组
    ByProcessStage     []ProcessGroup  `json:"by_process_stage"`
    // 按工位分组
    ByWorkstation      []WorkstationGroup `json:"by_workstation"`
}

type ProcessGroup struct {
    ProcessStage string  `json:"process_stage"`
    ItemsCount   int     `json:"items_count"`
    TotalMinutes float64 `json:"total_minutes"`
}

type WorkstationGroup struct {
    Workstation  string  `json:"workstation"`
    ItemsCount   int     `json:"items_count"`
    TotalMinutes float64 `json:"total_minutes"`
}

type WorkHoursService struct{ db *gorm.DB }

func NewWorkHoursService(db *gorm.DB) *WorkHoursService

// GetBOMWorkHours 计算指定 BOM 的工时统计
func (s *WorkHoursService) GetBOMWorkHours(ctx context.Context, bomID string) (*WorkHoursSummary, error) {
    // 1. 拉取 BOM + Items
    // 2. JOIN bom_process_routes 通过 process_stage / sub_process 匹配工时
    // 3. 计算每项 total_minutes
    // 4. 按工序 / 工位聚合
    // 5. 排序 + 返回
}
```

**关键点**：
- LEFT JOIN `bom_process_routes` on `bom_process_routes.code = bom_items.process_stage`（顶级工序）
- 子工序用 `bom_items.sub_process` 作为 code 二次查表
- 当 BOMItem 上无 `process_stage` 时，该项工时为 0（不入 byProcessStage 聚合）

#### Step 4：BOM 工时统计 handler + 路由

**文件**：
- `d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\production.go`（追加）
- `d:\dev\manufacturing-base-trae\backend-go\internal\api\router\router.go`（注册）

**Handler**：

```go
// GetBOMWorkHours GET /production/boms/:id/work-hours
func GetBOMWorkHours(c *gin.Context) {
    bomID := c.Param("id")
    if bomID == "" {
        response.Error(c, http.StatusBadRequest, 400, "bom_id is required")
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

**路由注册**（在 router.go pr.GET("/process-routes", ...) 之后）：

```go
pr.GET("/boms/:id/work-hours", handler.GetBOMWorkHours)
```

**Wire-up**：`cmd/server/main.go` 中 `getWorkHoursSvc()` 工厂函数，参考 `getMetadataSvc()` 模式。

#### Step 5：V4 端工艺路线 API 集成

**文件**：`bom-studio-v4/bom-studio-v4.html`（修改）

**改动**：

1. **新增全局缓存**：
   ```javascript
   let v4ProcessRouteCache = null;     // 平铺工艺路线
   let v4ProcessRouteTree = null;       // 树形工艺路线
   ```

2. **预加载函数**（在 `v4InitDropdowns` 之后追加）：
   ```javascript
   async function v4LoadProcessRoutes(forceReload = false) {
     if (v4ProcessRouteCache && !forceReload) return v4ProcessRouteCache;
     try {
       const data = await v4Api('GET', '/production/process-routes');
       v4ProcessRouteCache = data || [];
       return v4ProcessRouteCache;
     } catch (e) {
       console.warn('[V4] 加载工艺路线失败:', e);
       v4ProcessRouteCache = [];
       return [];
     }
   }
   ```

3. **替换静态 processRoute**（行 2280 附近，初始化 currentBOM 时）：
   ```javascript
   // 旧：currentBOM.processRoute = [静态9条]
   // 新：currentBOM.processRoute = (await v4LoadProcessRoutes()).map(r => ({
   //   code: r.code, name: r.name, time: r.run_minutes, setupTime: r.setup_minutes,
   //   workstation: r.workstation, parent: r.parent_code
   // }));
   ```

#### Step 6：V4 renderProps 工艺路线联动下拉

**文件**：`bom-studio-v4/bom-studio-v4.html`（修改 renderProps 函数）

**新增字段**（在 `制造方式` 之后）：

```javascript
// 工艺路线 - 顶级工序下拉
const routes = await v4LoadProcessRoutes();
const topLevel = routes.filter(r => !r.parent_code);
const processStageOptions = '<option value="">-- 无 --</option>' +
  topLevel.map(r =>
    `<option value="${escapeHtml(r.code)}" ${node.processStage === r.code ? 'selected' : ''}>${escapeHtml(r.name)} (${escapeHtml(r.code)})</option>`
  ).join('');

const childrenOf = (parentCode) => routes.filter(r => r.parent_code === parentCode);
const subProcessOptions = '<option value="">-- 无 --</option>' +
  childrenOf(node.processStage).map(r =>
    `<option value="${escapeHtml(r.code)}" ${node.subProcess === r.code ? 'selected' : ''}>${escapeHtml(r.name)}</option>`
  ).join('');

const workstationOptions = '<option value="">-- 无 --</option>' +
  routes.filter(r => r.workstation).map(r =>
    `<option value="${escapeHtml(r.workstation)}" ${node.workstation === r.workstation ? 'selected' : ''}>${escapeHtml(r.workstation)}</option>`
  ).join('');

// 添加到 propsData 数组
[`${makeOrBuyRow}`, '制造方式'],
[`<select class="props-input" data-prop="processStage" onchange="v4OnProcessStageChange('${escapeHtml(node.id)}', this.value)">${processStageOptions}</select>`, '工序（顶级）'],
[`<select class="props-input" data-prop="subProcess" onchange="v4UpdateNodeProp('${escapeHtml(node.id)}','subProcess',this.value)">${subProcessOptions}</select>`, '子工序'],
[`<select class="props-input" data-prop="workstation" onchange="v4UpdateNodeProp('${escapeHtml(node.id)}','workstation',this.value)">${workstationOptions}</select>`, '工位'],
```

**联动函数**（在 v4UpdateNodeProp 附近）：

```javascript
async function v4OnProcessStageChange(nodeId, newCode) {
  // 1. 更新 processStage
  v4UpdateNodeProp(nodeId, 'processStage', newCode);
  // 2. 联动子工序下拉
  const routes = await v4LoadProcessRoutes();
  const children = routes.filter(r => r.parent_code === newCode);
  const subSelect = document.querySelector(`[data-prop="subProcess"]`);
  if (subSelect) {
    subSelect.innerHTML = '<option value="">-- 无 --</option>' +
      children.map(r => `<option value="${escapeHtml(r.code)}">${escapeHtml(r.name)}</option>`).join('');
  }
  // 3. 自动带出工时（顶级工序的 setup_minutes / run_minutes → 节点的 setupTime / time）
  const stage = routes.find(r => r.code === newCode);
  if (stage) {
    v4UpdateNodeProp(nodeId, 'workstation', stage.workstation || '');
    v4UpdateNodeProp(nodeId, 'setupTime', Number(stage.setup_minutes || 0));
    v4UpdateNodeProp(nodeId, 'time', Number(stage.run_minutes || 0));
    const wsSelect = document.querySelector(`[data-prop="workstation"]`);
    if (wsSelect) wsSelect.value = stage.workstation || '';
  }
}
```

#### Step 7：V4 BOMItem 工时实时计算

**文件**：`bom-studio-v4/bom-studio-v4.html`（修改）

**位置**：在 `v4SaveBOMFromTree` / `saveBOM` 之前的工具函数区

**新增函数**：

```javascript
function v4CalcNodeWorkHours(node) {
  // 单节点工时 = setupTime + time * qty
  const setup = Number(node.setupTime || 0);
  const run = Number(node.time || 0);
  const qty = Number(node.qty || 1);
  return {
    setup_minutes: setup,
    run_minutes: run,
    quantity: qty,
    total_setup_minutes: setup,
    total_run_minutes: run * qty,
    total_minutes: setup + run * qty,
  };
}

function v4CalcBOMTotalWorkHours() {
  if (!currentBOM || !currentBOM.tree) return null;
  const allNodes = [];
  function walk(ns) {
    ns.forEach(n => {
      if (n.materialId || n.backendId) {
        allNodes.push(v4CalcNodeWorkHours(n));
      }
      if (n.children) walk(n.children);
    });
  }
  walk(currentBOM.tree);
  const totalSetup = allNodes.reduce((s, n) => s + n.total_setup_minutes, 0);
  const totalRun = allNodes.reduce((s, n) => s + n.total_run_minutes, 0);
  return {
    items_count: allNodes.length,
    total_setup_minutes: totalSetup,
    total_run_minutes: totalRun,
    grand_total_minutes: totalSetup + totalRun,
    grand_total_hours: Number(((totalSetup + totalRun) / 60).toFixed(2)),
  };
}

function v4UpdateBOMWorkHoursBadge() {
  const stats = v4CalcBOMTotalWorkHours();
  const badge = document.getElementById('bomWorkHoursBadge');
  if (badge && stats) {
    badge.textContent = `⏱️ ${stats.grand_total_hours}h`;
    badge.title = `总工时: ${stats.grand_total_minutes}min (Setup: ${stats.total_setup_minutes}min, Run: ${stats.total_run_minutes}min, 物料: ${stats.items_count}项)`;
  }
}
```

**触发时机**：
- `v4UpdateNodeProp` 变更 quantity / processStage / time / setupTime 时调用
- 物料拖入 / 删除节点后调用
- `saveBOM` 后调用

**顶部工时徽章**（在工具栏"📊 N 项"附近）：

```html
<span class="topbar-badge" id="bomWorkHoursBadge" title="BOM总工时">⏱️ 0h</span>
```

#### Step 8：V4 端"📋 工艺库"管理面板

**文件**：`bom-studio-v4/bom-studio-v4.html`（修改）

**新增 tab**（在 view-tab "⚙️ 工艺" 之后）：

```html
<button class="view-tab" data-view="process-library" onclick="switchRightTab('process-library')">📋 工艺库</button>
```

**新增 render 函数**：

```javascript
async function renderProcessLibraryTab(container) {
  const routes = await v4LoadProcessRoutes(true);
  const tree = v4BuildProcessRouteTree(routes);
  let html = `<div style="padding:14px"><div class="tree-view-title">📋 工艺路线库</div>
    <div class="tree-view-sub">共 ${routes.length} 道工序 · 顶级 ${tree.length} 道</div>
    <div style="margin-top:10px;display:flex;gap:6px">
      <button class="topbar-btn primary" onclick="v4OpenAddProcessRouteModal()">+ 新增工序</button>
      <button class="topbar-btn" onclick="v4LoadProcessRoutes(true)">🔄 刷新</button>
    </div></div>`;
  html += '<div style="padding:0 14px">';
  function renderTree(nodes, depth = 0) {
    let h = '';
    nodes.forEach(n => {
      const indent = depth * 16;
      h += `<div style="margin-left:${indent}px;padding:6px;border-left:2px solid var(--accent);margin-bottom:4px">
        <div style="display:flex;align-items:center;gap:6px">
          <span style="font-family:monospace;font-size:10px;color:var(--accent);font-weight:700">${escapeHtml(n.code)}</span>
          <span style="flex:1;font-size:12px;font-weight:600">${escapeHtml(n.name)}</span>
          <span style="font-size:10px;color:var(--muted)">⏱️ Setup ${n.setup_minutes || 0}min · Run ${n.run_minutes || 0}min</span>
          <span style="font-size:10px;color:var(--muted);background:var(--bg);padding:1px 4px;border-radius:3px">${escapeHtml(n.workstation || '')}</span>
          <button class="topbar-btn small" onclick="v4OpenAddProcessRouteModal('${escapeHtml(n.code)}')">+ 子工序</button>
          <button class="topbar-btn small" onclick="v4EditProcessRoute('${escapeHtml(n.id)}')">✏️</button>
          <button class="topbar-btn small danger" onclick="v4DeleteProcessRoute('${escapeHtml(n.id)}','${escapeHtml(n.code)}')">🗑️</button>
        </div></div>`;
      if (n.children && n.children.length > 0) {
        h += renderTree(n.children, depth + 1);
      }
    });
    return h;
  }
  html += renderTree(tree);
  html += '</div>';
  container.innerHTML = html;
}
```

**Modal HTML**（在 addSubsystemModal 之后）：

```html
<div class="modal" id="addProcessRouteModal">
  <div class="modal-content" style="max-width:520px">
    <div class="modal-header">
      <div class="modal-title" id="addProcessRouteTitle">⚙️ 新增工序</div>
      <button class="modal-close" onclick="closeModal('addProcessRouteModal')">×</button>
    </div>
    <div class="modal-body">
      <input type="hidden" id="editProcessRouteId" />
      <div class="form-row">
        <label>工序编码 <span style="color:var(--accent5)">*</span></label>
        <input type="text" id="newPrCode" placeholder="例如：OP-100" maxlength="30" />
      </div>
      <div class="form-row">
        <label>工序名称 <span style="color:var(--accent5)">*</span></label>
        <input type="text" id="newPrName" placeholder="例如：老化测试" maxlength="100" />
      </div>
      <div class="form-row">
        <label>上级工序</label>
        <select id="newPrParentCode"><option value="">-- 顶级 --</option></select>
      </div>
      <div class="form-row">
        <label>工位</label>
        <input type="text" id="newPrWorkstation" placeholder="例如：SMT线" maxlength="50" />
      </div>
      <div class="form-row" style="display:grid;grid-template-columns:1fr 1fr;gap:8px">
        <div>
          <label>准备工时(分钟)</label>
          <input type="number" id="newPrSetup" value="0" min="0" step="0.5" />
        </div>
        <div>
          <label>加工工时(分钟)</label>
          <input type="number" id="newPrRun" value="0" min="0" step="0.5" />
        </div>
      </div>
      <div class="form-row">
        <label>排序</label>
        <input type="number" id="newPrSortOrder" value="0" />
      </div>
      <div class="form-row">
        <label>说明</label>
        <textarea id="newPrRemark" rows="2"></textarea>
      </div>
    </div>
    <div class="modal-footer">
      <button class="modal-btn" onclick="closeModal('addProcessRouteModal')">取消</button>
      <button class="modal-btn primary" onclick="v4SubmitProcessRoute()">保存</button>
    </div>
  </div>
</div>
```

**CRUD 函数**：

```javascript
function v4BuildProcessRouteTree(flat) {
  const map = new Map();
  flat.forEach(r => map.set(r.code, { ...r, children: [] }));
  const roots = [];
  flat.forEach(r => {
    const node = map.get(r.code);
    if (r.parent_code && map.has(r.parent_code)) {
      map.get(r.parent_code).children.push(node);
    } else {
      roots.push(node);
    }
  });
  return roots;
}

async function v4OpenAddProcessRouteModal(parentCode = '') {
  // 1. 加载工序到 parentCode 下拉
  const routes = await v4LoadProcessRoutes();
  const parentSel = document.getElementById('newPrParentCode');
  parentSel.innerHTML = '<option value="">-- 顶级 --</option>' +
    routes.map(r => `<option value="${escapeHtml(r.code)}">${escapeHtml(r.name)} (${escapeHtml(r.code)})</option>`).join('');
  parentSel.value = parentCode;
  // 2. 重置表单
  document.getElementById('editProcessRouteId').value = '';
  document.getElementById('newPrCode').value = '';
  document.getElementById('newPrCode').readOnly = false;
  document.getElementById('newPrName').value = '';
  document.getElementById('newPrWorkstation').value = '';
  document.getElementById('newPrSetup').value = '0';
  document.getElementById('newPrRun').value = '0';
  document.getElementById('newPrSortOrder').value = '0';
  document.getElementById('newPrRemark').value = '';
  document.getElementById('addProcessRouteTitle').textContent = '⚙️ 新增工序';
  openModal('addProcessRouteModal');
}

async function v4EditProcessRoute(id) {
  const routes = await v4LoadProcessRoutes();
  const r = routes.find(x => x.id === id);
  if (!r) { toast('工序不存在', 'error'); return; }
  await v4OpenAddProcessRouteModal(r.parent_code || '');
  document.getElementById('editProcessRouteId').value = r.id;
  document.getElementById('newPrCode').value = r.code;
  document.getElementById('newPrCode').readOnly = true;  // 编辑时编码不可改
  document.getElementById('newPrName').value = r.name;
  document.getElementById('newPrWorkstation').value = r.workstation || '';
  document.getElementById('newPrSetup').value = r.setup_minutes || 0;
  document.getElementById('newPrRun').value = r.run_minutes || 0;
  document.getElementById('newPrSortOrder').value = r.sort_order || 0;
  document.getElementById('newPrRemark').value = r.description || '';
  document.getElementById('addProcessRouteTitle').textContent = '✏️ 编辑工序';
}

async function v4SubmitProcessRoute() {
  const id = document.getElementById('editProcessRouteId').value;
  const code = document.getElementById('newPrCode').value.trim().toUpperCase();
  const name = document.getElementById('newPrName').value.trim();
  const parentCode = document.getElementById('newPrParentCode').value;
  const workstation = document.getElementById('newPrWorkstation').value.trim();
  const setup = parseFloat(document.getElementById('newPrSetup').value) || 0;
  const run = parseFloat(document.getElementById('newPrRun').value) || 0;
  const sortOrder = parseInt(document.getElementById('newPrSortOrder').value) || 0;
  const description = document.getElementById('newPrRemark').value.trim();

  if (!code || !/^[A-Z0-9_-]{2,30}$/.test(code)) {
    toast('编码仅支持大写字母、数字、下划线、横线，2-30 字符', 'error');
    return;
  }
  if (!name) { toast('请输入工序名称', 'error'); return; }

  const payload = {
    code, name, parent_code: parentCode || null, workstation,
    setup_minutes: setup, run_minutes: run,
    sort_order: sortOrder, description,
  };

  try {
    if (id) {
      await v4Api('PUT', `/production/process-routes/${id}`, payload);
      toast(`✅ 工序「${name}」已更新`, 'success');
    } else {
      await v4Api('POST', '/production/process-routes', payload);
      toast(`✅ 工序「${name}」已创建`, 'success');
    }
    v4ProcessRouteCache = null;  // 强制刷新
    closeModal('addProcessRouteModal');
    if (currentRightTab === 'process-library') {
      const container = document.getElementById('propsContainer');
      await renderProcessLibraryTab(container);
    }
  } catch (e) {
    toast((id ? '更新' : '创建') + '失败：' + (e.message || '未知错误'), 'error');
  }
}

async function v4DeleteProcessRoute(id, code) {
  if (!confirm(`确定删除工序 ${code}？\n（若该工序有子级或被 BOM 引用，将无法删除）`)) return;
  try {
    await v4Api('DELETE', `/production/process-routes/${id}`);
    toast(`✅ 工序 ${code} 已删除`, 'success');
    v4ProcessRouteCache = null;
    if (currentRightTab === 'process-library') {
      const container = document.getElementById('propsContainer');
      await renderProcessLibraryTab(container);
    }
  } catch (e) {
    toast('删除失败：' + (e.message || '未知错误'), 'error');
  }
}
```

#### Step 9：Vue 主应用工艺路线预览

**文件**：`frontend-vue/src/views/bom/components/BomStudioEmbed.vue`（修改）

**改动**：
1. 在工具栏选中节点 tag 旁新增"⏱️ 工时"tag
2. 监听 `useBomStudio` 的 `onItems` 回调，计算选中节点工时并显示

```vue
<n-tag v-if="selectedNodeWorkHours" size="small" type="warning" data-testid="work-hours-tag">
  ⏱️ {{ selectedNodeWorkHours.grand_total_hours }}h
  <span style="opacity:.6;font-size:10px"> (Setup {{ selectedNodeWorkHours.total_setup_minutes }}min · Run {{ selectedNodeWorkHours.total_run_minutes }}min)</span>
</n-tag>
```

```typescript
const selectedNodeWorkHours = ref<{ grand_total_hours: number; total_setup_minutes: number; total_run_minutes: number } | null>(null)

// 在 onNodeSelect 中：
onNodeSelect: ({ nodeId, materialId }) => {
  if (nodeId) {
    selectedNodeId.value = nodeId
    selectedMaterialId.value = materialId || null
    // 计算选中节点工时（从 iframe 同步过来的 currentBOM.tree）
    // 此处通过 sendToFrame 主动拉取 → 但简化版：根据上次 onItems 数据计算
  }
}
```

**简化方案**：从 `currentBOM` 缓存中（`onItems` 提供）查找选中节点并计算工时，无需新接口。

---

### Phase C：测试覆盖

#### Step 10：E2E 测试

**文件**：
- `d:\dev\manufacturing-base-trae\backend-go\e2e_bom_work_hours.ps1`（新建）
- `d:\dev\manufacturing-base-trae\bom-studio-v4\e2e_process_route_panel.test.html`（新建）

**`e2e_bom_work_hours.ps1` 测试项**（8 项）：

1. 登录获取 token
2. 准备 BOM（创建/选择已有 BOM，添加 3 个 items 含 process_stage）
3. 调用 GET /boms/:id/work-hours
4. 验证返回 items 数组（3 项）
5. 验证 total_setup_minutes / total_run_minutes 计算正确
6. 验证 by_process_stage 分组（应按 OP-010 聚合）
7. 验证 by_workstation 分组
8. 验证 grand_total_minutes = total_setup + total_run

**`e2e_process_route_panel.test.html` 验证项**：
- 工艺库标签点击 → 渲染工艺列表
- 树形展示顶级 + 子级
- + 新增工序 → 提交 → 列表刷新
- + 子工序 → 树形正确嵌入
- ✏️ 编辑 → 表单预填 → 保存
- 🗑️ 删除 → 确认弹窗
- 联动验证：v4OnProcessStageChange 自动带出工时

#### Step 11：单元/集成测试

**新增/更新**：
- `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\bom_work_hours_service_test.go`（新建，6 项）
  - 准备 3 个 items 含不同 process_stage
  - 验证 total_setup / total_run / grand_total 计算
  - 验证 by_process_stage / by_workstation 分组
  - 验证空 BOM 返回空数组
  - 验证未指定 process_stage 的 items 不入聚合
  - 验证子工序不重复计入顶级分组
- `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\__tests__\useBomStudio.spec.ts`（追加 2 项）
  - 选中节点 → 工时 tag 显示
  - BOM 总工时通过 onItems 计算

---

### Phase D：v4.4 交付报告

#### Step 12：交付报告

**文件**：`.trae/documents/bom-studio-v4.4-dynamic-deepening-delivery.md`（新建）

**内容结构**（与 v4.3 报告同模板）：

1. **执行概览**：日期、关键指标
2. **v4.3 收尾**：交付报告 + metadata_service 单元测试（13 项）
3. **v4.4 工艺路线深度集成**：
   - 后端 BOM 工时统计 service + handler
   - V4 工艺路线 API 集成（替换静态数据）
   - V4 属性面板工艺路线三级联动下拉
   - V4 BOMItem 工时实时计算 + 顶部徽章
   - V4 "📋 工艺库"管理面板（CRUD + 树形）
   - Vue 主应用选中节点工时预览
4. **测试覆盖**：
   - E2E `e2e_bom_work_hours.ps1` 8 项
   - E2E `e2e_process_route_panel.test.html` 7 项
   - 单元测试 `bom_work_hours_service_test.go` 6 项
   - 单元测试 `useBomStudio.spec.ts` +2 项
5. **文件清单**：新增 7 个 / 修改 6 个
6. **关键决策与遗留项**：
   - 决策 1：工艺路线 BOMItem 关联用 code 而非 ID（语义化 + Excel 友好）
   - 决策 2：BOM 工时统计走独立 API 而非前端实时计算（后端权威）
   - 决策 3：工艺库管理内嵌 V4 而非独立页（操作连贯性）
   - 决策 4：编辑工序时编码不可改（避免子级悬挂）
   - 遗留 1：工艺路线与物料绑定（process_stage → 默认工位 → 物料默认工序）
   - 遗留 2：BOM 工时甘特图可视化

---

## 4. Assumptions & Decisions

| 决策 | 理由 |
|------|------|
| **v4.3 交付报告 + 单元测试** | 按项目硬约束"100% 文档同步"和"100% 测试覆盖"，收尾缺失项 |
| **BOMItem 用 process_stage code 而非 ID 关联工艺** | 工艺路线种子数据用 code 编码（OP-010）具语义，方便 Excel 导入和跨 BOM 复用 |
| **BOM 工时统计走后端 API** | 后端权威，避免前端因缓存或节点丢失导致工时不准；支持 BOM 模板对比 |
| **工艺库管理内嵌 V4** | 用户在 V4 中编辑 BOM 时常需新建工艺，避免跨页跳转 |
| **编辑工序时编码不可改** | 编码是子级 parent_code 的引用，改动会破坏树形 |
| **删除工序前检查子级** | 与 v4.3 删除 subsystem 引用检查一致风格 |
| **工时按 (setup + run*qty) 计算** | 工业标准：setup 是单次准备，run 与数量线性相关 |
| **未指定 process_stage 的 items 不入聚合** | 数据缺失不应污染统计，但保留在 items 列表 |
| **V4 renderProps 工艺下拉独立 onchange** | 不破坏既有 v4UpdateNodeProp，工艺级联用独立函数 |

---

## 5. Verification Steps

### 后端

```powershell
cd d:\dev\manufacturing-base-trae\backend-go
go run cmd/migrate/main.go up
go run cmd/server/main.go
# v4.3 收尾验证
go test ./internal/service/production/ -run "TestMetadataService" -v
# v4.4 验证
go test ./internal/service/production/ -run "TestWorkHours" -v
pwsh ./e2e_bom_metadata.ps1
pwsh ./e2e_bom_work_hours.ps1
```

### 前端

```powershell
cd d:\dev\manufacturing-base-trae\frontend-vue
npm run test -- useBomStudio
npm run test -- BomStudioEmbed
# 手工验证
npm run dev
# 访问 http://localhost:5173/bom → 选中 BOM → 工具栏选中节点 + 工时 tag
```

### BOM Studio V4

```
访问 http://localhost:5173/bom-studio-v4/bom-studio-v4.html
1. 顶部产品/BOM 下拉动态加载
2. 选中 BOM → 工具栏"⏱️ Xh"显示 BOM 总工时
3. 选中节点 → 属性面板「工序（顶级）」+「子工序」+「工位」三级联动下拉
4. 修改顶级工序 → 子工序下拉联动 → setup/run 自动带出
5. 顶部 tab "📋 工艺库" → 树形展示 9 道种子工序
6. + 新增工序 → 提交 → 树形更新
7. + 子工序 → 树形正确嵌入
8. ✏️ 编辑 / 🗑️ 删除
9. e2e_process_route_panel.test.html 7 项验证通过
```

---

## 6. Files Summary

### 新增

| 路径 | 类型 | 关联阶段 |
|------|------|---------|
| `.trae/documents/bom-studio-v4.3-dynamic-deepening-delivery.md` | 报告 | v4.3 收尾 |
| `.trae/documents/bom-studio-v4.4-deepening-design-and-development-plan.md` | 计划 | v4.4（本文档） |
| `.trae/documents/bom-studio-v4.4-dynamic-deepening-delivery.md` | 报告 | v4.4 |
| `backend-go/internal/service/production/metadata_service_test.go` | 单元测试 | v4.3 收尾 |
| `backend-go/internal/service/production/bom_work_hours_service.go` | 后端 service | v4.4 |
| `backend-go/internal/service/production/bom_work_hours_service_test.go` | 单元测试 | v4.4 |
| `backend-go/e2e_bom_work_hours.ps1` | E2E | v4.4 |
| `bom-studio-v4/e2e_process_route_panel.test.html` | E2E | v4.4 |

### 修改

| 路径 | 改动 | 关联阶段 |
|------|------|---------|
| `backend-go/internal/api/handler/production.go` | +`GetBOMWorkHours` handler | v4.4 |
| `backend-go/internal/api/router/router.go` | +`/boms/:id/work-hours` 路由 | v4.4 |
| `backend-go/cmd/server/main.go` | +`getWorkHoursSvc()` 工厂 | v4.4 |
| `bom-studio-v4/bom-studio-v4.html` | renderProps 工艺下拉 + 工时计算 + 工艺库面板 + API 集成 | v4.4 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | 选中节点工时 tag | v4.4 |
| `frontend-vue/src/composables/__tests__/useBomStudio.spec.ts` | +2 项 v4.4 测试 | v4.4 |

---

## 7. Risk & Mitigation

| 风险 | 影响 | 缓解 |
|------|------|------|
| V4 端静态 `currentBOM.processRoute` 替换可能影响既有 demo 数据 | 中 | 在 v4LoadProcessRoutes 中保留 fallback：API 失败时回退到静态数据 |
| BOMItem 上 process_stage 字段为 varchar(30) 与 bom_process_routes.code 长度一致 | 低 | 已对齐 30 字符 |
| 编辑工艺路线时若已有 BOM 引用 code，修改会破坏引用 | 中 | 编辑时编码只读；删除时前端确认弹窗 + 后端引用检查 |
| 工艺库面板与 BOM 树面板切换可能丢状态 | 低 | currentBOM 全局缓存，不随 tab 切换丢失 |
| V4 renderProps 工艺下拉增加 3 个字段可能挤占空间 | 低 | 折叠/分组到"工艺详情"section（独立 props-section） |
| E2E 测试用真实 BOM 准备数据，可能被前置测试污染 | 中 | 使用独立 BOM 测试 ID（bom_work_hours_e2e_<timestamp>） |

---

## 8. 实施优先级

1. **P0（必须）**：Step 1-2（v4.3 收尾）
2. **P0（必须）**：Step 3-4（后端 BOM 工时统计）
3. **P1（高优）**：Step 5-6（V4 工艺 API 集成 + 属性面板联动下拉）
4. **P1（高优）**：Step 7（V4 BOMItem 工时实时计算）
5. **P2（中优）**：Step 8（V4 工艺库管理面板）
6. **P2（中优）**：Step 9（Vue 主应用工时预览）
7. **P0（必须）**：Step 10-11（E2E + 单元测试）
8. **P0（必须）**：Step 12（v4.4 交付报告）

---

**等待用户批准后进入实施阶段。**
