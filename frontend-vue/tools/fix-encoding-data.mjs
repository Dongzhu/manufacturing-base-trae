export const files = {
  'field/FieldRecordListView.vue': `<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDataTable, NButton, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listFieldRecords, deleteFieldRecord, FIELD_STATUS, type FieldRecord } from '@/api/field'
import { getFieldModule } from '@/config/fieldModules'
import { getFieldModuleCapability, capabilityTags } from '@/config/entityCapabilities'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()

const moduleKey = computed(() => String(route.meta.fieldModuleKey ?? ''))
const mod = computed(() => getFieldModule(moduleKey.value))
const cap = computed(() => getFieldModuleCapability(moduleKey.value))
const capTags = computed(() => (cap.value ? capabilityTags(cap.value) : []))

const loading = ref(false)
const data = ref<FieldRecord[]>([])
const total = ref(0)
const page = ref(1)

const statusType: Record<string, 'default' | 'info' | 'warning' | 'success'> = {
  draft: 'default', planned: 'default', pending: 'warning', in_progress: 'info',
  confirmed: 'success', completed: 'success', passed: 'success', active: 'success',
}

async function load() {
  if (!moduleKey.value) return
  loading.value = true
  try {
    const res = await listFieldRecords(moduleKey.value, { page: page.value, page_size: 20, ...scopeParams.value })
    data.value = res.data.items
    total.value = res.data.total
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleDelete(row: FieldRecord) {
  try {
    await deleteFieldRecord(moduleKey.value, row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

const columns = computed<DataTableColumns<FieldRecord>>(() => [
  { title: '单号', key: 'doc_no', minWidth: 150 },
  { title: '状态', key: 'status', width: 100, render: (r) => h(NTag, { type: statusType[r.status] ?? 'default' }, () => FIELD_STATUS[r.status] ?? r.status) },
  { title: '链路 ID', key: 'correlation_id', width: 120, ellipsis: { tooltip: true }, render: (r) => (r.correlation_id ? \`\${r.correlation_id.slice(0, 8)}…\` : '-') },
  { title: '创建时间', key: 'created_at', width: 160, render: (r) => r.created_at?.slice(0, 19) ?? '-' },
  {
    title: '操作', key: 'actions', width: 220,
    render: (r) => h(NSpace, { size: 4 }, () => [
      h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: mod.value.detailRoute, params: { id: r.id } }) }, () => '详情'),
      ['draft', 'planned', 'pending'].includes(r.status) ? h(NButton, { quaternary: true, onClick: () => router.push({ name: mod.value.editRoute, params: { id: r.id } }) }, () => '编辑') : null,
      ['draft', 'planned', 'pending', 'cancelled'].includes(r.status) ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, { trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'), default: () => '确认删除该记录？' }) : null,
    ]),
  },
])

onMounted(load)
useScopeReload(() => { page.value = 1; load() })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>{{ mod.title }}</h2>
        <p class="subtitle">{{ mod.description }}</p>
        <NSpace v-if="capTags.length" class="capability-tags" :size="8">
          <NTag v-for="tag in capTags" :key="tag" :bordered="false">{{ tag }}</NTag>
        </NSpace>
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar v-if="cap?.data_io_key" :entity="cap.data_io_key" :label="mod.title" :importable="cap.import" :exportable="cap.export" @imported="load" />
        <NButton type="primary" @click="router.push({ name: mod.createRoute })">新建</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无记录" :description="\`点击右上角新建\${mod.title}记录\`" action-label="新建" @action="router.push({ name: mod.createRoute })" />
      <NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="isMobile ? 720 : undefined" striped :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" />
    </div>
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
`,
}
