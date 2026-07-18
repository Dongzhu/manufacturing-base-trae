<template>
  <div class="mes-scan">
    <n-grid :cols="24" :x-gap="16" :y-gap="16">
      <n-gi :span="24" :lg="14">
        <n-card :bordered="false" title="扫码过站">
          <n-form :model="scanForm" label-placement="left" label-width="90px" size="medium">
            <n-form-item label="SN序列号" required>
              <n-input
                v-model:value="scanForm.sn_no"
                placeholder="请扫描或输入SN"
                size="large"
                ref="snInputRef"
                @keyup.enter="handleScan"
              >
                <template #prefix>
                  <span style="font-size: 20px">📷</span>
                </template>
              </n-input>
            </n-form-item>
            <n-form-item label="工位" required>
              <n-select v-model:value="scanForm.workstation" :options="workstationOptions" placeholder="选择工位" @update:value="onStationChange" />
            </n-form-item>
            <n-form-item label="工序" v-if="currentOperation">
              <n-tag type="info" size="medium">{{ currentOperation.operation_name }} ({{ currentOperation.operation_code }})</n-tag>
            </n-form-item>
            <n-form-item label="操作员">
              <n-input v-model:value="scanForm.operator_name" placeholder="操作员姓名" />
            </n-form-item>
            <n-form-item label="过站结果" required>
              <n-radio-group v-model:value="scanForm.pass_status">
                <n-radio-button value="pass">通过</n-radio-button>
                <n-radio-button value="fail">不良</n-radio-button>
                <n-radio-button value="rework">返修</n-radio-button>
              </n-radio-group>
            </n-form-item>
            <n-form-item v-if="scanForm.pass_status !== 'pass'" label="不良代码">
              <n-select
                v-model:value="scanForm.defect_codes"
                :options="defectOptions"
                placeholder="选择不良代码（可多选）"
                multiple
                filterable
              />
            </n-form-item>
            <n-form-item v-if="scanForm.pass_status !== 'pass'" label="不良描述">
              <n-input v-model:value="scanForm.defect_description" type="textarea" placeholder="请描述不良现象" :rows="2" />
            </n-form-item>
            <n-form-item>
              <n-space>
                <n-button type="primary" size="large" :loading="submitting" @click="handleScan">
                  提交过站
                </n-button>
                <n-button size="large" @click="resetForm">重置</n-button>
              </n-space>
            </n-form-item>
          </n-form>
        </n-card>

        <n-card :bordered="false" title="最近过站记录" style="margin-top: 16px">
          <n-data-table
            :columns="recentColumns"
            :data="recentRecords"
            :loading="recentLoading"
            :pagination="false"
            size="small"
            :max-height="300"
          />
        </n-card>
      </n-gi>

      <n-gi :span="24" :lg="10">
        <n-card :bordered="false" title="当前SN信息" v-if="currentSN">
          <n-descriptions bordered :column="1" label-placement="left" size="small">
            <n-descriptions-item label="SN">{{ currentSN.sn_no }}</n-descriptions-item>
            <n-descriptions-item label="产品">{{ currentSN.product_name || currentSN.product_code }}</n-descriptions-item>
            <n-descriptions-item label="状态">
              <n-tag :type="SN_STATUS_LABELS[currentSN.current_status]?.type ?? 'default'">
                {{ SN_STATUS_LABELS[currentSN.current_status]?.label ?? currentSN.current_status }}
              </n-tag>
            </n-descriptions-item>
            <n-descriptions-item label="当前工序">{{ currentSN.current_operation_code || '-' }}</n-descriptions-item>
            <n-descriptions-item label="当前工位">{{ currentSN.current_workstation || '-' }}</n-descriptions-item>
            <n-descriptions-item label="工单号">{{ currentSN.production_order_no || '-' }}</n-descriptions-item>
            <n-descriptions-item label="批次号">{{ currentSN.batch_no || '-' }}</n-descriptions-item>
            <n-descriptions-item label="返修次数">{{ currentSN.rework_count }}</n-descriptions-item>
          </n-descriptions>
        </n-card>

        <n-card :bordered="false" title="过站流程" style="margin-top: 16px">
          <n-steps :current="currentStepIdx" size="small" vertical>
            <n-step
              v-for="op in operations"
              :key="op.id"
              :status="getStepStatus(op)"
              :title="op.operation_name"
              :description="op.operation_code"
            >
              <template #icon>
                <span v-if="op.is_key_point">⭐</span>
              </template>
            </n-step>
          </n-steps>
        </n-card>
      </n-gi>
    </n-grid>

    <n-modal v-model:show="showResultModal" preset="card" :title="scanResult?.success ? '过站成功' : '过站失败'" :class="scanResult?.success ? 'success-modal' : 'error-modal'" style="width: 480px">
      <div v-if="scanResult?.success" class="result-content success">
        <div class="result-icon">✅</div>
        <div class="result-title">过站成功</div>
        <div class="result-info">
          <p><strong>SN:</strong> {{ scanForm.sn_no }}</p>
          <p><strong>工序:</strong> {{ currentOperation?.operation_name }}</p>
          <p v-if="scanResult.data.scan_time"><strong>过站时间:</strong> {{ new Date(scanResult.data.scan_time).toLocaleString('zh-CN') }}</p>
          <p v-if="scanResult.data.next_operation"><strong>下一工序:</strong> {{ scanResult.data.next_operation }}</p>
        </div>
      </div>
      <div v-else class="result-content error">
        <div class="result-icon">❌</div>
        <div class="result-title">过站失败</div>
        <div class="result-error">{{ scanResult?.message || '未知错误' }}</div>
        <div v-if="scanResult?.data?.required_operation" class="result-info">
          <p><strong>应到工序:</strong> {{ scanResult.data.required_operation }}</p>
          <p><strong>当前工序:</strong> {{ scanResult.data.current_operation }}</p>
        </div>
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button type="primary" @click="closeResultAndContinue">继续扫码</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, h, nextTick, onMounted, ref } from 'vue'
import {
  NCard, NGrid, NGi, NForm, NFormItem, NInput, NSelect, NButton, NRadioGroup, NRadioButton,
  NDescriptions, NDescriptionsItem, NDataTable, NSteps, NStep, NModal, NSpace, NTag, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { mesApi, SN_STATUS_LABELS, PASS_STATUS_LABELS,
  type Operation, type Workstation, type DefectCode, type SerialNumber, type SNPassRecord } from '@/api/wmsmes'

const message = useMessage()
const snInputRef = ref<HTMLElement | null>(null)
const submitting = ref(false)
const recentLoading = ref(false)
const showResultModal = ref(false)
const scanResult = ref<{ success: boolean; message: string; data: any } | null>(null)

const operations = ref<Operation[]>([])
const workstations = ref<Workstation[]>([])
const defectCodes = ref<DefectCode[]>([])
const recentRecords = ref<SNPassRecord[]>([])
const currentSN = ref<SerialNumber | null>(null)

const scanForm = ref({
  sn_no: '',
  workstation: '',
  operator_name: '',
  pass_status: 'pass',
  defect_codes: [] as string[],
  defect_description: '',
})

const workstationOptions = computed(() =>
  workstations.value.map(w => ({
    label: `${w.station_name} (${w.station_code})`,
    value: w.station_code,
    meta: w,
  }))
)

const currentStation = computed(() =>
  workstations.value.find(w => w.station_code === scanForm.value.workstation)
)

const currentOperation = computed(() => {
  if (!currentStation.value) return null
  return operations.value.find(o => o.operation_code === currentStation.value!.operation_code)
})

const defectOptions = computed(() =>
  defectCodes.value
    .filter(d => !currentOperation.value || d.operation_code === currentOperation.value?.operation_code || !d.operation_code)
    .map(d => ({ label: `${d.defect_code} - ${d.defect_name}`, value: d.defect_code }))
)

const currentStepIdx = computed(() => {
  if (!currentSN.value?.current_operation_code) return 0
  const idx = operations.value.findIndex(o => o.operation_code === currentSN.value!.current_operation_code)
  return idx >= 0 ? idx : 0
})

const recentColumns: DataTableColumns<SNPassRecord> = [
  { title: 'SN', key: 'sn_no', width: 160, ellipsis: true },
  { title: '工序', key: 'operation_name', width: 100 },
  { title: '工位', key: 'workstation', width: 80 },
  {
    title: '结果', key: 'pass_status', width: 70,
    render: (row) => h(NTag, { type: PASS_STATUS_LABELS[row.pass_status]?.type ?? 'default', size: 'tiny' },
      { default: () => PASS_STATUS_LABELS[row.pass_status]?.label ?? row.pass_status }),
  },
  { title: '时间', key: 'created_at', width: 160 },
]

function getStepStatus(op: Operation): 'finish' | 'process' | 'wait' | 'error' {
  if (!currentSN.value) return 'wait'
  const idx = operations.value.findIndex(o => o.id === op.id)
  if (idx < currentStepIdx.value) return 'finish'
  if (idx === currentStepIdx.value) return currentSN.value.current_status === 'rework' ? 'error' : 'process'
  return 'wait'
}

function onStationChange() {
  currentSN.value = null
  focusSnInput()
}

function resetForm() {
  scanForm.value.sn_no = ''
  scanForm.value.pass_status = 'pass'
  scanForm.value.defect_codes = []
  scanForm.value.defect_description = ''
  currentSN.value = null
  focusSnInput()
}

function focusSnInput() {
  nextTick(() => {
    ;(snInputRef.value as any)?.focus?.()
  })
}

async function handleScan() {
  if (!scanForm.value.sn_no.trim()) {
    message.warning('请输入SN序列号')
    focusSnInput()
    return
  }
  if (!scanForm.value.workstation) {
    message.warning('请选择工位')
    return
  }

  submitting.value = true
  try {
    const data: any = {
      sn_no: scanForm.value.sn_no.trim(),
      workstation: scanForm.value.workstation,
      operator_name: scanForm.value.operator_name,
      pass_status: scanForm.value.pass_status,
    }
    if (scanForm.value.defect_codes.length > 0) {
      data.defect_codes = scanForm.value.defect_codes
    }
    if (scanForm.value.defect_description) {
      data.defect_description = scanForm.value.defect_description
    }

    const res = await mesApi.scanPass(data)
    scanResult.value = { success: true, message: '过站成功', data: res }
    showResultModal.value = true
    loadRecentRecords()
  } catch (e: any) {
    const msg = e?.response?.data?.message || e?.message || '过站请求失败'
    scanResult.value = {
      success: false,
      message: msg,
      data: e?.response?.data?.data || null,
    }
    showResultModal.value = true
  } finally {
    submitting.value = false
  }
}

function closeResultAndContinue() {
  showResultModal.value = false
  resetForm()
}

async function loadRecentRecords() {
  recentLoading.value = true
  try {
    const res = await mesApi.getPassRecords({
      page: 1,
      page_size: 10,
      workstation: scanForm.value.workstation || undefined,
    })
    recentRecords.value = res.items
  } catch (e) {
    console.error(e)
  } finally {
    recentLoading.value = false
  }
}

onMounted(async () => {
  try {
    const [ops, ws, dc] = await Promise.all([
      mesApi.getOperations(),
      mesApi.getWorkstations(),
      mesApi.getDefectCodes(),
    ])
    operations.value = ops
    workstations.value = ws
    defectCodes.value = dc
    loadRecentRecords()
  } catch (e) {
    message.error('加载基础数据失败')
    console.error(e)
  }
  focusSnInput()
})
</script>

<style scoped>
.mes-scan {
  padding: 16px;
}

.result-content {
  text-align: center;
  padding: 20px;
}

.result-icon {
  font-size: 48px;
  margin-bottom: 12px;
}

.result-title {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 16px;
}

.result-content.success .result-title {
  color: #18a058;
}

.result-content.error .result-title {
  color: #d03050;
}

.result-error {
  color: #d03050;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  background: rgba(208, 48, 80, 0.08);
  border-radius: 6px;
}

.result-info {
  text-align: left;
  font-size: 13px;
  color: var(--n-text-color-2);
}

.result-info p {
  margin: 6px 0;
}
</style>
