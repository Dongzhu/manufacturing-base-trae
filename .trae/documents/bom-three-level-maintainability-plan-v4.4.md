# 三级 BOM 数据可维护性增强实施计划 v4.4

## Context

当前 BOM Studio 已完成项目级/批次级/产品级 BOM 的页面框架、BOM Studio 嵌入编辑器、批量操作、基础校验、版本控制服务、变更通知与同步规则等基础能力。但列表页搜索与批量编辑能力薄弱、命名规范分散在多处、校验提示不直观、版本与校验入口隐藏较深、操作文档缺失，导致维护成本高、易出错。

本计划基于“增量增强现有页面”策略，在不新增独立模块、不占用左侧导航区的前提下，提升三级 BOM 数据的可维护性、维护简易性与操作便捷性。

## Goal

在现有 `/production/bom-v2` 页面内完成以下目标：

1. 优化数据结构设计，统一前后端命名与分类。
2. 建立标准化的数据命名规范和分类体系。
3. 开发更直观的用户操作界面（搜索、筛选、批量操作、版本/校验入口）。
4. 实现 BOM 物料项的批量编辑与快速检索。
5. 完善数据版本控制机制（手动/自动快照、对比、回滚）。
6. 设计自动化校验与错误提示系统。
7. 提供详细的操作文档和使用指南。
8. 简化数据更新流程，明确权限管理。

## Architecture

采用“前后端统一字典 + 公共只读数据接口 + 现有认证写接口 + 前端权限控制”的分层方案：

- **后端**：抽离常量到 `bom_const.go`，新增 `bomdict` / `bomerr` 包；公共数据接口 `/api/v1/public/bom-data/*` 供 BOM Studio iframe 无 Token 读取基础数据；写接口仍受 `production:write` 控制；复用已存在的 `bom_version_service.go` 做版本快照/对比/回滚。
- **前端**：新增 `bom-dict.ts` 统一枚举；新增 `BomListToolbar` / `BomBatchItemEditDrawer` / `BomValidationPanel` 组件；重构 `project-bom.vue` / `batch-bom.vue` / `product-bom.vue`；增强 `BomStudioEmbed.vue` 的版本与校验入口；`index.vue` 根据权限控制按钮显隐与只读模式。
- **文档**：保留 `bom-studio-deep-dynamic-integration-plan-v4.2.md` 与 `bom-studio-three-level-deep-integration-plan.md`，新建 `v4.4` 版本计划与操作指南。

## Phase 1：基础治理（常量、命名、公共只读接口、权限）✅

### 1.1 统一后端常量

**Files:**
- Create: `backend-go/internal/model/bom_const.go`
- Modify: `backend-go/internal/model/bom_deep.go`

**Changes:**
将 `bom_deep.go` 中的常量块迁移到 `bom_const.go`：

```go
package model

const (
    BOMTypeDBOM       = "dbom"
    BOMTypeEBOM       = "ebom"
    BOMTypePBOM       = "pbom"
    BOMTypeMBOM       = "mbom"
    BOMTypeSBOM       = "sbom"
    BOMTypeProjectBOM = "project_bom"
)

const (
    IndustryManufacturing = "manufacturing"
    IndustryEngineering   = "engineering"
)

const (
    BOMLevelDesign     = "design"
    BOMLevelProcess    = "process"
    BOMLevelProduction = "production"
    BOMLevelService    = "service"
)

const (
    MaterialTypeRaw       = "raw_material"
    MaterialTypePurchased = "purchased_part"
    MaterialTypeSemi      = "semi_finished"
    MaterialTypeFinished  = "finished_good"
    MaterialTypeAuxiliary = "auxiliary"
    MaterialTypePackage   = "package"
    MaterialTypeTooling   = "tooling"
    MaterialTypeService   = "service"
    MaterialTypeVirtual   = "virtual"
)

const (
    ItemTypeRaw       = "raw"
    ItemTypePart      = "part"
    ItemTypeComponent = "component"
    ItemTypeSemi      = "semi"
    ItemTypeProduct   = "product"
    ItemTypeAuxiliary = "auxiliary"
    ItemTypePackage   = "package"
    ItemTypeTooling   = "tooling"
    ItemTypeService   = "service"
    ItemTypeVirtual   = "virtual"
    ItemTypeCable     = "cable"
)

const (
    MakeOrBuyMake      = "make"
    MakeOrBuyBuy       = "buy"
    MakeOrBuyOutsource = "outsource"
)

const (
    OpTypeMachining = "machining"
    OpTypeAssembly  = "assembly"
    OpTypeWelding   = "welding"
    OpTypeTesting   = "testing"
    OpTypeAging     = "aging"
    OpTypePackaging = "packaging"
    OpTypeInspect   = "inspection"
    OpTypeSMT       = "smt"
    OpTypeDIP       = "dip"
    OpTypeCoating   = "coating"
    OpTypeDebug     = "debug"
)

const (
    ChangeTypeECR       = "ecr"
    ChangeTypeECO       = "eco"
    ChangeTypeDeviation = "deviation"
)

const (
    ChangeActionAdd     = "add"
    ChangeActionModify  = "modify"
    ChangeActionDelete  = "delete"
    ChangeActionReplace = "replace"
)
```

在 `bom_deep.go` 中删除重复常量块，保留模型定义，确保 `go build` 通过。

### 1.2 标准化字典服务

**Files:**
- Create: `backend-go/internal/pkg/bomdict/bomdict.go`

**Changes:**
提供标准化字典：

```go
package bomdict

import "github.com/manufacturing-base/backend-go/internal/model"

type DictItem struct {
    Value string `json:"value"`
    Label string `json:"label"`
}

func BOMStatusLabels() []DictItem {
    return []DictItem{
        {Value: "draft", Label: "草稿"},
        {Value: "active", Label: "启用"},
        {Value: "inactive", Label: "停用"},
        {Value: "archived", Label: "归档"},
    }
}

func BOMScopeLabels() []DictItem {
    return []DictItem{
        {Value: "project", Label: "项目级"},
        {Value: "batch", Label: "批次级"},
        {Value: "product", Label: "产品级"},
    }
}

func BOMTypeLabels() []DictItem {
    return []DictItem{
        {Value: model.BOMTypeDBOM, Label: "设计BOM"},
        {Value: model.BOMTypeEBOM, Label: "工程BOM"},
        {Value: model.BOMTypePBOM, Label: "工艺BOM"},
        {Value: model.BOMTypeMBOM, Label: "制造BOM"},
        {Value: model.BOMTypeSBOM, Label: "售后BOM"},
        {Value: model.BOMTypeProjectBOM, Label: "项目BOM"},
    }
}

func MaterialTypeLabels() []DictItem { /* ... */ }
func MakeOrBuyLabels() []DictItem    { /* ... */ }
func OpTypeLabels() []DictItem       { /* ... */ }
```

### 1.3 公共只读数据接口

**Files:**
- Create: `backend-go/internal/api/handler/public_bom_data_handler.go`
- Modify: `backend-go/internal/api/router/router.go`

**Changes:**
新增 handler：

```go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/manufacturing-base/backend-go/internal/api/response"
    "github.com/manufacturing-base/backend-go/internal/pkg/bomdict"
)

func (h *PublicBOMDataHandler) ListMaterials(c *gin.Context) {
    // 调用现有 purchase materials 查询逻辑，只返回非敏感字段
}

func (h *PublicBOMDataHandler) GetBOMTree(c *gin.Context) {
    // 调用 production.GetBOMTree 逻辑
}

func (h *PublicBOMDataHandler) ListSubsystems(c *gin.Context) {
    // 返回子系统列表
}

func (h *PublicBOMDataHandler) ListProcessRoutes(c *gin.Context) {
    // 返回工序路线列表
}

func (h *PublicBOMDataHandler) GetDict(c *gin.Context) {
    dictType := c.Param("type")
    var items interface{}
    switch dictType {
    case "status":
        items = bomdict.BOMStatusLabels()
    case "scope":
        items = bomdict.BOMScopeLabels()
    case "bom-type":
        items = bomdict.BOMTypeLabels()
    case "material-type":
        items = bomdict.MaterialTypeLabels()
    case "make-or-buy":
        items = bomdict.MakeOrBuyLabels()
    case "op-type":
        items = bomdict.OpTypeLabels()
    default:
        response.Error(c, http.StatusBadRequest, 400, "未知字典类型")
        return
    }
    response.OK(c, items)
}
```

在 `router.go` 的 `authed` 组之前注册（示例位置在主路由配置中）：

```go
publicBOM := r.Group("/api/v1/public/bom-data")
publicBOM.Use(middleware.CORS())
{
    publicBOM.GET("/materials", publicBomData.ListMaterials)
    publicBOM.GET("/boms/:id/tree", publicBomData.GetBOMTree)
    publicBOM.GET("/subsystems", publicBomData.ListSubsystems)
    publicBOM.GET("/process-routes", publicBomData.ListProcessRoutes)
    publicBOM.GET("/dict/:type", publicBomData.GetDict)
}
```

安全策略：公共接口仅返回基础数据，不返回成本、供应商、库存等敏感字段；通过 `Origin` / `Referer` 校验限制同域调用。

### 1.4 权限集成 ✅

**Files:**
- Modify: `frontend-vue/src/views/bom/index.vue`
- Modify: `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`
- Modify: `frontend-vue/src/views/bom/components/BomStudioEmbed.test.ts`

**Changes:**
在 `index.vue` 中复用现有的 `useEntityPermission` 能力矩阵判断生产模块写权限：

```typescript
import { useEntityPermission } from '@/composables/useEntityPermission'

const { canEditCapability } = useEntityPermission()
const canWrite = computed(() => canEditCapability('production_orders'))
```

该判断已覆盖 `admin` / `super_admin` 角色、`system:admin`、`production:write` 及 `production:manage` 权限。

将“新建 BOM”按钮绑定 `:disabled="!canWrite"`，创建对话框“确定”按钮绑定 `:disabled="!canWrite"`。
BOM Studio 嵌入时，无写权限自动传入 `mode="view"` 与 `:editable="canWrite"`。

在 `BomStudioEmbed.vue` 中新增 prop `editable`（默认 `true`），并新增计算属性：

```typescript
const isEditable = computed(() => props.editable && props.mode !== 'view')
```

保存、撤销、重做、另存为模板、导入按钮统一绑定 `:disabled="!isEditable"`。

**Verification:**
- `npm run test:unit -- src/views/bom/components/BomStudioEmbed.test.ts`：11/11 通过（含新增 editable=false 测试）。
- `npm run typecheck`：未引入与本次修改相关的新增 TS 错误。

## Phase 2：列表页增强（搜索、筛选、批量操作）

### 2.1 统一列表工具栏

**Files:**
- Create: `frontend-vue/src/views/bom/components/BomListToolbar.vue`

**Props / Emits:**

```vue
<script setup lang="ts">
const props = defineProps<{
  scope: 'project' | 'batch' | 'product'
  loading?: boolean
  selectedCount: number
  keyword?: string
  status?: string
  bomType?: string
}>()
const emit = defineEmits<{
  'update:keyword': [string]
  'update:status': [string]
  'update:bomType': [string]
  search: []
  refresh: []
  batchAction: [action: 'activate' | 'deactivate' | 'clone' | 'delete']
}>()
</script>
```

### 2.2 重构三级列表页

**Files:**
- Modify: `frontend-vue/src/views/bom/project-bom.vue`
- Modify: `frontend-vue/src/views/bom/batch-bom.vue`
- Modify: `frontend-vue/src/views/bom/product-bom.vue`

**Changes:**
1. 引入 `BomListToolbar` 替换手写批量操作区。
2. 状态标签从 `bom-dict.ts` 读取。
3. 搜索与筛选：调用后端列表接口并附加 `keyword`、`status`、`bom_type` 参数；若后端未支持，则先在现有 `globalSearch` 基础上做前端过滤兜底。
4. 列定义统一增加：BOM 类型、行业类型、版本、状态、物料数量、更新时间。
5. 行内操作增加“版本历史”按钮，触发抽屉展示 `bomScopeAPI.getBOMVersions(row.id)`。

## Phase 3：批量编辑物料项

### 3.1 批量编辑抽屉

**Files:**
- Create: `frontend-vue/src/views/bom/components/BomBatchItemEditDrawer.vue`

**Changes:**
提供左侧 BOM 物料项选择树，右侧批量修改字段：

```typescript
const batchForm = ref({
  quantity: undefined as number | undefined,
  unit: '',
  unit_price: undefined as number | undefined,
  position_no: '',
  process_stage: '',
  sub_process: '',
  scrap_rate: undefined as number | undefined,
  is_key_part: undefined as boolean | undefined,
})
```

提交时仅发送已填字段与选中 item IDs：

```typescript
const payload = selectedItemIds.value.map(id => ({
  id,
  ...pickDefined(batchForm.value),
}))
await bomScopeAPI.batchUpdateItems(payload)
```

### 3.2 后端批量更新扩展

**Files:**
- Modify: `backend-go/internal/service/production/bom_v2_service.go` 的 `BatchUpdateBOMItems`

**Changes:**
当前 `BatchUpdateBOMItems` 仅更新 `quantity`、`unit`、`unit_price`、`position_no`、`is_key_part`。扩展为：

```go
updates := map[string]interface{}{
    "quantity":     item.Quantity,
    "unit":         item.Unit,
    "unit_price":   item.UnitPrice,
    "position_no":  item.PositionNo,
    "process_stage": item.ProcessStage,
    "sub_process":  item.SubProcess,
    "scrap_rate":   item.ScrapRate,
    "is_key_part":  item.IsKeyPart,
    "lock_version": gorm.Expr("lock_version + 1"),
    "updated_at":   now,
}
```

并同步更新审计日志与变更通知中的字段范围。

## Phase 4：BOM Studio 集成增强（校验、版本）

### 4.1 版本控制入口

**Files:**
- Modify: `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`

**Changes:**
工具栏新增下拉菜单：

```typescript
const versionOptions = [
  { label: '查看历史版本', key: 'list' },
  { label: '创建快照', key: 'snapshot' },
  { label: '版本对比', key: 'diff' },
]
```

实现：
- `list`：弹窗展示 `bomScopeAPI.getBOMVersions(props.bomId)`。
- `snapshot`：调用 `POST /api/v1/bom-scope/versions/:bomId/snapshot`，参数 `{ change_note: '手动快照' }`。
- `diff`：选择两个版本后调用 `POST /api/v1/bom-scope/versions/diff`。
- `rollback`：在历史版本弹窗中提供回滚按钮，调用 `POST /api/v1/bom-scope/versions/rollback`。

### 4.2 校验面板

**Files:**
- Create: `frontend-vue/src/views/bom/components/BomValidationPanel.vue`
- Modify: `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`

**Changes:**
`BomValidationPanel` 接收 `issues` 列表，按 `error/warning/info` 分组展示，点击 issue 高亮对应物料项。

在 `BomStudioEmbed.vue` 工具栏新增“校验”按钮，调用 `GET /api/v1/bom-scope/validate/:bomId`，结果展示在抽屉中。

### 4.3 后端校验增强

**Files:**
- Create: `backend-go/internal/pkg/bomerr/codes.go`
- Modify: `backend-go/internal/service/production/bom_v2_service.go` 的 `ValidateBOM`

**Changes:**
`ValidateBOM` 扩展校验：
- `bom_no` 唯一性。
- `version` 格式 `x.y`。
- 物料项 `material_id` 存在性。
- 父子层级循环检测。
- 同一 BOM 内 `item_no` 唯一性。
- `Model3D` / `CustomFields` JSON 合法性。

所有 `ValidationIssue` 使用 `bomerr` 错误码。

## Phase 5：操作文档

**Files:**
- Create: `.trae/documents/bom-three-level-maintainability-plan-v4.4.md`（本文件）
- Create: `.trae/documents/bom-operation-guide-v4.4.md`

**Contents of `bom-operation-guide-v4.4.md`:**
1. 三级 BOM 概念（项目/批次/产品）。
2. 列表页搜索、筛选、批量启用/停用/克隆/删除。
3. 批量编辑物料项步骤。
4. BOM Studio 编辑、保存、撤销/重做、版本快照/对比/回滚。
5. 校验结果解读与常见错误处理。
6. 权限说明（只读用户 vs 编辑用户）。
7. 快捷键（Ctrl+K 全局搜索）。

**Constraint:** 不修改或删除 `bom-studio-deep-dynamic-integration-plan-v4.2.md` 和 `bom-studio-three-level-deep-integration-plan.md`。

## Verification

### Build & Type Check

```powershell
cd d:\dev\manufacturing-base-trae\backend-go
go build ./cmd/server
go test ./internal/model/... ./internal/pkg/bomdict/... ./internal/service/production/...

cd d:\dev\manufacturing-base-trae\frontend-vue
pnpm typecheck
```

### Manual Checks

1. **公共接口**：无痕模式访问 `GET /api/v1/public/bom-data/dict/scope`，返回 `[{value:"project",label:"项目级"},...]`。
2. **权限**：无 `production:write` 权限用户登录后，BOM Studio 保存按钮隐藏，嵌入模式为只读。
3. **列表搜索**：在项目级 BOM 列表输入关键词，结果正确过滤。
4. **批量编辑**：选中 2 条物料项，批量修改单价，保存后刷新 BOM Studio 显示新值。
5. **版本快照**：在 BOM Studio 标签页点击“创建快照”，刷新后历史版本列表出现新记录。
6. **校验提示**：创建一个数量为 0 的物料项，点击校验按钮，面板显示对应错误。
7. **文档**：`.trae/documents/` 目录下存在 `bom-operation-guide-v4.4.md`，原 v4.2/v4.3 文档未被覆盖。

## Critical Files

- `backend-go/internal/model/bom_const.go`
- `backend-go/internal/model/bom_deep.go`
- `backend-go/internal/pkg/bomdict/bomdict.go`
- `backend-go/internal/pkg/bomerr/codes.go`
- `backend-go/internal/api/handler/public_bom_data_handler.go`
- `backend-go/internal/api/router/router.go`
- `backend-go/internal/service/production/bom_v2_service.go`
- `frontend-vue/src/domain/bom-dict.ts`
- `frontend-vue/src/views/bom/components/BomListToolbar.vue`
- `frontend-vue/src/views/bom/components/BomBatchItemEditDrawer.vue`
- `frontend-vue/src/views/bom/components/BomValidationPanel.vue`
- `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`
- `frontend-vue/src/views/bom/project-bom.vue`
- `frontend-vue/src/views/bom/batch-bom.vue`
- `frontend-vue/src/views/bom/product-bom.vue`
- `frontend-vue/src/views/bom/index.vue`
- `.trae/documents/bom-operation-guide-v4.4.md`
