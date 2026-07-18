# 三级BOM系统实施计划

## 一、当前状态分析

### 1.1 已完成工作 ✅

**后端实现（100%完成）**
- ✅ 数据库迁移脚本（000051, 000052）
- ✅ 数据模型定义（BOM, BOMInheritance, BOMAssembly, BOMOverride）
- ✅ 业务服务层（bom_scope.go, bom_v2_service.go）
- ✅ API处理器（bom_scope_handler.go）
- ✅ 路由配置（39个API端点）

**核心功能**
- ✅ 三级BOM创建（项目级/批次级/产品级）
- ✅ BOM继承关系管理
- ✅ BOM组装关系管理
- ✅ BOM覆盖规则管理
- ✅ BOM展开算法（合并继承+覆盖）
- ✅ 批量操作（创建/更新/删除）
- ✅ 数据校验（单级/跨层级）
- ✅ 同步引擎（跨层级数据同步）
- ✅ 变更通知机制

### 1.2 待完成工作 ⏳

**前端实现（0%）**
- ⏳ BOM管理主页面（三级切换）
- ⏳ BOM树形结构展示
- ⏳ BOM编辑器（物料项管理）
- ⏳ BOM关系可视化（继承/组装/覆盖）
- ⏳ BOM对比工具
- ⏳ BOM配置模板管理
- ⏳ 响应式布局适配

**集成测试**
- ⏳ 数据库迁移执行
- ⏳ API接口测试
- ⏳ 前后端联调
- ⏳ 性能测试

---

## 二、实施计划

### 阶段1：数据库迁移（预计0.5天）

**任务清单**
1. 备份现有数据库
2. 执行迁移脚本 000051_bom_scope_level.up.sql
3. 执行迁移脚本 000052_bom_relations.up.sql
4. 验证迁移结果（表结构、索引、外键）
5. 回填测试数据（bom_scope字段）

**验证标准**
- [ ] boms表包含bom_scope字段
- [ ] bom_inheritances表创建成功
- [ ] bom_assemblies表创建成功
- [ ] bom_overrides表创建成功
- [ ] 现有BOM数据正确回填scope

---

### 阶段2：前端BOM管理页面（预计3天）

#### 2.1 路由与页面结构（0.5天）

**文件清单**
```
frontend/src/views/bom/
├── index.vue              # BOM管理主页面（三级切换）
├── project-bom.vue        # 项目级BOM管理
├── batch-bom.vue          # 批次级BOM管理
├── product-bom.vue        # 产品级BOM管理
├── bom-compare.vue        # BOM对比工具
└── components/
    ├── BOMTree.vue        # BOM树形组件
    ├── BOMEditor.vue      # BOM编辑器
    ├── BOMRelations.vue   # BOM关系可视化
    ├── BOMDiff.vue        # BOM差异对比
    └── BOMConfigTemplate.vue # 配置模板
```

**路由配置**
```typescript
// frontend/src/router/modules/bom.ts
export default {
  path: '/bom',
  name: 'BOM',
  component: () => import('@/views/bom/index.vue'),
  meta: { title: 'BOM管理', icon: 'tree' },
  children: [
    { path: 'project', name: 'ProjectBOM', component: () => import('@/views/bom/project-bom.vue') },
    { path: 'batch', name: 'BatchBOM', component: () => import('@/views/bom/batch-bom.vue') },
    { path: 'product', name: 'ProductBOM', component: () => import('@/views/bom/product-bom.vue') },
    { path: 'compare', name: 'BOMCompare', component: () => import('@/views/bom/bom-compare.vue') },
  ]
}
```

#### 2.2 API接口封装（0.5天）

**文件清单**
```
frontend/src/api/
├── bom-scope.ts           # 三级BOM API
├── bom-relations.ts       # BOM关系 API
└── bom-operations.ts      # BOM操作 API
```

**核心接口**
```typescript
// bom-scope.ts
export const bomScopeAPI = {
  // 项目级BOM
  listProjectBOMs: (projectId: string) => request.get(`/bom-scope/project/${projectId}`),
  createProjectBOM: (projectId: string, data: any) => request.post(`/bom-scope/project/${projectId}`, data),
  getProjectBOM: (projectId: string, bomId: string) => request.get(`/bom-scope/project/${projectId}/${bomId}`),
  updateProjectBOM: (projectId: string, bomId: string, data: any) => request.put(`/bom-scope/project/${projectId}/${bomId}`, data),
  deleteProjectBOM: (projectId: string, bomId: string) => request.delete(`/bom-scope/project/${projectId}/${bomId}`),
  
  // 批次级BOM
  listBatchBOMs: (batchId: string) => request.get(`/bom-scope/batch/${batchId}`),
  createBatchBOM: (batchId: string, data: any) => request.post(`/bom-scope/batch/${batchId}`, data),
  
  // BOM关系
  createInheritance: (data: any) => request.post('/bom-scope/inherit', data),
  listChildBOMs: (parentBomId: string) => request.get(`/bom-scope/inherit/children/${parentBomId}`),
  getParentBOM: (childBomId: string) => request.get(`/bom-scope/inherit/parent/${childBomId}`),
  
  createAssembly: (data: any) => request.post('/bom-scope/assemble', data),
  listComponentBOMs: (assemblyBomId: string) => request.get(`/bom-scope/assemble/components/${assemblyBomId}`),
  
  createOverride: (data: any) => request.post('/bom-scope/override', data),
  listOverrides: (bomId: string) => request.get(`/bom-scope/override/${bomId}`),
  
  // BOM展开
  expandBOM: (bomId: string) => request.get(`/bom-scope/expand/${bomId}`),
  
  // 批量操作
  batchCreateItems: (data: any) => request.post('/bom-scope/items/batch-create', data),
  batchUpdateItems: (data: any) => request.post('/bom-scope/items/batch-update', data),
  batchDeleteItems: (data: any) => request.post('/bom-scope/items/batch-delete', data),
  
  // 校验
  validateBOM: (bomId: string) => request.get(`/bom-scope/validate/${bomId}`),
  crossLevelConsistency: (bomId: string) => request.get(`/bom-scope/consistency/${bomId}`),
}
```

#### 2.3 主页面实现（1天）

**index.vue 核心功能**
- 三级BOM切换标签页（项目/批次/产品）
- 左侧BOM列表（树形结构）
- 右侧BOM详情/编辑器
- 顶部操作栏（新建/导入/导出/批量操作）

**UI布局**
```
┌─────────────────────────────────────────────┐
│  [项目级] [批次级] [产品级]  [对比] [模板]    │
├──────────────┬──────────────────────────────┤
│              │                              │
│  BOM树形列表  │      BOM详情/编辑器           │
│  - 项目A      │                              │
│    - 批次1    │   ┌─────────────────────┐   │
│      - 产品1  │   │ 物料项表格           │   │
│    - 批次2    │   │ - 物料编码           │   │
│  - 项目B      │   │ - 数量              │   │
│              │   │ - 单价              │   │
│              │   │ - 操作              │   │
│              │   └─────────────────────┘   │
│              │                              │
└──────────────┴──────────────────────────────┘
```

#### 2.4 BOM树形组件（0.5天）

**BOMTree.vue 功能**
- 递归展示BOM层级
- 支持展开/折叠
- 节点右键菜单（新建子BOM/编辑/删除/查看关系）
- 拖拽排序
- 节点图标区分（项目/批次/产品）

#### 2.5 BOM编辑器（0.5天）

**BOMEditor.vue 功能**
- 物料项表格（NDataTable）
- 批量选择/操作
- 新增物料项（弹窗表单）
- 编辑物料项（行内编辑）
- 删除物料项（确认弹窗）
- 物料项排序（拖拽）

---

### 阶段3：BOM关系可视化（预计1天）

#### 3.1 BOM关系图（0.5天）

**BOMRelations.vue 功能**
- 使用ECharts/D3.js展示BOM关系图
- 节点表示BOM，边表示关系
- 边类型区分（继承/组装/覆盖）
- 点击节点查看详情
- 拖拽调整布局

**关系类型可视化**
```
继承关系：实线箭头（父→子）
组装关系：虚线箭头（组装→组件）
覆盖关系：红色标记（覆盖的物料项）
```

#### 3.2 BOM对比工具（0.5天）

**BOMDiff.vue 功能**
- 选择两个BOM进行对比
- 差异高亮显示
- 差异统计（新增/删除/修改）
- 差异导出报告

**对比维度**
- 物料项差异
- 数量差异
- 价格差异
- 结构差异

---

### 阶段4：集成测试（预计1天）

#### 4.1 后端API测试（0.5天）

**测试用例**
1. 创建项目级BOM
2. 创建批次级BOM（继承项目BOM）
3. 创建产品级BOM（继承批次BOM）
4. 创建BOM继承关系
5. 创建BOM组装关系
6. 创建BOM覆盖规则
7. 展开BOM（验证合并逻辑）
8. 批量操作（创建/更新/删除）
9. 数据校验（单级/跨层级）

**测试工具**
- Postman集合测试
- curl命令行测试
- 自动化测试脚本

#### 4.2 前后端联调（0.5天）

**联调清单**
- [ ] BOM列表加载
- [ ] BOM创建/编辑/删除
- [ ] BOM关系管理
- [ ] BOM展开查询
- [ ] 批量操作
- [ ] 数据校验

---

### 阶段5：性能优化（预计0.5天）

**优化点**
1. BOM树懒加载（避免一次性加载全部）
2. BOM展开分页（大量物料项）
3. 缓存策略（热点BOM数据）
4. 前端虚拟滚动（大列表）

**性能指标**
- BOM列表加载 < 1s
- BOM展开查询 < 2s
- 编辑响应 < 3s
- 支持50并发用户

---

## 三、技术栈

### 后端
- Go 1.21+
- Gin框架
- GORM
- MySQL 8.0

### 前端
- Vue 3.4+
- TypeScript 5.0+
- Naive UI组件库
- Pinia状态管理
- Vue Router 4
- ECharts（关系图可视化）

---

## 四、风险与应对

| 风险 | 影响 | 应对措施 |
|------|------|----------|
| 数据库迁移失败 | 高 | 备份数据，测试环境先验证 |
| BOM展开性能问题 | 中 | 分页加载，缓存优化 |
| 前端状态管理复杂 | 中 | 使用Pinia模块化 |
| 继承关系循环依赖 | 高 | 后端严格校验 |
| 并发编辑冲突 | 中 | 乐观锁+冲突提示 |

---

## 五、验收标准

- [ ] 数据库迁移成功执行
- [ ] 三级BOM管理页面功能完整
- [ ] BOM关系可视化正常展示
- [ ] BOM对比工具准确
- [ ] API接口测试100%通过
- [ ] 性能指标达标
- [ ] 代码审查通过
- [ ] 文档齐全（API文档/用户手册）

---

## 六、时间线

```
Day 1: 数据库迁移 + 路由配置 + API封装
Day 2: 主页面 + BOM树组件
Day 3: BOM编辑器 + 关系可视化
Day 4: BOM对比工具 + 集成测试
Day 5: 性能优化 + 文档编写
```

**总计：5个工作日**

---

## 七、后续优化方向

1. BOM版本管理（多版本并行）
2. BOM导入导出（Excel/CSV）
3. BOM审批流程（集成工作流）
4. BOM成本分析（自动计算）
5. 3D模型关联（爆炸图展示）
6. AI辅助优化（智能推荐）

---

**文档版本**：v1.0  
**创建日期**：2026-07-06  
**状态**：待执行 ✅
