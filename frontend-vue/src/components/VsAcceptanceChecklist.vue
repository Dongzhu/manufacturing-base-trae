<script setup lang="ts">
import { computed, h } from 'vue'
import { NDataTable, NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'

const props = defineProps<{
  extData?: Record<string, unknown> | null
}>()

type Row = Record<string, string>

function asRows(key: string): Row[] {
  const raw = props.extData?.[key]
  if (!Array.isArray(raw)) return []
  return raw as Row[]
}

const installationChecks = computed(() => asRows('installation_checks'))
const functionTests = computed(() => asRows('function_tests'))
const imageQualityTests = computed(() => asRows('image_quality_tests'))
const storageTests = computed(() => asRows('storage_tests'))

const standard = computed(() => String(props.extData?.acceptance_standard ?? 'DL/T 283.3-2018'))

const show = computed(
  () =>
    installationChecks.value.length +
      functionTests.value.length +
      imageQualityTests.value.length +
      storageTests.value.length >
    0,
)

function resultTag(result: string) {
  return result === '合格' ? 'success' : result === '不合格' ? 'error' : 'default'
}

function makeColumns(cols: { title: string; key: string }[]): DataTableColumns<Row> {
  return cols.map((c) => ({
    title: c.title,
    key: c.key,
    minWidth: 100,
    render: (r) => {
      if (c.key === 'result') {
        return h(NTag, { size: 'small', type: resultTag(String(r.result)) }, () => r.result ?? '—')
      }
      return r[c.key] ?? '—'
    },
  }))
}

const installCols = makeColumns([
  { title: '检查项', key: 'item' },
  { title: '安装位置', key: 'location' },
  { title: '固定方式', key: 'fix_method' },
  { title: '接线规范性', key: 'wiring' },
  { title: '结论', key: 'result' },
])
const funcCols = makeColumns([
  { title: '测试项', key: 'item' },
  { title: '测试方法', key: 'method' },
  { title: '预期结果', key: 'expected' },
  { title: '实测结果', key: 'actual' },
  { title: '结论', key: 'result' },
])
const imageCols = makeColumns([
  { title: '测试点', key: 'point' },
  { title: '分辨率', key: 'resolution' },
  { title: '色彩还原', key: 'color' },
  { title: '低照度表现', key: 'low_light' },
  { title: '结论', key: 'result' },
])
const storageCols = makeColumns([
  { title: '测试项', key: 'item' },
  { title: '录像时长', key: 'duration' },
  { title: '覆盖策略', key: 'policy' },
  { title: '回放流畅度', key: 'playback' },
  { title: '结论', key: 'result' },
])
</script>

<template>
  <div v-if="show" class="glass-card section vs-acceptance-panel">
    <h3>DL/T 283.3 验收检测表 · {{ standard }}</h3>

    <section v-if="installationChecks.length" class="vs-table-block">
      <h4>一、设备安装检查表</h4>
      <NDataTable :columns="installCols" :data="installationChecks" size="small" :bordered="true" />
    </section>

    <section v-if="functionTests.length" class="vs-table-block">
      <h4>二、系统功能测试表</h4>
      <NDataTable :columns="funcCols" :data="functionTests" size="small" :bordered="true" />
    </section>

    <section v-if="imageQualityTests.length" class="vs-table-block">
      <h4>三、图像质量测试表</h4>
      <NDataTable :columns="imageCols" :data="imageQualityTests" size="small" :bordered="true" />
    </section>

    <section v-if="storageTests.length" class="vs-table-block">
      <h4>四、存储功能测试表</h4>
      <NDataTable :columns="storageCols" :data="storageTests" size="small" :bordered="true" />
    </section>
  </div>
</template>

<style scoped>
.vs-acceptance-panel h3 {
  margin-bottom: 16px;
}

.vs-table-block {
  margin-bottom: 20px;
}

.vs-table-block h4 {
  font-size: var(--font-size-sm);
  font-weight: 600;
  margin: 0 0 8px;
  color: var(--text-secondary);
}
</style>
