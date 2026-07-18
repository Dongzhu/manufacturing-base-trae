<template>
  <div class="bom-studio-embed">
    <div class="studio-embed-toolbar">
      <n-space align="center">
        <n-tag :type="scopeTagType" size="small">{{ scopeLabel }}</n-tag>
        <n-tag v-if="props.mode === 'view'" type="info" size="small">只读</n-tag>
        <span v-if="dirty" class="dirty-indicator">● 未保存</span>
        <n-divider vertical />
        <n-button size="tiny" @click="handleSave" :disabled="!isEditable || !dirty || saving" :loading="saving">
          <template #icon><n-icon><save-outline /></n-icon></template>
          保存
        </n-button>
        <n-button size="tiny" :disabled="!isEditable || undoCount === 0 || saving" @click="handleUndo">
          <template #icon><n-icon><arrow-undo-outline /></n-icon></template>
          撤销
        </n-button>
        <n-button size="tiny" :disabled="!isEditable || redoCount === 0 || saving" @click="handleRedo">
          <template #icon><n-icon><arrow-redo-outline /></n-icon></template>
          重做
        </n-button>
        <n-tag :type="lockTagType" size="small" :bordered="true" class="lock-tag">
          <template #icon><n-icon><lock-closed-outline /></n-icon></template>
          v{{ lockVersion }}
        </n-tag>
        <n-button size="tiny" @click="handleOpenFullscreen">
          <template #icon><n-icon><expand-outline /></n-icon></template>
          全屏编辑
        </n-button>
        <n-button size="tiny" @click="handleRefresh">
          <template #icon><n-icon><refresh-outline /></n-icon></template>
          刷新
        </n-button>
        <n-divider vertical />
        <n-button size="tiny" :disabled="!isEditable" @click="showSaveAsTemplate = true">
          <template #icon><n-icon><bookmark-outline /></n-icon></template>
          另存为模板
        </n-button>
        <n-dropdown :options="exportOptions" @select="handleExport">
          <n-button size="tiny" :loading="exporting">
            <template #icon><n-icon><download-outline /></n-icon></template>
            导出
          </n-button>
        </n-dropdown>
        <n-upload :show-file-list="false" :custom-request="handleImport" accept=".csv,.json" :disabled="!isEditable">
          <n-button size="tiny" :loading="importing" :disabled="!isEditable">
            <template #icon><n-icon><cloud-upload-outline /></n-icon></template>
            导入
          </n-button>
        </n-upload>
        <n-divider vertical />
        <n-tag size="small" type="default" data-testid="bom-stats-tag">
          <template #icon><n-icon><list-outline /></n-icon></template>
          {{ bomItemCount }} 项
        </n-tag>
      </n-space>
    </div>

    <!-- G6 拆解图视图（替代 iframe） -->
    <div class="studio-embed-canvas">
      <DecomposeView v-if="props.bomId" @decompose="handleDecomposeFromCanvas" />
      <n-empty v-else description="请选择 BOM" style="padding: 48px" />
    </div>

    <!-- 加载遮罩 -->
    <div v-if="loading" class="studio-embed-loader">
      <n-spin size="medium" />
      <p>BOM Studio 正在加载...</p>
    </div>

    <!-- 另存为模板弹窗 -->
    <n-modal v-model:show="showSaveAsTemplate" preset="card" title="另存为 BOM 模板" style="max-width: 480px">
      <n-form ref="tplFormRef" :model="tplForm" label-placement="left" label-width="80">
        <n-form-item label="模板名称" path="name" :required="true">
          <n-input v-model:value="tplForm.name" placeholder="例如：标准电机组BOM" />
        </n-form-item>
        <n-form-item label="模板编码" path="code" :required="true">
          <n-input v-model:value="tplForm.code" placeholder="例如：TPL_MOTOR_001" />
        </n-form-item>
        <n-form-item label="描述">
          <n-input v-model:value="tplForm.description" type="textarea" :rows="2" />
        </n-form-item>
        <n-form-item label="标签">
          <n-input v-model:value="tplForm.tags" placeholder="逗号分隔，例如：电机, 标准" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showSaveAsTemplate = false">取消</n-button>
          <n-button type="primary" :loading="savingTpl" @click="handleSaveAsTemplate">保存为模板</n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- 操作密码弹窗（撤销/重做/另存为模板等敏感操作） -->
    <OperationPasswordDialog
      v-model:show="opPasswordShow"
      mode="verify"
      :action-label="opPasswordAction"
      @success="onOpPasswordSuccess"
      @cancel="onOpPasswordCancel"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { NSpace, NTag, NDivider, NButton, NIcon, NSpin, NEmpty, NDropdown, NUpload, NModal, NForm, NFormItem, NInput, useMessage, type UploadCustomRequestOptions } from 'naive-ui'
import { SaveOutline, ExpandOutline, RefreshOutline, DownloadOutline, CloudUploadOutline, ArrowUndoOutline, ArrowRedoOutline, LockClosedOutline, BookmarkOutline, ListOutline } from '@vicons/ionicons5'
import { useBomStudio } from '@/composables/useBomStudio'
import { useBomStudioStore } from '@/stores/bomStudio'
import { bomScopeAPI } from '@/api/bom-scope'
import { request } from '@/api/request'
import DecomposeView from './studio/views/DecomposeView.vue'
import OperationPasswordDialog from '@/components/OperationPasswordDialog.vue'

const props = withDefaults(defineProps<{
  bomId: string
  scope: 'project' | 'batch' | 'product'
  productId?: string
  mode?: 'edit' | 'view'
  editable?: boolean
}>(), { mode: 'edit', editable: true })

const emit = defineEmits<{
  dirty: [val: boolean]
  saved: [bomId?: string]
  error: [msg: string]
}>()

const router = useRouter()
const message = useMessage()
const bomStore = useBomStudioStore()

const isEditable = computed(() => props.editable && props.mode !== 'view')

const {
  loading, dirty,
  lockVersion, lockState, undoCount, redoCount,
} = useBomStudio({ scope: props.scope, mode: props.mode })

const bomItemCount = computed(() => bomStore.currentBomNode?.item_count ?? 0)

// ── 操作密码弹窗 ──
const opPasswordShow = ref(false)
const opPasswordAction = ref('')
let pendingOpPasswordResolve: ((pwd: string | null) => void) | null = null

function requireOperationPassword(actionLabel: string): Promise<string | null> {
  return new Promise((resolve) => {
    pendingOpPasswordResolve = resolve
    opPasswordAction.value = actionLabel
    opPasswordShow.value = true
  })
}
function onOpPasswordSuccess(pwd: string) {
  if (pendingOpPasswordResolve) { pendingOpPasswordResolve(pwd); pendingOpPasswordResolve = null }
}
function onOpPasswordCancel() {
  if (pendingOpPasswordResolve) { pendingOpPasswordResolve(null); pendingOpPasswordResolve = null }
}

const saving = ref(false)
const exporting = ref(false)
const importing = ref(false)

const showSaveAsTemplate = ref(false)
const savingTpl = ref(false)
const tplFormRef = ref<any>(null)
const tplForm = ref({ name: '', code: '', description: '', tags: '' })

const exportOptions = [
  { label: '导出为 CSV', key: 'csv' },
  { label: '导出为 JSON', key: 'json' },
]

const scopeLabel = computed(() => {
  const m: Record<string, string> = { project: '项目级', batch: '批次级', product: '产品级' }
  return m[props.scope] || props.scope
})

const scopeTagType = computed(() => {
  const m: Record<string, string> = { project: 'success', batch: 'warning', product: 'info' }
  return (m[props.scope] || 'default') as any
})

const lockTagType = computed(() => {
  switch (lockState.value) {
    case 'synced': return 'success'
    case 'stale': return 'warning'
    default: return 'default'
  }
})

// ── 保存：沙箱提交流 ──
function handleSave() {
  if (saving.value) return
  if (!bomStore.sandboxSessionId) {
    message.info('请先进入沙箱编辑模式（在全屏 BOM Studio 中点击"进入编辑"）')
    return
  }
  saving.value = true
  bomStore.requestScopePassword('commit')
  // 监听 sandboxStatus 变化以解除 loading
  const stop = watch(() => bomStore.sandboxStatus, (s) => {
    if (s === 'committed' || s === 'discarded' || s === 'idle') {
      saving.value = false
      if (s === 'committed') {
        emit('saved', props.bomId)
        message.success('BOM已保存')
      }
      stop()
    }
  })
  // 超时保护
  setTimeout(() => { saving.value = false; stop() }, 30000)
}

// ── 撤销/重做（通过后端 API + 操作密码） ──
async function handleUndo() {
  if (undoCount.value === 0) return
  const opPwd = await requireOperationPassword('撤销 BOM 编辑')
  if (!opPwd) return
  try {
    await bomScopeAPI.undoBOMEdit(props.bomId, opPwd)
    message.success('已撤销')
    await bomStore.refreshProjectTree()
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '撤销失败')
  }
}

async function handleRedo() {
  if (redoCount.value === 0) return
  const opPwd = await requireOperationPassword('重做 BOM 编辑')
  if (!opPwd) return
  try {
    await bomScopeAPI.redoBOMEdit(props.bomId, opPwd)
    message.success('已重做')
    await bomStore.refreshProjectTree()
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '重做失败')
  }
}

function handleOpenFullscreen() {
  router.push({
    name: 'production-bom-studio',
    query: { bomId: props.bomId, scope: props.scope, productId: props.productId || undefined },
  })
}

async function handleRefresh() {
  await bomStore.refreshProjectTree()
  message.info('已刷新')
}

// embed 模式下画布触发拆解 → 跳转全屏 Studio
function handleDecomposeFromCanvas() {
  message.info('请在全屏 BOM Studio 中执行拆解操作')
  handleOpenFullscreen()
}

async function handleExport(format: string) {
  if (exporting.value) return
  exporting.value = true
  try {
    const baseURL = (import.meta as any).env?.VITE_API_BASE_URL || '/api/v1'
    const url = `${baseURL}/bom-scope/export/${props.bomId}?format=${format}`
    const res = await request.get<unknown, Blob>(url, { responseType: 'blob' })
    const blob = res instanceof Blob ? res : new Blob([res as any])
    const downloadUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = downloadUrl
    a.download = `bom_${props.bomId}.${format}`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    setTimeout(() => URL.revokeObjectURL(downloadUrl), 1000)
    message.success(`已导出 ${format.toUpperCase()} 文件`)
  } catch (err: any) {
    console.error('[BOM Studio] 导出失败:', err)
    message.error(err?.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

async function handleImport({ file, onFinish, onError }: UploadCustomRequestOptions) {
  if (importing.value) return
  importing.value = true
  try {
    const f = file.file as File
    if (!f) throw new Error('未选择文件')
    const form = new FormData()
    form.append('file', f)
    const baseURL = (import.meta as any).env?.VITE_API_BASE_URL || '/api/v1'
    const ext = f.name.split('.').pop()?.toLowerCase() || 'csv'
    const res = await request.post<unknown, any>(
      `${baseURL}/bom-scope/import/${props.bomId}?format=${ext}`,
      form,
      { headers: { 'Content-Type': 'multipart/form-data' } }
    )
    const result = res
    const successRows = result?.success_rows ?? 0
    const failedRows = result?.failed_rows ?? 0
    if (failedRows > 0) {
      message.warning(`导入完成：成功 ${successRows} 条，失败 ${failedRows} 条`)
    } else {
      message.success(`导入成功：${successRows} 条`)
    }
    onFinish()
    await bomStore.refreshProjectTree()
  } catch (err: any) {
    console.error('[BOM Studio] 导入失败:', err)
    message.error(err?.message || '导入失败')
    onError()
  } finally {
    importing.value = false
  }
}

async function handleSaveAsTemplate() {
  if (!tplForm.value.name || !tplForm.value.code) {
    message.error('请填写模板名称和编码')
    return
  }
  const opPwd = await requireOperationPassword('另存为 BOM 模板')
  if (!opPwd) return
  savingTpl.value = true
  try {
    await bomScopeAPI.saveAsTemplate(props.scope, props.productId || '0', props.bomId, {
      name: tplForm.value.name,
      code: tplForm.value.code,
      description: tplForm.value.description,
      tags: tplForm.value.tags,
    }, opPwd)
    message.success(`模板 ${tplForm.value.name} 创建成功`)
    showSaveAsTemplate.value = false
    tplForm.value = { name: '', code: '', description: '', tags: '' }
  } catch (err: any) {
    console.error('[BOM Studio] 另存为模板失败:', err)
    message.error(err?.message || '另存为模板失败')
  } finally {
    savingTpl.value = false
  }
}

watch(dirty, (val) => emit('dirty', val))

watch(() => props.bomId, (bid) => {
  if (bid) bomStore.selectBOM(bid, props.scope)
}, { immediate: false })

onMounted(() => {
  if (props.bomId) {
    bomStore.selectBOM(props.bomId, props.scope)
  }
})
</script>

<style scoped>
.bom-studio-embed {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 500px;
  background: var(--bg-0, #07090f);
}
.studio-embed-toolbar {
  display: flex;
  align-items: center;
  padding: 6px 12px;
  background: var(--bg-1, #0f1524);
  border-bottom: 1px solid var(--border, #2a3650);
  flex-shrink: 0;
}
.dirty-indicator {
  color: #f5b942;
  font-size: 12px;
  animation: pulse 1.5s ease-in-out infinite;
}
.lock-tag {
  font-variant-numeric: tabular-nums;
}
@keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.4; } }
.studio-embed-canvas {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  position: relative;
}
.studio-embed-loader {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  background: var(--bg-0, #07090f);
  color: var(--text-1, #c3cce0);
  font-size: 13px;
  z-index: 10;
}
</style>
