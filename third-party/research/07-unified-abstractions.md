# 07 - 统一抽象与设计模式总结

> 综合 CMS / Page Builder / Rich Text / Flow / Form / Canvas 六大类项目，
> 提炼出一套**统一抽象**，作为 `visual-editor-prototype` 的核心引擎设计依据。

---

## 1. 五大核心抽象

通过对 20+ 项目的研究，所有可视化编辑器都收敛到 **5 个核心抽象**：

| 抽象 | 职责 | 来源映射 |
|------|------|----------|
| **Schema** | 描述"有哪些类型、类型有哪些属性/规则" | Gutenberg blockType、ProseMirror Schema、Formily Schema、tldraw Shape 定义 |
| **Node** | 文档/画布/流程图中的"一个东西" | Block、ProseMirror Node、Vue Flow Node、Excalidraw Element、Formily Field |
| **Selection** | 当前选中什么（节点/文本/边/单元格） | ProseMirror Selection、Gutenberg selection、Vue Flow selected |
| **Command** | 一次可撤销的修改 | ProseMirror Transaction、bpmn.js CommandStack、TipTap commands |
| **Plugin** | 扩展点（节点类型/快捷键/输入规则/装饰） | ProseMirror Plugin、TipTap Extension、Gutenberg filter、bpmn.js Module |

---

## 2. 统一数据模型

### 2.1 Node（统一节点）

```typescript
interface Node {
  id: string
  type: string                       // 'paragraph' | 'rect' | 'flowNode' | 'field' | ...
  parentId: string | null            // 父节点（树形）
  index: string                      // fractional index（z-index/排序）
  props: Record<string, any>         // 类型相关属性（由 Schema 定义）
  children: string[]                 // 子节点 ID 列表
  // 可选：位置/尺寸（画布/流程图用，文档/表单可省略）
  position?: { x: number; y: number }
  size?: { width: number; height: number }
  rotation?: number
  // 可选：边（流程图用）
  source?: string                    // 源节点 ID
  target?: string                    // 目标节点 ID
  sourceHandle?: string
  targetHandle?: string
}

interface Document {
  id: string
  type: EditorType                   // 'document' | 'canvas' | 'flow' | 'form' | 'mindmap' | 'architecture'
  nodes: Record<string, Node>        // 扁平存储，ID 引用
  rootId: string                     // 根节点 ID
  selection: Selection
  history: Command[]
  historyIndex: number
  meta: Record<string, any>          // 页面元信息（背景/缩放/滚动）
}
```

**关键决策**：
- **扁平存储 + ID 引用**（参考 tldraw）：避免深拷贝、便于协作、便于序列化
- **统一 Node**：文档/画布/流程/表单共用 Node 结构，差异由 Schema 描述
- **fractional index**（参考 tldraw）：插入无需重排
- **position/size 可选**：文档/表单不需要坐标，画布/流程图需要

### 2.2 Schema（类型定义）

```typescript
interface NodeSchema {
  type: string                       // 'paragraph' | 'rect' | ...
  group: string                      // 'block' | 'inline' | 'shape' | 'flowNode' | 'field'
  title: string                      // 显示名
  icon?: string
  category?: string                  // 组件库分类
  isContainer: boolean               // 是否容器（可接收子节点）
  allowedChildren?: string[]         // 允许的子节点类型（null=任意，[]=禁止）
  allowedParents?: string[]          // 允许的父节点类型
  props: PropSchema[]                // 属性定义
  rules?: {
    canDrag?: (node: Node, ctx: EditorContext) => boolean
    canDrop?: (source: Node, target: Node, position: DropPosition, ctx: EditorContext) => boolean
    canDelete?: (node: Node, ctx: EditorContext) => boolean
    canConnect?: (source: Node, target: Node, ctx: EditorContext) => boolean
  }
  // 渲染：编辑态与渲染态可同源
  render: 'vue'                      // 渲染方式
  component?: string                 // Vue 组件名（从组件注册表查找）
  // 序列化
  toHTML?: (node: Node, children: string[]) => string
  fromHTML?: (el: HTMLElement) => Partial<Node>
}

interface PropSchema {
  name: string                       // 'text' | 'color' | 'level' | ...
  title: string                      // 显示名
  type: 'string' | 'number' | 'boolean' | 'color' | 'select' | 'multiselect' | 'object' | 'array'
  default?: any
  options?: { label: string; value: any }[]
  group?: string                     // 属性面板分组（'布局' | '样式' | '数据' | '交互'）
  // 联动（参考 Formily x-reactions）
  reactions?: {
    dependencies?: string[]
    visible?: string                 // 表达式
    value?: string                   // 表达式
  }
  validator?: Validator
}
```

### 2.3 Selection（选区）

```typescript
type Selection =
  | { kind: 'none' }
  | { kind: 'node'; ids: string[] }                  // 选中节点
  | { kind: 'text'; nodeId: string; range: TextRange } // 文本选区
  | { kind: 'edge'; ids: string[] }                  // 选中边
  | { kind: 'cell'; nodeId: string; cells: [number, number][] } // 表格单元格
```

### 2.4 Command（命令）

```typescript
interface Command {
  id: string
  label: string                      // 撤销菜单显示文本
  execute(ctx: EditorContext): void  // 执行（修改 state）
  undo(ctx: EditorContext): void     // 撤销
  // 或基于 Patch（更通用）
  patches?: Patch[]                  // 正向 patch
  inverse?: Patch[]                  // 逆向 patch
}

interface Patch {
  op: 'add' | 'remove' | 'replace' | 'move' | 'copy'
  path: string                       // JSON Pointer '/nodes/abc/props/text'
  value?: any
}
```

**关键决策**：**Patch 模式**（参考 JSON Patch / Immer），命令栈只存 patch，自动可逆，体积小。

### 2.5 Plugin（扩展）

```typescript
interface Plugin {
  name: string
  // 注册节点类型
  nodeTypes?: NodeSchema[]
  // 注册命令
  commands?: Record<string, (ctx: EditorContext, ...args: any[]) => void>
  // 注册快捷键
  keymap?: Record<string, string>    // 'mod+b' → 'toggleBold'
  // 注册输入规则（文档编辑器）
  inputRules?: { pattern: RegExp; command: string }[]
  // 注册装饰（高亮等，不修改文档）
  decorations?: (doc: Document) => Decoration[]
  // 生命周期
  onInit?: (ctx: EditorContext) => void
  onChange?: (ctx: EditorContext, patch: Patch[]) => void
  onDestroy?: (ctx: EditorContext) => void
}
```

---

## 3. 编辑器类型映射

不同编辑器复用同一套抽象，差异仅在 Schema 与渲染：

| 编辑器 | Node type 示例 | 容器 | 位置 | 边 |
|--------|----------------|------|------|----|
| 文档 | paragraph, heading, list, table, image | 是（doc, tableCell） | 否 | 否 |
| 画布 | rect, ellipse, text, image, line | 是（group） | 是 | 是（arrow） |
| 流程图 | startEvent, task, gateway, endEvent | 是（subProcess） | 是 | 是（sequenceFlow） |
| 表单 | field, arrayField, voidField, formItem | 是（form, arrayField） | 否 | 否 |
| 思维导图 | topic, branch | 是（topic） | 是（自动布局） | 是（branch） |
| 架构图 | service, db, queue, actor, boundary | 是（boundary） | 是 | 是（dependency） |

---

## 4. 统一交互范式

### 4.1 三栏布局

```
┌─────────────────────────────────────────────────────────┐
│ Toolbar（模式切换 + 撤销重做 + 导入导出 + 预览）          │
├──────────┬──────────────────────────────┬───────────────┤
│ 左侧栏    │ 画布/文档区                   │ 右侧栏         │
│          │                              │               │
│ 组件库    │  [WYSIWYG 编辑区]             │ 属性面板       │
│ 大纲树    │                              │ 样式面板       │
│ 图层      │                              │ 联动面板       │
│          │                              │               │
├──────────┴──────────────────────────────┴───────────────┤
│ 状态栏（缩放/坐标/选中信息/快捷键提示）                    │
└─────────────────────────────────────────────────────────┘
```

### 4.2 拖拽三态

```
拖入（palette → canvas）：创建新 Node
拖动（canvas 内排序）：移动 Node（改 parentId/index）
拖线（handle → handle）：创建 Edge（流程图/画布）
```

### 4.3 通用快捷键

| 快捷键 | 行为 |
|--------|------|
| `Ctrl+Z` / `Ctrl+Y` | 撤销/重做 |
| `Ctrl+C` / `Ctrl+V` | 复制/粘贴 |
| `Ctrl+D` | 复制选中 |
| `Delete` / `Backspace` | 删除选中 |
| `Ctrl+A` | 全选 |
| `Esc` | 取消选中 |
| `方向键` | 移动选中（画布）/ 跳转（文档） |
| `Shift+方向键` | 大步移动 |
| `Ctrl+方向键` | 复制并移动 |
| `Ctrl+G` | 组合（画布） |
| `Ctrl+Shift+G` | 取消组合 |
| `Ctrl+[` / `Ctrl+]` | 层级下移/上移 |
| `Ctrl+Shift+[` / `Ctrl+Shift+]` | 置底/置顶 |
| `Ctrl+/` | 显示快捷键面板 |

---

## 5. 序列化与导出

### 5.1 JSON（主格式，可逆）

```json
{
  "version": "1.0",
  "type": "document",
  "nodes": {
    "root": { "id": "root", "type": "doc", "children": ["p1", "p2"] },
    "p1": { "id": "p1", "type": "paragraph", "parentId": "root", "props": { "text": "Hello" } }
  },
  "rootId": "root"
}
```

### 5.2 HTML（导出，参考 Gutenberg 注释方案）

```html
<!-- ve:document {"version":"1.0"} -->
<!-- ve:paragraph {"id":"p1"} -->
<p>Hello</p>
<!-- /ve:paragraph -->
<!-- /ve:document -->
```
**关键**：HTML 注释保留结构信息，**普通渲染不丢失**，可逆解析。

### 5.3 图片/PDF 导出

- 画布：`html2canvas` / `dom-to-image`
- 文档：`@react-pdf/renderer` 或服务端 Puppeteer
- 流程图：SVG 导出（Vue Flow 内置）

---

## 6. 安全设计（沿用现有 layoutRenderer.ts）

1. **动态文本 escapeHtml**：所有用户输入文本经 HTML 转义
2. **URL 白名单**：仅允许 http/https/相对/data:image
3. **CSS 净化**：移除 `expression()` / `javascript:` / `@import` / `behavior:`
4. **节点类型白名单**：未知 type 不渲染
5. **递归深度限制**：防止恶意嵌套栈溢出
6. **iframe sandbox**：预览 iframe 不加 `allow-scripts`

---

## 7. 实现路线（原型）

### Phase 1：核心引擎（必做）
- [x] `core/types.ts`：Node / Document / Schema / Command / Plugin
- [x] `core/store.ts`：扁平 Store + Patch 更新
- [x] `core/history.ts`：命令栈（Patch 模式）
- [x] `core/registry.ts`：Schema / Plugin 注册表
- [x] `core/serialize.ts`：JSON ↔ HTML 双向

### Phase 2：统一外壳（必做）
- [x] `shell/EditorShell.vue`：三栏布局
- [x] `shell/Toolbar.vue`：模式切换 + 操作
- [x] `shell/ComponentPalette.vue`：组件库（按 Schema 注册）
- [x] `shell/OutlineTree.vue`：大纲树（节点树形展示）
- [x] `shell/PropertyPanel.vue`：属性面板（按 Schema 自动生成）
- [x] `shell/StatusBar.vue`：状态栏

### Phase 3：编辑器实现（必做 4 个）
- [x] `editors/document/`：TipTap 驱动的 Word-like 编辑器
- [x] `editors/canvas/`：自由拖拽的 PPT-like 画布
- [x] `editors/flow/`：Vue Flow 驱动的 Visio-like 流程图
- [x] `editors/form/`：Schema 驱动的表单设计器

### Phase 4：扩展编辑器（选做）
- [ ] `editors/mindmap/`：思维导图
- [ ] `editors/architecture/`：架构图（C4 模型）

### Phase 5：闭环能力（必做）
- [x] 导入/导出 JSON
- [x] 导出 HTML
- [x] 预览模式
- [x] 快捷键
- [x] 右键菜单

---

## 8. 与主项目合并路径

原型跑通后，按下列步骤合并回 `frontend-vue`：
1. 把 `core/` 合入 `frontend-vue/src/utils/visualEditor/`
2. 把 `shell/` 合入 `frontend-vue/src/components/visualEditor/`
3. 把 `editors/` 按需合入对应模块
4. 现有 `LayoutDesigner.vue` / `layoutRenderer.ts` 迁移为 `editors/canvas/` 的一个 Schema 集
5. 现有 `DynamicSchemaForm.vue` 迁移为 `editors/form/` 的运行时
6. 现有 `HtmlCodeEditor.vue` 作为 `shell/CodeView.vue` 的实现
