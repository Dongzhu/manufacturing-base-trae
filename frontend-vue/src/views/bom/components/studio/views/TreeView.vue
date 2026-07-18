<script setup lang="ts">
import { computed, h, ref, watch } from 'vue'
import { NTree, NInput, NSpace, NTag, NIcon, NButton, NModal, NForm, NFormItem, NInputNumber } from 'naive-ui'
import { useMessage } from 'naive-ui'
import type { TreeOption } from 'naive-ui'
import { useBomStudioStore, type ProjectBOMNode, type BomScope, type BOMInfo } from '@/stores/bomStudio'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import BOMItemMindMapView from './BOMItemMindMapView.vue'
import ViewState from '../components/ViewState.vue'

const message = useMessage()

const store = useBomStudioStore()

function isDarkTheme(): boolean {
  const el = document.querySelector('[data-theme]') as HTMLElement | null
  return el?.dataset.theme !== 'light'
}

const emit = defineEmits<{
  'select-bom': [bomId: string, level: BomScope]
  'decompose': [parentBom: ProjectBOMNode, targetLevel: 'batch' | 'product']
}>()

const levelFilter = ref<BomScope | 'all'>('all')
const localSearchKeyword = ref('')

const editModalVisible = ref(false)
const editForm = ref({
  bom_no: '',
  name: '',
  remark: '',
  version: 1,
})
const editingNode = ref<ProjectBOMNode | null>(null)

watch(localSearchKeyword, (val) => {
  if (val !== store.searchQuery) {
    store.setSearchQuery(val)
  }
})

watch(() => store.searchQuery, (val) => {
  if (val !== localSearchKeyword.value) {
    localSearchKeyword.value = val
  }
})

const debouncedSearchKeyword = computed(() => store.searchQuery)
const navPanelCollapsed = ref(false)
const navPanelWidth = ref(240)

const {
  hoveredItem: hoveredNode,
  cardStyle: hoverNodeStyle,
  isVisible: hoverNodeVisible,
  handleEnter: handleNodeEnter,
  handleLeave: handleNodeLeave,
  handleCardEnter: handleNodeCardEnter,
  handleCardLeave: handleNodeCardLeave,
} = useHoverInfo<ProjectBOMNode>({ cardClass: 'bom-treeview-hover-info' })

const levelLabelMap: Record<string, string> = {
  project: '项目级',
  batch: '批次级',
  product: '产品级',
}

const levelLabel: Record<BomScope, string> = {
  project: '项目级',
  batch: '批次级',
  product: '产品级',
}

const levelColor: Record<BomScope, string> = {
  project: '#3b82f6',
  batch: '#10b981',
  product: '#f59e0b',
}

const IconFolder = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M3 7a2 2 0 0 1 2-2h3.5l2 2H19a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7z' }),
])
const IconBox = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 8a2 2 0 0 0-1-1.7l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.7l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8z' }),
  h('polyline', { points: '3.3 7 12 12 20.7 7' }),
  h('line', { x1: '12', y1: '22', x2: '12', y2: '12' }),
])
const IconFile = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z' }),
  h('polyline', { points: '14 2 14 8 20 8' }),
])
const IconTree = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '7', cy: '6', r: '2' }),
  h('circle', { cx: '17', cy: '6', r: '2' }),
  h('circle', { cx: '12', cy: '18', r: '2' }),
  h('path', { d: 'M7 8v2a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2V8' }),
  h('line', { x1: '12', y1: '12', x2: '12', y2: '16' }),
])
const IconChevronLeft = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '15 18 9 12 15 6' }),
])
const IconChevronRight = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '9 6 15 12 9 18' }),
])
const IconPanelLeft = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '3', y: '3', width: '18', height: '18', rx: '2', ry: '2' }),
  h('line', { x1: '9', y1: '3', x2: '9', y2: '21' }),
])
const iconMap = {
  project: IconFolder,
  batch: IconBox,
  product: IconFile,
}

const roots = computed(() => store.projectBOMTree?.roots || [])
const error = computed(() => store.projectBOMTreeError)

function getNodeDisplayName(bom: BOMInfo, level: string, fallbackProjectName?: string): string {
  if (bom.product?.name) {
    return bom.product.name
  }
  if (bom.project?.name) {
    return bom.project.name
  }
  if (bom.batch?.lot_no) {
    return `批次 ${bom.batch.lot_no}`
  }
  if (fallbackProjectName && level === 'project') {
    return fallbackProjectName
  }
  if (bom.remark) {
    return bom.remark
  }
  return bom.bom_no
}

function truncateText(text: string, maxLen: number = 10): string {
  if (!text) return ''
  return text.length > maxLen ? text.substring(0, maxLen - 1) + '…' : text
}

function buildTreeOptions(nodes: ProjectBOMNode[]): TreeOption[] {
  const fallbackProjectName = store.projectBOMTree?.project?.name
  const dark = isDarkTheme()
  const secondaryTextColor = dark ? 'rgba(255,255,255,0.78)' : '#64748b'
  return nodes
    .filter(n => levelFilter.value === 'all' || n.level === levelFilter.value)
    .filter(n => {
      if (!debouncedSearchKeyword.value) return true
      const keyword = debouncedSearchKeyword.value.toLowerCase()
      const displayName = getNodeDisplayName(n.bom, n.level, fallbackProjectName)
      return n.bom.bom_no.toLowerCase().includes(keyword) ||
        displayName.toLowerCase().includes(keyword) ||
        (n.bom.product?.name && n.bom.product.name.toLowerCase().includes(keyword)) ||
        (n.bom.product?.code && n.bom.product.code.toLowerCase().includes(keyword))
    })
    .map(n => {
      const color = levelColor[n.level]
      const displayName = getNodeDisplayName(n.bom, n.level, fallbackProjectName)
      const tag = `${n.item_count}项`
      const IconComp = iconMap[n.level]
      return {
        key: n.bom.id,
        label: () => h('div', {
          style: 'display:flex;align-items:center;gap:6px;width:100%;min-width:0;padding:2px 0;',
          onMouseenter: (e: MouseEvent) => handleNodeEnter(n, e),
          onMouseleave: (e: MouseEvent) => handleNodeLeave(e),
          title: `${displayName} (${n.bom.bom_no})`,
        }, [
          h(NIcon, { size: 13, color: color, style: 'flex-shrink:0;' }, { default: () => h(IconComp) }),
          h('div', {
            style: 'display:flex;flex-direction:column;min-width:0;flex:1;gap:1px;',
          }, [
            h('span', {
              style: 'font-weight:600;color:inherit;font-size:12px;line-height:1.2;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;',
            }, truncateText(displayName, 12)),
            h('span', {
              style: `font-size:10px;color:${secondaryTextColor};font-weight:400;line-height:1.2;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;`,
            }, n.bom.bom_no),
          ]),
          h('span', {
            style: {
              fontSize: '10px',
              color: color,
              background: color + (dark ? '25' : '14'),
              padding: '1px 5px',
              borderRadius: '4px',
              fontWeight: 500,
              flexShrink: 0,
            },
          }, tag),
        ]),
        children: n.children?.length ? buildTreeOptions(n.children) : undefined,
        isLeaf: !n.children?.length,
        meta: n,
      } as unknown as TreeOption & { meta: ProjectBOMNode }
    })
}

const treeData = computed(() => buildTreeOptions(roots.value))

function collectAllKeys(nodes: TreeOption[]): string[] {
  const keys: string[] = []
  for (const n of nodes) {
    keys.push(n.key as string)
    if (n.children?.length) keys.push(...collectAllKeys(n.children))
  }
  return keys
}

const expandedKeys = computed(() => collectAllKeys(treeData.value))

const selectedKeys = computed<string[]>({
  get: () => {
    const keys: string[] = []
    if (store.currentBomId) keys.push(store.currentBomId)
    if (store.selectedNodeId && store.selectedNodeId !== store.currentBomId) keys.push(store.selectedNodeId)
    return keys
  },
  set: () => { /* 选中由事件驱动 */ },
})

function onUpdateSelected(keys: string[]) {
  const key = keys[0]
  if (!key) return
  const found = findNode(treeData.value as any, key)
  if (found) {
    store.selectBOM(found.bom.id, found.level)
    emit('select-bom', found.bom.id, found.level)
  }
}

function findNode(nodes: any[], key: string): ProjectBOMNode | null {
  for (const n of nodes) {
    if (n.key === key) return n.meta
    if (n.children) {
      const c = findNode(n.children, key)
      if (c) return c
    }
  }
  return null
}

function toggleNavPanel() {
  navPanelCollapsed.value = !navPanelCollapsed.value
}

async function retryLoad() {
  // 仅重新加载当前选中 BOM 的物料树，不触发 switchProject 避免循环调用
  if (store.currentBomId) {
    try {
      await store.loadBOMItemTree(store.currentBomId, true)
    } catch (e) {
      console.warn('[TreeView] retryLoad failed:', e)
    }
  } else if (store.currentProjectId) {
    // 没有选中 BOM 时回退到项目树刷新
    try {
      await store.refreshProjectTree()
    } catch (e) {
      console.warn('[TreeView] retryLoad project tree failed:', e)
    }
  }
}

async function handleTreeClick(option: any) {
  const node = option?.node as ProjectBOMNode | undefined
  if (!node) return
  await store.selectBOM(node.bom.id, node.level)
  emit('select-bom', node.bom.id, node.level)
}

async function handleTreeDblClick(option: any) {
  const node = option?.node as ProjectBOMNode | undefined
  if (!node) return
  editingNode.value = node
  editForm.value = {
    bom_no: node.bom.bom_no,
    name: getNodeDisplayName(node.bom, node.level),
    remark: node.bom.remark || '',
    version: parseInt(node.bom.version) || 1,
  }
  editModalVisible.value = true
}

async function submitEditForm() {
  if (!editingNode.value) return
  try {
    await store.updateBOM(editingNode.value.bom.id, {
      bom_no: editForm.value.bom_no,
      remark: editForm.value.remark,
      version: editForm.value.version,
    })
    message.success('BOM 信息更新成功')
    editModalVisible.value = false
  } catch (e: any) {
    message.error(e?.message || '更新失败')
  }
}
</script>

<template>
  <div class="tree-view">
    <div class="view-header">
      <div class="header-left">
        <button
          class="nav-toggle-btn"
          @click="toggleNavPanel"
          :title="navPanelCollapsed ? '展开导航树' : '收起导航树'"
        >
          <NIcon :size="14"><IconPanelLeft /></NIcon>
        </button>
        <span class="view-title">
          <NIcon :size="16" style="margin-right:6px;vertical-align:-2px;color:#6366f1"><IconTree /></NIcon>
          BOM 物料结构树
        </span>
      </div>
      <div class="header-center">
        <NInput
          v-model:value="localSearchKeyword"
          placeholder="搜索 BOM / 物料..."
          size="small"
          clearable
          class="search-input"
        />
      </div>
      <NSpace :size="6" class="header-right" align="center">
        <NTag v-if="store.currentBomNode" size="small" :type="store.currentBomNode.level === 'project' ? 'info' : store.currentBomNode.level === 'batch' ? 'success' : 'warning'" :bordered="false">
          {{ levelLabel[store.currentBomNode.level] }} · {{ store.currentBomNode.bom.bom_no }}
        </NTag>
        <NTag size="small" :bordered="false" type="primary">共 {{ store.projectBOMTree?.total_boms || 0 }} BOM</NTag>
      </NSpace>
    </div>

    <div class="view-content">
      <div
        class="bom-nav-tree"
        :class="{ 'panel-collapsed': navPanelCollapsed }"
        :style="{ width: navPanelCollapsed ? '0' : navPanelWidth + 'px' }"
      >
        <div class="nav-tree-header">
          <span class="nav-tree-label">📂 BOM 导航</span>
          <div class="nav-filter-tags">
            <NTag
              :type="levelFilter === 'all' ? 'primary' : 'default'"
              size="tiny"
              :bordered="false"
              :checkable="true"
              :checked="levelFilter === 'all'"
              @update:checked="(v: boolean) => v && (levelFilter = 'all')"
            >全部</NTag>
            <NTag
              :type="levelFilter === 'project' ? 'primary' : 'default'"
              size="tiny"
              :bordered="false"
              :checkable="true"
              :checked="levelFilter === 'project'"
              @update:checked="(v: boolean) => v && (levelFilter = 'project')"
            >
              <template #icon><NIcon :size="10"><IconFolder /></NIcon></template>
              项目
            </NTag>
            <NTag
              :type="levelFilter === 'batch' ? 'primary' : 'default'"
              size="tiny"
              :bordered="false"
              :checkable="true"
              :checked="levelFilter === 'batch'"
              @update:checked="(v: boolean) => v && (levelFilter = 'batch')"
            >
              <template #icon><NIcon :size="10"><IconBox /></NIcon></template>
              批次
            </NTag>
            <NTag
              :type="levelFilter === 'product' ? 'primary' : 'default'"
              size="tiny"
              :bordered="false"
              :checkable="true"
              :checked="levelFilter === 'product'"
              @update:checked="(v: boolean) => v && (levelFilter = 'product')"
            >
              <template #icon><NIcon :size="10"><IconFile /></NIcon></template>
              产品
            </NTag>
          </div>
        </div>
        <div class="nav-tree-body">
          <ViewState
            v-if="store.projectBOMTreeLoading || error || (!treeData.length && !store.projectBOMTreeLoading)"
            :loading="store.projectBOMTreeLoading"
            :error="error"
            :empty="!treeData.length && !store.projectBOMTreeLoading && !error"
            empty-description="无 BOM 节点"
            loading-text="加载 BOM 树..."
            @retry="retryLoad"
          />
          <NTree
            v-else
            :data="treeData"
            :selected-keys="selectedKeys"
            :expanded-keys="expandedKeys"
            block-line
            selectable
            class="nav-tree-inner"
            @update:selected-keys="onUpdateSelected"
            @node-click="(option) => handleTreeClick(option)"
            @node-dblclick="(option) => handleTreeDblClick(option)"
          />
        </div>
      </div>

      <div
        v-if="!navPanelCollapsed"
        class="panel-divider"
        @click="toggleNavPanel"
        title="收起导航树"
      >
        <NIcon :size="10" color="#94a3b8">
          <IconChevronLeft />
        </NIcon>
      </div>
      <div
        v-else
        class="panel-divider collapsed-hover"
        @click="toggleNavPanel"
        title="展开导航树"
      >
        <NIcon :size="10" color="#94a3b8">
          <IconChevronRight />
        </NIcon>
      </div>

      <div class="bom-item-mindmap-panel">
        <BOMItemMindMapView />
      </div>
    </div>

    <HoverInfoCard
      :visible="hoverNodeVisible && !!hoveredNode"
      :style="hoverNodeStyle"
      class="bom-treeview-hover-info"
      @mouseenter="handleNodeCardEnter"
      @mouseleave="handleNodeCardLeave"
    >
      <template #header>
        <div style="display: flex; align-items: center; gap: 8px;">
          <span
            style="width: 24px; height: 24px; border-radius: 6px; display: flex; align-items: center; justify-content: center; color: #fff;"
            :style="{ background: hoveredNode ? (hoveredNode.level === 'project' ? 'linear-gradient(135deg, #6366f1 0%, #4338ca 100%)' : hoveredNode.level === 'batch' ? 'linear-gradient(135deg, #10b981 0%, #047857 100%)' : 'linear-gradient(135deg, #f59e0b 0%, #b45309 100%)') : 'linear-gradient(135deg, #6366f1 0%, #4338ca 100%)' }"
          >
            <NIcon :size="13">
              <component :is="iconMap[hoveredNode?.level || 'project']" />
            </NIcon>
          </span>
          <span style="font-size: 13px; font-weight: 600; color: var(--text-primary);">
            {{ levelLabelMap[hoveredNode?.level || 'project'] }}
          </span>
        </div>
        <span class="hover-info-card__code" v-if="hoveredNode?.bom.version">v{{ hoveredNode.bom.version }}</span>
      </template>
      <div class="hover-info-card__title" v-if="hoveredNode">
        {{ getNodeDisplayName(hoveredNode.bom, hoveredNode.level, store.projectBOMTree?.project?.name) }}
      </div>
      <div class="hover-info-card__subtitle" v-if="hoveredNode">
        {{ hoveredNode.bom.bom_no }}
      </div>
      <div class="hover-info-card__grid" v-if="hoveredNode">
        <div>
          <dt>物料项数</dt>
          <dd>{{ hoveredNode.item_count }} 项</dd>
        </div>
        <div>
          <dt>子系统数</dt>
          <dd>{{ hoveredNode.subsystem_count }} 个</dd>
        </div>
        <div v-if="hoveredNode.bom.product?.spec">
          <dt>规格型号</dt>
          <dd>{{ hoveredNode.bom.product.spec }}</dd>
        </div>
        <div v-if="hoveredNode.bom.status">
          <dt>状态</dt>
          <dd>{{ hoveredNode.bom.status === 'active' ? '生效' : hoveredNode.bom.status === 'draft' ? '草稿' : hoveredNode.bom.status }}</dd>
        </div>
        <div v-if="hoveredNode.has_children">
          <dt>下级BOM</dt>
          <dd>{{ hoveredNode.children?.length || 0 }} 个</dd>
        </div>
        <div v-if="hoveredNode.bom.version">
          <dt>版本</dt>
          <dd>v{{ hoveredNode.bom.version }}</dd>
        </div>
        <div v-if="hoveredNode.item_count">
          <dt>物料项数</dt>
          <dd>{{ hoveredNode.item_count }} 项</dd>
        </div>
      </div>
      <div class="hover-info-card__footer" v-if="store.projectBOMTree?.project">
        所属项目：{{ store.projectBOMTree.project.code }} - {{ store.projectBOMTree.project.name }}
      </div>
    </HoverInfoCard>

    <NModal v-model:show="editModalVisible" preset="card" title="编辑 BOM 信息" style="width: 480px">
      <NForm :model="editForm" label-placement="top">
        <NFormItem label="BOM 编号" required>
          <NInput v-model:value="editForm.bom_no" placeholder="请输入 BOM 编号" />
        </NFormItem>
        <NFormItem label="显示名称">
          <NInput v-model:value="editForm.name" placeholder="请输入显示名称" />
        </NFormItem>
        <NFormItem label="版本号">
          <NInputNumber v-model:value="editForm.version" :min="1" :max="99" style="width: 100%" />
        </NFormItem>
        <NFormItem label="备注">
          <NInput v-model:value="editForm.remark" type="textarea" placeholder="请输入备注信息" :rows="3" />
        </NFormItem>
      </NForm>
      <div style="margin-top: 20px; display: flex; justify-content: flex-end; gap: 8px;">
        <NButton size="small" @click="editModalVisible = false">取消</NButton>
        <NButton size="small" type="primary" @click="submitEditForm">保存</NButton>
      </div>
    </NModal>
  </div>
</template>

<style scoped>
.tree-view {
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

.view-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  gap: 12px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.nav-toggle-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 1px solid var(--border-color);
  border-radius: 6px;
  background: var(--color-bg-elevated);
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.15s ease;
  padding: 0;
}

.nav-toggle-btn:hover {
  background: var(--color-bg-hover);
  color: var(--color-primary);
  border-color: var(--color-primary);
}

.view-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
  white-space: nowrap;
}

.header-center {
  flex: 1;
  max-width: 360px;
  min-width: 120px;
}

.search-input {
  width: 100%;
}

.header-right {
  flex-shrink: 0;
}

.view-content {
  flex: 1 1 auto;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: row;
  overflow: hidden;
}

.bom-nav-tree {
  flex-shrink: 0;
  width: 240px;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-elevated);
  border-right: 1px solid var(--border-color);
  transition: width 0.25s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.2s ease;
  overflow: hidden;
}

.bom-nav-tree.panel-collapsed {
  width: 0 !important;
  border-right: none;
  opacity: 0;
}

.nav-tree-header {
  padding: 8px 10px;
  border-bottom: 1px solid var(--border-color-light);
  background: var(--color-bg-surface);
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.nav-tree-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
}

.nav-filter-tags {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.nav-tree-body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.nav-tree-body :deep(.n-spin-container),
.nav-tree-body :deep(.n-spin-content) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.nav-tree-inner {
  flex: 1 1 auto !important;
  min-height: 0 !important;
  overflow-y: auto !important;
  overflow-x: hidden !important;
  padding: 4px 6px !important;
}

.error-state {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
  gap: 12px;
}

.error-message {
  font-size: 12px;
  color: var(--color-error);
  margin: 0;
  text-align: center;
}

.panel-divider {
  flex-shrink: 0;
  width: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--border-color);
  cursor: pointer;
  transition: all 0.15s ease;
  position: relative;
}

.panel-divider:hover {
  background: var(--color-primary-light);
}

.panel-divider.collapsed-hover {
  width: 16px;
  background: var(--border-color);
}

.panel-divider.collapsed-hover:hover {
  background: var(--color-primary-light);
}

.bom-item-mindmap-panel {
  flex: 1 1 auto;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

:deep(.hover-info-card__subtitle) {
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  margin-bottom: 8px;
}

:deep(.hover-info-card__grid dt) {
  font-size: 12px;
  font-weight: 500;
}

.nav-tree-body :deep(.n-tree) {
  color: var(--text-primary);
  --n-text-color: var(--text-primary);
  --n-node-text-color: var(--text-primary);
  --n-node-text-color-hover: var(--text-primary);
  --n-node-text-color-pressed: var(--text-primary);
}

.nav-tree-body :deep(.n-tree-node-content) {
  border-radius: 6px;
  color: var(--text-primary);
  min-height: 36px;
  padding-top: 4px !important;
  padding-bottom: 4px !important;
}

.nav-tree-body :deep(.n-tree-node-content__text) {
  width: 100%;
  min-width: 0;
  line-height: 1.2;
}

.nav-tree-body :deep(.n-tree-node-content:hover) {
  background: var(--color-bg-hover);
}

.nav-tree-body :deep(.n-tree-node-content--selected) {
  background: linear-gradient(135deg, #6366f1, #4338ca) !important;
}

.nav-tree-body :deep(.n-tree-node-content--selected .n-tree-node-content__text) {
  color: #fff !important;
}

.nav-tree-body :deep(.n-tree-node-content--selected .n-tree-node-content__text span) {
  color: #fff !important;
}

.nav-tree-body :deep(.n-tree-node-content--selected .n-tree-node-content__text span:last-child) {
  color: rgba(255,255,255,0.8) !important;
}

@media (max-width: 1024px) {
  .view-header {
    flex-wrap: wrap;
    gap: 8px;
  }
  .header-center {
    order: 3;
    min-width: 100%;
    max-width: 100%;
  }
}

@media (max-width: 768px) {
  .bom-nav-tree {
    width: 200px;
  }
}

@media (max-width: 640px) {
  .view-content {
    flex-direction: column;
  }
  .bom-nav-tree {
    width: 100% !important;
    height: auto;
    max-height: 200px;
    border-right: none;
    border-bottom: 1px solid var(--border-color);
  }
  .bom-nav-tree.panel-collapsed {
    width: 100% !important;
    height: 0 !important;
    max-height: 0;
    border-bottom: none;
  }
  .panel-divider {
    width: 100%;
    height: 12px;
    background: var(--border-color);
  }
  .panel-divider.collapsed-hover {
    width: 100%;
    height: 16px;
  }
}
</style>