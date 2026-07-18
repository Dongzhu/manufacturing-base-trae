<script setup lang="ts">
import { computed, ref, h, watch } from 'vue'
import { NSpin, NEmpty, NTag, NTabs, NTabPane, NIcon } from 'naive-ui'
import { useBomStudioStore, type ProjectBOMNode } from '@/stores/bomStudio'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import ApprovalQueue from './components/ApprovalQueue.vue'

const store = useBomStudioStore()

const {
  hoveredItem: hoveredNode,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  handleEnter: handleNodeEnter,
  handleLeave: handleNodeLeave,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<ProjectBOMNode>({ cardClass: 'bom-node-hover-info' })

const levelLabelMap: Record<string, string> = {
  project: '项目级',
  batch: '批次级',
  product: '产品级',
}

const emit = defineEmits<{
  'select-bom': [bomId: string, level: 'project' | 'batch' | 'product']
  'decompose': [parentBom: ProjectBOMNode, targetLevel: 'batch' | 'product']
}>()

function handleSelect(node: ProjectBOMNode) {
  emit('select-bom', node.bom.id, node.level)
}

const roots = computed(() => store.projectBOMTree?.roots || [])

const activeTab = ref<'tree' | 'approvals'>('tree')
const expandedNodes = ref<Set<string>>(new Set())

function findPathToNode(targetId: string, nodes: ProjectBOMNode[]): ProjectBOMNode[] | null {
  for (const node of nodes) {
    if (node.bom.id === targetId) {
      return [node]
    }
    if (node.children?.length) {
      const childPath = findPathToNode(targetId, node.children)
      if (childPath) {
        return [node, ...childPath]
      }
    }
  }
  return null
}

function expandToBom(bomId: string) {
  if (!bomId || !roots.value.length) return
  const path = findPathToNode(bomId, roots.value)
  if (path && path.length > 1) {
    for (let i = 0; i < path.length - 1; i++) {
      expandedNodes.value.add(path[i].bom.id)
    }
    expandedNodes.value = new Set(expandedNodes.value)
  }
}

watch(() => store.currentBomId, (newId) => {
  if (newId) {
    expandToBom(newId)
  }
}, { immediate: true })

watch(() => roots.value.length, () => {
  if (store.currentBomId) {
    expandToBom(store.currentBomId)
  }
})

function toggleExpand(id: string) {
  if (expandedNodes.value.has(id)) {
    expandedNodes.value.delete(id)
  } else {
    expandedNodes.value.add(id)
  }
  expandedNodes.value = new Set(expandedNodes.value)
}

function isExpanded(id: string) {
  return expandedNodes.value.has(id)
}

function handleDecompose(e: MouseEvent, node: ProjectBOMNode, targetLevel: 'batch' | 'product') {
  e.stopPropagation()
  emit('decompose', node, targetLevel)
}

const IconProject = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M3 21h18' }),
  h('path', { d: 'M5 21V7l7-4 7 4v14' }),
  h('path', { d: 'M9 9h1M9 13h1M9 17h1M14 9h1M14 13h1M14 17h1' }),
])

const IconBatch = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '3', y: '8', width: '18', height: '12', rx: '2' }),
  h('path', { d: 'M7 8V5a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v3' }),
  h('path', { d: 'M12 12v4M10 14h4' }),
])

const IconProduct = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('polyline', { points: '3.27 6.96 12 12.01 20.73 6.96' }),
  h('line', { x1: '12', y1: '22.08', x2: '12', y2: '12' }),
])

const IconChevronRight = () => h('svg', { viewBox: '0 0 24 24', width: 12, height: 12, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '9 18 15 12 9 6' }),
])

const IconPlus = () => h('svg', { viewBox: '0 0 24 24', width: 11, height: 11, fill: 'none', stroke: 'currentColor', 'stroke-width': 2.5, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('line', { x1: '12', y1: '5', x2: '12', y2: '19' }),
  h('line', { x1: '5', y1: '12', x2: '19', y2: '12' }),
])

const IconClipboard = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '8', y: '2', width: '8', height: '4', rx: '1', ry: '1' }),
  h('path', { d: 'M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2' }),
])

const iconMap = {
  project: IconProject,
  batch: IconBatch,
  product: IconProduct,
}

const levelColor = {
  project: '#6366f1',
  batch: '#10b981',
  product: '#f59e0b',
}

const levelBgGradient = {
  project: 'linear-gradient(135deg, #818cf8 0%, #4f46e5 100%)',
  batch: 'linear-gradient(135deg, #34d399 0%, #059669 100%)',
  product: 'linear-gradient(135deg, #fbbf24 0%, #d97706 100%)',
}
</script>

<template>
  <div class="bom-left-panel">
    <NTabs v-model:value="activeTab" type="line" size="small" pane-style="padding: 0; height: 100%;">
      <NTabPane name="tree">
        <template #tab>
          <span class="tab-label"><NIcon :size="14"><IconProject /></NIcon> BOM 结构树</span>
        </template>
        <div class="panel-header">
          <span class="panel-title">
            <span class="title-icon-wrap project-icon"><NIcon :size="13"><IconProject /></NIcon></span>
            BOM 结构树
          </span>
          <NTag v-if="store.projectBOMTree" size="small" :bordered="false" type="primary" class="count-tag">
            {{ store.projectBOMTree.total_boms }} 个 BOM
          </NTag>
        </div>

        <NSpin :show="store.projectBOMTreeLoading" size="small">
          <div v-if="store.projectBOMTreeError" class="panel-error">
            <NIcon :size="16" class="error-icon">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="12" r="10"/>
                <line x1="12" y1="8" x2="12" y2="12"/>
                <line x1="12" y1="16" x2="12.01" y2="16"/>
              </svg>
            </NIcon>
            <span>{{ store.projectBOMTreeError }}</span>
          </div>
          <NEmpty v-else-if="!roots.length" description="请选择项目加载 BOM 树" size="small" style="padding: 24px 12px" />
          <div v-else class="bom-tree-wrapper">
            <ul class="bom-tree">
              <li v-for="root in roots" :key="root.bom.id" class="tree-node level-project">
                <div class="node-row-wrapper">
                  <div
                    class="node-row"
                    :class="{ selected: store.currentBomId === root.bom.id }"
                    :style="store.currentBomId === root.bom.id ? { background: levelBgGradient.project } : {}"
                    @click="handleSelect(root)"
                    @mouseenter="(e) => handleNodeEnter(root, e)"
                    @mouseleave="handleNodeLeave"
                  >
                    <button
                      class="expand-btn"
                      @click.stop="toggleExpand(root.bom.id)"
                      v-if="root.children?.length"
                    >
                      <NIcon :size="10" :class="{ 'rotated': isExpanded(root.bom.id) }"><IconChevronRight /></NIcon>
                    </button>
                    <span class="expand-btn-placeholder" v-else></span>
                    <span class="node-icon-wrap" :style="{ color: store.currentBomId === root.bom.id ? 'rgba(255,255,255,0.95)' : levelColor.project }">
                      <NIcon :size="15"><IconProject /></NIcon>
                    </span>
                    <span class="node-label" :title="`${root.bom.bom_no} v${root.bom.version}`">
                      <span class="node-bom-no">{{ root.bom.bom_no }}</span>
                      <span class="node-version">v{{ root.bom.version }}</span>
                    </span>
                    <span class="node-stat" :class="{ 'stat-selected': store.currentBomId === root.bom.id }">{{ root.item_count }} 项</span>
                  </div>
                  <button
                    v-if="!root.children?.length"
                    class="node-action decompose-btn"
                    @click="(e) => handleDecompose(e, root, 'batch')"
                    title="拆解为批次级 BOM"
                  >
                    <NIcon :size="10"><IconPlus /></NIcon>
                  </button>
                </div>
                <Transition name="tree-expand">
                  <ul v-if="root.children?.length && isExpanded(root.bom.id)" class="tree-children">
                    <li v-for="batch in root.children" :key="batch.bom.id" class="tree-node level-batch">
                      <div class="node-row-wrapper">
                        <div
                          class="node-row"
                          :class="{ selected: store.currentBomId === batch.bom.id }"
                          :style="store.currentBomId === batch.bom.id ? { background: levelBgGradient.batch } : {}"
                          @click="handleSelect(batch)"
                          @mouseenter="(e) => handleNodeEnter(batch, e)"
                          @mouseleave="handleNodeLeave"
                        >
                          <button
                            class="expand-btn"
                            @click.stop="toggleExpand(batch.bom.id)"
                            v-if="batch.children?.length"
                          >
                            <NIcon :size="10" :class="{ 'rotated': isExpanded(batch.bom.id) }"><IconChevronRight /></NIcon>
                          </button>
                          <span class="expand-btn-placeholder" v-else></span>
                          <span class="node-icon-wrap" :style="{ color: store.currentBomId === batch.bom.id ? 'rgba(255,255,255,0.95)' : levelColor.batch }">
                            <NIcon :size="14"><IconBatch /></NIcon>
                          </span>
                          <span class="node-label" :title="batch.bom.bom_no">
                            <span class="node-bom-no">{{ batch.bom.bom_no }}</span>
                          </span>
                          <span class="node-stat" :class="{ 'stat-selected': store.currentBomId === batch.bom.id }">{{ batch.item_count }} 项</span>
                        </div>
                        <button
                          v-if="!batch.children?.length"
                          class="node-action decompose-btn"
                          @click="(e) => handleDecompose(e, batch, 'product')"
                          title="拆解为产品级 BOM"
                        >
                          <NIcon :size="10"><IconPlus /></NIcon>
                        </button>
                      </div>
                      <Transition name="tree-expand">
                        <ul v-if="batch.children?.length && isExpanded(batch.bom.id)" class="tree-children">
                          <li v-for="product in batch.children" :key="product.bom.id" class="tree-node level-product">
                            <div class="node-row-wrapper">
                              <div
                                class="node-row"
                                :class="{ selected: store.currentBomId === product.bom.id }"
                                :style="store.currentBomId === product.bom.id ? { background: levelBgGradient.product } : {}"
                                @click="handleSelect(product)"
                                @mouseenter="(e) => handleNodeEnter(product, e)"
                                @mouseleave="handleNodeLeave"
                              >
                                <span class="expand-btn-placeholder"></span>
                                <span class="node-icon-wrap" :style="{ color: store.currentBomId === product.bom.id ? 'rgba(255,255,255,0.95)' : levelColor.product }">
                                  <NIcon :size="14"><IconProduct /></NIcon>
                                </span>
                                <span class="node-label" :title="product.bom.bom_no">
                                  <span class="node-bom-no">{{ product.bom.bom_no }}</span>
                                </span>
                                <span class="node-stat" :class="{ 'stat-selected': store.currentBomId === product.bom.id }">{{ product.item_count }} 项</span>
                              </div>
                            </div>
                          </li>
                        </ul>
                      </Transition>
                    </li>
                  </ul>
                </Transition>
              </li>
            </ul>
          </div>
        </NSpin>
      </NTabPane>

      <NTabPane name="approvals">
        <template #tab>
          <span class="tab-label"><NIcon :size="14"><IconClipboard /></NIcon> 审批<span v-if="store.pendingApprovalCount > 0" class="tab-badge">{{ store.pendingApprovalCount }}</span></span>
        </template>
        <ApprovalQueue />
      </NTabPane>
    </NTabs>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredNode"
      :style="hoverCardStyle"
      class="bom-node-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <div class="bom-hover-header">
          <span class="bom-hover-icon" :style="{ background: levelBgGradient[hoveredNode?.level || 'project'] }">
            <NIcon :size="13">
              <component :is="iconMap[hoveredNode?.level || 'project']" />
            </NIcon>
          </span>
          <span class="bom-hover-level">{{ levelLabelMap[hoveredNode?.level || 'project'] }}</span>
        </div>
        <span class="hover-info-card__code" v-if="hoveredNode?.bom.version">v{{ hoveredNode.bom.version }}</span>
      </template>
      <div class="hover-info-card__title">{{ hoveredNode?.bom.bom_no }}</div>
      <div class="hover-info-card__grid" v-if="hoveredNode">
        <div>
          <dt>物料项数</dt>
          <dd>{{ hoveredNode.item_count }} 项</dd>
        </div>
        <div>
          <dt>子系统数</dt>
          <dd>{{ hoveredNode.subsystem_count }} 个</dd>
        </div>
        <div v-if="hoveredNode.bom.status">
          <dt>状态</dt>
          <dd>{{ hoveredNode.bom.status === 'active' ? '激活' : hoveredNode.bom.status }}</dd>
        </div>
        <div v-if="hoveredNode.has_children">
          <dt>下级BOM</dt>
          <dd>{{ hoveredNode.children?.length || 0 }} 个</dd>
        </div>
      </div>
      <div class="bom-hover-tip" v-if="store.projectBOMTree?.project">
        所属项目：{{ store.projectBOMTree.project.code }} - {{ store.projectBOMTree.project.name }}
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.bom-left-panel {
  height: 100%;
  width: 100%;
  display: flex;
  flex-direction: column;
  font-size: 13px;
  overflow: hidden;
  background: var(--color-bg-elevated);
  color: var(--text-primary);
}

.bom-left-panel :deep(.n-tabs) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.bom-left-panel :deep(.n-tabs-nav) {
  flex-shrink: 0;
}

.bom-left-panel :deep(.n-tabs-pane-wrapper) {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.bom-left-panel :deep(.n-tabs-pane) {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.tab-label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.tab-badge {
  background: linear-gradient(135deg, var(--color-error-hover), var(--color-error));
  color: #fff;
  font-size: 10px;
  min-width: 16px;
  height: 16px;
  border-radius: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0 4px;
  margin-left: 2px;
  font-weight: 600;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
}

.panel-title {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.title-icon-wrap {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  background: linear-gradient(135deg, #818cf8, #4f46e5);
}

.count-tag {
  font-weight: 500;
}

.panel-error {
  padding: 16px 12px;
  color: var(--color-error);
  font-size: 12px;
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.error-icon {
  flex-shrink: 0;
  margin-top: 1px;
}

.bom-tree-wrapper {
  flex: 1 1 auto;
  overflow-y: auto;
  overflow-x: hidden;
  padding: 4px 0;
}

.bom-tree {
  list-style: none;
  padding: 4px 8px 8px;
  margin: 0;
}

.tree-children {
  list-style: none;
  padding-left: 0;
  margin: 0;
  position: relative;
}

.tree-children::before {
  content: '';
  position: absolute;
  left: 15px;
  top: 0;
  bottom: 8px;
  width: 1px;
  background: linear-gradient(180deg, var(--border-color-light) 0%, transparent 100%);
}

.tree-node {
  position: relative;
}

.node-row-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  padding-right: 28px;
}

.tree-children > .tree-node > .node-row-wrapper {
  padding-left: 16px;
}

.tree-children > .tree-node > .node-row-wrapper::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  width: 16px;
  height: 1px;
  background: var(--border-color-light);
}

.node-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 7px 10px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.18s cubic-bezier(0.4, 0, 0.2, 1);
  min-height: 34px;
  color: var(--text-primary);
  background: transparent;
  flex: 1 1 auto;
  position: relative;
  overflow: hidden;
}

.node-row:hover {
  background: var(--color-bg-hover);
}

.node-row.selected {
  color: #fff;
  box-shadow: 0 3px 10px rgba(99, 102, 241, 0.25);
}

.expand-btn {
  width: 16px;
  height: 16px;
  border: none;
  background: transparent;
  color: var(--text-tertiary);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border-radius: 4px;
  flex-shrink: 0;
  transition: all 0.15s ease;
}

.expand-btn:hover {
  background: var(--color-bg-hover);
  color: var(--text-secondary);
}

.expand-btn .rotated {
  transform: rotate(90deg);
}

.expand-btn-placeholder {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
}

.node-icon-wrap {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.node-label {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  display: flex;
  align-items: baseline;
  gap: 4px;
}

.node-bom-no {
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.node-version {
  font-size: 10px;
  opacity: 0.6;
  font-weight: 500;
  flex-shrink: 0;
}

.node-stat {
  font-size: 10px;
  flex-shrink: 0;
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--color-bg-surface);
  color: var(--text-secondary);
  font-weight: 600;
  transition: all 0.15s ease;
}

.node-stat.stat-selected {
  background: rgba(255, 255, 255, 0.2);
  color: rgba(255, 255, 255, 0.9);
}

.node-action {
  position: absolute;
  right: 2px;
  top: 50%;
  transform: translateY(-50%);
  width: 24px;
  height: 24px;
  border: none;
  border-radius: 6px;
  background: var(--color-bg-elevated);
  color: var(--text-secondary);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: all 0.15s ease;
  box-shadow: var(--shadow-sm);
  z-index: 2;
}

.tree-node:hover > .node-row-wrapper > .node-action {
  opacity: 1;
}

.node-action:hover {
  background: linear-gradient(135deg, #6366f1, #4f46e5);
  color: #fff;
  transform: translateY(-50%) scale(1.05);
}

.tree-expand-enter-active,
.tree-expand-leave-active {
  transition: all 0.2s ease;
  overflow: hidden;
}

.tree-expand-enter-from,
.tree-expand-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

.bom-hover-header {
  display: flex;
  align-items: center;
  gap: 8px;
}

.bom-hover-icon {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.bom-hover-level {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.bom-hover-tip {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px dashed var(--border-color-light);
  font-size: 12px;
  color: var(--text-secondary);
}
</style>
