<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NTabs, NTabPane, NButton, NDataTable, NModal, NForm, NFormItem, NInput, NSwitch, NSpace, NPopconfirm,
  NUpload, useMessage, NGrid, NGi, NInputNumber, NSelect, NText, NDivider, NAlert, NTag,
} from 'naive-ui'
import {
  listSeals, createSeal, deleteSeal, setDefaultSeal, listSignatures, createSignature,
  deleteSignature, setDefaultSignature, listPositions, upsertPosition, deletePosition,
  type Seal, type Signature, type SignaturePosition, ENTITY_TYPE_LABELS, SEAL_TYPE_LABELS,
} from '@/api/signature'
import { useEntityPermission } from '@/composables/useEntityPermission'
import TableActions from '@/components/TableActions.vue'
import { useListTable } from '@/composables/useListTable'

const router = useRouter()
const message = useMessage()
const { canEditCapability } = useEntityPermission()
const canEdit = computed(() => canEditCapability('signature'))

// === 三个独立的 useListTable 实例 ===
const sealsTable = useListTable<Seal>(
  async () => {
    const items = await listSeals()
    const list = Array.isArray(items) ? items : []
    return { items: list, total: list.length }
  },
)
const sigsTable = useListTable<Signature>(
  async () => {
    const items = await listSignatures()
    const list = Array.isArray(items) ? items : []
    return { items: list, total: list.length }
  },
)
const posTable = useListTable<SignaturePosition>(
  async () => {
    const items = await listPositions()
    const list = Array.isArray(items) ? items : []
    return { items: list, total: list.length }
  },
)

const {
  loading, data: seals,
  checkedRowKeys: sealCheckedKeys, hasSelection: sealHasSelection, selectedCount: sealSelectedCount,
  load: loadSeals, handleCheck: handleSealCheck, getRowKey: getSealRowKey, batchDelete: sealBatchDelete,
} = sealsTable

const {
  data: signatures,
  checkedRowKeys: sigCheckedKeys, hasSelection: sigHasSelection, selectedCount: sigSelectedCount,
  load: loadSigs, handleCheck: handleSigCheck, getRowKey: getSigRowKey, batchDelete: sigBatchDelete,
} = sigsTable

const {
  data: positions,
  checkedRowKeys: posCheckedKeys, hasSelection: posHasSelection, selectedCount: posSelectedCount,
  load: loadPos, handleCheck: handlePosCheck, getRowKey: getPosRowKey, batchDelete: posBatchDelete,
} = posTable

const sealCount = computed(() => seals.value.length)
const signatureCount = computed(() => signatures.value.length)
const positionCount = computed(() => positions.value.length)
const defaultSealCount = computed(() => seals.value.filter(s => s.is_default).length)
const defaultSigCount = computed(() => signatures.value.filter(s => s.is_default).length)
const enabledPosCount = computed(() => positions.value.filter(p => p.is_enabled).length)

// Seal modal
const showSealModal = ref(false)
const editingSeal = ref<Partial<Seal>>({})
const sealImageFile = ref<File | null>(null)

const sealForm = ref({
  seal_name: '',
  seal_type: 'company' as 'company' | 'personal' | 'department',
  is_default: false,
  width: 100,
  height: 100,
  position_x: 500,
  position_y: 700,
  rotation: 0,
  opacity: 1,
})

// Signature modal
const showSigModal = ref(false)
const sigForm = ref({
  signature_name: '',
  signer_name: '',
  signer_title: '',
  signer_id: '',
  is_default: false,
  width: 150,
  height: 60,
  position_x: 50,
  position_y: 700,
})
const sigImageFile = ref<File | null>(null)

// Position modal
const showPosModal = ref(false)
const posForm = ref({
  entity_type: 'quality_report',
  document_type: 'report',
  seal_id: null as string | null,
  signature_id: null as string | null,
  position_x: 500,
  position_y: 700,
  page_number: 1,
  sequence: 0,
  is_enabled: true,
})

async function load() {
  await Promise.all([loadSeals(), loadSigs(), loadPos()])
}

function getSealTypeTagType(type: string): 'default' | 'primary' | 'info' | 'success' | 'warning' | 'error' {
  const map: Record<string, 'default' | 'primary' | 'info' | 'success' | 'warning' | 'error'> = {
    company: 'primary',
    personal: 'success',
    department: 'warning',
  }
  return map[type] || 'default'
}

// === 列定义 ===
const sealColumns = [
  { type: 'selection' as const },
  {
    title: '名称',
    key: 'seal_name',
    width: 140,
    ellipsis: { tooltip: true },
  },
  {
    title: '类型',
    key: 'seal_type',
    width: 100,
    render: (r: Seal) => h(NTag, { size: 'small', type: getSealTypeTagType(r.seal_type), bordered: false }, { default: () => SEAL_TYPE_LABELS[r.seal_type] || r.seal_type }),
  },
  { title: '尺寸', key: 'size', width: 100, render: (r: Seal) => `${r.width}×${r.height}` },
  {
    title: '默认',
    key: 'is_default',
    width: 80,
    render: (r: Seal) => r.is_default
      ? h(NTag, { size: 'small', type: 'success', bordered: false }, { default: () => '✓ 默认' })
      : h(NText, { depth: 3 }, { default: () => '否' }),
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    fixed: 'right' as const,
    render: (row: Seal) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'default',
            label: '设为默认',
            type: 'info',
            showWhen: (r: Seal) => !r.is_default && !!canEdit.value,
            handler: (r: Seal) => handleSetDefaultSeal(r.id),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该印章？',
            showWhen: () => !!canEdit.value,
            handler: (r: Seal) => handleDeleteSeal(r.id),
          },
        ],
      }),
  },
]

const sigColumns = [
  { type: 'selection' as const },
  {
    title: '名称',
    key: 'signature_name',
    width: 140,
    ellipsis: { tooltip: true },
  },
  { title: '签署人', key: 'signer_name', width: 100 },
  { title: '职位', key: 'signer_title', width: 100, ellipsis: { tooltip: true } },
  { title: '尺寸', key: 'size', width: 100, render: (r: Signature) => `${r.width}×${r.height}` },
  {
    title: '默认',
    key: 'is_default',
    width: 80,
    render: (r: Signature) => r.is_default
      ? h(NTag, { size: 'small', type: 'success', bordered: false }, { default: () => '✓ 默认' })
      : h(NText, { depth: 3 }, { default: () => '否' }),
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    fixed: 'right' as const,
    render: (row: Signature) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'default',
            label: '设为默认',
            type: 'info',
            showWhen: (r: Signature) => !r.is_default && !!canEdit.value,
            handler: (r: Signature) => handleSetDefaultSig(r.id),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该签名？',
            showWhen: () => !!canEdit.value,
            handler: (r: Signature) => handleDeleteSig(r.id),
          },
        ],
      }),
  },
]

const posColumns = [
  { type: 'selection' as const },
  {
    title: '单据类型',
    key: 'entity_type',
    width: 130,
    render: (r: SignaturePosition) => h(NTag, { size: 'small', type: 'info', bordered: false }, { default: () => ENTITY_TYPE_LABELS[r.entity_type] || r.entity_type }),
  },
  {
    title: '印章',
    key: 'seal',
    width: 80,
    render: (r: SignaturePosition) => r.seal_id
      ? h(NTag, { size: 'small', type: 'error', bordered: false }, { default: () => '🔴 是' })
      : h(NText, { depth: 3 }, { default: () => '—' }),
  },
  {
    title: '签名',
    key: 'sig',
    width: 80,
    render: (r: SignaturePosition) => r.signature_id
      ? h(NTag, { size: 'small', type: 'primary', bordered: false }, { default: () => '✍️ 是' })
      : h(NText, { depth: 3 }, { default: () => '—' }),
  },
  { title: '位置', key: 'position', width: 120, render: (r: SignaturePosition) => `(${r.position_x}, ${r.position_y})` },
  { title: '页码', key: 'page_number', width: 70 },
  { title: '顺序', key: 'sequence', width: 70 },
  {
    title: '启用',
    key: 'is_enabled',
    width: 80,
    render: (r: SignaturePosition) => r.is_enabled
      ? h(NTag, { size: 'small', type: 'success', bordered: false }, { default: () => '✓ 启用' })
      : h(NTag, { size: 'small', type: 'default', bordered: false }, { default: () => '已禁用' }),
  },
  {
    title: '操作',
    key: 'actions',
    width: 120,
    fixed: 'right' as const,
    render: (row: SignaturePosition) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该配置？',
            showWhen: () => !!canEdit.value,
            handler: (r: SignaturePosition) => handleDeletePos(r.id),
          },
        ],
      }),
  },
]

const entityTypeOptions = Object.entries(ENTITY_TYPE_LABELS).map(([value, label]) => ({ label, value }))
const sealTypeOptions = Object.entries(SEAL_TYPE_LABELS).map(([value, label]) => ({ label, value }))

// Seal handlers
function openSealCreate() {
  editingSeal.value = {}
  sealForm.value = {
    seal_name: '',
    seal_type: 'company',
    is_default: false,
    width: 100,
    height: 100,
    position_x: 500,
    position_y: 700,
    rotation: 0,
    opacity: 1,
  }
  sealImageFile.value = null
  showSealModal.value = true
}

async function handleSealSubmit() {
  if (!sealForm.value.seal_name) return message.warning('请填写印章名称')
  if (!editingSeal.value.id && !sealImageFile.value) return message.warning('请上传印章图标')

  const fd = new FormData()
  fd.append('seal_name', sealForm.value.seal_name)
  fd.append('seal_type', sealForm.value.seal_type)
  fd.append('is_default', String(sealForm.value.is_default))
  fd.append('width', String(sealForm.value.width))
  fd.append('height', String(sealForm.value.height))
  fd.append('position_x', String(sealForm.value.position_x))
  fd.append('position_y', String(sealForm.value.position_y))
  fd.append('rotation', String(sealForm.value.rotation))
  fd.append('opacity', String(sealForm.value.opacity))
  if (sealImageFile.value) {
    fd.append('image', sealImageFile.value)
  }

  try {
    await createSeal(fd)
    message.success('已保存')
    showSealModal.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function handleDeleteSeal(id: string) {
  try {
    await deleteSeal(id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleSealBatchDelete() {
  await sealBatchDelete(async (id) => {
    await deleteSeal(id as string)
  }, '已删除选中印章')
  load()
}

async function handleSetDefaultSeal(id: string) {
  try {
    await setDefaultSeal(id)
    message.success('已设为默认')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  }
}

// Signature handlers
function openSigCreate() {
  sigForm.value = {
    signature_name: '',
    signer_name: '',
    signer_title: '',
    signer_id: '',
    is_default: false,
    width: 150,
    height: 60,
    position_x: 50,
    position_y: 700,
  }
  sigImageFile.value = null
  showSigModal.value = true
}

async function handleSigSubmit() {
  if (!sigForm.value.signature_name || !sigForm.value.signer_name) {
    return message.warning('请填写签名名称和签署人')
  }
  if (!sigImageFile.value) return message.warning('请上传签名图标')

  const fd = new FormData()
  fd.append('signature_name', sigForm.value.signature_name)
  fd.append('signer_name', sigForm.value.signer_name)
  fd.append('signer_title', sigForm.value.signer_title)
  fd.append('signer_id', sigForm.value.signer_id)
  fd.append('is_default', String(sigForm.value.is_default))
  fd.append('width', String(sigForm.value.width))
  fd.append('height', String(sigForm.value.height))
  fd.append('position_x', String(sigForm.value.position_x))
  fd.append('position_y', String(sigForm.value.position_y))
  if (sigImageFile.value) {
    fd.append('image', sigImageFile.value)
  }

  try {
    await createSignature(fd)
    message.success('已保存')
    showSigModal.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function handleDeleteSig(id: string) {
  try {
    await deleteSignature(id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleSigBatchDelete() {
  await sigBatchDelete(async (id) => {
    await deleteSignature(id as string)
  }, '已删除选中签名')
  load()
}

async function handleSetDefaultSig(id: string) {
  try {
    await setDefaultSignature(id)
    message.success('已设为默认')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  }
}

// Position handlers
function openPosCreate() {
  posForm.value = {
    entity_type: 'quality_report',
    document_type: 'report',
    seal_id: null,
    signature_id: null,
    position_x: 500,
    position_y: 700,
    page_number: 1,
    sequence: 0,
    is_enabled: true,
  }
  showPosModal.value = true
}

// ============ 可视化画布 ============
const docCanvasRef = ref<HTMLElement | null>(null)

const stampVisible = computed(() => !!(posForm.value.seal_id || posForm.value.signature_id))

const stampStyle = computed(() => ({
  position: 'absolute' as const,
  left: `${posForm.value.position_x}px`,
  top: `${posForm.value.position_y}px`,
  width: '100px',
  height: '60px',
  cursor: 'move',
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
  background: posForm.value.seal_id ? 'var(--color-error-light, rgba(245, 63, 63, 0.12))' : 'var(--color-primary-light, rgba(22, 93, 255, 0.10))',
  border: `2px dashed ${posForm.value.seal_id ? 'var(--color-error, #f53f3f)' : 'var(--color-primary, #165dff)'}`,
  borderRadius: 'var(--radius-sm, 4px)',
  fontSize: '13px',
  fontWeight: 600,
  color: posForm.value.seal_id ? 'var(--color-error, #f53f3f)' : 'var(--color-primary, #165dff)',
  zIndex: 10,
  userSelect: 'none' as const,
  transition: 'box-shadow 0.2s ease',
}))

const docPreviewTitle = computed(() => {
  const m: Record<string, string> = {
    quality_report: '质量检验报告',
    purchase_order: '采购订单',
    sales_contract: '销售合同',
    shipment: '发货单',
    acceptance: '验收单',
    invoice: '发票',
  }
  return m[posForm.value.entity_type] || '报告文档'
})

function onEntityTypeChange() {
  posForm.value.position_x = 380
  posForm.value.position_y = 620
  posForm.value.page_number = 1
}

function onCanvasClick(e: MouseEvent) {
  const canvas = docCanvasRef.value
  if (!canvas || e.target !== canvas) return
  const rect = canvas.getBoundingClientRect()
  posForm.value.position_x = Math.max(0, Math.round(e.clientX - rect.left - 50))
  posForm.value.position_y = Math.max(0, Math.round(e.clientY - rect.top - 30))
}

let isDragging = false
let dragOffsetX = 0
let dragOffsetY = 0
function onStampMouseDown(e: MouseEvent) {
  isDragging = true
  const stampEl = e.currentTarget as HTMLElement
  const rect = stampEl.getBoundingClientRect()
  dragOffsetX = e.clientX - rect.left
  dragOffsetY = e.clientY - rect.top
  e.preventDefault()
}

function onCanvasMouseMove(e: MouseEvent) {
  if (!isDragging) return
  const canvas = docCanvasRef.value
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  posForm.value.position_x = Math.max(0, Math.round(e.clientX - rect.left - dragOffsetX))
  posForm.value.position_y = Math.max(0, Math.round(e.clientY - rect.top - dragOffsetY))
}

function onCanvasMouseUp() {
  isDragging = false
}

function onCanvasMouseDown(_e: MouseEvent) {
  // placeholder
}

async function handlePosSubmit() {
  if (!posForm.value.seal_id && !posForm.value.signature_id) {
    return message.warning('请选择印章或签名')
  }
  try {
    await upsertPosition({
      entity_type: posForm.value.entity_type,
      document_type: posForm.value.document_type,
      seal_id: posForm.value.seal_id || undefined,
      signature_id: posForm.value.signature_id || undefined,
      position_x: posForm.value.position_x,
      position_y: posForm.value.position_y,
      page_number: posForm.value.page_number,
      sequence: posForm.value.sequence,
      is_enabled: posForm.value.is_enabled,
    })
    message.success('已保存')
    showPosModal.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function handleDeletePos(id: string) {
  try {
    await deletePosition(id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handlePosBatchDelete() {
  await posBatchDelete(async (id) => {
    await deletePosition(id as string)
  }, '已删除选中配置')
  load()
}

const sealOptions = computed(() => seals.value.map(s => ({ label: s.seal_name, value: s.id })))
const sigOptions = computed(() => signatures.value.map(s => ({ label: s.signature_name, value: s.id })))

onMounted(load)
</script>

<template>
  <div class="page signature-manage-page">
    <header class="page-header page-header--top">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">
          <template #icon>
            <span style="font-size: 16px">←</span>
          </template>
          返回
        </NButton>
        <h2>✍️ 电子签章管理</h2>
        <p class="subtitle">管理电子印章、手写签名及各类单据的签章位置可视化配置</p>
      </div>
      <NSpace :wrap="true" class="page-actions">
        <NButton @click="router.push({ name: 'custom-templates' })" quaternary>
          <template #icon>📄</template>
          报告模板
        </NButton>
        <NButton @click="router.push({ name: 'template-samples' })" quaternary>
          <template #icon>📋</template>
          模板样例
        </NButton>
        <NButton @click="router.push({ name: 'template-data-sources' })" quaternary>
          <template #icon>📊</template>
          数据源
        </NButton>
      </NSpace>
    </header>

    <!-- KPI 统计卡片区域 -->
    <NGrid :cols="1" :x-gap="12" :y-gap="12" responsive="screen" :item-responsive="true" class="kpi-grid">
      <NGi span="1 m:1 l:1 xl:1">
        <NGrid :cols="3" :x-gap="12" :y-gap="12" responsive="screen" :item-responsive="true">
          <NGi span="1 s:1 m:1 l:1">
            <NCard class="glass-card kpi-card" :bordered="false" hoverable>
              <div class="kpi-card-inner">
                <div class="kpi-icon" style="background: linear-gradient(135deg, #F53F3F 0%, #F76560 100%)">🔴</div>
                <div class="kpi-content">
                  <div class="kpi-label">印章总数</div>
                  <div class="kpi-value" style="color: var(--color-error, #f53f3f)">{{ sealCount }}</div>
                  <div class="kpi-sub">
                    <NTag v-if="defaultSealCount" size="tiny" type="success" :bordered="false">{{ defaultSealCount }} 个默认</NTag>
                  </div>
                </div>
              </div>
            </NCard>
          </NGi>
          <NGi span="1 s:1 m:1 l:1">
            <NCard class="glass-card kpi-card" :bordered="false" hoverable>
              <div class="kpi-card-inner">
                <div class="kpi-icon" style="background: linear-gradient(135deg, #165DFF 0%, #4080FF 100%)">✍️</div>
                <div class="kpi-content">
                  <div class="kpi-label">签名总数</div>
                  <div class="kpi-value" style="color: var(--color-primary, #165dff)">{{ signatureCount }}</div>
                  <div class="kpi-sub">
                    <NTag v-if="defaultSigCount" size="tiny" type="success" :bordered="false">{{ defaultSigCount }} 个默认</NTag>
                  </div>
                </div>
              </div>
            </NCard>
          </NGi>
          <NGi span="1 s:1 m:1 l:1">
            <NCard class="glass-card kpi-card" :bordered="false" hoverable>
              <div class="kpi-card-inner">
                <div class="kpi-icon" style="background: linear-gradient(135deg, #00B42A 0%, #23C343 100%)">📍</div>
                <div class="kpi-content">
                  <div class="kpi-label">位置配置</div>
                  <div class="kpi-value" style="color: var(--color-success, #00b42a)">{{ positionCount }}</div>
                  <div class="kpi-sub">
                    <NTag v-if="enabledPosCount" size="tiny" type="success" :bordered="false">{{ enabledPosCount }} 个启用</NTag>
                  </div>
                </div>
              </div>
            </NCard>
          </NGi>
        </NGrid>
      </NGi>
    </NGrid>

    <NTabs type="line" animated class="signature-tabs">
      <!-- 印章管理 -->
      <NTabPane name="seals" tab="印章管理">
        <NCard class="glass-card table-wrap" :bordered="false">
          <template #header>
            <div class="tab-header">
              <span class="tab-title">🔴 印章列表</span>
              <span class="tab-hint">管理公司公章、个人章、部门章等电子印章</span>
            </div>
          </template>
          <template #header-extra>
            <NButton v-if="canEdit" type="primary" @click="openSealCreate">
              <template #icon>
                <span>＋</span>
              </template>
              新建印章
            </NButton>
          </template>
          <div v-if="sealHasSelection" class="batch-toolbar">
            <span class="batch-info">已选 <strong>{{ sealSelectedCount }}</strong> 项</span>
            <NPopconfirm v-if="canEdit" @positive-click="handleSealBatchDelete">
              <template #trigger>
                <NButton type="error" ghost size="small">批量删除</NButton>
              </template>
              确认删除选中的印章？
            </NPopconfirm>
          </div>
          <NDataTable
            :columns="sealColumns"
            :data="seals"
            :loading="loading"
            :bordered="false"
            striped
            :checked-row-keys="sealCheckedKeys"
            @update:checked-row-keys="handleSealCheck"
            :row-key="getSealRowKey"
            :pagination="false"
            size="small"
            :row-class-name="() => 'signature-table-row'"
          />
        </NCard>
      </NTabPane>

      <!-- 签名管理 -->
      <NTabPane name="signatures" tab="签名管理">
        <NCard class="glass-card table-wrap" :bordered="false">
          <template #header>
            <div class="tab-header">
              <span class="tab-title">✍️ 签名列表</span>
              <span class="tab-hint">管理各岗位人员手写签名图片配置</span>
            </div>
          </template>
          <template #header-extra>
            <NButton v-if="canEdit" type="primary" @click="openSigCreate">
              <template #icon>
                <span>＋</span>
              </template>
              新建签名
            </NButton>
          </template>
          <div v-if="sigHasSelection" class="batch-toolbar">
            <span class="batch-info">已选 <strong>{{ sigSelectedCount }}</strong> 项</span>
            <NPopconfirm v-if="canEdit" @positive-click="handleSigBatchDelete">
              <template #trigger>
                <NButton type="error" ghost size="small">批量删除</NButton>
              </template>
              确认删除选中的签名？
            </NPopconfirm>
          </div>
          <NDataTable
            :columns="sigColumns"
            :data="signatures"
            :loading="loading"
            :bordered="false"
            striped
            :checked-row-keys="sigCheckedKeys"
            @update:checked-row-keys="handleSigCheck"
            :row-key="getSigRowKey"
            :pagination="false"
            size="small"
            :row-class-name="() => 'signature-table-row'"
          />
        </NCard>
      </NTabPane>

      <!-- 签章位置 -->
      <NTabPane name="positions" tab="签章位置">
        <NCard class="glass-card table-wrap" :bordered="false">
          <template #header>
            <div class="tab-header">
              <span class="tab-title">📍 位置配置</span>
              <span class="tab-hint">为各类单据配置印章和签名的加盖位置</span>
            </div>
          </template>
          <template #header-extra>
            <NButton v-if="canEdit" type="primary" @click="openPosCreate">
              <template #icon>
                <span>＋</span>
              </template>
              添加位置
            </NButton>
          </template>
          <div v-if="posHasSelection" class="batch-toolbar">
            <span class="batch-info">已选 <strong>{{ posSelectedCount }}</strong> 项</span>
            <NPopconfirm v-if="canEdit" @positive-click="handlePosBatchDelete">
              <template #trigger>
                <NButton type="error" ghost size="small">批量删除</NButton>
              </template>
              确认删除选中的配置？
            </NPopconfirm>
          </div>
          <NDataTable
            :columns="posColumns"
            :data="positions"
            :loading="loading"
            :bordered="false"
            striped
            :checked-row-keys="posCheckedKeys"
            @update:checked-row-keys="handlePosCheck"
            :row-key="getPosRowKey"
            :pagination="false"
            size="small"
            :row-class-name="() => 'signature-table-row'"
          />
        </NCard>
      </NTabPane>
    </NTabs>

    <!-- Seal Modal -->
    <NModal v-model:show="showSealModal" preset="card" title="新建印章" class="signature-modal" :style="{ maxWidth: '560px' }">
      <NForm label-placement="left" :label-width="100" class="signature-form">
        <div class="form-section">
          <div class="form-section-title">基本信息</div>
          <NFormItem label="印章名称" required>
            <NInput v-model:value="sealForm.seal_name" placeholder="如：公司公章" size="medium" />
          </NFormItem>
          <NFormItem label="印章类型">
            <NSelect v-model:value="sealForm.seal_type" :options="sealTypeOptions" size="medium" />
          </NFormItem>
          <NFormItem label="设为默认">
            <NSwitch v-model:value="sealForm.is_default" />
            <NText depth="3" style="margin-left: 12px; font-size: 12px">默认印章将优先用于单据签章</NText>
          </NFormItem>
        </div>

        <NDivider style="margin: 16px 0" />

        <div class="form-section">
          <div class="form-section-title">尺寸与位置</div>
          <NGrid :cols="2" :x-gap="16">
            <NGi>
              <NFormItem label="宽度(px)">
                <NInputNumber v-model:value="sealForm.width" :min="10" :max="500" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="高度(px)">
                <NInputNumber v-model:value="sealForm.height" :min="10" :max="500" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="X偏移">
                <NInputNumber v-model:value="sealForm.position_x" :min="0" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="Y偏移">
                <NInputNumber v-model:value="sealForm.position_y" :min="0" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="旋转角度">
                <NInputNumber v-model:value="sealForm.rotation" :min="-180" :max="180" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="透明度">
                <NInputNumber v-model:value="sealForm.opacity" :min="0" :max="1" :step="0.1" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
          </NGrid>
        </div>

        <NDivider style="margin: 16px 0" />

        <div class="form-section">
          <NFormItem label="印章图片" required>
            <div class="upload-area">
              <NUpload
                accept="image/png"
                :max-file-size="2097152"
                :show-file-list="false"
                @change="(f: any) => { sealImageFile = f.file.file || null }"
              >
                <NButton ghost size="medium">
                  <template #icon>
                    <span>📁</span>
                  </template>
                  选择PNG图片
                </NButton>
              </NUpload>
              <NText depth="3" class="upload-hint">建议尺寸 200×200px，透明背景效果最佳</NText>
            </div>
          </NFormItem>
        </div>
      </NForm>
      <template #footer>
        <NSpace justify="end" :size="12">
          <NButton size="medium" @click="showSealModal = false">取消</NButton>
          <NButton type="primary" size="medium" @click="handleSealSubmit">
            <template #icon>
              <span>✓</span>
            </template>
            保存印章
          </NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- Signature Modal -->
    <NModal v-model:show="showSigModal" preset="card" title="新建签名" class="signature-modal" :style="{ maxWidth: '560px' }">
      <NForm label-placement="left" :label-width="100" class="signature-form">
        <div class="form-section">
          <div class="form-section-title">基本信息</div>
          <NFormItem label="签名名称" required>
            <NInput v-model:value="sigForm.signature_name" placeholder="如：质量负责人签名" size="medium" />
          </NFormItem>
          <NFormItem label="签署人" required>
            <NInput v-model:value="sigForm.signer_name" placeholder="如：张三" size="medium" />
          </NFormItem>
          <NFormItem label="职位">
            <NInput v-model:value="sigForm.signer_title" placeholder="如：质量主管" size="medium" />
          </NFormItem>
          <NFormItem label="工号/ID">
            <NInput v-model:value="sigForm.signer_id" placeholder="员工编号或身份证号" size="medium" />
          </NFormItem>
          <NFormItem label="设为默认">
            <NSwitch v-model:value="sigForm.is_default" />
            <NText depth="3" style="margin-left: 12px; font-size: 12px">默认签名将优先用于单据签章</NText>
          </NFormItem>
        </div>

        <NDivider style="margin: 16px 0" />

        <div class="form-section">
          <div class="form-section-title">尺寸与位置</div>
          <NGrid :cols="2" :x-gap="16">
            <NGi>
              <NFormItem label="宽度(px)">
                <NInputNumber v-model:value="sigForm.width" :min="10" :max="500" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="高度(px)">
                <NInputNumber v-model:value="sigForm.height" :min="10" :max="200" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="X偏移">
                <NInputNumber v-model:value="sigForm.position_x" :min="0" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="Y偏移">
                <NInputNumber v-model:value="sigForm.position_y" :min="0" size="medium" style="width: 100%" />
              </NFormItem>
            </NGi>
          </NGrid>
        </div>

        <NDivider style="margin: 16px 0" />

        <div class="form-section">
          <NFormItem label="签名图片" required>
            <div class="upload-area">
              <NUpload
                accept="image/png"
                :max-file-size="1048576"
                :show-file-list="false"
                @change="(f: any) => { sigImageFile = f.file.file || null }"
              >
                <NButton ghost size="medium">
                  <template #icon>
                    <span>📁</span>
                  </template>
                  选择PNG图片
                </NButton>
              </NUpload>
              <NText depth="3" class="upload-hint">建议尺寸 300×120px，透明背景手写签名</NText>
            </div>
          </NFormItem>
        </div>
      </NForm>
      <template #footer>
        <NSpace justify="end" :size="12">
          <NButton size="medium" @click="showSigModal = false">取消</NButton>
          <NButton type="primary" size="medium" @click="handleSigSubmit">
            <template #icon>
              <span>✓</span>
            </template>
            保存签名
          </NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- Position Modal -->
    <NModal v-model:show="showPosModal" preset="card" title="签章位置配置" class="signature-modal signature-modal--wide" :style="{ maxWidth: '920px' }">
      <template #header-extra>
        <NTag type="info" size="small" :bordered="false">可视化拖放定位</NTag>
      </template>
      <NForm label-placement="left" :label-width="100" class="signature-form">
        <div class="form-section">
          <div class="form-section-title">配置信息</div>
          <NFormItem label="单据类型" required>
            <NSelect v-model:value="posForm.entity_type" :options="entityTypeOptions" @update:value="onEntityTypeChange" size="medium" />
          </NFormItem>
          <NGrid :cols="2" :x-gap="16">
            <NGi>
              <NFormItem label="印章">
                <NSelect v-model:value="posForm.seal_id" :options="sealOptions" clearable placeholder="不选择则不使用印章" size="medium" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="签名">
                <NSelect v-model:value="posForm.signature_id" :options="sigOptions" clearable placeholder="不选择则不使用签名" size="medium" />
              </NFormItem>
            </NGi>
          </NGrid>
        </div>

        <NDivider style="margin: 16px 0">
          <span style="font-size: 13px">可视化定位（点击画布放置或拖放调整）</span>
        </NDivider>

        <div class="canvas-wrap">
          <div
            class="doc-canvas"
            ref="docCanvasRef"
            @click="onCanvasClick"
            @mousedown="onCanvasMouseDown"
            @mousemove="onCanvasMouseMove"
            @mouseup="onCanvasMouseUp"
            @mouseleave="onCanvasMouseUp"
          >
            <div class="doc-page">
              <div class="doc-page-header">文档预览</div>
              <h3 class="doc-page-title">{{ docPreviewTitle }}</h3>
              <div class="doc-page-content">
                <p>本报告为示例文档，用于可视化签章位置演示。实际渲染时将由后端根据 layout_config 动态生成。</p>
                <p class="doc-meta">编号：{{ posForm.entity_type }}-2026-001</p>
                <p class="doc-meta">审核：张三</p>
                <p class="doc-meta">日期：2026-06-21</p>
                <p class="doc-hint">（在文档空白处单击即可放置印章签名，或拖放以调整位置）</p>
              </div>
              <div class="doc-page-footer">1 / {{ posForm.page_number }}</div>
            </div>
            <div
              v-if="stampVisible"
              class="draggable-stamp"
              :style="stampStyle"
              @mousedown.stop="onStampMouseDown"
            >
              <div v-if="posForm.seal_id" class="stamp-seal" :title="`印章 ${posForm.seal_id}`">🔴 印章</div>
              <div v-else-if="posForm.signature_id" class="stamp-sig" :title="`签名 ${posForm.signature_id}`">✍️ 签名</div>
              <div v-else class="stamp-empty">📍</div>
            </div>
          </div>
          <div class="canvas-form-panel">
            <div class="canvas-form-section">
              <div class="canvas-form-title">坐标参数</div>
              <NFormItem label="X偏移(px)">
                <NInputNumber v-model:value="posForm.position_x" :min="0" :max="500" size="small" style="width: 100%" />
              </NFormItem>
              <NFormItem label="Y偏移(px)">
                <NInputNumber v-model:value="posForm.position_y" :min="0" :max="708" size="small" style="width: 100%" />
              </NFormItem>
            </div>
            <div class="canvas-form-section">
              <div class="canvas-form-title">其他设置</div>
              <NFormItem label="页码">
                <NInputNumber v-model:value="posForm.page_number" :min="1" size="small" style="width: 100%" />
              </NFormItem>
              <NFormItem label="顺序">
                <NInputNumber v-model:value="posForm.sequence" :min="0" size="small" style="width: 100%" />
              </NFormItem>
              <NFormItem label="启用">
                <NSwitch v-model:value="posForm.is_enabled" />
              </NFormItem>
            </div>
            <NAlert type="info" :show-icon="true" class="canvas-tip">
              <template #header>操作提示</template>
              单击画布放置签章，或拖动已有签章调整位置。坐标会自动同步到表单。
            </NAlert>
          </div>
        </div>
      </NForm>
      <template #footer>
        <NSpace justify="end" :size="12">
          <NButton size="medium" @click="showPosModal = false">取消</NButton>
          <NButton type="primary" size="medium" @click="handlePosSubmit">
            <template #icon>
              <span>✓</span>
            </template>
            保存配置
          </NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.signature-manage-page {
  max-width: 1400px;
  padding-bottom: var(--space-xl, 32px);
}

/* KPI 卡片样式 */
.kpi-grid {
  margin-bottom: var(--space-md, 20px);
}

.kpi-card {
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  cursor: default;
}

.kpi-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
}

.kpi-card-inner {
  display: flex;
  align-items: center;
  gap: 16px;
}

.kpi-icon {
  width: 52px;
  height: 52px;
  border-radius: var(--radius-md, 12px);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  flex-shrink: 0;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.kpi-content {
  flex: 1;
  min-width: 0;
}

.kpi-label {
  font-size: var(--font-size-sm, 13px);
  color: var(--text-secondary, #6b7280);
  margin-bottom: 4px;
}

.kpi-value {
  font-size: clamp(24px, 4vw, 32px);
  font-weight: 700;
  line-height: 1.2;
  margin-bottom: 4px;
}

.kpi-sub {
  display: flex;
  align-items: center;
  gap: 6px;
}

/* Tabs 样式优化 */
.signature-tabs {
  margin-top: var(--space-sm, 8px);
}

.tab-header {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.tab-title {
  font-weight: 600;
  font-size: var(--font-size-base, 14px);
  color: var(--text-primary, #111827);
}

.tab-hint {
  font-size: var(--font-size-sm, 12px);
  color: var(--text-secondary, #6b7280);
}

/* 批量操作工具栏 */
.batch-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  margin-bottom: 12px;
  background: var(--color-bg-hover, rgba(0, 0, 0, 0.04));
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: var(--radius-sm, 6px);
}

.batch-info {
  font-size: var(--font-size-sm, 13px);
  color: var(--text-secondary, #6b7280);
}

.batch-info strong {
  color: var(--color-primary, #165dff);
  font-weight: 600;
}

/* 表格行hover效果 */
:deep(.signature-table-row) {
  transition: background 0.15s ease;
}

:deep(.signature-table-row:hover) {
  background: var(--color-bg-hover, rgba(0, 0, 0, 0.04)) !important;
}

:deep(.signature-table-row:hover td) {
  background: transparent !important;
}

/* 表单弹窗优化 */
.signature-modal :deep(.n-card) {
  border-radius: var(--radius-lg, 12px);
}

.signature-form {
  max-height: 70vh;
  overflow-y: auto;
  padding-right: 4px;
}

.signature-form::-webkit-scrollbar {
  width: 6px;
}

.signature-form::-webkit-scrollbar-track {
  background: transparent;
}

.signature-form::-webkit-scrollbar-thumb {
  background: var(--border-color, #e5e7eb);
  border-radius: 3px;
}

.form-section {
  margin-bottom: 4px;
}

.form-section-title {
  font-size: var(--font-size-sm, 13px);
  font-weight: 600;
  color: var(--text-secondary, #6b7280);
  margin-bottom: 12px;
  padding-left: 4px;
  border-left: 3px solid var(--color-primary, #165dff);
}

.upload-area {
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: flex-start;
}

.upload-hint {
  font-size: 12px;
}

/* 可视化画布样式 */
.canvas-wrap {
  display: flex;
  gap: 20px;
  align-items: flex-start;
  flex-wrap: wrap;
}

.doc-canvas {
  position: relative;
  width: 500px;
  height: 708px;
  background: var(--color-bg-elevated, #fff);
  border: 1px solid var(--border-color, #dcdfe6);
  border-radius: var(--radius-md, 8px);
  box-shadow: var(--color-card-shadow, 0 4px 16px rgba(0, 0, 0, 0.08));
  overflow: hidden;
  cursor: crosshair;
  flex-shrink: 0;
  transition: box-shadow 0.2s ease;
}

.doc-canvas:hover {
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.doc-page {
  padding: 36px 44px;
  height: 100%;
  display: flex;
  flex-direction: column;
  color: var(--text-primary, #1d2129);
  box-sizing: border-box;
}

.doc-page-header {
  text-align: center;
  font-size: 11px;
  color: var(--text-secondary, #86909c);
  border-bottom: 1px solid var(--border-color-light, #f0f0f0);
  padding-bottom: 8px;
}

.doc-page-title {
  text-align: center;
  margin: 18px 0 14px;
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary, #1d2129);
}

.doc-page-content {
  font-size: 11px;
  line-height: 1.9;
  color: var(--text-secondary, #4e5969);
  flex: 1;
}

.doc-page-content p {
  margin: 0 0 6px;
}

.doc-meta {
  color: var(--text-secondary, #4e5969);
}

.doc-hint {
  margin-top: 24px !important;
  color: var(--text-secondary, #c0c4cc) !important;
  font-style: italic;
}

.doc-page-footer {
  text-align: center;
  font-size: 10px;
  color: var(--text-secondary, #c0c4cc);
  border-top: 1px solid var(--border-color-light, #f0f0f0);
  padding-top: 8px;
}

.draggable-stamp {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.draggable-stamp:hover {
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.2);
  transform: scale(1.02);
}

.stamp-seal,
.stamp-sig {
  display: flex;
  align-items: center;
  gap: 4px;
}

.canvas-form-panel {
  flex: 1;
  min-width: 220px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.canvas-form-section {
  padding: 14px;
  background: var(--color-bg-hover, rgba(0, 0, 0, 0.02));
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: var(--radius-md, 8px);
}

.canvas-form-title {
  font-size: var(--font-size-sm, 13px);
  font-weight: 600;
  color: var(--text-primary, #111827);
  margin-bottom: 12px;
}

.canvas-tip {
  margin-top: auto;
}

/* 返回按钮优化 */
.page-back {
  font-weight: 500;
}

/* 响应式适配 */
@media (max-width: 1024px) {
  .canvas-wrap {
    flex-direction: column;
  }

  .doc-canvas {
    width: 100%;
    max-width: 500px;
  }

  .canvas-form-panel {
    width: 100%;
  }
}

@media (max-width: 768px) {
  .kpi-card-inner {
    flex-direction: column;
    text-align: center;
  }

  .kpi-icon {
    width: 48px;
    height: 48px;
    font-size: 22px;
  }

  .doc-canvas {
    height: 500px;
    transform-origin: top left;
  }
}
</style>
