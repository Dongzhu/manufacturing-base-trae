# 06 - 画布与白板编辑器

> 研究对象：Excalidraw、Fabric.js、Konva、tldraw
> 目标：提炼"Element 模型 + 变换 + 绑定 + 序列化 + 协作"五大能力。

---

## 1. Excalidraw（手绘风格白板）

### 1.1 Element 模型

```typescript
interface ExcalidrawElement {
  id: string
  type: 'rectangle' | 'ellipse' | 'diamond' | 'line' | 'arrow' | 'text' | 'freedraw' | 'image'
  x: number; y: number
  width: number; height: number
  angle: number
  strokeColor: string
  backgroundColor: string
  fillStyle: 'hachure' | 'cross-hatch' | 'solid'
  strokeWidth: number
  strokeStyle: 'solid' | 'dashed' | 'dotted'
  roughness: number          // 手绘粗糙度
  opacity: number
  groupIds: string[]         // 多组归属
  boundElements: { id: string; type: 'arrow' | 'text' }[]
  containerId: string | null // 被哪个容器绑定
  points?: Point[]           // 线段/手绘点集
  text?: string              // 文本内容
  fontSize?: number
  seed: number               // 手绘随机种子（保证刷新一致）
}

interface AppState {
  selectedElementIds: Record<string, boolean>
  editingGroupId: string | null
  viewBackgroundColor: string
  scrollX: number; scrollY: number
  zoom: { value: number }
  currentItemStrokeColor: string
  // ...
}
```

**关键设计**：
- **扁平 elements 数组**（非树形），通过 `boundElements`/`containerId` 引用绑定
- **seed 手绘种子**：roughjs 渲染时用，保证同一 element 多次渲染一致
- **groupIds 多组**：元素可属于多个组（嵌套组）
- **boundElements 双向绑定**：箭头绑定到形状，形状记录被哪些箭头绑定

### 1.2 绑定（Binding）

```typescript
// 箭头绑定到矩形
arrow.startBinding = { elementId: 'rect1', focus: 0, gap: 1 }
arrow.endBinding = { elementId: 'rect2', focus: 0, gap: 1 }
// 矩形记录被绑定
rect.boundElements = [{ id: 'arrow1', type: 'arrow' }]
```
**模式**：**双向引用 + focus/gap 计算连接点**，移动矩形时箭头自动跟随。

### 1.3 协作（CRDT）

Excalidraw 用 **Yjs + Y.Map of Y.Map** 实现协作：
```javascript
const ydoc = new Y.Doc()
const yElements = ydoc.getMap('elements')
// 每个 element 是一个 Y.Map，支持细粒度同步
```

---

## 2. Fabric.js（Canvas 操作库）

### 2.1 Object 模型

```typescript
interface FabricObject {
  id?: string
  type: 'rect' | 'circle' | 'triangle' | 'line' | 'text' | 'image' | 'group' | 'path'
  left: number; top: number
  width: number; height: number
  scaleX: number; scaleY: number
  angle: number
  flipX: boolean; flipY: boolean
  originX: 'left' | 'center' | 'right'
  originY: 'top' | 'center' | 'bottom'
  opacity: number
  fill: string
  stroke: string
  strokeWidth: number
  selectable: boolean
  evented: boolean
  hasControls: boolean
  hasBorders: boolean
  // ...
}
```

**关键设计**：
- **变换矩阵**：left/top + scaleX/scaleY + angle + flipX/flipY
- **origin 锚点**：变换基于哪个点（左上/中心/右下）
- **selectable/evented**：交互能力开关
- **Group**：组合多个 Object 为一个整体

### 2.2 序列化

```javascript
canvas.toJSON()  // { version, objects: [...], background }
canvas.loadFromJSON(json, callback)
```
**模式**：**toJSON / loadFromJSON** 完整可逆序列化。

### 2.3 自定义 Object

```javascript
const LabeledRect = fabric.util.createClass(fabric.Rect, {
  type: 'labeledRect',
  initialize(options) {
    this.callSuper('initialize', options)
    this.set('label', options.label || '')
  },
  toObject() {
    return fabric.util.object.extend(this.callSuper('toObject'), { label: this.label })
  },
  _render(ctx) {
    this.callSuper('_render', ctx)
    ctx.font = '20px Helvetica'
    ctx.fillText(this.label, -this.width / 2, -this.height / 2)
  },
})
```

---

## 3. Konva（Canvas 框架，类似 Fabric）

Konva 与 Fabric 类似，但**树形结构**：

```typescript
interface KonvaNode {
  id?: string
  className: 'Stage' | 'Layer' | 'Group' | 'Rect' | 'Circle' | 'Text' | 'Image' | 'Line' | 'Path'
  attrs: {
    x?: number; y?: number
    width?: number; height?: number
    rotation?: number
    scaleX?: number; scaleY?: number
    offset?: { x: number; y: number }
    fill?: string; stroke?: string; strokeWidth?: number
    // ...
  }
  children?: KonvaNode[]   // 树形！
}
```

**关键差异**：
- **Stage → Layer → Group → Shape** 树形结构
- **Layer 分层渲染**：不同层独立刷新（性能优化）
- **事件冒泡**：事件沿树冒泡，可冒泡处理

---

## 4. tldraw（现代白板框架）

tldraw 用 **Record + Store** 模型：

```typescript
interface TLShape {
  id: string
  type: string              // 'rectangle' | 'text' | 'arrow' | 'draw' | ...
  x: number; y: number
  rotation: number
  parentId: string | null   // 父形状（页面/组）
  index: string             // z-index（ fractional indexing）
  props: Record<string, any>
}

interface TLBinding {
  id: string
  type: 'arrow'
  fromId: string
  toId: string
  fromHandle: 'start' | 'end'
  toHandle: 'start' | 'end'
}

interface TLStore {
  shapes: Record<string, TLShape>
  bindings: Record<string, TLBinding>
  assets: Record<string, TLAsset>
  pages: Record<string, TLPage>
}
```

**关键设计**：
- **Record Store**：所有实体扁平存储，按类型分表
- **fractional indexing**：z-index 用分数索引（`'a0'`、`'a1'`、`'a1a'`），插入无需重排
- **Binding 独立实体**：绑定关系独立存储，非内嵌
- **Page 概念**：多页画布，每页独立

---

## 5. 四大画布模式提炼

| 能力 | Excalidraw | Fabric.js | Konva | tldraw |
|------|------------|-----------|-------|--------|
| 数据模型 | 扁平 elements | 扁平 objects | 树形 Stage/Layer | Record Store |
| 变换 | x/y/w/h/angle | left/top/scale/angle | x/y/scale/rotation | x/y/rotation |
| 绑定 | boundElements | 无 | 无 | Binding 实体 |
| 分组 | groupIds | Group | Group | parentId |
| 序列化 | JSON | toJSON | toJSON | Store snapshot |
| 协作 | Yjs | 无 | 无 | Yjs/Store |
| 自定义 | type 注册 | createClass | className | Shape 定义 |

## 6. 对原型的启示

1. **统一 Shape 模型**：`{ id, type, x, y, width, height, rotation, props, parentId, index }`
2. **扁平存储 + 引用绑定**：形状扁平存储，绑定/分组用引用（非嵌套）
3. **fractional indexing**：z-index 用分数索引，插入无需重排
4. **变换矩阵统一**：position + size + rotation + scale，所有编辑器共用
5. **绑定独立实体**：箭头绑定关系独立存储，移动源/目标自动跟随
6. **多页支持**：画布可有多页，每页独立 Store
7. **协作就绪**：扁平 Store 天然适配 Yjs CRDT
8. **自定义 Shape**：通过 Shape 定义（props schema + 渲染组件）扩展
