<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NCard, NSpace, NButton, NTag, NDataTable, NEmpty, NSpin, NDescriptions,
  NDescriptionsItem, NModal, NForm, NFormItem, NInput, NInputNumber,
  NStatistic, NGrid, NGi, NAlert, useMessage,
  type DataTableColumns, type FormInst,
} from 'naive-ui'
import {
  listArchives, getArchiveStats, destroyArchive,
  ARCHIVE_STATUS_LABELS, ARCHIVE_FORMAT_LABELS, ARCHIVE_FILE_TYPE_LABELS,
  type ContractArchive, type ArchiveStats, type ArchiveFormat,
} from '@/api/contract'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useWorkScope } from '@/composables/useWorkScope'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { scopeParams } = useWorkScope()
const { isMobile } = useBreakpoints()

const acting = ref(false)
const selectedArchive = ref<ContractArchive | null>(null)
const showDetail = ref(false)
const showDestroy = ref(false)
const destroyTarget = ref<ContractArchive | null>(null)
const destroyReason = ref('')
const destroyFormRef = ref<FormInst | null>(null)

const filterYear = ref<number | null>(null)
const filterFondCode = ref<string>('')

const fileCheckedRowKeys = ref<(string | number)[]>([])
const fileHasSelection = computed(() => fileCheckedRowKeys.value.length > 0)
const fileSelectedCount = computed(() => fileCheckedRowKeys.value.length)

function getFileRowKey(row: NonNullable<ContractArchive['files']>[number]): string | number {
  return row.id
}

function handleFileCheck(rowKeys: (string | number)[]) {
  fileCheckedRowKeys.value = rowKeys
}

const {
  loading, data: archives, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount,
  load, handlePageChange, handlePageSizeChange, handleCheck, getRowKey,
} = useListTable<ContractArchive>(
  async (params) => {
    const queryParams: Record<string, string | number | undefined> = {
      page: params.page as number,
      page_size: params.page_size as number,
      ...scopeParams.value,
    }
    if (filterYear.value) queryParams.year = filterYear.value
    if (filterFondCode.value) queryParams.fond_code = filterFondCode.value
    const res = await listArchives(queryParams as { year?: number; fond_code?: string; project_id?: string })
    return { items: res?.items ?? [], total: res?.total ?? 0 }
  },
)

const stats = ref<ArchiveStats | null>(null)

async function reloadStats() {
  try {
    stats.value = await getArchiveStats()
  } catch {
    stats.value = null
  }
}

async function handleLoad() {
  await Promise.all([load(), reloadStats()])
  fileCheckedRowKeys.value = []
}

function viewDetail(archive: ContractArchive) {
  selectedArchive.value = archive
  fileCheckedRowKeys.value = []
  showDetail.value = true
}

function openDestroy(archive: ContractArchive) {
  destroyTarget.value = archive
  destroyReason.value = ''
  showDestroy.value = true
}

async function handleDestroy() {
  if (!destroyTarget.value) return
  if (!destroyReason.value.trim()) {
    message.warning('请填写销毁原因')
    return
  }
  acting.value = true
  try {
    await destroyArchive(destroyTarget.value.id, destroyReason.value)
    message.success('归档已标记销毁')
    showDestroy.value = false
    await handleLoad()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '销毁失败')
  } finally {
    acting.value = false
  }
}

function formatDateTime(s?: string) {
  if (!s) return '-'
  return new Date(s).toLocaleString('zh-CN')
}

function formatDate(s?: string) {
  if (!s) return '-'
  return new Date(s).toLocaleDateString('zh-CN')
}

function formatHash(hash?: string) {
  if (!hash) return '-'
  return hash.length > 24 ? hash.slice(0, 12) + '...' + hash.slice(-8) : hash
}

function formatFileSize(size?: number) {
  if (size == null) return '-'
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(2)} MB`
}

const archiveColumns: DataTableColumns<ContractArchive> = [
  { type: 'selection' },
  {
    title: '档号',
    key: 'archive_no',
    minWidth: 200,
    render: (a) => h('span', { class: 'mono' }, a.archive_no),
  },
  {
    title: '状态',
    key: 'archive_status',
    width: 100,
    render: (a) => {
      const s = ARCHIVE_STATUS_LABELS[a.archive_status ?? 'active'] ?? { label: a.archive_status ?? '-', type: 'default' as const }
      return h(NTag, { size: 'small', type: s.type, round: true }, () => s.label)
    },
  },
  {
    title: '归档格式',
    key: 'archive_format',
    width: 130,
    render: (a) => ARCHIVE_FORMAT_LABELS[a.archive_format as ArchiveFormat] ?? a.archive_format,
  },
  {
    title: '四性检验',
    key: 'four_properties',
    width: 220,
    render: (a) => h(NSpace, { size: 4, wrap: true }, () => [
      h(NTag, { size: 'small', type: a.authenticity_verified ? 'success' : 'error', bordered: false, round: true }, () => '真实性'),
      h(NTag, { size: 'small', type: a.integrity_verified ? 'success' : 'error', bordered: false, round: true }, () => '完整性'),
      h(NTag, { size: 'small', type: a.usability_verified ? 'success' : 'error', bordered: false, round: true }, () => '可用性'),
      h(NTag, { size: 'small', type: a.security_verified ? 'success' : 'error', bordered: false, round: true }, () => '安全性'),
    ]),
  },
  {
    title: '保管期限',
    key: 'retention',
    width: 100,
    render: (a) => `${a.retention_period} 年`,
  },
  {
    title: '到期日期',
    key: 'retention_until',
    width: 110,
    render: (a) => formatDate(a.retention_until),
  },
  {
    title: '归档时间',
    key: 'archived_at',
    width: 160,
    render: (a) => formatDateTime(a.archived_at),
  },
  {
    title: '完整性哈希',
    key: 'integrity_hash',
    minWidth: 160,
    ellipsis: { tooltip: true },
    render: (a) => h('span', { class: 'mono' }, formatHash(a.integrity_hash)),
  },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    fixed: 'right',
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: ContractArchive) => viewDetail(r),
          },
          {
            key: 'destroy',
            label: '销毁',
            danger: true,
            confirmText: '确认销毁此归档？销毁后不可恢复',
            showWhen: (r: ContractArchive) =>
              !!(r.archive_status === 'archived' && r.retention_until && new Date(r.retention_until) < new Date()),
            handler: (r: ContractArchive) => openDestroy(r),
          },
        ],
      }),
  },
]

const fileColumns: DataTableColumns<NonNullable<ContractArchive['files']>[number]> = [
  { type: 'selection' },
  { title: '文件名', key: 'file_name', minWidth: 200, ellipsis: { tooltip: true } },
  {
    title: '类型',
    key: 'file_type',
    width: 100,
    render: (f) => ARCHIVE_FILE_TYPE_LABELS[f.file_type ?? ''] ?? f.file_type ?? '-',
  },
  { title: '格式', key: 'file_format', width: 80 },
  {
    title: '大小',
    key: 'file_size',
    width: 100,
    render: (f) => formatFileSize(f.file_size),
  },
  {
    title: '哈希',
    key: 'file_hash',
    minWidth: 160,
    ellipsis: { tooltip: true },
    render: (f) => h('span', { class: 'mono' }, formatHash(f.file_hash)),
  },
  {
    title: '操作', key: 'actions', width: 100,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'view',
            label: '查看',
            type: 'primary',
            handler: () => { message.info('文件查看功能开发中') },
          },
        ],
      }),
  },
]

onMounted(handleLoad)

const {
  hoveredItem: hoveredArchive,
  cardStyle: archiveHoverCardStyle,
  isVisible: archiveHoverCardVisible,
  getRowProps: getArchiveRowProps,
  handleCardEnter: handleArchiveCardEnter,
  handleCardLeave: handleArchiveCardLeave,
} = useHoverInfo<ContractArchive>({ cardClass: 'contract-archive-hover-info' })

const {
  hoveredItem: hoveredArchiveFile,
  cardStyle: fileHoverCardStyle,
  isVisible: fileHoverCardVisible,
  getRowProps: getFileHoverRowProps,
  handleCardEnter: handleFileCardEnter,
  handleCardLeave: handleFileCardLeave,
} = useHoverInfo<NonNullable<ContractArchive['files']>[number]>({ cardClass: 'contract-archive-file-hover-info' })

const archiveScrollX = useScrollX(archiveColumns, { fixedRightPadding: 48, maxWidth: 1800 })
const fileScrollX = useScrollX(fileColumns, { fixedRightPadding: 48, maxWidth: 1800 })

const statsGridCols = computed(() => isMobile ? 2 : 4)
</script>

<template>
  <div class="page contract-archive-page">
    <header class="page-header page-header--top">
      <div>
        <h2>合同归档 + 电子档案管理</h2>
        <p class="subtitle">依据 GB/T 18894-2016《电子文件归档与电子档案管理规范》四性检验 + SM2 数字签名 + 长期保存</p>
      </div>
      <NSpace class="page-actions" :wrap="true" :size="12">
        <NButton @click="handleLoad">刷新</NButton>
      </NSpace>
    </header>

    <NAlert v-if="stats?.pending_destroy && stats.pending_destroy > 0" type="warning" :show-icon="true" class="mb-md">
      有 {{ stats.pending_destroy }} 件档案即将到期（3个月内），请及时处理
    </NAlert>

    <NGrid v-if="stats" :cols="statsGridCols" :x-gap="12" :y-gap="12" class="stats-grid">
      <NGi>
        <NCard size="small" class="glass-card kpi-card kpi-card--total" :bordered="false">
          <NStatistic label="归档总数" :value="stats.total_count">
            <template #suffix><span class="stat-unit">件</span></template>
          </NStatistic>
        </NCard>
      </NGi>
      <NGi>
        <NCard size="small" class="glass-card kpi-card kpi-card--active" :bordered="false">
          <NStatistic label="在档" :value="stats.archived_count">
            <template #suffix><span class="stat-unit">件</span></template>
          </NStatistic>
        </NCard>
      </NGi>
      <NGi>
        <NCard size="small" class="glass-card kpi-card kpi-card--destroyed" :bordered="false">
          <NStatistic label="已销毁" :value="stats.destroyed_count">
            <template #suffix><span class="stat-unit">件</span></template>
          </NStatistic>
        </NCard>
      </NGi>
      <NGi>
        <NCard size="small" class="glass-card kpi-card kpi-card--pending" :bordered="false">
          <NStatistic label="即将到期" :value="stats.pending_destroy">
            <template #suffix><span class="stat-unit">件（3个月内）</span></template>
          </NStatistic>
        </NCard>
      </NGi>
    </NGrid>

    <NCard size="small" class="glass-card section archive-list-card" :bordered="false">
      <template #header>
        <div class="card-header">
          <span class="card-title">归档记录</span>
        </div>
      </template>
      <template #header-extra>
        <NSpace :size="8" align="center" :wrap="isMobile">
          <NInputNumber v-model:value="filterYear" placeholder="年度" :min="2000"
            :max="2100"
            clearable style="width: 120px"
          />
          <NInput v-model:value="filterFondCode"
            placeholder="全宗号"
            clearable style="width: 140px"
          />
          <NButton type="primary" size="small" @click="handleLoad">查询</NButton>
        </NSpace>
      </template>

      <div v-if="hasSelection" class="batch-toolbar">
        <span class="batch-info">已选 {{ selectedCount }} 项</span>
      </div>

      <NSpin :show="loading">
        <NEmpty v-if="!archives.length" description="暂无归档记录" class="empty-state" />
        <NDataTable v-else
          :columns="archiveColumns"
          :data="archives"
          :scroll-x="archiveScrollX"
          striped
          :checked-row-keys="checkedRowKeys"
          @update:checked-row-keys="handleCheck"
          :row-key="getRowKey"
          :row-props="getArchiveRowProps"
          :pagination="{
            page,
            pageSize,
            itemCount: total,
            onUpdatePage: (p: number) => { handlePageChange(p); load() },
            onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
          }"
        />
      </NSpin>
    </NCard>

    <NModal v-model:show="showDetail" preset="card" :title="`归档详情 - ${selectedArchive?.archive_no ?? ''}`"
      style="width: 900px; max-width: 95vw"
      :bordered="false"
      class="archive-detail-modal"
    >
      <div v-if="selectedArchive" class="detail-content">
        <NCard size="small" :bordered="false" class="detail-section">
          <template #header>
            <span class="section-title">档号信息</span>
          </template>
          <NDescriptions :column="isMobile ? 1 : 3" label-placement="left" bordered size="small">
            <NDescriptionsItem label="档号">
              <span class="mono">{{ selectedArchive.archive_no }}</span>
            </NDescriptionsItem>
            <NDescriptionsItem label="全宗号">{{ selectedArchive.fond_code }}</NDescriptionsItem>
            <NDescriptionsItem label="分类号">{{ selectedArchive.category_code }}</NDescriptionsItem>
            <NDescriptionsItem label="年度">{{ selectedArchive.year }}</NDescriptionsItem>
            <NDescriptionsItem label="件号">{{ selectedArchive.sequence_no }}</NDescriptionsItem>
            <NDescriptionsItem label="归档格式">
              {{ ARCHIVE_FORMAT_LABELS[selectedArchive.archive_format as ArchiveFormat] ?? selectedArchive.archive_format }}
            </NDescriptionsItem>
          </NDescriptions>
        </NCard>

        <NCard size="small" :bordered="false" class="detail-section">
          <template #header>
            <span class="section-title">四性检测 <span class="section-subtitle">（GB/T 18894-2016）</span></span>
          </template>
          <NGrid :cols="isMobile ? 2 : 4" :x-gap="8" :y-gap="8">
            <NGi>
              <div class="prop-item" :class="{ ok: selectedArchive.authenticity_verified, fail: !selectedArchive.authenticity_verified }">
                <div class="prop-label">真实性</div>
                <NTag size="small" :type="selectedArchive.authenticity_verified ? 'success' : 'error'" round>
                  {{ selectedArchive.authenticity_verified ? '通过' : '未通过' }}
                </NTag>
              </div>
            </NGi>
            <NGi>
              <div class="prop-item" :class="{ ok: selectedArchive.integrity_verified, fail: !selectedArchive.integrity_verified }">
                <div class="prop-label">完整性</div>
                <NTag size="small" :type="selectedArchive.integrity_verified ? 'success' : 'error'" round>
                  {{ selectedArchive.integrity_verified ? '通过' : '未通过' }}
                </NTag>
              </div>
            </NGi>
            <NGi>
              <div class="prop-item" :class="{ ok: selectedArchive.usability_verified, fail: !selectedArchive.usability_verified }">
                <div class="prop-label">可用性</div>
                <NTag size="small" :type="selectedArchive.usability_verified ? 'success' : 'error'" round>
                  {{ selectedArchive.usability_verified ? '通过' : '未通过' }}
                </NTag>
              </div>
            </NGi>
            <NGi>
              <div class="prop-item" :class="{ ok: selectedArchive.security_verified, fail: !selectedArchive.security_verified }">
                <div class="prop-label">安全性</div>
                <NTag size="small" :type="selectedArchive.security_verified ? 'success' : 'error'" round>
                  {{ selectedArchive.security_verified ? '通过' : '未通过' }}
                </NTag>
              </div>
            </NGi>
          </NGrid>
          <div v-if="selectedArchive.verify_result" class="verify-detail">
            <details>
              <summary>检测详情</summary>
              <pre class="mono">{{ selectedArchive.verify_result }}</pre>
            </details>
          </div>
          <p class="hint">检测时间 {{ formatDateTime(selectedArchive.verify_at) }}</p>
        </NCard>

        <NCard size="small" :bordered="false" class="detail-section">
          <template #header>
            <span class="section-title">SM2 数字签名 <span class="section-subtitle">（GB/T 39786-2021）长期保存</span></span>
          </template>
          <NDescriptions :column="1" label-placement="left" bordered size="small">
            <NDescriptionsItem label="签名值">
              <span class="mono">{{ selectedArchive.signature_value }}</span>
            </NDescriptionsItem>
            <NDescriptionsItem label="签名证书">{{ selectedArchive.signature_cert ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="签名时间">{{ formatDateTime(selectedArchive.signed_at) }}</NDescriptionsItem>
            <NDescriptionsItem label="完整性哈希（SHA-256）">
              <span class="mono">{{ selectedArchive.integrity_hash }}</span>
            </NDescriptionsItem>
          </NDescriptions>
        </NCard>

        <NCard size="small" :bordered="false" class="detail-section">
          <template #header>
            <span class="section-title">保管信息</span>
          </template>
          <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered size="small">
            <NDescriptionsItem label="保管期限">{{ selectedArchive.retention_period }} 年</NDescriptionsItem>
            <NDescriptionsItem label="到期日期">{{ formatDate(selectedArchive.retention_until) }}</NDescriptionsItem>
            <NDescriptionsItem label="归档状态">
              <NTag size="small" :type="ARCHIVE_STATUS_LABELS[selectedArchive.archive_status ?? 'active']?.type ?? 'default'" round>
                {{ ARCHIVE_STATUS_LABELS[selectedArchive.archive_status ?? 'active']?.label ?? selectedArchive.archive_status ?? '-' }}
              </NTag>
            </NDescriptionsItem>
            <NDescriptionsItem label="归档时间">{{ formatDateTime(selectedArchive.archived_at) }}</NDescriptionsItem>
            <NDescriptionsItem v-if="selectedArchive.destroyed_at" label="销毁时间">
              {{ formatDateTime(selectedArchive.destroyed_at) }}
            </NDescriptionsItem>
            <NDescriptionsItem v-if="selectedArchive.destroy_reason" label="销毁原因">
              {{ selectedArchive.destroy_reason }}
            </NDescriptionsItem>
          </NDescriptions>
        </NCard>

        <NCard v-if="selectedArchive.files?.length" size="small" :bordered="false" class="detail-section">
          <template #header>
            <span class="section-title">归档文件清单</span>
          </template>
          <div v-if="fileHasSelection" class="batch-toolbar-inner">
            <span class="batch-info">已选 {{ fileSelectedCount }} 项</span>
          </div>
          <NDataTable
            :columns="fileColumns"
            :data="selectedArchive.files"
            :scroll-x="fileScrollX"
            size="small"
            :row-key="getFileRowKey"
            :row-props="getFileHoverRowProps"
            :checked-row-keys="fileCheckedRowKeys"
            @update:checked-row-keys="handleFileCheck"
            :pagination="false"
          />
        </NCard>

        <NCard v-if="selectedArchive.archive_metadata" size="small" :bordered="false" class="detail-section">
          <template #header>
            <span class="section-title">归档元数据</span>
          </template>
          <details>
            <summary>查看元数据JSON</summary>
            <pre class="mono metadata">{{ selectedArchive.archive_metadata }}</pre>
          </details>
        </NCard>
      </div>
    </NModal>

    <NModal v-model:show="showDestroy"
      preset="card"
      title="销毁归档" style="width: 500px; max-width: 95vw"
      :bordered="false"
    >
      <NForm ref="destroyFormRef" label-placement="top">
        <NFormItem label="销毁原因" required>
          <NInput v-model:value="destroyReason"
            type="textarea" placeholder="请填写销毁原因（依据档案管理规范，销毁需记录原因）" :rows="3"
          />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showDestroy = false">取消</NButton>
          <NButton type="error" :loading="acting" @click="handleDestroy">确认销毁</NButton>
        </NSpace>
      </template>
    </NModal>

    <HoverInfoCard
      :visible="archiveHoverCardVisible && !!hoveredArchive"
      :style="archiveHoverCardStyle"
      class="contract-archive-hover-info"
      @mouseenter="handleArchiveCardEnter"
      @mouseleave="handleArchiveCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code mono">{{ hoveredArchive?.archive_no }}</span>
        <NTag size="small" :bordered="false" :type="ARCHIVE_STATUS_LABELS[hoveredArchive?.archive_status ?? 'active']?.type ?? 'default'" round>
          {{ ARCHIVE_STATUS_LABELS[hoveredArchive?.archive_status ?? 'active']?.label ?? hoveredArchive?.archive_status ?? '-' }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredArchive">
        <div>
          <dt>归档格式</dt>
          <dd>{{ ARCHIVE_FORMAT_LABELS[hoveredArchive.archive_format as ArchiveFormat] ?? hoveredArchive.archive_format }}</dd>
        </div>
        <div>
          <dt>保管期限</dt>
          <dd>{{ hoveredArchive.retention_period }} 年</dd>
        </div>
        <div>
          <dt>到期日期</dt>
          <dd>{{ formatDate(hoveredArchive.retention_until) }}</dd>
        </div>
        <div>
          <dt>归档时间</dt>
          <dd>{{ formatDateTime(hoveredArchive.archived_at) }}</dd>
        </div>
        <div>
          <dt>全宗号</dt>
          <dd>{{ hoveredArchive.fond_code ?? '-' }}</dd>
        </div>
        <div>
          <dt>年度</dt>
          <dd>{{ hoveredArchive.year ?? '-' }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="fileHoverCardVisible && !!hoveredArchiveFile"
      :style="fileHoverCardStyle"
      class="contract-archive-file-hover-info"
      @mouseenter="handleFileCardEnter"
      @mouseleave="handleFileCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredArchiveFile?.file_name }}</span>
        <NTag size="small" :bordered="false" type="info" round>
          {{ ARCHIVE_FILE_TYPE_LABELS[hoveredArchiveFile?.file_type ?? ''] ?? hoveredArchiveFile?.file_type ?? '-' }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredArchiveFile">
        <div>
          <dt>格式</dt>
          <dd>{{ hoveredArchiveFile.file_format ?? '-' }}</dd>
        </div>
        <div>
          <dt>大小</dt>
          <dd>{{ formatFileSize(hoveredArchiveFile.file_size) }}</dd>
        </div>
        <div class="hover-info-card__full">
          <dt>哈希</dt>
          <dd class="mono">{{ formatHash(hoveredArchiveFile.file_hash) }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.contract-archive-page {
  padding: 0;
}

.mb-md {
  margin-bottom: var(--space-md);
  border-radius: var(--radius-md);
}

.subtitle {
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
  margin: 4px 0 0 0;
}

.stats-grid {
  margin-bottom: var(--space-md);
}

.kpi-card {
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  border-radius: var(--radius-md);
}

.kpi-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.kpi-card--total :deep(.n-statistic-value) {
  color: var(--color-primary);
}

.kpi-card--active :deep(.n-statistic-value) {
  color: var(--color-success);
}

.kpi-card--destroyed :deep(.n-statistic-value) {
  color: var(--text-secondary);
}

.kpi-card--pending :deep(.n-statistic-value) {
  color: var(--color-warning);
}

.stat-unit {
  font-size: var(--font-size-xs);
  color: var(--text-secondary);
  margin-left: 4px;
  font-weight: 400;
}

.mono {
  font-family: 'Cascadia Code', 'Consolas', 'Monaco', monospace;
  font-size: var(--font-size-xs);
  word-break: break-all;
}

.card-header {
  display: flex;
  align-items: center;
}

.card-title {
  font-weight: 600;
  font-size: var(--font-size-base);
}

.archive-list-card {
  border-radius: var(--radius-md);
}

.empty-state {
  padding: var(--space-xl) 0;
}

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm) 0;
  margin-bottom: var(--space-sm);
}

.batch-toolbar-inner {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm) 0;
  margin-bottom: var(--space-sm);
}

.batch-info {
  color: var(--text-secondary);
  font-size: var(--font-size-base);
}

.detail-content {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.detail-section {
  border-radius: var(--radius-sm);
}

.section-title {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
}

.section-subtitle {
  font-weight: 400;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.prop-item {
  padding: var(--space-md) var(--space-sm);
  border-radius: var(--radius-sm);
  text-align: center;
  border: 1px solid var(--border-color);
  background: var(--color-card-bg);
  transition: all 0.2s ease;
}

.prop-item.ok {
  background: var(--color-success-light);
  border-color: var(--color-success);
}

.prop-item.fail {
  background: var(--color-error-light);
  border-color: var(--color-error);
}

.prop-label {
  font-size: var(--font-size-sm);
  margin-bottom: var(--space-xs);
  color: var(--text-secondary);
  font-weight: 500;
}

.verify-detail {
  margin-top: var(--space-sm);
}

.verify-detail pre {
  background: var(--color-bg-hover);
  padding: var(--space-sm);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-xs);
  max-height: 200px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
}

.hint {
  color: var(--text-secondary);
  font-size: var(--font-size-xs);
  margin: var(--space-sm) 0 0 0;
}

.metadata {
  background: var(--color-bg-hover);
  padding: var(--space-sm);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-xs);
  max-height: 300px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
