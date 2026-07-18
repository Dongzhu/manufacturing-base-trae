# 04 - 流程图与拓扑编辑器

> 研究对象：Vue Flow、React Flow、bpmn.js、drawio、JointJS
> 目标：提炼"节点 + 边 + Handle + 自动布局 + MiniMap"五大能力。

---

## 1. React Flow / Vue Flow（节点图编辑器）

Vue Flow 是 React Flow 的 Vue 移植，API 几乎一致。

### 1.1 核心数据模型

```typescript
interface Node {
  id: string
  type: string              // 'input' | 'output' | 'default' | 自定义
  position: { x: number; y: number }
  data: Record<string, any>
  style?: CSSProperties
  class?: string
  targetPosition?: Position // Handle 位置
  sourcePosition?: Position
  hidden?: boolean
  selected?: boolean
  draggable?: boolean
  connectable?: boolean
  width?: number
  height?: number
}

interface Edge {
  id: string
  source: string            // 源节点 ID
  target: string            // 目标节点 ID
  sourceHandle?: string     // 源 Handle ID（多端口）
  targetHandle?: string
  type?: string             // 'default' | 'smoothstep' | 'bezier' | 'straight'
  animated?: boolean
  label?: string
  data?: Record<string, any>
  style?: CSSProperties
}

interface Graph {
  nodes: Node[]
  edges: Edge[]
}
```

**关键设计**：
- **节点 = 位置 + 数据**：位置独立于数据，便于布局算法
- **边 = 引用**：边只存 ID 引用，不存坐标（路径自动计算）
- **Handle = 端口**：节点可有多端口（sourceHandle/targetHandle）

### 1.2 自定义节点

```vue
<script setup>
import { Handle, Position } from '@vue-flow/core'
const props = defineProps(['data'])
</script>
<template>
  <div class="custom-node">
    <Handle type="target" :position="Position.Left" />
    <div>{{ data.label }}</div>
    <Handle type="source" :position="Position.Right" id="a" />
    <Handle type="source" :position="Position.Right" id="b" />
  </div>
</template>
```

### 1.3 交互能力

- **拖拽节点**：自动更新 position
- **连线**：从 Handle 拖出 → 落到目标 Handle → 创建 Edge
- **缩放/平移**：`<Controls />` + 鼠标滚轮
- **MiniMap**：`<MiniMap />` 缩略图导航
- **Background**：`<Background />` 网格/点阵背景
- **自动布局**：集成 dagre/elkjs，计算节点位置

### 1.4 自动布局（dagre）

```javascript
import dagre from 'dagre'
function layout(nodes, edges, direction = 'LR') {
  const g = new dagre.graphlib.Graph()
  g.setGraph({ rankdir: direction, nodesep: 50, ranksep: 80 })
  g.setDefaultEdgeLabel(() => ({}))
  nodes.forEach(n => g.setNode(n.id, { width: n.width, height: n.height }))
  edges.forEach(e => g.setEdge(e.source, e.target))
  dagre.layout(g)
  return nodes.map(n => {
    const { x, y } = g.node(n.id)
    return { ...n, position: { x, y } }
  })
}
```

---

## 2. bpmn.js（BPMN 2.0 建模器）

bpmn.js 是 Camunda 出品的 BPMN 建模库，扩展自 diagram-js。

### 2.1 BPMN 元素

```typescript
// BPMN 2.0 元素分类
type BpmnElement =
  | FlowElement              // 流元素
  | FlowNode                 // 流节点
  | Event                    // 事件（Start/End/Intermediate）
  | Activity                 // 活动（Task/SubProcess）
  | Gateway                  // 网关（Exclusive/Parallel/Inclusive）
  | SequenceFlow             // 顺序流
  | MessageFlow              // 消息流
  | Artifact                 // 附属（Annotation/Group）
```

### 2.2 Palette 与 Context Pad

- **Palette**：左侧元素库，拖拽创建
- **Context Pad**：选中元素时浮出的操作菜单（删除/连线/改类型）
- **Properties Panel**：右侧属性面板

### 2.3 建模规则（Modeling Rules）

```javascript
function CustomRules(eventBus, elementFactory) {
  RuleProvider.call(this, eventBus)
  this.addRule('connection.create', (context) => {
    const { source, target } = context
    if (source.type === 'bpmn:StartEvent' && target.type === 'bpmn:EndEvent') return true
    return false
  })
}
```

**模式**：**规则即函数**，声明每种操作的合法性。

### 2.4 命令栈（Command Stack）

bpmn.js 内置命令栈，所有建模操作走命令：
```javascript
modeling.createShape(shape, position, parent)
modeling.connect(source, target)
commandStack.undo()
commandStack.redo()
```

---

## 3. drawio（开源图表编辑器）

drawio（diagrams.net）核心设计：
- **mxGraph** 底层图库（已停止维护，但设计成熟）
- **Shape = XML 描述**：`<mxCell vertex="1" style="rounded=1;">`
- **Stencil 库**：形状库（XML 定义）
- **Plugin 系统**：JavaScript 插件

### 3.1 mxCell 模型

```xml
<mxGraphModel>
  <root>
    <mxCell id="0"/>
    <mxCell id="1" parent="0"/>
    <mxCell id="2" value="Task" style="rounded=1;whiteSpace=wrap;" vertex="1" parent="1">
      <mxGeometry x="40" y="40" width="120" height="60" as="geometry"/>
    </mxCell>
    <mxCell id="3" edge="1" parent="1" source="2" target="4">
      <mxGeometry relative="1" as="geometry"/>
    </mxCell>
  </root>
</mxGraphModel>
```

**模式**：**XML 扁平存储**，所有 cell 在 root 下，通过 parent/source/target 引用。

---

## 4. 四大流程图模式提炼

| 能力 | Vue/React Flow | bpmn.js | drawio |
|------|----------------|---------|--------|
| 数据模型 | Node+Edge | Element+Diagram | mxCell |
| 端口 | Handle | Connection | Port |
| 布局 | dagre/elkjs | 自动 | 自动 |
| 规则 | 自定义 | RuleProvider | 自定义 |
| 命令栈 | useVueFlow().undo | CommandStack | Editor |
| Palette | 自定义 | Palette | Stencil |
| Context Pad | 自定义 | ContextPad | 自定义 |
| MiniMap | 内置 | 内置 | 内置 |

## 5. 对原型的启示

1. **统一 Graph 模型**：`{ nodes: Node[], edges: Edge[] }`，节点存位置，边存引用
2. **Handle 端口化**：节点支持多端口，端口可声明类型约束
3. **规则声明式**：`canConnect(source, target)` 函数，支持类型校验
4. **自动布局**：集成 dagre（有向）/elkjs（复杂），一键美化
5. **命令栈复用**：流程图操作走统一命令栈，与文档编辑器共享撤销/重做
6. **Palette + ContextPad**：左侧元素库 + 选中浮出菜单，标准化交互
7. **MiniMap + Controls**：缩略图 + 缩放/平移/居中控制
8. **自定义节点**：节点用 Vue 组件渲染，任意复杂
