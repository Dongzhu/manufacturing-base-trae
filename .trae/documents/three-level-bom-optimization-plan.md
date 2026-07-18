# 三级BOM系统集成优化实施计划

## Context

当前三级BOM系统（项目级→批次级→产品级）已具备基础CRUD、继承关系、同步规则、版本控制等核心功能，但存在以下集成度不足的问题：

1. **数据关联不完整**：产品级BOM创建时不携带project_id/batch_id上下文，导致反向追溯链路断裂
2. **缺少审计日志**：BOM数据变更无结构化记录，无法追溯修改历史和数据恢复
3. **同步机制脆弱**：同步引擎缺少失败重试和异常告警
4. **UI缺少层级导航**：无面包屑导航和层级树，三级BOM切换不流畅
5. **界面视觉不统一**：无统一的设计变量和VI标准

## 实施策略

采用**增量式**改造，在现有代码基础上扩展而非重写，遵循现有代码模式（trace service模式、handler模式、naive-ui组件模式）。

---

## Phase 1: 数据模型与数据库迁移

### 1.1 创建迁移文件 `026_bom_audit_and_optimization.sql`

**文件**: `backend-go/database/migrations/026_bom_audit_and_optimization.sql`

```sql
-- 1. 审计日志表
CREATE TABLE IF NOT EXISTS bom_audit_logs (
  id            VARCHAR(20) PRIMARY KEY,
  entity_type   VARCHAR(50) NOT NULL,
  entity_id     VARCHAR(20) NOT NULL,
  action        VARCHAR(20) NOT NULL,
  field_name    VARCHAR(100),
  old_value     TEXT,
  new_value     TEXT,
  changed_by    VARCHAR(36),
  changed_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  change_reason VARCHAR(255),
  bom_scope     VARCHAR(20),
  project_id    VARCHAR(20),
  batch_id      VARCHAR(20),
  INDEX idx_entity (entity_type, entity_id),
  INDEX idx_changed_at (changed_at),
  INDEX idx_changed_by (changed_by),
  INDEX idx_bom_scope (bom_scope),
  INDEX idx_project_id (project_id),
  INDEX idx_batch_id (batch_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2. 多维度复合索引
CREATE INDEX idx_boms_scope_project ON boms(bom_scope, project_id);
CREATE INDEX idx_boms_scope_batch ON boms(bom_scope, batch_id);
CREATE INDEX idx_boms_scope_product ON boms(bom_scope, product_id);
CREATE INDEX idx_boms_correlation ON boms(correlation_id);
CREATE INDEX idx_boms_project_batch ON boms(project_id, batch_id);

-- 3. 同步规则增加重试字段
ALTER TABLE bom_sync_rules
  ADD COLUMN sync_retry_count INT DEFAULT 0,
  ADD COLUMN sync_last_error TEXT,
  ADD COLUMN sync_next_retry_at DATETIME;
```

### 1.2 创建审计日志模型

**文件**: `backend-go/internal/model/bom_audit_log.go`（新建）

```go
package model

import "time"

type BOMAuditLog struct {
    ID           ID        `gorm:"type:varchar(20);primaryKey" json:"id"`
    EntityType   string    `gorm:"size:50;not null" json:"entity_type"`
    EntityID     ID        `gorm:"type:varchar(20);not null" json:"entity_id"`
    Action       string    `gorm:"size:20;not null" json:"action"`
    FieldName    string    `gorm:"size:100" json:"field_name,omitempty"`
    OldValue     string    `gorm:"type:text" json:"old_value,omitempty"`
    NewValue     string    `gorm:"type:text" json:"new_value,omitempty"`
    ChangedBy    *ID       `gorm:"type:varchar(36)" json:"changed_by,omitempty"`
    ChangedAt    time.Time `json:"changed_at"`
    ChangeReason string    `gorm:"size:255" json:"change_reason,omitempty"`
    BomScope     string    `gorm:"size:20" json:"bom_scope,omitempty"`
    ProjectID    *ID       `gorm:"type:varchar(20)" json:"project_id,omitempty"`
    BatchID      *ID       `gorm:"type:varchar(20)" json:"batch_id,omitempty"`
}

func (BOMAuditLog) TableName() string { return "bom_audit_logs" }
```

### 1.3 更新 BOMSyncRule 模型

**文件**: `backend-go/internal/model/bom_v2.go`（修改）

在 `BOMSyncRule` struct（第16-22行）中添加三个字段：
```go
SyncRetryCount  int        `gorm:"default:0" json:"sync_retry_count"`
SyncLastError   string     `gorm:"type:text" json:"sync_last_error,omitempty"`
SyncNextRetryAt *time.Time `json:"sync_next_retry_at,omitempty"`
```

---

## Phase 2: 后端服务层

### 2.1 创建审计日志服务

**文件**: `backend-go/internal/service/production/bom_audit_service.go`（新建）

遵循 `trace.Service` 模式（参考 `trace/service.go`），提供：
- `RecordAudit(ctx, input)` — 记录审计日志，支持批量字段变更（传入 `[]FieldChange`）
- `ListAuditLogs(ctx, filters)` — 分页查询，支持按 entity_type, entity_id, action, changed_by, 时间范围, bom_scope 过滤
- `RestoreFromAudit(ctx, entityType, entityID, targetTime)` — 数据恢复：回放审计日志到目标时间点

**Input 结构体**：
```go
type AuditLogInput struct {
    EntityType   string
    EntityID     model.ID
    Action       string
    Changes      []FieldChange
    ChangedBy    model.ID
    ChangeReason string
    BomScope     string
    ProjectID    *model.ID
    BatchID      *model.ID
}

type FieldChange struct {
    FieldName string
    OldValue  string
    NewValue  string
}
```

### 2.2 创建数据溯源服务

**文件**: `backend-go/internal/service/production/bom_lineage_service.go`（新建）

基于现有 `BOMInheritance` 表实现：
- `TraceLineage(ctx, bomID)` — 递归遍历 `BOMInheritance` 的 `child_bom_id → parent_bom_id` 链，返回完整继承路径（含各层级BOM的元数据）
- `TraceLineageDownward(ctx, bomID)` — 反向遍历：`parent_bom_id → child_bom_id`
- `GetContextualBOM(ctx, bomID)` — 解析BOM的完整上下文：通过 `ProjectID`, `BatchID`, `ProductID` 关联查询 project/batch/product 的 name/code

### 2.3 增强同步引擎重试逻辑

**文件**: `backend-go/internal/service/production/bom_v2_service.go`（修改）

在 `BOMSyncEngine` 中新增：
- `SyncBOMWithRetry(ctx, ruleID, userID)` — 包装 `SyncBOM()`，失败时按指数退避（1s/2s/4s）重试最多3次
- 每次重试后更新 `BOMSyncRule.SyncRetryCount`, `SyncLastError`, `SyncNextRetryAt`
- 最终失败时创建 `BOMChangeNotification`（severity=critical）作为异常告警

### 2.4 在 BOM 操作中植入审计钩子

**文件**: `backend-go/internal/service/production/bom_scope.go`（修改）

在以下方法中加入审计记录（遵循现有 `trace.Record` 模式，`if s.audit != nil { s.audit.RecordAudit(...) }`）：
- `CreateProjectBOM` → 记录 entity_type="bom", action="create"
- `CreateBatchBOM` → 同上
- `CreateProductBOM` → 同上，同时填充 ProjectID/BatchID 上下文（从父BOM继承）
- `UpdateBOM` → 记录 field-level diff（对比 old/new）
- `DeleteBOM` → 记录 action="delete"
- `CreateBOMOverride` / `UpdateBOMOverride` / `DeleteBOMOverride` → 记录对应操作

**文件**: `backend-go/internal/service/production/bom_v2_service.go`（修改）

在批量操作中：
- `BatchCreateBOMItems` → 逐条记录 create 审计
- `BatchUpdateBOMItems` → 逐条对比 old/new 记录 update 审计
- `BatchDeleteBOMItems` → 逐条记录 delete 审计

### 2.5 更新 Service 结构体

**文件**: `backend-go/internal/service/production/service.go`（修改）

在 `Service` struct 和 `NewService()` 中添加 `audit *BOMAuditService` 字段和初始化。

---

## Phase 3: API 层

### 3.1 创建审计日志 Handler

**文件**: `backend-go/internal/api/handler/bom_audit_handler.go`（新建）

遵循现有 handler 模式（参考 `bom_scope_handler.go`）：
- `ListBOMAuditLogs(c *gin.Context)` — 查询参数：entity_type, entity_id, action, changed_by, start_time, end_time, bom_scope, page, page_size
- `RestoreFromAudit(c *gin.Context)` — JSON body: entity_type, entity_id, target_timestamp

### 3.2 添加溯源 Handler

**文件**: `backend-go/internal/api/handler/bom_scope_handler.go`（修改，追加）

- `TraceBOMLineage(c *gin.Context)` — 从 URL param 获取 bomId，调用 `svc.TraceLineage()`
- `GetBOMContext(c *gin.Context)` — 从 URL param 获取 bomId，调用 `svc.GetContextualBOM()`

### 3.3 注册新路由

**文件**: `backend-go/internal/api/router/router.go`（修改，在第493行后追加）

```go
// 审计日志
bomScope.GET("/audit-logs", production.ListBOMAuditLogs)
bomScope.POST("/audit-logs/restore", production.RestoreFromAudit)

// 数据溯源
bomScope.GET("/lineage/:bomId", production.TraceBOMLineage)
bomScope.GET("/lineage/:bomId/context", production.GetBOMContext)
```

### 3.4 新增 API 端点规格

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/bom-scope/audit-logs?entity_type=&entity_id=&action=&changed_by=&start_time=&end_time=&bom_scope=&page=&page_size=` | 审计日志查询 |
| POST | `/bom-scope/audit-logs/restore` | 数据恢复 |
| GET | `/bom-scope/lineage/:bomId` | 完整继承链追溯 |
| GET | `/bom-scope/lineage/:bomId/context` | BOM上下文解析 |

---

## Phase 4: 前端实现

### 4.1 创建主题 CSS 变量

**文件**: `frontend-vue/src/styles/bom-theme.css`（新建）

定义 VI 标准色彩变量，用于统一所有 BOM 组件的视觉风格：
```css
:root {
  --bom-primary: #1890ff;
  --bom-success: #52c41a;
  --bom-warning: #faad14;
  --bom-error: #f5222d;
  --bom-bg-base: #f5f7fa;
  --bom-bg-card: #ffffff;
  --bom-border: #e8eaed;
  --bom-text-primary: #1f2937;
  --bom-text-secondary: #6b7280;
  --bom-radius: 8px;
  --bom-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
```

### 4.2 扩展 API 客户端

**文件**: `frontend-vue/src/api/bom-scope.ts`（修改，追加）

```typescript
// 审计日志
listAuditLogs: (params: any) => request.get('/bom-scope/audit-logs', { params }),
restoreFromAudit: (data: any) => request.post('/bom-scope/audit-logs/restore', data),

// 数据溯源
traceLineage: (bomId: string) => request.get(`/bom-scope/lineage/${bomId}`),
getBOMContext: (bomId: string) => request.get(`/bom-scope/lineage/${bomId}/context`),
```

### 4.3 创建面包屑导航组件

**文件**: `frontend-vue/src/views/bom/components/BomBreadcrumb.vue`（新建）

- 使用 naive-ui `NBreadcrumb` + `NBreadcrumbItem`
- 显示：项目级BOM名称 → 批次级BOM名称 → 产品级BOM名称
- 通过 `traceLineage` API 获取继承链，渲染可点击的面包屑
- Props: `bomId: string`
- Emits: `navigate(bomId, level)`

### 4.4 创建层级树组件

**文件**: `frontend-vue/src/views/bom/components/BomHierarchyTree.vue`（新建）

- 使用 naive-ui `NTree`
- 展示三层结构：Project → Batch → Product
- 节点展开/折叠，点击跳转
- 加载状态使用 `n-spin`，空状态使用 `n-empty`（遵循 `BOMTree.vue` 模式）

### 4.5 创建审计日志面板

**文件**: `frontend-vue/src/views/bom/components/BomAuditLogPanel.vue`（新建）

- `NDataTable` 列表（遵循 `project-bom.vue` 模式）
- 筛选栏：日期范围 (`NDatePicker`)、实体类型 (`NSelect`)、操作类型 (`NSelect`)、操作人 (`NInput`)
- 列：时间、实体类型、实体ID、操作、字段、旧值、新值、操作人
- 每行提供"恢复"按钮（调用 `restoreFromAudit` API）
- 加载/空状态处理

### 4.6 创建数据溯源视图

**文件**: `frontend-vue/src/views/bom/components/BomLineageView.vue`（新建）

- 垂直时间线样式展示继承链
- 每层显示 BOM 卡片（bom_no, version, status, scope, 关联实体名称）
- 层级之间用箭头连接
- 点击卡片跳转到对应层级详情

### 4.7 改造 BOM 管理主页

**文件**: `frontend-vue/src/views/bom/index.vue`（修改）

在现有 `n-tabs` 中新增两个 tab：
```html
<n-tab-pane name="lineage" tab="数据溯源">
  <BomLineageView />
</n-tab-pane>
<n-tab-pane name="audit" tab="审计日志">
  <BomAuditLogPanel />
</n-tab-pane>
```

同时在页面顶部添加面包屑导航（`BomBreadcrumb`），在侧边添加层级树（`BomHierarchyTree`）。布局调整为：

```
+--------------------------------------------------+
| BomBreadcrumb (Project > Batch > Product)         |
+--------------------------------------------------+
| SIDEBAR          | MAIN CONTENT (n-tabs)          |
| BomHierarchyTree | [项目级] [批次级] [产品级]      |
|                  | [关系] [结构树] [对比]          |
|                  | [溯源] [审计日志] [模板]         |
+--------------------------------------------------+
```

使用 `n-layout` + `n-layout-sider` 实现响应式布局：
- PC (≥1366px): sidebar 固定240px
- 平板 (768-1365px): sidebar 可折叠遮盖

### 4.8 响应式设计实现

遵循现有 `responsive.css` 断点模式，在 `bom-theme.css` 中追加：
```css
@media (max-width: 1365px) {
  .bom-layout-sider { position: absolute; z-index: 10; }
}
@media (max-width: 767px) {
  .bom-breadcrumb { display: none; }
}
```

---

## Phase 5: 验证

### 5.1 后端验证

1. 执行迁移：确认 `bom_audit_logs` 表创建成功，索引创建成功
2. 启动后端服务，验证新端点：
   - `GET /api/v1/bom-scope/audit-logs` 返回空列表
   - `GET /api/v1/bom-scope/lineage/:bomId` 返回继承链
3. 创建项目级BOM → 批次级BOM → 产品级BOM，验证：
   - 审计日志自动记录
   - 溯源接口返回完整链路（产品→批次→项目）
   - 产品级BOM正确携带 project_id 和 batch_id

### 5.2 前端验证

1. 启动前端开发服务器
2. 访问 `/bom` 页面，验证：
   - 面包屑导航正确显示
   - 层级树可展开/折叠
   - 审计日志面板可筛选和查看
   - 数据溯源视图正确展示继承链
3. 测试响应式布局：切换到平板视口（768×1024）验证 sidebar 折叠

### 5.3 集成测试

1. 修改BOM物料项，验证审计日志记录完整
2. 触发同步失败，验证重试逻辑和告警通知
3. 通过审计日志恢复数据，验证恢复功能

---

## 文件清单

### 新建文件 (8)
| 文件 | 用途 |
|------|------|
| `backend-go/database/migrations/026_bom_audit_and_optimization.sql` | 审计日志表+索引+ALTER |
| `backend-go/internal/model/bom_audit_log.go` | BOMAuditLog 模型 |
| `backend-go/internal/service/production/bom_audit_service.go` | 审计日志服务 |
| `backend-go/internal/service/production/bom_lineage_service.go` | 数据溯源服务 |
| `backend-go/internal/api/handler/bom_audit_handler.go` | 审计日志 API handler |
| `frontend-vue/src/styles/bom-theme.css` | VI 主题变量 |
| `frontend-vue/src/views/bom/components/BomBreadcrumb.vue` | 面包屑导航 |
| `frontend-vue/src/views/bom/components/BomHierarchyTree.vue` | 层级树 |
| `frontend-vue/src/views/bom/components/BomAuditLogPanel.vue` | 审计日志面板 |
| `frontend-vue/src/views/bom/components/BomLineageView.vue` | 数据溯源视图 |

### 修改文件 (7)
| 文件 | 变更 |
|------|------|
| `backend-go/internal/model/bom_v2.go` | BOMSyncRule 添加重试字段 |
| `backend-go/internal/service/production/service.go` | Service 添加 audit 字段 |
| `backend-go/internal/service/production/bom_scope.go` | 所有 mutation 方法添加审计钩子 |
| `backend-go/internal/service/production/bom_v2_service.go` | 同步重试逻辑+批量操作审计 |
| `backend-go/internal/api/handler/bom_scope_handler.go` | 添加溯源 handler |
| `backend-go/internal/api/router/router.go` | 注册新路由 |
| `frontend-vue/src/api/bom-scope.ts` | 添加审计/溯源 API |
| `frontend-vue/src/views/bom/index.vue` | 集成面包屑+层级树+新 tab |