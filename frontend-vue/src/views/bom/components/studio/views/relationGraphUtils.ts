import type { BOMInfo, BomScope, ProjectBOMNode, ProjectBOMTree } from '@/stores/bomStudio'

export function isDarkTheme(): boolean {
  const el = document.querySelector('[data-theme]') as HTMLElement | null
  return el?.dataset.theme !== 'light'
}

export interface LevelConfig {
  mainColor: string
  lightColor: string
  darkLightColor: string
  fill: string
  darkFill: string
  stroke: string
  badgeBg: string
  labelText: string
  iconColor: string
}

export const levelConfig: Record<BomScope, LevelConfig> = {
  project: {
    mainColor: '#6366f1',
    lightColor: '#eef2ff',
    darkLightColor: 'rgba(99, 102, 241, 0.2)',
    fill: '#ffffff',
    darkFill: '#1e293b',
    stroke: '#818cf8',
    badgeBg: '#6366f1',
    labelText: '项目',
    iconColor: '#6366f1',
  },
  batch: {
    mainColor: '#10b981',
    lightColor: '#ecfdf5',
    darkLightColor: 'rgba(16, 185, 129, 0.2)',
    fill: '#ffffff',
    darkFill: '#1e293b',
    stroke: '#34d399',
    badgeBg: '#10b981',
    labelText: '批次',
    iconColor: '#10b981',
  },
  product: {
    mainColor: '#f59e0b',
    lightColor: '#fffbeb',
    darkLightColor: 'rgba(245, 158, 11, 0.2)',
    fill: '#ffffff',
    darkFill: '#1e293b',
    stroke: '#fbbf24',
    badgeBg: '#f59e0b',
    labelText: '产品',
    iconColor: '#f59e0b',
  },
}

export function getNodeDisplayName(bom: BOMInfo, level: string, fallbackProjectName?: string): string {
  if (bom.product?.name) return bom.product.name
  if (bom.project?.name) return bom.project.name
  if (bom.batch?.lot_no) return `批次 ${bom.batch.lot_no}`
  if (fallbackProjectName && level === 'project') return fallbackProjectName
  if (bom.remark) return bom.remark
  return bom.bom_no
}

export function truncateText(text: string, maxLen: number = 12): string {
  if (!text) return ''
  return text.length > maxLen ? text.substring(0, maxLen - 1) + '…' : text
}

export function getNodeStyle(level: string, isSelected: boolean, isHover?: boolean): Record<string, any> {
  const cfg = levelConfig[level as BomScope] || levelConfig.project
  const dark = isDarkTheme()
  const nodeFill = dark ? cfg.darkFill : cfg.fill
  const labelColor = dark ? 'rgba(255,255,255,0.92)' : '#1e293b'
  const baseStyle = {
    fill: nodeFill,
    stroke: cfg.stroke,
    lineWidth: 2,
    shadowBlur: 12,
    shadowOffsetY: 4,
    shadowColor: cfg.mainColor + '20',
    labelFill: labelColor,
    labelOpacity: 1,
  }
  if (isSelected) {
    return {
      ...baseStyle,
      fill: cfg.mainColor,
      stroke: cfg.mainColor,
      lineWidth: 3,
      shadowBlur: 28,
      shadowOffsetY: 10,
      shadowColor: cfg.mainColor + '40',
      labelFill: '#ffffff',
      labelOpacity: 1,
      textShadowColor: 'rgba(0,0,0,0.7)',
      textShadowBlur: 4,
      textShadowOffsetX: 0,
      textShadowOffsetY: 1,
    }
  }
  if (isHover) {
    return {
      ...baseStyle,
      lineWidth: 2.5,
      shadowBlur: 20,
      shadowOffsetY: 6,
      shadowColor: cfg.mainColor + '30',
    }
  }
  return baseStyle
}

export interface EdgeStyleUpdate {
  id: string
  style: Record<string, any>
  [key: string]: any
}

export function buildEdgeHighlightUpdates(
  edges: Array<{ id: string; source: string; target: string }>,
  selectedNodeId: string
): EdgeStyleUpdate[] {
  const dark = isDarkTheme()
  const defaultEdgeColor = dark ? 'rgba(148, 163, 184, 0.35)' : 'rgba(148, 163, 184, 0.5)'
  const highlightColor = dark ? '#818cf8' : '#6366f1'
  return edges.map(edge => {
    const isHighlight = edge.source === selectedNodeId || edge.target === selectedNodeId
    return {
      id: edge.id,
      style: isHighlight ? {
        stroke: highlightColor,
        lineWidth: 2.2,
        strokeOpacity: 1,
        endArrow: true,
        endArrowFill: highlightColor,
        endArrowStroke: highlightColor,
      } : {
        stroke: defaultEdgeColor,
        lineWidth: 1.6,
        strokeOpacity: dark ? 0.45 : 0.55,
        endArrow: true,
        endArrowFill: defaultEdgeColor,
        endArrowStroke: defaultEdgeColor,
      },
    }
  })
}

export interface G6NodeData {
  id: string
  data: {
    bomId: string
    level: BomScope
    bomNo: string
    version: string
    displayName: string
    productSpec: string
    itemCount: number
    subsystemCount: number
    mainColor: string
    lightColor: string
    labelText: string
  }
  style: Record<string, any>
  [key: string]: any
}

export interface G6EdgeData {
  id: string
  source: string
  target: string
  style: Record<string, any>
  [key: string]: any
}

export interface G6GraphData {
  nodes: G6NodeData[]
  edges: G6EdgeData[]
}

export function buildG6Data(
  tree: ProjectBOMTree | null,
  selectedBomId: string | null
): G6GraphData {
  if (!tree?.roots?.length) return { nodes: [], edges: [] }
  const nodes: G6NodeData[] = []
  const edges: G6EdgeData[] = []
  const fallbackProjectName = tree.project?.name
  const dark = isDarkTheme()

  const projectRoots = dedupeProjectRoots(tree.roots)

  function addNode(node: ProjectBOMNode, level: BomScope): string {
    const bomId = node.bom?.id
    const id = bomId
    const cfg = levelConfig[level]
    const bomNo = node.bom?.bom_no || 'Unnamed'
    const version = node.bom?.version ? `v${node.bom.version}` : ''
    const displayName = getNodeDisplayName(node.bom, level, fallbackProjectName)
    const productSpec = node.bom?.product?.spec || ''
    const nodeFill = dark ? cfg.darkFill : cfg.fill
    const labelColor = dark ? 'rgba(255,255,255,0.92)' : '#1e293b'
    const secondaryLabelColor = dark ? 'rgba(255,255,255,0.78)' : '#64748b'
    const badgeBgColor = dark ? cfg.darkLightColor : cfg.lightColor
    const badgeTextColor = dark ? cfg.mainColor : cfg.mainColor

    nodes.push({
      id,
      data: {
        bomId,
        level,
        bomNo,
        version,
        displayName,
        productSpec,
        itemCount: node.item_count || 0,
        subsystemCount: node.subsystem_count || 0,
        mainColor: cfg.mainColor,
        lightColor: dark ? cfg.darkLightColor : cfg.lightColor,
        labelText: cfg.labelText,
      },
      style: {
        fill: nodeFill,
        stroke: cfg.stroke,
        lineWidth: 2,
        radius: 12,
        shadowColor: cfg.mainColor + '20',
        shadowBlur: 12,
        shadowOffsetX: 0,
        shadowOffsetY: 4,
        size: [200, 76],
        cursor: 'pointer',
        labelText: displayName,
        labelFill: labelColor,
        labelOpacity: 1,
        labelFontSize: 13,
        labelFontWeight: 700,
        labelPlacement: 'center',
        labelTextAlign: 'center',
        labelTextBaseline: 'top',
        labelOffsetY: -18,
        badges: [
          {
            text: cfg.labelText,
            placement: 'top',
            backgroundFill: cfg.badgeBg,
            fill: '#ffffff',
            fontSize: 10,
            fontWeight: 600,
            backgroundRadius: 8,
            padding: [3, 10],
            offsetY: -2,
          },
          {
            text: truncateText(bomNo, 20),
            placement: 'center',
            backgroundFill: 'transparent',
            fill: secondaryLabelColor,
            fontSize: 10,
            fontWeight: 400,
            offsetY: 14,
          },
          {
            text: `${node.item_count || 0}项` + (version ? ` · ${version}` : ''),
            placement: 'bottom',
            backgroundFill: badgeBgColor,
            fill: badgeTextColor,
            fontSize: 10,
            fontWeight: 600,
            backgroundRadius: 8,
            padding: [2, 8],
            offsetY: 4,
          },
        ],
      },
    })
    return id
  }

  function traverse(children: ProjectBOMNode[], level: BomScope, parentId?: string) {
    for (const child of children) {
      const cid = addNode(child, level)
      if (parentId) {
        const isHl = selectedBomId && (parentId === selectedBomId || cid === selectedBomId)
        const highlightColor = dark ? '#a5b4fc' : '#4f46e5'
        const defaultColor = dark ? 'rgba(148, 163, 184, 0.4)' : 'rgba(148, 163, 184, 0.55)'
        edges.push({
          id: `e${parentId}-${cid}`,
          source: parentId,
          target: cid,
          style: {
            stroke: isHl ? highlightColor : defaultColor,
            lineWidth: isHl ? 2.2 : 1.6,
            endArrow: true,
            endArrowType: 'triangle',
            endArrowSize: isHl ? 9 : 7,
            endArrowFill: isHl ? highlightColor : defaultColor,
            endArrowStroke: isHl ? highlightColor : defaultColor,
            startArrow: false,
            strokeOpacity: isHl ? 1 : (dark ? 0.5 : 0.6),
          },
        })
      }
      if (child.children?.length) {
        const nextLevel: BomScope = level === 'project' ? 'batch' : 'product'
        traverse(child.children, nextLevel, cid)
      }
    }
  }

  traverse(projectRoots, 'project')
  return { nodes, edges }
}

function dedupeProjectRoots(roots: ProjectBOMNode[]): ProjectBOMNode[] {
  // 按 project_id 分组，每组保留第一个有 children 的根；合并 item_count
  const groups = new Map<string, ProjectBOMNode[]>()
  for (const root of roots) {
    if (root.level !== 'project') {
      // 非 project scope 的孤儿节点仍然保留（不参与分组）
      continue
    }
    const key = root.bom.project_id || root.bom.id
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key)!.push(root)
  }
  const deduped: ProjectBOMNode[] = []
  for (const [, list] of groups) {
    const withChildren = list.find(r => r.children?.length)
    const primary = withChildren || list[0]
    const totalItemCount = list.reduce((sum, r) => sum + (r.item_count || 0), 0)
    const allChildren: ProjectBOMNode[] = []
    const seen = new Set<string>()
    for (const r of list) {
      for (const c of r.children || []) {
        if (!seen.has(c.bom.id)) {
          seen.add(c.bom.id)
          allChildren.push(c)
        }
      }
    }
    deduped.push({
      ...primary,
      item_count: totalItemCount,
      children: allChildren,
    })
  }
  // 追加非 project scope 的孤儿（如果需要展示）
  for (const root of roots) {
    if (root.level !== 'project') deduped.push(root)
  }
  return deduped
}

export function countTreeNodes(tree: ProjectBOMTree | null): { project: number; batch: number; product: number } {
  if (!tree?.roots) return { project: 0, batch: 0, product: 0 }
  const deduped = dedupeProjectRoots(tree.roots)
  let project = 0, batch = 0, product = 0
  function walk(nodes: ProjectBOMNode[], level: BomScope) {
    for (const n of nodes) {
      if (level === 'project') project++
      else if (level === 'batch') batch++
      else if (level === 'product') product++
      if (n.children?.length) {
        walk(n.children, level === 'project' ? 'batch' : 'product')
      }
    }
  }
  walk(deduped, 'project')
  return { project, batch, product }
}
