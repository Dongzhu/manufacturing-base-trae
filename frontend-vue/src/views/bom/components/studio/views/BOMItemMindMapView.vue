<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NSpin, NEmpty, NTag, NSpace, NButton, NInput, NModal, NForm, NFormItem, NSelect, NInputNumber, NSwitch } from 'naive-ui'
import { useBomStudioStore, type BOMItemTreeNode } from '@/stores/bomStudio'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

defineOptions({
  name: 'BOMItemMindMapView'
})

const props = defineProps<{
  node?: BOMItemTreeNode
  isRoot?: boolean
  isChild?: boolean
  depth?: number
}>()

const emit = defineEmits<{
  'select': [node: BOMItemTreeNode]
  'toggle': [node: BOMItemTreeNode]
  'hover-enter': [node: BOMItemTreeNode, e: MouseEvent]
  'hover-leave': [e: MouseEvent]
}>()

const store = useBomStudioStore()
const searchKeyword = ref('')

const formData = ref<BOMItemTreeNode>({
  id: '',
  code: '',
  name: '',
  spec: '',
  level: 1,
  level_label: '',
  node_type: 'item',
  quantity: 1,
  unit: '个',
  make_or_buy: 'buy',
  material_type: '',
  position_no: '',
  process_stage: '',
  workstation: '',
  scrap_rate: 0,
  lead_time_days: 0,
  is_key_part: false,
  is_critical: false,
  is_virtual: false,
  is_auxiliary: false,
  remark: '',
  sort_order: 0,
  has_children: false,
  item_count: 0,
  children: [],
})

watch(() => store.editFormData, (newData) => {
  if (newData) {
    formData.value = { ...newData }
  }
}, { immediate: true })

function saveEdit() {
  if (!formData.value.name) {
    return
  }
  store.editFormData = { ...formData.value }
  store.saveEdit()
}

const {
  hoveredItem,
  cardStyle,
  isVisible: hoverVisible,
  handleEnter,
  handleLeave,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<BOMItemTreeNode>({ cardClass: 'bom-item-mindmap-hover' })

const nodeTypeConfig: Record<string, { color: string; bg: string; label: string; icon: string }> = {
  root: { color: '#6366f1', bg: 'linear-gradient(135deg, #6366f1 0%, #4338ca 100%)', label: 'BOM根', icon: '📦' },
  subsystem: { color: '#0ea5e9', bg: 'linear-gradient(135deg, #0ea5e9 0%, #0369a1 100%)', label: '子系统', icon: '🗂️' },
  item: { color: '#10b981', bg: 'linear-gradient(135deg, #10b981 0%, #047857 100%)', label: '组件', icon: '🔧' },
  part: { color: '#f59e0b', bg: 'linear-gradient(135deg, #f59e0b 0%, #b45309 100%)', label: '零件', icon: '⚙️' },
}

function getNodeConfig(node: BOMItemTreeNode) {
  if (node.is_virtual && node.is_auxiliary) {
    return { color: '#f59e0b', bg: 'linear-gradient(135deg, #f59e0b 0%, #d97706 100%)', icon: '📦', label: '辅材包' }
  }
  const base = nodeTypeConfig[node.node_type] || nodeTypeConfig.part
  if (node.level >= 6) {
    return { ...base, color: '#ef4444', bg: 'linear-gradient(135deg, #ef4444 0%, #b91c1c 100%)', icon: '🧱', label: node.level_label }
  }
  if (node.level >= 5) {
    return { ...base, color: '#8b5cf6', bg: 'linear-gradient(135deg, #8b5cf6 0%, #6d28d9 100%)', icon: '🔩', label: node.level_label }
  }
  return { ...base, label: node.level_label }
}

function formatNumber(num: number): string {
  return Number(num || 0).toFixed(2).replace(/\.?0+$/, '')
}

function isExpanded(nodeId: string): boolean {
  return store.expandedItemKeys.has(nodeId)
}

function isSelected(nodeId: string): boolean {
  return store.selectedItemId === nodeId || store.crossViewSelectedItemId === nodeId
}

function toggleExpand(node: BOMItemTreeNode, e: MouseEvent) {
  e.stopPropagation()
  if (node.has_children) {
    store.toggleItemExpanded(node.id)
    emit('toggle', node)
  }
}

function selectNode(node: BOMItemTreeNode) {
  store.selectItemCrossView(node.id)
  emit('select', node)
}

const depthOptions = [
  { label: '第1层 - BOM根', value: 1 },
  { label: '第2层 - 子系统', value: 2 },
  { label: '第3层 - 组件', value: 3 },
  { label: '第4层 - 零件', value: 4 },
  { label: '第5层 - 配件', value: 5 },
  { label: '第6层 - 原材料', value: 6 },
  { label: '第7层 - 辅料', value: 7 },
]

const unitOptions = ['个', '件', '套', '米', '千克', '克', '升', '毫升', '平方米', '立方米', '根', '支', '卷', '箱']
const makeOrBuyOptions = [
  { label: '自制', value: 'make' },
  { label: '外购', value: 'buy' },
]

function showContextMenu(node: BOMItemTreeNode, e: MouseEvent) {
  e.preventDefault()
  e.stopPropagation()
  store.showContextMenu(node, { x: e.clientX, y: e.clientY })
}

function openEditDialog(node: BOMItemTreeNode) {
  store.openEditDialog(node)
}

function openAddChildDialog(parentNode: BOMItemTreeNode) {
  store.openAddChildDialog(parentNode)
}

function deleteNode(node: BOMItemTreeNode) {
  if (!node.id) return
  store.hideContextMenu()
  store.deleteBOMItem(node.id)
}

function matchesSearch(node: BOMItemTreeNode, keyword: string): boolean {
  if (!keyword) return true
  const kw = keyword.toLowerCase()
  if (node.code?.toLowerCase().includes(kw)) return true
  if (node.name?.toLowerCase().includes(kw)) return true
  if (node.spec?.toLowerCase().includes(kw)) return true
  return false
}

function filterTree(node: BOMItemTreeNode, keyword: string): BOMItemTreeNode | null {
  if (!keyword) return node
  const selfMatch = matchesSearch(node, keyword)
  const filteredChildren = (node.children || [])
    .map(c => filterTree(c, keyword))
    .filter((c): c is BOMItemTreeNode => c !== null)
  if (selfMatch || filteredChildren.length > 0) {
    return { ...node, children: filteredChildren, has_children: filteredChildren.length > 0, item_count: filteredChildren.length }
  }
  return null
}

const isRootView = computed(() => !props.node)
const treeRoot = computed(() => props.node || store.bomItemTree)

const filteredTree = computed(() => {
  if (!treeRoot.value) return null
  return filterTree(treeRoot.value, searchKeyword.value)
})

const itemStats = computed(() => {
  let subsystems = 0, components = 0, parts = 0, total = 0, keyParts = 0
  function walk(n: BOMItemTreeNode) {
    total++
    if (n.node_type === 'subsystem') subsystems++
    else if (n.node_type === 'item') components++
    else if (n.node_type === 'part') parts++
    if (n.is_key_part || n.is_critical) keyParts++
    n.children?.forEach(walk)
  }
  if (treeRoot.value) walk(treeRoot.value)
  return { subsystems, components, parts, total: Math.max(0, total - 1), keyParts }
})

function collectAllIds(node: BOMItemTreeNode, set: Set<string>) {
  set.add(node.id)
  node.children?.forEach(c => collectAllIds(c, set))
}

function expandAll() {
  if (treeRoot.value) {
    collectAllIds(treeRoot.value, store.expandedItemKeys)
  }
}

function collapseAll() {
  store.expandedItemKeys.clear()
  if (treeRoot.value) {
    store.expandedItemKeys.add(treeRoot.value.id)
  }
}

function findMatchPaths(node: BOMItemTreeNode, keyword: string, path: string[], matchedPaths: string[][]): boolean {
  const currentPath = [...path, node.id]
  const selfMatch = matchesSearch(node, keyword)
  let childMatch = false
  if (node.children?.length) {
    for (const child of node.children) {
      if (findMatchPaths(child, keyword, currentPath, matchedPaths)) {
        childMatch = true
      }
    }
  }
  if (selfMatch || childMatch) {
    if (selfMatch) {
      matchedPaths.push(currentPath)
    }
    return true
  }
  return false
}

watch(searchKeyword, (kw) => {
  if (!treeRoot.value) return
  if (!kw) {
    store.expandInitialLevel()
    return
  }
  const matchedPaths: string[][] = []
  findMatchPaths(treeRoot.value, kw, [], matchedPaths)
  for (const path of matchedPaths) {
    path.forEach(id => store.expandedItemKeys.add(id))
  }
})

function onNodeHoverEnter(n: BOMItemTreeNode, e: MouseEvent) {
  handleEnter(n, e)
  emit('hover-enter', n, e)
}

function onNodeHoverLeave(e: MouseEvent) {
  handleLeave(e)
  emit('hover-leave', e)
}

function onChildSelect(node: BOMItemTreeNode) {
  store.selectItemCrossView(node.id)
  emit('select', node)
}

function onChildToggle(node: BOMItemTreeNode) {
  emit('toggle', node)
}

function onChildHoverEnter(node: BOMItemTreeNode, e: MouseEvent) {
  handleEnter(node, e)
  emit('hover-enter', node, e)
}

function onChildHoverLeave(e: MouseEvent) {
  handleLeave(e)
  emit('hover-leave', e)
}
</script>

<template>
  <div v-if="isRootView" class="bom-item-mindmap">
    <div class="mindmap-toolbar">
      <div class="toolbar-left">
        <span class="mindmap-title">
          <span style="margin-right: 6px;">🌳</span>
          物料结构
        </span>
        <NTag v-if="store.bomItemTree" size="small" type="default" :bordered="false" class="bom-code-tag">
          {{ store.bomItemTree.code }}
        </NTag>
      </div>
      <div class="toolbar-center">
        <NInput
          v-model:value="searchKeyword"
          placeholder="搜索物料编码/名称..."
          size="small"
          clearable
          class="search-input"
        />
      </div>
      <div class="toolbar-right">
        <NSpace :size="3" align="center">
          <span class="stat-badge subsystem">{{ itemStats.subsystems }}子系统</span>
          <span class="stat-badge component">{{ itemStats.components }}组件</span>
          <span class="stat-badge part">{{ itemStats.parts }}零件</span>
          <span class="stat-badge total">{{ itemStats.keyParts }}关键件</span>
          <span class="toolbar-divider"></span>
          <NButton size="tiny" quaternary @click="expandAll">展开</NButton>
          <NButton size="tiny" quaternary @click="collapseAll">折叠</NButton>
        </NSpace>
      </div>
    </div>

    <div class="mindmap-tree-container">
      <NSpin :show="store.bomItemTreeLoading" size="medium">
        <NEmpty
          v-if="!filteredTree && !store.bomItemTreeLoading"
          description="请选择 BOM 查看物料结构"
          size="small"
          style="padding: 40px 12px"
        />
        <div v-else-if="filteredTree" class="mindmap-tree-scroll">
          <div class="mindmap-tree">
            <BOMItemMindMapView
              :node="filteredTree"
              :is-root="true"
              :depth="0"
              @select="onChildSelect"
              @toggle="onChildToggle"
              @hover-enter="onChildHoverEnter"
              @hover-leave="onChildHoverLeave"
            />
          </div>
        </div>
      </NSpin>
    </div>

    <HoverInfoCard
      :visible="hoverVisible && !!hoveredItem"
      :style="cardStyle"
      class="bom-item-mindmap-hover"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header v-if="hoveredItem">
        <div class="hover-card-header">
          <span
            class="hover-card-icon"
            :style="{ background: getNodeConfig(hoveredItem).bg }"
          >
            {{ getNodeConfig(hoveredItem).icon }}
          </span>
          <span class="hover-card-level">{{ hoveredItem.level_label }}</span>
        </div>
        <span class="hover-info-card__code">{{ hoveredItem.code }}</span>
      </template>
      <div class="hover-info-card__title" v-if="hoveredItem">{{ hoveredItem.name }}</div>
      <div class="hover-info-card__grid" v-if="hoveredItem">
        <div v-if="hoveredItem.spec">
          <dt>规格</dt>
          <dd :title="hoveredItem.spec">{{ hoveredItem.spec }}</dd>
        </div>
        <div>
          <dt>数量</dt>
          <dd>{{ formatNumber(hoveredItem.quantity) }} {{ hoveredItem.unit }}</dd>
        </div>
        <div v-if="hoveredItem.make_or_buy">
          <dt>制造/采购</dt>
          <dd>{{ hoveredItem.make_or_buy === 'make' ? '自制' : '外购' }}</dd>
        </div>
        <div v-if="hoveredItem.material_type">
          <dt>物料类型</dt>
          <dd>{{ hoveredItem.material_type }}</dd>
        </div>
        <div v-if="hoveredItem.process_stage">
          <dt>工序</dt>
          <dd>{{ hoveredItem.process_stage }}</dd>
        </div>
        <div v-if="hoveredItem.has_children">
          <dt>下级项数</dt>
          <dd>{{ hoveredItem.item_count }} 项</dd>
        </div>
      </div>
      <div
        v-if="hoveredItem && (hoveredItem.is_key_part || hoveredItem.is_critical || hoveredItem.is_virtual || hoveredItem.is_auxiliary)"
        class="hover-card-tags"
      >
        <NTag v-if="hoveredItem.is_key_part" size="tiny" type="warning" :bordered="false">关键件</NTag>
          <NTag v-if="hoveredItem.is_critical" size="tiny" type="error" :bordered="false">重要件</NTag>
          <NTag v-if="hoveredItem.is_virtual" size="tiny" type="info" :bordered="false">虚拟件</NTag>
          <NTag v-if="hoveredItem.is_auxiliary" size="tiny" type="default" :bordered="false">辅料</NTag>
        </div>
      </HoverInfoCard>

      <Teleport to="body">
        <div
          v-if="store.contextMenuVisible"
          class="mindmap-context-menu"
          :style="{ left: store.contextMenuPosition.x + 'px', top: store.contextMenuPosition.y + 'px' }"
          @click.stop="store.hideContextMenu"
          @mouseleave="store.hideContextMenu"
        >
          <div class="context-menu-item" @click="openEditDialog(store.contextMenuNode!)">
            <span class="context-menu-icon">✏️</span>
            <span>编辑</span>
          </div>
          <div class="context-menu-item" @click="openAddChildDialog(store.contextMenuNode!)">
            <span class="context-menu-icon">➕</span>
            <span>添加子项</span>
          </div>
          <div class="context-menu-divider"></div>
          <div class="context-menu-item danger" @click="deleteNode(store.contextMenuNode!)">
            <span class="context-menu-icon">🗑️</span>
            <span>删除</span>
          </div>
        </div>
      </Teleport>

      <Teleport to="body">
        <NModal v-model:show="store.editModalVisible" preset="card" style="width: 560px;" :title="formData.id ? '编辑物料' : '添加物料'">
          <NForm :model="formData" size="small">
            <div class="form-grid">
              <NFormItem label="物料编码" required>
                <NInput v-model:value="formData.code" placeholder="输入物料编码" />
              </NFormItem>
              <NFormItem label="物料名称" required>
                <NInput v-model:value="formData.name" placeholder="输入物料名称" />
              </NFormItem>
              <NFormItem label="规格型号">
                <NInput v-model:value="formData.spec" placeholder="输入规格型号" />
              </NFormItem>
              <NFormItem label="层级">
                <NSelect v-model:value="formData.level" :options="depthOptions" />
              </NFormItem>
              <NFormItem label="数量">
                <NInputNumber v-model:value="formData.quantity" :min="0" :precision="4" style="width: 100%;" />
              </NFormItem>
              <NFormItem label="单位">
                <NSelect v-model:value="formData.unit" :options="unitOptions.map(u => ({ label: u, value: u }))" />
              </NFormItem>
              <NFormItem label="位号">
                <NInput v-model:value="formData.position_no" placeholder="如：R1, C2, U3" />
              </NFormItem>
              <NFormItem label="制造/采购">
                <NSelect v-model:value="formData.make_or_buy" :options="makeOrBuyOptions" />
              </NFormItem>
              <NFormItem label="工艺阶段">
                <NInput v-model:value="formData.process_stage" placeholder="如：SMT贴片、注塑成型" />
              </NFormItem>
              <NFormItem label="工位">
                <NInput v-model:value="formData.workstation" placeholder="输入工位编号" />
              </NFormItem>
              <NFormItem label="报废率(%)">
                <NInputNumber v-model:value="formData.scrap_rate" :min="0" :max="100" :precision="2" style="width: 100%;" />
              </NFormItem>
              <NFormItem label="交期(天)">
                <NInputNumber v-model:value="formData.lead_time_days" :min="0" style="width: 100%;" />
              </NFormItem>
            </div>
            <div class="form-switches">
              <NSpace>
                <NSwitch v-model:value="formData.is_key_part" />
                <span>关键件</span>
              </NSpace>
              <NSpace>
                <NSwitch v-model:value="formData.is_critical" />
                <span>重要件</span>
              </NSpace>
              <NSpace>
                <NSwitch v-model:value="formData.is_virtual" />
                <span>虚拟件</span>
              </NSpace>
              <NSpace>
                <NSwitch v-model:value="formData.is_auxiliary" />
                <span>辅料</span>
              </NSpace>
            </div>
            <NFormItem label="备注">
              <NInput v-model:value="formData.remark" type="textarea" placeholder="输入备注信息" :rows="3" />
            </NFormItem>
          </NForm>
          <template #action>
            <NButton @click="store.closeEditDialog">取消</NButton>
            <NButton type="primary" @click="saveEdit">保存</NButton>
          </template>
        </NModal>
      </Teleport>
    </div>

  <div
    v-else-if="node"
    class="mindmap-node-wrapper"
    :class="{ 'is-root': isRoot, 'is-selected': isSelected(node.id) }"
    :style="{ paddingLeft: isRoot ? '0' : '28px' }"
  >
    <div class="mindmap-connector"></div>
    <div
      class="mindmap-node"
      :class="[
        `node-${node.node_type}`,
        {
          'has-children': node.has_children && node.children?.length,
          'is-expanded': isExpanded(node.id),
          'is-selected': isSelected(node.id),
          'is-aux-pkg': node.is_virtual && node.is_auxiliary
        }
      ]"
      @click="selectNode(node)"
      @mouseenter="onNodeHoverEnter(node, $event)"
      @mouseleave="onNodeHoverLeave($event)"
      @contextmenu="showContextMenu(node, $event)"
    >
      <button
        v-if="node.has_children && node.children?.length"
        class="mindmap-expand-btn"
        :style="{ color: getNodeConfig(node).color }"
        @click="toggleExpand(node, $event)"
      >
        <svg v-if="!isExpanded(node.id)" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="9 18 15 12 9 6" />
        </svg>
        <svg v-else viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="6 9 12 15 18 9" />
        </svg>
      </button>
      <span v-else class="mindmap-expand-placeholder"></span>

      <span class="mindmap-node-icon" :style="{ background: getNodeConfig(node).bg }">
        {{ getNodeConfig(node).icon }}
      </span>

      <div class="mindmap-node-content">
        <div class="mindmap-node-main">
          <span class="mindmap-node-code" :title="node.code">{{ node.code }}</span>
          <span class="mindmap-node-name" :title="node.name">{{ node.name }}</span>
          <span v-if="node.spec" class="mindmap-node-spec" :title="node.spec">{{ node.spec }}</span>
        </div>
        <div class="mindmap-node-meta">
          <span class="mindmap-node-qty">
            <span class="qty-num">{{ Number.isInteger(node.quantity) ? node.quantity : formatNumber(node.quantity) }}</span>
            <span class="qty-unit">{{ node.unit }}</span>
          </span>
          <span v-if="node.is_key_part" class="mindmap-node-tag key">关键</span>
          <span v-if="node.is_critical" class="mindmap-node-tag critical">重要</span>
          <span v-if="node.is_auxiliary" class="mindmap-node-tag aux">辅料</span>
          <span
            v-if="node.has_children && node.children?.length"
            class="mindmap-node-count"
            :style="{ color: getNodeConfig(node).color, background: getNodeConfig(node).color + '14' }"
          >
            {{ node.item_count }}项
          </span>
        </div>
      </div>

      <div class="mindmap-node-meta">
        <span v-if="node.material_type" class="meta-type">{{ node.material_type }}</span>
        <span v-if="node.make_or_buy" class="meta-make">{{ node.make_or_buy === 'make' ? '自制' : '外购' }}</span>
      </div>
    </div>

    <div v-if="node.has_children && node.children?.length && isExpanded(node.id)" class="mindmap-children">
      <BOMItemMindMapView
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :is-root="false"
        :depth="(depth || 0) + 1"
        @select="onChildSelect"
        @toggle="onChildToggle"
        @hover-enter="onChildHoverEnter"
        @hover-leave="onChildHoverLeave"
      />
    </div>
  </div>
</template>

<style scoped>
.bom-item-mindmap {
  flex: 1 1 auto;
  height: 0;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-base);
  overflow: hidden;
  color: var(--text-primary);
}

.mindmap-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
}

.mindmap-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  gap: 10px;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.toolbar-center {
  flex: 1;
  max-width: 300px;
  min-width: 100px;
}

.toolbar-right {
  flex-shrink: 0;
}

.search-input {
  width: 100%;
}

.bom-code-tag {
  font-family: 'SF Mono', 'Consolas', monospace;
  font-size: 11px !important;
}

.stat-badge {
  display: inline-flex;
  align-items: center;
  font-size: 11px;
  font-weight: 600;
  padding: 2px 7px;
  border-radius: 4px;
}

.stat-badge.subsystem {
  background: #f0f9ff;
  color: #0284c7;
}
html[data-theme="dark"] .stat-badge.subsystem,
html:not([data-theme="light"]) .stat-badge.subsystem {
  background: rgba(2, 132, 199, 0.15);
  color: #38bdf8;
}

.stat-badge.component {
  background: #f0fdf4;
  color: #059669;
}
html[data-theme="dark"] .stat-badge.component,
html:not([data-theme="light"]) .stat-badge.component {
  background: rgba(5, 150, 105, 0.15);
  color: #34d399;
}

.stat-badge.part {
  background: #fffbeb;
  color: #d97706;
}
html[data-theme="dark"] .stat-badge.part,
html:not([data-theme="light"]) .stat-badge.part {
  background: rgba(217, 119, 6, 0.15);
  color: #fbbf24;
}

.stat-badge.total {
  background: #fef2f2;
  color: #dc2626;
}
html[data-theme="dark"] .stat-badge.total,
html:not([data-theme="light"]) .stat-badge.total {
  background: rgba(220, 38, 38, 0.15);
  color: #f87171;
}

.toolbar-divider {
  display: inline-block;
  width: 1px;
  height: 16px;
  background: var(--border-color);
  margin: 0 4px;
}

.mindmap-tree-container {
  flex: 1 1 auto;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
  position: relative;
}

.mindmap-tree-scroll {
  height: 100%;
  width: 100%;
  overflow-y: auto;
  overflow-x: auto;
  padding: 16px 20px;
}

.mindmap-tree {
  min-width: fit-content;
  min-height: min-content;
}

.mindmap-node-wrapper {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.mindmap-node-wrapper:not(.is-root) {
  padding-left: 28px;
}
.mindmap-connector {
  position: absolute;
  left: 13px;
  top: 0;
  bottom: 12px;
  width: 2px;
  background: rgba(148, 163, 184, 0.5);
  border-radius: 1px;
}
.mindmap-node-wrapper:not(.is-root) > .mindmap-connector::before {
  content: '';
  position: absolute;
  left: 0;
  top: 20px;
  width: 16px;
  height: 2px;
  background: rgba(148, 163, 184, 0.5);
  border-radius: 1px;
}
.mindmap-node-wrapper:not(.is-root):last-child > .mindmap-connector {
  height: 36px;
}
html[data-theme="dark"] .mindmap-connector,
html:not([data-theme="light"]) .mindmap-connector {
  background: rgba(148, 163, 184, 0.3);
}
html[data-theme="dark"] .mindmap-node-wrapper:not(.is-root) > .mindmap-connector::before,
html:not([data-theme="light"]) .mindmap-node-wrapper:not(.is-root) > .mindmap-connector::before {
  background: rgba(148, 163, 184, 0.3);
}

.mindmap-node {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px 8px 8px;
  background: var(--color-bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.15s ease;
  position: relative;
  min-width: 300px;
  box-shadow: 0 1px 2px rgba(0,0,0,0.04);
}
.mindmap-node:hover {
  border-color: var(--text-tertiary);
  box-shadow: 0 4px 12px rgba(0,0,0,0.08);
  transform: translateY(-1px);
}
.mindmap-node.is-selected {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.15), 0 4px 12px rgba(99, 102, 241, 0.2);
}
.mindmap-node.is-aux-pkg {
  background: linear-gradient(135deg, #fef3c7 0%, #fde68a 100%);
  border: 2px dashed #f59e0b;
  border-radius: 10px;
}
.mindmap-node.is-aux-pkg:hover {
  border-color: #d97706;
  box-shadow: 0 4px 12px rgba(245, 158, 11, 0.25);
}
.mindmap-node.is-aux-pkg .mindmap-node-name {
  color: #92400e;
  font-weight: 700;
}
.mindmap-node.is-aux-pkg .mindmap-node-code {
  background: rgba(245, 158, 11, 0.2);
  color: #92400e;
}
.mindmap-node.is-aux-pkg .mindmap-node-spec {
  color: #a16207;
}
.mindmap-node.is-root {
  background: linear-gradient(135deg, #6366f1 0%, #4338ca 100%);
  border-color: #4f46e5;
  min-width: 340px;
  padding: 10px 16px 10px 10px;
  position: relative;
  overflow: hidden;
}
.mindmap-node.is-root::after {
  content: '';
  position: absolute;
  inset: 0;
  background: rgba(0,0,0,0.12);
  border-radius: 10px;
  pointer-events: none;
}
.mindmap-node.is-root > * {
  position: relative;
  z-index: 1;
}
.mindmap-node.is-root .mindmap-node-code {
  color: rgba(255,255,255,0.9);
  background: rgba(255,255,255,0.2);
}
.mindmap-node.is-root .mindmap-node-name {
  color: #ffffff;
}
.mindmap-node.is-root .mindmap-node-spec {
  color: rgba(255,255,255,0.8);
}
.mindmap-node.is-root .mindmap-node-qty {
  color: rgba(255,255,255,0.85);
}
.mindmap-node.is-root .qty-num {
  color: #ffffff;
}
.mindmap-node.is-root .qty-unit {
  color: rgba(255,255,255,0.78);
}
.mindmap-node.is-root .mindmap-expand-btn {
  background: rgba(255,255,255,0.2);
  color: rgba(255,255,255,0.9);
}
.mindmap-node.is-root .mindmap-expand-btn:hover {
  background: rgba(255,255,255,0.3);
}
.mindmap-node.is-root .meta-type {
  color: #bbf7d0;
}
.mindmap-node.is-root .meta-make {
  color: rgba(255,255,255,0.78);
}
.mindmap-node.is-root .mindmap-node-count {
  background: rgba(255,255,255,0.2) !important;
  color: rgba(255,255,255,0.9) !important;
}
html[data-theme="dark"] .mindmap-node.is-root,
html:not([data-theme="light"]) .mindmap-node.is-root {
  background: linear-gradient(135deg, #6366f1 0%, #4338ca 100%);
  border-color: #4f46e5;
}

.mindmap-expand-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  background: var(--color-bg-surface);
  border-radius: 6px;
  cursor: pointer;
  flex-shrink: 0;
  transition: all 0.15s ease;
  color: var(--text-secondary);
}
.mindmap-expand-btn:hover { background: var(--color-bg-hover); }
.mindmap-expand-placeholder { width: 24px; height: 24px; flex-shrink: 0; }

.mindmap-node-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  flex-shrink: 0;
  color: #ffffff;
}
.mindmap-node-content {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.mindmap-node-main {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  min-width: 0;
}
.mindmap-node-code {
  font-size: 12px;
  font-weight: 700;
  color: var(--text-primary);
  font-family: 'SF Mono', 'Consolas', monospace;
  background: var(--color-bg-surface);
  padding: 2px 6px;
  border-radius: 4px;
  white-space: nowrap;
}
.mindmap-node-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 180px;
}
.mindmap-node-spec {
  font-size: 11px;
  color: var(--text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 150px;
}
.mindmap-node-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.mindmap-node-qty {
  display: inline-flex;
  align-items: baseline;
  gap: 2px;
  font-size: 12px;
  color: var(--text-secondary);
}
.qty-num { font-weight: 600; color: var(--text-primary); }
.qty-unit { font-size: 10px; color: var(--text-secondary); }
.mindmap-node-tag {
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 4px;
  font-weight: 500;
}
.mindmap-node-tag.key { background: #fef3c7; color: #d97706; }
.mindmap-node-tag.critical { background: #fee2e2; color: #dc2626; }
.mindmap-node-tag.aux { background: var(--color-bg-surface); color: var(--text-secondary); }
html[data-theme="dark"] .mindmap-node-tag.key,
html:not([data-theme="light"]) .mindmap-node-tag.key {
  background: rgba(217, 119, 6, 0.2);
  color: #fbbf24;
}
html[data-theme="dark"] .mindmap-node-tag.critical,
html:not([data-theme="light"]) .mindmap-node-tag.critical {
  background: rgba(220, 38, 38, 0.2);
  color: #f87171;
}
.mindmap-node-count {
  font-size: 10px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 6px;
}
.mindmap-node-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 2px;
  flex-shrink: 0;
}
.meta-type { font-size: 13px; font-weight: 700; color: #059669; }
.meta-make { font-size: 10px; color: var(--text-secondary); }
html[data-theme="dark"] .meta-type,
html:not([data-theme="light"]) .meta-type {
  color: #34d399;
}

.mindmap-children {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-top: 0;
}

.hover-card-header {
  display: flex;
  align-items: center;
  gap: 8px;
}
.hover-card-icon {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
}
.hover-card-level {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}
.hover-card-tags {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px dashed var(--border-color-light);
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.hover-info-card__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 12px;
  font-size: 12px;
}
.hover-info-card__grid dt { font-size: 12px; font-weight: 500; margin-bottom: 2px; }
.hover-info-card__grid dd {
  color: var(--text-primary);
  font-weight: 500;
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 768px) {
  .mindmap-toolbar {
    flex-wrap: wrap;
    gap: 6px;
  }
  .toolbar-center {
    order: 3;
    min-width: 100%;
    max-width: 100%;
  }
  .mindmap-node { min-width: 260px; }
  .mindmap-node.is-root { min-width: 300px; }
  .mindmap-node-name { max-width: 120px; }
  .mindmap-node-spec { max-width: 100px; }
}

:global(.mindmap-context-menu) {
  position: fixed;
  z-index: 10000;
  background: var(--color-bg-elevated);
  border-radius: 10px;
  box-shadow: var(--shadow-lg);
  padding: 4px;
  min-width: 160px;
  border: 1px solid var(--border-color);
}

:global(.context-menu-item) {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  font-size: 13px;
  color: var(--text-primary);
  cursor: pointer;
  border-radius: 6px;
  transition: all 0.12s ease;
}
:global(.context-menu-item:hover) {
  background: var(--color-bg-hover);
  color: var(--text-primary);
}
:global(.context-menu-item.danger) {
  color: var(--color-error);
}
:global(.context-menu-item.danger:hover) {
  background: #fef2f2;
}
:global(html[data-theme="dark"] .context-menu-item.danger:hover),
:global(html:not([data-theme="light"]) .context-menu-item.danger:hover) {
  background: rgba(220, 38, 38, 0.1);
}

:global(.context-menu-icon) {
  font-size: 14px;
}

:global(.context-menu-divider) {
  height: 1px;
  background: var(--border-color);
  margin: 4px 0;
}

:global(.form-grid) {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

:global(.form-switches) {
  display: flex;
  gap: 16px;
  margin-bottom: 12px;
  padding: 10px;
  background: var(--color-bg-surface);
  border-radius: 8px;
}

:global(.form-switches) :global(span) {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-secondary);
}
</style>
