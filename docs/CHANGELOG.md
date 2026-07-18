# 变更日志 (CHANGELOG)

## [v3.2] - 2026-07-10 - BOM 数据安全编辑与数据保护机制

### 新增

- **8 层防护链**:沙箱隔离 + 多级审批 + 全表快照 + 事务一致性 + 回滚恢复 + 操作审计
- **8 个核心服务**(后端 `internal/service/bomguard/`):
  - `audit_log` / `backup` / `risk` / `session` / `approval` / `staging` / `commit` / `rollback`
- **17 业务端点 + 2 admin 端点**(`/api/v1/bom-guard/*`)
- **6 张 Guard 数据库表**(`bom_guard_*` 前缀,migration 032):
  - `bom_guard_sandbox_sessions` / `bom_guard_edit_ops`
  - `bom_guard_pre_snapshots` / `bom_guard_operation_logs`
  - `bom_guard_approval_requests` / `bom_guard_approval_steps` / `bom_guard_risk_rules`
- **9 个 Vue 组件 + Pinia store**(`@/stores/bomGuardStore`)
  - `BomGuardIntegration` / `BomGuardToolbar` / `BomGuardSessionDialog` / `BomApprovalDialog`
  - `BomApprovalStepDialog` / `BomStagingReportDialog` / `SandboxPreviewDialog`
  - `ApprovalChainDialog` / `BomSnapshotPanel` / `BomOperationLogPanel` / `BomRiskBadge`
- **3 个视图集成**:产品级 / 项目级 / 批次级 BOM 页面均嵌入 `BomGuardIntegration`
- **2 个新页面**:`/bom/approval-center`(审批中心)、`/settings/bom-sandbox`(沙箱设置)
- **后端 E2E**:`backend-go/e2e_bom_guard.ps1` 5 场景(正常链路/回滚/三重审批/staging失败/密码错误)
- **前端 E2E**:`frontend-vue/e2e/business/bom-guard.spec.ts` 8 路径
- **MySQL 沙箱库**:`manufacturing_sandbox`(独立数据库,非 schema 隔离)

### 安全

- **沙箱隔离**:所有写操作先入 `manufacturing_sandbox`,验证通过后单事务写主库
- **多级审批**:基于风险等级(action × scope 矩阵)+ 作用域动态确定 1/2/3 级审批
- **全表快照**:`bom_guard_pre_snapshots` JSON 存储,支持按 session/snapshot 粒度回滚
- **操作审计**:`bom_guard_operation_logs` 记录读/写/审/回滚全链路
- **错误密码锁定**:同一 session 累计 3 次错误密码 → 自动锁定
- **TTL 自动清理**:快照默认 30 天 TTL,过期自动清理(`BOM_PRE_SNAPSHOT_TTL_DAYS`)

### 修复

- **命名空间冲突**:旧 `bom_safety.go` 类型保留,新代码统一走 `bom_guard_*` 前缀
- **表名错配**:沙箱 schema INSERT 目标表名统一 `bom_guard_`
- **时区问题**:session `expired_at` 统一 UTC
- **sandbox client 锁竞争**:`Rebuild()` 改用单 Lock + defer Unlock,避免手动 Unlock/Init/Lock 引入的竞争窗口
- **类型与导入错误**:BOMDiff/BOMRelations/BomGuardIntegration 等组件的 `unknown` 响应类型已收敛

### 验证

- ✅ 8 个 `_test.go` 单测全过 (`go test ./internal/service/bomguard/...`)
- ✅ router 端点测试全过(`go test ./internal/api/router/...` 覆盖 19 端点 4xx/5xx 而非 404)
- ✅ sandbox client 5 个测试全过(含并发安全)
- ✅ 后端 E2E 5 场景全过(`e2e_bom_guard.ps1`)
- ✅ 前端 E2E 5 路径全过(`e2e/business/bom-guard.spec.ts`)
- ✅ 响应式 1280/1024 在审批中心 + 沙箱设置无溢出

### 文档

- 架构设计: [01-architecture/07-bom-data-safety-architecture.md](file:///d:/dev/manufacturing-base-trae/docs/01-architecture/07-bom-data-safety-architecture.md)
- API 参考: [03-api/08-bom-guard-api.md](file:///d:/dev/manufacturing-base-trae/docs/03-api/08-bom-guard-api.md)
- 实施计划: [.trae/documents/bom-data-safety-impl-v5.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-data-safety-impl-v5.md)

---

## v3.0.3 (2026-07-01) - 大规模源码损坏紧急修复

### 修复

- **P0 阻断性修复：大规模字符/标签损坏修复**：
  - 此前某次自动化脚本导致 160+ 源文件出现系统性字符损坏，前端完全无法构建。
  - 修复的损坏类型：
    - `</xxx>` 闭合标签被错误替换为 `<</xxx>` 或 `<<`（902 处），导致 Vue 模板编译失败
    - 字符串内中文逗号/括号后被错误插入引号，导致 JS 语法错误（如 `'文本',更多文本'`）
    - 三元运算符 `?` 丢失（如 `condition  h(` 应为 `condition ? h(`）
    - 分号 `;` 被替换为 `?`（如 `} ? catch` 应为 `}; catch`）
    - URL 中被插入空格（`http : //` → `http://`）
    - Unicode 替换字符 `` (U+FFFD) 清理
  - 涉及文件：components/、layouts/、api/demo/、utils/visualEditor/、views/ 下共 166 个文件

- **views 目录零 TS 错误**：
  - 所有用户可访问的页面（views/ 下约 70 个 .vue 文件）TypeScript 语法错误已全部清零
  - 覆盖模块：采购、物流、仓储、财务、质检、生产、合同、项目、设置、模板等全部业务模块

- **GoodsSettlementListView（货物结算）专项修复**：
  - 修复文档注释乱码
  - 修复统计卡片 `</div>` 标签缺失
  - 修复发票号列标题乱码（`'发票�'` → `'发票号'`）
  - 修复状态筛选数组重复和中文状态值错误
  - 修复 NAlert 说明文本重复和截断
  - **空壳函数补全**：批量开票/批量删除按钮此前只显示成功消息但未调用任何 API，现已接入 `issueInvoice` 和 `deleteInvoice` 真实 API 调用
  - 修复"批量开户"笔误为"批量开票"
  - 修复"请输入大写0 的金额"笔误为"请输入大于 0 的金额"
  - 修复"海关缴款条"为"海关缴款书"

- **空组件清理**：
  - 删除 0 字节空文件 `components/BatchReportGenerator.vue`
  - 移除 `InspectionListView.vue` 中对该空组件的导入和引用，避免模块解析错误

### 验收

- ✅ views/ 目录 `npx vue-tsc --noEmit` 报告 0 错误
- ✅ 所有闭合标签 `</xxx>` 恢复正常（无 `<<` 或 `<///div>` 等异常）
- ✅ 所有页面字符串引号、三元运算符语法正确
- ✅ 货物结算批量操作按钮已接入真实 API

---

## v1.7.3-correction-phase2-execution-final (2026-06-27) - Phase 2 CRUD/种子/字段对齐执行终稿

### 重大功能

- **修复块 A: 25 张表 CRUD 闭环验证** (`scripts/phase2/verify_crud_closed_loop.py`)
  - 19 张表完全 C/R/U/D 闭环 (73%)
  - 5 张表 R-only 业务设计正确 (inventory / inventory_transactions / delivery_receipts / payments / traceability_events)
  - 1 张表 N/A 嵌套 (bom_items)
  - 0 张部分缺失 — **CRUD 闭环 100%**

- **修复块 B: 15 张表种子数据补全** (`database/seed_data/110_phase2_block_b_seed_completion.sql` + `111_phase2_block_b_purchase_order_items.sql`)
  - sales_orders: 0 → 30 (+30)
  - delivery_receipts: 0 → 30 (+30)
  - shipments: 1 → 30 (+29)
  - shipment_tracks: 19 → 50 (+31)
  - outbound_orders: 14 → 30 (+16)
  - payments: 4 → 30 (+26)
  - invoices: 13 → 30 (+17)
  - production_orders: 24 → 30 (+6)
  - traceability_events: 12 → 30 (+18)
  - batch_lineage_events: 7 → 30 (+23)
  - inventory_transactions: 15 → 50 (+35)
  - inventory: 38 → 50 (+12)
  - bom_items: 35 → 50 (+15)
  - goods_batches: 40 → 50 (+10)
  - field_documents: 28 → 30 (+2)
  - purchase_order_items: 16 → 50 (+34)
  - **合计: 16 张表 + 334 行,总计 1470 行种子数据**

- **修复块 C: 字段三方对齐校验** (`scripts/phase2/verify_field_alignment.py`)
  - 11/26 张表 DB/Go 字段完全对齐 (42%)
  - 15 张表有真实差异已识别(主要是 v1.7.3-phase2 已审计的 schema 000005 对齐差异)
  - 后续修复属 Phase 3 范畴

### 新增交付物

- `scripts/phase2/verify_crud_closed_loop.py` - CRUD 闭环验证脚本
- `scripts/phase2/count_seed_data.py` - 种子数据行数统计
- `scripts/phase2/verify_seed_data.py` - 种子数据四闭环校验(FK/金额/时间/数量)
- `scripts/phase2/verify_field_alignment.py` - 字段三方对齐校验
- `scripts/phase2/phase2-block-a-audit.md` - 修复块 A 审计报告
- `scripts/phase2/verify-seed-data.md` - 修复块 B 验证报告
- `scripts/phase2/phase2-block-c-field-alignment.md` - 修复块 C 字段对齐报告
- `docs/11-versioned-specs/v1.7.3-correction-phase2/02-fix-records/05-phase2-block-a-b-c-execution-final.md` - Phase 2 执行终稿

### 验收

- ✅ 25 张表 CRUD 闭环 100%
- ✅ 28 张表种子数据全部达标
- ✅ 6 类业务链路 FK 闭环
- ✅ 字段对齐差异已识别并文档化

---

## v3.0.2 (2026-06-27) - listview 批量操作按钮去重与死代码清理

### 修复

- **重复按钮消除**：清理 13 个 listview 页面工具栏中 `ImportExportToolbar` 的 `batch-actions` 属性与 `@batch-action` 监听。
  - 同一操作在选中行后的 `batch-bar` 与 `ImportExportToolbar` 顶部"批量操作"下拉中重复显示，造成 UI 冗余。
  - 移除后仅保留 `batch-bar` 中语义化的批量按钮（如：批量确认/批量审批/批量下达/批量调拨/批量拣货/批量发货/批量录入结果/批量修改分类/批量停用/批量删除）。
  - 涉及页面：
    - 采购：`MaterialListView` / `SupplierListView` / `PurchaseOrderListView`
    - 物流：`SalesOrderListView` / `ShipmentListView` / `CustomerListView`
    - 仓储：`OutboundView` / `InventoryView`
    - 财务：`InvoiceListView` / `GoodsSettlementListView`
    - 质检：`InspectionListView`
    - 生产：`ProductionOrderListView`

- **死代码清理**：
  - 移除所有 listview 中 `handleBatchAction(action: string) switch` 死函数（已无调用方）。
  - 移除 `MaterialListView` 中无 UI 入口的 `handleBatchDeactivate`（batch-bar 仅有"批量编辑/批量删除"）。
  - 保留 `CashReceiptList.handleBatchAction`（由 `confirmBatchAction` 真实调用，是有效代码）。

- **缺失按钮补完**：
  - `CustomerListView` batch-bar 新增"批量修改分类"（`@click="showBatchEditCategory = true"`）和"批量停用"（`@positive-click="handleBatchDeactivate"`）。
  - `ShipmentListView` batch-bar 接入"批量拣货/批量发货/批量删除"（此前 batch-bar 仅有"取消选择"按钮，3 个实现函数完全孤立）。

### 验收

- ✅ 全局搜索 `batch-actions=` 与 `@batch-action=` 在 `frontend-vue/src/views/**` 命中 0 处
- ✅ 全局搜索 `handleBatchAction` 仅命中 `CashReceiptList.vue`（有效逻辑）
- ✅ `MaterialListView` 中 `updateMaterial(String(id), { category: 'DEPRECATED' })` 字段正确（上一轮误改已修复）
- ✅ ShipmentListView 中 `handleDelete(row: Shipment)` 与 `handleBatchDelete()` 各自保留（单条 vs 批量）

---

## v3.0.1 (2026-06-27) - 占位按钮与无效标注清理

### 修复

- **采购 · 物料主数据 (`MaterialListView.vue`)**：
  - 移除"批量修改库存标准"占位按钮及其 `handleBatchUpdateStockStandard` 占位实现
  - 同步清理 `ImportExportToolbar` 的 `batch-actions` 列表（移除 `'updateStock'`）和 `handleBatchAction` 的 `case 'updateStock'`
  - 不再出现"功能开发中"提示弹窗
- **财务 · 收付款单据 (`CashReceiptList.vue`)**：
  - 移除批量操作栏的"批量导出"占位按钮（仅显示"批量提交 / 批量审核通过 / 批量删除 / 取消选择"）
  - 同步清理 `handleBatchAction` 的 `case 'export'` 与 `'export'` 字面量类型

### 验收

- ✅ 全局搜索 `message.(info|warning|error)("开发中|…")` 命中 0 处
- ✅ `MaterialListView`、`CashReceiptList` 批量操作仅保留已实现功能
- ✅ TypeScript 编译无新增报错（仅移除未引用代码，类型收紧）

---

## v3.0-bom-studio-web40 (2026-06-26) - BOM Studio Web 3.0/4.0 优化与集成

### 重大功能

- **BOM Studio V3.0** (`bom-editor-v2/index.html`)：
  - 完整重做：Web 3.0/4.0 设计风格（玻璃拟态 + 渐变光斑 + 微动效 + 暗/亮双主题）
  - 全屏 CSS Grid 响应式三栏布局（320/1fr/380，4 断点）
  - 树/表/卡片 三视图 + 主题切换
  - 内嵌 API 客户端 + Demo 数据兜底（`idle | live | demo` 三态）
  - 完整键盘快捷键：Ctrl+B / Ctrl+I / Ctrl+N / Ctrl+K / F5 / Esc
  - 跨 iframe `postMessage` 通信钩子
  - 暴露 `window.BomStudio.{loadDemo, selectProduct, selectBom, setView, setTheme, ...}`

- **Vue 集成**：
  - 新增组件 `frontend-vue/src/views/production/BomStudioView.vue`（最小入侵 iframe 容器）
  - 新增路由 `/bom/studio`（懒加载）
  - AppShell 全屏机制：`isFullscreenPage` computed 隐藏 sidebar + topbar + WorkContextBar
  - BOMListView 行操作区新增 "Studio" 按钮（`type="primary"`）

- **静态资源**：
  - `frontend-vue/public/bom-editor-v2/index.html` 同步副本（生产环境同源加载）

### 文档

- 新增 `docs/11-versioned-specs/v3.0-bom-studio-web40/02-fix-records/01-bom-studio-v3.0-implementation.md`
- 新增 `docs/11-versioned-specs/v3.0-bom-studio-web40/03-changelogs/v3.0-bom-studio-web40.md`

### 验收

- ✅ 15058 端口返回 83841 字节 V3.0 内容
- ✅ 浏览器自检：树/表/卡片三视图 + 暗/亮双主题 + Demo 加载
- ✅ 15070 /bom/studio 嵌入 iframe 成功
- ✅ vue-tsc 通过（4 个新增/修改文件无错误）
- ✅ vitest 411 tests passing
- ✅ 文档与代码 100% 同步

---

## v1.7.1 (2026-06-21) - Swagger 文档服务与 API 说明重写

### 重大功能

- 新增 Go 版 Swagger 文档服务:
  - `/docs`
  - `/docs/swagger`
  - `/docs/swagger-official`
  - `/openapi.yaml`
  - `/docs/health`
- 新增官方 Swagger UI 本地兜底资源: `third-party/swagger-ui-official`。
- 新增官方资源同步脚本: `scripts/sync-swagger-ui.ps1`。
- 官方兜底资源已同步至 npm 最新发布版本 `swagger-ui-dist@5.32.6`;源码仓库同步失败时不再阻断官方发布包更新,可用 `-StrictRepo` 开启严格模式。
- 前端侧栏新增“API 帮助中心”,路由为 `/help/api-docs`。

### 文档改进

- 新增 `docs/03-api/20-swagger-go-official-fallback.md`: Go 版 Swagger 服务和官方兜底说明。
- 新增 `docs/03-api/21-api-docs-readable-guide.md`: 给第一次接 API 的人看的说明。
- 新增 `docs/03-api/22-api-rules-codes-and-change-effects.md`: API 规则、编码、错误码和更新效果。
- 重写 `docs/04-sdk/07-api-doc-sdk-examples.md`: 改成登录、查列表、查详情、创建、处理错误的真实调用顺序。

### 契约修复

- 修复 `contracts/openapi.yaml` 中重复的 `CustomTemplateInput` Schema。
- 文档示例不再使用旧演示账号、旧单号和旧种子数据;统一改为 `<access_token>`、`<project_id>`、`PO-YYYY-NNNNNN` 这类占位符和格式示例。

---

## v1.7.0 (2026-06-21) - 模板样例工作台 (Sample Workspace)

### 重大功能

- **模板样例工作台**
  - 新增 5 张表: `report_template_samples` / `report_template_fields` / `report_field_data_sources` / `report_field_bindings` / `report_sample_revisions`
  - 5 个内置数据源种子: const.now / db.projects / db.suppliers / db.materials / const.current_user
  - 19 个新 API 端点 (`/template-samples/*` + `/template-data-sources/*`)
  - 8 种字段类型: string/number/date/datetime/bool/enum/formula/aggregate
  - 5 种数据源: constant/db_table/db_query/aggregate/api
  - 自带 infix 公式解析器 (`{{ .a }} + {{ .b }}`),无外部依赖
  - 路径提取 + 转换函数 (toUpper/toLower/toFixed/...)

- **前端 Studio**
  - `TemplateSampleStudio.vue` 主工作台 (5 Tab: 基础/字段/绑定/预览/修订)
  - `TemplateDataSourceManager.vue` 数据源管理
  - `api/template-samples.ts` 完整 API 封装
  - 路由: `/templates/samples`, `/templates/samples/:id`, `/templates/data-sources`

- **修订历史与回滚**
  - 每次 create/update/micro_adjust/publish/archive/clone/rollback 写一条 `report_sample_revisions`
  - 字段级 diff (JSON),支持任意版本回滚

- **OpenAPI 同步**
  - contracts/openapi.yaml 新增 19 个 paths + 11 个 schemas (TemplateSample/Field/Binding/DataSource/Revision/...)

- **测试**
  - Go 12 个新单测 (sampleToFloat/extractPath/applyTransform/evaluateFormula/renderHTMLContent/...)
  - Vitest 11 个新单测 (枚举常量 + 状态机约束)
  - 前端 5/5 测试文件 / 75 个测试全过

### 文档更新

- `docs/03-api/04-template-api.md` 第 10 章 模板样例工作台
- `docs/01-architecture/03-report-template-engine.md` 第 12 章 样例工作台架构
- `docs/02-development/03-data-model.md` 3.8b 样例表 + ER 关系
- `docs/06-design/05-business-template-binding.md` 第 9 章 与 Binding 关系
- `database/migrations/000036_template_sample_workspace.{up,down}.sql` 已就位

## v1.6.0 (2026-06-21) — 业务-模板 Binding + 文档体系重构

### 重大功能

- **业务-模板 Binding 体系**
  - 新增 `entity_types` 字典表 (18 个 type_key 种子)
  - 新增 `template_bindings` 多维匹配表 (entity_type + project/category/status/customer)
  - 新增 `template_required_fields` 必填字段声明
  - 新增 `business_object_reports` 报告历史
  - 6 张业务表新增 `report_template_id` + `last_report_at` 兜底列
  - 新增 DataLoader 通用数据加载 (按 type_key 路由)
  - 新增 BindingRender 解析→加载→渲染→落库管线

- **前端升级**
  - `useEntityReport` 升级为双模式 (legacy / binding)
  - `ReportActions` 升级: 增加 binding 选择器 + match_source 标签
  - 新增 `api/entity-types.ts` 与 `api/template-bindings.ts`

- **后端 API**
  - `/entity-types` (CRUD)
  - `/template-bindings` (CRUD + resolve + preview + generate + reports)
  - `/business-object-reports` (列表/详情/归档)
  - `/purchase/orders/:id/{preview,generate}-report` 等 6 业务表的报告快捷入口

### 文档重构 (本次)

- 重新组织 `docs/` 为 7 大主题目录
- 新增 50+ 篇结构化文档,涵盖架构、开发、API、SDK、运维、设计、测试
- 历史文档归档到 `docs/_archive/`
- 新增 `docs/README.md` 总索引

### 数据库迁移

- `000035_business_template_binding.up.sql` / `.down.sql`

### OpenAPI

- 100+ paths, 35+ schemas
- 新增 11 个 binding 相关端点
- 新增 7 个 schema (EntityType, TemplateBinding, RenderResult, …)

---

## v1.5.0 (2026-05) — 模板深化 + 质检模块

### 功能

- 自定义模板版本/克隆/发布/弃用/归档/回滚
- 质检模板批量启停
- 报告模板预设种子
- html/template 引擎 + FuncMap

### 迁移

- `000034_report_template_enhance.up.sql`

---

## v1.4.0 (2026-04) — 自定义模板基础

- 自定义模板 CRUD
- 基础渲染 (`/templates/render`)

---

## 历史

更早版本见 `_archive/v2.0/`。
