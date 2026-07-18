# 03 - 富文本编辑器（Rich Text）

> 研究对象：TipTap、ProseMirror、Quill、Slate
> 目标：提炼"Schema 驱动文档模型 + Plugin 系统 + 命令 + Mark/Node"四大设计。

---

## 1. ProseMirror（底层引擎）

ProseMirror 是 TipTap、Remirror、Novel 等的底层引擎，定义了现代富文本的范式。

### 1.1 文档模型（Document = Node 树）

```typescript
// ProseMirror 文档是不可变（immutable）的 Node 树
interface Node {
  type: NodeType        // 'doc' | 'paragraph' | 'heading' | 'text' | ...
  attrs: Record<string, any>
  content: Node[]       // 子节点
  marks: Mark[]         // 标记（bold/italic/link，作用于 text）
}

interface Mark {
  type: MarkType        // 'bold' | 'italic' | 'link'
  attrs: Record<string, any>
}
```

**关键设计**：
- **不可变**：每次修改产生新 Node，便于撤销/重做、协作
- **Mark vs Node**：Mark 是"附着"在 text 上的样式（不占层级），Node 是结构
- **Schema 约束**：文档结构由 Schema 严格定义，非法结构无法存在

### 1.2 Schema（文档结构定义）

```javascript
const schema = new Schema({
  nodes: {
    doc:       { content: 'block+' },
    paragraph: { group: 'block', content: 'text*', toDOM: () => ['p', 0] },
    heading:   { group: 'block', content: 'text*',
                 attrs: { level: { default: 1 } },
                 toDOM: (n) => ['h' + n.attrs.level, 0] },
    text:      { group: 'inline' },
  },
  marks: {
    bold:   { toDOM: () => ['strong', 0] },
    italic: { toDOM: () => ['em', 0] },
    link:   { attrs: { href: {} }, toDOM: (n) => ['a', { href: n.attrs.href }, 0] },
  },
})
```

**模式**：
- `content: 'block+'` 声明子节点规则（类似正则）
- `group: 'block'` 节点分组，便于复用规则
- `toDOM` / `parseDOM` 双向序列化（Node ↔ DOM）

### 1.3 Transaction（事务）

```javascript
const tr = state.tr
tr.insertText('Hello', pos)
tr.setNodeMarkup(pos, schema.nodes.heading, { level: 2 })
dispatch(tr)
```
**关键**：
- **Transaction 不可变**：基于旧 state 产生新 state
- **批量修改**：一个 tr 可包含多个 step
- **可撤销**：tr 自动入 history stack

### 1.4 Plugin 系统

```javascript
const plugin = new Plugin({
  state: {
    init() { return {} },
    apply(tr, value) { return value },
  },
  props: {
    decorations(state) { /* 装饰节点（高亮等） */ },
    handleKeyDown(view, event) { /* 自定义快捷键 */ },
  },
})
```

---

## 2. TipTap（基于 ProseMirror 的现代封装）

TipTap 把 ProseMirror 包装为框架友好的 API（Vue/React/Svelte）。

### 2.1 扩展（Extension）模型

```typescript
import { Extension, Node, Mark } from '@tiptap/core'

// 自定义节点
const TaskItem = Node.create({
  name: 'taskItem',
  group: 'block',
  content: 'block+',
  addAttributes() {
    return { checked: { default: false } }
  },
  parseHTML() { return [{ tag: 'li[data-type="taskItem"]' }] },
  renderHTML({ HTMLAttributes }) {
    return ['li', mergeAttributes(HTMLAttributes, { 'data-type': 'taskItem' }), 0]
  },
  addCommands() {
    return {
      toggleTask: () => ({ commands }) => commands.toggleWrap(this.name),
    }
  },
  addKeyboardShortcuts() {
    return { 'Mod-Enter': () => this.editor.commands.toggleTask() }
  },
})

// 自定义 Mark
const Highlight = Mark.create({ name: 'highlight', /* ... */ })

// 全局扩展
const CustomKeymap = Extension.create({
  name: 'customKeymap',
  addKeyboardShortcuts() {
    return { 'Mod-b': () => this.editor.commands.toggleBold() }
  },
})
```

**关键设计**：
- **Node / Mark / Extension 三类扩展**：结构、样式、行为分离
- **`addAttributes` / `parseHTML` / `renderHTML`**：序列化三件套
- **`addCommands`**：声明命令（可被 toolbar/快捷键调用）
- **`addKeyboardShortcuts`**：快捷键绑定
- **`addInputRules` / `addPasteRules`**：输入规则（如 `# ` 自动转标题）

### 2.2 编辑器实例（Vue 示例）

```vue
<script setup>
import { useEditor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Table from '@tiptap/extension-table'

const editor = useEditor({
  extensions: [StarterKit, Table.configure({ resizable: true })],
  content: '<p>Hello</p>',
})
</script>
<template>
  <EditorContent :editor="editor" />
</template>
```

### 2.3 协作（Yjs）

TipTap + Yjs 实现 CRDT 协作：
```javascript
import { Collaboration } from '@tiptap/extension-collaboration'
const ydoc = new Y.Doc()
new WebrtcProvider('room-name', ydoc)
editor = useEditor({
  extensions: [StarterKit, Collaboration.configure({ document: ydoc })],
})
```

---

## 3. Quill（轻量富文本）

Quill 用 **Delta** 格式描述文档：

```javascript
const delta = {
  ops: [
    { insert: 'Hello ' },
    { insert: 'World', attributes: { bold: true } },
    { insert: '\n', attributes: { header: 1 } },
  ]
}
```

**模式**：
- **线性 Ops 数组**（非树形），简化模型
- **attributes 即 Mark**
- **insert / retain / delete** 三种操作 → 易于 diff/协作

---

## 4. Slate（React 富文本）

Slate 模型与 ProseMirror 类似但更松散：
```typescript
interface Element { type: string; children: Node[]; [key: string]: any }
interface Text { text: string; [key: string]: any }  // mark 直接挂在 text 上
```
**特点**：**无内置 Schema**，完全由开发者定义，灵活但需要更多约束。

---

## 5. 四大富文本模式提炼

| 维度 | ProseMirror | TipTap | Quill | Slate |
|------|-------------|--------|-------|-------|
| 文档模型 | Node 树（不可变） | ProseMirror | Delta（线性） | Node 树（松散） |
| Schema | 严格 | 严格 | Parchment | 无（开发者定义） |
| Mark | 独立对象 | 独立对象 | attributes | text 属性 |
| 命令 | Transaction | Commands | API | Transforms |
| 扩展 | Plugin | Extension | Module | Plugin |
| 协作 | Yjs | Yjs | OT | Yjs/Automerge |
| 序列化 | toDOM/parseDOM | toDOM/parseDOM | Delta | 自定义 |

## 6. 对原型的启示

1. **文档 = Node 树**：与 Block 模型统一（文档编辑器复用核心抽象）
2. **Schema 严格约束**：避免非法结构，简化渲染逻辑
3. **Mark 与 Node 分离**：样式（bold/italic）不占层级
4. **Command 模式**：所有修改走命令栈，天然支持撤销/重做
5. **Extension 插件化**：节点/Mark/快捷键/输入规则都可扩展
6. **双向序列化**：`toDOM` / `parseDOM` / `toJSON` / `fromJSON`
7. **协作就绪**：不可变模型 + Transaction 天然支持 CRDT
8. **输入规则**：`# ` → 标题、`- ` → 列表、`> ` → 引用，提升体验
