<template>
  <div class="project-bom">
    <n-space vertical :size="12">
      <BomGuardIntegration
        :bom-id="currentBomId"
        bom-scope="project"
      />
      <!-- 批量操作工具栏 -->
      <n-space v-if="checkedRowKeys.length > 0" align="center">
        <n-tag type="info">已选 {{ checkedRowKeys.length }} 项</n-tag>
        <n-button size="small" type="primary" @click="handleBatchActivate">
          <template #icon><n-icon><checkmark-circle-outline /></n-icon></template>
          批量启用
        </n-button>
        <n-button size="small" @click="handleBatchDeactivate">
          <template #icon><n-icon><pause-circle-outline /></n-icon></template>
          批量停用
        </n-button>
        <n-button size="small" type="info" @click="handleBatchClone">
          <template #icon><n-icon><copy-outline /></n-icon></template>
          批量克隆
        </n-button>
        <n-popconfirm @positive-click="handleBatchDelete">
          <template #trigger>
            <n-button size="small" type="error">
              <template #icon><n-icon><trash-outline /></n-icon></template>
              批量删除
            </n-button>
          </template>
          确定要删除选中的 {{ checkedRowKeys.length }} 个 BOM 吗？此操作不可恢复。
        </n-popconfirm>
        <n-button size="small" @click="checkedRowKeys = []">清空选择</n-button>
      </n-space>

      <div class="table-scroll table-scroll--auto">
        <n-data-table
          :columns="columns"
          :data="bomList"
          :loading="loading"
          :pagination="pagination"
          :bordered="false"
          :row-key="(row: any) => row.id"
          :row-props="getRowProps"
          :scroll-x="bomScrollX"
          v-model:checked-row-keys="checkedRowKeys"
          :max-height="600"
        />
      </div>
    </n-space>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="project-bom-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.bom_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="getStatusType(hoveredRow.status)"
        >
          {{ getStatusLabel(hoveredRow.status) }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>版本</dt>
          <dd>{{ hoveredRow.version || '-' }}</dd>
        </div>
        <div>
          <dt>物料数量</dt>
          <dd>{{ hoveredRow.item_count ?? 0 }}</dd>
        </div>
        <div v-if="hoveredRow.project_name" class="hover-info-card__full">
          <dt>项目</dt>
          <dd>{{ hoveredRow.project_name }}</dd>
        </div>
        <div v-if="hoveredRow.created_at">
          <dt>创建时间</dt>
          <dd>{{ hoveredRow.created_at }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, h, onMounted, computed } from 'vue'
import { NDataTable, NButton, NSpace, NTag, NPopconfirm, NIcon, useMessage, type DataTableColumns } from 'naive-ui'
import { CheckmarkCircleOutline, PauseCircleOutline, CopyOutline, TrashOutline } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import BomGuardIntegration from './components/BomGuardIntegration.vue'

function getStatusType(status?: string): 'default' | 'success' | 'warning' | 'info' {
  if (!status) return 'default'
  const map: Record<string, 'default' | 'success' | 'warning' | 'info'> = {
    draft: 'default',
    active: 'success',
    inactive: 'warning',
    archived: 'info',
  }
  return map[status.toLowerCase()] || 'default'
}

function getStatusLabel(status?: string): string {
  if (!status) return '未知'
  const map: Record<string, string> = {
    draft: '草稿',
    active: '启用',
    inactive: '停用',
    archived: '归档',
  }
  return map[status.toLowerCase()] || status
}

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<any>({ cardClass: 'project-bom-hover-info' })

const currentBomId = computed(() => {
  if (checkedRowKeys.value.length > 0) return String(checkedRowKeys.value[0])
  return ''
})

const emit = defineEmits<{ edit: [bomId: string, scope: string]; view: [bomId: string, scope: string] }>()
const message = useMessage()
const loading = ref(false)
const bomList = ref<any[]>([])
const checkedRowKeys = ref<any[]>([])

const pagination = reactive({
  page: 1,
  pageSize: 20,
  showSizePicker: true,
  pageSizes: [10, 20, 50, 100],
  itemCount: 0,
  onChange: (p: number) => { pagination.page = p; loadData() },
  onUpdatePageSize: (s: number) => { pagination.pageSize = s; pagination.page = 1; loadData() },
})

const columns: DataTableColumns<any> = [
  { type: 'selection', width: 50, fixed: 'left' as const },
  { title: 'BOM编号', key: 'bom_no', width: 150, fixed: 'left' as const },
  { title: '版本', key: 'version', width: 100 },
  { title: '项目', key: 'project_name', minWidth: 200, ellipsis: { tooltip: true } },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render(row: any) {
      const statusMap: Record<string, { label: string; type: string }> = {
        draft: { label: '草稿', type: 'default' },
        active: { label: '启用', type: 'success' },
        inactive: { label: '停用', type: 'warning' },
        archived: { label: '归档', type: 'info' },
      }
      const s = statusMap[row.status] || statusMap.draft
      return h(NTag, { type: s.type as any, size: 'small' }, { default: () => s.label })
    },
  },
  { title: '物料数量', key: 'item_count', width: 100 },
  { title: '创建时间', key: 'created_at', width: 180, ellipsis: { tooltip: true } },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    fixed: 'right' as const,
    render(row: any) {
      return h(NSpace, null, {
        default: () => [
          h(NButton, { size: 'small', onClick: () => handleEdit(row) }, { default: () => '编辑' }),
          h(NButton, { size: 'small', type: 'info', onClick: () => handleView(row) }, { default: () => '查看' }),
          h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
            trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => '删除' }),
            default: () => '确定要删除吗？',
          }),
        ],
      })
    },
  },
]

const bomScrollX = useScrollX(columns, { fixedRightPadding: 48, minWidth: 1200 })

const loadData = async () => {
  loading.value = true
  try {
    const response: any = await bomScopeAPI.listProjectBOMs('all', { page: pagination.page, page_size: pagination.pageSize })
    const data = response
    if (data?.items) {
      bomList.value = data.items
      pagination.itemCount = data.total || 0
    } else if (Array.isArray(data)) {
      bomList.value = data
      pagination.itemCount = data.length
    } else {
      bomList.value = []
      pagination.itemCount = 0
    }
    checkedRowKeys.value = []
  } catch (error) {
    console.error('加载项目级BOM失败:', error)
    message.error('加载数据失败')
  } finally {
    loading.value = false
  }
}

const handleEdit = (row: any) => { emit('edit', row.id, 'project') }
const handleView = (row: any) => { emit('view', row.id, 'project') }

const handleDelete = async (row: any) => {
  try {
    await bomScopeAPI.deleteProjectBOM(row.project_id || 'all', row.id)
    message.success('删除成功')
    loadData()
  } catch (error) {
    console.error('删除BOM失败:', error)
    message.error('删除失败')
  }
}

const withSelected = async (action: (ids: string[]) => Promise<any>, successMsg: string) => {
  if (checkedRowKeys.value.length === 0) {
    message.warning('请先选择要操作的 BOM')
    return
  }
  try {
    const ids = checkedRowKeys.value.map((k) => String(k))
    await action(ids)
    message.success(`${successMsg}：共 ${ids.length} 项`)
    loadData()
  } catch (err: any) {
    console.error(successMsg, '失败:', err)
    message.error(err?.message || `${successMsg}失败`)
  }
}

const handleBatchActivate = () => withSelected(
  (ids) => bomScopeAPI.batchUpdateStatus({ ids, scope: 'project', status: 'active' }),
  '已启用'
)
const handleBatchDeactivate = () => withSelected(
  (ids) => bomScopeAPI.batchUpdateStatus({ ids, scope: 'project', status: 'inactive' }),
  '已停用'
)
const handleBatchDelete = () => withSelected(
  (ids) => bomScopeAPI.batchDelete({ ids, scope: 'project' }),
  '已删除'
)
const handleBatchClone = () => withSelected(
  (ids) => bomScopeAPI.batchClone({ ids, scope: 'project' }),
  '已克隆'
)

const refresh = () => {
  pagination.page = 1
  loadData()
}

defineExpose({ refresh })

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.project-bom {
  padding: 10px 0;
}
</style>
