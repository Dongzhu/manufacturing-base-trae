# 02 - 页面构建器（Page Builders）

> 研究对象：GrapesJS、Craft.js、Webflow
> 目标：提炼"组件树 + 样式管理器 + 拖拽连接器 + 设备预览 + 代码导出"五大能力。

---

## 1. GrapesJS（开源 Web Builder 框架）

### 1.1 核心数据模型

```typescript
// GrapesJS 把页面抽象为三层
interface EditorModel {
  Components: Component[]   // 组件树（DOM 抽象）
  Styles: CssRule[]         // 样式规则（CSSOM 抽象）
  AssetManager: Asset[]     // 资源管理
}

interface Component {
  type: string              // 'text' | 'image' | 'video' | 'wrapper' | ...
  tagName: string           // 'div' | 'span' | ...
  attributes: Record<string, string>
  components: Component[]   // 子组件
  classes: string[]         // className
  style: Record<string, string>  // 内联样式
  content?: string          // 文本内容
}
```

**关键设计**：
- **组件 = DOM 节点抽象**：直接映射 HTML，但带元信息
- **样式独立管理**：CSS 规则与组件分离，可复用 class
- **三层模型**：组件树 + 样式表 + 资源

### 1.2 拖拽系统（Drag & Drop）

GrapesJS 拖拽系统核心概念：
- **Dragger**：拖拽源
- **Dropper**：放置目标
- **Positioner**：计算插入位置（before/after/inside）
- **Sorter**：排序逻辑

拖拽时实时计算：
1. 鼠标位置相对目标组件的位置（上/下/左/右/中）
2. 是否可放置（`components` 是否允许子组件、`draggable`/`droppable` 约束）
3. 显示插入指示线

### 1.3 Style Manager（样式管理器）

```javascript
editor.StyleManager.addSector('layout', {
  name: 'Layout',
  properties: [
    { property: 'display', type: 'select', options: ['block', 'flex', 'grid'] },
    { property: 'flex-direction', type: 'select', ... },
    { property: 'justify-content', type: 'select', ... },
  ]
})
editor.StyleManager.addSector('spacing', {
  name: 'Spacing',
  properties: [
    { property: 'margin-top', type: 'integer', units: ['px', '%'] },
    { property: 'padding', type: 'composite', properties: [...] },
  ]
})
```

**模式**：**样式按 Sector 分组**（Layout / Spacing / Typography / Border / Background / Shadow），每个属性声明 `property + type + options`，**属性面板自动生成**。

### 1.4 Trait Manager（特性管理器）

Trait = 组件特有属性（区别于通用样式）：
```javascript
editor.TraitManager.addType('href', {
  createInput({ trait }) { /* 自定义输入 */ },
  onUpdate({ elInput, component }) { /* 双向同步 */ },
})
```

### 1.5 设备预览与导出

- **DeviceManager**：预设设备尺寸（Desktop 1920、Tablet 768、Mobile 375）
- **代码导出**：`editor.getHtml()` + `editor.getCss()` → 完整 HTML+CSS

---

## 2. Craft.js（React 页面构建器）

### 2.1 核心抽象：Node

```typescript
interface Node {
  id: string
  data: {
    type: string              // React 组件类型
    props: Record<string, any>
    custom: Record<string, any>
    isCanvas: boolean         // 是否容器
    displayName: string
    nodes: Record<string, string>  // 命名槽位 → 子节点 ID
    linkedNodes: Record<string, string>
  }
  related: Record<string, any>
  events: { selected, hovered, dragged }
  rules: {
    canDrag, canDrop, canMoveIn, canMoveOut
  }
}
```

**关键设计**：
- **isCanvas**：标记容器节点（可接收子节点）
- **命名槽位 nodes**：类似 Vue `<slot name="...">`
- **rules**：声明式约束（可拖/可放/可移入/可移出）
- **events**：节点状态（选中/悬停/拖拽）

### 2.2 Connector 拖拽连接

Craft.js 用 React Hook 把 DOM 与编辑器连接：
```jsx
const { connectors: { drag, create, connect } } = useEditor()
return <div ref={dom => connect(drag(create('Text', { text: 'Hi' })), dom)}>拖入</div>
```

### 2.3 User Component 声明

```jsx
const Button = ({ text, color }) => <button style={{ color }}>{text}</button>
Button.craft = {
  props: { text: 'Click', color: '#000' },
  related: {
    toolbar: ButtonToolbar,    // 自定义工具栏
    sidebar: ButtonSettings,   // 自定义属性面板
  },
  rules: {
    canDrag: () => true,
    canMoveOut: (target) => target.data.type !== 'Root',
  },
  custom: { displayName: 'Button' },
}
```

**模式**：**组件静态挂载 craft 配置**，声明默认 props、规则、自定义 UI。

---

## 3. Webflow（商业产品，理念参考）

Webflow 不开源，但其设计理念影响深远：
- **Box Model 可视化**：所有元素都是 Box，padding/margin 可视化拖拽
- **Style Class 系统**：类名复用，类似 CSS 但可视化
- **Interactions 动画**：时间轴编辑交互动画
- **CMS Bindings**：动态内容绑定到 Collection
- **Responsive Breakpoints**：断点样式继承

---

## 4. 三大构建器模式提炼

| 能力 | GrapesJS | Craft.js | Webflow |
|------|----------|----------|---------|
| 数据模型 | Component 树 | Node 树 | DOM + Class |
| 拖拽 | Dragger+Positioner | Connector Hook | 原生拖拽 |
| 容器约束 | droppable | isCanvas + rules | Box 嵌套 |
| 样式管理 | StyleManager Sector | 组件 props | Class 系统 |
| 属性面板 | TraitManager | related.sidebar | Settings Panel |
| 设备预览 | DeviceManager | 自定义 | Breakpoints |
| 代码导出 | HTML+CSS | 自定义 | HTML+CSS+JS |

## 5. 对原型的启示

1. **统一 Node 模型**：`{ id, type, props, children, isContainer, rules }`
2. **容器声明式**：`isContainer` + `rules.canDrop` 控制嵌套
3. **样式分层**：通用样式（StyleManager）+ 组件特性（Traits）分开
4. **属性面板自动生成**：属性 schema → 面板，支持自定义渲染
5. **拖拽位置计算**：before/after/inside 三态，可视化指示线
6. **设备预览**：内置 Desktop/Tablet/Mobile/A4 断点
7. **代码导出**：JSON → HTML+CSS 双向
