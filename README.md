# 智造全链路管控系统

智能制造企业全链路追踪平台：采购 → 生产 → 质检 → 仓储 → 发货 → 物流 → 签收 → 财务 → 归档。

## 技术栈

| 层级 | 技术 |
|------|------|
| 主前端 | Vue 3 + Vite + Pinia + Naive UI（响应式多端适配） |
| 大屏 | React 18 完整管理端（与 Vue 功能对齐） |
| 流程 | Angular 17（Phase 2） |
| 主后端 | Go 1.22 + Gin |
| 契约 | OpenAPI 3.1 (`contracts/openapi.yaml`) |
| 数据库 | MySQL 8 + Redis + Kafka + MinIO |

## 快速开始

### 1. 环境要求

- Docker Desktop
- Go 1.22+
- Node.js 20+

### 2. 配置

```bash
cp .env.example .env
```

### 3. 启动基础设施

```bash
make dev-infra
# 或: docker compose -f deploy/docker-compose.dev.yml up -d
```

### 4. 数据库迁移（含种子数据）

```bash
cd backend-go
go mod tidy
go run ./cmd/migrate up
```

默认账号：开发模式下为 **admin / admin123**（会打印安全警告），生产环境必须通过环境变量 `DEVOPS_ADMIN_USERNAME` / `DEVOPS_ADMIN_PASSWORD_HASH` 配置  
种子数据：2 家供应商、3 种物料

### 5. 启动 Go 后端

```bash
make dev-go
# 健康检查: http://localhost:8088/api/v1/health
```

### 6. 启动 Vue 前端

```bash
cd frontend-vue && npm install && npm run dev
# 访问: http://localhost:3000
```

## 质量与测试

本项目已建立完整的前后端质量保障体系，覆盖单元测试、E2E 测试、静态分析、安全扫描和 CI 质量门禁。

### 质量指标

| 指标 | 当前值 | 目标 |
|------|--------|------|
| 前端测试 | 5556 tests / 257 文件 | — |
| 前端 Lines 覆盖率 | **80.17%** | 80%+ ✅ |
| 前端 Branches 覆盖率 | 71.78% | 70%+ ✅ |
| 后端 Go 测试覆盖率 | 25/28 包 ≥ 80% | 80%+ |
| CI 质量门禁 | 12 项 | — |

### 运行测试

```bash
# 前端单元测试 + 覆盖率
cd frontend-vue
npm run test:coverage

# 前端类型检查
npm run typecheck

# 前端 ESLint
npm run lint

# 后端 Go 测试
cd backend-go
make test-cover

# 后端 lint
make lint

# E2E 业务闭环测试（需后端在线）
cd frontend-vue
npx playwright test e2e/business/
```

### CI 质量门禁

CI 流水线（`.github/workflows/ci.yml`）包含 12 项质量门禁，每次提交自动验证：

| 门禁 | 工具 | 阈值 |
|------|------|------|
| 前端 ESLint | eslint | 0 warning |
| 前端类型检查 | vue-tsc | 0 error |
| 前端测试覆盖率 | vitest --coverage | lines ≥ 75% |
| 前端依赖审计 | npm audit | 0 high/critical |
| Go lint | golangci-lint v1.62 | 0 error |
| Go 构建 | go build | 通过 |
| Go 测试覆盖率 | go test -coverprofile | ≥ 80% |
| Go 漏洞扫描 | govulncheck | 0 high |
| Go 安全扫描 | gosec | 通过 |
| 密钥扫描 | gitleaks | 0 leak |
| OpenAPI 校验 | spectral + openapi-diff | 通过 |
| API E2E | Go test | 通过 |

详见 [docs/QUALITY_GATES.md](docs/QUALITY_GATES.md)。

### 审计文档

- [全面审计修复最终报告](docs/audit/AUDIT_REMEDIATION_FINAL.md) — P1-P10 各阶段完成情况
- [P7 HTML 模块审计](docs/audit/p7-html-modules-audit.md) — bom-studio 等安全审计
- [P7 Python/Angular 审计](docs/audit/p7-python-angular-audit.md) — devops-system 等安全审计
- [历史安全审计归档](docs/archive/security-audits/) — 早期审计报告

## Phase 1 已实现

- MySQL 迁移（RBAC + 采购 + 追溯）
- JWT 真实认证 + RBAC 角色
- 采购：供应商 CRUD、采购单创建、状态机、TraceID 追溯
- Vue3 响应式采购页面（供应商/订单/创建/详情+时间轴）

## Phase 1B 已实现

- 生产工单：创建、开工、报工、完工状态机
- 质量检验：IQC 待检列表、检验提交
- 仓储：库存查询、入库/出库操作
- 种子数据：产品 BOM、3 个仓库、IQC 模板

## Phase 2 已实现

- 数据库迁移 000003：客户、销售订单、发货、轨迹、签收、发票、付款
- **模块联动**（`workflow`）：采购收货→入库+IQC；生产开工→领料；完工→成品事件；签收→自动开票
- 物流 / 财务 / 全链路追溯 API + Vue 页面

## Phase 2.5 已实现（体验加固）

- **登录加固**：Session bootstrap、401 自动跳转、redirect 回跳
- **智能驾驶舱**：真实 KPI、全链路管道、最近订单、快捷入口（数据来自 MySQL，经 Redis 缓存加速）
- **AppShell**：九步工序分组导航、项目/批次工作上下文

## 数据层与缓存（真实版）

| 层级 | 说明 |
|------|------|
| MySQL 8 | 持久化主库，迁移 + 种子数据 |
| Redis | L2 缓存（列表/驾驶舱 KPI，TTL 约 60s–2min） |
| 进程内 L1 | 30s 本地缓存，减少 Redis 往返 |
| 写路径 | 业务写库成功后 `InvalidatePrefixes` 失效相关列表与驾驶舱缓存 |
| 读路径 | Cache-Aside：未命中时查库并回填缓存（懒加载） |

已接入缓存：驾驶舱摘要、采购列表、项目/批次列表。生产/仓储/物流/质检/现场写操作会失效驾驶舱 KPI 缓存。

## Phase 3 全链路页面（当前）

九步工序均已落地 Vue 页面 + 真实 API：

| 工序 | 路由 | 能力 |
|------|------|------|
| 采购 | `/purchase/orders` | 创建、审批、收货→IQC |
| 生产 | `/production/orders` | 工单、开工领料、完工入库 |
| 质检 | `/quality/inspections` | IQC/FQC、检验报告 |
| 出库 | `/warehouse/outbound` | 备运单、确认出库→发货 |
| 发货 | `/logistics/shipments` | 状态流转、签收 |
| 签收 | `/logistics/receipts` | CRUD、确认签收 |
| 安装 | `/field/installations` | CRUD、确认 |
| 验收 | `/field/acceptances` | CRUD、验收通过 |
| 资产 | `/assets` | 转固登记 |
| 项目 | `/projects` | 项目/批次、全链路隔离视图 |
| 财务 | `/finance/invoices` | 开票、付款 |
| 追溯 | `/traceability` | 动态图谱 |

```powershell
.\scripts\dev.ps1 infra
.\scripts\dev.ps1 migrate
.\scripts\dev.ps1 go
.\scripts\dev.ps1 vue
# Vue http://localhost:3000 → admin / admin123（开发模式）
# React http://localhost:3001
```

### 一键启动

```powershell
.\scripts\dev.ps1 all
```

### API 全链路 E2E

```powershell
# 需本地 MySQL（3306）、Redis 与 Go 1.22+
.\scripts\dev.ps1 migrate
.\scripts\dev.ps1 go
.\scripts\e2e-chain.ps1          # 冒烟
.\scripts\e2e-chain.ps1 -Full    # 九步：采购→质检→生产→出库→物流→签收→安装→验收→资产
```

- Playwright UI 测试需后端在线：`cd frontend-vue && npm run test:e2e`

## Phase 3 已实现（业务深化）

- **全链路导航**：工序自下而上侧栏、首页链式入口 + 动态跟踪图谱
- **BOM 闭环**：创建/编辑/激活、CSV 导入导出
- **质检深化**：多字段 Schema 模板设计器、OCR 识别录入、HTML/PDF 报告生成与预览
- **报告模板**：HTML 模板设计器（Go template 语法 + 实时预览）
- **模板样例工作台 v1.7**：样例 CRUD + 自定义字段（8 种类型）+ 数据源绑定（5 种）+ 公式/聚合字段 + 微调覆盖 + 修订回滚 + Studio UI
- **导入导出**：供应商/物料/BOM/检验/采购单/工单/库存全覆盖
- **文件服务**：本地上传 + MinIO 对象存储（可配置）
- **Python 微服务**：OCR（PDF/Word/图片）+ 中文 PDF 渲染（`backend-python`，端口 8083）
- **OpenAPI v0.4**：`contracts/openapi.yaml` 同步生产/质检/仓储/文件/模板端点（含 v1.7 样例 + 数据源 19 端点 / 11 schema）
- **CI**：`.github/workflows/ci.yml`（12 项质量门禁：ESLint + vue-tsc + vitest 覆盖率 + npm audit + golangci-lint + go test + govulncheck + gosec + gitleaks + OpenAPI + API E2E）

### Python OCR/PDF 服务

```bash
# Docker（推荐，随基础设施一起启动）
make dev-infra

# 或本地
make dev-python
# 健康检查: http://localhost:8083/health
```

后端环境变量：`PYTHON_OCR_URL=http://localhost:8083`、`STORAGE_PATH`、`MINIO_*`

## Phase 4 已实现（项目容器）

- **项目 / 批次 API**：CRUD、拆分、合并、工序推进、血缘事件
- **种子数据**：3 个示例项目 + 6 个批次（与 E2E 全链路场景对齐）
- **OpenAPI v0.5**：`/projects` 全端点契约

```bash
# 迁移后可用（需 Go + MySQL）
make migrate
make dev-go
# GET http://localhost:8088/api/v1/projects
```

## Phase 5 已实现（现场模块 + Scope 工作台）

- **现场交付**：签收 / 安装 / 验收 / 资产 CRUD + confirm/revise
- **出库备运**：`/warehouse/outbound` 全链路 CRUD + 确认扣库存 + 自动发货
- **工作上下文**：项目/批次 scope 过滤驾驶舱与各业务列表
- **种子数据**：`seedPhase6/7` 全链路 `PO-CHAIN-001` / `MO-CHAIN-001` + 现场示例数据
- **OpenAPI v0.6–v0.7.3**：现场模块、scope 参数、追溯 links、导入导出实体对齐

## Phase 6 验证与运维

- **API E2E**：`scripts/e2e-chain.ps1`（冒烟）/ `-Full`（九步全链路，可幂等重跑）
- **Playwright**：`cd frontend-vue && npm run test:e2e`（需 MySQL + 后端在线）
- **成品物料映射**：生产完工入库使用 `FG-PROD-001` 物料，出库/E2E 库存一致
- **追溯图谱**：无事件时从关联单据回退构建时间线

## 后续规划

- React 数据大屏实时 KPI 深化（已完成基础 scope + 最近单据）
- Angular 权限矩阵、模板拖拽编辑器
- 多语言后端

### 三端入口

| 端 | 端口 | 命令 |
|----|------|------|
| Vue 管理端 | 3000 | `make dev-vue` / `.\scripts\dev.ps1 vue` |
| React 大屏 | 3001 | `make dev-react` / `.\scripts\dev.ps1 react` |
| Angular 流程 | 4200 | `make dev-angular` / `.\scripts\dev.ps1 angular` |

## 响应式多端适配

- **桌面 (≥1024px)**：侧栏 + 顶栏 + 多列 KPI
- **平板 (768–1023px)**：抽屉侧栏 + 双列
- **手机 (<768px)**：底部 Tab 导航 + 单列 + 大触控区域

详见 `docs/design_master_plan.md` §7.6。

## 项目结构

```
manufacturing-base/
├── contracts/          # OpenAPI 契约
├── backend-go/         # Go 主后端（402 路由、23 个 service 包）
├── backend-python/     # Python 微服务（OCR + PDF 渲染）
├── frontend-vue/       # Vue3 管理端（90 个 view、5556 单测）
├── frontend-react/     # React 完整管理端（与 Vue 功能对齐）
├── frontend-angular/   # Angular（流程表单）
├── devops-system/      # DevOps 运维管理平台
├── bom-editor-v2/      # BOM Studio（HTML 单页应用）
├── packages/design-tokens/
├── deploy/             # Docker Compose
├── docs/               # 设计文档与审计报告
│   ├── audit/          # 审计报告（P1-P10 最终报告）
│   └── archive/        # 历史报告归档
└── .github/workflows/  # CI 质量门禁（12 项）
```

## 开发路线图

- [x] Phase 0：Monorepo + 基础设施 + Go 健康检查 + Vue 响应式登录/仪表盘
- [x] Phase 1（部分）：数据库迁移 + JWT/RBAC + 采购模块 + Vue 采购页
- [x] Phase 1B：生产工单 + 质量检验 + 仓储入出库
- [x] Phase 2：模块联动 + 物流发货 + 财务开票 + 全链路追溯
- [x] Phase 2.5：真实后端登录 + 智能驾驶舱 + Redis 缓存
- [ ] Phase 3（部分）：React 数据大屏 v1
- [ ] Phase 4：Angular 流程表单 + Java/C++/Python 多后端 + AI
- [ ] Phase 5：K8s + 压测 + E2E 全链路验收

完整设计见 [docs/design_master_plan.md](docs/design_master_plan.md)。
