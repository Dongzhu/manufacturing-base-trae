<script setup lang="ts">
import { computed, h, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, NTag, NSpace, NIcon, NModal, NDescriptions, NDescriptionsItem, NProgress } from 'naive-ui'
import { Graph } from '@antv/g6'
import { useBomStudioStore, type ProjectBOMNode, type BOMItemTreeNode } from '@/stores/bomStudio'
import { bomScopeAPI } from '@/api/bom-scope'
import ViewState from '../components/ViewState.vue'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'

const store = useBomStudioStore()

function isDarkTheme(): boolean {
  const el = document.querySelector('[data-theme]') as HTMLElement | null
  return el?.dataset.theme !== 'light'
}

const emit = defineEmits<{
  'decompose': [parentBom: ProjectBOMNode, targetLevel: 'batch' | 'product']
}>()

const containerEl = ref<HTMLElement | null>(null)
let graph: Graph | null = null
let resizeObserver: ResizeObserver | null = null
let initRetryTimer: ReturnType<typeof setTimeout> | null = null

const currentNode = computed(() => store.currentBomNode)
const loading = ref(false)
const errorMsg = ref<string | null>(null)
const rawGraphData = ref<{ nodes: any[]; edges: any[] } | null>(null)
const graphRendered = ref(false)

const detailModalVisible = ref(false)
const detailNodeData = ref<Record<string, any>>({})
const decomposeModalVisible = ref(false)
const decomposeProgress = ref(0)
const decomposeStatus = ref('')
const isAnimating = ref(false)

useAutoRefreshBomData('decompose-view', () => {
  if (graph && store.viewMode === 'decompose') {
    refresh()
  }
})

const levelLabel: Record<string, string> = {
  bom: 'BOM',
  subsystem: '子系统',
  item: '物料项',
  project: '项目级',
  batch: '批次级',
  product: '产品级',
}

function getLevelColors(level: string) {
  const dark = isDarkTheme()
  const colors: Record<string, any> = {
    bom: {
      start: '#818cf8',
      end: '#4f46e5',
      fill: dark ? 'l(0) 0:#6366f1 1:#4338ca' : 'l(0) 0:#818cf8 1:#4f46e5',
      fillSolid: '#6366f1',
      stroke: '#4338ca',
      text: '#ffffff',
      badgeBg: 'rgba(255,255,255,0.2)',
      badgeText: 'rgba(255,255,255,0.85)',
    },
    subsystem: {
      start: '#34d399',
      end: '#059669',
      fill: dark ? 'l(0) 0:#065f46 1:#064e3b' : 'l(0) 0:#ecfdf5 1:#d1fae5',
      fillSolid: '#10b981',
      stroke: '#10b981',
      text: dark ? 'rgba(255,255,255,0.95)' : '#065f46',
      badgeBg: dark ? 'rgba(16,185,129,0.2)' : 'rgba(16,185,129,0.1)',
      badgeText: dark ? 'rgba(255,255,255,0.82)' : '#059669',
    },
    item: {
      start: '#fbbf24',
      end: '#d97706',
      fill: dark ? '#1e293b' : '#ffffff',
      fillSolid: '#f59e0b',
      stroke: dark ? 'rgba(251,191,36,0.5)' : '#fbbf24',
      text: dark ? 'rgba(255,255,255,0.92)' : '#92400e',
      badgeBg: dark ? 'rgba(245,158,11,0.15)' : '#fffbeb',
      badgeText: dark ? 'rgba(255,255,255,0.8)' : '#d97706',
    },
  }
  return colors[level] || colors.item
}

const decomposeTargets = computed(() => {
  if (!currentNode.value) return []
  const level = currentNode.value.level
  if (level === 'project') return [{ level: 'batch' as const, label: '批次级 BOM' }]
  if (level === 'batch') return [{ level: 'product' as const, label: '产品级 BOM' }]
  return []
})

async function loadCanvasGraph() {
  if (!store.currentBomId) {
    rawGraphData.value = null
    graphRendered.value = false
    return
  }
  loading.value = true
  errorMsg.value = null
  graphRendered.value = false
  try {
    let graphData: { nodes: any[]; edges: any[] } | null = null

    try {
      const r: any = await bomScopeAPI.getCanvasGraph(store.currentBomId)
      const data = r?.data ?? r
      const hasContent = data?.nodes?.some((n: any) => n.level === 'subsystem' || n.level === 'item') || data?.edges?.length > 0
      if (hasContent) {
        graphData = { nodes: data.nodes, edges: data.edges }
      }
    } catch { /* canvas graph API may not exist yet */ }

    if (!graphData) {
      let itemTree = store.bomItemTree
      if (!itemTree) {
        try {
          await store.loadBOMItemTree(store.currentBomId)
          itemTree = store.bomItemTree
        } catch { /* item tree load failed */ }
      }
      if (itemTree) {
        graphData = buildGraphFromBOMItemTree(itemTree)
      }
    }

    if (!graphData) {
      try {
        const expandR: any = await bomScopeAPI.expandBOM(store.currentBomId)
        const expandData = expandR?.data ?? expandR
        const items = expandData?.items || (Array.isArray(expandData) ? expandData : [])
        if (items && items.length > 0) {
          graphData = buildGraphFromExpandedData(expandData)
        }
      } catch { /* expand API may fail */ }
    }

    if (!graphData || graphData.nodes.length <= 1) {
      graphData = buildDefaultGraphData()
    }

    rawGraphData.value = graphData
    errorMsg.value = null

    await nextTick()
    ensureGraphInitialized()
    if (graph) {
      await renderGraph()
    }
  } catch (e: any) {
    errorMsg.value = e?.message || '数据加载失败'
    graphRendered.value = false
  } finally {
    loading.value = false
  }
}

function ensureGraphInitialized() {
  if (graph) return
  if (!containerEl.value) {
    initRetryTimer = setTimeout(ensureGraphInitialized, 100)
    return
  }
  const { clientWidth, clientHeight } = containerEl.value
  if (clientWidth === 0 || clientHeight === 0) {
    initRetryTimer = setTimeout(ensureGraphInitialized, 100)
    return
  }
  if (initRetryTimer) {
    clearTimeout(initRetryTimer)
    initRetryTimer = null
  }
  initGraph()
}

function buildDefaultGraphData(): { nodes: any[]; edges: any[] } {
  const bomId = store.currentBomId || 'current-bom'
  const bomNo = store.currentBomNode?.bom?.bom_no || '当前 BOM'
  return {
    nodes: [{ id: bomId, name: bomNo, level: 'bom', item_count: 0, code: store.currentBomNode?.bom?.version || '' }],
    edges: []
  }
}

function buildGraphFromBOMItemTree(itemTree: BOMItemTreeNode): { nodes: any[]; edges: any[] } {
  const result = { nodes: [] as any[], edges: [] as any[] }
  const bomId = store.currentBomId || 'current-bom'
  const bomNo = store.currentBomNode?.bom?.bom_no || itemTree.name || '当前 BOM'
  const totalItemCount = itemTree.item_count || 0

  result.nodes.push({
    id: bomId,
    name: bomNo,
    level: 'bom',
    item_count: totalItemCount,
    code: store.currentBomNode?.bom?.version ? `v${store.currentBomNode.bom.version}` : (itemTree.code || ''),
  })

  interface SubsystemGroup { name: string; items: BOMItemTreeNode[]; _parentPkg?: BOMItemTreeNode | null; _parentSubsystem?: string | null }
  const subsystemGroups: Record<string, SubsystemGroup> = {}

  function walkChildren(children: BOMItemTreeNode[], parentSubsystem: string | null, parentPackage: BOMItemTreeNode | null) {
    for (const child of children) {
      if (child.node_type === 'subsystem') {
        const subName = child.name || child.code || '默认分组'
        if (!subsystemGroups[subName]) {
          subsystemGroups[subName] = { name: subName, items: [] }
        }
        walkChildren(child.children || [], subName, null)
      } else if (child.node_type === 'item' || child.node_type === 'part') {
        if (child.is_virtual && child.is_auxiliary && child.children && child.children.length > 0) {
          if (parentSubsystem) {
            if (!subsystemGroups[parentSubsystem]) {
              subsystemGroups[parentSubsystem] = { name: parentSubsystem, items: [] }
            }
            subsystemGroups[parentSubsystem].items.push(child)
          }
        } else {
          const groupName = parentPackage
            ? `__pkg__${parentPackage.id}`
            : (parentSubsystem || child.material_type || '物料清单')
          if (!subsystemGroups[groupName]) {
            subsystemGroups[groupName] = { name: groupName, items: [] }
          }
          if (parentPackage) {
            subsystemGroups[groupName]._parentPkg = parentPackage
            subsystemGroups[groupName]._parentSubsystem = parentSubsystem
          }
          subsystemGroups[groupName].items.push(child)
          if (child.children && child.children.length > 0 && !(child.is_virtual && child.is_auxiliary)) {
            walkChildren(child.children, parentSubsystem, parentPackage)
          }
        }
      }
    }
  }

  function walkTree(node: BOMItemTreeNode, parentSubsystem: string | null) {
    const children = node.children || []
    if (node.node_type === 'subsystem') {
      const subName = node.name || node.code || '默认分组'
      if (!subsystemGroups[subName]) {
        subsystemGroups[subName] = { name: subName, items: [] }
      }
      walkChildren(children, subName, null)
    } else if (node.node_type === 'item' || node.node_type === 'part') {
      if (node.is_virtual && node.is_auxiliary && node.children && node.children.length > 0) {
        if (parentSubsystem) {
          if (!subsystemGroups[parentSubsystem]) {
            subsystemGroups[parentSubsystem] = { name: parentSubsystem, items: [] }
          }
          subsystemGroups[parentSubsystem].items.push(node)
          walkChildren(node.children, parentSubsystem, node)
        }
      } else {
        let groupName: string = parentSubsystem || (node as any).subsystem_name || (node as any).subsystem || node.material_type || '物料清单'
        if (!subsystemGroups[groupName]) {
          subsystemGroups[groupName] = { name: groupName, items: [] }
        }
        subsystemGroups[groupName].items.push(node)
        walkChildren(children, parentSubsystem, null)
      }
    } else if (node.node_type === 'root') {
      walkChildren(children, null, null)
    }
  }

  walkTree(itemTree, null)

  const groupNames = Object.keys(subsystemGroups)
  if (groupNames.length === 0) {
    return buildDefaultGraphData()
  }

  let subIdx = 0
  const subNodeMap: Record<string, string> = {}
  for (const groupName of groupNames) {
    if (groupName.startsWith('__pkg__')) continue
    const group = subsystemGroups[groupName]
    const subId = `${bomId}-sub-${subIdx}`
    subNodeMap[groupName] = subId
    result.nodes.push({
      id: subId,
      name: group.name,
      level: 'subsystem',
      item_count: group.items.length,
      code: `SYS-${String(subIdx + 1).padStart(2, '0')}`,
    })
    result.edges.push({ from: bomId, to: subId })
    subIdx++
  }

  for (const groupName of groupNames) {
    const group = subsystemGroups[groupName]

    if (groupName.startsWith('__pkg__')) {
      const pkg = group._parentPkg
      const parentSubName = group._parentSubsystem
      if (!pkg || !parentSubName) continue
      const pkgNodeId = `${bomId}-pkg-${pkg.id}`
      const parentSubId = subNodeMap[parentSubName]
      if (!parentSubId) continue

      const alreadyHasPkg = result.nodes.some(n => n.id === pkgNodeId)
      if (!alreadyHasPkg) {
        result.nodes.push({
          id: pkgNodeId,
          name: pkg.name || '辅材包',
          level: 'package',
          item_count: (pkg.children?.length || group.items.length),
          code: pkg.code || 'AUX-PKG',
          meta: {
            quantity: pkg.quantity || 1,
            unit: pkg.unit || '套',
            spec: pkg.spec || '',
            material_type: pkg.material_type || '辅料包',
            is_key_part: false,
            is_critical: false,
            make_or_buy: pkg.make_or_buy || 'buy',
            position_no: pkg.position_no || '',
            process_stage: pkg.process_stage || '',
            scrap_rate: pkg.scrap_rate || 0,
            lead_time_days: pkg.lead_time_days || 0,
            is_virtual: true,
            is_auxiliary: true,
            remark: pkg.remark || '',
          },
        })
        result.edges.push({ from: parentSubId, to: pkgNodeId })
      }

      group.items.forEach((item, i) => {
        const itemId = `${bomId}-part-${pkg.id}-${i}`
        result.nodes.push({
          id: itemId,
          name: item.name || item.code || `小件 ${i + 1}`,
          level: 'part',
          code: item.code || '',
          meta: {
            quantity: item.quantity || 1,
            unit: item.unit || '件',
            spec: item.spec || '',
            material_type: item.material_type || '',
            is_key_part: item.is_key_part || false,
            is_critical: item.is_critical || false,
            make_or_buy: item.make_or_buy || '',
            position_no: item.position_no || '',
            process_stage: item.process_stage || '',
            scrap_rate: item.scrap_rate || 0,
            lead_time_days: item.lead_time_days || 0,
            is_virtual: false,
            is_auxiliary: item.is_auxiliary || false,
            remark: item.remark || '',
          },
        })
        result.edges.push({ from: pkgNodeId, to: itemId })
      })
    } else {
      const subId = subNodeMap[groupName]
      if (!subId) continue

      group.items.forEach((item, i) => {
        if (item.is_virtual && item.is_auxiliary) {
          const pkgNodeId = `${bomId}-pkg-${item.id}`
          const alreadyHasPkg = result.nodes.some(n => n.id === pkgNodeId)
          if (!alreadyHasPkg) {
            result.nodes.push({
              id: pkgNodeId,
              name: item.name || '辅材包',
              level: 'package',
              item_count: item.children?.length || 0,
              code: item.code || 'AUX-PKG',
              meta: {
                quantity: item.quantity || 1,
                unit: item.unit || '套',
                spec: item.spec || '',
                material_type: item.material_type || '辅料包',
                is_key_part: false,
                is_critical: false,
                make_or_buy: item.make_or_buy || 'buy',
                position_no: item.position_no || '',
                process_stage: item.process_stage || '',
                scrap_rate: item.scrap_rate || 0,
                lead_time_days: item.lead_time_days || 0,
                is_virtual: true,
                is_auxiliary: true,
                remark: item.remark || '',
              },
            })
            result.edges.push({ from: subId, to: pkgNodeId })
          }
          (item.children || []).forEach((part, pi) => {
            const partId = `${bomId}-part-${item.id}-${pi}`
            if (result.nodes.some(n => n.id === partId)) return
            result.nodes.push({
              id: partId,
              name: part.name || part.code || `小件 ${pi + 1}`,
              level: 'part',
              code: part.code || '',
              meta: {
                quantity: part.quantity || 1,
                unit: part.unit || '件',
                spec: part.spec || '',
                material_type: part.material_type || '',
                is_key_part: part.is_key_part || false,
                is_critical: part.is_critical || false,
                make_or_buy: part.make_or_buy || '',
                position_no: part.position_no || '',
                process_stage: part.process_stage || '',
                scrap_rate: part.scrap_rate || 0,
                lead_time_days: part.lead_time_days || 0,
                is_virtual: false,
                is_auxiliary: part.is_auxiliary || false,
                remark: part.remark || '',
              },
            })
            result.edges.push({ from: pkgNodeId, to: partId })
          })
        } else {
          const itemId = `${bomId}-item-${groupName}-${i}`
          result.nodes.push({
            id: itemId,
            name: item.name || item.code || `物料 ${i + 1}`,
            level: 'item',
            code: item.code || '',
            meta: {
              quantity: item.quantity || 1,
              unit: item.unit || '件',
              spec: item.spec || '',
              material_type: item.material_type || '',
              is_key_part: item.is_key_part || false,
              is_critical: item.is_critical || false,
              make_or_buy: item.make_or_buy || '',
              position_no: item.position_no || '',
              process_stage: item.process_stage || '',
              scrap_rate: item.scrap_rate || 0,
              lead_time_days: item.lead_time_days || 0,
              is_virtual: item.is_virtual || false,
              is_auxiliary: item.is_auxiliary || false,
              remark: item.remark || '',
            },
          })
          result.edges.push({ from: subId, to: itemId })
        }
      })
    }
    subIdx++
  }

  return result
}

function buildGraphFromExpandedData(expandData: any): { nodes: any[]; edges: any[] } {
  const result = { nodes: [] as any[], edges: [] as any[] }
  const bomId = store.currentBomId || 'current-bom'
  const bomNo = store.currentBomNode?.bom?.bom_no || '当前 BOM'

  result.nodes.push({
    id: bomId,
    name: bomNo,
    level: 'bom',
    item_count: 0,
    code: store.currentBomNode?.bom?.version ? `v${store.currentBomNode.bom.version}` : '',
  })

  const items: any[] = expandData?.items || (Array.isArray(expandData) ? expandData : [])
  const subsystemGroups: Record<string, any[]> = {}

  for (const item of items) {
    const sub = item.subsystem_name || item.subsystem || (item.category ? String(item.category) : '默认分组')
    if (!subsystemGroups[sub]) subsystemGroups[sub] = []
    subsystemGroups[sub].push(item)
  }

  let subIdx = 0
  for (const [subName, subItems] of Object.entries(subsystemGroups)) {
    const subId = `${bomId}-sub-${subIdx}`
    result.nodes.push({
      id: subId,
      name: subName,
      level: 'subsystem',
      item_count: subItems.length,
      code: `SYS-${String(subIdx + 1).padStart(2, '0')}`,
    })
    result.edges.push({ from: bomId, to: subId })

    subItems.forEach((item: any, i: number) => {
      const itemId = `${bomId}-item-${subIdx}-${i}`
      result.nodes.push({
        id: itemId,
        name: item.material_name || item.name || item.material_no || `物料 ${i + 1}`,
        level: 'item',
        code: item.material_no || item.code || '',
        meta: {
          quantity: item.quantity || item.qty || 1,
          unit: item.unit || '件',
          spec: item.spec || '',
          material_type: item.material_type || item.materialType || '',
          make_or_buy: item.make_or_buy || item.makeOrBuy || '',
          is_key_part: item.is_key_part || item.isKeyPart || false,
          is_critical: item.is_critical || item.isCritical || false,
        },
      })
      result.edges.push({ from: subId, to: itemId })
    })
    subIdx++
  }

  result.nodes[0].item_count = items.length
  return result
}

function buildG6Data(): { nodes: any[]; edges: any[] } {
  if (!rawGraphData.value) return { nodes: [], edges: [] }
  const dark = isDarkTheme()
  const edgeColor = dark ? 'rgba(165,180,252,0.9)' : 'rgba(99,102,241,0.9)'
  const edgeArrowColor = dark ? 'rgba(165,180,252,0.9)' : '#4f46e5'
  const nodeShadowColor = dark ? 'rgba(0,0,0,0.4)' : 'rgba(0,0,0,0.08)'
  const nodes = rawGraphData.value.nodes.map((n: any) => {
    const isHead = n.level === 'bom'
    const isSub = n.level === 'subsystem'
    const isPkg = n.level === 'package'
    const isPart = n.level === 'part'
    const colors = isPkg
      ? { fill: '#fef3c7', fillSolid: '#f59e0b', stroke: '#d97706', text: '#92400e' }
      : getLevelColors(isPart ? 'item' : n.level)
    const meta = n.meta || {}
    const quantity = meta.quantity || n.quantity
    const unit = meta.unit || n.unit || '件'
    const materialType = meta.material_type || n.material_type
    const makeOrBuy = meta.make_or_buy || n.make_or_buy
    const spec = meta.spec || n.spec
    const isVirtual = meta.is_virtual || n.is_virtual
    const isAux = meta.is_auxiliary || n.is_auxiliary

    let size: [number, number]
    if (isHead) size = [240, 80]
    else if (isSub) size = [200, 64]
    else if (isPkg) size = [190, 62]
    else if (isPart) size = [160, 52]
    else size = [180, 58]

    const subLabel = isHead
      ? `${n.item_count || 0} 个子项`
      : isSub
        ? `${n.item_count || 0} 项物料`
        : isPkg
          ? `📦 ${n.item_count || 0} 项小件`
          : isPart
            ? (materialType ? materialType : (quantity ? `${quantity} ${unit}` : ''))
            : materialType
              ? (makeOrBuy === '自制' ? `自制 · ${materialType}` : materialType)
              : spec
                ? spec
                : quantity ? `${quantity} ${unit}` : ''

    const nodeFill = isHead
      ? colors.fillSolid
      : isSub
        ? (dark ? '#0f2e23' : '#ecfdf5')
        : isPkg
          ? (dark ? '#292524' : '#fef3c7')
          : isPart
            ? (dark ? '#1e293b' : '#f8fafc')
            : (dark ? '#1e293b' : '#ffffff')
    const nodeStroke = isHead
      ? colors.stroke
      : isSub
        ? colors.fillSolid
        : isPkg
          ? '#f59e0b'
          : isPart
            ? (dark ? '#475569' : '#cbd5e1')
            : colors.stroke
    const labelColor = isHead
      ? '#ffffff'
      : isSub
        ? (dark ? '#a7f3d0' : '#065f46')
        : isPkg
          ? (dark ? '#fde68a' : '#92400e')
          : isPart
            ? (dark ? 'rgba(255,255,255,0.75)' : '#64748b')
            : (dark ? 'rgba(255,255,255,0.95)' : '#1e293b')

    return {
      id: n.id,
      data: { code: n.code, name: n.name, level: n.level, colors, isVirtual, isAux, ...meta },
      style: {
        fill: nodeFill,
        stroke: nodeStroke,
        lineWidth: isHead ? 0 : (isPkg ? 2.5 : (isPart ? 1.5 : 2)),
        lineDash: isPkg ? [4, 3] : undefined,
        radius: isHead ? 14 : isSub ? 12 : (isPkg ? 12 : (isPart ? 8 : 10)),
        size,
        labelText: (isPkg ? '📦 ' : '') + (n.name || n.code || n.id.slice(0, 8)),
        labelFill: labelColor,
        labelOpacity: 1,
        labelFontSize: isHead ? 14 : isSub ? 13 : (isPkg ? 12 : (isPart ? 11 : 12)),
        labelFontWeight: isPkg ? 700 : 600,
        labelPlacement: 'center',
        labelTextBaseline: 'middle',
        labelWordWrap: true,
        labelMaxWidth: (isHead ? 200 : isSub ? 160 : (isPkg ? 150 : (isPart ? 120 : 140))),
        shadowColor: isHead ? colors.fillSolid + '80' : (isPkg ? 'rgba(245,158,11,0.25)' : nodeShadowColor),
        shadowBlur: isHead ? 20 : isSub ? 12 : (isPkg ? 14 : (isPart ? 4 : 8)),
        shadowOffsetX: 0,
        shadowOffsetY: isHead ? 6 : isSub ? 4 : (isPkg ? 5 : 3),
        cursor: 'pointer',
        textShadowColor: dark ? 'rgba(0,0,0,0.8)' : 'transparent',
        textShadowBlur: dark ? 4 : 0,
        textShadowOffsetX: 0,
        textShadowOffsetY: dark ? 1 : 0,
        badges: subLabel
          ? [{
              text: subLabel,
              fill: isPkg
                ? (dark ? 'rgba(120,53,15,0.9)' : 'rgba(255,255,255,0.95)')
                : (dark ? 'rgba(15,23,42,0.85)' : 'rgba(255,255,255,0.95)'),
              fontColor: isPkg
                ? (dark ? '#fde68a' : '#92400e')
                : (dark ? 'rgba(255,255,255,0.85)' : '#475569'),
              fontSize: isPkg ? 10 : 10,
              radius: 4,
              padding: [3, 8],
              placement: 'bottom',
              offsetY: 2,
            }]
          : [],
      },
    }
  })
  const edges = rawGraphData.value.edges.map((e: any, i: number) => ({
    id: `edge-${i}`,
    source: e.from,
    target: e.to,
    style: {
      stroke: edgeColor,
      lineWidth: 1.8,
      endArrow: true,
      endArrowType: 'triangle',
      endArrowSize: 8,
      endArrowFill: edgeArrowColor,
      endArrowStroke: edgeArrowColor,
      strokeOpacity: 0.75,
    },
  }))
  return { nodes, edges }
}

async function renderGraph() {
  if (!graph || !containerEl.value) return
  try {
    const { nodes, edges } = buildG6Data()
    if (nodes.length === 0) {
      graphRendered.value = false
      return
    }
    graph.setData({ nodes: nodes as any, edges: edges as any })
    await graph.render()
    requestAnimationFrame(() => {
      setTimeout(() => {
        if (graph) graph.fitView({ direction: 'both' }, { duration: 300 })
      }, 200)
    })
    graphRendered.value = true
    errorMsg.value = null
  } catch (e: any) {
    console.error('[DecomposeView] render failed:', e)
    errorMsg.value = e?.message || '图形渲染失败'
    graphRendered.value = false
  }
}

function initGraph() {
  if (!containerEl.value) return
  const { clientWidth, clientHeight } = containerEl.value
  if (clientWidth === 0 || clientHeight === 0) return

  if (initRetryTimer) {
    clearTimeout(initRetryTimer)
    initRetryTimer = null
  }

  try {
    const dark = isDarkTheme()
    const edgeColor = dark ? 'rgba(165,180,252,0.9)' : 'rgba(99,102,241,0.9)'
    const edgeArrowColor = dark ? 'rgba(165,180,252,0.9)' : '#4f46e5'
    const highlightColor = dark ? '#a5b4fc' : '#4f46e5'

    if (graph) {
      graph.destroy()
      graph = null
    }

    graph = new Graph({
      container: containerEl.value,
      width: clientWidth,
      height: clientHeight,
      autoFit: 'center',
      padding: [40, 40, 40, 40],
      background: 'transparent',
      theme: 'dark',
      layout: {
        type: 'dagre',
        rankdir: 'LR',
        nodesep: 40,
        ranksep: 100,
      } as any,
      node: {
        type: 'rect',
        state: {
          hover: {
            lineWidth: 2.5,
            shadowColor: 'rgba(99,102,241,0.25)',
            shadowBlur: 20,
            cursor: 'pointer',
          },
          selected: {
            lineWidth: 3,
            shadowColor: 'rgba(99,102,241,0.4)',
            shadowBlur: 24,
            shadowOffsetY: 6,
          },
        },
      },
      edge: {
        type: 'cubic-horizontal',
        style: {
          stroke: edgeColor,
          lineWidth: 1.8,
          endArrow: true,
          endArrowType: 'triangle',
          endArrowSize: 8,
          endArrowFill: edgeArrowColor,
          endArrowStroke: edgeArrowColor,
          strokeOpacity: 0.75,
          lineAppendWidth: 8,
        },
        state: {
          highlight: {
            stroke: highlightColor,
            lineWidth: 2.2,
            endArrowFill: highlightColor,
            endArrowStroke: highlightColor,
            strokeOpacity: 1,
          },
        },
      },
      behaviors: ['drag-canvas', 'zoom-canvas', 'drag-element'],
      plugins: [],
      animation: false,
    })

    graph.on('afterlayout', () => {
      requestAnimationFrame(() => {
        setTimeout(() => {
          if (graph) graph.fitView({ direction: 'both' }, { duration: 250 })
        }, 80)
      })
    })

    graph.on('node:click', (evt: any) => {
      const id = evt?.target?.id || evt?.nodeId
      if (id && graph) {
        const allNodes = graph.getData()?.nodes || []
        const stateMap: Record<string, string[]> = {}
        for (const n of allNodes) {
          stateMap[n.id] = n.id === id ? ['selected'] : []
        }
        graph.setElementState(stateMap)
      }
    })
    graph.on('node:dblclick', (evt: any) => {
      const id = evt?.target?.id || evt?.nodeId
      if (id && graph) {
        const nodeData = graph.getNodeData(id)
        const level = (nodeData?.level as string) || ''
        detailNodeData.value = {
          ...nodeData?.data,
          levelLabel: levelLabel[level] || '',
          colors: nodeData?.colors || {},
        }
        detailModalVisible.value = true
      }
    })
    graph.on('node:mouseenter', (evt: any) => {
      const id = evt?.target?.id || evt?.nodeId
      if (id && graph) graph.setElementState(id, ['hover'])
    })
    graph.on('node:mouseleave', (evt: any) => {
      const id = evt?.target?.id || evt?.nodeId
      if (id && graph) graph.setElementState(id, [])
    })
    errorMsg.value = null
    graphRendered.value = false
    if (rawGraphData.value && rawGraphData.value.nodes.length > 0) {
      nextTick(() => { renderGraph() })
    }
  } catch (e: any) {
    console.error('[DecomposeView] init failed:', e)
    errorMsg.value = e?.message || '图形初始化失败'
    graphRendered.value = false
  }
}

function handleResize() {
  if (!graph || !containerEl.value) return
  const { clientWidth, clientHeight } = containerEl.value
  if (clientWidth > 0 && clientHeight > 0) {
    try {
      graph.resize(clientWidth, clientHeight)
      graph.fitView({ direction: 'both' }, { duration: 200 })
    } catch (_) {}
  }
}

async function refresh() {
  await loadCanvasGraph()
}

const IconDecompose = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '6', cy: '6', r: '3' }),
  h('circle', { cx: '18', cy: '6', r: '3' }),
  h('circle', { cx: '12', cy: '18', r: '3' }),
  h('line', { x1: '6', y1: '9', x2: '12', y2: '15' }),
  h('line', { x1: '18', y1: '9', x2: '12', y2: '15' }),
])

const IconBatch = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '3', y: '8', width: '18', height: '12', rx: '2' }),
  h('path', { d: 'M7 8V5a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v3' }),
  h('path', { d: 'M12 12v4M10 14h4' }),
])

const IconProduct = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('polyline', { points: '3.3 7 12 12 20.7 7' }),
])

onMounted(async () => {
  await nextTick()
  resizeObserver = new ResizeObserver(() => handleResize())
  if (containerEl.value) {
    resizeObserver.observe(containerEl.value)
  }
  setTimeout(() => {
    ensureGraphInitialized()
    refresh()
  }, 200)
})

onBeforeUnmount(() => {
  if (initRetryTimer) {
    clearTimeout(initRetryTimer)
    initRetryTimer = null
  }
  resizeObserver?.disconnect()
  resizeObserver = null
  if (graph) {
    graph.destroy()
    graph = null
  }
})

watch(
  () => [store.currentBomId, store.viewMode],
  async ([newBomId, newViewMode], [oldBomId]) => {
    if (newViewMode !== 'decompose') return
    const bomIdChanged = newBomId !== oldBomId
    if (bomIdChanged) {
      if (graph) {
        graph.destroy()
        graph = null
      }
      rawGraphData.value = null
      graphRendered.value = false
    }
    await nextTick()
    if (containerEl.value && resizeObserver) {
      resizeObserver.observe(containerEl.value)
    }
    if (bomIdChanged || !graphRendered.value) {
      await refresh()
    }
  },
  { deep: false },
)

watch(
  () => store.bomItemTree,
  async () => {
    if (store.currentBomId && store.viewMode === 'decompose') {
      await nextTick()
      await refresh()
    }
  },
  { deep: false },
)

function triggerDecompose(targetLevel: 'batch' | 'product') {
  if (!currentNode.value) return
  decomposeModalVisible.value = true
  decomposeProgress.value = 0
  decomposeStatus.value = `开始拆解为${levelLabel[targetLevel]}...`
  
  const steps = [
    { progress: 20, status: '验证源 BOM 数据...' },
    { progress: 40, status: '生成目标层级结构...' },
    { progress: 60, status: '复制物料项数据...' },
    { progress: 80, status: '更新关联关系...' },
    { progress: 100, status: '拆解完成!' },
  ]
  
  let stepIdx = 0
  const interval = setInterval(() => {
    if (stepIdx < steps.length) {
      decomposeProgress.value = steps[stepIdx].progress
      decomposeStatus.value = steps[stepIdx].status
      stepIdx++
    } else {
      clearInterval(interval)
      setTimeout(() => {
        emit('decompose', currentNode.value!, targetLevel)
        decomposeModalVisible.value = false
      }, 500)
    }
  }, 400)
}

async function playExpandAnimation() {
  if (!graph || !rawGraphData.value || isAnimating.value) return
  isAnimating.value = true
  const currentGraph = graph
  
  const { nodes, edges } = buildG6Data()
  const nodeCount = nodes.length
  
  currentGraph.setData({ nodes: [], edges: [] } as any)
  await currentGraph.render()
  
  let count = 0
  const interval = setInterval(async () => {
    if (count < nodeCount) {
      const newNodes = nodes.slice(0, count + 1)
      const connectedEdges = edges.filter(e => 
        newNodes.some(n => n.id === e.source) &&
        newNodes.some(n => n.id === e.target)
      )
      currentGraph.setData({ nodes: newNodes, edges: connectedEdges } as any)
      await currentGraph.render()
      count++
    } else {
      clearInterval(interval)
      isAnimating.value = false
      currentGraph.fitView({ when: 'always', direction: 'both' }, { duration: 300 })
    }
  }, 80)
}

function playCollapseAnimation() {
  if (!graph || !rawGraphData.value || isAnimating.value) return
  isAnimating.value = true
  const currentGraph = graph
  
  const { nodes, edges } = buildG6Data()
  let count = nodes.length
  
  const interval = setInterval(async () => {
    if (count > 0) {
      const newNodes = nodes.slice(0, count)
      const connectedEdges = edges.filter(e => 
        newNodes.some(n => n.id === e.source) &&
        newNodes.some(n => n.id === e.target)
      )
      currentGraph.setData({ nodes: newNodes, edges: connectedEdges } as any)
      await currentGraph.render()
      count--
    } else {
      clearInterval(interval)
      isAnimating.value = false
    }
  }, 60)
}

watch(() => store.crossViewSelectedNodeId, async (newId) => {
  if (graph && newId && store.viewMode === 'decompose') {
    await refresh()
  }
})

const showContent = computed(() => {
  return !errorMsg.value && rawGraphData.value && rawGraphData.value.nodes.length > 0 && !loading.value && graphRendered.value
})

const showLoading = computed(() => {
  return loading.value && !graphRendered.value
})

const showEmpty = computed(() => {
  return !currentNode.value || (!loading.value && !errorMsg.value && (!rawGraphData.value || rawGraphData.value.nodes.length === 0))
})

const showError = computed(() => !!errorMsg.value && !loading.value)
</script>

<template>
  <div class="decompose-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="16" style="margin-right:6px;vertical-align:-2px;color:#6366f1"><IconDecompose /></NIcon>
        BOM 拆解视图
      </span>
      <div class="header-right">
        <NSpace :size="8">
          <NTag v-if="currentNode" size="small" :bordered="false" type="info">
            {{ levelLabel[currentNode.level] || currentNode.level }} · {{ currentNode.bom.bom_no }}
          </NTag>
          <NTag size="small" :bordered="false" type="success">{{ rawGraphData?.nodes.length || 0 }} 节点</NTag>
          <NTag size="small" :bordered="false" type="warning">{{ rawGraphData?.edges.length || 0 }} 连线</NTag>
          <NSpace :size="4">
            <NButton 
              size="tiny" 
              type="default" 
              quaternary 
              @click="playExpandAnimation"
              :disabled="isAnimating || !rawGraphData?.nodes.length"
            >
              <template #icon>
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0zM10 7v4h4" />
                </svg>
              </template>
              展开动画
            </NButton>
            <NButton 
              size="tiny" 
              type="default" 
              quaternary 
              @click="playCollapseAnimation"
              :disabled="isAnimating || !rawGraphData?.nodes.length"
            >
              <template #icon>
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M3 3l6 6m-2-5a7 7 0 1014 0 7 7 0 00-14 0zM14 7v4h4" />
                </svg>
              </template>
              收起动画
            </NButton>
          </NSpace>
          <div v-if="decomposeTargets.length" class="decompose-actions">
            <NButton
              v-for="target in decomposeTargets"
              :key="target.level"
              type="primary"
              size="small"
              @click="triggerDecompose(target.level)"
            >
              <template #icon>
                <NIcon size="13"><IconBatch v-if="target.level === 'batch'" /><IconProduct v-else /></NIcon>
              </template>
              拆解为 {{ target.label }}
            </NButton>
          </div>
        </NSpace>
      </div>
    </div>

    <div class="view-legend">
      <NSpace :size="14" class="legend-items">
        <span class="legend-item">
          <span class="legend-dot" style="background:linear-gradient(135deg,#818cf8,#4f46e5)" />
          BOM 头
        </span>
        <span class="legend-item">
          <span class="legend-dot" style="background:linear-gradient(135deg,#34d399,#059669)" />
          子系统
        </span>
        <span class="legend-item">
          <span class="legend-dot" style="background:linear-gradient(135deg,#fbbf24,#d97706)" />
          物料项
        </span>
      </NSpace>
      <span class="hint">拖拽平移 · 滚轮缩放 · 拖动节点 · 点击选中 · 双击查看详情</span>
    </div>

    <div class="view-body">
      <div v-if="showLoading" class="state-overlay">
        <ViewState :loading="true" :empty="false" :error="null" loading-text="拆解图加载中..." />
      </div>
      <div v-else-if="showError" class="state-overlay">
        <ViewState :error="errorMsg" :loading="false" :empty="false" @retry="refresh" />
      </div>
      <div v-else-if="showEmpty" class="state-overlay">
        <ViewState
          :empty="true"
          :loading="false"
          :error="null"
          :empty-description="currentNode ? `当前 BOM (${currentNode.bom.bom_no}) 暂无拆解数据` : '请先选择要拆解的 BOM 节点'"
        />
      </div>
      <div ref="containerEl" class="graph-canvas" :class="{ 'canvas-hidden': !showContent }" />
    </div>

    <NModal v-model:show="detailModalVisible" preset="card" title="节点详情" style="width: 460px">
      <NDescriptions :column="2" bordered size="small">
        <NDescriptionsItem label="名称">{{ detailNodeData.name }}</NDescriptionsItem>
        <NDescriptionsItem label="层级">
          <NTag :color="detailNodeData.colors?.fillSolid || '#6366f1'" round>{{ detailNodeData.levelLabel }}</NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="编码">{{ detailNodeData.code || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="数量">{{ detailNodeData.quantity || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="单位">{{ detailNodeData.unit || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="物料类型">{{ detailNodeData.material_type || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="规格" :span="2">{{ detailNodeData.spec || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="制作方式">
          <NTag v-if="detailNodeData.make_or_buy" :type="detailNodeData.make_or_buy === '自制' ? 'success' : 'warning'" size="small" round>
            {{ detailNodeData.make_or_buy }}
          </NTag>
          <span v-else>-</span>
        </NDescriptionsItem>
        <NDescriptionsItem label="位号">{{ detailNodeData.position_no || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="工艺阶段" :span="2">{{ detailNodeData.process_stage || '-' }}</NDescriptionsItem>
        <NDescriptionsItem v-if="detailNodeData.is_key_part || detailNodeData.is_critical" label="标识" :span="2">
          <NSpace :size="4">
            <NTag v-if="detailNodeData.is_key_part" type="error" size="small" round>关键件</NTag>
            <NTag v-if="detailNodeData.is_critical" type="warning" size="small" round>重要件</NTag>
          </NSpace>
        </NDescriptionsItem>
      </NDescriptions>
      <div style="margin-top: 16px; display: flex; justify-content: flex-end">
        <NButton size="small" @click="detailModalVisible = false">关闭</NButton>
      </div>
    </NModal>

    <NModal v-model:show="decomposeModalVisible" preset="card" title="BOM 拆解进度" style="width: 400px" :closable="false">
      <div style="text-align: center; padding: 20px 0">
        <div class="decompose-icon">
          <svg viewBox="0 0 24 24" width="48" height="48" fill="none" stroke="#6366f1" stroke-width="1.5">
            <circle cx="6" cy="6" r="3" />
            <circle cx="18" cy="6" r="3" />
            <circle cx="12" cy="18" r="3" />
            <line x1="6" y1="9" x2="12" y2="15" />
            <line x1="18" y1="9" x2="12" y2="15" />
          </svg>
        </div>
        <div class="decompose-status-text">
          {{ decomposeStatus }}
        </div>
        <NProgress 
          :percentage="decomposeProgress" 
          :show-indicator="true"
          status="success"
          style="margin-top: 24px"
        />
      </div>
    </NModal>
  </div>
</template>

<style scoped>
.decompose-view {
  flex: 1 1 auto;
  height: 0;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-base);
  overflow: hidden;
}

.view-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  gap: 12px;
  flex-wrap: wrap;
}

.view-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.decompose-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.view-legend {
  display: flex;
  align-items: center;
  padding: 8px 16px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  font-size: 12px;
  gap: 14px;
  color: var(--text-secondary);
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-weight: 500;
  white-space: nowrap;
  color: var(--text-secondary);
}

.legend-dot {
  width: 12px;
  height: 12px;
  border-radius: 4px;
  flex-shrink: 0;
}

.hint {
  margin-left: auto;
  color: var(--text-tertiary);
  font-size: 12px;
  font-weight: 500;
  opacity: 1;
  white-space: nowrap;
}

.view-body {
  flex: 1 1 auto;
  min-height: 0;
  position: relative;
  overflow: hidden;
}

.state-overlay {
  position: absolute;
  inset: 0;
  z-index: 10;
  display: flex;
  flex-direction: column;
  background: var(--canvas-bg);
}

.state-overlay :deep(.n-spin-container),
.state-overlay :deep(.n-spin-content),
.state-overlay :deep(.n-empty) {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-height: 0;
  align-items: center;
  justify-content: center;
}

.graph-canvas {
  flex: 1 1 auto;
  width: 100%;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  background: var(--canvas-bg);
  position: absolute;
  inset: 0;
}

.graph-canvas.canvas-hidden {
  visibility: hidden;
  pointer-events: none;
}

.decompose-icon {
  animation: decompose-spin 2s linear infinite;
}

.decompose-status-text {
  margin-top: 20px;
  font-size: 14px;
  color: var(--text-secondary);
}

@keyframes decompose-spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>

<style>
:root {
  --canvas-bg: linear-gradient(180deg, #0f172a 0%, #0c101c 50%, #0a0f1a 100%);
}

[data-theme="light"] {
  --canvas-bg: linear-gradient(180deg, #fafbfc 0%, #f8fafc 50%, #f1f5f9 100%);
}
</style>
