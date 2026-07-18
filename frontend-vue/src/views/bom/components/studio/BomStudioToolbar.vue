<script setup lang="ts">
import { computed, h, ref, watch } from 'vue'
import { NSelect, NButton, NSpace, NTag, NIcon, NInput, NBreadcrumb, NBreadcrumbItem, NBadge } from 'naive-ui'
import { useBomStudioStore, type BomScope, type BomViewMode } from '@/stores/bomStudio'
import SandboxIndicator from './components/SandboxIndicator.vue'

defineProps<{
  mode?: 'fullscreen' | 'embed'
  showProjectSelector?: boolean
}>()

const emit = defineEmits<{
  'save': []
  'validate': []
  'undo': []
  'redo': []
  'back': []
}>()

const store = useBomStudioStore()

const projectOptions = computed(() =>
  store.projectOptions.map(p => ({
    label: `${p.code} · ${p.name}${p.status ? ' [' + p.status + ']' : ''}`,
    value: p.id,
  }))
)

const batches = computed(() => {
  if (!store.currentRootNode) return []
  return (store.currentRootNode.children || []).filter(c => c.level === 'batch')
})

const batchOptions = computed(() =>
  batches.value.map(b => ({
    label: b.bom.batch?.lot_no || b.bom.bom_no || b.bom.id,
    value: b.bom.id,
  }))
)

const products = computed(() => {
  if (!store.currentBatchNode) return []
  return (store.currentBatchNode.children || []).filter(c => c.level === 'product')
})

const productOptions = computed(() =>
  products.value.map(p => ({
    label: p.bom.product?.name || p.bom.product?.code || p.bom.bom_no || p.bom.id,
    value: p.bom.id,
  }))
)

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
const IconStar = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'currentColor', stroke: 'currentColor', 'stroke-width': 1, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polygon', { points: '12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2' }),
])
const IconAlertTriangle = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z' }),
  h('line', { x1: '12', y1: '9', x2: '12', y2: '13' }),
  h('line', { x1: '12', y1: '17', x2: '12.01', y2: '17' }),
])
const IconTree = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '7', cy: '6', r: '2' }),
  h('circle', { cx: '17', cy: '6', r: '2' }),
  h('circle', { cx: '12', cy: '18', r: '2' }),
  h('path', { d: 'M7 8v2a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2V8' }),
  h('line', { x1: '12', y1: '12', x2: '12', y2: '16' }),
])
const IconCanvas = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '3', y: '3', width: '18', height: '18', rx: '2' }),
  h('path', { d: 'M3 9h18M9 3v18' }),
])
const IconRelation = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '6', cy: '6', r: '3' }),
  h('circle', { cx: '18', cy: '18', r: '3' }),
  h('path', { d: 'M13 6h3a2 2 0 0 1 2 2v7' }),
  h('polyline', { points: '15 12 18 15 21 12' }),
])
const IconDecompose = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '5', r: '2' }),
  h('circle', { cx: '5', cy: '19', r: '2' }),
  h('circle', { cx: '19', cy: '19', r: '2' }),
  h('path', { d: 'M12 7v4M7 17l3-4M17 17l-3-4' }),
])
const IconCube = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('polyline', { points: '3.27 6.96 12 12.01 20.73 6.96' }),
  h('line', { x1: '12', y1: '22.08', x2: '12', y2: '12' }),
])
const IconExplode = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polygon', { points: '13 2 3 14 12 14 11 22 21 10 12 10 13 2' }),
])
const IconEditor = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M12 20h9' }),
  h('path', { d: 'M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z' }),
])
const IconProcess = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '12', r: '3' }),
  h('path', { d: 'M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z' }),
])
const IconDiff = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '3', y: '3', width: '7', height: '18', rx: '1' }),
  h('rect', { x: '14', y: '3', width: '7', height: '18', rx: '1' }),
])
const IconUndo = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '1 4 1 10 7 10' }),
  h('path', { d: 'M3.51 15a9 9 0 1 0 2.13-9.36L1 10' }),
])
const IconRedo = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '23 4 23 10 17 10' }),
  h('path', { d: 'M20.49 15a9 9 0 1 1-2.13-9.36L23 10' }),
])
const IconCheck = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2.5, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '20 6 9 17 4 12' }),
])
const IconSave = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z' }),
  h('polyline', { points: '17 21 17 13 7 13 7 21' }),
  h('polyline', { points: '7 3 7 8 15 8' }),
])
const IconBack = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('line', { x1: '19', y1: '12', x2: '5', y2: '12' }),
  h('polyline', { points: '12 19 5 12 12 5' }),
])

const scopeOptions = [
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconFolder) }), ' 项目级']), value: 'project' as BomScope },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconBox) }), ' 批次级']), value: 'batch' as BomScope },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconFile) }), ' 产品级']), value: 'product' as BomScope },
]

const viewOptions = [
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconTree) }), ' 结构树']), value: 'tree' as BomViewMode, icon: IconTree, title: '结构树' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconCanvas) }), ' 2D 画布']), value: 'canvas2d' as BomViewMode, icon: IconCanvas, title: '2D 画布' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconRelation) }), ' 关系图']), value: 'relation' as BomViewMode, icon: IconRelation, title: '关系图' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconDecompose) }), ' 拆解图']), value: 'decompose' as BomViewMode, icon: IconDecompose, title: '拆解图' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconCube) }), ' 3D 组装']), value: 'view3d' as BomViewMode, icon: IconCube, title: '3D 组装' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconExplode) }), ' 3D 拆解']), value: 'explode-3d' as BomViewMode, icon: IconExplode, title: '3D 拆解' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconEditor) }), ' 3D 编辑器']), value: 'model-editor' as BomViewMode, icon: IconEditor, title: '3D 模型编辑器' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconProcess) }), ' 工艺路线']), value: 'process' as BomViewMode, icon: IconProcess, title: '工艺路线' },
  { label: () => h('span', { class: 'option-label' }, [h(NIcon, { size: 13 }, { default: () => h(IconDiff) }), ' 对比']), value: 'diff' as BomViewMode, icon: IconDiff, title: '对比' },
]

function onProjectUpdate(val: string) { if (val) store.switchProject(val) }
function onBatchUpdate(val: string) { if (val) store.switchBatch(val) }
function onProductUpdate(val: string) { if (val) store.switchProduct(val) }
function onScopeUpdate(val: BomScope) { store.switchScope(val) }
function onViewUpdate(val: BomViewMode) { store.setViewMode(val) }

const showBatchSelector = computed(() => batches.value.length > 0)
const showProductSelector = computed(() => {
  if (batches.value.length === 0) return false
  return batches.value.some(b => b.children?.length)
})

const IconRefresh = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '23 4 23 10 17 10' }),
  h('path', { d: 'M20.49 15a9 9 0 1 1-2.13-9.36L23 10' }),
])

const IconSearch = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }),
  h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }),
])

const localSearchQuery = ref('')

watch(() => store.searchQuery, (val) => {
  localSearchQuery.value = val
})

function handleSearchInput(val: string) {
  localSearchQuery.value = val
  store.setSearchQuery(val)
}

async function handleRefresh() {
  await store.reloadAllData()
}

const batchCount = computed(() => batches.value.length)
const productCount = computed(() => products.value.length)

const itemCount = computed(() => {
  const countItems = (node: any): number => {
    let count = 1
    node.children?.forEach((child: any) => {
      count += countItems(child)
    })
    return count
  }
  if (!store.bomItemTree) return 0
  return countItems(store.bomItemTree)
})

const keyPartCount = computed(() => {
  const countKey = (node: any): number => {
    let count = node.is_key_part ? 1 : 0
    node.children?.forEach((child: any) => {
      count += countKey(child)
    })
    return count
  }
  if (!store.bomItemTree) return 0
  return countKey(store.bomItemTree)
})

const criticalPartCount = computed(() => {
  const countCritical = (node: any): number => {
    let count = node.is_critical ? 1 : 0
    node.children?.forEach((child: any) => {
      count += countCritical(child)
    })
    return count
  }
  if (!store.bomItemTree) return 0
  return countCritical(store.bomItemTree)
})

const currentProject = computed(() => {
  return store.projectOptions.find(p => p.id === store.currentProjectId)
})
</script>

<template>
  <div class="bom-studio-toolbar" :class="`mode-${mode || 'fullscreen'}`">
    <div class="toolbar-section">
      <NSelect
        v-if="showProjectSelector !== false"
        :value="store.currentProjectId"
        @update:value="onProjectUpdate"
        :options="projectOptions"
        placeholder="— 请选择项目 —"
        size="small"
        style="width: 220px"
        filterable
        :loading="store.projectBOMTreeLoading"
      />
      <NTag
        v-if="currentProject"
        size="small"
        :bordered="false"
        type="info"
        :title="`${currentProject.code} · ${currentProject.name}`"
      >
        <span class="project-tag-name">{{ currentProject.name }}</span>
      </NTag>
    </div>

    <div class="toolbar-divider" />

    <div class="toolbar-section linkage-selectors">
      <NSelect
        v-if="showBatchSelector"
        :value="store.currentBatchBomId"
        @update:value="onBatchUpdate"
        :options="batchOptions"
        placeholder="批次"
        size="small"
        style="width: 160px"
        filterable
        :disabled="!store.currentProjectId"
      />
      <NSelect
        v-if="showProductSelector"
        :value="store.currentProductBomId"
        @update:value="onProductUpdate"
        :options="productOptions"
        placeholder="产品"
        size="small"
        style="width: 160px"
        filterable
        :disabled="!store.currentBatchBomId"
      />
    </div>

    <div class="toolbar-divider" />

    <div class="toolbar-section">
      <span class="section-label">作用域</span>
      <NSelect
        :value="store.scope"
        @update:value="onScopeUpdate"
        :options="scopeOptions"
        size="small"
        style="width: 120px"
      />
    </div>

    <div class="toolbar-divider" />

    <div class="toolbar-section">
      <span class="section-label">视图</span>
      <NSelect
        :value="store.viewMode"
        @update:value="onViewUpdate"
        :options="viewOptions"
        size="small"
        style="width: 140px"
      />
    </div>

    <div class="toolbar-section view-buttons">
      <NButton
        v-for="view in viewOptions"
        :key="view.value"
        size="small"
        :type="store.viewMode === view.value ? 'primary' : 'default'"
        :ghost="store.viewMode !== view.value"
        @click="onViewUpdate(view.value)"
        :title="view.title"
      >
        <template #icon><NIcon :size="14"><component :is="view.icon" /></NIcon></template>
      </NButton>
    </div>

    <div class="toolbar-divider" />

    <div class="toolbar-section breadcrumb-section">
      <NBreadcrumb :separator="'/'">
        <NBreadcrumbItem v-for="item in store.breadcrumb" :key="item.id">
          {{ item.label }}
        </NBreadcrumbItem>
      </NBreadcrumb>
    </div>

    <div class="toolbar-divider" />

    <div class="toolbar-section stats-section">
      <NTag size="small" :bordered="false">
        <template #icon><NIcon :size="12"><IconFolder /></NIcon></template>
        {{ store.projectBOMTree?.total_boms || 0 }} BOM
      </NTag>
      <NTag v-if="batchCount > 0" size="small" :bordered="false" type="primary">
        <template #icon><NIcon :size="12"><IconBox /></NIcon></template>
        {{ batchCount }} 批次
      </NTag>
      <NTag v-if="productCount > 0" size="small" :bordered="false" type="info">
        <template #icon><NIcon :size="12"><IconFile /></NIcon></template>
        {{ productCount }} 产品
      </NTag>
      <NTag v-if="itemCount > 0" size="small" type="success" :bordered="false">
        <template #icon><NIcon :size="12"><IconFile /></NIcon></template>
        {{ itemCount }} 项
      </NTag>
      <NTag v-if="keyPartCount > 0" size="small" type="error" :bordered="false">
        <template #icon><NIcon :size="12"><IconStar /></NIcon></template>
        {{ keyPartCount }} 关键件
      </NTag>
      <NTag v-if="criticalPartCount > 0" size="small" type="warning" :bordered="false">
        <template #icon><NIcon :size="12"><IconAlertTriangle /></NIcon></template>
        {{ criticalPartCount }} 重要件
      </NTag>
    </div>

    <div class="toolbar-divider" />

    <div class="toolbar-section search-section">
      <NInput
        v-model:value="localSearchQuery"
        @update:value="handleSearchInput"
        placeholder="搜索物料..."
        size="small"
        style="width: 180px"
        :loading="store.isSearching"
        :clearable="!!localSearchQuery"
        @clear="handleSearchInput('')"
      >
        <template #prefix>
          <NIcon :size="14"><IconSearch /></NIcon>
        </template>
      </NInput>
      <NBadge
        v-if="store.searchResults.length > 0"
        :value="store.searchResults.length"
        :dot="false"
        :max="99"
      />
    </div>

    <SandboxIndicator />

    <NButton
      size="small"
      quaternary
      :loading="store.projectBOMTreeLoading"
      @click="handleRefresh"
      title="刷新数据"
    >
      <template #icon><NIcon :size="13"><IconRefresh /></NIcon></template>
    </NButton>

    <div class="toolbar-spacer" />

    <div class="toolbar-section actions">
      <NSpace :size="4">
        <NButton size="small" quaternary :disabled="!store.dirty" @click="emit('undo')">
          <template #icon><NIcon :size="13"><IconUndo /></NIcon></template>
          撤销
        </NButton>
        <NButton size="small" quaternary :disabled="!store.dirty" @click="emit('redo')">
          <template #icon><NIcon :size="13"><IconRedo /></NIcon></template>
          重做
        </NButton>
        <NButton size="small" quaternary @click="emit('validate')">
          <template #icon><NIcon :size="13" class="validate-icon"><IconCheck /></NIcon></template>
          校验
        </NButton>
        <NButton size="small" type="primary" :disabled="!store.dirty" @click="emit('save')">
          <template #icon><NIcon :size="13"><IconSave /></NIcon></template>
          保存
          <span v-if="store.dirty" class="dirty-dot"></span>
        </NButton>
        <NButton v-if="mode === 'fullscreen'" size="small" quaternary @click="emit('back')">
          <template #icon><NIcon :size="13"><IconBack /></NIcon></template>
          返回
        </NButton>
      </NSpace>
    </div>
  </div>
</template>

<style scoped>
.bom-studio-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  min-height: 44px;
  flex-wrap: wrap;
  position: relative;
  z-index: 100;
}

.toolbar-section {
  display: flex;
  align-items: center;
  gap: 6px;
}

.toolbar-divider {
  width: 1px;
  height: 22px;
  background: var(--border-color);
  flex-shrink: 0;
}

.section-label {
  font-size: 12px;
  color: var(--text-tertiary);
  white-space: nowrap;
  font-weight: 500;
}

.breadcrumb-section {
  min-width: 120px;
  max-width: 360px;
}

.breadcrumb-text {
  font-size: 13px;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
  max-width: 100%;
}

.toolbar-spacer {
  flex: 1 1 auto;
}

.dirty-dot {
  width: 6px;
  height: 6px;
  background: var(--color-warning);
  border-radius: 50%;
  margin-left: 6px;
  animation: pulse 1.5s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.6; transform: scale(0.8); }
}

.option-label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.project-tag-name {
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}

.linkage-selectors {
  gap: 4px;
}

.stats-section {
  gap: 4px;
}

.search-section {
  position: relative;
}

.view-buttons {
  gap: 2px;
}

.view-buttons :deep(.n-button) {
  padding: 4px 8px;
  min-width: 32px;
}

.validate-icon {
  color: var(--color-success);
}

.mode-embed {
  padding: 4px 8px;
}

@media (max-width: 1100px) {
  .stats-section {
    display: none;
  }
}

@media (max-width: 900px) {
  .linkage-selectors {
    order: 5;
    width: 100%;
    justify-content: flex-start;
  }
}

@media (max-width: 768px) {
  .bom-studio-toolbar {
    flex-wrap: wrap;
    padding: 4px 8px;
  }
  .toolbar-divider {
    display: none;
  }
  .breadcrumb-section {
    order: 10;
    width: 100%;
    max-width: 100%;
  }
  .search-section {
    order: 6;
    width: 100%;
    max-width: 240px;
  }
}
</style>