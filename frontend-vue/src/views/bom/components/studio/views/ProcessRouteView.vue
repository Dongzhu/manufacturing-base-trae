<script setup lang="ts">
/**
 * ProcessRouteView.vue - 工艺路线视图
 *
 * 显示当前 BOM 的工艺步骤（NSteps 进度 + 工序卡片列表）
 * 数据源：bomScopeAPI.listProcessSteps（per-BOM 持久化工艺路线）
 * 真实落库到 bom_process_steps 表，所有 CRUD 操作持久化
 */
import { computed, ref, onMounted, watch, h, nextTick } from 'vue'
import { NSteps, NStep, NCard, NTag, NText, NSpace, NDescriptions, NDescriptionsItem, NIcon, NButton, NModal, NForm, NFormItem, NInput, NInputNumber, NSelect, NCheckbox, useMessage } from 'naive-ui'
import ViewState from '../components/ViewState.vue'
import { useBomStudioStore } from '@/stores/bomStudio'
import { bomScopeAPI } from '@/api/bom-scope'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'

const store = useBomStudioStore()
const message = useMessage()

interface ProcessStep {
  id?: string
  step_no: number
  code?: string
  name: string
  duration_min: number
  equipment?: string
  operator?: string
  description?: string
  is_critical?: boolean
}

const loading = ref(false)
const errorMsg = ref<string | null>(null)
const steps = ref<ProcessStep[]>([])
const currentStepIndex = ref(0)
const saving = ref(false)

const showEditModal = ref(false)
const editingStep = ref<ProcessStep | null>(null)
const editForm = ref({
  name: '',
  duration_min: 30,
  equipment: '',
  operator: '',
  description: '',
  is_critical: false,
})

const currentBOM = computed(() => store.currentBomNode?.bom)

const totalDuration = computed(() => steps.value.reduce((s, x) => s + (Number(x.duration_min) || 0), 0))
const criticalStepCount = computed(() => steps.value.filter(s => s.is_critical).length)

const equipmentOptions = ['数控车床', '激光切割机', '焊接机器人', '装配台', '三坐标测量仪', '铣床', '磨床', '注塑机', '压片机', '检测设备']
const operatorOptions = ['张师傅', '李工', '王工', '赵工', '钱工', '孙工', '周工', '吴工']

function ensureSandboxMode(): boolean {
  if (!store.sandboxSessionId) {
    message.warning('请先在工具栏进入沙箱编辑模式，所有修改必须在沙箱中进行并经二级密码验证后方可写回主数据')
    if (store.currentBomId) {
      store.enterSandbox(store.currentBomId, store.scope)
    }
    return false
  }
  return true
}

useAutoRefreshBomData('process-route-view', () => {
  loadProcessRoute()
})

const IconProcess = () => h('svg', { viewBox: '0 0 24 24', width: 15, height: 15, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '12', r: '3' }),
  h('path', { d: 'M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z' }),
])

const IconAlert = () => h('svg', { viewBox: '0 0 24 24', width: 13, height: 13, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z' }),
  h('line', { x1: '12', y1: '9', x2: '12', y2: '13' }),
  h('line', { x1: '12', y1: '17', x2: '12.01', y2: '17' }),
])
const IconPlus = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('line', { x1: '12', y1: '5', x2: '12', y2: '19' }),
  h('line', { x1: '5', y1: '12', x2: '19', y2: '12' }),
])
const IconEdit = () => h('svg', { viewBox: '0 0 24 24', width: 12, height: 12, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5L17 3z' }),
])
const IconDelete = () => h('svg', { viewBox: '0 0 24 24', width: 12, height: 12, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '3 6 5 6 21 6' }),
  h('path', { d: 'M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2' }),
])
const IconChevronUp = () => h('svg', { viewBox: '0 0 24 24', width: 12, height: 12, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '18 15 12 9 6 15' }),
])
const IconChevronDown = () => h('svg', { viewBox: '0 0 24 24', width: 12, height: 12, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '6 9 12 15 18 9' }),
])

async function loadProcessRoute() {
  if (!store.currentBomId) {
    steps.value = []
    return
  }
  loading.value = true
  errorMsg.value = null
  try {
    // 优先从 per-BOM 工艺步骤表加载（用户可编辑的持久化工艺路线）
    let r: any = await bomScopeAPI.listProcessSteps(store.currentBomId)
    let data: any[] = Array.isArray(r) ? r : (Array.isArray(r?.data) ? r.data : [])

    // 如果 per-BOM 步骤为空，回退到聚合工序路由（从 bom_items 按 process_stage 聚合）
    if (data.length === 0) {
      r = await bomScopeAPI.getProcessRoute(store.currentBomId)
      data = Array.isArray(r) ? r : (Array.isArray(r?.data) ? r.data : [])
    }

    steps.value = data.map((s: any) => ({
      id: s.id,
      step_no: s.step_no,
      code: s.code || '',
      name: s.name || `工序 ${s.step_no}`,
      duration_min: Number(s.duration_min) || 0,
      equipment: s.equipment || '—',
      operator: s.operator || '—',
      description: s.description || '',
      is_critical: !!s.is_critical,
    }))
    currentStepIndex.value = 0
  } catch (e: any) {
    errorMsg.value = e?.message || '工艺路线加载失败'
    steps.value = []
  } finally {
    loading.value = false
  }
}

async function retryLoad() {
  await loadProcessRoute()
}

function formatDuration(min?: number): string {
  if (!min) return '—'
  if (min < 60) return `${min} 分钟`
  const h = Math.floor(min / 60)
  const m = min % 60
  return m ? `${h} 小时 ${m} 分` : `${h} 小时`
}

function openEditModal(step: ProcessStep) {
  editingStep.value = step
  editForm.value = {
    name: step.name,
    duration_min: step.duration_min || 30,
    equipment: step.equipment || '',
    operator: step.operator || '',
    description: step.description || '',
    is_critical: step.is_critical || false,
  }
  showEditModal.value = true
}

function closeEditModal() {
  showEditModal.value = false
  editingStep.value = null
}

async function saveStep() {
  if (!ensureSandboxMode()) return
  if (!editingStep.value || !store.currentBomId) return
  if (!editForm.value.name?.trim()) {
    message.warning('请输入工序名称')
    return
  }
  const step = editingStep.value
  if (!step.id) {
    closeEditModal()
    return
  }
  saving.value = true
  try {
    const r: any = await bomScopeAPI.updateProcessStep(store.currentBomId, step.id, {
      name: editForm.value.name,
      code: step.code,
      duration_min: editForm.value.duration_min,
      equipment: editForm.value.equipment,
      operator: editForm.value.operator,
      description: editForm.value.description,
      is_critical: editForm.value.is_critical,
    })
    const updated: any = r?.id ? r : (r?.data || null)
    if (updated) {
      const idx = steps.value.findIndex(s => s.id === step.id)
      if (idx !== -1) {
        steps.value[idx] = {
          id: updated.id,
          step_no: updated.step_no,
          code: updated.code || '',
          name: updated.name,
          duration_min: Number(updated.duration_min) || 0,
          equipment: updated.equipment || '—',
          operator: updated.operator || '—',
          description: updated.description || '',
          is_critical: !!updated.is_critical,
        }
      }
      store.pushHistory('edit-process-step')
      message.success('工序已保存到数据库')
    }
    closeEditModal()
  } catch (e: any) {
    message.error('保存失败：' + (e?.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

async function addStep() {
  if (!ensureSandboxMode()) return
  if (!store.currentBomId) {
    message.warning('请先选择 BOM')
    return
  }
  saving.value = true
  try {
    const newNo = steps.value.length + 1
    const r: any = await bomScopeAPI.createProcessStep(store.currentBomId, {
      name: `工序 ${newNo}`,
      code: `OP-${String(newNo).padStart(3, '0')}`,
      duration_min: 30,
      equipment: '—',
      operator: '—',
      description: '',
      is_critical: false,
    })
    const created: any = r?.id ? r : (r?.data || null)
    if (created) {
      steps.value.push({
        id: created.id,
        step_no: created.step_no,
        code: created.code || '',
        name: created.name,
        duration_min: Number(created.duration_min) || 0,
        equipment: created.equipment || '—',
        operator: created.operator || '—',
        description: created.description || '',
        is_critical: !!created.is_critical,
      })
      currentStepIndex.value = steps.value.length - 1
      store.pushHistory('add-process-step')
      message.success('工序已添加到数据库')
    }
  } catch (e: any) {
    message.error('添加失败：' + (e?.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

async function deleteStep(step: ProcessStep) {
  if (!ensureSandboxMode()) return
  if (!step.id || !store.currentBomId) return
  saving.value = true
  try {
    await bomScopeAPI.deleteProcessStep(store.currentBomId, step.id)
    const idx = steps.value.findIndex(s => s.id === step.id)
    if (idx !== -1) {
      steps.value.splice(idx, 1)
    }
    if (currentStepIndex.value >= steps.value.length) {
      currentStepIndex.value = Math.max(0, steps.value.length - 1)
    }
    store.pushHistory('delete-process-step')
    message.success('工序已删除')
  } catch (e: any) {
    message.error('删除失败：' + (e?.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

async function moveStep(index: number, direction: 'up' | 'down') {
  if (!ensureSandboxMode()) return
  if (!store.currentBomId) return
  if (direction === 'up' && index === 0) return
  if (direction === 'down' && index === steps.value.length - 1) return
  const arr = [...steps.value]
  if (direction === 'up') {
    ;[arr[index - 1], arr[index]] = [arr[index], arr[index - 1]]
  } else {
    ;[arr[index + 1], arr[index]] = [arr[index], arr[index + 1]]
  }
  const ids = arr.map(s => s.id).filter(Boolean) as string[]
  if (ids.length !== arr.length) {
    message.error('存在未持久化的工序，无法重排')
    return
  }
  saving.value = true
  try {
    const r: any = await bomScopeAPI.reorderProcessSteps(store.currentBomId, ids)
    const data: any[] = Array.isArray(r) ? r : (Array.isArray(r?.data) ? r.data : [])
    if (data.length) {
      steps.value = data.map((s: any) => ({
        id: s.id,
        step_no: s.step_no,
        code: s.code || '',
        name: s.name,
        duration_min: Number(s.duration_min) || 0,
        equipment: s.equipment || '—',
        operator: s.operator || '—',
        description: s.description || '',
        is_critical: !!s.is_critical,
      }))
    } else {
      arr.forEach((s, i) => { s.step_no = i + 1 })
      steps.value = arr
    }
    if (direction === 'up') {
      currentStepIndex.value = index - 1
    } else {
      currentStepIndex.value = index + 1
    }
    store.pushHistory('reorder-process-step')
    message.success('已重排')
  } catch (e: any) {
    message.error('重排失败：' + (e?.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

onMounted(loadProcessRoute)
watch(() => store.currentBomId, (id) => {
  if (id) {
    nextTick(() => loadProcessRoute())
  } else {
    steps.value = []
  }
})
</script>

<template>
  <div class="process-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="15" class="view-title-icon"><IconProcess /></NIcon>
        工艺路线
      </span>
      <NSpace :size="6">
        <NTag v-if="currentBOM" size="small" type="info" :bordered="false">
          {{ currentBOM.bom_no }} v{{ currentBOM.version }}
        </NTag>
        <NTag size="small" :bordered="false">{{ steps.length }} 道工序</NTag>
        <NTag size="small" type="success" :bordered="false">总工时 {{ formatDuration(totalDuration) }}</NTag>
        <NTag v-if="criticalStepCount" size="small" type="warning" :bordered="false">
          <template #icon><NIcon size="12"><IconAlert /></NIcon></template>
          关键工序 {{ criticalStepCount }}
        </NTag>
      </NSpace>
      <NButton size="small" type="primary" @click="addStep">
        <template #icon><NIcon size="12"><IconPlus /></NIcon></template>
        添加工序
      </NButton>
    </div>

    <div class="view-body">
      <ViewState
        v-if="errorMsg"
        :error="errorMsg"
        :loading="false"
        :empty="false"
        @retry="retryLoad"
      />
      <ViewState
        v-else-if="!currentBOM && !loading"
        :empty="true"
        empty-description="请先选择 BOM 加载工艺路线"
        :loading="false"
        :error="null"
      />
      <ViewState
        v-else-if="!steps.length && !loading"
        :empty="true"
        :empty-description="`当前 BOM (${currentBOM?.bom_no || ''}) 暂无工艺路线数据`"
        :loading="false"
        :error="null"
      />
      <ViewState
        v-else-if="loading"
        :loading="true"
        :empty="false"
        :error="null"
        loading-text="工艺路线加载中..."
      />
      <div v-else class="view-content">
          <!-- 工序进度 -->
          <div class="steps-wrap">
            <NSteps :current="currentStepIndex + 1" size="small" :status="currentStepIndex >= steps.length - 1 ? 'finish' : 'process'">
              <NStep
                v-for="s in steps"
                :key="s.step_no"
                :title="s.name"
                :description="formatDuration(s.duration_min)"
              />
            </NSteps>
          </div>

          <!-- 工序卡片列表 -->
          <div class="cards-grid">
            <NCard
              v-for="(s, i) in steps"
              :key="s.step_no"
              size="small"
              hoverable
              class="step-card"
              :class="{ active: i === currentStepIndex, critical: s.is_critical }"
              @click="currentStepIndex = i"
            >
              <template #header>
                <NSpace align="center" :wrap="false">
                  <span class="step-no">{{ s.step_no }}</span>
                  <span class="step-name">{{ s.name }}</span>
                  <NTag v-if="s.is_critical" type="warning" size="small" :bordered="false">
                    <template #icon><NIcon size="10"><IconAlert /></NIcon></template>
                    关键
                  </NTag>
                  <div class="step-actions">
                    <NButton size="tiny" quaternary @click.stop="moveStep(i, 'up')" :disabled="i === 0">
                      <template #icon><NIcon size="10"><IconChevronUp /></NIcon></template>
                    </NButton>
                    <NButton size="tiny" quaternary @click.stop="moveStep(i, 'down')" :disabled="i === steps.length - 1">
                      <template #icon><NIcon size="10"><IconChevronDown /></NIcon></template>
                    </NButton>
                    <NButton size="tiny" quaternary @click.stop="openEditModal(s)">
                      <template #icon><NIcon size="10"><IconEdit /></NIcon></template>
                    </NButton>
                    <NButton size="tiny" quaternary @click.stop="deleteStep(s)" danger>
                      <template #icon><NIcon size="10"><IconDelete /></NIcon></template>
                    </NButton>
                  </div>
                </NSpace>
              </template>
              <NDescriptions :column="2" size="small" label-placement="left">
                <NDescriptionsItem label="工时">{{ formatDuration(s.duration_min) }}</NDescriptionsItem>
                <NDescriptionsItem label="设备">{{ s.equipment || '—' }}</NDescriptionsItem>
                <NDescriptionsItem label="责任人">{{ s.operator || '—' }}</NDescriptionsItem>
                <NDescriptionsItem label="步骤号">#{{ s.step_no }}</NDescriptionsItem>
              </NDescriptions>
              <NText v-if="s.description" depth="3" style="font-size: 12px; display: block; margin-top: 8px">
                {{ s.description }}
              </NText>
            </NCard>
          </div>
        </div>
    </div>

    <!-- 编辑工序弹窗 -->
    <NModal v-model:show="showEditModal" preset="card" title="编辑工序" style="width: 480px">
      <NForm :model="editForm" label-placement="top" label-width="80">
        <NFormItem label="工序名称" :rule="[{ required: true, message: '请输入工序名称' }]">
          <NInput v-model:value="editForm.name" placeholder="请输入工序名称" />
        </NFormItem>
        <NFormItem label="工时（分钟）">
          <NInputNumber v-model:value="editForm.duration_min" :min="0" :max="1440" placeholder="请输入工时" />
        </NFormItem>
        <NFormItem label="设备">
          <NSelect
            v-model:value="editForm.equipment"
            :options="equipmentOptions.map(e => ({ label: e, value: e }))"
            placeholder="选择设备"
            filterable
          />
        </NFormItem>
        <NFormItem label="责任人">
          <NSelect
            v-model:value="editForm.operator"
            :options="operatorOptions.map(o => ({ label: o, value: o }))"
            placeholder="选择责任人"
            filterable
          />
        </NFormItem>
        <NFormItem label="关键工序">
          <NCheckbox v-model:checked="editForm.is_critical" />
        </NFormItem>
        <NFormItem label="备注">
          <NInput v-model:value="editForm.description" type="textarea" :rows="3" placeholder="请输入备注信息" />
        </NFormItem>
      </NForm>
      <template #action>
        <NSpace>
          <NButton size="small" @click="closeEditModal">取消</NButton>
          <NButton size="small" type="primary" :loading="saving" @click="saveStep">保存到数据库</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.process-view {
  flex: 1 1 auto;
  height: 0;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-base);
  overflow: hidden;
}

.view-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  gap: 12px;
  flex-wrap: wrap;
}

.view-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
}

.view-title-icon {
  margin-right: 6px;
  vertical-align: -2px;
  color: var(--color-primary);
}

.view-body {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.view-body :deep(.n-spin-container),
.view-body :deep(.n-spin-content) {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.view-error {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  gap: 16px;
}

.error-message {
  font-size: 13px;
  color: var(--color-error);
  margin: 0;
  max-width: 400px;
  word-break: break-word;
}

.view-content {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  padding: 16px;
  background: var(--color-bg-base);
}

.steps-wrap {
  background: var(--color-bg-elevated);
  padding: 16px;
  border-radius: 8px;
  margin-bottom: 16px;
  box-shadow: var(--shadow-lg);
  border: 1px solid var(--border-color);
}

.cards-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 12px;
}

.step-card {
  transition: border-color 0.15s ease, transform 0.15s ease, box-shadow 0.15s ease;
  cursor: pointer;
}

.step-card.active {
  border-color: var(--color-primary);
  transform: translateY(-2px);
}

.step-card.critical {
  border-left: 3px solid var(--color-warning);
}

.step-no {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%);
  color: #ffffff;
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}

.step-card.critical .step-no {
  background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%);
}

.step-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}
</style>
