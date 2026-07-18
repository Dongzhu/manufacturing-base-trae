# BOM Studio v4.3 项目级 BOM 管理 E2E 验证报告

## 1. 验证目标

验证 BOM Studio v4.3 新增的项目级 BOM 管理功能：

1. 项目下拉选项动态加载
2. 根据选择的项目加载该项目下完整 BOM 树
3. 项目级 BOM 向下拆解为批次级 BOM
4. 批次级 BOM 向下拆解为产品级 BOM
5. 三级层级结构一致性

## 2. 环境信息

| 组件 | 地址/版本 | 状态 |
|------|----------|------|
| 后端服务 | http://localhost:15055 | 运行中 |
| 前端服务 | http://localhost:15057 | 运行中 |
| MySQL | localhost:3306 / manufacturing | 已连接 |
| 测试账号 | admin / admin123 | 可用 |

## 3. 测试脚本

- 路径：`backend-go/e2e_v43_project_bom.ps1`
- 执行方式：`powershell -ExecutionPolicy Bypass -File e2e_v43_project_bom.ps1`

## 4. 测试结果

```
[PASS] 1. login :: token_len=332
[PASS] 2. listProjectOptions :: projects=16
  project: PRJ-CHAIN-01 (a0000001-0000-0000-0000-000000000001)
[PASS] 3. getProjectBOMsTree :: roots=4, total=4
[PASS] 4. createProjectBOM :: BOM_ID=0fda6bf5-3684-408d-9f1a-22a3fbb5f261
  batch: LOT-CHAIN-001 (b0000001-0000-0000-0000-000000000002)
[PASS] 5. projectBOM_decompose_to_batch :: BATCH_BOM_ID=484d5dda-6ba9-4542-8179-168560cd4269
  product: PRD-001 (PROD-001)
[PASS] 6. batchBOM_decompose_to_product :: PRODUCT_BOM_ID=c4373a4c-abc7-4d30-a8b2-511f6ace1b9d
[PASS] 7. tree_contains_new_projectBOM :: found=True
[PASS] 8. tree_contains_batchBOM :: found=True
[PASS] 9. tree_contains_productBOM :: found=True
[PASS] 10. 3-level_hierarchy_consistency :: P->B->P chain complete

========== E2E v4.3 Summary ==========
PASS: 10 FAIL: 0
[ALL PASS]
```

## 5. 关键修复记录

### 5.1 路由参数提取
- **问题**：`bom-scope` 路由使用 `:projectId`、`:batchId`、`:productId`、`:bomId` 等具名参数，但 handler 中使用 `paramModelID(c)`（默认读取 `:id`），导致参数为空。
- **修复**：将 `internal/api/handler/bom_scope_handler.go` 中所有相关 handler 改为 `paramModelIDNamed(c, "xxx")`。

### 5.2 项目级/批次级 BOM 无产品
- **问题**：`model.BOM.ProductID` 为 `NOT NULL`，但项目级/批次级 BOM 不关联产品。
- **修复**：将 `model.BOM.ProductID` 改为 `*ID`（可空），并同步修改所有使用点。

### 5.3 UUID 字段长度不足
- **问题**：`boms.project_id` / `boms.batch_id` / `boms.parent_bom_id` / `boms.source_bom_id` 以及 `bom_inheritances` / `bom_assemblies` / `bom_overrides` 相关字段为 varchar(20)，无法存储 UUID。
- **修复**：执行迁移 `031_bom_product_id_nullable.sql`，将相关字段扩展为 CHAR(36)。

### 5.4 唯一索引冲突
- **问题**：`boms.product_id` 参与唯一索引 `uk_bom_product_version`，改为 NULL 时需要先删除索引。
- **修复**：迁移脚本先 `DROP INDEX`，再 `MODIFY COLUMN`，最后 `ADD UNIQUE KEY` 重建索引。

### 5.5 外键约束冲突
- **问题**：`bom_inheritances` / `bom_assemblies` / `bom_overrides` 字段扩展时被外键约束阻止。
- **修复**：迁移脚本先 `DROP FOREIGN KEY`，修改列后再 `ADD CONSTRAINT` 重建。

### 5.6 前端 TypeScript 类型错误（LoginView.vue）
- **问题**：`canvas.getContext('2d')` 返回 `CanvasRenderingContext2D | null`，且 `canvasRef.value` 在闭包函数内无法被 TypeScript 窄化，导致大量 `TS18047: 'ctx' is possibly 'null'` 与 `'canvas' is possibly 'null'` 错误。
- **修复**：在模块级声明 `let canvas: HTMLCanvasElement` 与 `let ctx: CanvasRenderingContext2D`，在 `initFactoryScene()` 中完成空值校验后赋值给这两个模块级变量，后续所有绘图函数直接引用已窄化的非空变量。

### 5.7 前端 TypeScript 类型错误（VisualEditorView.vue）
- **问题**：`NIcon` 组件被导入但模板未使用；`activeModule` 计算属性声明后未被引用，产生 `TS6133` 错误。
- **修复**：从 `naive-ui` 导入列表中移除 `NIcon`；删除未使用的 `activeModule` 计算属性。

## 6. 变更文件清单

| 文件 | 变更类型 | 说明 |
|------|----------|------|
| `backend-go/internal/api/handler/bom_scope_handler.go` | 修改 | 修复路由参数提取 |
| `backend-go/internal/model/extended.go` | 修改 | BOM.ProductID 改为可空 |
| `backend-go/internal/model/bom_relations.go` | 修改 | 继承/组装/覆盖表 ID 字段扩为 varchar(36) |
| `backend-go/internal/model/types.go` | 新增 | `IDFromPtr` 辅助函数 |
| `backend-go/internal/service/production/bom_scope.go` | 修改 | 适配 ProductID 指针 |
| `backend-go/internal/service/production/bom_lineage_service.go` | 修改 | 适配 ProductID 指针 |
| `backend-go/internal/service/production/bom_v2_service.go` | 修改 | 适配 ProductID 指针 |
| `backend-go/internal/service/production/bom_version_service.go` | 修改 | 适配 ProductID 指针 |
| `backend-go/internal/service/production/bom_tree.go` | 修改 | 适配 ProductID 指针 |
| `backend-go/internal/service/production/service.go` | 修改 | 适配 ProductID 指针 |
| `backend-go/internal/service/dataio/service.go` | 修改 | 适配 ProductID 指针 |
| `backend-go/database/migrations/031_bom_product_id_nullable.sql` | 新增 | MySQL 迁移脚本 |
| `backend-go/e2e_v43_project_bom.ps1` | 新增 | E2E 测试脚本 |
| `frontend-vue/src/views/production/BomStudioView.vue` | 修改 | 移除未使用变量 |
| `frontend-vue/src/views/LoginView.vue` | 修改 | 修复 canvas/ctx 可空类型错误 |
| `frontend-vue/src/views/VisualEditorView.vue` | 修改 | 移除未使用导入与计算属性 |

## 7. 结论

BOM Studio v4.3 项目级 BOM 动态切换与向下拆解功能已通过完整 E2E 验证，三级层级结构（项目→批次→产品）数据一致，API 可用，数据库 schema 已对齐。
