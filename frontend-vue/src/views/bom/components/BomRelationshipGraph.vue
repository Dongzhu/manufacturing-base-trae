<script setup lang="ts">
/**
 * BomRelationshipGraph.vue
 * 项目/批次/产品三级关系图（基于 bomvisual API 真实数据，纯 SVG 自绘）
 * 用法：<BomRelationshipGraph :project-id="pid" :bom-id="bid" @select="onSelect" />
 */
import { ref, watch, onMounted, computed } from 'vue'
import { NSpin, NButton, NTag, NEmpty, NSpace } from 'naive-ui'
import { bomVisualAPI, type GraphNode, type GraphResult } from '@/api/bom-visual'

const props = defineProps<{
  projectId?: string
  bomId?: string
}>()

const emit = defineEmits<{
  select: [node: GraphNode]
}>()

const loading = ref(false)
const error = ref('')
const graph = ref<GraphResult | null>(null)
const selectedId = ref<string | null>(null)

const mode = computed(() => (props.bomId ? 'bom' : 'project'))

async function load() {
  if (!props.projectId && !props.bomId) return
  loading.value = true
  error.value = ''
  try {
    if (props.bomId) {
      graph.value = await bomVisualAPI.getCanvasGraph(props.bomId)
    } else if (props.projectId) {
      graph.value = await bomVisualAPI.getProjectRelationshipGraph(props.projectId)
    }
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => [props.projectId, props.bomId], load)

function onNodeClick(n: GraphNode) {
  selectedId.value = n.id
  emit('select', n)
}

// 边路径（贝塞尔三次曲线）
function edgePath(e: { from: string; to: string }) {
  if (!graph.value) return ''
  const f = graph.value.nodes.find(n => n.id === e.from)
  const t = graph.value.nodes.find(n => n.id === e.to)
  if (!f || !t) return ''
  const x1 = f.x + f.w / 2
  const y1 = f.y + f.h
  const x2 = t.x + t.w / 2
  const y2 = t.y
  const cy = (y1 + y2) / 2
  return `M ${x1} ${y1} C ${x1} ${cy}, ${x2} ${cy}, ${x2} ${y2}`
}

function nodeFill(n: GraphNode) {
  if (n.level === 'bom') return 'url(#bom-grad)'
  if (n.level === 'project') return 'url(#project-grad)'
  if (n.level === 'batch') return 'url(#batch-grad)'
  if (n.level === 'product') return 'url(#product-grad)'
  if (n.level === 'subsystem') return 'url(#sub-grad)'
  return '#e2e8f0'
}
</script>

<template>
  <div class="bom-rel-graph">
    <div v-if="loading" class="state-block">
      <NSpin size="large" />
      <p>正在加载关系图…</p>
    </div>

    <div v-else-if="error" class="state-block error">
      <p>❌ {{ error }}</p>
      <NButton @click="load" type="primary" size="small">重试</NButton>
    </div>

    <NEmpty
      v-else-if="!graph || graph.nodes.length === 0"
      description="暂无关系数据"
      class="state-block"
    >
      <template #extra>
        <NTag type="info" size="small">模式：{{ mode === 'bom' ? '单 BOM 子系统图' : '项目三级图' }}</NTag>
      </template>
    </NEmpty>

    <div v-else class="canvas-wrap">
      <NSpace align="center" class="legend">
        <NTag :color="{ color: '#4f8cff22', textColor: '#4f8cff' }">项目</NTag>
        <NTag :color="{ color: '#48bb7822', textColor: '#48bb78' }">批次</NTag>
        <NTag :color="{ color: '#9f7aea22', textColor: '#9f7aea' }">产品</NTag>
        <NTag :color="{ color: '#f6ad5522', textColor: '#f6ad55' }">子系统</NTag>
        <NTag :color="{ color: '#cbd5e022', textColor: '#4a5568' }">物料项</NTag>
        <NTag :color="{ color: '#ed893622', textColor: '#ed8936' }">关键件</NTag>
      </NSpace>
      <div class="svg-scroll">
        <svg
          :viewBox="`0 0 ${graph.width} ${graph.height}`"
          :width="graph.width"
          :height="graph.height"
          xmlns="http://www.w3.org/2000/svg"
          class="graph-svg"
        >
          <defs>
            <linearGradient id="bom-grad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stop-color="#4f8cff" />
              <stop offset="100%" stop-color="#2c5dd6" />
            </linearGradient>
            <linearGradient id="project-grad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stop-color="#4f8cff" />
              <stop offset="100%" stop-color="#2c5dd6" />
            </linearGradient>
            <linearGradient id="batch-grad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stop-color="#48bb78" />
              <stop offset="100%" stop-color="#2f855a" />
            </linearGradient>
            <linearGradient id="product-grad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stop-color="#9f7aea" />
              <stop offset="100%" stop-color="#6b46c1" />
            </linearGradient>
            <linearGradient id="sub-grad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stop-color="#f6ad55" />
              <stop offset="100%" stop-color="#c05621" />
            </linearGradient>
            <filter id="glow">
              <feGaussianBlur stdDeviation="3" result="coloredBlur" />
              <feMerge>
                <feMergeNode in="coloredBlur" />
                <feMergeNode in="SourceGraphic" />
              </feMerge>
            </filter>
            <marker id="arrowhead" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto">
              <polygon points="0 0, 8 4, 0 8" fill="#94a3b8" />
            </marker>
          </defs>

          <g class="edges">
            <path
              v-for="(e, i) in graph.edges"
              :key="`e-${i}`"
              :d="edgePath(e)"
              stroke="#94a3b8"
              stroke-width="1.5"
              fill="none"
              marker-end="url(#arrowhead)"
              class="edge-line"
            />
          </g>

          <g class="nodes">
            <g
              v-for="n in graph.nodes"
              :key="n.id"
              :transform="`translate(${n.x}, ${n.y})`"
              class="node-group"
              :class="{ selected: selectedId === n.id }"
              @click="onNodeClick(n)"
            >
              <rect
                :width="n.w"
                :height="n.h"
                rx="8"
                :fill="nodeFill(n)"
                :stroke="selectedId === n.id ? '#0f172a' : n.color"
                :stroke-width="selectedId === n.id ? 3 : 1.5"
                :filter="selectedId === n.id ? 'url(#glow)' : ''"
                class="node-rect"
              />
              <text :x="n.w / 2" y="20" text-anchor="middle" class="node-code" fill="#fff">
                {{ n.code }}
              </text>
              <text :x="n.w / 2" y="40" text-anchor="middle" class="node-name" fill="#fff">
                {{ n.name }}
              </text>
              <text
                v-if="n.item_count > 0"
                :x="n.w - 12"
                :y="n.h - 8"
                text-anchor="end"
                class="node-badge"
                fill="#fff"
              >
                {{ n.item_count }}项
              </text>
            </g>
          </g>
        </svg>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bom-rel-graph {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: #f8fafc;
  color: #1f2937;
}
.state-block {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 64px 16px;
  text-align: center;
  color: #64748b;
  gap: 12px;
}
.state-block.error { color: #dc2626; }
.legend {
  padding: 12px 16px;
  background: #fff;
  border-bottom: 1px solid #e2e8f0;
}
.canvas-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.svg-scroll {
  flex: 1;
  overflow: auto;
  padding: 16px;
  background: #fff;
}
.graph-svg {
  display: block;
  min-width: 600px;
}
.node-group { cursor: pointer; transition: transform 0.15s; }
.node-group:hover .node-rect { filter: drop-shadow(0 4px 8px rgba(79, 140, 255, 0.4)); }
.node-group.selected .node-rect { filter: url(#glow); }
.node-code { font-size: 14px; font-weight: 600; font-family: 'JetBrains Mono', monospace; }
.node-name { font-size: 12px; opacity: 0.9; }
.node-badge { font-size: 11px; font-weight: 500; }
.edge-line { transition: stroke 0.15s; }
.edge-line:hover { stroke: #4f8cff; stroke-width: 2.5; }
</style>
