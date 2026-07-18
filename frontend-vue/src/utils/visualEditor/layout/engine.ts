/**
 * layout/engine.ts
 *
 * 增强版布局引擎
 * 核心职责：
 * 1. 布局计算（CSS Grid / Flexbox / Absolute）
 * 2. 拖放交互管理
 * 3. 吸附对齐
 * 4. 响应式适配
 * 5. 布局分析
 */

import type {
  LayoutConfigV2,
  LayoutArea,
  LayoutNode,
  DragState,
  SnapConfig,
  LayoutAnalysis,
  LayoutPatch,
  SizeStrategy,
} from './types'
import { getTemplateByType, DEFAULT_BREAKPOINTS } from './templates'

// ============ ID 生成 ============
let idCounter = 0
export function genId(prefix = 'n'): string {
  idCounter++
  return `${prefix}_${Date.now().toString(36)}_${idCounter.toString(36)}`
}

// ============ 布局引擎类 ============
export class LayoutEngine {
  private config!: LayoutConfigV2
  private nodes: Map<string, LayoutNode> = new Map()
  private dragState: DragState = {
    isDragging: false,
    dragType: 'palette',
    sourceId: null,
    targetId: null,
    dropPosition: null,
    dragOffset: { x: 0, y: 0 },
    ghostPosition: null,
  }
  private snapConfig: SnapConfig = {
    enabled: true,
    gridSize: 8,
    snapToGrid: true,
    snapToElements: true,
    snapThreshold: 8,
    showGuides: true,
  }
  private history: { patches: LayoutPatch[]; label: string }[] = []
  private historyIndex = -1
  private maxHistory = 50
constructor(config?: Partial<LayoutConfigV2>) {
    this.config = this.createDefaultConfig(config)
    this.rebuildNodeMap()
  }

  // ============ 配置管理 ============

  private createDefaultConfig(override?: Partial<LayoutConfigV2>): LayoutConfigV2 {
    return {
      version: '2.0',
      direction: 'column',
      areas: [],
      components: [],
      gap: '16px',
      padding: '16px',
      background: '#ffffff',
      responsive: [...DEFAULT_BREAKPOINTS],
      ...override,
    }
  }

  getConfig(): LayoutConfigV2 {
    return JSON.parse(JSON.stringify(this.config))
  }

  setConfig(config: LayoutConfigV2) {
    this.config = JSON.parse(JSON.stringify(config))
    this.rebuildNodeMap()
  }

  // ============ 模板应用 ============

  applyTemplate(templateType: string) {
    const template = getTemplateByType(templateType as any)
    if (!template) {
      throw new Error(`模板不存在: ${templateType}`)
    }

    const patches: LayoutPatch[] = [
      {
        op: 'replace',
        path: '/template',
        oldValue: this.config.template,
        value: template.type,
      },
      {
        op: 'replace',
        path: '/direction',
        oldValue: this.config.direction,
        value: template.direction,
      },
      {
        op: 'replace',
        path: '/areas',
        oldValue: this.config.areas,
        value: JSON.parse(JSON.stringify(template.areas)),
      },
    ]

    if (template.gridTemplateColumns) {
      patches.push({
        op: 'replace',
        path: '/gridTemplateColumns',
        oldValue: this.config.gridTemplateColumns,
        value: template.gridTemplateColumns,
      })
    }
    if (template.gridTemplateRows) {
      patches.push({
        op: 'replace',
        path: '/gridTemplateRows',
        oldValue: this.config.gridTemplateRows,
        value: template.gridTemplateRows,
      })
    }
    if (template.gridTemplate) {
      patches.push({
        op: 'replace',
        path: '/gridTemplateAreas',
        oldValue: this.config.gridTemplateAreas,
        value: template.gridTemplate,
      })
    }
    if (template.gap) {
      patches.push({
        op: 'replace',
        path: '/gap',
        oldValue: this.config.gap,
        value: template.gap,
      })
    }
    if (template.padding) {
      patches.push({
        op: 'replace',
        path: '/padding',
        oldValue: this.config.padding,
        value: template.padding,
      })
    }
    if (template.background) {
      patches.push({
        op: 'replace',
        path: '/background',
        oldValue: this.config.background,
        value: template.background,
      })
    }

    this.applyPatches(patches, `应用模板: ${template.name}`)
  }

  // ============ 节点管理 ============

  private rebuildNodeMap() {
    this.nodes.clear()
    const buildNodes = (components: any[], parentId: string | null = null) => {
      for (const comp of components) {
        const node: LayoutNode = {
          id: comp.id,
          type: comp.type,
          parentId,
          index: comp.index || 'n0',
          props: comp.props || {},
          children: comp.children?.map((c: any) => c.id) || [],
          area: comp.area,
          position: comp.position,
          size: comp.size,
        }
        this.nodes.set(comp.id, node)
        if (comp.children?.length) {
          buildNodes(comp.children, comp.id)
        }
      }
    }
    buildNodes(this.config.components)
  }

  getNode(id: string): LayoutNode | undefined {
    return this.nodes.get(id)
  }

  getChildren(parentId: string): LayoutNode[] {
    const parent = this.nodes.get(parentId)
    if (!parent) return []
    return parent.children
      .map((id) => this.nodes.get(id))
      .filter((n): n is LayoutNode => !!n)
      .sort((a, b) => a.index.localeCompare(b.index))
  }

  getParent(nodeId: string): LayoutNode | undefined {
    const node = this.nodes.get(nodeId)
    if (!node?.parentId) return undefined
    return this.nodes.get(node.parentId)
  }

  // ============ CSS 生成 ============

  generateContainerStyle(): string {
    const styles: string[] = []
    const c = this.config

    // 基础样式 ? styles.push(`display : ${c.direction === 'grid' ? 'grid' : c.direction === 'absolute' ? 'block' : 'flex'}`)

    if (c.direction === 'row' || c.direction === 'column') {
      styles.push(`flex-direction: ${c.direction}`)
    }

    if (c.gridTemplateColumns) {
      styles.push(`grid-template-columns: ${c.gridTemplateColumns}`)
    }
    if (c.gridTemplateRows) {
      styles.push(`grid-template-rows: ${c.gridTemplateRows}`)
    }
    if (c.gridTemplateAreas) {
      styles.push(`grid-template-areas: ${c.gridTemplateAreas}`)
    }

    if (c.gap) styles.push(`gap: ${c.gap}`)
    if (c.padding) styles.push(`padding: ${c.padding}`)
    if (c.margin) styles.push(`margin: ${c.margin}`)
    if (c.background) styles.push(`background: ${c.background}`)
    if (c.border) styles.push(`border: ${c.border}`)
    if (c.borderRadius) styles.push(`border-radius: ${c.borderRadius}`)
    if (c.width) styles.push(`width: ${c.width}`)
    if (c.height) styles.push(`height: ${c.height}`)
    if (c.minHeight) styles.push(`min-height: ${c.minHeight}`)
    if (c.maxWidth) styles.push(`max-width: ${c.maxWidth}`)
    if (c.overflow) styles.push(`overflow: ${c.overflow}`)
    if (c.position) styles.push(`position: ${c.position}`)

    return styles.join(';')
  }

  generateAreaStyle(area: LayoutArea): string {
    const styles: string[] = []

    if (area.gridArea) styles.push(`grid-area: ${area.gridArea}`)
    if (area.width) styles.push(`width: ${this.sizeToCss(area.width)}`)
    if (area.height) styles.push(`height: ${this.sizeToCss(area.height)}`)
    if (area.minWidth) styles.push(`min-width: ${area.minWidth}`)
    if (area.maxWidth) styles.push(`max-width: ${area.maxWidth}`)
    if (area.minHeight) styles.push(`min-height: ${area.minHeight}`)
    if (area.maxHeight) styles.push(`max-height: ${area.maxHeight}`)
    if (area.flex) styles.push(`flex: ${area.flex}`)
    if (area.position) styles.push(`position: ${area.position}`)
    if (area.top) styles.push(`top: ${area.top}`)
    if (area.left) styles.push(`left: ${area.left}`)
    if (area.right) styles.push(`right: ${area.right}`)
    if (area.bottom) styles.push(`bottom: ${area.bottom}`)
    if (area.zIndex) styles.push(`z-index: ${area.zIndex}`)
    if (area.padding) styles.push(`padding: ${area.padding}`)
    if (area.margin) styles.push(`margin: ${area.margin}`)
    if (area.background) styles.push(`background: ${area.background}`)
    if (area.border) styles.push(`border: ${area.border}`)
    if (area.borderRadius) styles.push(`border-radius: ${area.borderRadius}`)
    if (area.overflow) styles.push(`overflow: ${area.overflow}`)

    return styles.join(';')
  }

  private sizeToCss(size: { strategy: SizeStrategy; value: string | number; min?: string; max?: string }): string {
    switch (size.strategy) {
      case 'fixed':
        return typeof size.value === 'number' ? `${size.value}px` : String(size.value)
      case 'percentage':
        return typeof size.value === 'number' ? `${size.value}%` : String(size.value)
      case 'fraction':
        return typeof size.value === 'number' ? `${size.value}fr` : String(size.value)
      case 'auto':
        return 'auto'
    case 'minmax':
      return `minmax(${size.min || '0px'}, ${size.max || '1fr'})`
      default:
        return String(size.value)
    }
  }

  // ============ 响应式 CSS ============

  generateResponsiveCSS(): string {
    if (!this.config.responsive?.length) return ''

    const cssParts: string[] = []
    for (const bp of this.config.responsive) {
      let mediaQuery = '@media '
      const conditions: string[] = []
      if (bp.minWidth) conditions.push(`(min-width: ${bp.minWidth}px)`)
      if (bp.maxWidth) conditions.push(`(max-width: ${bp.maxWidth}px)`)
      if (!conditions.length) continue

      mediaQuery += conditions.join(' and ')

      const rules: string[] = []
      if (bp.columns) {
        rules.push(`grid-template-columns: repeat(${bp.columns}, 1fr)`)
      }
      if (bp.gap) rules.push(`gap: ${bp.gap}`)
      if (bp.padding) rules.push(`padding: ${bp.padding}`)
      if (bp.fontSize) rules.push(`font-size: ${bp.fontSize}`)

      if (bp.hiddenAreas?.length) {
        for (const areaId of bp.hiddenAreas) {
          rules.push(`[data-area="${areaId}"] { display: none !important; }`)
        }
      }

      if (bp.modifiedAreas?.length) {
        for (const area of bp.modifiedAreas) {
          if (area.id) {
            const areaStyles: string[] = []
            if (area.width) areaStyles.push(`width: ${this.sizeToCss(area.width)}`)
            if (area.height) areaStyles.push(`height: ${this.sizeToCss(area.height)}`)
            if (area.flex) areaStyles.push(`flex: ${area.flex}`)
            if (areaStyles.length) {
              rules.push(`[data-area="${area.id}"] { ${areaStyles.join('; ')} }`)
            }
          }
        }
      }

      if (rules.length) {
        cssParts.push(`${mediaQuery} { .layout-container { ${rules.join('; ')} } }`)
      }
    }

    return cssParts.join('\n')
  }

  // ============ 拖放管理 ============

  startDrag(type: DragState['dragType'], sourceId: string, offset: { x: number; y: number }) {
    this.dragState = {
      isDragging: true,
      dragType: type,
      sourceId,
      targetId: null,
      dropPosition: null,
      dragOffset: offset,
      ghostPosition: null,
    }
  }

  updateDrag(position: { x: number; y: number }, targetId?: string, dropPosition?: DragState['dropPosition']) {
    this.dragState.ghostPosition = {
      x: position.x - this.dragState.dragOffset.x,
      y: position.y - this.dragState.dragOffset.y,
    }
    if (targetId) this.dragState.targetId = targetId
    if (dropPosition) this.dragState.dropPosition = dropPosition
  }

  endDrag(): { sourceId: string; targetId: string | null; dropPosition: DragState['dropPosition'] } | null {
    if (!this.dragState.isDragging) return null

    const result = {
      sourceId: this.dragState.sourceId!,
      targetId: this.dragState.targetId,
      dropPosition: this.dragState.dropPosition,
    }

    this.dragState = {
      isDragging: false,
      dragType: 'palette',
      sourceId: null,
      targetId: null,
      dropPosition: null,
      dragOffset: { x: 0, y: 0 },
      ghostPosition: null,
    }

    return result
  }

  getDragState(): DragState {
    return { ...this.dragState }
  }

  // ============ 吸附对齐 ============

  setSnapConfig(config: Partial<SnapConfig>) {
    this.snapConfig = { ...this.snapConfig, ...config }
  }

  snapPosition(position: { x: number; y: number }): { x: number; y: number; snapped: boolean } {
    if (!this.snapConfig.enabled) return { ...position, snapped: false }

    let { x, y } = position
    let snapped = false

    if (this.snapConfig.snapToGrid) {
      const gridSize = this.snapConfig.gridSize
      const snappedX = Math.round(x / gridSize) * gridSize
      const snappedY = Math.round(y / gridSize) * gridSize
      if (Math.abs(snappedX - x) <= this.snapConfig.snapThreshold) {
        x = snappedX
        snapped = true
      }
      if (Math.abs(snappedY - y) <= this.snapConfig.snapThreshold) {
        y = snappedY
        snapped = true
      }
    }

    return { x, y, snapped }
  }

  // ============ 历史管理 ============

  private applyPatches(patches: LayoutPatch[], label: string) {
    // 截断当前位置之后的历史
    this.history = this.history.slice(0, this.historyIndex + 1)
    this.history.push({ patches, label })
    if (this.history.length > this.maxHistory) {
      this.history.shift()
    } else {
      this.historyIndex++
    }

    // 应用 patches
    for (const patch of patches) {
      this.applyPatch(patch)
    }

    this.rebuildNodeMap()
  }

  private applyPatch(patch: LayoutPatch) {
    const parts = patch.path.split('/').filter(Boolean)
    let target: any = this.config

    for (let i = 0; i < parts.length - 1; i++) {
      target = target[parts[i]]
      if (target == null) return
    }

    const lastKey = parts[parts.length - 1]

    switch (patch.op) {
      case 'add':
        if (Array.isArray(target)) {
          target.push(patch.value)
        } else {
          target[lastKey] = patch.value
        }
        break
    case 'remove': if (Array.isArray(target)) {
          const idx = parseInt(lastKey)
          if (!isNaN(idx)) target.splice(idx, 1)
        } else {
          delete target[lastKey]
        }
        break
    case 'replace': target[lastKey] = patch.value
        break
    case 'move': if (Array.isArray(target)) {
          const fromIdx = parseInt(lastKey)
          const toIdx = patch.value
          if (!isNaN(fromIdx) && !isNaN(toIdx)) {
            const item = target.splice(fromIdx, 1)[0]
            target.splice(toIdx, 0, item)
          }
        }
        break
    }
  }

  undo(): boolean {
    if (this.historyIndex < 0) return false
    const item = this.history[this.historyIndex]
    // 反向应用 patches
    for (let i = item.patches.length - 1; i >= 0; i--) {
      const patch = item.patches[i]
      const reversePatch: LayoutPatch = {
        op: patch.op === 'add' ? 'remove' : patch.op === 'remove' ? 'add' : 'replace',
        path: patch.path,
        value: patch.oldValue,
      }
      this.applyPatch(reversePatch)
    }
    this.historyIndex--
    this.rebuildNodeMap()
    return true
  }

  redo(): boolean {
    if (this.historyIndex >= this.history.length - 1) return false
    this.historyIndex++
    const item = this.history[this.historyIndex]
    for (const patch of item.patches) {
      this.applyPatch(patch)
    }
    this.rebuildNodeMap()
    return true
  }

  canUndo(): boolean {
    return this.historyIndex >= 0
  }

  canRedo(): boolean {
    return this.historyIndex < this.history.length - 1
  }

  getHistory(): { label: string; timestamp: number }[] {
    return this.history.map((h, i) => ({
      label: h.label,
      timestamp: Date.now() - (this.history.length - i) * 1000,
    }))
  }

  // ============ 布局分析 ============

  analyze(): LayoutAnalysis {
    const analysis: LayoutAnalysis = {
      totalNodes: 0,
      containerCount: 0,
      contentCount: 0,
      maxDepth: 0,
      hasResponsive: !!this.config.responsive?.length,
      hasAbsolutePositioning: this.config.direction === 'absolute',
      hasNestedContainers: false,
      issues: [],
      suggestions: [],
    }

    const containerTypes = new Set(['section', 'card', 'flex-row', 'flex-col', 'grid', 'tabs', 'absolute', 'columns'])

    const analyzeNode = (nodeId: string, depth: number) => {
      const node = this.nodes.get(nodeId)
      if (!node) return

      analysis.totalNodes++
      if (containerTypes.has(node.type)) {
        analysis.containerCount++
        if (depth > 0) analysis.hasNestedContainers = true
      } else {
        analysis.contentCount++
      }

      analysis.maxDepth = Math.max(analysis.maxDepth, depth)

      for (const childId of node.children) {
        analyzeNode(childId, depth + 1)
      }
    }

    for (const comp of this.config.components) {
      analyzeNode(comp.id, 0)
    }

    // 检查问题
    if (analysis.totalNodes === 0) {
      analysis.issues.push({
        type: 'warning',
        message: '布局为空，建议添加组件',
        fixable: true,
        fixAction: 'add-component',
      })
    }

    if (analysis.maxDepth > 5) {
      analysis.issues.push({
        type: 'warning',
        message: `嵌套层级过深(${analysis.maxDepth})，建议优化结构`,
        fixable: false,
      })
    }

    if (analysis.contentCount > 10 && analysis.containerCount === 0) {
      analysis.issues.push({
        type: 'info',
        message: '内容较多但缺少容器组织，建议使用卡片或分区',
        fixable: true,
        fixAction: 'add-container',
      })
    }

    // 生成建议
    if (!analysis.hasResponsive) {
      analysis.suggestions.push({
        id: 'add-responsive',
        type: 'optimize-layout',
        title: '添加响应式适配',
        description: '为不同屏幕尺寸添加断点配置',
        priority: 60,
      })
    }

    if (analysis.containerCount > 0 && !analysis.hasNestedContainers) {
      analysis.suggestions.push({
        id: 'try-nested',
        type: 'optimize-layout',
        title: '尝试嵌套容器',
        description: '使用嵌套容器创建更复杂的布局结构',
        priority: 40,
      })
    }

    return analysis
  }

  // ============ 序列化 ============

  serialize(): string {
    return JSON.stringify(this.config, null, 2)
  }

  deserialize(json: string) {
    const config = JSON.parse(json)
    if (config.version !== '2.0') {
      throw new Error(`不支持的布局版本: ${config.version}`)
    }
    this.setConfig(config)
    this.history = []
    this.historyIndex = -1
  }

  // ============ 导出/导入 ============

  exportLayout(): { version: string; config: LayoutConfigV2; exportedAt: string } {
    return {
      version: '2.0',
      config: this.getConfig(),
      exportedAt: new Date().toISOString(),
    }
  }

  importLayout(data: { version: string; config: LayoutConfigV2 }) {
    if (data.version !== '2.0') {
      throw new Error(`不支持的导入版本: ${data.version}`)
    }
    this.setConfig(data.config)
    this.history = []
    this.historyIndex = -1
  }
}

// ============ 便捷函数 ============

export function createLayoutEngine(config?: Partial<LayoutConfigV2>): LayoutEngine {
  return new LayoutEngine(config)
}

export function generateLayoutCSS(config: LayoutConfigV2): string {
  const engine = new LayoutEngine(config)
  const containerStyle = engine.generateContainerStyle()
  const responsiveCSS = engine.generateResponsiveCSS()

  let css = `.layout-container { ${containerStyle}; }\n`

  for (const area of config.areas) {
    const areaStyle = engine.generateAreaStyle(area)
    css += `.layout-area[data-area="${area.id}"] { ${areaStyle}; }\n`
  }

  if (responsiveCSS) {
    css += `\n/* 响应式适配 */\n${responsiveCSS}\n`
  }

  return css
}
