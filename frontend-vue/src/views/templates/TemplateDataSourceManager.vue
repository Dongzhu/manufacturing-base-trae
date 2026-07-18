<script setup lang="ts">
/**
 * TemplateDataSourceManager
 * --------------------------------------------------------
 * 数据源管理工作台 - 用于配置/编辑/预览后端字段数据源
 * 5 种类型: constant / db_table / db_query / aggregate / api
 */
import { ref, computed, onMounted, h } from 'vue'
import {
  NCard, NSpace, NButton, NInput, NSelect, NTag, NDataTable, NForm, NFormItem,
  NSwitch, NModal, NPopconfirm, useMessage, NSpin, NDrawer, NDrawerContent,
  NText, NScrollbar, NCode, NGrid, NGi,
  type DataTableColumns,
} from 'naive-ui'
import {
  listTemplateDataSources, createTemplateDataSource, updateTemplateDataSource,
  deleteTemplateDataSource, previewTemplateDataSource,
  DATA_SOURCE_TYPES, type TemplateDataSource, type DataSourceInput, type DataSourceType,
} from '@/api/template-samples'
import { useBreakpoints } from '@/composables/useBreakpoints'
import PageHeader from '@/components/PageHeader.vue'
import { useRouter } from 'vue-router'

const message = useMessage()
const router = useRouter()
const { isMobile } = useBreakpoints()

const allList = ref<TemplateDataSource[]>([])
const loading = ref(false)
const filterType = ref<DataSourceType | null>(null)
const filterEnabled = ref<'enabled' | 'disabled' | null>(null)
const filterKeyword = ref('')

const list = computed(() => {
  let result = allList.value
  if (filterType.value) {
    result = result.filter(d => d.source_type === filterType.value)
  }
  if (filterEnabled.value) {
    const enabled = filterEnabled.value === 'enabled'
    result = result.filter(d => d.enabled === enabled)
  }
  if (filterKeyword.value) {
    const kw = filterKeyword.value.toLowerCase()
    result = result.filter(d =>
      d.source_code.toLowerCase().includes(kw) ||
      d.source_name.toLowerCase().includes(kw) ||
      (d.description ?? '').toLowerCase().includes(kw)
    )
  }
  return result
})

const stats = computed(() => {
  const total = allList.value.length
  const enabledCount = allList.value.filter(d => d.enabled).length
  const disabledCount = total - enabledCount
  const builtinCount = allList.value.filter(d => d.is_builtin).length
  return { total, enabledCount, disabledCount, builtinCount }
})

async function fetchList() {
  loading.value = true
  try {
    allList.value = await listTemplateDataSources({})
  } catch (e: any) {
    message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(fetchList)

const editorOpen = ref(false)
const editingId = ref<string | null>(null)
const form = ref<DataSourceInput>({
  source_code: '',
  source_name: '',
  source_type: 'constant' as DataSourceType,
  description: '',
  config: {},
  enabled: true,
})
const configJson = ref('{}')

function openCreate() {
  form.value = {
    source_code: '',
    source_name: '',
    source_type: 'constant',
    description: '',
    config: {},
    enabled: true,
  }
  configJson.value = '{}'
  editingId.value = null
  editorOpen.value = true
}

function openEdit(row: TemplateDataSource) {
  form.value = {
    source_code: row.source_code,
    source_name: row.source_name,
    source_type: row.source_type,
    description: row.description ?? '',
    config: row.config ?? {},
    enabled: row.enabled,
  }
  configJson.value = JSON.stringify(row.config ?? {}, null, 2)
  editingId.value = row.id
  editorOpen.value = true
}

async function save() {
  let cfg: Record<string, unknown> = {}
  try {
    cfg = JSON.parse(configJson.value || '{}')
  } catch {
    message.error('Config JSON 格式错误')
    return
  }
  form.value.config = cfg
  try {
    if (editingId.value) {
      await updateTemplateDataSource(editingId.value, form.value)
      message.success('已更新')
    } else {
      await createTemplateDataSource(form.value)
      message.success('已创建')
    }
    editorOpen.value = false
    fetchList()
  } catch (e: any) {
    message.error(e?.message || '保存失败')
  }
}

async function doDelete(row: TemplateDataSource) {
  try {
    await deleteTemplateDataSource(row.id)
    message.success('已删除')
    fetchList()
  } catch (e: any) {
    message.error(e?.message || '删除失败')
  }
}

const previewOpen = ref(false)
const previewData = ref<any>(null)
const previewLoading = ref(false)
const previewParamsJson = ref('{}')
const previewTarget = ref<TemplateDataSource | null>(null)

async function openPreview(row: TemplateDataSource) {
  previewTarget.value = row
  previewParamsJson.value = '{}'
  previewData.value = null
  previewOpen.value = true
}

async function runPreview() {
  if (!previewTarget.value) return
  let p: Record<string, unknown> = {}
  try {
    p = JSON.parse(previewParamsJson.value || '{}')
  } catch {
    message.error('参数 JSON 格式错误')
    return
  }
  previewLoading.value = true
  try {
    const r = await previewTemplateDataSource(previewTarget.value.id, p)
    previewData.value = r
    message.success(`共 ${r.rows_count} 行，耗时 ${r.duration_ms}ms`)
  } catch (e: any) {
    message.error(e?.message || '预览失败')
  } finally {
    previewLoading.value = false
  }
}

const columns = computed<DataTableColumns<TemplateDataSource>>(() => [
  { title: '编码', key: 'source_code', width: 180 },
  { title: '名称', key: 'source_name', width: 200 },
  {
    title: '类型', key: 'source_type', width: 100,
    render: (r) => h(NTag, { type: 'info', size: 'small' }, () => r.source_type),
  },
  { title: '说明', key: 'description', ellipsis: { tooltip: true } },
  {
    title: '状态', key: 'enabled', width: 80,
    render: (r) => h(NTag, { type: r.enabled ? 'success' : 'default', size: 'small' }, () => r.enabled ? '启用' : '禁用'),
  },
  {
    title: '内置', key: 'is_builtin', width: 70,
    render: (r) => r.is_builtin ? h(NTag, { type: 'warning', size: 'small' }, () => '内置') : null,
  },
  {
    title: '操作', key: 'op', width: 220, fixed: 'right',
    render: (r) => h(NSpace, { size: 4 }, () => [
      h(NButton, { size: 'tiny', onClick: () => openPreview(r) }, () => '预览'),
      h(NButton, { size: 'tiny', type: 'primary', onClick: () => openEdit(r) }, () => '编辑'),
      h(NPopconfirm, { onPositiveClick: () => doDelete(r) }, {
        trigger: () => h(NButton, { size: 'tiny', type: 'error', ghost: true, disabled: r.is_builtin }, () => '删除'),
        default: () => '确认删除？',
      }),
    ]),
  },
])
</script>

<template>
  <div class="page">
    <PageHeader
      title="字段数据源管理"
      subtitle="配置/编辑/预览后端字段数据源，支持常量、数据库表、SQL查询、聚合、API等5种类型"
    >
      <template #actions>
        <NButton @click="router.push({ name: 'custom-templates' })" quaternary>
          <template #icon>📄</template>
          报告模板
        </NButton>
        <NButton @click="router.push({ name: 'template-samples' })" quaternary>
          <template #icon>📋</template>
          模板样例
        </NButton>
        <NButton @click="router.push({ name: 'signature-manage' })" quaternary>
          <template #icon>✍️</template>
          签章管理
        </NButton>
        <NButton type="primary" @click="openCreate">
          <template #icon>
            <span>+</span>
          </template>
          新增数据源
        </NButton>
      </template>
    </PageHeader>

    <NSpin :show="loading">
      <NGrid :cols="4" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">数据源总数</div>
            <div class="kpi-value">{{ stats.total }}</div>
            <div class="kpi-trend">全部配置的数据源</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">已启用</div>
            <div class="kpi-value" style="color: var(--color-success)">{{ stats.enabledCount }}</div>
            <div class="kpi-trend">当前可用数据源</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">已禁用</div>
            <div class="kpi-value" style="color: var(--text-tertiary)">{{ stats.disabledCount }}</div>
            <div class="kpi-trend">暂时禁用数据源</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">内置数据源</div>
            <div class="kpi-value" style="color: var(--color-warning)">{{ stats.builtinCount }}</div>
            <div class="kpi-trend">系统内置不可删除</div>
          </NCard>
        </NGi>
      </NGrid>

      <NCard class="glass-card mt-section" :bordered="false">
        <template #header>
          <NSpace :wrap="isMobile ? true : false" :size="8" align="center" class="filter-bar">
            <NInput v-model:value="filterKeyword" placeholder="搜索编码/名称" clearable style="min-width: 200px; max-width: 280px" @keyup.enter="fetchList" />
            <NText depth="2" class="filter-label">类型</NText>
            <NSelect v-model:value="filterType" :options="DATA_SOURCE_TYPES" placeholder="全部" clearable style="width: 160px" />
            <NText depth="2" class="filter-label">状态</NText>
            <NSelect v-model:value="filterEnabled"
              :options="[{ label: '启用', value: 'enabled' }, { label: '禁用', value: 'disabled' }]"
              placeholder="全部" clearable style="width: 120px"
            />
            <NSpace :size="8">
              <NButton type="primary" @click="() => { filterType = null; filterEnabled = null; filterKeyword = '' }">重置</NButton>
            </NSpace>
          </NSpace>
        </template>
      </NCard>

      <NCard class="glass-card table-wrap mt-section" :bordered="false">
        <NDataTable :columns="columns" :data="list" :bordered="false" striped />
      </NCard>
    </NSpin>

    <NDrawer v-model:show="editorOpen" :width="isMobile ? '100%' : 640" placement="right" aria-label="数据源编辑器">
      <NDrawerContent :title="editingId ? '编辑数据源' : '新建数据源'" closable>
        <NForm label-placement="top">
          <NFormItem label="编码" required>
            <NInput v-model:value="form.source_code" placeholder="例如: const.current_user" :disabled="!!editingId" />
          </NFormItem>
          <NFormItem label="名称" required>
            <NInput v-model:value="form.source_name" placeholder="数据源显示名" />
          </NFormItem>
          <NFormItem label="类型" required>
            <NSelect v-model:value="form.source_type" :options="DATA_SOURCE_TYPES" />
          </NFormItem>
          <NFormItem label="说明">
            <NInput v-model:value="form.description" type="textarea" :rows="2" />
          </NFormItem>
          <NFormItem label="启用">
            <NSwitch v-model:value="form.enabled" />
          </NFormItem>
          <NFormItem :label="`Config (JSON, ${form.source_type})`">
            <NInput v-model:value="configJson" type="textarea" :rows="10" />
          </NFormItem>
          <div class="modal-footer-actions">
            <NButton type="primary" @click="save">保存</NButton>
            <NButton @click="editorOpen = false">取消</NButton>
          </div>
        </NForm>
      </NDrawerContent>
    </NDrawer>

    <NModal v-model:show="previewOpen" preset="card" :title="`预览: ${previewTarget?.source_name ?? ''}`" style="width: isMobile ? '95%' : '720px'">
      <NSpace vertical>
        <NFormItem label="参数 (JSON)">
          <NInput v-model:value="previewParamsJson" type="textarea" :rows="3" />
        </NFormItem>
        <NSpace>
          <NButton type="primary" :loading="previewLoading" @click="runPreview">执行预览</NButton>
        </NSpace>
        <NScrollbar style="max-height: 360px">
          <NCode v-if="previewData" :code="JSON.stringify(previewData, null, 2)" language="json" />
          <NText v-else depth="3">未执行</NText>
        </NScrollbar>
      </NSpace>
    </NModal>
  </div>
</template>

<style scoped>
.kpi-card {
  cursor: default;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  border-radius: var(--radius-md);
  overflow: hidden;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-title {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 500;
}

.kpi-value {
  font-size: clamp(24px, 5vw, 32px);
  font-weight: 700;
  margin: 8px 0 4px;
  color: var(--text-primary);
}

.kpi-trend {
  font-size: var(--font-size-sm);
  color: var(--text-tertiary);
}

.filter-bar {
  width: 100%;
}

.filter-label {
  white-space: nowrap;
}
</style>
