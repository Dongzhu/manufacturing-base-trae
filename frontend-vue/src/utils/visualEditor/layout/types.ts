/**
 * layout/types.ts
 *
 * 增强版布局系统类型定义
 * 支持多种布局风格、拖放交互、容器嵌套、响应式设计
 */

import type { LayoutComponent } from '@/api/quality'

// ============ 布局方向 ============
export type LayoutDirection = 'row' | 'column' | 'grid' | 'absolute' | 'tabs'

// ============ 尺寸策略 ============
export type SizeStrategy = 'fixed' | 'percentage' | 'fraction' | 'auto' | 'minmax'

export interface SizeConfig {
  strategy: SizeStrategy
  value: string | number
  min?: string
  max?: string
}

// ============ 布局区域 ============
export interface LayoutArea {
  id: string
  name: string
  gridArea?: string
  width?: SizeConfig
  height?: SizeConfig
  minWidth?: string
  maxWidth?: string
  minHeight?: string
  maxHeight?: string
  flex?: string
  position?: 'relative' | 'absolute' | 'fixed' | 'sticky'
  top?: string
  left?: string
  right?: string
  bottom?: string
  zIndex?: number
  padding?: string
  margin?: string
  background?: string
  border?: string
  borderRadius?: string
  overflow?: 'visible' | 'hidden' | 'scroll' | 'auto'
  /** 文字颜色（模板预览用） */
  color?: string
}

// ============ 布局模板 ============
export type LayoutTemplateType =
  | 'header-main-footer'      // 上中下
  | 'sidebar-main'            // 左中右(左侧边栏)
  | 'main-sidebar'            // 左中右(右侧边栏)
  | 'sidebar-main-sidebar'    // 左中右(双侧边栏)
  | 'header-sidebar-main'     // 上-左右(上中下)
  | 'header-main-sidebar'     // 上-左右(上中下变体)
  | 'split-1-2'               // 1 : 2 比例拆分
  | 'split-1-3'               // 1 : 3 比例拆分
  | 'split-2-3'               // 2 : 3 比例拆分
  | 'split-golden'            // 黄金比例
  | 'split-equal-2'           // 两等分
  | 'split-equal-3'           // 三等分
  | 'split-equal-4'           // 四等分
  | 'grid-2x2'                // 2x2 网格
  | 'grid-3x2'                // 3x2 网格
  | 'grid-4x2'                // 4x2 网格
  | 'tabs-horizontal'         // 水平标签页
  | 'tabs-vertical'           // 垂直标签页
  | 'absolute-free'           // 绝对定位自由布局
  | 'card-grid'               // 卡片网格
  | 'holy-grail'              // 圣杯布局
  | 'f-shaped'                // F型布局
  | 't-shaped'                // T型布局
  | 'dashboard'               // 仪表盘布局
  | 'report-standard'         // 标准报告布局
  | 'report-compact'          // 紧凑报告布局
  | 'report-detailed'         // 详细报告布局

export interface LayoutTemplate {
  type: LayoutTemplateType
  name: string
  description: string
  icon: string
  category: 'basic' | 'split' | 'grid' | 'tabs' | 'free' | 'report' | 'dashboard'
  direction: LayoutDirection
  areas: LayoutArea[]
  gridTemplate?: string
  gridTemplateAreas?: string
  gridTemplateColumns?: string
  gridTemplateRows?: string
  gap?: string
  padding?: string
  background?: string
  previewImage?: string
  defaultComponents?: Partial<LayoutComponent>[]
}

// ============ 响应式断点 ============
export interface BreakpointConfig {
  name: string
  minWidth?: number
  maxWidth?: number
  columns?: number
  gap?: string
  padding?: string
  fontSize?: string
  hiddenAreas?: string[]
  modifiedAreas?: Partial<LayoutArea>[]
}

// ============ 布局配置 v2 ============
export interface LayoutConfigV2 {
  version: '2.0'
  template?: LayoutTemplateType
  direction: LayoutDirection
  areas: LayoutArea[]
  components: LayoutComponent[]
  gridTemplateColumns?: string
  gridTemplateRows?: string
  gridTemplateAreas?: string
  gap?: string
  padding?: string
  margin?: string
  background?: string
  border?: string
  borderRadius?: string
  width?: string
  height?: string
  minHeight?: string
  maxWidth?: string
  overflow?: string
  position?: 'relative' | 'absolute'
  responsive?: BreakpointConfig[]
  style?: string
  className?: string
}

// ============ 拖拽状态 ============
export interface DragState {
  isDragging: boolean
  dragType: 'palette' | 'reorder' | 'resize' | 'move'
  sourceId: string | null
  targetId: string | null
  dropPosition: 'before' | 'after' | 'inside' | null
  dragOffset: { x: number; y: number }
  ghostPosition: { x: number; y: number } | null
}

// ============ 吸附对齐 ============
export interface SnapConfig {
  enabled: boolean
  gridSize: number
  snapToGrid: boolean
  snapToElements: boolean
  snapThreshold: number
  showGuides: boolean
}

// ============ 布局引擎配置 ============
export interface LayoutEngineConfig {
  snap: SnapConfig
  breakpoints: BreakpointConfig[]
  defaultTemplate: LayoutTemplateType
  maxDepth: number
  allowNestedContainers: boolean
  allowAbsolutePositioning: boolean
  allowResponsive: boolean
}

// ============ 布局节点（扁平化存储） ============
export interface LayoutNode {
  id: string
  type: string
  parentId: string | null
  index: string
  props: Record<string, any>
  children: string[]
  area?: string
  position?: { x: number; y: number }
  size?: { width: number; height: number }
}

// ============ 布局文档 ============
export interface LayoutDocument {
  id: string
  title: string
  config: LayoutConfigV2
  nodes: Record<string, LayoutNode>
  rootId: string
  meta: {
    createdAt: string
  updatedAt: string
  author?: string
  version: number
  device: 'desktop' | 'tablet' | 'mobile' | 'a4' | 'free'
  }
}

// ============ 布局预设样式 ============
export interface LayoutStylePreset {
  id: string
  name: string
  description: string
  category: 'container' | 'content' | 'theme'
  preview: string
  style: {
    background?: string
  border?: string
  borderRadius?: string
  padding?: string
  margin?: string
  boxShadow?: string
  color?: string
  fontSize?: string
  fontWeight?: string
  textAlign?: string
  gap?: string
  }
}

// ============ 布局操作历史 ============
export interface LayoutHistoryItem {
  id: string
  label: string
  timestamp: number
  patches: LayoutPatch[]
}

export interface LayoutPatch {
  op: 'add' | 'remove' | 'replace' | 'move'
  path: string
  oldValue?: any
  value?: any
}

// ============ 导出/导入 ============
export interface LayoutExportData {
  version: string
  document: LayoutDocument
  template?: LayoutTemplate
  createdAt: string
exportedBy?: string
}

// ============ 布局分析结果 ============
export interface LayoutAnalysis {
  totalNodes: number
  containerCount: number
  contentCount: number
  maxDepth: number
  hasResponsive: boolean
  hasAbsolutePositioning: boolean
  hasNestedContainers: boolean
  issues: LayoutIssue[]
  suggestions: LayoutSuggestion[]
}

export interface LayoutIssue {
  type: 'warning' | 'error' | 'info'
  message: string
  nodeId?: string
  fixable: boolean
  fixAction?: string
}

export interface LayoutSuggestion {
  id: string
  type: 'add-component' | 'apply-preset' | 'optimize-layout' | 'security-tip'
  title: string
  description: string
  priority: number
  componentType?: string
  presetId?: string
}
