<template>
  <div class="bom-studio-page">
    <BomStudioShell
      mode="fullscreen"
      :show-project-selector="true"
      @select-bom="onShellSelectBom"
      @decompose="onShellDecompose"
      @save="onShellSave"
      @validate="onShellValidate"
      @undo="onShellUndo"
      @redo="onShellRedo"
      @back="goBack"
    />

    <div v-if="loading" class="bom-studio-loader">
      <div class="loader-spinner"></div>
      <p>BOM Studio 正在加载...</p>
    </div>

    <div v-else-if="initError" class="bom-studio-error">
      <div class="error-icon-wrap">
        <NIcon :size="48" color="#ef4444"><IconAlertTriangle /></NIcon>
      </div>
      <h3>加载失败</h3>
      <p>{{ initError }}</p>
      <button class="btn-retry" @click="initializeStudio">
        <NIcon :size="14" style="margin-right:6px"><IconRefreshCw /></NIcon>
        重试
      </button>
    </div>

    <div v-if="decomposeModal" class="decompose-modal-mask" @click.self="closeDecomposeModal">
      <div class="decompose-modal">
        <h3>拆解 BOM</h3>
        <p class="decompose-hint">
          父 BOM：<strong>{{ decomposeModal.parentBom.bom_no }}</strong> v{{ decomposeModal.parentBom.version }}
        </p>
        <p class="decompose-hint">目标层级：<strong>{{ decomposeModal.targetLevel === 'batch' ? '批次级 BOM' : '产品级 BOM' }}</strong></p>
        <div class="form-row">
          <label>新 BOM 编号：</label>
          <input v-model="decomposeModal.bomNo" placeholder="例如：BOM-PROD-001-B01" />
        </div>
        <div class="form-row">
          <label>版本号：</label>
          <input v-model="decomposeModal.version" placeholder="例如：1.0" />
        </div>
        <div class="form-row" v-if="decomposeModal.targetLevel === 'batch'">
          <label>关联批次：</label>
          <select v-model="decomposeModal.batchId">
            <option value="">— 请选择批次 —</option>
            <option v-for="b in batchOptions" :key="b.id" :value="b.id">{{ b.code }} · {{ b.name }}</option>
          </select>
        </div>
        <div class="form-row" v-if="decomposeModal.targetLevel === 'product'">
          <label>关联产品：</label>
          <select v-model="decomposeModal.productId">
            <option value="">— 请选择产品 —</option>
            <option v-for="p in productOptions" :key="p.id" :value="p.id">{{ p.code }} · {{ p.name }}</option>
          </select>
        </div>
        <div class="form-row">
          <label>备注：</label>
          <input v-model="decomposeModal.remark" placeholder="拆解原因/备注" />
        </div>
        <div v-if="decomposeError" class="decompose-error">
          <NIcon :size="14" style="margin-right:6px"><IconXCircle /></NIcon>
          {{ decomposeError }}
        </div>
        <div class="form-actions">
          <button class="btn-cancel" @click="closeDecomposeModal">取消</button>
          <button class="btn-confirm" :disabled="!canDecompose || decomposeSubmitting" @click="confirmDecompose">
            {{ decomposeSubmitting ? '拆解中…' : '确认拆解' }}
          </button>
        </div>
      </div>
    </div>

    <OperationPasswordDialog
      v-model:show="opPasswordShow"
      :mode="opPasswordMode"
      :action-label="opPasswordAction"
      @success="onOpPasswordSuccess"
      @cancel="onOpPasswordCancel"
    />

    <ScopePasswordModal @verified="onScopePasswordVerified" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NIcon, useMessage } from 'naive-ui'
import { useBomStudio } from '@/composables/useBomStudio'
import { useBomStudioStore, type BomScope, type ProjectBOMNode } from '@/stores/bomStudio'
import { bomScopeAPI } from '@/api/bom-scope'
import { bomSafetyApi } from '@/api/bom-safety'
import OperationPasswordDialog from '@/components/OperationPasswordDialog.vue'
import BomStudioShell from '@/views/bom/components/studio/BomStudioShell.vue'
import ScopePasswordModal from '@/views/bom/components/studio/components/ScopePasswordModal.vue'

const IconAlertTriangle = () => h('svg', { viewBox: '0 0 24 24', width: 48, height: 48, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z' }),
  h('line', { x1: '12', y1: '9', x2: '12', y2: '13' }),
  h('line', { x1: '12', y1: '17', x2: '12.01', y2: '17' }),
])

const IconRefreshCw = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '23 4 23 10 17 10' }),
  h('path', { d: 'M20.49 15a9 9 0 1 1-2.12-9.36L23 10' }),
])

const IconXCircle = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '12', r: '10' }),
  h('line', { x1: '15', y1: '9', x2: '9', y2: '15' }),
  h('line', { x1: '9', y1: '9', x2: '15', y2: '15' }),
])

const route = useRoute()
const router = useRouter()
const bomStore = useBomStudioStore()
const message = useMessage()

const opPasswordShow = ref(false)
const opPasswordMode = ref<'verify' | 'setup'>('verify')
const opPasswordAction = ref('')
let pendingOpPasswordResolve: ((pwd: string | null) => void) | null = null

function requireOperationPassword(actionLabel: string): Promise<string | null> {
  return new Promise((resolve) => {
    pendingOpPasswordResolve = resolve
    opPasswordAction.value = actionLabel
    opPasswordMode.value = 'verify'
    opPasswordShow.value = true
  })
}
function onOpPasswordSuccess(pwd: string) {
  if (pendingOpPasswordResolve) {
    pendingOpPasswordResolve(pwd)
    pendingOpPasswordResolve = null
  }
}
function onOpPasswordCancel() {
  if (pendingOpPasswordResolve) {
    pendingOpPasswordResolve(null)
    pendingOpPasswordResolve = null
  }
}

const {
  loading, dirty,
  currentProjectId,
  decomposeProjectToBatch, decomposeBatchToProduct, initProjectContext,
} = useBomStudio({ onNavigate: (r) => router.push(r) })

const initError = ref<string | null>(null)

function onShellSelectBom(_bomId: string, level: BomScope) {
  bomStore.scope = level
}

function onShellDecompose(parentBom: ProjectBOMNode, targetLevel: 'batch' | 'product') {
  openDecomposeModal(parentBom.bom, targetLevel)
}

async function onShellSave() {
  if (!bomStore.currentBomId) {
    message.warning('请先选择 BOM')
    return
  }
  if (!bomStore.sandboxSessionId) {
    message.info('请先通过沙箱指示器进入编辑模式')
    return
  }
  bomStore.requestScopePassword('commit')
}

async function onShellValidate() {
  if (!bomStore.currentBomId) {
    message.warning('请先选择 BOM')
    return
  }
  try {
    const r: any = await bomScopeAPI.validateBOM(bomStore.currentBomId)
    const result = r
    if (result?.valid) {
      message.success('BOM 校验通过')
    } else {
      const errs = result?.errors || result?.issues || []
      message.error(`校验失败：${Array.isArray(errs) ? errs.join('；') : '存在不一致项'}`)
    }
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '校验请求失败')
  }
}

async function onShellUndo() {
  if (!bomStore.currentBomId) {
    message.warning('请先选择 BOM')
    return
  }
  const opPwd = await requireOperationPassword('撤销 BOM 编辑')
  if (!opPwd) return
  try {
    await bomScopeAPI.undoBOMEdit(bomStore.currentBomId, opPwd)
    message.success('已撤销')
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '撤销失败')
  }
}

async function onShellRedo() {
  if (!bomStore.currentBomId) {
    message.warning('请先选择 BOM')
    return
  }
  const opPwd = await requireOperationPassword('重做 BOM 编辑')
  if (!opPwd) return
  try {
    await bomScopeAPI.redoBOMEdit(bomStore.currentBomId, opPwd)
    message.success('已重做')
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '重做失败')
  }
}

async function onScopePasswordVerified(pwd: string) {
  const action = bomStore.scopePasswordModal.action
  bomStore.closeScopePasswordModal()
  try {
    if (action === 'commit') {
      await bomStore.commitSandbox(pwd)
      message.success('沙箱已提交，主库已更新')
    } else if (action === 'rollback' && bomStore.lastOperationId) {
      await bomStore.rollbackOperation(bomStore.lastOperationId, pwd)
      message.success('操作已回滚')
    } else if (action === 'approve' && bomStore.pendingApprovalId) {
      await bomSafetyApi.approveRequest(bomStore.pendingApprovalId, '审批通过', pwd)
      bomStore.pendingApprovalId = null
      await bomStore.loadPendingApprovals()
      message.success('审批已通过')
    }
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '操作失败')
  }
}

interface DecomposeModal {
  parentBom: any
  targetLevel: 'batch' | 'product'
  bomNo: string
  version: string
  batchId: string
  productId: string
  remark: string
}
const decomposeModal = ref<DecomposeModal | null>(null)
const batchOptions = ref<Array<{ id: string; code: string; name: string }>>([])
const productOptions = ref<Array<{ id: string; code: string; name: string }>>([])
const decomposeSubmitting = ref(false)
const decomposeError = ref<string | null>(null)

const canDecompose = computed(() => {
  if (!decomposeModal.value) return false
  const m = decomposeModal.value
  if (!m.bomNo || !m.version) return false
  if (m.targetLevel === 'batch' && !m.batchId) return false
  if (m.targetLevel === 'product' && !m.productId) return false
  return true
})

function openDecomposeModal(parentBom: any, targetLevel: 'batch' | 'product') {
  decomposeError.value = null
  const defaultNo = parentBom.bom_no + '-' + (targetLevel === 'batch' ? 'B' : 'P') + '-001'
  decomposeModal.value = {
    parentBom,
    targetLevel,
    bomNo: defaultNo,
    version: '1.0',
    batchId: '',
    productId: '',
    remark: `从 ${parentBom.bom_no} 拆解`,
  }
  loadBatchOrProductOptions(targetLevel)
}

function closeDecomposeModal() {
  decomposeModal.value = null
  decomposeError.value = null
}

async function loadBatchOrProductOptions(targetLevel: 'batch' | 'product') {
  const token = localStorage.getItem('access_token') || ''
  const projectId = currentProjectId.value || bomStore.currentProjectId
  if (!projectId) {
    batchOptions.value = []
    productOptions.value = []
    return
  }
  try {
    if (targetLevel === 'batch') {
      const res: any = await fetch(`/api/v1/projects/batches?project_id=${projectId}`, {
        headers: { Authorization: 'Bearer ' + token },
      }).then(r => r.json())
      const d = res || res
      batchOptions.value = (d?.items || []).map((b: any) => ({ id: b.id, code: b.lot_no, name: b.project_name || '' }))
    } else {
      const res: any = await fetch(`/api/v1/production/products?project_id=${projectId}&page=1&page_size=200`, {
        headers: { Authorization: 'Bearer ' + token },
      }).then(r => r.json())
      const d = res || res
      productOptions.value = (d?.items || []).map((p: any) => ({ id: p.id, code: p.code, name: p.name }))
    }
  } catch (e) {
    console.warn('[BOM Studio] load options failed:', e)
  }
}

async function confirmDecompose() {
  if (!decomposeModal.value || !canDecompose.value) return
  const opPwd = await requireOperationPassword('拆解 BOM')
  if (!opPwd) return
  decomposeSubmitting.value = true
  decomposeError.value = null
  try {
    const m = decomposeModal.value
    let newBOM: any
    if (m.targetLevel === 'batch') {
      newBOM = await decomposeProjectToBatch({
        project_bom_id: m.parentBom.id,
        batch_id: m.batchId,
        bom_no: m.bomNo,
        version: m.version,
        remark: m.remark,
      }, opPwd)
    } else {
      newBOM = await decomposeBatchToProduct({
        batch_bom_id: m.parentBom.id,
        product_id: m.productId,
        bom_no: m.bomNo,
        version: m.version,
        remark: m.remark,
      }, opPwd)
    }
    const newBomId = newBOM?.id || newBOM?.bom_id
    if (newBomId) {
      bomStore.setViewMode('relation')
    }
    closeDecomposeModal()
    message.success('拆解成功，已切换到关系图视图')
  } catch (e: any) {
    decomposeError.value = e?.response?.data?.message || e?.message || '拆解失败'
  } finally {
    decomposeSubmitting.value = false
  }
}

function goBack() { router.push({ name: 'production-boms' }) }
function handleBeforeUnload(e: BeforeUnloadEvent) { if (dirty.value) { e.preventDefault(); e.returnValue = '' } }

async function initializeStudio() {
  initError.value = null
  loading.value = true
  try {
    await initProjectContext(route.query.projectId as string)
    loading.value = false
  } catch (e: any) {
    loading.value = false
    const errMsg = e?.response?.data?.message || e?.message || '初始化失败，请刷新重试'
    initError.value = errMsg
    message.error(`BOM Studio 初始化失败：${errMsg}`)
  }
}

onMounted(async () => {
  window.addEventListener('beforeunload', handleBeforeUnload)
  await initializeStudio()
})

onBeforeUnmount(() => {
  window.removeEventListener('beforeunload', handleBeforeUnload)
})

watch(() => [route.query.productId, route.query.bomId, route.query.projectId], ([_pid, bid, projId]) => {
  if (projId && projId !== (currentProjectId.value || bomStore.currentProjectId)) {
    bomStore.switchProject(projId as string)
  }
  if (!loading.value && bid) {
    bomStore.selectBOM(bid as string, bomStore.scope)
  }
})
</script>

<style scoped>
.bom-studio-page {
  position: relative;
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  width: 100%;
  height: 100%;
  min-height: 0;
  background: var(--color-bg-base);
  color: var(--text-primary);
  overflow: hidden;
  border-radius: var(--radius-lg);
  box-sizing: border-box;
}

.bom-studio-loader {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 16px;
  background: var(--color-bg-base);
  color: var(--text-secondary);
  font-size: 14px;
  z-index: 20;
}
.loader-spinner {
  width: 32px;
  height: 32px;
  border: 3px solid var(--color-primary-light);
  border-top-color: var(--color-primary);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }

.bom-studio-error {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  background: var(--color-bg-base);
  color: var(--text-primary);
  z-index: 20;
}
.error-icon-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 80px;
  height: 80px;
  border-radius: 50%;
  background: rgba(239, 68, 68, 0.1);
  margin-bottom: 8px;
}
.bom-studio-error h3 { margin: 0; color: var(--color-error); font-size: 18px; }
.bom-studio-error p { margin: 0; font-size: 14px; color: var(--text-secondary); max-width: 400px; text-align: center; }
.btn-retry {
  margin-top: 12px;
  padding: 10px 28px;
  border-radius: 8px;
  border: none;
  background: linear-gradient(135deg, #3b82f6, #2563eb);
  color: #fff;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  box-shadow: 0 4px 12px rgba(59, 130, 246, 0.3);
}
.btn-retry:hover { background: linear-gradient(135deg, #2563eb, #1d4ed8); transform: translateY(-1px); box-shadow: 0 6px 16px rgba(59, 130, 246, 0.4); }

.decompose-modal-mask {
  position: fixed;
  inset: 0;
  background: var(--color-overlay);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.decompose-modal {
  background: var(--color-bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  padding: 24px;
  min-width: 420px;
  max-width: 560px;
  box-shadow: var(--shadow-lg);
}
.decompose-modal h3 { margin: 0 0 12px 0; color: var(--text-primary); font-size: 16px; }
.decompose-hint { font-size: 12px; color: var(--text-secondary); margin: 4px 0; }
.decompose-hint strong { color: var(--color-primary); }
.form-row { display: flex; align-items: center; gap: 8px; margin: 10px 0; }
.form-row label { font-size: 12px; color: var(--text-secondary); min-width: 90px; flex-shrink: 0; }
.form-row input, .form-row select {
  flex: 1;
  padding: 8px 12px;
  border-radius: var(--radius-xs);
  border: 1px solid var(--border-color);
  background: var(--color-input-bg);
  color: var(--text-primary);
  font-size: 13px;
  outline: none;
  transition: border-color 0.2s;
}
.form-row input:focus, .form-row select:focus { border-color: var(--color-primary); }
.decompose-error { color: var(--color-error); font-size: 12px; margin: 8px 0; padding: 8px 12px; background: var(--color-error-light); border-radius: var(--radius-xs); }
.form-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 16px; }
.btn-cancel, .btn-confirm { padding: 8px 20px; border-radius: var(--radius-xs); font-size: 13px; cursor: pointer; border: 1px solid; transition: all 0.2s; }
.btn-cancel { background: transparent; color: var(--text-secondary); border-color: var(--border-color); }
.btn-cancel:hover { background: var(--color-bg-hover); color: var(--text-primary); }
.btn-confirm { background: var(--color-primary); color: #fff; border-color: var(--color-primary); }
.btn-confirm:hover:not(:disabled) { background: var(--color-primary-hover); border-color: var(--color-primary-hover); }
.btn-confirm:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
