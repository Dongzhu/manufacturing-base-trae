# 三级BOM系统关系可视化与组态实施计划

## 一、概述

本计划旨在完成三级BOM系统（项目级/批次级/产品级）的剩余关键功能，重点实现BOM关系可视化、BOM对比工具、配置模板管理以及BOM Studio的作用域切换适配，使系统能够根据项目实际需求进行BOM组态和关联。

## 二、当前状态分析

### 2.1 已完成部分
- **后端服务**：三级BOM CRUD、继承/组装/覆盖关系管理、BOM展开算法、批量操作、校验、同步规则、配置模板、优化建议、版本控制、替代件管理
- **数据库**：`bom_scope`字段、`bom_inheritances`/`bom_assemblies`/`bom_overrides`关系表
- **API路由**：完整的`/bom-scope`路由组（约40+端点）
- **前端基础**：三级BOM列表页（project-bom/batch-bom/product-bom）、BOMTree结构树、BOMEditor物料编辑器

### 2.2 待完成部分
1. **BOM关系可视化组件**（BOMRelations.vue）- 使用图形化方式展示继承/组装/覆盖关系
2. **BOM对比工具**（BOMDiff.vue）- 对比不同版本或不同层级BOM的差异
3. **BOM配置模板管理页面** - 管理可复用的BOM配置模板
4. **BOM Studio作用域切换** - 在现有BOM Studio编辑器中支持三级BOM切换
5. **前端依赖** - 安装ECharts用于关系图可视化

## 三、实施方案

### 阶段1：环境准备与依赖安装
**目标**：安装ECharts可视化库

**文件**：`frontend-vue/package.json`

**操作**：
```bash
cd d:\dev\manufacturing-base-trae\frontend-vue
npm install echarts vue-echarts
```

### 阶段2：BOM关系可视化组件（BOMRelations.vue）
**目标**：图形化展示BOM之间的继承、组装、覆盖关系

**新建文件**：`frontend-vue/src/views/bom/components/BOMRelations.vue`

**功能设计**：
- 使用ECharts力导向图展示BOM关系网络
- 节点类型：项目级BOM（绿色）、批次级BOM（蓝色）、产品级BOM（橙色）
- 边类型：继承关系（实线箭头）、组装关系（虚线箭头）、覆盖关系（红色虚线）
- 支持节点点击查看详情、拖拽布局、缩放
- 提供关系类型筛选（仅继承/仅组装/仅覆盖/全部）
- 右侧面板显示选中BOM的详细信息和关联列表

**数据来源**：
- `GET /bom-scope/relations/:bomId` - 获取BOM的所有关系
- `GET /bom-scope/inherit/children/:parentBomId` - 获取子BOM
- `GET /bom-scope/inherit/parent/:childBomId` - 获取父BOM
- `GET /bom-scope/assemble/components/:assemblyBomId` - 获取组件BOM

**集成位置**：在`index.vue`的三级Tab下方新增"关系视图"Tab

### 阶段3：BOM对比工具（BOMDiff.vue）
**目标**：对比两个BOM（同版本不同时间/不同层级）的差异

**新建文件**：`frontend-vue/src/views/bom/components/BOMDiff.vue`

**功能设计**：
- 左右双栏选择两个BOM（支持跨层级选择）
- 调用`POST /bom-scope/versions/diff`获取差异数据
- 差异展示模式：
  - **并排对比**：左右表格显示物料列表，差异行高亮
  - **树形对比**：树形结构展示，新增/删除/修改节点用不同颜色标记
- 差异统计：新增物料数、删除物料数、修改物料数、未变更物料数
- 差异类型：数量变更、物料替换、价格变更、新增、删除

**数据来源**：
- `POST /bom-scope/versions/diff` - 对比两个BOM版本
- `GET /bom-scope/expand/:bomId` - 展开BOM获取完整物料列表

**集成位置**：在BOM详情页添加"对比"按钮，弹出Diff对话框

### 阶段4：BOM配置模板管理
**目标**：管理可复用的BOM配置模板，支持快速创建标准化BOM

**新建文件**：`frontend-vue/src/views/bom/components/BOMConfigTemplates.vue`

**功能设计**：
- 模板列表（表格展示：名称、类型、适用范围、创建时间、操作）
- 模板创建/编辑表单：
  - 模板名称、描述
  - 适用BOM类型（项目/批次/产品）
  - 标准物料清单（可添加/删除物料行）
  - 默认层级结构
  - 覆盖规则模板
- 模板预览：`POST /bom-scope/config-templates/preview`
- 模板应用：选择目标BOM，将模板应用到该BOM

**数据来源**：
- `GET /bom-scope/config-templates` - 列表
- `POST /bom-scope/config-templates` - 创建
- `GET /bom-scope/config-templates/:id` - 详情
- `POST /bom-scope/config-templates/:id/apply` - 应用

**集成位置**：在`index.vue`新增"配置模板"Tab

### 阶段5：BOM Studio作用域切换适配
**目标**：在现有BOM Studio编辑器中支持三级BOM切换

**修改文件**：
- `frontend-vue/src/views/bom-studio/index.vue`（或类似路径）
- 相关BOM Studio组件

**功能设计**：
- 顶部添加作用域切换器（项目级/批次级/产品级）
- 根据作用域动态加载对应的BOM列表
- 编辑画布根据`bom_scope`显示不同标识
- 支持跨作用域的BOM继承/组装关系创建

**注意**：需要先确认BOM Studio的具体文件路径和当前架构

### 阶段6：集成与路由注册
**目标**：将新组件集成到主页面和路由

**修改文件**：
- `frontend-vue/src/views/bom/index.vue` - 添加"关系视图"和"配置模板"Tab
- `frontend-vue/src/router/routes.ts`（或类似）- 如需独立页面路由

### 阶段7：验证与测试
**目标**：确保所有功能正常工作

**验证步骤**：
1. 启动后端服务（`go run cmd/main.go`或类似）
2. 启动前端服务（`npm run dev`）
3. 测试场景：
   - 创建项目级BOM → 创建批次级BOM继承自项目BOM → 创建产品级BOM继承自批次BOM
   - 查看关系视图，验证继承关系正确展示
   - 使用BOM对比工具对比不同层级BOM
   - 创建配置模板并应用到新BOM
   - 在BOM Studio中切换作用域

## 四、文件清单

### 新建文件
1. `frontend-vue/src/views/bom/components/BOMRelations.vue` - BOM关系可视化
2. `frontend-vue/src/views/bom/components/BOMDiff.vue` - BOM对比工具
3. `frontend-vue/src/views/bom/components/BOMConfigTemplates.vue` - 配置模板管理

### 修改文件
1. `frontend-vue/package.json` - 添加echarts/vue-echarts依赖
2. `frontend-vue/src/views/bom/index.vue` - 集成新组件（关系视图Tab、配置模板Tab）
3. `frontend-vue/src/api/bom-scope.ts` - 补充缺失的API方法（如`listMaterials`、`listProjects`、`listBatches`、`listProducts`等）

## 五、关键决策

1. **可视化库选择**：ECharts（力导向图适合展示关系网络，且生态成熟）
2. **组件集成方式**：作为Tab页集成在现有BOM管理中心，而非独立页面（减少导航复杂度）
3. **BOM Studio适配**：先确认现有架构，采用最小侵入方式添加作用域切换
4. **API补充**：`bom-scope.ts`中缺失的`listMaterials`/`listProjects`等方法需补充，或复用现有API

## 六、风险与缓解

| 风险 | 缓解措施 |
|------|----------|
| ECharts包体积大 | 按需引入所需图表类型（仅force图） |
| BOM Studio架构不明确 | 先探索确认文件路径和组件结构 |
| 后端API返回数据格式不明确 | 先调用API验证响应结构，再开发前端 |
| 关系图节点过多时性能问题 | 限制初始加载数量，支持分页/筛选 |

## 七、时间估算

| 阶段 | 预估时间 |
|------|----------|
| 阶段1：依赖安装 | 5分钟 |
| 阶段2：BOMRelations.vue | 40分钟 |
| 阶段3：BOMDiff.vue | 30分钟 |
| 阶段4：BOMConfigTemplates.vue | 30分钟 |
| 阶段5：BOM Studio适配 | 20分钟 |
| 阶段6：集成与路由 | 15分钟 |
| 阶段7：验证测试 | 20分钟 |
| **总计** | **约2.5小时** |

## 八、验收标准

1. ✅ 关系视图能以图形化方式展示三级BOM之间的继承/组装/覆盖关系
2. ✅ BOM对比工具能清晰展示两个BOM的物料差异（新增/删除/修改）
3. ✅ 配置模板能创建、保存、应用到新BOM
4. ✅ BOM Studio能切换作用域并加载对应BOM
5. ✅ 所有功能在浏览器中正常运行，无明显报错
