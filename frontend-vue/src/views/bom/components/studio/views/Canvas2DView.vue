<script setup lang="ts">
import { computed, h, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NTag, NSpace, NButton, NIcon, NModal, NForm, NFormItem, NInput, NInputNumber } from 'naive-ui'
import { useBomStudioStore } from '@/stores/bomStudio'
import type { BOMInfo, BOMItemTreeNode } from '@/stores/bomStudio'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'
import { formatStageKey } from '@/config/displayLabels'
import ViewState from '../components/ViewState.vue'

const store = useBomStudioStore()

const emit = defineEmits<{
  'select-bom': [bomId: string, level: 'project' | 'batch' | 'product']
}>()

const containerEl = ref<HTMLElement | null>(null)
const loading = computed(() => store.projectBOMTreeLoading)
const error = computed(() => store.projectBOMTreeError)

useAutoRefreshBomData('canvas2d-view', () => {
  expandedProductIds.value.clear()
  productItemTrees.value.clear()
  loadGraph()
  autoZoomToFit()
})

interface CanvasNode {
  id: string
  name: string
  displayName: string
  subLabel?: string
  code?: string
  bomNo: string
  level: 'project' | 'batch' | 'product' | 'subsystem' | 'component' | 'part'
  bomId: string
  itemCount: number
  subsystemCount: number
  keyItemCount?: number
  version?: string
  status?: string
  isActive?: boolean
  projectCode?: string
  projectName?: string
  batchLotNo?: string
  batchQuantity?: number
  batchUnit?: string
  batchStage?: string
  productCode?: string
  productName?: string
  productSpec?: string
  productUnit?: string
  remark?: string
  createdAt?: string
  meta?: any
  parentProductId?: string
  isExpanded?: boolean
  quantity?: number
  unit?: string
  isKeyPart?: boolean
  isCritical?: boolean
  nodeType?: string
  materialType?: string
  makeOrBuy?: string
  positionNo?: string
  processStage?: string
  scrapRate?: number
  leadTimeDays?: number
  hasChildren?: boolean
  nodeLevel?: number
  isVirtual?: boolean
  isAuxiliary?: boolean
}
interface CanvasEdge { from: string; to: string; level: 'project-batch' | 'batch-product' | 'product-component' }

const nodes = ref<CanvasNode[]>([])
const edges = ref<CanvasEdge[]>([])

const expandedProductIds = ref<Set<string>>(new Set())
const expandedItemIds = ref<Set<string>>(new Set())
const productItemTrees = ref<Map<string, BOMItemTreeNode>>(new Map())

const scale = ref(1)
  const offsetX = ref(60)
  const offsetY = ref(40)
  const dragging = ref(false)
  const dragStart = ref({ x: 0, y: 0, ox: 0, oy: 0 })
  let resizeObserver: ResizeObserver | null = null
  let resizeTimer: ReturnType<typeof setTimeout> | null = null
  const containerSize = ref({ width: 0, height: 0 })

  const positions = ref<Map<string, { x: number; y: number }>>(new Map())
  const nodeDrag = ref<{ id: string; dx: number; dy: number } | null>(null)
  const hoveredNodeId = ref<string | null>(null)
  const tooltipPosition = ref({ x: 0, y: 0 })
  const showGrid = ref(true)
  const snapToGrid = ref(true)

const showEditModal = ref(false)
const editingNode = ref<CanvasNode | null>(null)
const editForm = ref({ name: '', version: '', itemCount: 0 })

const NODE_W = 220
const NODE_H = 120
const COMPONENT_NODE_W = 180
const COL_GAP = 100
const ROW_GAP = 40

const levelConfig: Record<string, {
  fillStart: string
  fillEnd: string
  stroke: string
  label: string
  iconPaths: { d?: string; type?: string; points?: string; x1?: string; y1?: string; x2?: string; y2?: string; x?: string; y?: string; rx?: string; width?: string; height?: string; r?: string; points2?: string }[]
  glowColor: string
  nodeWidth?: number
  nodeHeight?: number
}> = {
  project: {
    fillStart: '#6366f1',
    fillEnd: '#4338ca',
    stroke: '#3730a3',
    label: '项目级',
    glowColor: 'rgba(99, 102, 241, 0.35)',
    iconPaths: [
      { d: 'M3 21h18', type: 'path' },
      { d: 'M5 21V7l7-4 7 4v14', type: 'path' },
      { d: 'M9 9h1M9 13h1M9 17h1M14 9h1M14 13h1M14 17h1', type: 'path' },
    ],
  },
  batch: {
    fillStart: '#10b981',
    fillEnd: '#047857',
    stroke: '#065f46',
    label: '批次级',
    glowColor: 'rgba(16, 185, 129, 0.35)',
    iconPaths: [
      { type: 'rect', x: '3', y: '8', width: '18', height: '12', rx: '2' },
      { type: 'path', d: 'M7 8V5a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v3' },
      { type: 'path', d: 'M12 12v4M10 14h4' },
    ],
  },
  product: {
    fillStart: '#f59e0b',
    fillEnd: '#b45309',
    stroke: '#92400e',
    label: '产品级',
    glowColor: 'rgba(245, 158, 11, 0.35)',
    iconPaths: [
      { type: 'path', d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' },
      { type: 'polyline', points: '3.27 6.96 12 12.01 20.73 6.96' },
      { type: 'line', x1: '12', y1: '22.08', x2: '12', y2: '12' },
    ],
  },
  subsystem: {
    fillStart: '#ec4899',
    fillEnd: '#be185d',
    stroke: '#9d174d',
    label: '子系统',
    glowColor: 'rgba(236, 72, 153, 0.35)',
    nodeWidth: 180,
    nodeHeight: 80,
    iconPaths: [
      { type: 'rect', x: '3', y: '3', width: '7', height: '7', rx: '1' },
      { type: 'rect', x: '14', y: '3', width: '7', height: '7', rx: '1' },
      { type: 'rect', x: '3', y: '14', width: '7', height: '7', rx: '1' },
      { type: 'rect', x: '14', y: '14', width: '7', height: '7', rx: '1' },
    ],
  },
  component: {
    fillStart: '#0ea5e9',
    fillEnd: '#0369a1',
    stroke: '#075985',
    label: '核心组件',
    glowColor: 'rgba(14, 165, 233, 0.35)',
    nodeWidth: 170,
    nodeHeight: 72,
    iconPaths: [
      { type: 'path', d: 'M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z' },
    ],
  },
  part: {
    fillStart: '#8b5cf6',
    fillEnd: '#6d28d9',
    stroke: '#5b21b6',
    label: '零件/物料',
    glowColor: 'rgba(139, 92, 246, 0.35)',
    nodeWidth: 160,
    nodeHeight: 64,
    iconPaths: [
      { type: 'circle', x: '12', y: '12', r: '3' },
      { type: 'path', d: 'M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83' },
    ],
  },
}

function getNodeDisplayName(bom: BOMInfo, level: string, fallbackProjectName?: string): string {
  if (level === 'product') {
    if ((bom as any).batch?.material_name) return (bom as any).batch.material_name
    if (bom.product?.name) return bom.product.name
    if (bom.project?.name) return bom.project.name
  }
  if (level === 'batch') {
    if (bom.batch?.lot_no) return `批次 ${bom.batch.lot_no}`
    if (bom.project?.name) return bom.project.name
  }
  if (level === 'project') {
    if (bom.project?.name) return bom.project.name
    if (fallbackProjectName) return fallbackProjectName
  }
  if (bom.product?.name) return bom.product.name
  if (bom.project?.name) return bom.project.name
  return bom.bom_no
}

function getNodeSubLabel(bom: BOMInfo, level: string): string {
  if (level === 'product') {
    const parts: string[] = []
    if (bom.project?.name) parts.push(bom.project.name)
    if (bom.batch?.lot_no) parts.push(`批次 ${bom.batch.lot_no}`)
    if (parts.length > 0) return parts.join(' · ')
    if (bom.product?.spec) return bom.product.spec
    return bom.remark || ''
  }
  if (level === 'batch') {
    const parts: string[] = []
    if (bom.project?.name) parts.push(bom.project.name)
    if (bom.batch?.current_stage && bom.batch.current_stage !== 'idle') {
      parts.push(formatStageKey(bom.batch.current_stage))
    }
    if (parts.length > 0) return parts.join(' · ')
    return bom.remark || ''
  }
  if (level === 'project') {
    const parts: string[] = []
    if (bom.project?.code) parts.push(bom.project.code)
    if (bom.project?.customer_name) parts.push(bom.project.customer_name)
    if (parts.length > 0) return parts.join(' · ')
    return bom.remark || ''
  }
  if (bom.product?.spec) return bom.product.spec
  if (bom.remark) return bom.remark
  return ''
}

function getNodeLevelFromItemType(nodeType: string): 'subsystem' | 'component' | 'part' {
  if (nodeType === 'subsystem') return 'subsystem'
  if (nodeType === 'item') return 'component'
  return 'part'
}

function addComponentNodes(
  itemNode: BOMItemTreeNode,
  parentCanvasId: string,
  parentProductBomId: string,
  newNodes: CanvasNode[],
  newEdges: CanvasEdge[],
  processedIds: Set<string>,
  isExpanded: boolean
) {
  if (processedIds.has(itemNode.id)) return
  processedIds.add(itemNode.id)

  const nodeLevel = getNodeLevelFromItemType(itemNode.node_type)

  const canvasNodeId = `canvas-item-${itemNode.id}`
  const displayName = itemNode.name || itemNode.code
  let subLabel = itemNode.spec || ''
  if (itemNode.is_virtual && itemNode.is_auxiliary) {
    subLabel = itemNode.spec || `含 ${itemNode.item_count || itemNode.children?.length || 0} 项小件`
  } else if (!subLabel && itemNode.node_type === 'subsystem') {
    subLabel = `${itemNode.item_count} 个组件`
  }
  const hasChildren = !!(itemNode.children && itemNode.children.length > 0)

  const canvasNode: CanvasNode = {
    id: canvasNodeId,
    bomId: itemNode.id,
    name: itemNode.code,
    displayName,
    subLabel,
    code: itemNode.code,
    bomNo: itemNode.code,
    level: nodeLevel,
    itemCount: itemNode.item_count || 0,
    subsystemCount: 0,
    quantity: itemNode.quantity,
    unit: itemNode.unit,
    isKeyPart: itemNode.is_key_part,
    isCritical: itemNode.is_critical,
    isVirtual: itemNode.is_virtual,
    isAuxiliary: itemNode.is_auxiliary,
    nodeType: itemNode.node_type,
    materialType: itemNode.material_type,
    makeOrBuy: itemNode.make_or_buy,
    positionNo: itemNode.position_no,
    processStage: itemNode.process_stage,
    scrapRate: itemNode.scrap_rate,
    leadTimeDays: itemNode.lead_time_days,
    parentProductId: parentProductBomId,
    status: 'active',
    hasChildren,
    nodeLevel: itemNode.level,
    isExpanded: hasChildren ? expandedItemIds.value.has(itemNode.id) : undefined,
    meta: itemNode,
    remark: itemNode.remark,
  }
  newNodes.push(canvasNode)
  newEdges.push({ from: parentCanvasId, to: canvasNodeId, level: 'product-component' })

  if (hasChildren && isExpanded) {
    expandedItemIds.value.add(itemNode.id)
    canvasNode.isExpanded = true
    for (const child of itemNode.children!) {
      addComponentNodes(child, canvasNodeId, parentProductBomId, newNodes, newEdges, processedIds, expandedItemIds.value.has(child.id))
    }
  }
}

function countKeyItems(tree: BOMItemTreeNode | undefined | null): number {
  if (!tree) return 0
  let count = tree.is_key_part ? 1 : 0
  tree.children?.forEach(c => { count += countKeyItems(c) })
  return count
}

function buildCanvasDataFromBOMTree() {
  const newNodes: CanvasNode[] = []
  const newEdges: CanvasEdge[] = []
  if (!store.projectBOMTree?.roots?.length) return { nodes: newNodes, edges: newEdges }

  const fallbackProjectName = store.projectBOMTree.project?.name
  const fallbackProjectCode = store.projectBOMTree.project?.code
  const processedItemIds = new Set<string>()

  for (const root of store.projectBOMTree.roots) {
    const projectItemTree = store.currentBomId === root.bom.id ? store.bomItemTree : null
    const projectNode: CanvasNode = {
      id: `canvas-${root.bom.id}`,
      bomId: root.bom.id,
      name: root.bom.bom_no,
      displayName: getNodeDisplayName(root.bom, 'project', fallbackProjectName),
      subLabel: getNodeSubLabel(root.bom, 'project'),
      bomNo: root.bom.bom_no,
      code: root.bom.version ? `v${root.bom.version}` : '',
      level: 'project',
      itemCount: root.item_count || 0,
      subsystemCount: root.subsystem_count || 0,
      keyItemCount: countKeyItems(projectItemTree),
      version: root.bom.version,
      status: root.bom.status,
      isActive: root.bom.is_active,
      projectCode: root.bom.project?.code || fallbackProjectCode,
      projectName: root.bom.project?.name || fallbackProjectName,
      remark: root.bom.remark,
      createdAt: root.bom.created_at,
      meta: root,
    }
    newNodes.push(projectNode)

    const batches = root.children || []
    for (const batch of batches) {
      const batchNode: CanvasNode = {
        id: `canvas-${batch.bom.id}`,
        bomId: batch.bom.id,
        name: batch.bom.bom_no,
        displayName: getNodeDisplayName(batch.bom, 'batch', fallbackProjectName),
        subLabel: getNodeSubLabel(batch.bom, 'batch'),
        bomNo: batch.bom.bom_no,
        code: batch.bom.version ? `v${batch.bom.version}` : '',
        level: 'batch',
        itemCount: batch.item_count || 0,
        subsystemCount: batch.subsystem_count || 0,
        version: batch.bom.version,
        status: batch.bom.status,
        isActive: batch.bom.is_active,
        projectCode: batch.bom.project?.code || fallbackProjectCode,
        projectName: batch.bom.project?.name || fallbackProjectName,
        batchLotNo: batch.bom.batch?.lot_no,
        batchQuantity: batch.bom.batch?.quantity,
        batchUnit: batch.bom.batch?.unit,
        batchStage: batch.bom.batch?.current_stage,
        productCode: batch.bom.product?.code,
        productName: batch.bom.product?.name,
        productSpec: batch.bom.product?.spec,
        remark: batch.bom.remark,
        createdAt: batch.bom.created_at,
        meta: batch,
      }
      newNodes.push(batchNode)
      newEdges.push({ from: projectNode.id, to: batchNode.id, level: 'project-batch' })

      const products = batch.children || []
      for (const product of products) {
        const isExpanded = expandedProductIds.value.has(product.bom.id)
        const productItemTree = productItemTrees.value.get(product.bom.id) || (store.currentBomId === product.bom.id ? store.bomItemTree : null)
        const productNode: CanvasNode = {
          id: `canvas-${product.bom.id}`,
          bomId: product.bom.id,
          name: product.bom.bom_no,
          displayName: getNodeDisplayName(product.bom, 'product', fallbackProjectName),
          subLabel: getNodeSubLabel(product.bom, 'product'),
          bomNo: product.bom.bom_no,
          code: product.bom.version ? `v${product.bom.version}` : '',
          level: 'product',
          itemCount: product.item_count || 0,
          subsystemCount: product.subsystem_count || 0,
          keyItemCount: countKeyItems(productItemTree),
          version: product.bom.version,
          status: product.bom.status,
          isActive: product.bom.is_active,
          isExpanded,
          projectCode: product.bom.project?.code || fallbackProjectCode,
          projectName: product.bom.project?.name || fallbackProjectName,
          batchLotNo: product.bom.batch?.lot_no,
          productCode: product.bom.product?.code,
          productName: product.bom.product?.name,
          productSpec: product.bom.product?.spec,
          productUnit: product.bom.product?.unit,
          remark: product.bom.remark,
          createdAt: product.bom.created_at,
          meta: product,
        }
        newNodes.push(productNode)
        newEdges.push({ from: batchNode.id, to: productNode.id, level: 'batch-product' })

        if (isExpanded) {
          const itemTree = productItemTrees.value.get(product.bom.id) || (store.currentBomId === product.bom.id ? store.bomItemTree : null)
          if (itemTree?.children?.length) {
            for (const childItem of itemTree.children) {
              addComponentNodes(childItem, productNode.id, product.bom.id, newNodes, newEdges, processedItemIds, true)
            }
          }
        }
      }
    }
  }

  return { nodes: newNodes, edges: newEdges }
}

function loadGraph() {
  const { nodes: n, edges: e } = buildCanvasDataFromBOMTree()
  nodes.value = n
  edges.value = e
  layoutNodes()
}

function autoZoomToFit() {
  nextTick(() => {
    setTimeout(() => {
      zoomToFit()
    }, 200)
  })
}

function updateContainerSize() {
  if (containerEl.value) {
    containerSize.value = {
      width: containerEl.value.clientWidth,
      height: containerEl.value.clientHeight
    }
  }
}

function debouncedZoomToFit() {
  if (resizeTimer) {
    clearTimeout(resizeTimer)
  }
  resizeTimer = setTimeout(() => {
    updateContainerSize()
    zoomToFit()
    resizeTimer = null
  }, 200)
}

function getNodeSize(node: CanvasNode): { w: number; h: number } {
  const cfg = levelConfig[node.level]
  return { w: cfg?.nodeWidth || NODE_W, h: cfg?.nodeHeight || NODE_H }
}

function getChildren(parentId: string): CanvasNode[] {
  return edges.value
    .filter(e => e.from === parentId)
    .map(e => nodes.value.find(n => n.id === e.to))
    .filter(Boolean) as CanvasNode[]
}

function layoutSubtree(node: CanvasNode, x: number, startY: number, map: Map<string, { x: number; y: number }>): number {
  const { w, h } = getNodeSize(node)
  const children = getChildren(node.id)

  if (children.length === 0) {
    map.set(node.id, { x, y: startY })
    return h
  }

  let childY = startY
  let totalChildHeight = 0
  const childX = x + w + COL_GAP
  const childHeights: number[] = []

  for (const child of children) {
    const childH = layoutSubtree(child, childX, childY, map)
    childHeights.push(childH)
    childY += childH + ROW_GAP
    totalChildHeight += childH
  }
  totalChildHeight += (children.length - 1) * ROW_GAP

  const nodeY = startY + totalChildHeight / 2 - h / 2
  map.set(node.id, { x, y: nodeY })
  return totalChildHeight
}

function layoutNodes() {
  const map = new Map<string, { x: number; y: number }>()
  const projectNodes = nodes.value.filter(n => n.level === 'project')

  let currentY = 0
  for (const pn of projectNodes) {
    const blockH = layoutSubtree(pn, 0, currentY, map)
    currentY += blockH + ROW_GAP * 2
  }

  for (const n of nodes.value) {
    if (!map.has(n.id)) {
      const { h } = getNodeSize(n)
      map.set(n.id, { x: 0, y: currentY })
      currentY += h + ROW_GAP
    }
  }

  positions.value = map
}

function getEdgePath(fromPos: { x: number; y: number }, toPos: { x: number; y: number }, _isHighlighted: boolean, fromNode: CanvasNode, toNode: CanvasNode) {
  const fromSize = getNodeSize(fromNode)
  const toSize = getNodeSize(toNode)
  const x1 = fromPos.x + fromSize.w
  const y1 = fromPos.y + fromSize.h / 2
  const x2 = toPos.x
  const y2 = toPos.y + toSize.h / 2
  const cpOffset = Math.min(Math.abs(x2 - x1) * 0.4, 80)
  return `M ${x1} ${y1} C ${x1 + cpOffset} ${y1}, ${x2 - cpOffset} ${y2}, ${x2} ${y2}`
}

const transform = computed(() => `translate(${offsetX.value}, ${offsetY.value}) scale(${scale.value})`)

function onWheel(e: WheelEvent) {
  e.preventDefault()
  const delta = e.deltaY > 0 ? 0.9 : 1.1
  scale.value = Math.max(0.3, Math.min(3, scale.value * delta))
}

function onCanvasMouseDown(e: MouseEvent) {
  if ((e.target as SVGElement).closest('.canvas-node-group')) return
  store.setSelectedNode(null)
  hoveredNodeId.value = null
  dragging.value = true
  dragStart.value = { x: e.clientX, y: e.clientY, ox: offsetX.value, oy: offsetY.value }
}

function onCanvasMouseMove(e: MouseEvent) {
  if (dragging.value) {
    offsetX.value = dragStart.value.ox + (e.clientX - dragStart.value.x)
    offsetY.value = dragStart.value.oy + (e.clientY - dragStart.value.y)
  } else if (nodeDrag.value) {
    const id = nodeDrag.value.id
    const pos = positions.value.get(id)
    if (pos) {
      pos.x = (e.clientX - offsetX.value) / scale.value - nodeDrag.value.dx
      pos.y = (e.clientY - offsetY.value) / scale.value - nodeDrag.value.dy
      positions.value = new Map(positions.value)
    }
  }
  if (hoveredNodeId.value) {
    tooltipPosition.value = { x: e.clientX, y: e.clientY }
  }
}

function onCanvasMouseUp() {
  dragging.value = false
  nodeDrag.value = null
}

function collectDescendantItemIds(itemId: string, tree: BOMItemTreeNode | undefined, result: Set<string>) {
  if (!tree) return
  if (tree.id === itemId) {
    const collect = (node: BOMItemTreeNode) => {
      result.add(node.id)
      node.children?.forEach(collect)
    }
    collect(tree)
    return true
  }
  if (tree.children) {
    for (const child of tree.children) {
      if (collectDescendantItemIds(itemId, child, result)) return true
    }
  }
  return false
}

async function onNodeClick(e: MouseEvent, node: CanvasNode) {
  e.stopPropagation()
  
  if (node.level === 'subsystem' || node.level === 'component' || node.level === 'part') {
    if (node.parentProductId && store.currentBomId !== node.parentProductId) {
      await store.selectBOM(node.parentProductId, 'product')
      if (store.bomItemTree && !productItemTrees.value.has(node.parentProductId)) {
        productItemTrees.value.set(node.parentProductId, store.bomItemTree)
      }
    }
    store.selectItemCrossView(node.bomId)
    if (node.hasChildren) {
      if (expandedItemIds.value.has(node.bomId)) {
        const toRemove = new Set<string>()
        const parentProductId = node.parentProductId
        if (parentProductId) {
          const itemTree = productItemTrees.value.get(parentProductId) || (store.currentBomId === parentProductId ? store.bomItemTree : null)
          if (itemTree) {
            collectDescendantItemIds(node.bomId, itemTree, toRemove)
          }
        }
        toRemove.add(node.bomId)
        expandedItemIds.value = new Set([...expandedItemIds.value].filter(id => !toRemove.has(id)))
      } else {
        expandedItemIds.value = new Set([...expandedItemIds.value, node.bomId])
      }
      loadGraph()
    }
    return
  }
  
  if (node.level === 'product') {
    const isExpanded = expandedProductIds.value.has(node.bomId)
    
    if (isExpanded) {
      expandedProductIds.value = new Set([...expandedProductIds.value].filter(id => id !== node.bomId))
      expandedItemIds.value.clear()
      loadGraph()
    } else {
      expandedProductIds.value = new Set([...expandedProductIds.value, node.bomId])
      
      const hasTree = productItemTrees.value.has(node.bomId) || (store.currentBomId === node.bomId && store.bomItemTree)
      if (!hasTree) {
        await store.selectBOM(node.bomId, node.level)
        if (store.bomItemTree) {
          productItemTrees.value.set(node.bomId, store.bomItemTree)
        }
      } else {
        if (store.currentBomId !== node.bomId) {
          await store.selectBOM(node.bomId, node.level)
        }
      }
      loadGraph()
    }
    emit('select-bom', node.bomId, node.level)
    return
  }
  
  expandedProductIds.value.clear()
  expandedItemIds.value.clear()
  productItemTrees.value.clear()
  await store.selectBOM(node.bomId, node.level as 'project' | 'batch' | 'product')
  emit('select-bom', node.bomId, node.level as 'project' | 'batch' | 'product')
}

async function onNodeDblClick(e: MouseEvent, node: CanvasNode) {
  e.stopPropagation()
  if (node.level === 'subsystem' || node.level === 'component' || node.level === 'part') {
    if (node.parentProductId && store.currentBomId !== node.parentProductId) {
      await store.selectBOM(node.parentProductId, 'product')
      if (store.bomItemTree && !productItemTrees.value.has(node.parentProductId)) {
        productItemTrees.value.set(node.parentProductId, store.bomItemTree)
      }
    }
    store.selectItemCrossView(node.bomId)
    return
  }
  store.setSelectedNode(node.bomId)
  store.selectBOM(node.bomId, node.level as 'project' | 'batch' | 'product')
  emit('select-bom', node.bomId, node.level as 'project' | 'batch' | 'product')
  editingNode.value = node
  editForm.value = {
    name: node.displayName,
    version: node.version || '',
    itemCount: node.itemCount || 0,
  }
  showEditModal.value = true
}

function onNodeMouseDown(e: MouseEvent, id: string) {
  e.stopPropagation()
  const node = nodes.value.find(n => n.id === id)
  if (node) {
    if (node.level !== 'subsystem' && node.level !== 'component' && node.level !== 'part') {
      store.setSelectedNode(node.bomId)
    }
  }
  const pos = positions.value.get(id)
  if (!pos) return
  nodeDrag.value = {
    id,
    dx: (e.clientX - offsetX.value) / scale.value - pos.x,
    dy: (e.clientY - offsetY.value) / scale.value - pos.y,
  }
}

function onNodeMouseEnter(e: MouseEvent, nodeId: string) {
  hoveredNodeId.value = nodeId
  tooltipPosition.value = { x: e.clientX, y: e.clientY }
}

function onNodeMouseLeave() {
  hoveredNodeId.value = null
}

function saveNodeEdit() {
  if (!editingNode.value) return
  editingNode.value.displayName = editForm.value.name
  editingNode.value.version = editForm.value.version
  editingNode.value.itemCount = editForm.value.itemCount
  store.setDirty(true)
  nodes.value = [...nodes.value]
  showEditModal.value = false
  editingNode.value = null
}

function closeEditModal() {
  showEditModal.value = false
  editingNode.value = null
}

function resetView() {
  scale.value = 1
  offsetX.value = 60
  offsetY.value = 40
  store.setSelectedNode(null)
  hoveredNodeId.value = null
  layoutNodes()
}

function zoomIn() { scale.value = Math.min(3, scale.value * 1.2) }
function zoomOut() { scale.value = Math.max(0.3, scale.value / 1.2) }

function zoomToFit() {
  if (!positions.value.size) return
  updateContainerSize()
  let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity
  for (const [id, p] of positions.value) {
    const node = nodes.value.find(n => n.id === id)
    const { w, h } = node ? getNodeSize(node) : { w: NODE_W, h: NODE_H }
    minX = Math.min(minX, p.x)
    minY = Math.min(minY, p.y)
    maxX = Math.max(maxX, p.x + w)
    maxY = Math.max(maxY, p.y + h)
  }
  const cw = containerSize.value.width
  const ch = containerSize.value.height
  if (cw <= 0 || ch <= 0) return
  const padding = 80
  const contentWidth = maxX - minX
  const contentHeight = maxY - minY
  const scaleX = (cw - padding * 2) / (contentWidth || 1)
  const scaleY = (ch - padding * 2) / (contentHeight || 1)
  const newScale = Math.min(1.5, Math.max(0.3, Math.min(scaleX, scaleY)))
  scale.value = newScale
  offsetX.value = (cw - contentWidth * newScale) / 2 - minX * newScale
  offsetY.value = (ch - contentHeight * newScale) / 2 - minY * newScale
}

function toggleGrid() { showGrid.value = !showGrid.value }
function toggleSnap() { snapToGrid.value = !snapToGrid.value }

function handleKeyDown(e: KeyboardEvent) {
  if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return
  
  if (e.key === '+' || e.key === '=') {
    e.preventDefault()
    zoomIn()
  } else if (e.key === '-') {
    e.preventDefault()
    zoomOut()
  } else if (e.key === '0') {
    e.preventDefault()
    resetView()
  } else if (e.key === 'f') {
    e.preventDefault()
    zoomToFit()
  } else if (e.key === 'g') {
    e.preventDefault()
    toggleGrid()
  } else if (e.key === 's') {
    e.preventDefault()
    toggleSnap()
  } else if (e.key === 'Escape') {
    store.setSelectedNode(null)
    hoveredNodeId.value = null
    dragging.value = false
    nodeDrag.value = null
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    offsetY.value += 20
  } else if (e.key === 'ArrowDown') {
    e.preventDefault()
    offsetY.value -= 20
  } else if (e.key === 'ArrowLeft') {
    e.preventDefault()
    offsetX.value += 20
  } else if (e.key === 'ArrowRight') {
    e.preventDefault()
    offsetX.value -= 20
  }
}

function isDarkTheme(): boolean {
  const el = document.querySelector('[data-theme]') as HTMLElement | null
  return el?.dataset.theme !== 'light'
}

function getEdgeColor(edge: CanvasEdge, highlighted: boolean): string {
  const dark = isDarkTheme()
  if (highlighted) return dark ? '#818cf8' : '#6366f1'
  switch (edge.level) {
    case 'project-batch': return dark ? '#86efac' : '#059669'
    case 'batch-product': return dark ? '#fcd34d' : '#d97706'
    case 'product-component': {
      const toNode = nodes.value.find(n => n.id === edge.to)
      if (toNode?.level === 'subsystem') return dark ? '#f9a8d4' : '#db2777'
      if (toNode?.level === 'part') return dark ? '#c4b5fd' : '#7c3aed'
      return dark ? '#7dd3fc' : '#0284c7'
    }
    default: return dark ? '#94a3b8' : '#64748b'
  }
}

function getEdgeMarker(edge: CanvasEdge, highlighted: boolean): string {
  if (highlighted) return 'url(#c-arrow-hl)'
  switch (edge.level) {
    case 'project-batch': return 'url(#c-arrow-batch)'
    case 'batch-product': return 'url(#c-arrow-product)'
    case 'product-component': {
      const toNode = nodes.value.find(n => n.id === edge.to)
      if (toNode?.level === 'subsystem') return 'url(#c-arrow-subsystem)'
      if (toNode?.level === 'part') return 'url(#c-arrow-part)'
      return 'url(#c-arrow-component)'
    }
    default: return 'url(#c-arrow)'
  }
}

function isEdgeHighlighted(edge: CanvasEdge): boolean {
  const selectedBomId = store.selectedNodeId || store.currentBomId
  if (!selectedBomId) return false
  const fromNode = nodes.value.find(n => n.id === edge.from)
  const toNode = nodes.value.find(n => n.id === edge.to)
  return fromNode?.bomId === selectedBomId || toNode?.bomId === selectedBomId
}

function isNodeSelected(node: CanvasNode): boolean {
  const selectedId = store.selectedNodeId || store.currentBomId
  return node.bomId === selectedId
}

function truncateText(text: string, maxLen: number = 12): string {
  if (!text) return ''
  return text.length > maxLen ? text.substring(0, maxLen - 1) + '…' : text
}

function formatDate(dateStr?: string): string {
  if (!dateStr) return '-'
  try {
    const date = new Date(dateStr)
    return date.toLocaleDateString('zh-CN')
  } catch {
    return '-'
  }
}

function getStatusType(status?: string): 'default' | 'success' | 'warning' | 'error' | 'info' {
  if (!status) return 'default'
  const s = status.toLowerCase()
  if (s === 'active' || s === 'approved' || s === 'completed') return 'success'
  if (s === 'draft' || s === 'pending') return 'warning'
  if (s === 'inactive' || s === 'cancelled') return 'error'
  return 'info'
}

function getStatusLabel(status?: string): string {
  if (!status) return '未知'
  const map: Record<string, string> = {
    'draft': '草稿',
    'active': '生效',
    'inactive': '停用',
    'pending': '待审核',
    'approved': '已审批',
    'archived': '已归档',
  }
  return map[status.toLowerCase()] || status
}

const hoveredNode = computed(() => {
  if (!hoveredNodeId.value) return null
  return nodes.value.find(n => n.id === hoveredNodeId.value) || null
})

const IconZoomOut = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }),
  h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }),
  h('line', { x1: '8', y1: '11', x2: '14', y2: '11' }),
])

const IconZoomIn = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }),
  h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }),
  h('line', { x1: '11', y1: '8', x2: '11', y2: '14' }),
  h('line', { x1: '8', y1: '11', x2: '14', y2: '11' }),
])

const IconReset = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '1 4 1 10 7 10' }),
  h('path', { d: 'M3.51 15a9 9 0 1 0 2.13-9.36L1 10' }),
])

const IconCanvas = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '3', y: '3', width: '18', height: '18', rx: '2' }),
  h('circle', { cx: '8.5', cy: '8.5', r: '1.5' }),
  h('polyline', { points: '21 15 16 10 5 21' }),
])

async function retryLoad() {
  // 仅重新加载当前项目树，不触发 switchProject 避免循环调用
  if (store.currentProjectId) {
    try {
      await store.refreshProjectTree()
    } catch (e) {
      console.warn('[Canvas2DView] retryLoad failed:', e)
    }
  }
}

const stats = computed(() => {
  return {
    project: nodes.value.filter(n => n.level === 'project').length,
    batch: nodes.value.filter(n => n.level === 'batch').length,
    product: nodes.value.filter(n => n.level === 'product').length,
    subsystem: nodes.value.filter(n => n.level === 'subsystem').length,
    component: nodes.value.filter(n => n.level === 'component').length,
    part: nodes.value.filter(n => n.level === 'part').length,
  }
})

onMounted(() => {
  window.addEventListener('mousemove', onCanvasMouseMove)
  window.addEventListener('mouseup', onCanvasMouseUp)
  window.addEventListener('keydown', handleKeyDown)
  
  nextTick(() => {
    updateContainerSize()
    loadGraph()
    
    if (containerEl.value) {
      resizeObserver = new ResizeObserver(() => {
        debouncedZoomToFit()
      })
      resizeObserver.observe(containerEl.value)
    }
    
    if (containerSize.value.width > 0 && containerSize.value.height > 0) {
      autoZoomToFit()
    } else {
      setTimeout(() => {
        updateContainerSize()
        autoZoomToFit()
      }, 300)
    }
  })
})

onBeforeUnmount(() => {
  window.removeEventListener('mousemove', onCanvasMouseMove)
  window.removeEventListener('mouseup', onCanvasMouseUp)
  window.removeEventListener('keydown', handleKeyDown)
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (resizeTimer) {
    clearTimeout(resizeTimer)
    resizeTimer = null
  }
})

watch(() => store.projectBOMTree, () => {
  expandedProductIds.value.clear()
  productItemTrees.value.clear()
  loadGraph()
  autoZoomToFit()
})

watch(() => store.bomItemTree, (newTree) => {
  if (newTree && store.currentBomId && expandedProductIds.value.has(store.currentBomId)) {
    productItemTrees.value.set(store.currentBomId, newTree)
    loadGraph()
    nextTick(() => autoZoomToFit())
  }
}, { deep: true })

watch(() => store.bomDataRevision, () => {
  loadGraph()
})

watch(() => store.crossViewSelectedNodeId, (newId) => {
  if (newId) {
    loadGraph()
    autoZoomToFit()
  }
})
</script>

<template>
  <div class="canvas2d-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="16" style="margin-right:6px;vertical-align:-2px;color:#6366f1"><IconCanvas /></NIcon>
        2D 布局画布
      </span>
      <NSpace :size="6">
        <NTag size="small" type="primary" :bordered="false" round>项目 {{ stats.project }}</NTag>
        <NTag size="small" type="success" :bordered="false" round>批次 {{ stats.batch }}</NTag>
        <NTag size="small" type="warning" :bordered="false" round>产品 {{ stats.product }}</NTag>
        <NTag v-if="stats.subsystem > 0" size="small" type="error" :bordered="false" round>子系统 {{ stats.subsystem }}</NTag>
        <NTag v-if="stats.component > 0" size="small" type="info" :bordered="false" round>组件 {{ stats.component }}</NTag>
        <NTag v-if="stats.part > 0" size="small" type="default" :bordered="false" round>零件 {{ stats.part }}</NTag>
      </NSpace>
      <div class="header-actions">
        <NButton size="tiny" quaternary @click="zoomOut">
          <template #icon><NIcon size="12"><IconZoomOut /></NIcon></template>
        </NButton>
        <span class="zoom-label">{{ Math.round(scale * 100) }}%</span>
        <NButton size="tiny" quaternary @click="zoomIn">
          <template #icon><NIcon size="12"><IconZoomIn /></NIcon></template>
        </NButton>
        <NButton size="tiny" quaternary @click="zoomToFit" title="适配画布 (F)">
          <template #icon>
            <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="3" width="18" height="18" rx="2" />
              <path d="M9 9h6M9 15h6M3 12h3M21 12h-3" />
            </svg>
          </template>
          适配
        </NButton>
        <NButton size="tiny" quaternary @click="resetView">
          <template #icon><NIcon size="12"><IconReset /></NIcon></template>
          复位
        </NButton>
        <NButton 
          size="tiny" 
          :type="showGrid ? 'primary' : 'default'" 
          quaternary 
          @click="toggleGrid" 
          title="切换网格 (G)"
        >
          <template #icon>
            <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="3" width="7" height="7" rx="1" />
              <rect x="14" y="3" width="7" height="7" rx="1" />
              <rect x="3" y="14" width="7" height="7" rx="1" />
              <rect x="14" y="14" width="7" height="7" rx="1" />
            </svg>
          </template>
          网格
        </NButton>
        <NButton 
          size="tiny" 
          :type="snapToGrid ? 'primary' : 'default'" 
          quaternary 
          @click="toggleSnap" 
          title="切换对齐 (S)"
        >
          <template #icon>
            <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="3" />
              <circle cx="12" cy="12" r="8" />
              <circle cx="12" cy="12" r="13" />
            </svg>
          </template>
          对齐
        </NButton>
      </div>
    </div>

    <div class="view-legend">
      <NSpace :size="14">
        <span v-for="(cfg, lv) in levelConfig" :key="lv" class="legend-item">
          <span class="legend-dot" :style="{ background: `linear-gradient(135deg, ${cfg.fillStart} 0%, ${cfg.fillEnd} 100%)` }" />
          {{ cfg.label }}
        </span>
        <span class="hint">滚轮缩放 · 拖拽平移 · 拖动节点 · 双击编辑 · 点击展开/收起 · 悬停查看详情 | 快捷键: +-缩放 0复位 F适配 G网格 S对齐 方向键平移 Esc取消</span>
      </NSpace>
    </div>

    <div
      ref="containerEl"
      class="view-canvas"
      :class="{ dragging, 'with-grid': showGrid }"
      @wheel="onWheel"
      @mousedown="onCanvasMouseDown"
    >
      <div v-if="loading || error || (!nodes.length && !loading)" class="view-state-wrapper">
          <ViewState
            :loading="loading"
            :error="error"
            :empty="!nodes.length && !loading && !error"
            empty-description="请先选择项目加载 BOM 树"
            loading-text="加载画布..."
            @retry="retryLoad"
          />
        </div>
        <svg
          v-else
          class="canvas-svg"
          :width="containerSize.width"
          :height="containerSize.height"
          style="overflow: visible;"
        >
          <defs>
            <linearGradient id="c-grad-project" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stop-color="#6366f1" />
              <stop offset="100%" stop-color="#4338ca" />
            </linearGradient>
            <linearGradient id="c-grad-batch" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stop-color="#10b981" />
              <stop offset="100%" stop-color="#047857" />
            </linearGradient>
            <linearGradient id="c-grad-product" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stop-color="#f59e0b" />
              <stop offset="100%" stop-color="#b45309" />
            </linearGradient>
            <linearGradient id="c-grad-subsystem" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stop-color="#ec4899" />
              <stop offset="100%" stop-color="#be185d" />
            </linearGradient>
            <linearGradient id="c-grad-component" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stop-color="#0ea5e9" />
              <stop offset="100%" stop-color="#0369a1" />
            </linearGradient>
            <linearGradient id="c-grad-part" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stop-color="#8b5cf6" />
              <stop offset="100%" stop-color="#6d28d9" />
            </linearGradient>
            <filter id="c-shadow" x="-20%" y="-20%" width="140%" height="140%">
              <feDropShadow dx="0" dy="4" stdDeviation="8" flood-color="rgba(0,0,0,0.08)" />
            </filter>
            <filter id="c-shadow-hover" x="-30%" y="-30%" width="160%" height="160%">
              <feDropShadow dx="0" dy="6" stdDeviation="14" flood-color="rgba(0,0,0,0.12)" />
            </filter>
            <filter id="c-text-shadow" x="-10%" y="-10%" width="120%" height="120%">
              <feDropShadow dx="0" dy="1" stdDeviation="2" flood-color="rgba(0,0,0,0.7)" />
            </filter>
            <marker id="c-arrow-project" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#6366f1" />
            </marker>
            <marker id="c-arrow-batch" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#10b981" />
            </marker>
            <marker id="c-arrow-product" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#f59e0b" />
            </marker>
            <marker id="c-arrow-subsystem" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#ec4899" />
            </marker>
            <marker id="c-arrow-component" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#0ea5e9" />
            </marker>
            <marker id="c-arrow-part" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="5" markerHeight="5" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#8b5cf6" />
            </marker>
            <marker id="c-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#94a3b8" />
            </marker>
            <marker id="c-arrow-hl" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" fill="#6366f1" />
            </marker>
          </defs>
          <g :transform="transform">
            <g class="edges-layer">
              <path
                v-for="(e, i) in edges"
                :key="`e-${i}`"
                :d="getEdgePath(positions.get(e.from) || {x:0,y:0}, positions.get(e.to) || {x:0,y:0}, isEdgeHighlighted(e), nodes.find(n => n.id === e.from)!, nodes.find(n => n.id === e.to)!)"
                class="edge-path"
                :class="{ highlighted: isEdgeHighlighted(e) }"
                fill="none"
                :marker-end="getEdgeMarker(e, isEdgeHighlighted(e))"
                :stroke="getEdgeColor(e, isEdgeHighlighted(e))"
                :stroke-width="isEdgeHighlighted(e) ? 2.5 : (e.level === 'product-component' ? 1.2 : 1.8)"
                :stroke-opacity="isEdgeHighlighted(e) ? 1 : 0.6"
              />
            </g>
            <g class="nodes-layer">
              <g
                v-for="n in nodes"
                :key="n.id"
                class="canvas-node-group"
                :class="[
                  `level-${n.level}`,
                  { selected: isNodeSelected(n), hovered: hoveredNodeId === n.id, 'is-component': n.level === 'subsystem' || n.level === 'component' || n.level === 'part' }
                ]"
                @click="(e) => onNodeClick(e, n)"
                @dblclick="(e) => onNodeDblClick(e, n)"
                @mouseenter="(e) => onNodeMouseEnter(e, n.id)"
                @mouseleave="onNodeMouseLeave"
                @mousedown="(e) => onNodeMouseDown(e, n.id)"
              >
                <rect
                  :x="((positions.get(n.id)?.x || 0)) - 3"
                  :y="((positions.get(n.id)?.y || 0)) - 3"
                  :width="(levelConfig[n.level]?.nodeWidth || NODE_W) + 6"
                  :height="(levelConfig[n.level]?.nodeHeight || NODE_H) + 6"
                  :rx="n.level === 'subsystem' || n.level === 'component' || n.level === 'part' ? 12 : 18"
                  :fill="levelConfig[n.level]?.fillStart"
                  opacity="0"
                  class="node-glow"
                />
                <rect
                  :x="positions.get(n.id)?.x || 0"
                  :y="positions.get(n.id)?.y || 0"
                  :width="levelConfig[n.level]?.nodeWidth || NODE_W"
                  :height="levelConfig[n.level]?.nodeHeight || NODE_H"
                  :fill="n.isVirtual && n.isAuxiliary ? 'url(#c-grad-part)' : `url(#c-grad-${n.level})`"
                  :stroke="isNodeSelected(n) ? levelConfig[n.level]?.stroke : (n.isVirtual && n.isAuxiliary ? '#f59e0b' : 'transparent')"
                  :stroke-width="isNodeSelected(n) ? 3 : (n.isVirtual && n.isAuxiliary ? 2 : 0)"
                  :stroke-dasharray="n.isVirtual && n.isAuxiliary ? '4 3' : undefined"
                  :rx="n.level === 'subsystem' || n.level === 'component' || n.level === 'part' ? 10 : 14"
                  :filter="isNodeSelected(n) ? 'url(#c-shadow-hover)' : hoveredNodeId === n.id ? 'url(#c-shadow-hover)' : 'url(#c-shadow)'"
                  class="node-body"
                />
                <rect
                  :x="positions.get(n.id)?.x || 0"
                  :y="positions.get(n.id)?.y || 0"
                  :width="levelConfig[n.level]?.nodeWidth || NODE_W"
                  :height="levelConfig[n.level]?.nodeHeight || NODE_H"
                  :rx="n.level === 'subsystem' || n.level === 'component' || n.level === 'part' ? 10 : 14"
                  fill="rgba(0,0,0,0.12)"
                  pointer-events="none"
                />

                <template v-if="n.level === 'project' || n.level === 'batch' || n.level === 'product'">
                  <g :transform="`translate(${(positions.get(n.id)?.x || 0) + 14}, ${(positions.get(n.id)?.y || 0) + 16})`">
                    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="rgba(255,255,255,0.95)" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                      <template v-if="n.level === 'project'">
                        <path d="M3 21h18" />
                        <path d="M5 21V7l7-4 7 4v14" />
                        <path d="M9 9h1M9 13h1M9 17h1M14 9h1M14 13h1M14 17h1" />
                      </template>
                      <template v-else-if="n.level === 'batch'">
                        <rect x="3" y="8" width="18" height="12" rx="2" />
                        <path d="M7 8V5a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v3" />
                        <path d="M12 12v4M10 14h4" />
                      </template>
                      <template v-else>
                        <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z" />
                        <polyline points="3.27 6.96 12 12.01 20.73 6.96" />
                        <line x1="12" y1="22.08" x2="12" y2="12" />
                        <title v-if="n.isExpanded">点击收起组件</title>
                        <title v-else>点击展开核心组件</title>
                      </template>
                    </svg>
                  </g>
                  <text
                    :x="(positions.get(n.id)?.x || 0) + 44"
                    :y="(positions.get(n.id)?.y || 0) + 26"
                    fill="rgba(255,255,255,0.95)"
                    font-size="11"
                    font-weight="600"
                    letter-spacing="0.5"
                  >{{ levelConfig[n.level]?.label }}</text>
                  <text
                    v-if="n.code"
                    :x="(positions.get(n.id)?.x || 0) + NODE_W - 12"
                    :y="(positions.get(n.id)?.y || 0) + 26"
                    text-anchor="end"
                    fill="rgba(255,255,255,0.88)"
                    font-size="10"
                    font-weight="500"
                  >{{ n.code }}</text>
                  <text
                    :x="(positions.get(n.id)?.x || 0) + 14"
                    :y="(positions.get(n.id)?.y || 0) + 50"
                    fill="#ffffff"
                    font-size="13"
                    font-weight="700"
                    class="node-name-text"
                  >{{ truncateText(n.displayName, n.level === 'product' ? 12 : 14) }}</text>
                  <text
                    v-if="n.subLabel"
                    :x="(positions.get(n.id)?.x || 0) + 14"
                    :y="(positions.get(n.id)?.y || 0) + 66"
                    fill="rgba(255,255,255,0.82)"
                    font-size="10"
                    font-weight="400"
                    class="node-sub-text"
                  >{{ truncateText(n.subLabel, 20) }}</text>
                  <text
                    :x="(positions.get(n.id)?.x || 0) + 14"
                    :y="(positions.get(n.id)?.y || 0) + (n.subLabel ? 82 : 78)"
                    fill="rgba(255,255,255,0.82)"
                    font-size="10"
                    font-weight="400"
                    class="node-bomno-text"
                  >{{ truncateText(n.bomNo, 22) }}</text>
                  <g :transform="`translate(${(positions.get(n.id)?.x || 0) + 14}, ${(positions.get(n.id)?.y || 0) + (n.subLabel ? 98 : 94)})`">
                    <text fill="rgba(255,255,255,0.88)" font-size="10" font-weight="500">
                      {{ n.itemCount }}项
                    </text>
                    <text v-if="n.level === 'product'" x="50" fill="rgba(255,255,255,0.88)" font-size="10" font-weight="500">
                      {{ n.isExpanded ? '收起' : '展开组件' }}
                    </text>
                    <text v-else x="50" fill="rgba(255,255,255,0.8)" font-size="10" font-weight="400">
                      {{ n.subsystemCount }}子系统
                    </text>
                  </g>
                </template>

                <template v-else>
                  <g :transform="`translate(${(positions.get(n.id)?.x || 0) + 10}, ${(positions.get(n.id)?.y || 0) + 10})`">
                    <svg viewBox="0 0 24 24" :width="n.level === 'subsystem' ? 18 : (n.level === 'part' ? 14 : 16)" :height="n.level === 'subsystem' ? 18 : (n.level === 'part' ? 14 : 16)" fill="none" stroke="rgba(255,255,255,0.95)" :stroke-width="n.level === 'part' ? 2.2 : 2" stroke-linecap="round" stroke-linejoin="round">
                      <template v-if="n.isVirtual && n.isAuxiliary">
                        <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z" />
                        <polyline points="3.27 6.96 12 12.01 20.73 6.96" />
                        <line x1="12" y1="22.08" x2="12" y2="12" />
                      </template>
                      <template v-else-if="n.level === 'subsystem'">
                        <rect x="3" y="3" width="7" height="7" rx="1" />
                        <rect x="14" y="3" width="7" height="7" rx="1" />
                        <rect x="3" y="14" width="7" height="7" rx="1" />
                        <rect x="14" y="14" width="7" height="7" rx="1" />
                      </template>
                      <template v-else-if="n.level === 'part'">
                        <circle cx="12" cy="12" r="3" />
                        <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
                      </template>
                      <template v-else>
                        <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z" />
                      </template>
                    </svg>
                  </g>
                  <text
                    :x="(positions.get(n.id)?.x || 0) + (n.level === 'part' ? 30 : 34)"
                    :y="(positions.get(n.id)?.y || 0) + 18"
                    fill="rgba(255,255,255,0.92)"
                    :font-size="n.level === 'part' ? 8 : 9"
                    font-weight="600"
                  >{{ n.isVirtual && n.isAuxiliary ? '📦 辅材包' : levelConfig[n.level]?.label }}</text>
                  <text
                    v-if="n.hasChildren"
                    :x="(positions.get(n.id)?.x || 0) + (levelConfig[n.level]?.nodeWidth || COMPONENT_NODE_W) - 28"
                    :y="(positions.get(n.id)?.y || 0) + 18"
                    fill="rgba(255,255,255,0.9)"
                    :font-size="n.level === 'part' ? 8 : 9"
                    font-weight="700"
                  >{{ n.isExpanded ? '▼' : '▶' }}</text>
                  <text
                    v-else-if="n.isKeyPart"
                    :x="(positions.get(n.id)?.x || 0) + (levelConfig[n.level]?.nodeWidth || COMPONENT_NODE_W) - 26"
                    :y="(positions.get(n.id)?.y || 0) + 18"
                    fill="#fef08a"
                    font-size="9"
                    font-weight="700"
                  >★关键</text>
                  <text
                    :x="(positions.get(n.id)?.x || 0) + 10"
                    :y="(positions.get(n.id)?.y || 0) + (n.level === 'part' ? 32 : 36)"
                    fill="#ffffff"
                    :font-size="n.level === 'part' ? 11 : 12"
                    font-weight="600"
                    class="node-name-text"
                  >{{ truncateText(n.displayName, n.level === 'subsystem' ? 11 : (n.level === 'part' ? 9 : 10)) }}</text>
                  <text
                    v-if="n.subLabel"
                    :x="(positions.get(n.id)?.x || 0) + 10"
                    :y="(positions.get(n.id)?.y || 0) + (n.level === 'part' ? 44 : 50)"
                    fill="rgba(255,255,255,0.78)"
                    :font-size="n.level === 'part' ? 8 : 9"
                  >{{ truncateText(n.subLabel, n.level === 'part' ? 14 : 16) }}</text>
                  <g v-if="n.quantity" :transform="`translate(${(positions.get(n.id)?.x || 0) + 10}, ${(positions.get(n.id)?.y || 0) + (n.subLabel ? (n.level === 'part' ? 56 : 64) : (n.level === 'part' ? 52 : 60))})`">
                    <text fill="rgba(255,255,255,0.88)" :font-size="n.level === 'part' ? 8 : 9" font-weight="500">
                      {{ n.quantity }}{{ n.unit || '' }}
                    </text>
                    <text v-if="n.code" :x="n.level === 'subsystem' ? 70 : (n.level === 'part' ? 50 : 60)" fill="rgba(255,255,255,0.75)" :font-size="n.level === 'part' ? 7 : 8">
                      {{ truncateText(n.code, n.level === 'part' ? 8 : 10) }}
                    </text>
                  </g>
                </template>
              </g>
            </g>
          </g>
        </svg>
    </div>

    <Teleport to="body">
      <div
        v-if="hoveredNode"
        class="node-tooltip"
        :style="{ left: tooltipPosition.x + 16 + 'px', top: tooltipPosition.y + 16 + 'px' }"
      >
        <div class="tooltip-header" :class="`level-${hoveredNode.level}`">
          <span class="tooltip-level-badge">{{ levelConfig[hoveredNode.level]?.label }}</span>
          <span class="tooltip-status" v-if="hoveredNode.status">
            <NTag size="tiny" :type="getStatusType(hoveredNode.status)" :bordered="false" round>
              {{ getStatusLabel(hoveredNode.status) }}
            </NTag>
          </span>
        </div>
        <div class="tooltip-body">
          <div class="tooltip-name-row">
            <span class="tooltip-name" :title="hoveredNode.displayName">{{ hoveredNode.displayName }}</span>
            <NTag v-if="hoveredNode.isKeyPart" size="tiny" type="warning" :bordered="false" round style="margin-left:8px">关键件</NTag>
          </div>
          <div class="tooltip-info-grid">
            <template v-if="hoveredNode.level === 'subsystem' || hoveredNode.level === 'component' || hoveredNode.level === 'part'">
              <div class="info-item" v-if="hoveredNode.code">
                <span class="info-label">物料编码</span>
                <span class="info-value" :title="hoveredNode.code">{{ hoveredNode.code }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.subLabel">
                <span class="info-label">规格型号</span>
                <span class="info-value" :title="hoveredNode.subLabel">{{ hoveredNode.subLabel }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.quantity">
                <span class="info-label">数量</span>
                <span class="info-value highlight">{{ hoveredNode.quantity }} {{ hoveredNode.unit || '' }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.materialType">
                <span class="info-label">物料类型</span>
                <span class="info-value">{{ hoveredNode.materialType }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.itemCount !== undefined && hoveredNode.level === 'subsystem'">
                <span class="info-label">包含组件</span>
                <span class="info-value">{{ hoveredNode.itemCount }} 个</span>
              </div>
              <div class="info-item" v-if="hoveredNode.makeOrBuy">
                <span class="info-label">制作方式</span>
                <span class="info-value" :class="{ highlight: hoveredNode.makeOrBuy === '自制' }">{{ hoveredNode.makeOrBuy }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.positionNo">
                <span class="info-label">位号</span>
                <span class="info-value">{{ hoveredNode.positionNo }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.processStage">
                <span class="info-label">工艺阶段</span>
                <span class="info-value">{{ hoveredNode.processStage }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.scrapRate !== undefined && hoveredNode.scrapRate > 0">
                <span class="info-label">损耗率</span>
                <span class="info-value warn">{{ (hoveredNode.scrapRate * 100).toFixed(1) }}%</span>
              </div>
              <div class="info-item" v-if="hoveredNode.leadTimeDays !== undefined && hoveredNode.leadTimeDays > 0">
                <span class="info-label">提前期</span>
                <span class="info-value">{{ hoveredNode.leadTimeDays }} 天</span>
              </div>
              <div class="info-item" v-if="hoveredNode.isCritical">
                <span class="info-label">重要件</span>
                <span class="info-value warn">⚠️ 是</span>
              </div>
            </template>
            <template v-else>
              <div class="info-item" v-if="hoveredNode.projectName">
                <span class="info-label">所属项目</span>
                <span class="info-value" :title="hoveredNode.projectName">{{ hoveredNode.projectName }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.projectCode && !hoveredNode.projectName">
                <span class="info-label">项目编码</span>
                <span class="info-value">{{ hoveredNode.projectCode }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.batchLotNo">
                <span class="info-label">批次号</span>
                <span class="info-value" :title="hoveredNode.batchLotNo">{{ hoveredNode.batchLotNo }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">BOM编号</span>
                <span class="info-value" :title="hoveredNode.bomNo">{{ hoveredNode.bomNo }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.version">
                <span class="info-label">版本</span>
                <span class="info-value">{{ hoveredNode.version }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.productCode">
                <span class="info-label">产品编码</span>
                <span class="info-value" :title="hoveredNode.productCode">{{ hoveredNode.productCode }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.productSpec">
                <span class="info-label">规格型号</span>
                <span class="info-value" :title="hoveredNode.productSpec">{{ hoveredNode.productSpec }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">物料项数</span>
                <span class="info-value highlight">{{ hoveredNode.itemCount }} 项</span>
              </div>
              <div class="info-item">
                <span class="info-label">子系统数</span>
                <span class="info-value">{{ hoveredNode.subsystemCount }} 个</span>
              </div>
              <div class="info-item" v-if="hoveredNode.isExpanded !== undefined">
                <span class="info-label">组件状态</span>
                <span class="info-value">{{ hoveredNode.isExpanded ? '已展开' : '点击展开' }}</span>
              </div>
              <div class="info-item" v-if="hoveredNode.keyItemCount !== undefined && hoveredNode.keyItemCount > 0">
                <span class="info-label">关键件数</span>
                <span class="info-value warn">{{ hoveredNode.keyItemCount }} 个</span>
              </div>
              <div class="info-item" v-if="hoveredNode.createdAt">
                <span class="info-label">创建时间</span>
                <span class="info-value">{{ formatDate(hoveredNode.createdAt) }}</span>
              </div>
            </template>
          </div>
          <div class="tooltip-remark" v-if="hoveredNode.remark || (hoveredNode.meta?.remark)">
            <span class="info-label">备注</span>
            <p class="remark-text">{{ hoveredNode.remark || hoveredNode.meta?.remark }}</p>
          </div>
        </div>
      </div>
    </Teleport>

    <NModal v-model:show="showEditModal" preset="card" title="编辑节点" style="width: 420px" :mask-closable="false">
      <NForm label-placement="left" :label-width="80">
        <NFormItem label="名称">
          <NInput v-model:value="editForm.name" placeholder="节点名称" />
        </NFormItem>
        <NFormItem label="版本">
          <NInput v-model:value="editForm.version" placeholder="版本号" />
        </NFormItem>
        <NFormItem label="项数">
          <NInputNumber v-model:value="editForm.itemCount" :min="0" style="width: 100%" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="closeEditModal">取消</NButton>
          <NButton type="primary" @click="saveNodeEdit">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.canvas2d-view {
  flex: 1 1 auto;
  height: 0;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-base);
  overflow: hidden;
  position: relative;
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

.header-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.zoom-label {
  font-size: 12px;
  color: var(--text-secondary);
  min-width: 48px;
  text-align: center;
  font-weight: 500;
}

.view-legend {
  display: flex;
  align-items: center;
  padding: 8px 16px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  font-size: 12px;
  gap: 12px;
  color: var(--text-secondary);
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
  color: var(--text-secondary);
}

.legend-dot {
  display: inline-block;
  width: 12px;
  height: 12px;
  border-radius: 4px;
}

.hint {
  margin-left: auto;
  color: var(--text-tertiary);
  font-size: 12px;
  font-weight: 500;
  opacity: 1;
  white-space: nowrap;
}

.view-canvas {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  background: var(--canvas-bg, var(--color-bg-base));
  cursor: grab;
  user-select: none;
  display: flex;
  flex-direction: column;
  position: relative;
}

.view-state-wrapper {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10;
}

.view-canvas.with-grid {
  background:
    radial-gradient(circle at 1px 1px, var(--canvas-grid-color, rgba(148,163,184,0.12)) 1px, transparent 0) 0 0/20px 20px,
    var(--canvas-bg, var(--color-bg-base));
}

.view-canvas :deep(.n-spin) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.view-canvas :deep(.n-spin-container),
.view-canvas :deep(.n-spin-content) {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.view-canvas.dragging {
  cursor: grabbing;
}

.canvas-svg {
  flex: 1 1 auto;
  width: 100%;
  height: 100%;
  min-height: 0;
  display: block;
}

.edge-path {
  stroke: var(--canvas-edge-color, rgba(148, 163, 184, 0.4));
  stroke-width: 2.2;
  fill: none;
  pointer-events: none;
  stroke-linecap: round;
  transition: stroke 0.25s ease, stroke-width 0.25s ease;
}

.edge-path.highlighted {
  stroke: var(--color-primary, #6366f1);
  stroke-width: 3;
}

.canvas-node-group {
  cursor: grab;
}

.canvas-node-group:active {
  cursor: grabbing;
}

.canvas-node-group text {
  paint-order: stroke fill;
  stroke: rgba(0, 0, 0, 0.75);
  stroke-width: 0.9;
  stroke-linejoin: round;
}

.canvas-node-group.selected .node-body {
  stroke-width: 3;
}

.canvas-node-group.selected .node-glow {
  opacity: 0.25;
  filter: blur(12px);
}

.canvas-node-group.hovered .node-body {
  filter: url(#c-shadow-hover);
}

.node-name-text,
.node-bomno-text {
  pointer-events: none;
  user-select: none;
}

.node-body {
  transition: filter 0.2s ease, stroke-width 0.2s ease;
}

.node-tooltip {
  position: fixed;
  z-index: 9999;
  background: var(--color-bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  box-shadow: var(--shadow-lg, 0 8px 32px rgba(0, 0, 0, 0.3));
  min-width: 280px;
  max-width: 360px;
  pointer-events: none;
  animation: tooltipFadeIn 0.15s ease-out;
  overflow: hidden;
}

@keyframes tooltipFadeIn {
  from {
    opacity: 0;
    transform: translateY(-4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.tooltip-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
}

.tooltip-header.level-project {
  background: linear-gradient(135deg, #6366f1 0%, #4338ca 100%);
}

.tooltip-header.level-batch {
  background: linear-gradient(135deg, #10b981 0%, #047857 100%);
}

.tooltip-header.level-product {
  background: linear-gradient(135deg, #f59e0b 0%, #b45309 100%);
}

.tooltip-header.level-subsystem {
  background: linear-gradient(135deg, #ec4899 0%, #be185d 100%);
}

.tooltip-header.level-component {
  background: linear-gradient(135deg, #0ea5e9 0%, #0369a1 100%);
}

.tooltip-header.level-part {
  background: linear-gradient(135deg, #8b5cf6 0%, #6d28d9 100%);
}

.tooltip-level-badge {
  color: #ffffff;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.5px;
}

.tooltip-body {
  padding: 12px 14px;
}

.tooltip-name-row {
  margin-bottom: 10px;
}

.tooltip-name {
  font-size: 15px;
  font-weight: 700;
  color: var(--text-primary);
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tooltip-info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 12px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.info-label {
  font-size: 12px;
  color: var(--text-tertiary);
  font-weight: 500;
}

.info-value {
  font-size: 12px;
  color: var(--text-secondary);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.info-value.highlight {
  color: var(--color-primary);
  font-weight: 600;
}

.info-value.warn {
  color: var(--color-warning, #f59e0b);
  font-weight: 600;
}

.tooltip-remark {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--border-color-light);
}

.remark-text {
  margin: 4px 0 0 0;
  font-size: 12px;
  color: var(--text-secondary);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>

<style>
/* 画布专用主题变量 - 深色为默认 */
:root {
  --canvas-bg: linear-gradient(180deg, #0f172a 0%, #0c101c 50%, #0a0f1a 100%);
  --canvas-grid-color: rgba(148, 163, 184, 0.1);
  --canvas-edge-color: rgba(148, 163, 184, 0.35);
  --canvas-text-stroke: rgba(0, 0, 0, 0.6);
}

/* 浅色主题 */
[data-theme="light"] {
  --canvas-bg: linear-gradient(180deg, #fafbfc 0%, #f8fafc 50%, #f1f5f9 100%);
  --canvas-grid-color: rgba(148, 163, 184, 0.18);
  --canvas-edge-color: rgba(148, 163, 184, 0.6);
  --canvas-text-stroke: rgba(15, 23, 42, 0.45);
}
</style>
