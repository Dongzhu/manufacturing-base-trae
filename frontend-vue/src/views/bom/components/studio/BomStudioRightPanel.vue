<script setup lang="ts">
import { computed, ref, h, defineAsyncComponent, watch } from 'vue'
import { NTabs, NTabPane, NEmpty, NDescriptions, NDescriptionsItem, NTag, NStatistic, NIcon, NButton, NSpace, NForm, NFormItem, NInput, NInputNumber, NSelect, NSwitch, NAlert, useMessage, NModal, NSpin } from 'naive-ui'
import { useBomStudioStore, type ProjectBOMNode } from '@/stores/bomStudio'
import { useBomItemModelStore } from '@/stores/bomItemModel'
import { modelAssetsAPI, type ModelAsset, type BomItemModelBinding } from '@/api/model-assets'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { exportBOMAsCSV, exportBOMAsJSON } from '@/utils/bomExport'
import { bomSafetyApi } from '@/api/bom-safety'

const RecommendationsPanel = defineAsyncComponent(() => import('./components/RecommendationsPanel.vue'))

const store = useBomStudioStore()
const bimStore = useBomItemModelStore()
const message = useMessage()

const activeTab = ref<'props' | 'cost' | 'relation' | 'rec' | 'export' | 'model'>('props')
const showPasswordModal = ref(false)
const passwordInput = ref('')
const passwordVerifying = ref(false)
const passwordError = ref('')

const bomNode = computed(() => store.currentBomNode)
const selectedItem = computed(() => store.selectedBOMItem || store.crossViewSelectedBOMItem)

// ───────── 模型资产绑定（Phase 4）─────────
const itemBinding = computed<BomItemModelBinding | undefined>(() => {
  const id = store.selectedItemId
  if (!id) return undefined
  return bimStore.bindingMap.get(id)
})

const itemBindingAsset = computed<ModelAsset | undefined>(() => {
  const b = itemBinding.value
  if (!b) return undefined
  return bimStore.assetMap.get(b.model_asset_id)
})

const bindingLoading = ref(false)
const replaceDialogVisible = ref(false)
const replaceList = ref<ModelAsset[]>([])
const replaceSearch = ref('')
const replaceSelectedId = ref<string | null>(null)
const replaceLoading = ref(false)

const filteredReplaceList = computed(() => {
  const kw = replaceSearch.value.trim().toLowerCase()
  if (!kw) return replaceList.value
  return replaceList.value.filter((a) =>
    a.name.toLowerCase().includes(kw) ||
    a.asset_no.toLowerCase().includes(kw) ||
    (a.manufacturer || '').toLowerCase().includes(kw)
  )
})

async function loadItemBinding() {
  const id = store.selectedItemId
  if (!id) return
  bindingLoading.value = true
  try {
    await bimStore.fetchBinding(id)
  } finally {
    bindingLoading.value = false
  }
}

watch(() => store.selectedItemId, () => {
  loadItemBinding()
}, { immediate: true })

async function openReplaceDialog() {
  if (!store.selectedItemId) return
  replaceDialogVisible.value = true
  replaceSelectedId.value = null
  replaceSearch.value = ''
  replaceLoading.value = true
  try {
    const res: any = await modelAssetsAPI.list({ page: 1, page_size: 200 })
    replaceList.value = res.list || []
  } catch (e: any) {
    message.error(e?.message || '加载模型库失败')
    replaceList.value = []
  } finally {
    replaceLoading.value = false
  }
}

async function handleReplaceConfirm() {
  if (!store.selectedItemId || !replaceSelectedId.value) return
  const pwd = await promptOperationPassword('绑定模型到物料')
  if (pwd === null) return
  try {
    await bimStore.bind(store.selectedItemId, {
      model_asset_id: replaceSelectedId.value,
    }, pwd)
    message.success('绑定成功')
    replaceDialogVisible.value = false
    await loadItemBinding()
  } catch (e: any) {
    message.error(e?.message || '绑定失败')
  }
}

async function handleUnbind() {
  if (!store.selectedItemId) return
  const pwd = await promptOperationPassword('解绑模型')
  if (pwd === null) return
  try {
    await bimStore.unbind(store.selectedItemId, pwd)
    message.success('已解绑')
    await loadItemBinding()
  } catch (e: any) {
    message.error(e?.message || '解绑失败')
  }
}

function jumpToModelLibrary() {
  // 触发父组件切换 viewMode（如果支持）— 简单做法：跳转路由
  const router = (window as any).$router || null
  if (router) router.push('/production/model-library')
  else window.location.href = '/production/model-library'
}

// 简易二次密码弹窗
const passwordModal = ref({ visible: false, action: '', resolve: null as null | ((v: string | null) => void), pwd: '', error: '' })
function promptOperationPassword(action: string): Promise<string | null> {
  return new Promise((resolve) => {
    passwordModal.value = { visible: true, action, resolve, pwd: '', error: '' }
  })
}

const currentSelectionType = computed<'bom' | 'item' | 'none'>(() => {
  if (selectedItem.value) return 'item'
  if (bomNode.value) return 'bom'
  return 'none'
})

const displayData = computed<any>(() => {
  if (currentSelectionType.value === 'item' && selectedItem.value) {
    return store.propertyPanelEditing && store.propertyEditType === 'item'
      ? store.propertyEditData
      : selectedItem.value
  }
  if (currentSelectionType.value === 'bom' && bomNode.value) {
    return store.propertyPanelEditing && store.propertyEditType === 'bom'
      ? store.propertyEditData
      : bomNode.value.bom
  }
  return null
})

const isEditing = computed(() => store.propertyPanelEditing)

watch(currentSelectionType, () => {
  if (store.propertyPanelEditing) {
    store.cancelPropertyEdit()
  }
})

watch(() => store.selectedNodeId, () => {
  if (store.propertyPanelEditing && store.propertyEditType === 'bom') {
    store.cancelPropertyEdit()
  }
})

watch(() => store.selectedItemId, () => {
  if (store.propertyPanelEditing && store.propertyEditType === 'item') {
    store.cancelPropertyEdit()
  }
})

watch(() => store.crossViewSelectedItemId, () => {
  if (store.propertyPanelEditing && store.propertyEditType === 'item') {
    store.cancelPropertyEdit()
  }
})

const {
  hoveredItem: hoveredChild,
  cardStyle: hoverChildStyle,
  isVisible: hoverChildVisible,
  handleEnter: handleChildEnter,
  handleLeave: handleChildLeave,
  handleCardEnter: handleChildCardEnter,
  handleCardLeave: handleChildCardLeave,
} = useHoverInfo<ProjectBOMNode>({ cardClass: 'bom-rightpanel-hover-info' })

const levelLabelMap: Record<string, string> = {
  project: '项目级',
  batch: '批次级',
  product: '产品级',
}

const levelLabel: Record<string, string> = {
  project: '项目级',
  batch: '批次级',
  product: '产品级',
}

const itemTypeLabelMap: Record<string, string> = {
  root: 'BOM根',
  subsystem: '子系统',
  item: '组件',
  part: '零件',
}

const levelTagType: Record<string, 'info' | 'success' | 'warning'> = {
  project: 'info',
  batch: 'success',
  product: 'warning',
}

const levelColor: Record<string, string> = {
  project: '#6366f1',
  batch: '#10b981',
  product: '#f59e0b',
}

const itemTypeColorMap: Record<string, string> = {
  root: '#6366f1',
  subsystem: '#0ea5e9',
  item: '#10b981',
  part: '#f59e0b',
}

const levelBgGradient: Record<string, string> = {
  project: 'linear-gradient(135deg, #6366f1 0%, #4338ca 100%)',
  batch: 'linear-gradient(135deg, #10b981 0%, #047857 100%)',
  product: 'linear-gradient(135deg, #f59e0b 0%, #b45309 100%)',
}

const makeOrBuyOptions = [
  { label: '自制', value: 'make' },
  { label: '外购', value: 'buy' },
]

const unitOptions = ['个', '件', '套', '米', '千克', '克', '升', '毫升', '平方米', '立方米', '根', '支', '卷', '箱'].map(u => ({ label: u, value: u }))

const stats = computed(() => {
  if (currentSelectionType.value === 'bom' && bomNode.value) {
    return {
      itemCount: bomNode.value.item_count,
      subsystemCount: bomNode.value.subsystem_count,
      childCount: bomNode.value.children?.length ?? 0,
    }
  }
  if (currentSelectionType.value === 'item' && selectedItem.value) {
    return {
      childCount: selectedItem.value.children?.length ?? 0,
      makeOrBuy: selectedItem.value.make_or_buy,
      quantity: selectedItem.value.quantity,
      isKeyPart: selectedItem.value.is_key_part,
      isCritical: selectedItem.value.is_critical,
    }
  }
  return null
})

const IconSettings = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '12', r: '3' }),
  h('path', { d: 'M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z' }),
])

const IconBox = () => h('svg', { viewBox: '0 0 24 24', width: 13, height: 13, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('polyline', { points: '3.27 6.96 12 12.01 20.73 6.96' }),
  h('line', { x1: '12', y1: '22.08', x2: '12', y2: '12' }),
])

const IconFile = () => h('svg', { viewBox: '0 0 24 24', width: 13, height: 13, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z' }),
  h('polyline', { points: '14 2 14 8 20 8' }),
  h('line', { x1: '16', y1: '13', x2: '8', y2: '13' }),
  h('line', { x1: '16', y1: '17', x2: '8', y2: '17' }),
  h('polyline', { points: '10 9 9 9 8 9' }),
])

const iconMap: Record<string, () => any> = {
  batch: IconBox,
  product: IconFile,
}

const exportStatus = ref<'idle' | 'csv' | 'json' | 'success' | 'error'>('idle')
const exportMessage = ref('')

function handleExportCSV() {
  if (!store.bomItemTree) {
    exportStatus.value = 'error'
    exportMessage.value = '当前 BOM 无物料数据'
    setTimeout(() => { exportStatus.value = 'idle'; exportMessage.value = '' }, 3000)
    return
  }
  try {
    exportStatus.value = 'csv'
    const filename = exportBOMAsCSV(store.bomItemTree as any, {
      bomNo: store.currentBomNode?.bom?.bom_no,
      bomVersion: store.currentBomNode?.bom?.version,
      projectName: store.projectOptions.find(p => p.id === store.currentProjectId)?.name,
    })
    exportStatus.value = 'success'
    exportMessage.value = `已导出: ${filename}`
    setTimeout(() => { exportStatus.value = 'idle'; exportMessage.value = '' }, 3000)
  } catch (e: any) {
    exportStatus.value = 'error'
    exportMessage.value = e?.message || '导出失败'
    setTimeout(() => { exportStatus.value = 'idle'; exportMessage.value = '' }, 3000)
  }
}

function handleExportJSON() {
  if (!store.bomItemTree) {
    exportStatus.value = 'error'
    exportMessage.value = '当前 BOM 无物料数据'
    setTimeout(() => { exportStatus.value = 'idle'; exportMessage.value = '' }, 3000)
    return
  }
  try {
    exportStatus.value = 'json'
    const filename = exportBOMAsJSON(store.bomItemTree as any, {
      bomNo: store.currentBomNode?.bom?.bom_no,
      bomVersion: store.currentBomNode?.bom?.version,
      projectName: store.projectOptions.find(p => p.id === store.currentProjectId)?.name,
    })
    exportStatus.value = 'success'
    exportMessage.value = `已导出: ${filename}`
    setTimeout(() => { exportStatus.value = 'idle'; exportMessage.value = '' }, 3000)
  } catch (e: any) {
    exportStatus.value = 'error'
    exportMessage.value = e?.message || '导出失败'
    setTimeout(() => { exportStatus.value = 'idle'; exportMessage.value = '' }, 3000)
  }
}

function startEdit() {
  store.startPropertyEdit(currentSelectionType.value as 'bom' | 'item')
}

function cancelEdit() {
  store.cancelPropertyEdit()
}

function updateField(field: string, value: any) {
  store.updatePropertyEditField(field, value)
}

function requestSave() {
  passwordInput.value = ''
  passwordError.value = ''
  showPasswordModal.value = true
}

function cancelPasswordModal() {
  showPasswordModal.value = false
  passwordInput.value = ''
  passwordError.value = ''
}

async function handleConfirmPassword() {
  if (!passwordInput.value || passwordVerifying.value) return
  const scope = store.scope
  const refId = store.currentBomId || store.currentProjectId || ''
  if (!scope || !refId) {
    passwordError.value = '缺少作用域上下文，无法验证'
    return
  }
  passwordVerifying.value = true
  passwordError.value = ''
  try {
    await bomSafetyApi.verifyScopePassword(scope, refId, passwordInput.value)
    showPasswordModal.value = false
    try {
      await store.savePropertyEdit(passwordInput.value)
      message.success('属性保存成功')
    } catch (e: any) {
      message.error(e?.message || '保存失败')
    }
    passwordInput.value = ''
  } catch (e: any) {
    const msg = e?.response?.data?.message || e?.message || '密码验证失败'
    passwordError.value = msg
  } finally {
    passwordVerifying.value = false
  }
}

function formatNumber(num: number): string {
  return Number(num || 0).toFixed(2)
}

function getBomLevel(): string | null {
  return bomNode.value?.level || null
}

function getDisplayName(data: any): string {
  if (!data) return ''
  if (currentSelectionType.value === 'item') {
    return data.name || data.code || ''
  }
  const level = getBomLevel()
  if (level === 'product') {
    return data.batch?.material_name || data.product?.name || data.name || data.bom_no || ''
  }
  if (level === 'batch') {
    return data.batch?.lot_no ? `批次 ${data.batch.lot_no}` : (data.name || data.bom_no || '')
  }
  if (level === 'project') {
    return data.project?.name || data.name || data.bom_no || ''
  }
  if (data.product?.name) return data.product.name
  if (data.project?.name) return data.project.name
  if (data.name) return data.name
  if (data.bom_no) return data.bom_no
  return ''
}

function getSubLabel(data: any): string {
  if (!data) return ''
  if (currentSelectionType.value === 'item') return data.spec || ''
  const level = getBomLevel()
  if (level === 'product') {
    const parts: string[] = []
    if (data.project?.name) parts.push(data.project.name)
    if (data.batch?.lot_no) parts.push(`批次 ${data.batch.lot_no}`)
    if (parts.length > 0) return parts.join(' · ')
    return data.remark || ''
  }
  if (level === 'batch') {
    const parts: string[] = []
    if (data.project?.name) parts.push(data.project.name)
    if (data.batch?.current_stage && data.batch.current_stage !== 'idle') parts.push(data.batch.current_stage)
    if (parts.length > 0) return parts.join(' · ')
    return data.remark || ''
  }
  if (level === 'project') {
    const parts: string[] = []
    if (data.project?.code) parts.push(data.project.code)
    if (data.project?.customer_name) parts.push(data.project.customer_name)
    if (parts.length > 0) return parts.join(' · ')
    return data.remark || ''
  }
  if (data.product?.spec) return data.product.spec
  if (data.remark) return data.remark
  return ''
}
</script>

<template>
  <div class="bom-right-panel">
    <div class="panel-header">
      <NIcon size="14" class="panel-header-icon"><IconSettings /></NIcon>
      <span class="panel-title">属性 / 参数 / 关系</span>
    </div>

    <NEmpty
      v-if="currentSelectionType === 'none'"
      description="请选择 BOM 节点或物料项查看详情"
      size="small"
      style="padding: 32px 12px"
    />

    <div v-else class="panel-body">
      <div class="node-summary">
        <div class="summary-row">
          <NTag
            v-if="currentSelectionType === 'bom' && bomNode"
            :type="levelTagType[bomNode.level]"
            size="small"
            :bordered="false"
          >
            {{ levelLabel[bomNode.level] }}
          </NTag>
          <NTag
            v-else-if="currentSelectionType === 'item' && selectedItem"
            size="small"
            :bordered="false"
            :style="{ background: itemTypeColorMap[selectedItem.node_type] + '20', color: itemTypeColorMap[selectedItem.node_type], border: 'none' }"
          >
            {{ itemTypeLabelMap[selectedItem.node_type] || selectedItem.level_label }}
          </NTag>
          <span
            class="node-bom-no"
            :title="currentSelectionType === 'bom' ? (displayData?.bom_no) : (displayData?.code)"
          >
            {{ currentSelectionType === 'bom' ? displayData?.bom_no : displayData?.code }}
          </span>
        </div>
        <div class="summary-name" :title="getDisplayName(displayData)">
          {{ getDisplayName(displayData) }}
        </div>
        <div v-if="getSubLabel(displayData)" class="summary-sublabel" :title="getSubLabel(displayData)">
          {{ getSubLabel(displayData) }}
        </div>
        <div class="summary-actions">
          <template v-if="!isEditing">
            <NButton size="tiny" type="primary" quaternary @click="startEdit">
              ✏️ 编辑属性
            </NButton>
          </template>
          <template v-else>
            <NSpace :size="6">
              <NButton size="tiny" @click="cancelEdit">取消</NButton>
              <NButton size="tiny" type="primary" :loading="store.propertySaving" @click="requestSave">
                💾 保存
              </NButton>
            </NSpace>
          </template>
        </div>
      </div>

      <NAlert v-if="isEditing" type="info" :bordered="false" size="small" style="margin-bottom: 8px">
        正在编辑属性，修改后点击保存（需验证防篡改密码）
      </NAlert>

      <NTabs v-model:value="activeTab" type="line" size="small" pane-style="padding: 8px 4px">
        <NTabPane name="props" :tab="currentSelectionType === 'item' ? '物料属性' : 'BOM属性'">
          <template v-if="!isEditing">
            <NDescriptions v-if="currentSelectionType === 'bom' && displayData" label-placement="top" :column="1" size="small" bordered>
              <NDescriptionsItem label="BOM 编号">{{ displayData.bom_no }}</NDescriptionsItem>
              <NDescriptionsItem label="版本">v{{ displayData.version }}</NDescriptionsItem>
              <NDescriptionsItem label="状态">{{ displayData.status || '—' }}</NDescriptionsItem>
              <NDescriptionsItem label="层级">{{ levelLabel[bomNode?.level || 'project'] }}</NDescriptionsItem>
              <NDescriptionsItem label="父 BOM">{{ displayData.parent_bom_id || '—' }}</NDescriptionsItem>
              <NDescriptionsItem label="是否有子节点">{{ bomNode?.has_children ? '是' : '否' }}</NDescriptionsItem>
              <NDescriptionsItem v-if="displayData.remark" label="备注">{{ displayData.remark }}</NDescriptionsItem>
            </NDescriptions>

            <NDescriptions v-else-if="currentSelectionType === 'item' && displayData" label-placement="top" :column="1" size="small" bordered>
              <NDescriptionsItem label="物料编码">{{ displayData.code }}</NDescriptionsItem>
              <NDescriptionsItem label="物料名称">{{ displayData.name }}</NDescriptionsItem>
              <NDescriptionsItem v-if="displayData.spec" label="规格型号">{{ displayData.spec }}</NDescriptionsItem>
              <NDescriptionsItem label="数量">{{ displayData.quantity }} {{ displayData.unit }}</NDescriptionsItem>
              <NDescriptionsItem label="制造/采购">{{ displayData.make_or_buy === 'make' ? '自制' : (displayData.make_or_buy === 'buy' ? '外购' : displayData.make_or_buy) }}</NDescriptionsItem>
              <NDescriptionsItem v-if="displayData.material_type" label="物料类型">{{ displayData.material_type }}</NDescriptionsItem>
              <NDescriptionsItem v-if="displayData.position_no" label="位号">{{ displayData.position_no }}</NDescriptionsItem>
              <NDescriptionsItem v-if="displayData.process_stage" label="工艺阶段">{{ displayData.process_stage }}</NDescriptionsItem>
              <NDescriptionsItem v-if="displayData.workstation" label="工位">{{ displayData.workstation }}</NDescriptionsItem>
              <NDescriptionsItem label="报废率">{{ formatNumber(displayData.scrap_rate) }}%</NDescriptionsItem>
              <NDescriptionsItem label="交期">{{ displayData.lead_time_days }} 天</NDescriptionsItem>
              <NDescriptionsItem v-if="displayData.remark" label="备注">{{ displayData.remark }}</NDescriptionsItem>
              <NDescriptionsItem label="标记">
                <NSpace :size="4">
                  <NTag v-if="displayData.is_key_part" size="tiny" type="warning" :bordered="false">关键件</NTag>
                  <NTag v-if="displayData.is_critical" size="tiny" type="error" :bordered="false">重要件</NTag>
                  <NTag v-if="displayData.is_virtual" size="tiny" type="info" :bordered="false">虚拟件</NTag>
                  <NTag v-if="displayData.is_auxiliary" size="tiny" type="default" :bordered="false">辅料</NTag>
                  <span v-if="!displayData.is_key_part && !displayData.is_critical && !displayData.is_virtual && !displayData.is_auxiliary">—</span>
                </NSpace>
              </NDescriptionsItem>
            </NDescriptions>
          </template>

          <template v-else>
            <NForm v-if="currentSelectionType === 'bom' && displayData" :model="displayData" label-placement="top" size="small">
              <NFormItem label="BOM 编号" required>
                <NInput :value="displayData.bom_no" @update:value="(v) => updateField('bom_no', v)" placeholder="请输入 BOM 编号" />
              </NFormItem>
              <NFormItem label="版本号">
                <NInputNumber :value="parseInt(displayData.version) || 1" @update:value="(v) => updateField('version', v)" :min="1" :max="99" style="width: 100%" />
              </NFormItem>
              <NFormItem label="状态">
                <NInput :value="displayData.status || ''" @update:value="(v) => updateField('status', v)" placeholder="状态" disabled />
              </NFormItem>
              <NFormItem label="备注">
                <NInput :value="displayData.remark || ''" @update:value="(v) => updateField('remark', v)" type="textarea" placeholder="请输入备注信息" :rows="3" />
              </NFormItem>
            </NForm>

            <NForm v-else-if="currentSelectionType === 'item' && displayData" :model="displayData" label-placement="top" size="small">
              <div class="form-grid-compact">
                <NFormItem label="物料编码" required>
                  <NInput :value="displayData.code" @update:value="(v) => updateField('code', v)" placeholder="物料编码" />
                </NFormItem>
                <NFormItem label="物料名称" required>
                  <NInput :value="displayData.name" @update:value="(v) => updateField('name', v)" placeholder="物料名称" />
                </NFormItem>
                <NFormItem label="规格型号">
                  <NInput :value="displayData.spec || ''" @update:value="(v) => updateField('spec', v)" placeholder="规格型号" />
                </NFormItem>
                <NFormItem label="单位">
                  <NSelect :value="displayData.unit" @update:value="(v) => updateField('unit', v)" :options="unitOptions" filterable />
                </NFormItem>
                <NFormItem label="数量">
                  <NInputNumber :value="displayData.quantity" @update:value="(v) => updateField('quantity', v)" :min="0" :precision="4" style="width: 100%" />
                </NFormItem>
                <NFormItem label="位号">
                  <NInput :value="displayData.position_no || ''" @update:value="(v) => updateField('position_no', v)" placeholder="如：R1, C2, U3" />
                </NFormItem>
                <NFormItem label="制造/采购">
                  <NSelect :value="displayData.make_or_buy" @update:value="(v) => updateField('make_or_buy', v)" :options="makeOrBuyOptions" />
                </NFormItem>
                <NFormItem label="物料类型">
                  <NInput :value="displayData.material_type || ''" @update:value="(v) => updateField('material_type', v)" placeholder="物料类型" />
                </NFormItem>
                <NFormItem label="工艺阶段">
                  <NInput :value="displayData.process_stage || ''" @update:value="(v) => updateField('process_stage', v)" placeholder="如：SMT贴片" />
                </NFormItem>
                <NFormItem label="工位">
                  <NInput :value="displayData.workstation || ''" @update:value="(v) => updateField('workstation', v)" placeholder="工位编号" />
                </NFormItem>
                <NFormItem label="报废率(%)">
                  <NInputNumber :value="displayData.scrap_rate" @update:value="(v) => updateField('scrap_rate', v)" :min="0" :max="100" :precision="2" style="width: 100%" />
                </NFormItem>
                <NFormItem label="交期(天)">
                  <NInputNumber :value="displayData.lead_time_days" @update:value="(v) => updateField('lead_time_days', v)" :min="0" style="width: 100%" />
                </NFormItem>
              </div>
              <div class="form-switches-compact">
                <NSpace :size="12" wrap>
                  <div class="switch-item">
                    <NSwitch :value="displayData.is_key_part" @update:value="(v) => updateField('is_key_part', v)" size="small" />
                    <span>关键件</span>
                  </div>
                  <div class="switch-item">
                    <NSwitch :value="displayData.is_critical" @update:value="(v) => updateField('is_critical', v)" size="small" />
                    <span>重要件</span>
                  </div>
                  <div class="switch-item">
                    <NSwitch :value="displayData.is_virtual" @update:value="(v) => updateField('is_virtual', v)" size="small" />
                    <span>虚拟件</span>
                  </div>
                  <div class="switch-item">
                    <NSwitch :value="displayData.is_auxiliary" @update:value="(v) => updateField('is_auxiliary', v)" size="small" />
                    <span>辅料</span>
                  </div>
                </NSpace>
              </div>
              <NFormItem label="备注">
                <NInput :value="displayData.remark || ''" @update:value="(v) => updateField('remark', v)" type="textarea" placeholder="备注信息" :rows="2" />
              </NFormItem>
            </NForm>
          </template>
        </NTabPane>

        <NTabPane name="cost" tab="统计">
          <div v-if="stats" class="mfg-stats">
            <template v-if="currentSelectionType === 'bom'">
              <NStatistic label="物料项数" :value="stats.itemCount" />
              <NStatistic label="子系统数" :value="stats.subsystemCount" />
              <NStatistic label="子 BOM 数" :value="stats.childCount" />
            </template>
            <template v-else>
              <NStatistic label="数量" :value="stats.quantity" />
              <NStatistic label="子项数" :value="stats.childCount" />
              <NStatistic label="制作方式" :value="stats.makeOrBuy === 'make' ? '自制' : (stats.makeOrBuy === 'buy' ? '外购' : '—')" />
              <div class="stat-tags">
                <NTag v-if="stats.isKeyPart" type="warning" size="small" round>关键件</NTag>
                <NTag v-if="stats.isCritical" type="error" size="small" round>重要件</NTag>
                <span v-if="!stats.isKeyPart && !stats.isCritical" class="stat-empty">—</span>
              </div>
            </template>
          </div>
          <NEmpty v-else description="无统计数据" size="small" style="padding: 16px" />
        </NTabPane>

        <NTabPane v-if="currentSelectionType === 'bom'" name="relation" tab="关系">
          <div v-if="bomNode?.children?.length" class="relation-list">
            <div class="relation-section-title">下级 BOM ({{ bomNode.children.length }})</div>
            <div
              v-for="child in bomNode.children"
              :key="child.bom.id"
              class="relation-item"
              :class="{ selected: store.currentBomId === child.bom.id }"
              @click="store.selectBOM(child.bom.id, child.level)"
              @mouseenter="(e) => handleChildEnter(child, e)"
              @mouseleave="handleChildLeave"
            >
              <span class="relation-icon" :style="{ color: levelColor[child.level] }">
                <NIcon size="13"><component :is="iconMap[child.level] || IconFile" /></NIcon>
              </span>
              <span class="relation-label" :title="child.bom.bom_no">{{ child.bom.bom_no }}</span>
              <span class="relation-count">{{ child.item_count }} 项</span>
            </div>
          </div>
          <NEmpty v-else description="无下级 BOM" size="small" style="padding: 16px" />
        </NTabPane>

        <NTabPane v-if="currentSelectionType === 'item' && selectedItem?.children?.length" name="children" tab="子项">
          <div class="relation-list">
            <div class="relation-section-title">子物料 ({{ selectedItem.children.length }})</div>
            <div
              v-for="child in selectedItem.children"
              :key="child.id"
              class="relation-item"
              :class="{ selected: store.selectedItemId === child.id }"
              @click="store.selectItemCrossView(child.id)"
            >
              <span class="relation-icon" :style="{ color: itemTypeColorMap[child.node_type] }">
                <NIcon size="13">●</NIcon>
              </span>
              <span class="relation-label" :title="child.code">{{ child.code }} - {{ child.name }}</span>
              <span class="relation-count">{{ child.quantity }}{{ child.unit }}</span>
            </div>
          </div>
        </NTabPane>

        <NTabPane v-if="currentSelectionType === 'item'" name="model" tab="模型资产">
          <div class="model-asset-section">
            <div class="model-asset-header">
              <span class="model-asset-title">3D 模型绑定</span>
              <NTag v-if="bindingLoading" size="tiny" :bordered="false">加载中…</NTag>
            </div>

            <div v-if="itemBindingAsset" class="model-asset-card">
              <div class="model-asset-thumb">
                <img v-if="itemBindingAsset.thumbnail_url" :src="itemBindingAsset.thumbnail_url" :alt="itemBindingAsset.name" />
                <div v-else class="model-asset-thumb-fallback">🧊</div>
              </div>
              <div class="model-asset-info">
                <div class="model-asset-name" :title="itemBindingAsset.name">{{ itemBindingAsset.name }}</div>
                <div class="model-asset-no" :title="itemBindingAsset.asset_no">{{ itemBindingAsset.asset_no }}</div>
                <NSpace :size="4" :wrap-item="false" style="margin-top:4px">
                  <NTag size="tiny" :bordered="false" type="info">{{ itemBindingAsset.category }}</NTag>
                  <NTag v-if="itemBindingAsset.manufacturer" size="tiny" :bordered="false">{{ itemBindingAsset.manufacturer }}</NTag>
                  <NTag size="tiny" :bordered="false" type="success">v{{ itemBinding?.version ?? 1 }}</NTag>
                </NSpace>
              </div>
            </div>

            <div v-else class="model-asset-empty">
              <div class="model-asset-empty-icon">📦</div>
              <div class="model-asset-empty-text">该物料暂未绑定 3D 模型</div>
              <div class="model-asset-empty-hint">绑定后可在 3D 编辑器中使用真实模型替换占位几何</div>
            </div>

            <NSpace vertical :size="8" style="margin-top: 12px">
              <NButton block type="primary" :disabled="bindingLoading" @click="openReplaceDialog">
                <template #icon><span>🔄</span></template>
                {{ itemBindingAsset ? '替换模型' : '绑定模型' }}
              </NButton>
              <NButton v-if="itemBindingAsset" block type="error" :ghost="true" :disabled="bindingLoading" @click="handleUnbind">
                <template #icon><span>🔓</span></template>
                解绑模型
              </NButton>
              <NButton block quaternary @click="jumpToModelLibrary">
                <template #icon><span>📚</span></template>
                打开模型库
              </NButton>
            </NSpace>
          </div>
        </NTabPane>

        <NTabPane name="rec" tab="推荐">
          <RecommendationsPanel v-if="store.currentBomId" />
          <NEmpty v-else description="请选择 BOM 加载推荐" size="small" style="padding: 24px 12px" />
        </NTabPane>

        <NTabPane name="export" tab="导出">
          <div class="export-section">
            <div class="export-intro">
              <NIcon size="14" class="export-intro-icon">📦</NIcon>
              <span>将当前 BOM 数据导出为本地文件</span>
            </div>
            <NSpace vertical :size="10">
              <NButton
                block
                type="primary"
                :loading="exportStatus === 'csv'"
                :disabled="!store.bomItemTree"
                @click="handleExportCSV"
              >
                📄 导出为 CSV（Excel 兼容）
              </NButton>
              <NButton
                block
                :loading="exportStatus === 'json'"
                :disabled="!store.bomItemTree"
                @click="handleExportJSON"
              >
                🔧 导出为 JSON（结构化数据）
              </NButton>
            </NSpace>
            <div v-if="exportMessage" class="export-message" :class="`export-${exportStatus}`">
              {{ exportMessage }}
            </div>
            <div v-if="!store.bomItemTree" class="export-hint">
              ⚠️ 当前 BOM 无物料数据，请先选择具体 BOM
            </div>
            <div v-else class="export-meta">
              <div>📊 BOM 编号：{{ store.currentBomNode?.bom?.bom_no || '—' }}</div>
              <div>📅 导出时间：{{ new Date().toLocaleString('zh-CN') }}</div>
            </div>
          </div>
        </NTabPane>
      </NTabs>
    </div>

    <HoverInfoCard
      :visible="hoverChildVisible && !!hoveredChild"
      :style="hoverChildStyle"
      class="bom-rightpanel-hover-info"
      width="280"
      @mouseenter="handleChildCardEnter"
      @mouseleave="handleChildCardLeave"
    >
      <template #header>
        <div class="hover-header-row">
          <span
            class="hover-level-icon"
            :style="{ background: levelBgGradient[hoveredChild?.level || 'batch'] }"
          >
            <NIcon :size="13">
              <component :is="iconMap[hoveredChild?.level || 'batch'] || IconFile" />
            </NIcon>
          </span>
          <span class="hover-level-label">
            {{ levelLabelMap[hoveredChild?.level || 'batch'] }}
          </span>
        </div>
        <span class="hover-info-card__code" v-if="hoveredChild?.bom.version">v{{ hoveredChild.bom.version }}</span>
      </template>
      <div class="hover-info-card__title" v-if="hoveredChild">{{ hoveredChild?.bom.bom_no }}</div>
      <div class="hover-info-card__grid" v-if="hoveredChild">
        <div>
          <dt>物料项数</dt>
          <dd>{{ hoveredChild.item_count }} 项</dd>
        </div>
        <div>
          <dt>子系统数</dt>
          <dd>{{ hoveredChild.subsystem_count }} 个</dd>
        </div>
        <div v-if="hoveredChild.has_children">
          <dt>下级BOM</dt>
          <dd>{{ hoveredChild.children?.length || 0 }} 个</dd>
        </div>
      </div>
    </HoverInfoCard>

    <Teleport to="body">
      <NModal v-model:show="showPasswordModal" preset="card" title="验证防篡改密码" style="width: 420px" :mask-closable="false" @update:show="(v: boolean) => { if (!v) cancelPasswordModal() }">
        <NAlert type="warning" :bordered="false" style="margin-bottom: 16px">
          BOM 数据修改属于敏感操作，需要验证作用域密码后方可保存。
        </NAlert>
        <NForm @keyup.enter="handleConfirmPassword">
          <NFormItem label="作用域">
            <span style="font-size: 13px">{{ store.scope }} · {{ store.currentBomId || store.currentProjectId }}</span>
          </NFormItem>
          <NFormItem label="作用域密码">
            <NInput v-model:value="passwordInput" type="password" show-password-on="click" placeholder="请输入作用域防篡改密码" />
          </NFormItem>
        </NForm>
        <div v-if="passwordError" style="color: var(--color-error, #d03050); font-size: 13px; margin-top: 8px">
          {{ passwordError }}
        </div>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="cancelPasswordModal">取消</NButton>
            <NButton type="primary" :loading="passwordVerifying" :disabled="!passwordInput" @click="handleConfirmPassword">
              确认保存
            </NButton>
          </NSpace>
        </template>
      </NModal>
    </Teleport>

    <!-- 替换/绑定 3D 模型弹窗 -->
    <Teleport to="body">
      <NModal
        v-model:show="replaceDialogVisible"
        preset="card"
        title="选择 3D 模型"
        style="width: 720px; max-width: 96vw"
        :mask-closable="false"
        @update:show="(v: boolean) => { if (!v) replaceDialogVisible = false }"
      >
        <NAlert type="info" :bordered="false" size="small" style="margin-bottom: 12px">
          绑定后该物料在 3D 编辑器中将以模型库中的真实模型替换占位几何，并跟随位置/旋转/缩放变换。
        </NAlert>
        <NInput
          v-model:value="replaceSearch"
          placeholder="搜索模型名称 / 编号 / 厂商"
          clearable
          style="margin-bottom: 12px"
        />
        <div class="model-replace-list">
          <NSpin v-if="replaceLoading" />
          <NEmpty v-else-if="filteredReplaceList.length === 0" description="暂无可用模型" size="small" style="padding: 24px" />
          <div v-else class="model-replace-grid">
            <div
              v-for="asset in filteredReplaceList"
              :key="asset.id"
              class="model-replace-card"
              :class="{ selected: replaceSelectedId === asset.id }"
              @click="replaceSelectedId = asset.id"
            >
              <div class="model-replace-thumb">
                <img v-if="asset.thumbnail_url" :src="asset.thumbnail_url" :alt="asset.name" />
                <div v-else class="model-replace-thumb-fallback">🧊</div>
              </div>
              <div class="model-replace-info">
                <div class="model-replace-name" :title="asset.name">{{ asset.name }}</div>
                <div class="model-replace-no" :title="asset.asset_no">{{ asset.asset_no }}</div>
                <NSpace :size="4" :wrap-item="false" style="margin-top:4px">
                  <NTag size="tiny" :bordered="false" type="info">{{ asset.category }}</NTag>
                  <NTag v-if="asset.manufacturer" size="tiny" :bordered="false">{{ asset.manufacturer }}</NTag>
                </NSpace>
              </div>
            </div>
          </div>
        </div>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="replaceDialogVisible = false">取消</NButton>
            <NButton type="primary" :disabled="!replaceSelectedId" :loading="bindingLoading" @click="handleReplaceConfirm">
              确认绑定
            </NButton>
          </NSpace>
        </template>
      </NModal>
    </Teleport>
  </div>
</template>

<style scoped>
.bom-right-panel {
  height: 100%;
  width: 100%;
  display: flex;
  flex-direction: column;
  font-size: 13px;
  overflow: hidden;
  background: var(--color-bg-elevated);
  color: var(--text-primary);
}

.bom-right-panel :deep(.n-tabs) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.bom-right-panel :deep(.n-tabs-nav) {
  flex-shrink: 0;
}

.bom-right-panel :deep(.n-tabs-pane-wrapper) {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.bom-right-panel :deep(.n-tabs-pane) {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
}

.panel-header {
  display: flex;
  align-items: center;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border-color);
  font-weight: 600;
  flex-shrink: 0;
}

.panel-header-icon {
  margin-right: 6px;
  color: #6366f1;
}

.panel-title {
  font-size: 13px;
  color: var(--text-primary);
}

.panel-body {
  flex: 1 1 auto;
  overflow: auto;
  padding: 8px;
}

.node-summary {
  padding: 8px 4px 12px;
  border-bottom: 1px solid var(--border-color);
  margin-bottom: 8px;
}

.summary-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.node-bom-no {
  font-size: 12px;
  font-weight: 600;
  font-family: 'SF Mono', 'Consolas', monospace;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.summary-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-bottom: 4px;
}

.summary-sublabel {
  font-size: 11px;
  color: var(--text-tertiary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-bottom: 8px;
}

.summary-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 4px;
}

.mfg-stats {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 8px 4px;
}

.stat-tags {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  align-items: center;
}

.stat-empty {
  color: var(--text-tertiary);
  font-size: 13px;
}

.relation-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.relation-section-title {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-bottom: 4px;
}

.relation-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border-radius: var(--radius-xs);
  cursor: pointer;
  transition: all 0.15s ease;
}

.relation-item:hover {
  background: var(--color-bg-hover);
}

.relation-item.selected {
  background: linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%);
  color: #fff;
}

.relation-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
}

.relation-label {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
}

.relation-count {
  font-size: 10px;
  opacity: 0.7;
  flex-shrink: 0;
}

.export-section {
  padding: 12px 8px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.export-intro {
  font-size: 12px;
  color: var(--text-secondary);
  line-height: 1.5;
  padding: 6px 8px;
  background: var(--color-bg-hover);
  border-radius: 6px;
  border-left: 3px solid #6366f1;
}

.export-intro-icon {
  margin-right: 4px;
  vertical-align: -2px;
  color: #6366f1;
}

.export-message {
  padding: 6px 10px;
  border-radius: 4px;
  font-size: 12px;
  text-align: center;
}

.export-success {
  background: var(--color-success-light);
  color: var(--color-success);
  border: 1px solid var(--color-success-light);
}

.export-error {
  background: var(--color-error-light);
  color: var(--color-error);
  border: 1px solid var(--color-error-light);
}

.export-csv,
.export-json {
  background: var(--color-primary-light);
  color: var(--color-primary);
  border: 1px solid var(--color-primary-light);
}

.export-hint {
  font-size: 11px;
  color: var(--text-tertiary);
  padding: 6px 8px;
  background: var(--color-bg-hover);
  border-radius: 4px;
  text-align: center;
}

.export-meta {
  font-size: 11px;
  color: var(--text-secondary);
  padding: 8px;
  background: var(--color-bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.hover-header-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.hover-level-icon {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.hover-level-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.form-grid-compact {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 10px;
}

.form-switches-compact {
  margin-bottom: 12px;
  padding: 8px 10px;
  background: var(--color-bg-surface);
  border-radius: 6px;
}

.switch-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text-secondary);
}

/* 模型资产 tab 样式 */
.model-asset-section {
  padding: 8px 4px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.model-asset-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.model-asset-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}
.model-asset-card {
  display: flex;
  gap: 10px;
  padding: 10px;
  border: 1px solid var(--border-color);
  border-radius: 8px;
  background: var(--color-bg-surface);
  transition: border-color 0.18s ease, box-shadow 0.18s ease;
}
.model-asset-card:hover {
  border-color: var(--color-primary, #6366f1);
  box-shadow: 0 2px 8px rgba(99, 102, 241, 0.15);
}
.model-asset-thumb {
  width: 72px;
  height: 72px;
  flex-shrink: 0;
  border-radius: 6px;
  background: var(--color-bg-hover);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}
.model-asset-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.model-asset-thumb-fallback {
  font-size: 32px;
  opacity: 0.5;
}
.model-asset-info {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.model-asset-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.model-asset-no {
  font-size: 11px;
  color: var(--text-tertiary);
  font-family: 'SF Mono', 'Consolas', monospace;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.model-asset-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 24px 12px;
  border: 1px dashed var(--border-color);
  border-radius: 8px;
  background: var(--color-bg-hover);
  text-align: center;
}
.model-asset-empty-icon {
  font-size: 32px;
  opacity: 0.6;
}
.model-asset-empty-text {
  font-size: 13px;
  color: var(--text-secondary);
  font-weight: 500;
}
.model-asset-empty-hint {
  font-size: 11px;
  color: var(--text-tertiary);
  line-height: 1.5;
  max-width: 240px;
}

/* 替换模型弹窗中的模型网格 */
.model-replace-list {
  max-height: 50vh;
  overflow-y: auto;
  border-radius: 6px;
  padding: 4px;
}
.model-replace-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 10px;
}
.model-replace-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px;
  border: 1px solid var(--border-color);
  border-radius: 8px;
  background: var(--color-bg-surface);
  cursor: pointer;
  transition: border-color 0.18s ease, box-shadow 0.18s ease, transform 0.18s ease;
}
.model-replace-card:hover {
  border-color: var(--color-primary, #6366f1);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}
.model-replace-card.selected {
  border-color: var(--color-primary, #6366f1);
  background: rgba(99, 102, 241, 0.06);
  box-shadow: 0 0 0 1px var(--color-primary, #6366f1);
}
.model-replace-thumb {
  width: 100%;
  height: 96px;
  border-radius: 6px;
  background: var(--color-bg-hover);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}
.model-replace-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.model-replace-thumb-fallback {
  font-size: 40px;
  opacity: 0.5;
}
.model-replace-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.model-replace-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.model-replace-no {
  font-size: 11px;
  color: var(--text-tertiary);
  font-family: 'SF Mono', 'Consolas', monospace;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
