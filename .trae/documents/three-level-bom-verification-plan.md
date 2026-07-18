# 三级BOM系统优化 — 验证与收尾计划

## 当前状态

Phases 1-4 已基本完成，共涉及 10 个新建文件 + 7 个修改文件。核心功能已到位：

- 审计日志表 + 索引（026 迁移）
- 审计日志模型 + 服务 + Handler
- 数据溯源服务 + Handler
- 同步引擎重试（指数退避）
- 产品级BOM继承 project_id/batch_id
- 面包屑导航 + 层级树 + 审计日志面板 + 溯源视图
- 主题 CSS 变量 + 响应式布局

## 发现的问题

通过代码审查发现以下 gap：

| # | 问题 | 位置 | 严重度 |
|---|------|------|--------|
| G1 | Update/Delete/Override 操作未植入审计钩子 | `bom_scope.go` 的 UpdateBOMOverride(721), DeleteBOMInheritance(666), DeleteBOMAssembly(684), DeleteBOMOverride(758) | 中 |
| G2 | 批量操作（BatchCreate/Update/DeleteBOMItems）未植入审计钩子 | `bom_v2_service.go` | 中 |
| G3 | BomHierarchyTree 未按项目过滤批次（所有批次显示在所有项目下） | `BomHierarchyTree.vue` | 低 |
| G4 | 缺少优化实施文档 | 文档目录 | 高 |

---

## Phase 5: Gap 修复

### 5.1 补全 Update/Delete 审计钩子

**文件**: `backend-go/internal/service/production/bom_scope.go`

在以下方法中添加审计记录（遵循现有 `if s.audit != nil { s.audit.RecordAudit(...) }` 模式，与 Create 方法保持一致）：

- **UpdateBOMOverride** (line 721): 在事务成功后记录 `action="update"`, `entity_type="bom_override"`
- **DeleteBOMOverride** (line 758): 在事务成功后记录 `action="delete"`, `entity_type="bom_override"`
- **DeleteBOMInheritance** (line 666): 在删除成功后记录 `action="delete"`, `entity_type="bom_inheritance"`
- **DeleteBOMAssembly** (line 684): 在删除成功后记录 `action="delete"`, `entity_type="bom_assembly"`

### 5.2 补全批量操作审计钩子

**文件**: `backend-go/internal/service/production/bom_v2_service.go`

在 `BatchCreateBOMItems`、`BatchUpdateBOMItems`、`BatchDeleteBOMItems` 方法中，在事务成功后对每条记录调用 `s.audit.RecordAudit()`。为避免性能问题，使用批量审计记录（在 `BOMAuditService` 中新增 `RecordAuditBatch` 方法）。

**文件**: `backend-go/internal/service/production/bom_audit_service.go`

新增批量审计方法：

```go
func (s *BOMAuditService) RecordAuditBatch(ctx context.Context, logs []model.BOMAuditLog) error {
    if len(logs) == 0 {
        return nil
    }
    return s.db.WithContext(ctx).CreateInBatches(logs, 200).Error
}
```

### 5.3 修复层级树过滤逻辑

**文件**: `frontend-vue/src/views/bom/components/BomHierarchyTree.vue`

修改 `buildTree` 方法：在构建树时，根据 `listBatchBOMs` 返回数据中的 `project_id` 字段，将批次节点归入对应项目节点下，而非全部显示在所有项目下。

实现方式：
1. 获取批次列表时同时获取 `project_id` 字段
2. 构建 `projectId -> batchNodes[]` 的映射
3. 遍历项目节点时，从映射中取出对应的批次子节点

---

## Phase 6: 验证

### 6.1 后端验证

#### 6.1.1 数据库迁移验证
```sql
-- 确认 bom_audit_logs 表存在
SHOW TABLES LIKE 'bom_audit_logs';
-- 确认索引
SHOW INDEX FROM bom_audit_logs;
-- 确认 bom_sync_rules 新增字段
DESC bom_sync_rules;
```

#### 6.1.2 API 端点验证
| 端点 | 验证方法 | 预期结果 |
|------|---------|---------|
| `GET /api/v1/bom-scope/audit-logs` | curl 请求 | 返回空列表或分页数据 |
| `POST /api/v1/bom-scope/audit-logs/restore` | curl 带 body | 返回恢复结果 |
| `GET /api/v1/bom-scope/lineage/:bomId` | curl 请求 | 返回继承链 JSON |
| `GET /api/v1/bom-scope/lineage/:bomId/context` | curl 请求 | 返回上下文 JSON |

#### 6.1.3 审计日志端到端验证
1. 创建项目级BOM → 检查 `bom_audit_logs` 表有 `action=create, bom_scope=project` 记录
2. 创建批次级BOM → 检查 `bom_audit_logs` 表有 `action=create, bom_scope=batch` 记录
3. 创建产品级BOM → 检查 `bom_audit_logs` 表有 `action=create, bom_scope=product` 记录，且 `project_id` 和 `batch_id` 不为空
4. 更新/删除操作 → 检查对应的审计记录

#### 6.1.4 溯源链路验证
1. 创建项目级BOM A → 批次级BOM B（继承A）→ 产品级BOM C（继承B）
2. 调用 `GET /api/v1/bom-scope/lineage/C的ID`
3. 验证返回路径为 C → B → A，且各节点包含正确的 bom_no, version, scope

#### 6.1.5 同步重试验证
1. 创建一个同步规则，设置 source 为可访问的 BOM，target 为已删除的 BOM（触发失败）
2. 调用同步接口
3. 验证 `bom_sync_rules` 表 `sync_retry_count` 递增，`sync_last_error` 有值
4. 验证 `bom_change_notifications` 表有 `change_type=sync_failed, severity=critical` 记录

### 6.2 前端验证

#### 6.2.1 页面渲染验证
- 访问 `/production/bom-v2` 页面
- 验证面包屑导航（BomBreadcrumb）正确渲染
- 验证层级树（BomHierarchyTree）可展开/折叠
- 验证所有 9 个 tab（项目级、批次级、产品级、关系可视化、BOM结构树、数据溯源、BOM对比、审计日志、配置模板）可正常切换

#### 6.2.2 审计日志面板验证
- 切换到"审计日志" tab
- 验证表格正确渲染（含列：时间、实体类型、操作、字段、旧值、新值、操作人）
- 验证筛选功能（日期范围、实体类型、操作类型、操作人）
- 验证"恢复"按钮可点击

#### 6.2.3 数据溯源视图验证
- 选择一个产品级BOM，切换到"数据溯源" tab
- 验证垂直时间线展示继承链
- 验证每层卡片显示 bom_no, version, scope, status
- 验证点击卡片可跳转

#### 6.2.4 响应式布局验证
- PC 端 (1920×1080): sidebar 可见，布局正常
- PC 端 (1366×768): sidebar 可见，布局正常
- 平板 (768×1024): sidebar 可折叠，主内容区占满
- 触控操作：在平板上点击 sidebar 折叠按钮、tab 切换、树节点展开均可正常操作

#### 6.2.5 交互反馈验证
- 创建BOM成功后显示 success 提示
- 创建BOM失败后显示 error 提示
- 加载中显示 loading/spin 状态
- 空数据状态显示 empty 组件

### 6.3 集成测试

#### 6.3.1 完整BOM创建流程
1. 创建项目级BOM → 添加物料项 → 创建批次级BOM（继承项目级）→ 创建产品级BOM（继承批次级）
2. 验证产品级BOM的 project_id 和 batch_id 正确继承
3. 验证溯源链路完整（产品→批次→项目）
4. 验证审计日志完整记录所有操作

#### 6.3.2 数据恢复测试
1. 创建BOM并记录审计日志
2. 修改BOM的 bom_no 或 version
3. 通过审计日志恢复到修改前的状态
4. 验证恢复后的数据与修改前一致

#### 6.3.3 同步失败重试测试
1. 创建同步规则
2. 模拟同步失败（删除目标BOM）
3. 触发同步
4. 验证重试计数递增
5. 验证最终失败后创建告警通知

---

## Phase 7: 文档生成

### 7.1 数据模型设计文档

**文件**: `.trae/documents/three-level-bom-data-model.md`

内容：
- ER 图（文字描述版）：boms ↔ bom_audit_logs ↔ bom_sync_rules 关系
- 字段定义：bom_audit_logs 表完整字段定义
- 索引设计：复合索引用途说明
- 关联关系：project_id → batch_id → product_id → bom

### 7.2 同步机制说明文档

**文件**: `.trae/documents/three-level-bom-sync-mechanism.md`

内容：
- 同步流程图（文字描述版）
- 同步策略：incremental vs full
- 冲突解决规则：source_wins / target_wins / manual
- 重试机制：指数退避（1s/2s/4s），最多3次
- 接口定义：SyncBOM / SyncBOMWithRetry
- 告警通知：BOMChangeNotification 结构

### 7.3 界面设计规范文档

**文件**: `.trae/documents/three-level-bom-ui-spec.md`

内容：
- 色彩系统：主色 #1890ff / 成功 #52c41a / 警告 #faad14 / 错误 #f5222d
- 字体层级：标题 16px/600 / 正文 14px/400 / 辅助 12px/400
- 组件规范：面包屑、层级树、表格、弹窗
- 响应式断点：≥1366px PC / 768-1365px 平板 / <768px 移动端
- 交互规范：操作反馈、加载状态、空状态

### 7.4 测试报告

**文件**: `.trae/documents/three-level-bom-test-report.md`

内容：
- 测试用例清单（编号、描述、步骤、预期结果、实际结果、状态）
- 测试数据（项目、批次、产品、BOM 的示例数据）
- 测试结果汇总（通过/失败/阻塞数量）
- 性能测试结果（查询响应时间）
- 已知问题列表

---

## 执行顺序

```
Phase 5 (Gap修复)
  ├── 5.1 补全 Update/Delete 审计钩子
  ├── 5.2 补全批量操作审计钩子
  └── 5.3 修复层级树过滤逻辑

Phase 6 (验证)
  ├── 6.1 后端验证
  ├── 6.2 前端验证
  └── 6.3 集成测试

Phase 7 (文档)
  ├── 7.1 数据模型设计文档
  ├── 7.2 同步机制说明文档
  ├── 7.3 界面设计规范文档
  └── 7.4 测试报告
```

## 文件变更清单

| 文件 | 操作 | 说明 |
|------|------|------|
| `backend-go/internal/service/production/bom_scope.go` | 修改 | 添加 Update/Delete 审计钩子 |
| `backend-go/internal/service/production/bom_v2_service.go` | 修改 | 添加批量操作审计钩子 |
| `backend-go/internal/service/production/bom_audit_service.go` | 修改 | 新增 RecordAuditBatch 方法 |
| `frontend-vue/src/views/bom/components/BomHierarchyTree.vue` | 修改 | 修复项目-批次过滤逻辑 |
| `.trae/documents/three-level-bom-data-model.md` | 新建 | 数据模型文档 |
| `.trae/documents/three-level-bom-sync-mechanism.md` | 新建 | 同步机制文档 |
| `.trae/documents/three-level-bom-ui-spec.md` | 新建 | 界面设计规范 |
| `.trae/documents/three-level-bom-test-report.md` | 新建 | 测试报告 |