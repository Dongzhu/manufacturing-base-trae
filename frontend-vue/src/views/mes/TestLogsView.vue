<template>
  <div class="mes-testlogs">
    <n-card :bordered="false">
      <n-space vertical size="large">
        <n-space align="center" wrap>
          <n-select v-model:value="searchParams.test_type" :options="testTypeOptions" placeholder="测试类型" clearable style="width: 150px" @update:value="handleSearch" />
          <n-select v-model:value="searchParams.test_result" :options="testResultOptions" placeholder="测试结果" clearable style="width: 120px" @update:value="handleSearch" />
          <n-input v-model:value="searchParams.sn_no" placeholder="SN序列号" clearable style="width: 160px" @keyup.enter="handleSearch" />
          <n-input v-model:value="searchParams.workstation" placeholder="工位" clearable style="width: 120px" @keyup.enter="handleSearch" />
          <n-button type="primary" @click="handleSearch">查询</n-button>
          <n-button @click="resetSearch">重置</n-button>
        </n-space>

        <n-data-table
          :columns="columns"
          :data="logs"
          :loading="loading"
          :pagination="pagination"
          size="small"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </n-space>
    </n-card>

    <n-modal v-model:show="showDetail" preset="card" title="测试日志详情" style="width: 720px">
      <n-descriptions v-if="currentLog" bordered :column="2" label-placement="left" size="small">
        <n-descriptions-item label="测试单号" :span="2">{{ currentLog.test_no }}</n-descriptions-item>
        <n-descriptions-item label="测试类型">{{ TEST_TYPE_LABELS[currentLog.test_type] || currentLog.test_type }}</n-descriptions-item>
        <n-descriptions-item label="测试结果">
          <n-tag :type="TEST_RESULT_LABELS[currentLog.test_result]?.type ?? 'default'" size="small">
            {{ TEST_RESULT_LABELS[currentLog.test_result]?.label ?? currentLog.test_result }}
          </n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="SN">{{ currentLog.sn_no || '-' }}</n-descriptions-item>
        <n-descriptions-item label="工位">{{ currentLog.workstation }}</n-descriptions-item>
        <n-descriptions-item label="设备">{{ currentLog.equipment_name || '-' }}</n-descriptions-item>
        <n-descriptions-item label="操作员">{{ currentLog.operator_name || '-' }}</n-descriptions-item>
        <n-descriptions-item label="测试程序">{{ currentLog.test_program || '-' }}</n-descriptions-item>
        <n-descriptions-item label="程序版本">{{ currentLog.test_program_version || '-' }}</n-descriptions-item>
        <n-descriptions-item label="通过/失败/总数">{{ `${currentLog.pass_items}/${currentLog.fail_items}/${currentLog.total_items}` }}</n-descriptions-item>
        <n-descriptions-item label="耗时">{{ currentLog.duration_seconds ? `${currentLog.duration_seconds}秒` : '-' }}</n-descriptions-item>
        <n-descriptions-item label="测试时间" :span="2">{{ currentLog.created_at }}</n-descriptions-item>
        <n-descriptions-item v-if="currentLog.defect_codes?.length" label="不良码" :span="2">
          <n-space>
            <n-tag v-for="c in currentLog.defect_codes" :key="c" type="error" size="tiny">{{ c }}</n-tag>
          </n-space>
        </n-descriptions-item>
      </n-descriptions>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showDetail = false">关闭</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import {
  NCard, NSpace, NInput, NSelect, NButton, NDataTable, NModal, NDescriptions, NDescriptionsItem, NTag,
  useMessage, type DataTableColumns,
} from 'naive-ui'
import { mesApi, TEST_TYPE_LABELS, TEST_RESULT_LABELS, type TestLog } from '@/api/wmsmes'

const message = useMessage()
const loading = ref(false)
const logs = ref<TestLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const showDetail = ref(false)
const currentLog = ref<TestLog | null>(null)

const searchParams = ref({
  test_type: undefined as string | undefined,
  test_result: undefined as string | undefined,
  sn_no: '',
  workstation: '',
})

const testTypeOptions = Object.entries(TEST_TYPE_LABELS).map(([value, label]) => ({ label, value }))
const testResultOptions = Object.entries(TEST_RESULT_LABELS).map(([value, { label }]) => ({ label, value }))

const pagination = computed(() => ({
  page: page.value,
  pageSize: pageSize.value,
  itemCount: total.value,
  showSizePicker: true,
  pageSizes: [10, 20, 50, 100],
}))

const columns: DataTableColumns<TestLog> = [
  { title: '测试单号', key: 'test_no', width: 170, fixed: 'left' },
  { title: '测试类型', key: 'test_type', width: 120, render: (row) => TEST_TYPE_LABELS[row.test_type] || row.test_type },
  { title: 'SN', key: 'sn_no', width: 160, ellipsis: true },
  { title: '工位', key: 'workstation', width: 90 },
  { title: '设备', key: 'equipment_name', width: 110, ellipsis: true },
  {
    title: '结果', key: 'test_result', width: 80,
    render: (row) => h(NTag, { type: TEST_RESULT_LABELS[row.test_result]?.type ?? 'default', size: 'small' },
      { default: () => TEST_RESULT_LABELS[row.test_result]?.label ?? row.test_result }),
  },
  { title: '通过/总数', key: 'total_items', width: 90, render: (row) => `${row.pass_items}/${row.total_items}` },
  { title: '失败', key: 'fail_items', width: 70, render: (row) => h('span', { style: 'color: #d03050' }, row.fail_items) },
  { title: '耗时(秒)', key: 'duration_seconds', width: 80 },
  { title: '测试时间', key: 'created_at', width: 170 },
  {
    title: '操作', key: 'actions', width: 70, fixed: 'right',
    render: (row) => h(NButton, { size: 'tiny', onClick: () => { currentLog.value = row; showDetail.value = true } }, { default: () => '详情' }),
  },
]

async function loadList() {
  loading.value = true
  try {
    const res = await mesApi.listTestLogs({
      page: page.value,
      page_size: pageSize.value,
      test_type: searchParams.value.test_type,
      test_result: searchParams.value.test_result,
      sn_no: searchParams.value.sn_no || undefined,
      workstation: searchParams.value.workstation || undefined,
    })
    logs.value = res.items
    total.value = res.total
  } catch (e) {
    message.error('加载测试日志失败')
    console.error(e)
  } finally {
    loading.value = false
  }
}

function handleSearch() { page.value = 1; loadList() }
function resetSearch() {
  searchParams.value = { test_type: undefined, test_result: undefined, sn_no: '', workstation: '' }
  page.value = 1; loadList()
}
function handlePageChange(p: number) { page.value = p; loadList() }
function handlePageSizeChange(ps: number) { pageSize.value = ps; page.value = 1; loadList() }

onMounted(() => loadList())
</script>

<style scoped>
.mes-testlogs { padding: 16px; }
</style>
