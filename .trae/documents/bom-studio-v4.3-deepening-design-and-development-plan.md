# BOM Studio v4.3 深化设计/开发完善计划

> 实施日期：2026-07-09  
> 关联文档：[bom-studio-v4.2-dynamic-integration-delivery.md](bom-studio-v4.2-dynamic-integration-delivery.md) · [bom-studio-deep-dynamic-integration-plan-v4.2.md](bom-studio-deep-dynamic-integration-plan-v4.2.md)  
> 状态：**待用户批准**

---

## 1. Summary（目标）

在 v4.2 已完成的双向联动、3D 渲染、收藏/最近使用基础上，继续深化 BOM Studio 的 4 个核心方向：

1. **后端子系统/工序独立 API** — 让子系统、工序脱离"只能通过 BOM 嵌套保存"的限制，支撑独立 CRUD 与全 BOM 库查询
2. **Vue 主应用双向联动** — `BomStudioEmbed.vue` 消费 `onMaterialSelect` / `onNodeSelect` 回调，主应用侧 UI 与 iframe 内高亮同步
3. **V4 子系统添加 Modal** — 落实 `openAddSubsystemModal`，从后端 ListSubsystems 拉取下拉并支持新增子系统
4. **V4 属性面板可编辑化** — 把只读 `.props-value` 升级为 `.props-input`（input/select/checkbox），编辑后写回后端 BOM

---

## 2. Current State Analysis（现状）

### 2.1 后端现状（已具备 vs 缺失）

| 模块 | 状态 | 证据 |
|------|------|------|
| `BOMSubsystem` 模型 | ✅ 已存在 | [extended.go:296-309](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/extended.go#L296-L309) |
| `bom_subsystems` 表 | ✅ 已存在 | migrations 027-028（lock_version + UUID 长度修正） |
| BOM 创建/更新时嵌套 subsystems | ✅ 已实现 | [production.go:329-388](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/production.go#L329-L388) |
| **独立 `GET /api/v1/production/subsystems`** | ❌ 缺失 | router.go 中无此路由 |
| **独立 `POST /api/v1/production/subsystems`** | ❌ 缺失 | router.go 中无此路由 |
| **独立 `PUT /api/v1/production/subsystems/:id`** | ❌ 缺失 | router.go 中无此路由 |
| **独立 `DELETE /api/v1/production/subsystems/:id`** | ❌ 缺失 | router.go 中无此路由 |
| `BOMProcessRoute` 模型 | ❌ 缺失 | grep `ProcessRoute` 0 个匹配 |
| `bom_process_routes` 表 | ❌ 缺失 | migrations 中无此表 |
| 任意 process-routes API | ❌ 缺失 | router.go 中无此路由 |

### 2.2 前端 Vue 集成现状

| 模块 | 状态 | 证据 |
|------|------|------|
| `useBomStudio` composable | ✅ 已有 v4.2 深化 | [useBomStudio.ts:30-39](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts#L30-L39) 定义 `onMaterialSelect` / `onNodeSelect` / `onItems` / `onMetaChange` 回调 |
| `useBomStudio` 内部消息处理 | ✅ 已有 5+ 种消息分支 | [useBomStudio.ts:150+](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts#L150) `handleMessage` |
| **`BomStudioEmbed.vue` 消费回调** | ❌ 未消费 | [BomStudioEmbed.vue:135-146](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue#L135-L146) 仅传 `onDirty` / `onSaved` / `onError`，未传 `onMaterialSelect` / `onNodeSelect` |
| `useBomStudio.spec.ts` 覆盖 | ⚠️ 15/15 覆盖基础，未覆盖回调 | useBomStudio.test.ts |

### 2.3 V4 BOM Studio 现状

| 模块 | 状态 | 证据 |
|------|------|------|
| 顶部 product/BOM 下拉 | ✅ 已动态 | [bom-studio-v4.html:324-335](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html#L324-L335) + [v4InitDropdowns L964](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html#L964-L979) |
| 子系统从 BOM 树提取 | ✅ 动态 | [applyBOMTreeToCurrent L1034-1063](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html#L1034-L1063) |
| **`openAddSubsystemModal` 函数** | ❌ 未定义 | grep `openAddSubsystemModal` 0 匹配 |
| 子系统添加按钮 | ❌ 无入口 | topbar L322-342 仅有物料库/校验/反查/导出/新增物料 |
| **属性面板 `.props-value`** | ❌ 只读无 input | [CSS L178](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html#L178) + `props-input` CSS 已定义但未使用 |
| `.props-input` 样式 | ✅ 已定义未用 | [CSS L296-302](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html#L296-L302) |
| 右键菜单 | ✅ 已实现 | ctxAction L400+ |

---

## 3. Proposed Changes（实施步骤）

### Phase A：后端补全

#### Step 1：新增 `BOMProcessRoute` 模型 + 迁移

**文件**：
- `d:\dev\manufacturing-base-trae\backend-go\internal\model\extended.go`（新增）
- `d:\dev\manufacturing-base-trae\backend-go\database\migrations\031_bom_process_routes.sql`（新增）

**模型定义**：
```go
type BOMProcessRoute struct {
    ID        ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
    Code      string    `gorm:"size:30;not null;index" json:"code"`        // OP-010
    Name      string    `gorm:"size:100;not null" json:"name"`             // SMT贴片
    ParentCode string   `gorm:"size:30;index" json:"parent_code"`          // 上级工序，空=顶级
    SortOrder int       `gorm:"default:0" json:"sort_order"`
    Workstation string  `gorm:"size:50" json:"workstation"`
    SetupMinutes float64 `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`
    RunMinutes   float64 `gorm:"type:decimal(8,2);default:0" json:"run_minutes"`
    Description  string  `gorm:"type:text" json:"description"`
    Base
}
func (BOMProcessRoute) TableName() string { return "bom_process_routes" }
```

**迁移 SQL**：
```sql
CREATE TABLE bom_process_routes (
    id VARCHAR(36) PRIMARY KEY,
    code VARCHAR(30) NOT NULL,
    name VARCHAR(100) NOT NULL,
    parent_code VARCHAR(30) DEFAULT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    workstation VARCHAR(50) DEFAULT NULL,
    setup_minutes DECIMAL(8,2) DEFAULT 0,
    run_minutes DECIMAL(8,2) DEFAULT 0,
    description TEXT,
    created_at DATETIME DEFAULT NULL,
    updated_at DATETIME DEFAULT NULL,
    INDEX idx_process_routes_code (code),
    INDEX idx_process_routes_parent (parent_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 种子数据：相机BOM典型工艺路线
INSERT INTO bom_process_routes (id, code, name, parent_code, sort_order, workstation, setup_minutes, run_minutes) VALUES
(UUID(), 'OP-010', 'SMT贴片', NULL, 10, 'SMT线', 15, 35),
(UUID(), 'OP-020', 'PCBA测试', 'OP-010', 20, '测试工位', 2, 8),
(UUID(), 'OP-030', '镜头组装', 'OP-020', 30, '组装线1', 3, 10),
(UUID(), 'OP-040', '灯板组装', 'OP-030', 40, '组装线1', 2, 6),
(UUID(), 'OP-050', '整机组装', 'OP-040', 50, '组装线2', 5, 15),
(UUID(), 'OP-060', '固件烧录', 'OP-050', 60, '调试工位', 2, 5),
(UUID(), 'OP-070', '老化测试', 'OP-060', 70, '老化房', 5, 1440),
(UUID(), 'OP-080', '图像校准', 'OP-070', 80, '调试工位', 3, 12),
(UUID(), 'OP-090', '终检包装', 'OP-080', 90, '包装线', 2, 7);
```

**`cmd/server/main.go` AutoMigrate** 注册 `&model.BOMProcessRoute{}`。

#### Step 2：新增 subsystems/process-routes Handler

**文件**：
- `d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\production.go`（追加 handler）
- `d:\dev\manufacturing-base-trae\backend-go\internal\api\router\router.go`（注册路由）
- `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\metadata_service.go`（新增 service）

**Handler 列表**：

| HTTP | 路径 | Handler | 功能 |
|------|------|---------|------|
| GET | `/production/subsystems` | `ListSubsystems` | 列出全部子系统（支持 `?bom_id=` 过滤） |
| POST | `/production/subsystems` | `CreateSubsystem` | 创建子系统（独立或挂到 BOM） |
| PUT | `/production/subsystems/:id` | `UpdateSubsystem` | 更新子系统 |
| DELETE | `/production/subsystems/:id` | `DeleteSubsystem` | 删除子系统（若有 BOM 引用则报错） |
| GET | `/production/process-routes` | `ListProcessRoutes` | 列出全部工序（树形结构） |
| POST | `/production/process-routes` | `CreateProcessRoute` | 创建工序 |
| PUT | `/production/process-routes/:id` | `UpdateProcessRoute` | 更新工序 |
| DELETE | `/production/process-routes/:id` | `DeleteProcessRoute` | 删除工序 |

**Service 设计**：

```go
package production

type MetadataService struct{ db *gorm.DB }

func NewMetadataService(db *gorm.DB) *MetadataService

func (s *MetadataService) ListSubsystems(ctx context.Context, bomID *string) ([]model.BOMSubsystem, error)
func (s *MetadataService) CreateSubsystem(ctx context.Context, in *SubsystemCreateInput) (*model.BOMSubsystem, error)
func (s *MetadataService) UpdateSubsystem(ctx context.Context, id string, in *SubsystemUpdateInput) (*model.BOMSubsystem, error)
func (s *MetadataService) DeleteSubsystem(ctx context.Context, id string) error

func (s *MetadataService) ListProcessRoutes(ctx context.Context) ([]ProcessRouteNode, error)
func (s *MetadataService) CreateProcessRoute(ctx context.Context, in *ProcessRouteInput) (*model.BOMProcessRoute, error)
func (s *MetadataService) UpdateProcessRoute(ctx context.Context, id string, in *ProcessRouteInput) (*model.BOMProcessRoute, error)
func (s *MetadataService) DeleteProcessRoute(ctx context.Context, id string) error

// ProcessRouteNode 树形结构（parent_code 关联）
type ProcessRouteNode struct {
    model.BOMProcessRoute
    Children []ProcessRouteNode `json:"children"`
}
```

**删除校验**：`DeleteSubsystem` 检查 `bom_items` 表中是否有 `subsystem_id` 引用，有则返回 409 冲突。

**路由注册顺序**（注意静态优先于 :id）：
```go
pr.GET("/subsystems", production.ListSubsystems)
pr.POST("/subsystems", production.CreateSubsystem)
pr.GET("/subsystems/:id", production.GetSubsystem)        // 静态优先
pr.PUT("/subsystems/:id", production.UpdateSubsystem)
pr.DELETE("/subsystems/:id", production.DeleteSubsystem)
pr.GET("/process-routes", production.ListProcessRoutes)
pr.POST("/process-routes", production.CreateProcessRoute)
pr.GET("/process-routes/:id", production.GetProcessRoute)
pr.PUT("/process-routes/:id", production.UpdateProcessRoute)
pr.DELETE("/process-routes/:id", production.DeleteProcessRoute)
```

#### Step 3：E2E 测试

**文件**：`d:\dev\manufacturing-base-trae\backend-go\e2e_bom_metadata.ps1`（新增）

**测试项**（11 项）：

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

---

### Phase B：Vue 主应用双向联动

#### Step 4：消费 `onMaterialSelect` / `onNodeSelect` 回调

**文件**：[BomStudioEmbed.vue:135-146](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue#L135-L146)

**改动**：

```typescript
const {
  // ... 现有解构
  // v4.3 新增
  notifyMaterialSelect,  // 在 useBomStudio 中暴露
  notifyNodeSelect,
} = useBomStudio({
  scope: props.scope,
  mode: props.mode,
  onDirty: (val) => emit('dirty', val),
  onSaved: (bomId) => { saving.value = false; emit('saved', bomId); message.success('BOM已保存') },
  onError: (msg) => { saving.value = false; loadError.value = msg; emit('error', msg); message.error(msg) },
  // v4.3 新增：物料选中 → 弹出主应用侧边栏物料详情
  onMaterialSelect: ({ materialId, nodeIds }) => {
    if (nodeIds.length > 0) {
      message.info(`物料 ${materialId} 在 BOM 中被 ${nodeIds.length} 个节点使用`)
    }
  },
  // v4.3 新增：节点选中 → 同步主应用选中态
  onNodeSelect: ({ nodeId, materialId }) => {
    if (nodeId) {
      selectedNodeId.value = nodeId
      selectedMaterialId.value = materialId
    }
  },
  // v4.3 新增：物料项变化 → 同步到主应用
  onItems: ({ items, subsystems }) => {
    if (items) bomItemCount.value = items.length
    if (subsystems) subsystemCount.value = subsystems.length
  },
})

// v4.3 新增：主应用选中态 ref
const selectedNodeId = ref<string | null>(null)
const selectedMaterialId = ref<string | null>(null)
const bomItemCount = ref(0)
const subsystemCount = ref(0)
```

**模板新增**（在 studio-embed-toolbar 末尾）：

```vue
<n-divider vertical />
<n-tag v-if="selectedNodeId" size="small" type="info">
  节点: {{ selectedNodeId }}
</n-tag>
<n-tag size="small">
  {{ bomItemCount }} 项 · {{ subsystemCount }} 子系统
</n-tag>
<n-button size="tiny" @click="scrollToNodeInFrame" :disabled="!selectedNodeId">
  跳转至选中节点
</n-button>
```

**主应用 → iframe 反向同步**：

```typescript
function scrollToNodeInFrame() {
  if (!selectedNodeId.value) return
  // 通过 postMessage 通知 iframe 滚动到指定节点
  const frame = frameRef.value
  frame?.contentWindow?.postMessage({
    type: 'bom-studio:focus-node',
    nodeId: selectedNodeId.value,
  }, window.location.origin)
}
```

**`useBomStudio.ts` 新增**（在 `handleMessage` 中）：

```typescript
case 'bom-studio:focus-node':
  // 接收主应用指令，高亮目标节点
  sendToFrame({ type: 'bom-studio:focus-node-result', nodeId: data.nodeId })
  break
```

**V4 端接收**（在 `bom-studio-v4.html` 末尾）：

```javascript
window.addEventListener('message', (e) => {
  if (e.data?.type === 'bom-studio:focus-node' && e.data.nodeId) {
    const treeEl = document.querySelector(`[data-node-id="${CSS.escape(e.data.nodeId)}"]`);
    if (treeEl) {
      treeEl.scrollIntoView({ behavior: 'smooth', block: 'center' });
      treeEl.classList.add('sync-highlight');
      setTimeout(() => treeEl.classList.remove('sync-highlight'), 2000);
    }
  }
});
```

#### Step 5：测试

**文件**：`d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\components\__tests__\BomStudioEmbed.test.ts`（新建）

**测试项**（5 项）：

1. ✅ `onMaterialSelect` 回调被调用时弹出 notification
2. ✅ `onNodeSelect` 回调被调用时 selectedNodeId 更新
3. ✅ 主应用 sendToFrame('bom-studio:focus-node') 触发 postMessage
4. ✅ `onItems` 回调更新 bomItemCount
5. ✅ iframe load 完成后 onReady 触发

---

### Phase C：V4 子系统添加 Modal

#### Step 6：新增 Modal HTML + 按钮

**文件**：[bom-studio-v4.html:341](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html#L341)

**工具栏新增按钮**（在 "➕ 新增物料" 之前）：

```html
<button class="topbar-btn" onclick="openAddSubsystemModal()" title="添加子系统">🏗️ + 子系统</button>
```

**Modal HTML**（在文件末尾 `</body>` 前追加，参考 validateModal 风格）：

```html
<div class="modal" id="addSubsystemModal">
  <div class="modal-content" style="max-width:480px">
    <div class="modal-header">
      <div class="modal-title">🏗️ 添加子系统</div>
      <button class="modal-close" onclick="closeModal('addSubsystemModal')">×</button>
    </div>
    <div class="modal-body">
      <div class="form-row">
        <label>子系统编码 <span style="color:var(--accent5)">*</span></label>
        <input type="text" id="newSubCode" placeholder="例如：OPTIC" maxlength="30" />
        <small style="color:var(--muted)">仅支持大写字母数字下划线，建议 3-8 字符</small>
      </div>
      <div class="form-row">
        <label>子系统名称 <span style="color:var(--accent5)">*</span></label>
        <input type="text" id="newSubName" placeholder="例如：光学组件" maxlength="100" />
      </div>
      <div class="form-row">
        <label>排序</label>
        <input type="number" id="newSubSortOrder" value="0" />
      </div>
      <div class="form-row">
        <label>说明</label>
        <textarea id="newSubRemark" rows="2" placeholder="可选：子系统备注"></textarea>
      </div>
      <div class="form-row">
        <label>关联当前BOM</label>
        <label class="switch">
          <input type="checkbox" id="newSubLinkBOM" checked />
          <span>同时挂到当前选中 BOM（{v4CurrentBOMId}）</span>
        </label>
      </div>
    </div>
    <div class="modal-footer">
      <button class="modal-btn" onclick="closeModal('addSubsystemModal')">取消</button>
      <button class="modal-btn primary" onclick="submitAddSubsystem()">保存</button>
    </div>
  </div>
</div>
```

#### Step 7：实现 `openAddSubsystemModal` + 提交逻辑

**文件**：[bom-studio-v4.html](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html)（在 v4InitDropdowns 之后追加）

```javascript
// =============================================================================
// 子系统添加 Modal
// =============================================================================
let v4SubsystemCache = []; // 最近一次拉取的子系统

async function openAddSubsystemModal() {
  // 1. 检查是否已选 BOM
  if (!v4CurrentBOMId) {
    toast('请先选择 BOM', 'warn');
    return;
  }
  // 2. 预拉取现有子系统（用于编码查重提示）
  try {
    setConnIndicator('checking');
    v4SubsystemCache = await v4Api('GET', '/production/subsystems');
  } catch (e) {
    console.warn('[V4] 预拉取子系统失败:', e);
    v4SubsystemCache = [];
  } finally {
    setConnIndicator('online');
  }
  // 3. 重置表单
  document.getElementById('newSubCode').value = '';
  document.getElementById('newSubName').value = '';
  document.getElementById('newSubSortOrder').value = String(
    (currentBOM?.subsystems?.length || 0) + 1
  );
  document.getElementById('newSubRemark').value = '';
  document.getElementById('newSubLinkBOM').checked = true;
  // 4. 显示
  openModal('addSubsystemModal');
  setTimeout(() => document.getElementById('newSubCode').focus(), 100);
}

async function submitAddSubsystem() {
  const code = document.getElementById('newSubCode').value.trim().toUpperCase();
  const name = document.getElementById('newSubName').value.trim();
  const sortOrder = parseInt(document.getElementById('newSubSortOrder').value) || 0;
  const remark = document.getElementById('newSubRemark').value.trim();
  const linkBOM = document.getElementById('newSubLinkBOM').checked;

  // 校验
  if (!code || !/^[A-Z0-9_]{2,30}$/.test(code)) {
    toast('编码仅支持大写字母、数字、下划线，2-30 字符', 'error');
    return;
  }
  if (!name) {
    toast('请输入子系统名称', 'error');
    return;
  }
  // 本地查重
  if (v4SubsystemCache.find(s => s.code === code)) {
    toast(`编码 ${code} 已存在`, 'error');
    return;
  }

  try {
    setConnIndicator('checking');
    // 1. 创建独立子系统
    const created = await v4Api('POST', '/production/subsystems', {
      code, name, sort_order: sortOrder, remark,
    });
    // 2. 关联到当前 BOM
    if (linkBOM && v4CurrentBOMId) {
      // 获取当前 BOM 详情，追加 subsystem
      const bom = await v4LoadBOM(v4CurrentBOMId);
      const subs = (bom.subsystems || []).map(s => ({
        code: s.code, name: s.name, sort_order: s.sort_order || 0, remark: s.remark || ''
      }));
      // 去重
      if (!subs.find(s => s.code === code)) {
        subs.push({ code, name, sort_order: sortOrder, remark });
        await v4Api('PUT', `/production/boms/${encodeURIComponent(v4CurrentBOMId)}`, {
          ...bom,
          subsystems: subs,
          items: bom.items || [],
        });
      }
    }
    toast(`✅ 子系统「${name}」创建成功`, 'success');
    closeModal('addSubsystemModal');
    sendToParent({
      type: 'bom-studio:subsystem-created',
      bomId: v4CurrentBOMId,
      subsystem: { code, name, sort_order: sortOrder, remark },
    });
    // 3. 刷新 BOM 树
    if (linkBOM && v4CurrentBOMId) {
      await onBOMChange(v4CurrentBOMId);
    }
  } catch (e) {
    toast('创建失败：' + (e.message || '未知错误'), 'error');
  } finally {
    setConnIndicator('online');
  }
}
```

**辅助函数**（v4Api 已有，openModal/closeModal 已存在，需新增 setConnIndicator 适配）：

```javascript
function setConnIndicator(state) {
  const el = document.getElementById('connIndicator');
  if (!el) return;
  el.className = 'conn-indicator ' + state;
  el.textContent = state === 'online' ? '●' : state === 'offline' ? '○' : '◐';
}
```

#### Step 8：`useBomStudio` 处理 `bom-studio:subsystem-created` 消息

**文件**：[useBomStudio.ts:150+](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts#L150)

```typescript
// 在 handleMessage switch 中追加
case 'bom-studio:subsystem-created':
  options.onSubsystemCreated?.(data)
  break
```

**`BomStudioOptions` 新增**：

```typescript
onSubsystemCreated?: (payload: {
  bomId: string
  subsystem: { code: string; name: string; sort_order?: number; remark?: string }
}) => void
```

#### Step 9：测试

**E2E**：`d:\dev\manufacturing-base-trae\bom-studio-v4\e2e_subsystem_modal.test.html`（HTML+JS 验证 Modal 行为）
- ✅ 打开 Modal
- ✅ 校验编码格式
- ✅ 校验重复
- ✅ 提交 → 后端创建
- ✅ 关闭 Modal

---

### Phase D：V4 属性面板可编辑化

#### Step 10：扩展 `renderProps` 函数

**文件**：[bom-studio-v4.html](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html) 中 `renderProps` 函数（定位通过 grep）

**改造方案**：将 `.props-value` 中支持的字段改为 `.props-input`：

| 字段 | 控件 | 数据类型 |
|------|------|---------|
| name | input text | string |
| code | input text | string |
| spec | input text | string |
| quantity | input number | number |
| unit | input text | string |
| unit_price | input number | number (decimal) |
| scrap_rate | input number | number (0-100) |
| position_no | input text | string |
| is_key | checkbox | boolean |
| is_auxiliary | checkbox | boolean |
| is_critical | checkbox | boolean |
| make_or_buy | select | enum: make/buy/outsource |
| process_stage | select | 来自 ListProcessRoutes 顶级 |
| sub_process | select | 联动 process_stage 子级 |
| lead_time_days | input number | integer |
| remark | textarea | string |

**`process_stage` 联动 sub_process**：

```javascript
// 预加载
let v4ProcessRouteCache = null;
async function v4LoadProcessRoutes() {
  if (v4ProcessRouteCache) return v4ProcessRouteCache;
  v4ProcessRouteCache = await v4Api('GET', '/production/process-routes');
  return v4ProcessRouteCache;
}

// 渲染时
const routes = await v4LoadProcessRoutes();
const topLevel = routes.filter(r => !r.parent_code);
const childrenOf = (code) => routes.filter(r => r.parent_code === code);

// process_stage 下拉
processStageSelect.innerHTML = '<option value="">-- 无 --</option>' +
  topLevel.map(r => `<option value="${escapeHtml(r.code)}">${escapeHtml(r.name)} (${escapeHtml(r.code)})</option>`).join('');

// sub_process 下拉（联动）
processStageSelect.onchange = () => {
  const code = processStageSelect.value;
  subProcessSelect.innerHTML = '<option value="">-- 无 --</option>' +
    childrenOf(code).map(r => `<option value="${escapeHtml(r.code)}">${escapeHtml(r.name)}</option>`).join('');
};
```

**属性变更处理**：

```javascript
function bindPropChangeHandlers(node) {
  const inputs = propsContainer.querySelectorAll('.props-input[data-prop]');
  inputs.forEach(input => {
    input.addEventListener('change', () => {
      const prop = input.dataset.prop;
      let val = input.type === 'checkbox' ? input.checked
              : input.type === 'number' ? parseFloat(input.value) || 0
              : input.value;
      node[prop] = val;
      input.classList.add('changed');
      markDirty();
      // 局部刷新（避免重新渲染整个画布）
      if (prop === 'quantity' || prop === 'unit_price') {
        updateTotalCost();
      }
      if (['is_key', 'is_auxiliary', 'is_critical', 'make_or_buy'].includes(prop)) {
        renderTree();  // 刷新树（关键件/辅料样式）
      }
      // 通知父窗口
      sendToParent({
        type: 'bom-studio:node-updated',
        nodeId: node.id,
        prop,
        val,
      });
    });
  });
}
```

**保存**（v4 已有 `saveBOM` 走 PUT `/production/boms/:id`，编辑后调用）：

```javascript
async function saveBOM() {
  if (!v4CurrentBOMId) {
    toast('请先选择 BOM', 'warn');
    return;
  }
  if (!currentBOM) {
    toast('无 BOM 数据', 'warn');
    return;
  }
  try {
    setConnIndicator('checking');
    // 收集所有变更的节点
    const items = currentBOM.root.children
      .map(n => flattenNodeToBOMItem(n))
      .filter(Boolean);
    const bom = await v4LoadBOM(v4CurrentBOMId);
    const subs = (currentBOM.subsystems || bom.subsystems || []).map(s => ({
      code: s.code, name: s.name, sort_order: s.sort_order || 0, remark: s.remark || ''
    }));
    await v4Api('PUT', `/production/boms/${encodeURIComponent(v4CurrentBOMId)}`, {
      ...bom,
      items,
      subsystems: subs,
    });
    toast('✅ BOM 已保存', 'success');
    markClean();
    sendToParent({ type: 'bom-studio:saved', bomId: v4CurrentBOMId });
  } catch (e) {
    toast('保存失败：' + (e.message || '未知错误'), 'error');
  } finally {
    setConnIndicator('online');
  }
}

function flattenNodeToBOMItem(node) {
  if (!node.materialId && !node.backendId) return null;
  return {
    id: node.backendId || null,
    material_id: node.materialId || node.materialCode,
    quantity: node.qty || 1,
    unit: node.unit || 'pcs',
    spec: node.spec || '',
    unit_price: node.price || 0,
    scrap_rate: node.scrapRate || 0,
    is_key_part: !!node.isKey,
    is_auxiliary: !!node.isAuxiliary,
    is_critical: !!node.isCritical,
    make_or_buy: node.makeOrBuy || 'buy',
    process_stage: node.processStage || '',
    sub_process: node.subProcess || '',
    position_no: node.positionNo || '',
    subsystem_id: node.sub ? findSubsystemIdByCode(node.sub) : null,
    remark: node.remark || '',
  };
}
```

#### Step 11：保存按钮接入

在 topbar-right 末尾新增：
```html
<button class="topbar-btn primary" onclick="saveBOM()" id="btnSaveBOM">💾 保存</button>
```

`markDirty` / `markClean` 状态联动：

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

#### Step 12：测试

**HTML E2E**：手工验证 + 截图
- ✅ 单击节点 → 属性面板填充可编辑控件
- ✅ 修改 quantity → totalCost 自动更新
- ✅ 修改 is_key → 树节点样式变化
- ✅ 点击保存 → 后端 PUT 200 OK
- ✅ 刷新页面 → 变更持久化

---

### Phase E：测试与文档

#### Step 13：单元/集成测试

**新增/更新**：
- `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\metadata_service_test.go`（service 单元测试）
- `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\__tests__\useBomStudio.spec.ts`（追加 v4.3 回调测试）

**覆盖项**：
- MetadataService.ListSubsystems 过滤
- MetadataService.DeleteSubsystem 引用检查
- ProcessRouteNode 树形构建
- useBomStudio.onMaterialSelect 回调链路
- BomStudioEmbed.selectedNodeId 同步

#### Step 14：交付报告

**文件**：`d:\dev\manufacturing-base-trae\.trae\documents\bom-studio-v4.3-dynamic-deepening-delivery.md`（新建）

按 v4.2 模式，含：
- 后端 API 补全（subsystems/process-routes CRUD）
- 4 个 useBomStudio 回调全部接入
- V4 Modal + 属性面板可编辑化
- 文件清单、关键决策、测试结果

---

## 4. Assumptions & Decisions

| 决策 | 理由 |
|------|------|
| **subsystems/process-routes 独立 API 而非嵌套扩展** | 当前仅 BOM 创建/更新支持嵌套，运营/库管理需求无法满足；独立 API 更符合 REST 风格 |
| **process-routes 用 parent_code 关联而非 parent_id** | 工艺路线种子数据用 code 编码更具语义（OP-010 → OP-020），方便 Excel 导入 |
| **删除 subsystem 引用检查** | 防止误删导致 BOM 树悬挂 |
| **V4 属性面板编辑后立即 markDirty** | 与 V3 行为一致，避免数据丢失 |
| **保存走 PUT /boms/:id 整树更新** | 复用现有 updateBOM 逻辑，前端 flatten 处理；后续可改为 PATCH 单字段 |
| **优先保存 BOM 的 items+subsystems 字段** | 不动 BomNo/Version 等元数据（避免 lock_version 冲突） |
| **工序/子工序用 select 而非 autocomplete** | 数据量小（< 20 条），无需搜索 |
| **V3 文件暂不修改** | v4.2 已完成 V3 全部功能，本次深化仅针对 V4 + 后端 |

---

## 5. Verification Steps

### 后端

```powershell
cd d:\dev\manufacturing-base-trae\backend-go
# 1. 迁移
go run cmd/migrate/main.go up   # 或 --auto-migrate
# 2. 启动
go run cmd/server/main.go
# 3. E2E
pwsh ./e2e_bom_metadata.ps1
```

### 前端

```powershell
cd d:\dev\manufacturing-base-trae\frontend-vue
npm run test -- useBomStudio
npm run test -- BomStudioEmbed
# 手工验证
npm run dev
# 访问 http://localhost:5173/bom → 选择 BOM → 工具栏"🏗️ + 子系统"
```

### BOM Studio V4

```
访问 http://localhost:5173/bom-studio-v4/bom-studio-v4.html
1. 顶部产品/BOM 下拉应动态加载
2. 选中 BOM → 点击节点 → 属性面板应可编辑
3. 工具栏"🏗️ + 子系统" → 填写 → 提交 → BOM 树应新增子系统
4. 工具栏"💾 保存" → 后端 PUT 应 200
```

---

## 6. Files Summary

### 新增

| 路径 | 类型 |
|------|------|
| `backend-go/internal/service/production/metadata_service.go` | 新建 |
| `backend-go/internal/service/production/metadata_service_test.go` | 新建 |
| `backend-go/database/migrations/031_bom_process_routes.sql` | 新建 |
| `backend-go/e2e_bom_metadata.ps1` | 新建 |
| `frontend-vue/src/views/bom/components/__tests__/BomStudioEmbed.test.ts` | 新建 |
| `.trae/documents/bom-studio-v4.3-dynamic-deepening-delivery.md` | 新建 |
| `bom-studio-v4/e2e_subsystem_modal.test.html` | 新建 |

### 修改

| 路径 | 改动 |
|------|------|
| `backend-go/internal/model/extended.go` | +`BOMProcessRoute` 模型 |
| `backend-go/internal/api/handler/production.go` | +8 handler 函数 |
| `backend-go/internal/api/router/router.go` | +10 路由 |
| `backend-go/cmd/server/main.go` | AutoMigrate +1 |
| `frontend-vue/src/composables/useBomStudio.ts` | +`onSubsystemCreated` 回调 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | 消费 4 个回调 + UI 状态 |
| `bom-studio-v4/bom-studio-v4.html` | +子系统 Modal + 属性面板 input + 保存按钮 |

---

## 7. Out of Scope（不在本次范围）

- V3 (bom-studio-v3.html) 不做改动
- BOM 模板导入/导出（独立 PR）
- process-routes 树形可视化编辑器
- subsystems 权限/角色管理
- 移动端适配（保留桌面端）

---

**计划生成时间**：2026-07-09  
**关联计划**：[bom-studio-deep-dynamic-integration-plan-v4.2.md](bom-studio-deep-dynamic-integration-plan-v4.2.md) · [bom-studio-v4.2-dynamic-integration-delivery.md](bom-studio-v4.2-dynamic-integration-delivery.md)
