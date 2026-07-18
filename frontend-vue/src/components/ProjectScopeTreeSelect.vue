<script setup lang="ts">
import { ref, computed, watch, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NInput,
  NTree,
  NTreeSelect,
  NPopover,
  NButton,
  NSpin,
  NEmpty,
  NTag,
  NSpace,
  NIcon,
  type TreeOption,
} from 'naive-ui'
import { STAGE_MAP, type ProcessStageKey } from '@/config/processFlow'
import { useProjectTree } from '@/composables/useProjectTree'
import { useHoverInfo } from '@/composables/useHoverInfo'
import type { ProjectTreeNode, ScopeSearchHit } from '@/domain/project-batch'
import { useWorkContextStore } from '@/stores/workContext'
import HoverInfoCard from './HoverInfoCard.vue'

const IconSearch = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }),
  h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }),
])

const IconFolder = () => h('svg', { viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z' }),
])

const IconBack = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '9 17 4 12 9 7' }),
  h('path', { d: 'M20 18v-2a4 4 0 0 0-4-4H4' }),
])

const props = withDefaults(
  defineProps<{
    variant?: 'compact' | 'panel' | 'inline'
    autoScope?: boolean
    useTreeSelect?: boolean
    placeholder?: string
    width?: string | number
  }>(),
  {
    variant: 'compact',
    autoScope: true,
    useTreeSelect: false,
    placeholder: '搜索项目 / 批次 / 单号…',
    width: 480,
  },
)

const emit = defineEmits<{
  select: [node: ProjectTreeNode | null]
  hit: [hit: ScopeSearchHit]
}>()

const router = useRouter()
const workCtx = useWorkContextStore()
const {
  treeNodes,
  searchHits,
  loading,
  searchQuery,
  treeSelectOptions,
  selectedKey,
  previewKey,
  loadTree,
  search,
  findNode,
  selectKey,
  enterScopeFromHit,
} = useProjectTree()

const popoverVisible = ref(false)
const debounceTimer = ref<ReturnType<typeof setTimeout> | null>(null)
const treeValue = computed(() => (props.autoScope ? selectedKey.value : previewKey.value))

const {
  hoveredItem: hoveredNode,
  cardStyle: hoverNodeStyle,
  isVisible: hoverNodeVisible,
  handleEnter: handleNodeEnter,
  handleLeave: handleNodeLeave,
  handleCardEnter: handleNodeCardEnter,
  handleCardLeave: handleNodeCardLeave,
} = useHoverInfo<ProjectTreeNode>({ cardClass: 'tree-node-hover-info' })

const {
  hoveredItem: hoveredHit,
  cardStyle: hoverHitStyle,
  isVisible: hoverHitVisible,
  handleEnter: handleHitEnter,
  handleLeave: handleHitLeave,
  handleCardEnter: handleHitCardEnter,
  handleCardLeave: handleHitCardLeave,
} = useHoverInfo<ScopeSearchHit>({ cardClass: 'search-hit-hover-info' })

const displayLabel = computed(() => {
  if (!workCtx.isScoped) return props.placeholder
  return workCtx.bannerText.replace(/^当前(项目|批次)：/, '')
})

const scopeLabel = computed(() => {
  if (!workCtx.isScoped) return ''
  if (workCtx.mode === 'batch') return '当前批次'
  return '当前项目'
})

const panelWidth = computed(() => {
  if (typeof props.width === 'number') return `${Math.max(props.width, 560)}px`
  if (props.width === 'auto') return '560px'
  return props.width
})

const treeOptions = computed((): TreeOption[] =>
  treeNodes.value.map((n) => toTreeOption(n)),
)

const expandedKeys = ref<string[]>([])

function stageTagType(stage?: string): 'default' | 'info' | 'success' | 'warning' | 'error' {
  if (!stage) return 'default'
  const s = stage as ProcessStageKey
  if (s === 'assets') return 'success'
  if (['installation', 'acceptance'].includes(s)) return 'info'
  if (['production', 'quality'].includes(s)) return 'warning'
  if (['shipping', 'outbound', 'delivery-receipt'].includes(s)) return 'info'
  return 'default'
}

function nodeTypeLabel(type?: string): string {
  const map: Record<string, string> = {
    project: '项目',
    batch: '批次',
    related_project: '关联项目',
    group: '分组',
  }
  return map[type || ''] || type || ''
}

function nodeStatusLabel(node: ProjectTreeNode): string {
  if (node.type === 'batch') {
    return node.current_stage ? (STAGE_MAP[node.current_stage as ProcessStageKey]?.label ?? node.current_stage) : ''
  }
  if (node.type === 'project') {
    const stage = node.current_stage as ProcessStageKey | undefined
    return stage ? (STAGE_MAP[stage]?.label ?? stage) : ''
  }
  return ''
}

function renderTreeLabel({ option }: { option: TreeOption }) {
  const node = option as any as ProjectTreeNode & { label: string }
  const stage = node.current_stage as ProcessStageKey | undefined
  const stageLabel = stage ? (STAGE_MAP[stage]?.label ?? stage) : ''
  const baseLabel = node.label?.replace(/\s*【[^】]+】\s*$/, '') || node.label || ''

  const labelWrap = h('span', {
    class: 'tree-node-label-wrap',
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: '8px',
      fontSize: '13px',
      width: '100%',
      minWidth: 0,
      lineHeight: '1.5',
      paddingRight: '4px',
    },
    onMouseenter: (e: MouseEvent) => handleNodeEnter(node, e),
    onMouseleave: (e: MouseEvent) => handleNodeLeave(e),
  }, [
    h('span', {
      class: 'tree-node-text',
      title: baseLabel || node.label,
      style: {
        flex: '1 1 auto',
        minWidth: 0,
        overflow: 'hidden',
        textOverflow: 'ellipsis',
        whiteSpace: 'nowrap',
        lineHeight: '1.5',
      }
    }, baseLabel || node.label),
    stage ? h(NTag, {
      size: 'small',
      type: stageTagType(stage as string),
      bordered: false,
      style: { flexShrink: 0, fontSize: '11px', padding: '0 8px', lineHeight: '1.6', whiteSpace: 'nowrap' }
    }, () => stageLabel) : null,
  ])

  return labelWrap
}

function toTreeOption(n: ProjectTreeNode): TreeOption {
  return {
    key: n.key,
    label: n.label,
    disabled: n.disabled || n.type === 'group',
    isLeaf: n.is_leaf,
    children: n.children?.map(toTreeOption),
    current_stage: n.current_stage,
  }
}

function onSearchInput(val: string) {
  searchQuery.value = val
  if (debounceTimer.value) clearTimeout(debounceTimer.value)
  debounceTimer.value = setTimeout(() => search(val), 300)
}

function handleTreeSelect(keys: string[]) {
  const key = keys[0]
  if (!key) return
  const node = findNode(key)
  if (!node || node.type === 'group') return
  selectKey(key, props.autoScope)
  emit('select', node)
  popoverVisible.value = false
}

function handleTreeSelectValue(key: string | null) {
  if (!key) {
    if (props.autoScope) workCtx.enterGlobal()
    emit('select', null)
    return
  }
  handleTreeSelect([key])
}

function handleHitClick(hit: ScopeSearchHit) {
  enterScopeFromHit(hit)
  emit('hit', hit)
  popoverVisible.value = false
  if (hit.kind === 'purchase_order') router.push({ name: 'purchase-order-detail', params: { id: hit.id } })
  else if (hit.kind === 'production_order') router.push({ name: 'production-order-detail', params: { id: hit.id } })
  else if (hit.kind === 'shipment') router.push({ name: 'shipment-detail', params: { id: hit.id } })
  else if (hit.kind === 'invoice') router.push({ name: 'invoice-detail', params: { id: hit.id } })
}

const hitKindLabel: Record<string, string> = {
  project: '项目',
  batch: '批次',
  purchase_order: '采购',
  production_order: '生产',
  shipment: '发货',
  invoice: '发票',
}

watch(popoverVisible, (v) => {
  if (v) {
    void loadTree(searchQuery.value)
    if (selectedKey.value) expandedKeys.value = [selectedKey.value]
  }
})

onMounted(() => {
  if (!treeNodes.value.length && !loading.value) {
    void loadTree()
  }
})
</script>

<template>
  <div class="project-scope-tree" :class="[`variant-${variant}`]">
    <NTreeSelect
      v-if="useTreeSelect"
      :value="treeValue"
      :options="treeSelectOptions"
      :loading="loading"
      filterable
      clearable
      :placeholder="placeholder"
      size="large"
      :style="{ minWidth: typeof width === 'number' ? `${width}px` : width }"
      @search="onSearchInput"
      @update:value="handleTreeSelectValue"
    />

    <div v-else-if="variant === 'panel'" class="scope-panel scope-panel--inline" :style="{ width: typeof width === 'number' ? `${width}px` : width }">
      <NInput
        :value="searchQuery"
        clearable
        size="medium"
        :placeholder="placeholder"
        @update:value="onSearchInput"
      >
        <template #prefix><NIcon size={14} style="color:#94a3b8"><IconSearch /></NIcon></template>
      </NInput>

      <div v-if="searchHits.length" class="search-hits">
        <div class="hits-title">单据与关键字匹配</div>
        <button
          v-for="hit in searchHits"
          :key="`${hit.kind}-${hit.id}`"
          type="button"
          class="hit-item"
          @click="handleHitClick(hit)"
          @mouseenter="(e: MouseEvent) => handleHitEnter(hit, e)"
          @mouseleave="handleHitLeave"
        >
          <NSpace align="center" :size="6" :wrap-item="false">
            <NTag size="small" :bordered="false">{{ hitKindLabel[hit.kind] ?? hit.kind }}</NTag>
            <span class="hit-label">{{ hit.label }}</span>
          </NSpace>
          <span v-if="hit.subtitle" class="hit-sub">{{ hit.subtitle }}</span>
        </button>
      </div>

      <div class="scope-tree-area">
        <NTree
          v-if="treeOptions.length"
          class="scope-tree"
          block-line
          selectable
          :data="treeOptions"
          :selected-keys="selectedKey ? [selectedKey] : []"
          :expanded-keys="expandedKeys"
          :render-label="renderTreeLabel"
          @update:selected-keys="(keys) => { handleTreeSelect(keys); }"
          @update:expanded-keys="(keys) => (expandedKeys = keys)"
        />
        <NEmpty
          v-else-if="!loading"
          description="无匹配项目"
          size="large"
          style="padding: 32px 16px"
        />
        <div v-else class="scope-tree-loading">
          <NSpin size="medium" />
          <span>项目树加载中…</span>
        </div>
      </div>

      <div v-if="workCtx.isScoped" class="scope-footer">
        <NButton size="small" quaternary @click="selectKey(null, true)">
          <template #icon><NIcon size={12}><IconBack /></NIcon></template>
          退出隔离 · 全局视图
        </NButton>
      </div>
    </div>

    <NPopover
      v-else
      trigger="click"
      placement="bottom-start"
      :show="popoverVisible"
      :z-index="1000"
      style="max-width: 95vw"
      @update:show="(v) => (popoverVisible = v)"
    >
      <template #trigger>
        <NButton
          quaternary
          size="large"
          class="scope-trigger"
          :class="{ scoped: workCtx.isScoped }"
        >
          <NIcon size={16} class="trigger-icon"><IconFolder /></NIcon>
          <span v-if="scopeLabel" class="trigger-prefix">{{ scopeLabel }}：</span>
          <span class="trigger-label" :title="displayLabel">{{ displayLabel }}</span>
        </NButton>
      </template>

      <div class="scope-panel" :style="{ width: panelWidth }">
        <NInput
          :value="searchQuery"
          clearable
          size="large"
          :placeholder="placeholder"
          @update:value="onSearchInput"
        >
          <template #prefix><NIcon size={14} style="color:#94a3b8"><IconSearch /></NIcon></template>
        </NInput>

        <div v-if="searchHits.length" class="search-hits">
          <div class="hits-title">单据与关键字匹配</div>
          <button
            v-for="hit in searchHits"
            :key="`${hit.kind}-${hit.id}`"
            type="button"
            class="hit-item"
            @click="handleHitClick(hit)"
            @mouseenter="(e: MouseEvent) => handleHitEnter(hit, e)"
            @mouseleave="handleHitLeave"
          >
            <NSpace align="center" :size="10" :wrap-item="false">
              <NTag size="medium" :bordered="false">{{ hitKindLabel[hit.kind] ?? hit.kind }}</NTag>
              <span class="hit-label">{{ hit.label }}</span>
            </NSpace>
            <span v-if="hit.subtitle" class="hit-sub">{{ hit.subtitle }}</span>
          </button>
        </div>

        <NSpin :show="loading" size="medium">
          <NTree
            v-if="treeOptions.length"
            block-line
            selectable
            :data="treeOptions"
            :selected-keys="selectedKey ? [selectedKey] : []"
            :expanded-keys="expandedKeys"
            :render-label="renderTreeLabel"
            @update:selected-keys="handleTreeSelect"
            @update:expanded-keys="(keys) => (expandedKeys = keys)"
          />
          <NEmpty v-else description="无匹配项目" size="large" style="padding: 32px 16px" />
        </NSpin>

        <div v-if="workCtx.isScoped" class="scope-footer">
          <NButton size="medium" quaternary @click="selectKey(null, true)">
            <template #icon><NIcon size={13}><IconBack /></NIcon></template>
            退出隔离 · 全局视图
          </NButton>
        </div>
      </div>
    </NPopover>

    <HoverInfoCard
      :visible="hoverNodeVisible && !!hoveredNode"
      :style="hoverNodeStyle"
      class="tree-node-hover-info"
      @mouseenter="handleNodeCardEnter"
      @mouseleave="handleNodeCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredNode" size="small" :bordered="false" :type="stageTagType(hoveredNode.current_stage)">
          {{ nodeTypeLabel(hoveredNode.type) }}
        </NTag>
        <span class="hover-info-card__code">{{ hoveredNode?.code || hoveredNode?.key }}</span>
      </template>
      <template v-if="hoveredNode">
        <div class="hover-info-card__title" :title="hoveredNode.label">{{ hoveredNode.label?.replace(/\s*【[^】]+】\s*$/, '') }}</div>
        <dl class="hover-info-card__grid" v-if="hoveredNode.type !== 'group'">
          <div v-if="hoveredNode.current_stage">
            <dt>当前工序</dt>
            <dd>{{ nodeStatusLabel(hoveredNode) }}</dd>
          </div>
          <div v-if="hoveredNode.flow_line_id">
            <dt>主线</dt>
            <dd>{{ hoveredNode.flow_line_id }}</dd>
          </div>
          <div v-if="hoveredNode.children?.length">
            <dt>子节点</dt>
            <dd>{{ hoveredNode.children.length }} 个</dd>
          </div>
          <div v-if="hoveredNode.is_leaf">
            <dt>类型</dt>
            <dd>叶子节点</dd>
          </div>
        </dl>
      </template>
      <template #footer>
        <NButton v-if="hoveredNode && !hoveredNode.disabled && hoveredNode.type !== 'group'" size="small" tertiary @click="handleTreeSelect([hoveredNode.key])">
          选择
        </NButton>
      </template>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="hoverHitVisible && !!hoveredHit"
      :style="hoverHitStyle"
      class="search-hit-hover-info"
      @mouseenter="handleHitCardEnter"
      @mouseleave="handleHitCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredHit" size="small" :bordered="false" type="info">
          {{ hitKindLabel[hoveredHit.kind] ?? hoveredHit.kind }}
        </NTag>
        <span class="hover-info-card__code">{{ hoveredHit?.id }}</span>
      </template>
      <template v-if="hoveredHit">
        <div class="hover-info-card__title" :title="hoveredHit.label">{{ hoveredHit.label }}</div>
        <dl class="hover-info-card__grid">
          <div v-if="hoveredHit.subtitle" class="hover-info-card__full">
            <dt>摘要</dt>
            <dd :title="hoveredHit.subtitle">{{ hoveredHit.subtitle }}</dd>
          </div>
          <div v-if="hoveredHit.match_field">
            <dt>匹配字段</dt>
            <dd>{{ hoveredHit.match_field }}</dd>
          </div>
          <div v-if="hoveredHit.project_id">
            <dt>项目</dt>
            <dd>{{ hoveredHit.project_id }}</dd>
          </div>
        </dl>
      </template>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.project-scope-tree {
  display: block;
  width: 100%;
}

.variant-inline,
.variant-compact {
  display: inline-flex;
  align-items: center;
  width: auto;
}

.variant-panel {
  display: block;
  width: 100%;
}

.scope-panel--inline {
  padding: 0;
  max-height: none;
  background: transparent;
  box-shadow: none;
  border: none;
}

.scope-panel--inline :deep(.n-tree) {
  max-height: calc(100vh - 320px);
  padding: 0;
  font-size: 13px;
}

.scope-panel--inline :deep(.n-tree-node-content__text) {
  font-size: 13px;
}

.scope-panel--inline :deep(.n-tree-node-switcher--hide) {
  width: 14px;
}

.scope-panel--inline :deep(.n-tree-node-content) {
  padding: 0 4px;
}

.scope-panel--inline .scope-footer :deep(.n-button) {
  border-radius: 6px;
}

.scope-trigger {
  width: 100%;
  max-width: 100%;
  text-align: left;
  min-height: 40px;
  padding: 0 16px;
  border-radius: 8px;
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
}

.scope-trigger:hover {
  background: rgba(22, 93, 255, 0.06);
}

.scope-trigger.scoped {
  color: var(--color-primary, #165DFF);
  background: rgba(22, 93, 255, 0.08);
}

.scope-trigger.scoped:hover {
  background: rgba(22, 93, 255, 0.12);
}

.trigger-icon {
  margin-right: 10px;
  font-size: 16px;
  flex-shrink: 0;
}

.trigger-prefix {
  flex-shrink: 0;
  font-size: 13px;
  opacity: 0.7;
  white-space: nowrap;
}

.scope-trigger.scoped .trigger-prefix {
  opacity: 0.85;
}

.trigger-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  line-height: 1.5;
  flex: 1 1 auto;
  min-width: 0;
}

.variant-compact .trigger-label {
  max-width: none;
}

.scope-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  max-height: 640px;
  border-radius: 12px;
}

.search-hits {
  border-bottom: 1px solid var(--border-color, rgba(255, 255, 255, 0.09));
  padding-bottom: 12px;
}

.hits-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary, rgba(255, 255, 255, 0.55));
  margin-bottom: 10px;
  padding-left: 4px;
  letter-spacing: 0.3px;
}

.hit-item {
  display: block;
  width: 100%;
  padding: 12px 14px;
  margin-bottom: 6px;
  border: none;
  background: transparent;
  text-align: left;
  cursor: pointer;
  border-radius: 8px;
  transition: all 0.15s ease;
}

.hit-item:last-child {
  margin-bottom: 0;
}

.hit-item:hover {
  background: rgba(22, 93, 255, 0.1);
  transform: translateX(2px);
}

.hit-label {
  font-size: 14px;
  line-height: 1.5;
}

.hit-sub {
  display: block;
  font-size: 13px;
  color: var(--text-secondary, rgba(255, 255, 255, 0.55));
  margin-top: 6px;
  padding-left: 2px;
}

.scope-tree-area {
  display: flex;
  flex-direction: column;
  min-height: 240px;
  flex: 1 1 auto;
}

.scope-tree {
  flex: 1 1 auto;
}

.scope-tree-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 48px 16px;
  color: var(--text-color-3, rgba(0, 0, 0, 0.55));
  font-size: 13px;
}

.scope-footer {
  border-top: 1px solid var(--border-color, rgba(255, 255, 255, 0.09));
  padding-top: 12px;
  display: flex;
  justify-content: center;
}

.scope-footer :deep(.n-button) {
  width: 100%;
  justify-content: center;
  padding: 10px 16px;
  border-radius: 8px;
}

:deep(.n-tree) {
  max-height: 460px;
  overflow: auto;
  padding: 4px;
  border-radius: 8px;
}

:deep(.n-tree-node-wrapper) {
  padding: 4px 0;
}

:deep(.n-tree-node-content) {
  min-height: 40px;
  padding: 8px 12px;
  border-radius: 8px;
  transition: all 0.15s ease;
  width: 100%;
  box-sizing: border-box;
  overflow: visible;
}

:deep(.n-tree-node-content .n-tree-node-label) {
  width: 100%;
  flex: 1;
  min-width: 0;
  overflow: visible;
}

:deep(.n-tree-node-content:hover) {
  background: rgba(22, 93, 255, 0.08);
}

:deep(.n-tree-node-content--selected) {
  background: rgba(22, 93, 255, 0.12) !important;
  font-weight: 500;
}

:deep(.n-tree-node-content--selected:hover) {
  background: rgba(22, 93, 255, 0.16) !important;
}

:deep(.n-tree-node-indent) {
  width: 24px;
}

:deep(.n-tree-node-switcher) {
  width: 28px;
  height: 28px;
  border-radius: 6px;
  transition: all 0.15s ease;
}

:deep(.n-tree-node-switcher:hover) {
  background: rgba(255, 255, 255, 0.06);
}

:deep(.n-tree-select) {
  width: 100%;
}

:deep(.n-base-selection) {
  min-height: 40px;
  border-radius: 8px;
}

:deep(.n-tree)::-webkit-scrollbar {
  width: 8px;
}

:deep(.n-tree)::-webkit-scrollbar-track {
  background: transparent;
  border-radius: 4px;
}

:deep(.n-tree)::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.15);
  border-radius: 4px;
}

:deep(.n-tree)::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.25);
}
</style>
