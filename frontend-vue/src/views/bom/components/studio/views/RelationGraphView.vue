<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, h } from 'vue'
import { NTag, NSpace, NIcon, NTooltip, NButton, NModal, NDescriptions, NDescriptionsItem } from 'naive-ui'
import { Graph } from '@antv/g6'
import { useBomStudioStore } from '@/stores/bomStudio'
import type { BomScope } from '@/stores/bomStudio'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'
import ViewState from '../components/ViewState.vue'
import {
  levelConfig,
  getNodeStyle,
  buildEdgeHighlightUpdates,
  buildG6Data,
  countTreeNodes,
  isDarkTheme,
} from './relationGraphUtils'

const store = useBomStudioStore()

const emit = defineEmits<{
  'select-bom': [bomId: string, level: 'project' | 'batch' | 'product']
}>()

const containerEl = ref<HTMLElement | null>(null)
let graph: Graph | null = null
let resizeObserver: ResizeObserver | null = null
let isReloading = false
let initRetryTimer: ReturnType<typeof setTimeout> | null = null
let graphRendered = false

const tooltipVisible = ref(false)
const tooltipContent = ref<Record<string, any>>({})
const tooltipPosition = ref({ x: 0, y: 0 })

const detailModalVisible = ref(false)
const detailNodeData = ref<Record<string, any>>({})

const highlightAnimation = ref(false)
const layoutDirection = ref<'LR' | 'TB'>('LR')

const hasTree = computed(() => !!store.projectBOMTree?.roots?.length)
const loading = computed(() => store.projectBOMTreeLoading || isReloading)
const error = computed(() => store.projectBOMTreeError)

const showLoading = computed(() => loading.value && !graphRendered)
const showError = computed(() => !!error.value && !graphRendered)
const showEmpty = computed(() => !loading.value && !error.value && !hasTree.value)

useAutoRefreshBomData('relation-graph-view', () => {
  if (graph && store.viewMode === 'relation') {
    refresh()
  }
})

function updateEdgeHighlight(selectedNodeId: string) {
  if (!graph) return
  try {
    const allEdges = graph.getData()?.edges || []
    const updateData = buildEdgeHighlightUpdates(allEdges as Array<{ id: string; source: string; target: string }>, selectedNodeId)
    graph.updateEdgeData(updateData)
  } catch (_) {}
}

function updateSelectedState() {
  if (!graph) return
  const selectedBomId = store.selectedNodeId || store.currentBomId
  if (!selectedBomId) return
  try {
    const allNodes = graph.getData()?.nodes || []
    const updateData = allNodes.map(n => {
      const isSelected = n.id === selectedBomId
      const nLevel = (n?.level as string) || 'project'
      return {
        id: n.id,
        style: getNodeStyle(nLevel, isSelected),
      }
    })
    graph.updateNodeData(updateData)
    updateEdgeHighlight(selectedBomId)
  } catch (_) {}
}

async function renderGraph() {
  if (!graph || !containerEl.value) return
  try {
    const selectedBomId = store.selectedNodeId || store.currentBomId
    const { nodes, edges } = buildG6Data(store.projectBOMTree, selectedBomId)

    if (nodes.length === 0) {
      graphRendered = false
      return
    }

    graph.setData({ nodes, edges } as any)
    await graph.render()
    graphRendered = true

    setTimeout(() => {
      if (!graph) return
      try {
        updateSelectedState()
        graph.fitView({ direction: 'both' }, { duration: 300 })
      } catch (_) {}
    }, 250)
  } catch (e: any) {
    console.error('[RelationGraphView] render failed:', e)
    graphRendered = false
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
    if (graph) {
      graph.destroy()
      graph = null
    }

    const dark = isDarkTheme()
    const nodeFill = dark ? '#1e293b' : '#ffffff'
    const nodeStroke = dark ? 'rgba(148,163,184,0.3)' : '#cbd5e1'
    const labelFill = dark ? 'rgba(255,255,255,0.92)' : '#1e293b'
    const edgeColor = dark ? 'rgba(165,180,252,0.85)' : 'rgba(99,102,241,0.9)'
    const highlightColor = dark ? '#a5b4fc' : '#4f46e5'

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
        rankdir: layoutDirection.value,
        nodesep: 50,
        ranksep: layoutDirection.value === 'TB' ? 80 : 120,
      } as any,
      node: {
        type: 'rect',
        style: {
          size: [220, 80],
          radius: 12,
          fill: nodeFill,
          stroke: nodeStroke,
          lineWidth: 2,
          cursor: 'pointer',
          labelTextAlign: 'center',
          labelTextBaseline: 'middle',
          labelFontSize: 13,
          labelFontWeight: 600,
          labelFill: labelFill,
          labelOpacity: 1,
        },
        state: {
          selected: {
            fill: '#6366f1',
            stroke: '#4f46e5',
            lineWidth: 3,
            labelFill: '#ffffff',
            labelOpacity: 1,
            textShadowColor: 'rgba(0,0,0,0.7)',
            textShadowBlur: 4,
            textShadowOffsetX: 0,
            textShadowOffsetY: 1,
          },
          hover: {
            lineWidth: 2.5,
          },
        },
      },
      edge: {
        type: layoutDirection.value === 'LR' ? 'cubic-horizontal' : 'cubic-vertical',
        style: {
          stroke: edgeColor,
          lineWidth: 1.8,
          endArrow: true,
          endArrowType: 'triangle',
          endArrowSize: 8,
          strokeOpacity: 0.7,
          lineAppendWidth: 8,
        },
        state: {
          highlight: {
            stroke: highlightColor,
            lineWidth: 2.2,
            strokeOpacity: 1,
            endArrowFill: highlightColor,
            endArrowStroke: highlightColor,
          },
        },
      },
      behaviors: ['drag-canvas', 'zoom-canvas'],
      plugins: [],
      animation: false,
    })

    graph.on('afterlayout', () => {
      if (!graph) return
      requestAnimationFrame(() => {
        setTimeout(() => {
          if (graph) {
            graph.fitView({ direction: 'both' }, { duration: 250 })
          }
        }, 80)
      })
    })

    graph.on('node:click', async (evt: any) => {
      const nodeId = evt?.target?.id || evt?.nodeId
      if (nodeId && graph) {
        const clickedNodeData = graph.getNodeData(nodeId)
        const bomId = clickedNodeData?.bomId as string
        const level = (clickedNodeData?.level as BomScope) || 'project'
        if (bomId) {
          await store.selectBOM(bomId, level)
          emit('select-bom', bomId, level)
          updateSelectedState()
        }
      }
    })

    graph.on('node:mouseenter', (evt: any) => {
      const id = evt?.target?.id || evt?.nodeId
      if (id && graph) {
        const nodeData = graph.getNodeData(id)
        const level = (nodeData?.level as string) || ''
        const cfg = levelConfig[level as BomScope] || levelConfig.project
        const canvasRect = containerEl.value!.getBoundingClientRect()
        const nodeBBox = (evt.target as any)?.getBoundingClientRect?.() || { left: canvasRect.left, top: canvasRect.top }
        tooltipContent.value = {
          displayName: (nodeData?.displayName as string) || '',
          bomNo: (nodeData?.bomNo as string) || '',
          version: (nodeData?.version as string) || '',
          productSpec: (nodeData?.productSpec as string) || '',
          itemCount: (nodeData?.itemCount as number) || 0,
          subsystemCount: (nodeData?.subsystemCount as number) || 0,
          level: level,
          levelLabel: cfg.labelText,
          levelColor: cfg.mainColor,
        }
        tooltipPosition.value = {
          x: (nodeBBox.left + (nodeBBox.width || 100) / 2) - canvasRect.left,
          y: (nodeBBox.top || 0) - canvasRect.top - 10,
        }
        tooltipVisible.value = true
        const node = evt.target
        if (node) {
          node.updateStyle(getNodeStyle(level, false, true))
        }
      }
    })
    graph.on('node:mouseleave', (evt: any) => {
      tooltipVisible.value = false
      const id = evt?.target?.id || evt?.nodeId
      if (id && graph) {
        const nodeData = graph.getNodeData(id)
        const level = (nodeData?.level as string) || ''
        const isSelected = id === (store.selectedNodeId || store.currentBomId)
        const node = evt.target
        if (node) {
          node.updateStyle(getNodeStyle(level, isSelected, false))
        }
      }
    })
    graph.on('node:dblclick', (evt: any) => {
      const id = evt?.target?.id || evt?.nodeId
      if (id && graph) {
        const nodeData = graph.getNodeData(id)
        detailNodeData.value = {
          ...nodeData?.data,
          levelLabel: levelConfig[(nodeData?.level as BomScope) || 'project']?.labelText || '',
          levelColor: levelConfig[(nodeData?.level as BomScope) || 'project']?.mainColor || '',
        }
        detailModalVisible.value = true
      }
    })
    graphRendered = false
    if (hasTree.value) {
      nextTick(() => { renderGraph() })
    }
  } catch (e: any) {
    console.error('[RelationGraphView] init failed:', e)
    graphRendered = false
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
  isReloading = true
  await nextTick()
  try {
    ensureGraphInitialized()
    if (graph) {
      await renderGraph()
    }
  } finally {
    isReloading = false
  }
}

async function retryLoad() {
  await nextTick()
  ensureGraphInitialized()
  if (graph) {
    await renderGraph()
  }
}

async function manualInit() {
  await nextTick()
  if (graph) {
    graph.destroy()
    graph = null
  }
  graphRendered = false
  ensureGraphInitialized()
  if (graph) {
    await renderGraph()
  }
}

function toggleLayoutDirection() {
  layoutDirection.value = layoutDirection.value === 'LR' ? 'TB' : 'LR'
  if (graph) {
    graph.destroy()
    graph = null
    graphRendered = false
    setTimeout(() => {
      ensureGraphInitialized()
      if (graph) {
        renderGraph()
      }
    }, 100)
  }
}

function highlightSelectedNode() {
  if (!graph) return
  const selectedId = store.selectedNodeId || store.currentBomId
  if (!selectedId) return
  highlightAnimation.value = true
  try {
    const nodeData = graph.getNodeData(selectedId)
    if (nodeData) {
      graph.focusElement(selectedId, { duration: 500 })
    }
  } catch (e) {
    console.warn('[RelationGraphView] highlightSelectedNode error:', e)
  }
  setTimeout(() => {
    highlightAnimation.value = false
  }, 1000)
}

onMounted(async () => {
  await nextTick()
  resizeObserver = new ResizeObserver(() => handleResize())
  if (containerEl.value) {
    resizeObserver.observe(containerEl.value)
  }
  setTimeout(() => {
    ensureGraphInitialized()
    if (graph && hasTree.value) {
      renderGraph()
    }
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
  () => store.projectBOMTree,
  async (newTree) => {
    if (!newTree?.roots?.length) {
      graphRendered = false
      return
    }
    await nextTick()
    ensureGraphInitialized()
    if (graph) {
      await renderGraph()
    }
  },
  { immediate: true },
)

watch(
  () => [store.currentBomId, store.selectedNodeId],
  async () => {
    await nextTick()
    if (graph && graphRendered) {
      updateSelectedState()
    }
  },
)

watch(
  () => store.viewMode,
  async (newMode) => {
    if (newMode === 'relation') {
      await nextTick()
      if (containerEl.value && resizeObserver) {
        resizeObserver.observe(containerEl.value)
      }
      ensureGraphInitialized()
      if (graph && hasTree.value) {
        if (graphRendered) {
          requestAnimationFrame(() => {
            setTimeout(() => {
              if (graph) {
                graph.fitView({ when: 'overflow', direction: 'both' }, { duration: 300 })
              }
            }, 100)
          })
        } else {
          await nextTick()
          await renderGraph()
        }
      }
    }
  },
)

watch(() => store.crossViewSelectedNodeId, () => {
  if (graph && graphRendered) {
    updateSelectedState()
  }
})

const IconRelation = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '18', cy: '5', r: '3' }),
  h('circle', { cx: '6', cy: '12', r: '3' }),
  h('circle', { cx: '18', cy: '19', r: '3' }),
  h('line', { x1: '8.59', y1: '13.51', x2: '15.42', y2: '17.49' }),
  h('line', { x1: '15.41', y1: '6.51', x2: '8.59', y2: '10.49' }),
])

const stats = computed(() => countTreeNodes(store.projectBOMTree))
</script>

<template>
  <div class="relation-graph-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="16" style="margin-right:6px;vertical-align:-2px;color:#6366f1"><IconRelation /></NIcon>
        三级 BOM 关系图
      </span>
      <NSpace :size="6">
        <NTag size="small" type="primary" :bordered="false" round>项目 {{ stats.project }}</NTag>
        <NTag size="small" type="success" :bordered="false" round>批次 {{ stats.batch }}</NTag>
        <NTag size="small" type="warning" :bordered="false" round>产品 {{ stats.product }}</NTag>
      </NSpace>
      <div class="legend">
        <span v-for="(cfg, lv) in levelConfig" :key="lv" class="legend-item">
          <span class="legend-dot" :style="{ background: cfg.mainColor }" />{{ cfg.labelText }}级
        </span>
      </div>
      <NSpace :size="4">
        <NButton size="tiny" type="default" quaternary @click="toggleLayoutDirection">
          <template #icon>
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8">
              <path v-if="layoutDirection === 'LR'" d="M18 8L22 12L18 16" />
              <path v-else d="M8 18L12 22L16 18" />
            </svg>
          </template>
          {{ layoutDirection === 'LR' ? '水平' : '垂直' }}布局
        </NButton>
        <NButton size="tiny" type="primary" quaternary @click="highlightSelectedNode">
          <template #icon>
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="10" />
              <path d="M15 9l-6 6" />
              <path d="M9 9l6 6" />
            </svg>
          </template>
          定位选中
        </NButton>
        <NButton size="tiny" type="info" quaternary @click="manualInit">
          刷新视图
        </NButton>
      </NSpace>
    </div>
    <div class="view-hint">
      <span class="hint-text">滚轮缩放 · 拖拽平移 · 点击选中 · 双击查看详情</span>
    </div>

    <div class="graph-body">
      <div v-if="showLoading" class="state-overlay">
        <ViewState :loading="true" :empty="false" :error="null" loading-text="加载关系图..." />
      </div>
      <div v-else-if="showError" class="state-overlay">
        <ViewState :error="error" :loading="false" :empty="false" @retry="retryLoad" />
      </div>
      <div v-else-if="showEmpty" class="state-overlay">
        <ViewState :empty="true" :loading="false" :error="null" empty-description="请先选择项目加载 BOM 树" @retry="retryLoad" />
      </div>
      <div ref="containerEl" class="graph-canvas" :class="{ 'canvas-hidden': showLoading || showError || showEmpty }" />

      <NTooltip
        v-model:show="tooltipVisible"
        placement="top"
        trigger="manual"
      >
        <template #trigger>
          <div
            class="tooltip-trigger"
            :style="{ left: tooltipPosition.x + 'px', top: tooltipPosition.y + 'px' }"
          />
        </template>
        <div class="tooltip-content">
          <div class="tooltip-title" :style="{ color: tooltipContent.levelColor }">
            {{ tooltipContent.displayName }}
          </div>
          <div class="tooltip-level-tag" :style="{ background: tooltipContent.levelColor + '20', color: tooltipContent.levelColor }">
            {{ tooltipContent.levelLabel }}级
          </div>
          <div class="tooltip-info">
            <span v-if="tooltipContent.bomNo">编号：{{ tooltipContent.bomNo }}</span>
            <span v-if="tooltipContent.version" class="tooltip-sep">|</span>
            <span v-if="tooltipContent.version">{{ tooltipContent.version }}</span>
          </div>
          <div class="tooltip-info" v-if="tooltipContent.productSpec">
            规格：{{ tooltipContent.productSpec }}
          </div>
          <div class="tooltip-info">
            <span>物料项数：{{ tooltipContent.itemCount }}</span>
            <span class="tooltip-sep">|</span>
            <span>子系统数：{{ tooltipContent.subsystemCount }}</span>
          </div>
        </div>
      </NTooltip>
    </div>

    <NModal v-model:show="detailModalVisible" preset="card" title="BOM 节点详情" style="width: 480px">
      <NDescriptions :column="2" bordered size="small">
        <NDescriptionsItem label="显示名称">{{ detailNodeData.displayName }}</NDescriptionsItem>
        <NDescriptionsItem label="层级">
          <NTag :color="detailNodeData.levelColor" round>{{ detailNodeData.levelLabel }}级</NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="BOM 编号">{{ detailNodeData.bomNo }}</NDescriptionsItem>
        <NDescriptionsItem label="版本">{{ detailNodeData.version || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="规格" :span="2">{{ detailNodeData.productSpec || '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="物料项数">{{ detailNodeData.itemCount }}</NDescriptionsItem>
        <NDescriptionsItem label="子系统数">{{ detailNodeData.subsystemCount }}</NDescriptionsItem>
      </NDescriptions>
      <div style="margin-top: 16px; display: flex; justify-content: flex-end; gap: 8px">
        <NButton size="small" @click="detailModalVisible = false">关闭</NButton>
        <NButton size="small" type="primary" @click="() => { detailModalVisible = false; highlightSelectedNode() }">
          定位到图中
        </NButton>
      </div>
    </NModal>
  </div>
</template>

<style scoped>
.relation-graph-view {
  flex: 1 1 auto;
  height: 0;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-base);
  overflow: hidden;
}

.graph-body {
  flex: 1 1 auto;
  min-height: 0;
  position: relative;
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

.view-hint {
  display: flex;
  align-items: center;
  padding: 8px 16px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  color: var(--text-secondary);
}

.hint-text {
  font-size: 12px;
  color: var(--text-tertiary);
  font-weight: 500;
  opacity: 1;
}

.view-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
}

.legend {
  display: flex;
  gap: 14px;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--text-secondary);
  font-weight: 500;
  white-space: nowrap;
}

.legend-dot {
  width: 12px;
  height: 12px;
  border-radius: 4px;
  flex-shrink: 0;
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
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  overflow: hidden;
  background: var(--canvas-bg);
  cursor: grab;
}

.graph-canvas.canvas-hidden {
  visibility: hidden;
  pointer-events: none;
}

.tooltip-trigger {
  position: absolute;
  width: 0;
  height: 0;
  pointer-events: none;
  z-index: 1000;
}

.tooltip-content {
  padding: 10px 14px;
  min-width: 180px;
  background: var(--color-bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  box-shadow: var(--shadow-lg);
}

.tooltip-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 6px;
}

.tooltip-info {
  font-size: 12px;
  color: var(--text-secondary);
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}

.tooltip-sep {
  color: var(--border-color-strong);
}

.tooltip-level-tag {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 600;
  margin-bottom: 6px;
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
