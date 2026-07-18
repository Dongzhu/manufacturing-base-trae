/**
 * core/types.ts
 *
 * 可视化编辑器统一类型定义。
 * 综合 WordPress Gutenberg / ProseMirror / Vue Flow / Formily / tldraw / Excalidraw 设计。
 *
 * 五大核心抽象：
 * 1. Node      - 文档/画布/流程图中的"一个东西"
 * 2. Schema    - 描述节点类型的属性、规则、渲染
 * 3. Selection - 当前选中什么
 * 4. Command   - 一次可撤销的修改（Patch 模式）
 * 5. Plugin    - 扩展点（节点类型/快捷键/输入规则）
 */

// ============ 编辑器类型 ============
export type EditorType =
  | 'document' // Word-like 文档
  | 'canvas' // PPT-like 画布
  | 'flow' // Visio-like 流程图
  | 'form' // 宜搭-like 表单
  | 'mindmap' // 思维导图
  | 'architecture' // 架构图

// ============ Node（统一节点） ============
export interface NodePosition {
  x: number
  y: number
}

export interface NodeSize {
  width: number
  height: number
}

export interface VisualNode {
  /** 唯一 ID */
  id: string
  /** 节点类型（由 Schema 定义） */
  type: string
  /** 父节点 ID（根节点为 null） */
  parentId: string | null
  /** fractional index，用于排序 */
  index: string
  /** 类型相关属性 */
  props: Record<string, any>
  /** 子节点 ID 列表 */
  children: string[]
  // ---- 以下为画布/流程图专用，文档/表单可省略 ----
  /** 位置（画布/流程图） */
  position?: NodePosition
  /** 尺寸（画布） */
  size?: NodeSize
  /** 旋转角度（画布） */
  rotation?: number
  // ---- 以下为边（流程图/画布箭头）专用 ----
  /** 源节点 ID */
  source?: string
  /** 目标节点 ID */
  target?: string
  /** 源端口 */
  sourceHandle?: string
  /** 目标端口 */
  targetHandle?: string
}

// ============ Document（文档） ============
export interface EditorDocument {
  id: string
  type: EditorType
  /** 扁平节点表，ID → Node */
  nodes: Record<string, VisualNode>
  /** 根节点 ID */
  rootId: string
  /** 页面元信息 */
  meta: DocumentMeta
}

export interface DocumentMeta {
  /** 标题 */
  title: string
  /** 作者 */
  author?: string
  /** 创建时间 */
  createdAt?: string
  /** 更新时间 */
  updatedAt?: string
  /** 背景色 */
  background: string
  /** 缩放 */
  zoom: number
  /** 滚动位置 */
  scrollX: number
  scrollY: number
  /** 画布尺寸（画布/流程图） */
  canvasWidth?: number
  canvasHeight?: number
  /** 设备预设 */
  device?: 'desktop' | 'tablet' | 'mobile' | 'a4' | 'free'
}

// ============ Selection（选区） ============
export type Selection =
  | { kind: 'none' }
  | { kind: 'node'; ids: string[] }
  | { kind: 'edge'; ids: string[] }
  | { kind: 'text'; nodeId: string; range: TextRange }

export interface TextRange {
  start: number
  end: number
}

// ============ Schema（节点类型定义） ============
export type PropType =
  | 'string'
  | 'number'
  | 'boolean'
  | 'color'
  | 'select'
  | 'multiselect'
  | 'textarea'
  | 'object'
  | 'array'
  | 'code'

export interface PropSchema {
  /** 属性名 */
  name: string
  /** 显示名 */
  title: string
  /** 类型 */
  type: PropType
  /** 默认值 */
  default?: any
  /** 选项（select/multiselect 用） */
  options?: { label: string; value: any }[]
  /** 属性面板分组 */
  group?: string
  /** 联动规则 */
  reactions?: {
    dependencies?: string[]
    visible?: string
  value?: string
  }
  /** 校验 */
  validator?: (value: any, allProps: Record<string, any>) => string | null
}

export type DropPosition = 'before' | 'after' | 'inside'

export interface NodeRules {
  canDrag?: (node: VisualNode, ctx: EditorContext) => boolean
  canDrop?: (
    source: VisualNode,
    target: VisualNode,
    position: DropPosition,
    ctx: EditorContext,
  ) => boolean
  canDelete?: (node: VisualNode, ctx: EditorContext) => boolean
  canConnect?: (source: VisualNode, target: VisualNode, ctx: EditorContext) => boolean
  canEdit?: (node: VisualNode, ctx: EditorContext) => boolean
}

export interface NodeSchema {
  /** 节点类型 */
  type: string
  /** 分组：block | inline | shape | flowNode | field | edge */
  group: 'block' | 'inline' | 'shape' | 'flowNode' | 'field' | 'edge' | 'root'
  /** 显示名 */
  title: string
  /** 图标（emoji 或 SVG name） */
  icon?: string
  /** 组件库分类 */
  category?: string
  /** 是否容器 */
  isContainer: boolean
  /** 允许的子节点类型（undefined=任意，[]=禁止） */
  allowedChildren?: string[]
  /** 允许的父节点类型（undefined=任意） */
  allowedParents?: string[]
  /** 属性定义 */
  props: PropSchema[]
  /** 规则 */
  rules?: NodeRules
  /** 默认 props */
  defaultProps?: Record<string, any>
  /** 默认尺寸（画布） */
  defaultSize?: NodeSize
  /** 是否在组件库中显示 */
  hidden?: boolean
}

// ============ Command（命令，Patch 模式） ============
export type PatchOp = 'add' | 'remove' | 'replace' | 'move'

export interface Patch {
  op: PatchOp
  /** JSON Pointer 风格路径：/nodes/abc/props/text */
  path: string
  /** 旧值（用于 undo） */
  oldValue?: any
  /** 新值 */
  value?: any
}

export interface Command {
  id: string
  label: string
  patches: Patch[]
}

// ============ Plugin（扩展） ============
export interface Plugin {
  name: string
  /** 注册节点类型 */
  nodeSchemas?: NodeSchema[]
  /** 注册命令 */
  commands?: Record<string, (ctx: EditorContext, ...args: any[]) => void>
  /** 快捷键：'mod+b' → 'toggleBold' */
  keymap?: Record<string, string>
  /** 输入规则（文档编辑器） */
  inputRules?: { pattern: RegExp; command: string; args?: any[] }[]
  /** 生命周期 */
  onInit?: (ctx: EditorContext) => void
  onChange?: (ctx: EditorContext, patches: Patch[]) => void
  onDestroy?: (ctx: EditorContext) => void
}

// ============ EditorContext（编辑器上下文） ============
export interface EditorContext {
  document: EditorDocument
  selection: Selection
  /** 获取节点 */
  getNode: (id: string) => VisualNode | undefined
  /** 获取父节点 */
  getParent: (id: string) => VisualNode | undefined
  /** 获取子节点（按 index 排序） */
  getChildren: (id: string) => VisualNode[]
  /** 获取 Schema */
  getSchema: (type: string) => NodeSchema | undefined
  /** 应用 patches（自动入历史栈） */
  apply: (patches: Patch[], label?: string) => void
  /** 撤销 */
  undo: () => void
  /** 重做 */
  redo: () => void
  /** 设置选区 */
  setSelection: (sel: Selection) => void
  /** 执行命名命令 */
  exec: (name: string, ...args: any[]) => void
}

// ============ 序列化 ============
export interface SerializedDocument {
  version: string
  type: EditorType
  document: EditorDocument
}

// ============ 工具类型 ============
export type EditorMode = 'edit' | 'preview'

export interface ContextMenuItem {
  label: string
  icon?: string
  shortcut?: string
  disabled?: boolean
  divider?: boolean
  onClick?: () => void
  children?: ContextMenuItem[]
}
