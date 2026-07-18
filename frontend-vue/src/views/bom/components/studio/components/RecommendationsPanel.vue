<script setup lang="ts">
import { computed, h, ref } from 'vue'
import { NTag, NIcon, NEmpty, NCard, NSpace, NBadge, NButton } from 'naive-ui'
import { useBomRecommendations } from '@/composables/useBomRecommendations'
import { useBomStudioStore } from '@/stores/bomStudio'
import type { BOMItemTreeNode } from '@/stores/bomStudio'

const store = useBomStudioStore()

const tree = computed(() => store.bomItemTree as BOMItemTreeNode | null)

const { recommendations, materialSummary } = useBomRecommendations(() => tree.value)

const filterType = ref<string | null>(null)

const filteredRecs = computed(() => {
  if (!filterType.value) return recommendations.value
  return recommendations.value.filter(r => r.type === filterType.value)
})

const makeBuyStats = computed(() => {
  let make = 0, buy = 0, critical = 0
  function walk(n: BOMItemTreeNode) {
    if (n.make_or_buy === 'make' || n.make_or_buy === '自制') make++
    else if (n.make_or_buy === 'buy' || n.make_or_buy === '外购') buy++
    if (n.is_critical || n.is_key_part) critical++
    n.children?.forEach(walk)
  }
  const t = tree.value
  if (t) {
    if (t.children) t.children.forEach(walk)
    else walk(t)
  }
  return { make, buy, critical }
})

const typeLabelMap: Record<string, { label: string; color: string }> = {
  duplicate: { label: '重复物料', color: '#6366f1' },
  long_lead_time: { label: '提前期长', color: '#f59e0b' },
  high_scrap_rate: { label: '损耗率高', color: '#f97316' },
  low_stock_critical: { label: '关键件', color: '#ef4444' },
  common_pattern: { label: '通用模式', color: '#10b981' },
  subsystem_imbalance: { label: '规模不均', color: '#0ea5e9' },
  empty_subsystem: { label: '空子系统', color: '#dc2626' },
}

const typeCounts = computed(() => {
  const counts: Record<string, number> = {}
  for (const r of recommendations.value) {
    counts[r.type] = (counts[r.type] || 0) + 1
  }
  return counts
})

const severityIcon = (severity: string) => {
  if (severity === 'error') return '🔴'
  if (severity === 'warning') return '🟠'
  return '🔵'
}

const IconBulb = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M9 18h6M10 22h4M12 2v1M4.22 4.22l.71.71M1 12h1M20 12h1M18.07 4.93l-.71.71' }),
  h('path', { d: 'M12 6a6 6 0 0 0-4 10.46V18h8v-1.54A6 6 0 0 0 12 6z' }),
])

const IconChart = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('line', { x1: '12', y1: '20', x2: '12', y2: '10' }),
  h('line', { x1: '18', y1: '20', x2: '18', y2: '4' }),
  h('line', { x1: '6', y1: '20', x2: '6', y2: '16' }),
])

function jumpToItem(code: string) {
  if (!code || !store.bomItemTree) return
  const found = findNodeByCode(store.bomItemTree, code)
  if (found) {
    store.selectItem(found.id)
    store.selectItemCrossView(found.id)
  }
}

function findNodeByCode(node: BOMItemTreeNode | null, code: string): BOMItemTreeNode | null {
  if (!node) return null
  if (node.code === code) return node
  for (const child of node.children || []) {
    const r = findNodeByCode(child, code)
    if (r) return r
  }
  return null
}
</script>

<template>
  <div class="rec-panel">
    <div class="rec-header">
      <div class="rec-title">
        <NIcon :size="16" color="#6366f1"><IconBulb /></NIcon>
        <span>智能推荐</span>
        <NBadge
          v-if="recommendations.length"
          :value="recommendations.length"
          :max="99"
          type="warning"
          :show="true"
        />
      </div>
    </div>

    <div v-if="store.currentBomNode?.bom" class="rec-bom-context">
      <span class="context-label">分析对象：</span>
      <span class="context-bom" :title="store.currentBomNode.bom.bom_no">
        {{ store.currentBomNode.bom.bom_no }}
      </span>
      <span v-if="store.currentBomNode.bom.version" class="context-version">
        v{{ store.currentBomNode.bom.version }}
      </span>
    </div>

    <div class="rec-summary">
      <NCard size="small" :bordered="false" class="summary-card">
        <NSpace vertical :size="6">
          <div class="summary-row">
            <span class="summary-label"><NIcon :size="12"><IconChart /></NIcon> 物料种类</span>
            <span class="summary-value">{{ materialSummary.totalMaterials }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">关键/重要件</span>
            <span class="summary-value">{{ makeBuyStats.critical }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">自制/外购</span>
            <span class="summary-value">{{ makeBuyStats.make }} / {{ makeBuyStats.buy }}</span>
          </div>
        </NSpace>
      </NCard>
    </div>

    <div v-if="Object.keys(typeCounts).length > 1" class="rec-filters">
      <NTag
        size="small"
        :bordered="filterType !== null"
        :type="filterType === null ? 'primary' : 'default'"
        @click="filterType = null"
        style="cursor: pointer"
      >
        全部 ({{ recommendations.length }})
      </NTag>
      <NTag
        v-for="(count, type) in typeCounts"
        :key="type"
        size="small"
        :type="filterType === type ? 'primary' : 'default'"
        :bordered="filterType !== type"
        @click="filterType = filterType === type ? null : type"
        style="cursor: pointer"
      >
        {{ typeLabelMap[type]?.label || type }} ({{ count }})
      </NTag>
    </div>

    <div class="rec-list">
      <NEmpty v-if="!tree" description="请先选择 BOM" :size="'small'" />
      <NEmpty v-else-if="!filteredRecs.length" description="暂无建议 ✨ 当前 BOM 结构良好" :size="'small'" />
      <div
        v-for="(rec, i) in filteredRecs"
        :key="i"
        class="rec-card"
        :class="`severity-${rec.severity}`"
      >
        <div class="rec-card-header">
          <span class="rec-icon">{{ severityIcon(rec.severity) }}</span>
          <span class="rec-card-title">{{ rec.title }}</span>
          <NTag size="tiny" :bordered="false" :type="rec.severity === 'warning' ? 'warning' : (rec.severity === 'error' ? 'error' : 'info')">
            {{ typeLabelMap[rec.type]?.label }}
          </NTag>
        </div>
        <div class="rec-card-desc">{{ rec.description }}</div>
        <div v-if="rec.suggestion" class="rec-card-suggestion">
          💡 {{ rec.suggestion }}
        </div>
        <div v-if="rec.targetCode" class="rec-card-actions">
          <NButton size="tiny" quaternary @click="jumpToItem(rec.targetCode)">
            定位到物料
          </NButton>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.rec-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: #ffffff;
  overflow: hidden;
}

.rec-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid #e2e8f0;
  background: linear-gradient(to right, #f8fafc, #ffffff);
  flex-shrink: 0;
}

.rec-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: #1e293b;
}

.rec-summary {
  padding: 8px 12px;
  flex-shrink: 0;
}

.rec-bom-context {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
  font-size: 12px;
  flex-shrink: 0;
}

.context-label {
  color: #64748b;
  flex-shrink: 0;
}

.context-bom {
  color: #1e293b;
  font-weight: 600;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}

.context-version {
  color: #6366f1;
  font-weight: 500;
  flex-shrink: 0;
}

.summary-card {
  background: linear-gradient(135deg, #eef2ff 0%, #f0f9ff 100%);
  border: 1px solid #e0e7ff;
}

.summary-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
}

.summary-label {
  color: #64748b;
  display: flex;
  align-items: center;
  gap: 4px;
}

.summary-value {
  color: #1e293b;
  font-weight: 600;
  font-size: 13px;
}

.rec-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding: 6px 12px;
  border-bottom: 1px solid #f1f5f9;
  flex-shrink: 0;
}

.rec-list {
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 8px 12px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.rec-card {
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: all 0.2s ease;
}

.rec-card:hover {
  border-color: #6366f1;
  box-shadow: 0 2px 12px rgba(99, 102, 241, 0.1);
  transform: translateY(-1px);
}

.rec-card.severity-warning {
  border-left: 3px solid #f59e0b;
}

.rec-card.severity-error {
  border-left: 3px solid #ef4444;
}

.rec-card.severity-info {
  border-left: 3px solid #6366f1;
}

.rec-card-header {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}

.rec-icon {
  font-size: 12px;
}

.rec-card-title {
  flex: 1 1 auto;
  font-weight: 600;
  color: #1e293b;
  line-height: 1.4;
}

.rec-card-desc {
  font-size: 11px;
  color: #64748b;
  line-height: 1.5;
}

.rec-card-suggestion {
  font-size: 11px;
  color: #6366f1;
  background: #eef2ff;
  padding: 4px 8px;
  border-radius: 4px;
  line-height: 1.5;
}

.rec-card-actions {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 768px) {
  .rec-header,
  .rec-summary,
  .rec-filters,
  .rec-list {
    padding-left: 8px;
    padding-right: 8px;
  }
}
</style>
