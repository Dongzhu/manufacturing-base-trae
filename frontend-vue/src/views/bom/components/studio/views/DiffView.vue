<script setup lang="ts">
/**
 * DiffView.vue - EBOM/MBOM 对比视图
 *
 * 对比两个 BOM 之间的物料差异：
 *  - only_left  : 源有/目标无（红色，左侧独有）
 *  - only_right : 源无/目标有（绿色，右侧独有）
 *  - changed    : 两边都有但字段不同（黄色，字段差异）
 *  - same       : 完全一致（灰色）
 *
 * 数据源：bomScopeAPI.expandBOM(bomId) → 标准化后的物料列表（含 material_no/qty/spec/unit）
 */
import { computed, ref, onMounted, watch, h } from 'vue'
import { NSelect, NSpace, NTag, NEmpty, NSpin, NDataTable, NCard, NStatistic, NIcon, NButton, NInput, NCheckbox, NDropdown } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { useBomStudioStore, type BomScope } from '@/stores/bomStudio'
import { bomScopeAPI } from '@/api/bom-scope'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'

const store = useBomStudioStore()

const leftBOMId = ref<string | null>(null)
const rightBOMId = ref<string | null>(null)
const loading = ref(false)
const errorMsg = ref<string | null>(null)
const searchKeyword = ref('')
const showSameRows = ref(true)
const showOnlyLeft = ref(true)
const showOnlyRight = ref(true)
const showChanged = ref(true)

interface BOMItem {
  material_id?: string
  material_no?: string
  material_name?: string
  quantity?: number
  spec?: string
  unit?: string
  subsystem?: string
  [k: string]: unknown
}

interface DiffRow {
  key: string
  material_no: string
  material_name: string
  diff_type: 'only_left' | 'only_right' | 'changed' | 'same'
  left_qty: number | null
  right_qty: number | null
  left_unit: string | null
  right_unit: string | null
  left_spec: string | null
  right_spec: string | null
  changed_fields: string[]
}

const leftItems = ref<BOMItem[]>([])
const rightItems = ref<BOMItem[]>([])

useAutoRefreshBomData('diff-view', () => {
  if (leftBOMId.value || rightBOMId.value) {
    loadDiff()
  }
})

const IconDiff = () => h('svg', { viewBox: '0 0 24 24', width: 15, height: 15, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z' }),
])

const IconSwap = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '17 1 21 5 17 9' }),
  h('path', { d: 'M3 11V9a4 4 0 0 1 4-4h14' }),
  h('polyline', { points: '7 23 3 19 7 15' }),
  h('path', { d: 'M21 13v2a4 4 0 0 1-4 4H3' }),
])

const IconSearch = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: 11, cy: 11, r: 8 }),
  h('line', { x1: 21, y1: 21, x2: 16.65, y2: 16.65 }),
])

const IconDownload = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4' }),
  h('polyline', { points: '7 10 12 15 17 10' }),
  h('line', { x1: 12, y1: 15, x2: 12, y2: 3 }),
])

const bomOptions = computed(() => {
  const opts: { label: string; value: string; level: BomScope }[] = []
  function walk(nodes: any[]): void {
    for (const n of nodes) {
      opts.push({
        label: `${n.bom.bom_no} v${n.bom.version}`,
        value: n.bom.id,
        level: n.level,
      })
      if (n.children?.length) walk(n.children)
    }
  }
  if (store.projectBOMTree?.roots) walk(store.projectBOMTree.roots)
  return opts
})

const stats = computed(() => {
  let onlyLeft = 0, onlyRight = 0, changed = 0, same = 0
  for (const r of diffRows.value) {
    if (r.diff_type === 'only_left') onlyLeft++
    else if (r.diff_type === 'only_right') onlyRight++
    else if (r.diff_type === 'changed') changed++
    else same++
  }
  return { onlyLeft, onlyRight, changed, same, total: diffRows.value.length }
})

const diffRows = computed<DiffRow[]>(() => {
  const map = new Map<string, DiffRow>()
  for (const it of leftItems.value) {
    const k = it.material_no || it.material_id || JSON.stringify(it).slice(0, 50)
    map.set(k, {
      key: `L-${k}`,
      material_no: it.material_no || '—',
      material_name: it.material_name || '—',
      diff_type: 'only_left',
      left_qty: it.quantity ?? null,
      right_qty: null,
      left_unit: it.unit ?? null,
      right_unit: null,
      left_spec: it.spec ?? null,
      right_spec: null,
      changed_fields: [],
    })
  }
  for (const it of rightItems.value) {
    const k = it.material_no || it.material_id || JSON.stringify(it).slice(0, 50)
    const existing = map.get(k)
    if (existing) {
      const changed: string[] = []
      if ((existing.left_qty ?? null) !== (it.quantity ?? null)) changed.push('数量')
      if ((existing.left_unit ?? null) !== (it.unit ?? null)) changed.push('单位')
      if ((existing.left_spec ?? null) !== (it.spec ?? null)) changed.push('规格')
      existing.diff_type = changed.length ? 'changed' : 'same'
      existing.right_qty = it.quantity ?? null
      existing.right_unit = it.unit ?? null
      existing.right_spec = it.spec ?? null
      existing.changed_fields = changed
    } else {
      map.set(k, {
        key: `R-${k}`,
        material_no: it.material_no || '—',
        material_name: it.material_name || '—',
        diff_type: 'only_right',
        left_qty: null,
        right_qty: it.quantity ?? null,
        left_unit: null,
        right_unit: it.unit ?? null,
        left_spec: null,
        right_spec: it.spec ?? null,
        changed_fields: [],
      })
    }
  }
  const order: Record<string, number> = { only_left: 0, changed: 1, only_right: 2, same: 3 }
  return Array.from(map.values()).sort((a, b) => order[a.diff_type] - order[b.diff_type])
})

const filteredDiffRows = computed(() => {
  let result = diffRows.value
  if (searchKeyword.value) {
    const kw = searchKeyword.value.toLowerCase()
    result = result.filter(r =>
      r.material_no.toLowerCase().includes(kw) ||
      r.material_name.toLowerCase().includes(kw)
    )
  }
  result = result.filter(r => {
    if (r.diff_type === 'only_left') return showOnlyLeft.value
    if (r.diff_type === 'only_right') return showOnlyRight.value
    if (r.diff_type === 'changed') return showChanged.value
    if (r.diff_type === 'same') return showSameRows.value
    return true
  })
  return result
})

const diffTypeLabel: Record<DiffRow['diff_type'], string> = {
  only_left: '左侧独有',
  only_right: '右侧独有',
  changed: '字段不同',
  same: '无变化',
}

const diffTypeColor: Record<DiffRow['diff_type'], string> = {
  only_left: 'error',
  only_right: 'success',
  changed: 'warning',
  same: 'default',
}

const columns = computed<DataTableColumns<DiffRow>>(() => [
  { title: '物料编号', key: 'material_no', width: 140, ellipsis: { tooltip: true } },
  { title: '物料名称', key: 'material_name', minWidth: 140, ellipsis: { tooltip: true } },
  {
    title: '差异类型',
    key: 'diff_type',
    width: 110,
    render: (r) => h(NTag, { type: diffTypeColor[r.diff_type] as any, size: 'small', bordered: false }, () => diffTypeLabel[r.diff_type]),
  },
  {
    title: '变更字段',
    key: 'changed_fields',
    width: 130,
    render: (r) => r.changed_fields.length
      ? r.changed_fields.map(f => h(NTag, { size: 'small', type: 'warning', bordered: false, style: 'margin-right: 4px' }, () => f))
      : '—',
  },
  { title: '左数量', key: 'left_qty', width: 90, render: (r) => r.left_qty ?? '—' },
  { title: '右数量', key: 'right_qty', width: 90, render: (r) => r.right_qty ?? '—' },
  { title: '左单位', key: 'left_unit', width: 70, render: (r) => r.left_unit ?? '—' },
  { title: '右单位', key: 'right_unit', width: 70, render: (r) => r.right_unit ?? '—' },
  { title: '左规格', key: 'left_spec', minWidth: 120, ellipsis: { tooltip: true }, render: (r) => r.left_spec ?? '—' },
  { title: '右规格', key: 'right_spec', minWidth: 120, ellipsis: { tooltip: true }, render: (r) => r.right_spec ?? '—' },
])

async function loadBOMItems(bomId: string): Promise<BOMItem[]> {
  const r: any = await bomScopeAPI.expandBOM(bomId)
  const data = r || r
  return Array.isArray(data) ? data : (data?.items || [])
}

async function loadDiff() {
  if (!leftBOMId.value || !rightBOMId.value) {
    leftItems.value = []
    rightItems.value = []
    return
  }
  loading.value = true
  errorMsg.value = null
  try {
    const [l, r] = await Promise.all([loadBOMItems(leftBOMId.value), loadBOMItems(rightBOMId.value)])
    leftItems.value = l
    rightItems.value = r
  } catch (e: any) {
    errorMsg.value = e?.message || 'BOM 物料加载失败'
    leftItems.value = []
    rightItems.value = []
  } finally {
    loading.value = false
  }
}

function swapBOMs() {
  const temp = leftBOMId.value
  leftBOMId.value = rightBOMId.value
  rightBOMId.value = temp
}

function exportToCSV() {
  if (!filteredDiffRows.value.length) return
  const headers = ['物料编号', '物料名称', '差异类型', '变更字段', '左数量', '右数量', '左单位', '右单位', '左规格', '右规格']
  const rows = filteredDiffRows.value.map(r => [
    r.material_no,
    r.material_name,
    diffTypeLabel[r.diff_type],
    r.changed_fields.join(';'),
    r.left_qty ?? '',
    r.right_qty ?? '',
    r.left_unit ?? '',
    r.right_unit ?? '',
    r.left_spec ?? '',
    r.right_spec ?? '',
  ])
  const csvContent = [headers.join(','), ...rows.map(r => r.map(c => `"${(c || '').toString().replace(/"/g, '""')}"`).join(','))].join('\n')
  downloadFile(csvContent, `bom-diff-${Date.now()}.csv`, 'text/csv')
}

function exportToJSON() {
  if (!filteredDiffRows.value.length) return
  const data = {
    leftBOMId: leftBOMId.value,
    rightBOMId: rightBOMId.value,
    timestamp: new Date().toISOString(),
    stats: stats.value,
    rows: filteredDiffRows.value,
  }
  downloadFile(JSON.stringify(data, null, 2), `bom-diff-${Date.now()}.json`, 'application/json')
}

function downloadFile(content: string, filename: string, mimeType: string) {
  const blob = new Blob([content], { type: mimeType })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

const exportOptions = [
  { label: '导出 CSV', key: 'csv', icon: () => h(IconDownload) },
  { label: '导出 JSON', key: 'json', icon: () => h(IconDownload) },
]

function handleExport(key: string) {
  if (key === 'csv') exportToCSV()
  else if (key === 'json') exportToJSON()
}

watch([leftBOMId, rightBOMId], loadDiff)
onMounted(() => {
  if (store.currentBomId) {
    leftBOMId.value = store.currentBomId
    bomScopeAPI.getParentBOM(store.currentBomId)
      .then((r: any) => {
        const parent = r?.id || r?.id
        if (parent) rightBOMId.value = parent
      })
      .catch(() => { })
  }
})
</script>

<template>
  <div class="diff-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="15" style="margin-right:6px;vertical-align:-2px;color:#6366f1"><IconDiff /></NIcon>
        EBOM / MBOM 对比
      </span>
      <NSpace :size="6">
        <NTag v-if="stats.total" type="error" size="small" :bordered="false">左侧独有 {{ stats.onlyLeft }}</NTag>
        <NTag v-if="stats.total" type="success" size="small" :bordered="false">右侧独有 {{ stats.onlyRight }}</NTag>
        <NTag v-if="stats.total" type="warning" size="small" :bordered="false">字段不同 {{ stats.changed }}</NTag>
        <NTag v-if="stats.total" size="small" :bordered="false">无变化 {{ stats.same }}</NTag>
      </NSpace>
    </div>

    <div class="view-toolbar">
      <NSpace :size="8" align="center">
        <span class="src-label">A (左):</span>
        <NSelect
          v-model:value="leftBOMId"
          :options="bomOptions"
          placeholder="选择源 BOM"
          size="small"
          filterable
          clearable
          style="width: 220px"
        />
        <NButton size="small" ghost @click="swapBOMs" style="padding:4px 8px" title="交换左右 BOM">
          <NIcon size="14" style="color:#64748b"><IconSwap /></NIcon>
        </NButton>
        <span class="src-label">B (右):</span>
        <NSelect
          v-model:value="rightBOMId"
          :options="bomOptions"
          placeholder="选择目标 BOM"
          size="small"
          filterable
          clearable
          style="width: 220px"
        />
      </NSpace>
    </div>

    <div class="view-filters">
      <div class="filter-search">
        <NInput
          v-model:value="searchKeyword"
          placeholder="搜索物料编号或名称"
          size="small"
          style="width: 240px"
        >
          <template #prefix>
            <NIcon :size="14"><IconSearch /></NIcon>
          </template>
        </NInput>
      </div>
      <div class="filter-checkboxes">
        <NSpace :size="12">
          <NCheckbox v-model:checked="showOnlyLeft" size="small" label-placement="right">
            <span style="color:#d03050;font-size:12px">左侧独有</span>
          </NCheckbox>
          <NCheckbox v-model:checked="showOnlyRight" size="small" label-placement="right">
            <span style="color:#18a058;font-size:12px">右侧独有</span>
          </NCheckbox>
          <NCheckbox v-model:checked="showChanged" size="small" label-placement="right">
            <span style="color:#f0a020;font-size:12px">字段不同</span>
          </NCheckbox>
          <NCheckbox v-model:checked="showSameRows" size="small" label-placement="right">
            <span style="color:#64748b;font-size:12px">无变化</span>
          </NCheckbox>
        </NSpace>
      </div>
      <div class="filter-export">
        <NDropdown :options="exportOptions" @select="handleExport" trigger="click">
          <NButton size="small" type="primary">
            <template #icon><NIcon :size="14"><IconDownload /></NIcon></template>
            导出数据
          </NButton>
        </NDropdown>
      </div>
    </div>

    <div class="view-stats">
      <NCard size="small" class="stat-card stat-error">
        <NStatistic label="左侧独有" :value="stats.onlyLeft" />
      </NCard>
      <NCard size="small" class="stat-card stat-success">
        <NStatistic label="右侧独有" :value="stats.onlyRight" />
      </NCard>
      <NCard size="small" class="stat-card stat-warning">
        <NStatistic label="字段不同" :value="stats.changed" />
      </NCard>
      <NCard size="small" class="stat-card">
        <NStatistic label="无变化" :value="stats.same" />
      </NCard>
    </div>

    <div class="view-table">
      <NSpin :show="loading" size="medium">
        <NEmpty
          v-if="!leftBOMId || !rightBOMId"
          description="请选择左右两个 BOM 进行对比"
          size="medium"
          style="padding: 60px 12px"
        />
        <NDataTable
          v-else-if="filteredDiffRows.length"
          :columns="columns"
          :data="filteredDiffRows"
          :row-key="(r: DiffRow) => r.key"
          size="small"
          :max-height="500"
          striped
          :row-class-name="(r: DiffRow) => `diff-row diff-${r.diff_type}`"
        />
        <NEmpty
          v-else-if="!loading"
          description="筛选后无数据"
          size="medium"
          style="padding: 60px 12px"
        />
      </NSpin>
    </div>
  </div>
</template>

<style scoped>
.diff-view {
  flex: 1 1 auto;
  height: 0;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: transparent;
  overflow: hidden;
}

.view-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  background: #ffffff;
  border-bottom: 1px solid #e5e7eb;
  flex-shrink: 0;
  gap: 12px;
  flex-wrap: wrap;
}

.view-title {
  font-size: 14px;
  font-weight: 600;
  color: #1f2937;
  display: flex;
  align-items: center;
}

.view-toolbar {
  display: flex;
  align-items: center;
  padding: 8px 16px;
  background: #ffffff;
  border-bottom: 1px solid #e5e7eb;
  flex-shrink: 0;
}

.src-label {
  font-size: 12px;
  color: #6b7280;
  font-weight: 600;
}

.view-filters {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  background: #f8fafc;
  border-bottom: 1px solid #e5e7eb;
  flex-shrink: 0;
  gap: 12px;
  flex-wrap: wrap;
}

.filter-search {
  flex-shrink: 0;
}

.filter-checkboxes {
  flex: 1 1 auto;
  display: flex;
  justify-content: center;
}

.filter-export {
  flex-shrink: 0;
}

.view-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
  padding: 8px 16px;
  background: #ffffff;
  border-bottom: 1px solid #e5e7eb;
  flex-shrink: 0;
}

.stat-card {
  text-align: center;
}

.stat-card.stat-error :deep(.n-statistic-value) { color: var(--color-error, #d03050); }
.stat-card.stat-success :deep(.n-statistic-value) { color: var(--color-success, #18a058); }
.stat-card.stat-warning :deep(.n-statistic-value) { color: var(--color-warning, #f0a020); }

.view-table {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  padding: 12px 16px;
  background: #ffffff;
  display: flex;
  flex-direction: column;
}

.view-table :deep(.n-spin-container),
.view-table :deep(.n-spin-content) {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

:deep(.diff-row.diff-only_left) { background: rgba(208, 48, 80, 0.05); }
:deep(.diff-row.diff-only_right) { background: rgba(240, 160, 32, 0.06); }
:deep(.diff-row.diff-changed) { background: rgba(240, 160, 32, 0.06); }

@media (max-width: 1024px) {
  .view-filters {
    flex-direction: column;
    align-items: stretch;
  }
  .filter-checkboxes {
    justify-content: flex-start;
    flex-wrap: wrap;
  }
}

@media (max-width: 768px) {
  .view-stats {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
