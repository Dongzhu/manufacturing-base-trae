<template>
  <div class="mes-sn-list">
    <n-card :bordered="false">
      <n-space vertical size="large">
        <n-space align="center" justify="space-between">
          <n-space>
            <n-input v-model:value="searchParams.sn_no" placeholder="SN序列号" clearable style="width: 180px" @keyup.enter="handleSearch" />
            <n-select v-model:value="searchParams.status" :options="statusOptions" placeholder="状态" clearable style="width: 120px" @update:value="handleSearch" />
            <n-input v-model:value="searchParams.product_code" placeholder="产品编码" clearable style="width: 140px" @keyup.enter="handleSearch" />
            <n-input v-model:value="searchParams.production_order_no" placeholder="工单号" clearable style="width: 140px" @keyup.enter="handleSearch" />
            <n-button type="primary" @click="handleSearch">
              <template #icon><span>🔍</span></template>
              查询
            </n-button>
            <n-button @click="resetSearch">重置</n-button>
          </n-space>
          <n-button type="primary" @click="showGenerateModal = true">
            <template #icon><span>➕</span></template>
            生成SN
          </n-button>
        </n-space>

        <n-data-table
          :columns="columns"
          :data="snList"
          :loading="loading"
          :pagination="pagination"
          :bordered="false"
          size="small"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </n-space>
    </n-card>

    <n-modal v-model:show="showGenerateModal" preset="card" title="批量生成SN" style="width: 520px">
      <n-form :model="generateForm" label-placement="left" label-width="100px" size="small">
        <n-form-item label="产品编码" required>
          <n-input v-model:value="generateForm.product_code" placeholder="请输入产品编码" />
        </n-form-item>
        <n-form-item label="产品名称">
          <n-input v-model:value="generateForm.product_name" placeholder="请输入产品名称" />
        </n-form-item>
        <n-form-item label="工单号">
          <n-input v-model:value="generateForm.production_order_no" placeholder="请输入生产工单号" />
        </n-form-item>
        <n-form-item label="批次号">
          <n-input v-model:value="generateForm.batch_no" placeholder="请输入批次号" />
        </n-form-item>
        <n-form-item label="项目编码">
          <n-input v-model:value="generateForm.project_code" placeholder="请输入项目编码" />
        </n-form-item>
        <n-form-item label="产线" :show-feedback="false">
          <n-select v-model:value="generateForm.line_code" :options="lineOptions" placeholder="选择产线" clearable />
        </n-form-item>
        <n-form-item label="生成数量" required>
          <n-input-number v-model:value="generateForm.quantity" :min="1" :max="10000" placeholder="数量" style="width: 100%" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showGenerateModal = false">取消</n-button>
          <n-button type="primary" :loading="generating" @click="handleGenerateSN">生成</n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal v-model:show="showTraceModal" preset="card" title="SN追溯" style="width: 800px; max-height: 80vh">
      <n-spin :show="traceLoading">
        <div v-if="traceData" class="trace-content">
          <n-descriptions bordered :column="2" label-placement="left" size="small">
            <n-descriptions-item label="SN">{{ traceData.sn.sn_no }}</n-descriptions-item>
            <n-descriptions-item label="产品">{{ traceData.sn.product_name || traceData.sn.product_code }}</n-descriptions-item>
            <n-descriptions-item label="状态">
              <n-tag :type="SN_STATUS_LABELS[traceData.sn.current_status]?.type ?? 'default'" size="small">
                {{ SN_STATUS_LABELS[traceData.sn.current_status]?.label ?? traceData.sn.current_status }}
              </n-tag>
            </n-descriptions-item>
            <n-descriptions-item label="当前工位">{{ traceData.sn.current_workstation || '-' }}</n-descriptions-item>
            <n-descriptions-item label="工单号">{{ traceData.sn.production_order_no || '-' }}</n-descriptions-item>
            <n-descriptions-item label="批次号">{{ traceData.sn.batch_no || '-' }}</n-descriptions-item>
            <n-descriptions-item label="返修次数">{{ traceData.sn.rework_count }}</n-descriptions-item>
            <n-descriptions-item label="直通率">
              <n-tag :type="traceData.sn.first_pass_yield ? 'success' : 'error'" size="small">
                {{ traceData.sn.first_pass_yield ? '是' : '否' }}
              </n-tag>
            </n-descriptions-item>
          </n-descriptions>

          <n-divider>过站记录</n-divider>

          <n-timeline>
            <n-timeline-item
              v-for="record in traceData.pass_records"
              :key="record.id"
              :type="record.pass_status === 'pass' ? 'success' : record.pass_status === 'fail' ? 'error' : 'warning'"
              :title="`${record.operation_name} - ${PASS_STATUS_LABELS[record.pass_status]?.label ?? record.pass_status}`"
              :time="record.created_at"
            >
              <div class="pass-record-detail">
                <p><strong>工位:</strong> {{ record.workstation }}</p>
                <p v-if="record.operator_name"><strong>操作员:</strong> {{ record.operator_name }}</p>
                <p v-if="record.equipment_name"><strong>设备:</strong> {{ record.equipment_name }}</p>
                <p v-if="record.defect_codes?.length"><strong>不良码:</strong> {{ record.defect_codes.join(', ') }}</p>
                <p v-if="record.defect_description"><strong>不良描述:</strong> {{ record.defect_description }}</p>
                <p v-if="record.duration_seconds"><strong>耗时:</strong> {{ record.duration_seconds }}秒</p>
              </div>
            </n-timeline-item>
          </n-timeline>

          <n-divider>测试日志</n-divider>

          <n-data-table
            :columns="traceTestColumns"
            :data="traceData.test_logs"
            :pagination="false"
            size="small"
          />
        </div>
      </n-spin>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import {
  NCard, NSpace, NInput, NSelect, NButton, NDataTable, NModal, NForm, NFormItem, NInputNumber,
  NDescriptions, NDescriptionsItem, NDivider, NTimeline, NTimelineItem, NTag, NSpin, useMessage, type DataTableColumns,
} from 'naive-ui'
import { mesApi, SN_STATUS_LABELS, PASS_STATUS_LABELS, TEST_TYPE_LABELS, TEST_RESULT_LABELS,
  type SerialNumber, type ProductionLine } from '@/api/wmsmes'

const message = useMessage()
const loading = ref(false)
const snList = ref<SerialNumber[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const generating = ref(false)
const showGenerateModal = ref(false)
const showTraceModal = ref(false)
const traceLoading = ref(false)
const traceData = ref<{ sn: SerialNumber; pass_records: any[]; test_logs: any[] } | null>(null)
const productionLines = ref<ProductionLine[]>([])

const searchParams = ref({
  sn_no: '',
  status: undefined as string | undefined,
  product_code: '',
  production_order_no: '',
})

const generateForm = ref({
  product_code: '',
  product_name: '',
  production_order_no: '',
  batch_no: '',
  project_code: '',
  line_code: undefined as string | undefined,
  quantity: 10,
})

const statusOptions = Object.entries(SN_STATUS_LABELS).map(([value, { label }]) => ({ label, value }))

const lineOptions = computed(() =>
  productionLines.value.map(l => ({ label: `${l.line_name} (${l.line_code})`, value: l.line_code }))
)

const pagination = computed(() => ({
  page: page.value,
  pageSize: pageSize.value,
  itemCount: total.value,
  showSizePicker: true,
  pageSizes: [10, 20, 50, 100],
}))

const columns: DataTableColumns<SerialNumber> = [
  { title: 'SN序列号', key: 'sn_no', fixed: 'left', width: 200 },
  {
    title: '状态', key: 'current_status', width: 100,
    render: (row) => h(NTag, { type: SN_STATUS_LABELS[row.current_status]?.type ?? 'default', size: 'small' },
      { default: () => SN_STATUS_LABELS[row.current_status]?.label ?? row.current_status }),
  },
  { title: '产品', key: 'product_name', width: 160, render: (row) => row.product_name || row.product_code },
  { title: '产品编码', key: 'product_code', width: 120 },
  { title: '工单号', key: 'production_order_no', width: 140 },
  { title: '批次号', key: 'batch_no', width: 120 },
  { title: '产线', key: 'line_code', width: 100 },
  { title: '当前工序', key: 'current_operation_code', width: 120 },
  { title: '当前工位', key: 'current_workstation', width: 120 },
  { title: '返修次数', key: 'rework_count', width: 80 },
  {
    title: '直通率', key: 'first_pass_yield', width: 80,
    render: (row) => h(NTag, { type: row.first_pass_yield ? 'success' : 'error', size: 'tiny' },
      { default: () => row.first_pass_yield ? '是' : '否' }),
  },
  { title: '创建时间', key: 'created_at', width: 170 },
  {
    title: '操作', key: 'actions', fixed: 'right', width: 80,
    render: (row) => h(NButton, { size: 'tiny', type: 'primary', onClick: () => viewTrace(row.sn_no) }, { default: () => '追溯' }),
  },
]

const traceTestColumns = [
  { title: '测试单号', key: 'test_no', width: 160 },
  { title: '测试类型', key: 'test_type', width: 120, render: (row: any) => TEST_TYPE_LABELS[row.test_type] || row.test_type },
  { title: '工位', key: 'workstation', width: 100 },
  {
    title: '结果', key: 'test_result', width: 80,
    render: (row: any) => h(NTag, { type: TEST_RESULT_LABELS[row.test_result]?.type ?? 'default', size: 'tiny' },
      { default: () => TEST_RESULT_LABELS[row.test_result]?.label ?? row.test_result }),
  },
  { title: '通过/总数', key: 'total_items', width: 90, render: (row: any) => `${row.pass_items}/${row.total_items}` },
  { title: '测试时间', key: 'created_at', width: 170 },
]

async function loadList() {
  loading.value = true
  try {
    const res = await mesApi.listSNs({
      page: page.value,
      page_size: pageSize.value,
      sn_no: searchParams.value.sn_no || undefined,
      status: searchParams.value.status,
      product_code: searchParams.value.product_code || undefined,
      production_order_no: searchParams.value.production_order_no || undefined,
    })
    snList.value = res.items
    total.value = res.total
  } catch (e) {
    message.error('加载SN列表失败')
    console.error(e)
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  page.value = 1
  loadList()
}

function resetSearch() {
  searchParams.value = { sn_no: '', status: undefined, product_code: '', production_order_no: '' }
  page.value = 1
  loadList()
}

function handlePageChange(p: number) {
  page.value = p
  loadList()
}

function handlePageSizeChange(ps: number) {
  pageSize.value = ps
  page.value = 1
  loadList()
}

async function handleGenerateSN() {
  if (!generateForm.value.product_code || !generateForm.value.quantity) {
    message.warning('请填写产品编码和生成数量')
    return
  }
  generating.value = true
  try {
    const res = await mesApi.generateSNs(generateForm.value)
    message.success(`成功生成${res.quantity}个SN：${res.first_sn} ~ ${res.last_sn}`)
    showGenerateModal.value = false
    generateForm.value = { product_code: '', product_name: '', production_order_no: '', batch_no: '', project_code: '', line_code: undefined, quantity: 10 }
    loadList()
  } catch (e: any) {
    message.error(e?.message || '生成SN失败')
  } finally {
    generating.value = false
  }
}

async function viewTrace(sn: string) {
  showTraceModal.value = true
  traceLoading.value = true
  traceData.value = null
  try {
    traceData.value = await mesApi.getSNTrace(sn) as any
  } catch (e) {
    message.error('获取追溯信息失败')
    console.error(e)
  } finally {
    traceLoading.value = false
  }
}

onMounted(async () => {
  loadList()
  try { productionLines.value = await mesApi.getProductionLines() } catch (e) { console.error(e) }
})
</script>

<style scoped>
.mes-sn-list {
  padding: 16px;
}

.trace-content {
  max-height: 60vh;
  overflow-y: auto;
}

.pass-record-detail p {
  margin: 4px 0;
  font-size: 13px;
  color: var(--n-text-color-2);
}
</style>
