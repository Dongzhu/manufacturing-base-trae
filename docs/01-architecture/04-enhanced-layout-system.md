# 增强版报告布局系统设计文档

## 1. 概述

### 1.1 设计目标

本设计旨在为质量检验报告系统提供一套**企业级的可视化布局引擎**，支持：

- **30+ 种预定义布局模板**（上中下、左中右、按比例拆分、网格、标签页、自由布局等）
- **6 种尺寸策略**（固定值、百分比、按比例、自适应、minmax、响应式断点）
- **增强拖放交互**（拖拽手柄、吸附对齐、实时预览、放置指示器）
- **混合定位模式**（相对定位、绝对定位、固定定位、粘性定位）
- **响应式适配**（移动端、平板、桌面、宽屏）
- **布局持久化**（本地草稿、用户配置、模板导入导出）

### 1.2 技术选型

| 技术领域 | 选型 | 理由 |
|---------|------|------|
| 布局引擎 | CSS Grid + Flexbox | Grid 负责宏观二维布局，Flexbox 负责微观一维对齐 |
| 拖放系统 | 原生 HTML5 Drag & Drop + 自定义传感器 | 避免外部依赖，完全可控 |
| 状态管理 | Vue 3 Composition API + reactive refs | 与现有项目技术栈一致 |
| 渲染引擎 | 安全 HTML 生成器 | 防止 XSS，支持打印和导出 |
| 序列化 | JSON Schema | 跨平台兼容，版本控制 |

### 1.3 架构概览

```
┌─────────────────────────────────────────────────────────────────┐
│                    增强版布局引擎 (Layout Engine v2)               │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌────────┐ │
│  │ Layout      │  │ Drag & Drop │  │ Template    │  │ Render │ │
│  │ Presets     │  │ System      │  │ System      │  │ Engine │ │
│  │ (30+模板)   │  │ (原生API)   │  │ (JSON驱动)  │  │ (HTML) │ │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  └───┬────┘ │
│         └─────────────────┴─────────────────┘             │      │
│                           ▼                               │      │
│              ┌─────────────────────────┐                  │      │
│              │   Layout Config (JSON)  │◄─────────────────┘      │
│              │  - areas: 布局区域定义   │                         │
│              │  - components: 组件树    │                         │
│              │  - responsive: 响应式配置 │                         │
│              └─────────────────────────┘                         │
└─────────────────────────────────────────────────────────────────┘
```

---

## 2. 核心模块

### 2.1 类型系统 (`types.ts`)

定义了完整的类型体系：

- **LayoutDirection**: `row` | `column` | `grid` | `absolute` | `tabs`
- **SizeStrategy**: `fixed` | `percentage` | `fraction` | `auto` | `minmax`
- **LayoutTemplateType**: 30+ 种模板类型枚举
- **LayoutConfigV2**: 布局配置主结构（版本 2.0）
- **DragState**: 拖拽状态管理
- **SnapConfig**: 吸附对齐配置
- **LayoutAnalysis**: 布局分析结果

### 2.2 模板系统 (`templates.ts`)

#### 2.2.1 模板分类

| 分类 | 模板数量 | 说明 |
|------|---------|------|
| 基础布局 | 7 | 上中下、左中右、上-左右、圣杯布局 |
| 比例拆分 | 7 | 1:2、1:3、2:3、黄金比例、2/3/4等分 |
| 网格布局 | 4 | 2x2、3x2、4x2、卡片网格 |
| 标签页 | 2 | 水平标签页、垂直标签页 |
| 自由布局 | 1 | 绝对定位自由布局 |
| 报告模板 | 3 | 标准报告、紧凑报告、详细报告 |
| 仪表盘 | 1 | 多卡片仪表盘 |

#### 2.2.2 模板数据结构

```typescript
interface LayoutTemplate {
  type: LayoutTemplateType
  name: string
  description: string
  icon: string
  category: 'basic' | 'split' | 'grid' | 'tabs' | 'free' | 'report' | 'dashboard'
  direction: LayoutDirection
  areas: LayoutArea[]
  gridTemplateColumns?: string
  gridTemplateRows?: string
  gridTemplateAreas?: string
  gap?: string
  padding?: string
  background?: string
}
```

#### 2.2.3 样式预设

提供 8 种容器样式预设：
- 默认、卡片、强调、警示、合格、不合格、极简、高亮

### 2.3 布局引擎 (`engine.ts`)

#### 2.3.1 核心功能

| 功能 | 说明 |
|------|------|
| `applyTemplate()` | 应用预定义模板 |
| `generateContainerStyle()` | 生成容器 CSS |
| `generateAreaStyle()` | 生成区域 CSS |
| `generateResponsiveCSS()` | 生成响应式 CSS |
| `undo()` / `redo()` | 撤销/重做 |
| `analyze()` | 布局分析 |
| `exportLayout()` | 导出布局 |
| `importLayout()` | 导入布局 |

#### 2.3.2 尺寸策略实现

```typescript
// 固定值
{ strategy: 'fixed', value: '300px' }     → width: 300px

// 百分比
{ strategy: 'percentage', value: '50%' }  → width: 50%

// 按比例 (CSS Grid fr)
{ strategy: 'fraction', value: '2' }      → flex: 2 或 grid: 2fr

// 自适应
{ strategy: 'auto' }                       → width: auto

// Minmax
{ strategy: 'minmax', min: '200px', max: '1fr' } → minmax(200px, 1fr)
```

#### 2.3.3 响应式断点

```typescript
const DEFAULT_BREAKPOINTS = [
  { name: 'mobile',  maxWidth: 576,  columns: 1, gap: '8px'  },
  { name: 'tablet',  minWidth: 577,  maxWidth: 1024, columns: 2, gap: '12px' },
  { name: 'desktop', minWidth: 1025, columns: 4, gap: '16px' },
]
```

### 2.4 拖放系统 (`dragDrop.ts`)

#### 2.4.1 支持的拖拽类型

| 类型 | 说明 |
|------|------|
| `palette` | 从组件面板拖拽到画布 |
| `reorder` | 画布内组件重排序 |
| `resize` | 调整组件尺寸 |
| `move` | 绝对定位自由移动 |

#### 2.4.2 吸附对齐

- **网格吸附**: 按 8px 网格对齐
- **元素吸附**: 吸附到元素边缘和中心线
- **辅助线显示**: 拖拽时显示蓝色对齐辅助线
- **阈值控制**: 8px 吸附阈值

#### 2.4.3 放置指示器

- `before`: 在目标之前插入（顶部蓝色横线）
- `after`: 在目标之后插入（底部蓝色横线）
- `inside`: 放入目标内部（蓝色虚线边框）

### 2.5 渲染引擎 (`renderer.ts`)

#### 2.5.1 安全渲染

- HTML 转义防止 XSS
- URL 白名单验证
- CSS 样式过滤（移除 `javascript:`、`expression()` 等）
- 最大嵌套深度限制（10 层）

#### 2.5.2 支持的组件类型

| 类型 | 说明 |
|------|------|
| 容器类 | section, card, flex-row, flex-col, grid, tabs, absolute, columns |
| 内容类 | heading, text, table, image, richtext |
| 业务类 | measurement-grid, meta-info, signature, barcode, qrcode, chart |
| 逻辑类 | condition, repeat |
| 辅助类 | hr, spacer, header, footer |

### 2.6 组合式函数 (`composables.ts`)

#### 2.6.1 useLayoutEngine

```typescript
const {
  config,           // 当前布局配置
  isDirty,          // 是否有未保存更改
  containerStyle,   // 容器样式
  responsiveCSS,    // 响应式 CSS
  canUndo,          // 能否撤销
  canRedo,          // 能否重做
  applyTemplate,    // 应用模板
  undo, redo,       // 撤销/重做
  addArea,          // 添加区域
  removeArea,       // 删除区域
  updateArea,       // 更新区域
  exportLayout,     // 导出布局
  importLayout,     // 导入布局
} = useLayoutEngine()
```

#### 2.6.2 useDragDrop

```typescript
const {
  isDragging,       // 是否正在拖拽
  dragType,         // 拖拽类型
  dragSource,       // 拖拽源
  dragTarget,       // 放置目标
  dropPosition,     // 放置位置
  ghostPosition,    // 幽灵元素位置
  startPaletteDrag, // 开始面板拖拽
  startReorderDrag, // 开始重排序拖拽
  registerDropZone, // 注册放置区域
} = useDragDrop()
```

#### 2.6.3 useLayoutExport

```typescript
const {
  exportJSON,       // 导出 JSON
  exportHTML,       // 导出 HTML
  importFromJSON,   // 从 JSON 导入
} = useLayoutExport()
```

---

## 3. 使用指南

### 3.1 快速开始

```typescript
import { useLayoutEngine, useDragDrop } from '@/utils/visualEditor/layout'

// 创建布局引擎
const { config, applyTemplate, exportLayout } = useLayoutEngine()

// 应用模板
applyTemplate('header-main-footer')

// 导出布局
const exported = exportLayout()
```

### 3.2 自定义布局

```typescript
const { updateConfig, addArea } = useLayoutEngine()

// 添加自定义区域
addArea({
  id: 'custom-area',
  name: '自定义区域',
  width: { strategy: 'fraction', value: '1' },
  background: '#f7f8fa',
  padding: '20px',
})

// 更新配置
updateConfig({
  direction: 'grid',
  gridTemplateColumns: '1fr 2fr 1fr',
  gap: '16px',
})
```

### 3.3 响应式配置

```typescript
updateConfig({
  responsive: [
    {
      name: 'mobile',
      maxWidth: 576,
      columns: 1,
      hiddenAreas: ['sidebar'],
    },
    {
      name: 'desktop',
      minWidth: 1025,
      columns: 3,
    },
  ],
})
```

---

## 4. 文件结构

```
frontend-vue/src/utils/visualEditor/layout/
├── index.ts          # 统一导出
├── types.ts          # 类型定义
├── templates.ts      # 布局模板预设
├── engine.ts         # 布局引擎核心
├── dragDrop.ts       # 拖放系统
├── renderer.ts       # 渲染引擎
└── composables.ts    # Vue 组合式函数
```

---

## 5. 与现有系统集成

### 5.1 向后兼容

- 保留原有 `LayoutConfig` 接口
- 新增 `LayoutConfigV2` 扩展版本
- 提供配置转换函数

### 5.2 组件升级路径

1. **LayoutDesigner.vue**: 集成新的拖放系统和模板选择器
2. **LayoutRenderer.vue**: 使用新的渲染引擎
3. **ReportTemplateEditor.vue**: 添加布局模板预览

---

## 6. 性能优化

### 6.1 渲染优化

- 使用 `transform` 代替 `position` 进行拖拽位移
- 批量 DOM 更新
- 虚拟滚动（大量组件时）

### 6.2 计算优化

- 布局计算缓存
- 响应式 CSS 预生成
- 增量更新而非全量重渲染

### 6.3 内存优化

- 拖拽结束后清理临时状态
- 历史记录上限控制（默认 50 条）
- 对象复用

---

## 7. 安全考虑

### 7.1 XSS 防护

- 所有用户输入经过 HTML 转义
- URL 白名单验证
- CSS 样式过滤

### 7.2 布局安全

- 最大嵌套深度限制
- 组件类型白名单
- 属性值范围校验

---

## 8. 未来扩展

### 8.1 计划功能

- [ ] 布局动画过渡
- [ ] 协作编辑（多人同时编辑）
- [ ] AI 智能布局建议
- [ ] 更多图表类型支持
- [ ] 打印分页控制
- [ ] PDF 导出优化

### 8.2 技术债务

- [ ] 拖放系统 Touch 事件支持
- [ ] Web Worker 异步布局计算
- [ ] 布局配置 JSON Schema 验证
