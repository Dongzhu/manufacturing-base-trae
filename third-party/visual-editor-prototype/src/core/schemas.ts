/**
 * core/schemas.ts
 *
 * 各编辑器节点类型 Schema 定义。
 * 参考 Gutenberg blockType / TipTap Node.create / Formily Schema / tldraw Shape 定义。
 *
 * 每种编辑器有自己的节点类型集，但共享统一 Schema 结构。
 */

import type { NodeSchema, EditorType } from './types'
import { registry } from './registry'

// ============ 通用样式属性（参考 GrapesJS StyleManager Sector） ============
const COMMON_STYLE_PROPS = [
  {
    name: 'style',
    title: '自定义样式',
    type: 'code' as const,
    group: '样式',
  },
]

// ============ 文档编辑器节点 ============
const documentSchemas: NodeSchema[] = [
  {
    type: 'doc',
    group: 'root',
    title: '文档',
    isContainer: true,
    allowedChildren: ['paragraph', 'heading', 'list', 'quote', 'image', 'table', 'divider', 'spacer'],
    props: [],
    hidden: true,
  },
  {
    type: 'paragraph',
    group: 'block',
    title: '段落',
    icon: '¶',
    category: '基础',
    isContainer: false,
    allowedParents: ['doc', 'tableCell', 'listItem'],
    props: [
      { name: 'text', title: '文本', type: 'textarea', group: '内容' },
      { name: 'align', title: '对齐', type: 'select', group: '样式',
        options: [
          { label: '左对齐', value: 'left' },
          { label: '居中', value: 'center' },
          { label: '右对齐', value: 'right' },
          { label: '两端', value: 'justify' },
        ], default: 'left' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { text: '', align: 'left' },
  },
  {
    type: 'heading',
    group: 'block',
    title: '标题',
    icon: 'H',
    category: '基础',
    isContainer: false,
    allowedParents: ['doc', 'tableCell'],
    props: [
      { name: 'text', title: '文本', type: 'textarea', group: '内容' },
      { name: 'level', title: '级别', type: 'select', group: '样式',
        options: [
          { label: 'H1', value: 1 },
          { label: 'H2', value: 2 },
          { label: 'H3', value: 3 },
          { label: 'H4', value: 4 },
        ], default: 2 },
      { name: 'align', title: '对齐', type: 'select', group: '样式',
        options: [
          { label: '左对齐', value: 'left' },
          { label: '居中', value: 'center' },
          { label: '右对齐', value: 'right' },
        ], default: 'left' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { text: '标题', level: 2, align: 'left' },
  },
  {
    type: 'list',
    group: 'block',
    title: '列表',
    icon: '☰',
    category: '基础',
    isContainer: true,
    allowedChildren: ['listItem'],
    allowedParents: ['doc', 'tableCell'],
    props: [
      { name: 'ordered', title: '有序', type: 'boolean', group: '样式', default: false },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { ordered: false },
  },
  {
    type: 'listItem',
    group: 'block',
    title: '列表项',
    icon: '•',
    isContainer: true,
    allowedChildren: ['paragraph'],
    allowedParents: ['list'],
    props: [
      { name: 'text', title: '文本', type: 'textarea', group: '内容' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { text: '' },
    hidden: true,
  },
  {
    type: 'quote',
    group: 'block',
    title: '引用',
    icon: '❝',
    category: '基础',
    isContainer: false,
    allowedParents: ['doc'],
    props: [
      { name: 'text', title: '文本', type: 'textarea', group: '内容' },
      { name: 'cite', title: '来源', type: 'string', group: '内容' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { text: '', cite: '' },
  },
  {
    type: 'image',
    group: 'block',
    title: '图片',
    icon: '🖼',
    category: '基础',
    isContainer: false,
    allowedParents: ['doc'],
    props: [
      { name: 'src', title: '地址', type: 'string', group: '内容' },
      { name: 'alt', title: '替代文本', type: 'string', group: '内容' },
      { name: 'width', title: '宽度', type: 'string', group: '样式', default: '100%' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { src: '', alt: '', width: '100%' },
  },
  {
    type: 'table',
    group: 'block',
    title: '表格',
    icon: '▦',
    category: '基础',
    isContainer: true,
    allowedChildren: ['tableRow'],
    allowedParents: ['doc'],
    props: [
      { name: 'bordered', title: '边框', type: 'boolean', group: '样式', default: true },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { bordered: true },
  },
  {
    type: 'tableRow',
    group: 'block',
    title: '行',
    isContainer: true,
    allowedChildren: ['tableCell'],
    allowedParents: ['table'],
    props: [],
    hidden: true,
  },
  {
    type: 'tableCell',
    group: 'block',
    title: '单元格',
    isContainer: true,
    allowedChildren: ['paragraph'],
    allowedParents: ['tableRow'],
    props: [
      { name: 'text', title: '文本', type: 'textarea', group: '内容' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { text: '' },
    hidden: true,
  },
  {
    type: 'divider',
    group: 'block',
    title: '分隔线',
    icon: '―',
    category: '基础',
    isContainer: false,
    allowedParents: ['doc'],
    props: [],
  },
  {
    type: 'spacer',
    group: 'block',
    title: '空白',
    icon: '␣',
    category: '基础',
    isContainer: false,
    allowedParents: ['doc'],
    props: [
      { name: 'height', title: '高度', type: 'number', group: '样式', default: 24 },
    ],
    defaultProps: { height: 24 },
  },
]

// ============ 画布编辑器节点 ============
const canvasSchemas: NodeSchema[] = [
  {
    type: 'canvas',
    group: 'root',
    title: '画布',
    isContainer: true,
    allowedChildren: ['rect', 'ellipse', 'text', 'image', 'group'],
    props: [],
    hidden: true,
  },
  {
    type: 'rect',
    group: 'shape',
    title: '矩形',
    icon: '▭',
    category: '形状',
    isContainer: false,
    allowedParents: ['canvas', 'group'],
    defaultSize: { width: 120, height: 80 },
    props: [
      { name: 'fill', title: '填充色', type: 'color', group: '样式', default: '#ffffff' },
      { name: 'stroke', title: '边框色', type: 'color', group: '样式', default: '#333333' },
      { name: 'strokeWidth', title: '边框宽度', type: 'number', group: '样式', default: 1 },
      { name: 'radius', title: '圆角', type: 'number', group: '样式', default: 0 },
      { name: 'opacity', title: '透明度', type: 'number', group: '样式', default: 1 },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { fill: '#ffffff', stroke: '#333333', strokeWidth: 1, radius: 0, opacity: 1 },
  },
  {
    type: 'ellipse',
    group: 'shape',
    title: '椭圆',
    icon: '◯',
    category: '形状',
    isContainer: false,
    allowedParents: ['canvas', 'group'],
    defaultSize: { width: 100, height: 100 },
    props: [
      { name: 'fill', title: '填充色', type: 'color', group: '样式', default: '#ffffff' },
      { name: 'stroke', title: '边框色', type: 'color', group: '样式', default: '#333333' },
      { name: 'strokeWidth', title: '边框宽度', type: 'number', group: '样式', default: 1 },
      { name: 'opacity', title: '透明度', type: 'number', group: '样式', default: 1 },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { fill: '#ffffff', stroke: '#333333', strokeWidth: 1, opacity: 1 },
  },
  {
    type: 'text',
    group: 'shape',
    title: '文本',
    icon: 'T',
    category: '形状',
    isContainer: false,
    allowedParents: ['canvas', 'group'],
    defaultSize: { width: 200, height: 40 },
    props: [
      { name: 'text', title: '文本', type: 'textarea', group: '内容' },
      { name: 'fontSize', title: '字号', type: 'number', group: '样式', default: 16 },
      { name: 'color', title: '颜色', type: 'color', group: '样式', default: '#333333' },
      { name: 'bold', title: '粗体', type: 'boolean', group: '样式', default: false },
      { name: 'italic', title: '斜体', type: 'boolean', group: '样式', default: false },
      { name: 'align', title: '对齐', type: 'select', group: '样式',
        options: [
          { label: '左', value: 'left' },
          { label: '中', value: 'center' },
          { label: '右', value: 'right' },
        ], default: 'left' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { text: '文本', fontSize: 16, color: '#333333', bold: false, italic: false, align: 'left' },
  },
  {
    type: 'image',
    group: 'shape',
    title: '图片',
    icon: '🖼',
    category: '形状',
    isContainer: false,
    allowedParents: ['canvas', 'group'],
    defaultSize: { width: 200, height: 150 },
    props: [
      { name: 'src', title: '地址', type: 'string', group: '内容' },
      { name: 'alt', title: '替代文本', type: 'string', group: '内容' },
      ...COMMON_STYLE_PROPS,
    ],
    defaultProps: { src: '', alt: '' },
  },
  {
    type: 'group',
    group: 'shape',
    title: '组合',
    icon: '□',
    category: '形状',
    isContainer: true,
    allowedChildren: ['rect', 'ellipse', 'text', 'image', 'group'],
    allowedParents: ['canvas', 'group'],
    props: [],
    hidden: true,
  },
]

// ============ 流程图编辑器节点 ============
const flowSchemas: NodeSchema[] = [
  {
    type: 'flowGraph',
    group: 'root',
    title: '流程图',
    isContainer: true,
    allowedChildren: ['flowNode', 'edge'],
    props: [],
    hidden: true,
  },
  {
    type: 'flowNode',
    group: 'flowNode',
    title: '流程节点',
    icon: '▭',
    category: '流程',
    isContainer: false,
    allowedParents: ['flowGraph'],
    defaultSize: { width: 140, height: 60 },
    props: [
      { name: 'label', title: '标签', type: 'string', group: '内容' },
      { name: 'shape', title: '形状', type: 'select', group: '样式',
        options: [
          { label: '矩形', value: 'rect' },
          { label: '圆角', value: 'round' },
          { label: '圆形', value: 'circle' },
          { label: '菱形', value: 'diamond' },
          { label: '平行四边形', value: 'parallelogram' },
        ], default: 'rect' },
      { name: 'fill', title: '填充色', type: 'color', group: '样式', default: '#e3f2fd' },
      { name: 'stroke', title: '边框色', type: 'color', group: '样式', default: '#1976d2' },
      { name: 'kind', title: '类型', type: 'select', group: '流程',
        options: [
          { label: '开始', value: 'start' },
          { label: '处理', value: 'process' },
          { label: '判断', value: 'decision' },
          { label: '结束', value: 'end' },
        ], default: 'process' },
    ],
    defaultProps: { label: '节点', shape: 'rect', fill: '#e3f2fd', stroke: '#1976d2', kind: 'process' },
  },
  {
    type: 'edge',
    group: 'edge',
    title: '连线',
    icon: '→',
    isContainer: false,
    allowedParents: ['flowGraph'],
    props: [
      { name: 'label', title: '标签', type: 'string', group: '内容' },
      { name: 'animated', title: '动画', type: 'boolean', group: '样式', default: false },
      { name: 'stroke', title: '颜色', type: 'color', group: '样式', default: '#666666' },
    ],
    defaultProps: { label: '', animated: false, stroke: '#666666' },
    hidden: true,
  },
]

// ============ 表单编辑器节点 ============
const formSchemas: NodeSchema[] = [
  {
    type: 'form',
    group: 'root',
    title: '表单',
    isContainer: true,
    allowedChildren: ['field', 'formItem'],
    props: [
      { name: 'title', title: '表单标题', type: 'string', group: '内容' },
      { name: 'labelWidth', title: '标签宽度', type: 'number', group: '样式', default: 100 },
    ],
    defaultProps: { title: '表单', labelWidth: 100 },
    hidden: true,
  },
  {
    type: 'field',
    group: 'field',
    title: '字段',
    icon: '📝',
    category: '字段',
    isContainer: false,
    allowedParents: ['form', 'formItem'],
    props: [
      { name: 'name', title: '字段名', type: 'string', group: '基础' },
      { name: 'label', title: '标签', type: 'string', group: '基础' },
      { name: 'inputType', title: '类型', type: 'select', group: '基础',
        options: [
          { label: '文本', value: 'text' },
          { label: '数字', value: 'number' },
          { label: '密码', value: 'password' },
          { label: '日期', value: 'date' },
          { label: '下拉', value: 'select' },
          { label: '多选', value: 'checkbox' },
          { label: '单选', value: 'radio' },
          { label: '文本域', value: 'textarea' },
          { label: '开关', value: 'switch' },
        ], default: 'text' },
      { name: 'placeholder', title: '占位', type: 'string', group: '基础' },
      { name: 'required', title: '必填', type: 'boolean', group: '校验', default: false },
      { name: 'defaultValue', title: '默认值', type: 'string', group: '基础' },
      { name: 'options', title: '选项', type: 'code', group: '基础' },
    ],
    defaultProps: { name: 'field', label: '字段', inputType: 'text', required: false },
  },
  {
    type: 'formItem',
    group: 'field',
    title: '分组',
    icon: '▤',
    category: '字段',
    isContainer: true,
    allowedChildren: ['field'],
    allowedParents: ['form'],
    props: [
      { name: 'title', title: '分组标题', type: 'string', group: '基础' },
    ],
    defaultProps: { title: '分组' },
  },
]

// ============ 思维导图节点 ============
const mindmapSchemas: NodeSchema[] = [
  {
    type: 'mindmapRoot',
    group: 'root',
    title: '思维导图',
    isContainer: true,
    allowedChildren: ['topic'],
    props: [
      { name: 'text', title: '主题', type: 'string', group: '内容' },
    ],
    defaultProps: { text: '中心主题' },
    hidden: true,
  },
  {
    type: 'topic',
    group: 'flowNode',
    title: '分支',
    icon: '●',
    category: '思维导图',
    isContainer: true,
    allowedChildren: ['topic'],
    allowedParents: ['mindmapRoot', 'topic'],
    defaultSize: { width: 120, height: 40 },
    props: [
      { name: 'text', title: '文本', type: 'string', group: '内容' },
      { name: 'color', title: '颜色', type: 'color', group: '样式', default: '#e3f2fd' },
    ],
    defaultProps: { text: '分支', color: '#e3f2fd' },
  },
]

// ============ 架构图节点 ============
const architectureSchemas: NodeSchema[] = [
  {
    type: 'archDiagram',
    group: 'root',
    title: '架构图',
    isContainer: true,
    allowedChildren: ['service', 'database', 'queue', 'actor', 'boundary', 'edge'],
    props: [],
    hidden: true,
  },
  {
    type: 'service',
    group: 'flowNode',
    title: '服务',
    icon: '⚙',
    category: '架构',
    isContainer: false,
    allowedParents: ['archDiagram', 'boundary'],
    defaultSize: { width: 140, height: 70 },
    props: [
      { name: 'label', title: '名称', type: 'string', group: '内容' },
      { name: 'tech', title: '技术', type: 'string', group: '内容' },
      { name: 'fill', title: '填充色', type: 'color', group: '样式', default: '#fff3e0' },
      { name: 'stroke', title: '边框色', type: 'color', group: '样式', default: '#f57c00' },
    ],
    defaultProps: { label: '服务', tech: '', fill: '#fff3e0', stroke: '#f57c00' },
  },
  {
    type: 'database',
    group: 'flowNode',
    title: '数据库',
    icon: '🗄',
    category: '架构',
    isContainer: false,
    allowedParents: ['archDiagram', 'boundary'],
    defaultSize: { width: 120, height: 100 },
    props: [
      { name: 'label', title: '名称', type: 'string', group: '内容' },
      { name: 'engine', title: '引擎', type: 'select', group: '内容',
        options: [
          { label: 'MySQL', value: 'mysql' },
          { label: 'PostgreSQL', value: 'postgres' },
          { label: 'MongoDB', value: 'mongo' },
          { label: 'Redis', value: 'redis' },
        ], default: 'mysql' },
      { name: 'fill', title: '填充色', type: 'color', group: '样式', default: '#e8f5e9' },
      { name: 'stroke', title: '边框色', type: 'color', group: '样式', default: '#388e3c' },
    ],
    defaultProps: { label: '数据库', engine: 'mysql', fill: '#e8f5e9', stroke: '#388e3c' },
  },
  {
    type: 'queue',
    group: 'flowNode',
    title: '队列',
    icon: '📭',
    category: '架构',
    isContainer: false,
    allowedParents: ['archDiagram', 'boundary'],
    defaultSize: { width: 120, height: 60 },
    props: [
      { name: 'label', title: '名称', type: 'string', group: '内容' },
      { name: 'fill', title: '填充色', type: 'color', group: '样式', default: '#f3e5f5' },
      { name: 'stroke', title: '边框色', type: 'color', group: '样式', default: '#7b1fa2' },
    ],
    defaultProps: { label: '队列', fill: '#f3e5f5', stroke: '#7b1fa2' },
  },
  {
    type: 'actor',
    group: 'flowNode',
    title: '用户',
    icon: '👤',
    category: '架构',
    isContainer: false,
    allowedParents: ['archDiagram', 'boundary'],
    defaultSize: { width: 80, height: 80 },
    props: [
      { name: 'label', title: '名称', type: 'string', group: '内容' },
    ],
    defaultProps: { label: '用户' },
  },
  {
    type: 'boundary',
    group: 'flowNode',
    title: '边界',
    icon: '▢',
    category: '架构',
    isContainer: true,
    allowedChildren: ['service', 'database', 'queue', 'actor'],
    allowedParents: ['archDiagram'],
    defaultSize: { width: 300, height: 200 },
    props: [
      { name: 'label', title: '名称', type: 'string', group: '内容' },
      { name: 'fill', title: '填充色', type: 'color', group: '样式', default: 'transparent' },
      { name: 'stroke', title: '边框色', type: 'color', group: '样式', default: '#9e9e9e' },
    ],
    defaultProps: { label: '系统', fill: 'transparent', stroke: '#9e9e9e' },
  },
]

// ============ 注册所有 Schema ============
export function registerAllSchemas() {
  const all = [
    ...documentSchemas,
    ...canvasSchemas,
    ...flowSchemas,
    ...formSchemas,
    ...mindmapSchemas,
    ...architectureSchemas,
  ]
  registry.registerSchemas(all)

  // 注册编辑器类型 → 节点类型映射
  registry.registerEditorSchemas('document', documentSchemas.map((s) => s.type))
  registry.registerEditorSchemas('canvas', canvasSchemas.map((s) => s.type))
  registry.registerEditorSchemas('flow', flowSchemas.map((s) => s.type))
  registry.registerEditorSchemas('form', formSchemas.map((s) => s.type))
  registry.registerEditorSchemas('mindmap', mindmapSchemas.map((s) => s.type))
  registry.registerEditorSchemas('architecture', architectureSchemas.map((s) => s.type))
}

// ============ 编辑器类型元信息 ============
export const EDITOR_TYPES: {
  type: EditorType
  title: string
  icon: string
  description: string
}[] = [
  { type: 'document', title: '文档', icon: '📄', description: 'Word-like 文档编辑器' },
  { type: 'canvas', title: '画布', icon: '🎨', description: 'PPT-like 自由布局画布' },
  { type: 'flow', title: '流程图', icon: '🔀', description: 'Visio-like 流程图编辑器' },
  { type: 'form', title: '表单', icon: '📝', description: '宜搭-like 表单设计器' },
  { type: 'mindmap', title: '思维导图', icon: '🧠', description: '思维导图编辑器' },
  { type: 'architecture', title: '架构图', icon: '🏗', description: 'C4 架构图编辑器' },
]
