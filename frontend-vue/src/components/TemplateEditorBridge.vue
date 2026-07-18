<script setup lang="ts">
/**
 * components/TemplateEditorBridge.vue
 *
 * 可视化编辑器与报告模板系统的桥接组件一 *
 * 使用方式化 * - 父组件传输v-model:html（HTML 模板内容）和 entityType（实体类型）
 * - 用户在可视化编辑器中编辑文档
 * - 点击"应用到模板时，将文档转义HTML（含 {{.Field}} 模板变量）并 emit
 * - 点击"生成代码"时，弹出代码生成器面板，可导出Go template / HTML / JSON
 *
 * 集成位置模 * - CustomTemplateListView 的模板编辑Modal 中，作为"可视化编辑tab
 * - 各业务详情页（质检/采购/发货/验收）的报告操作区，通过 useEntityReport 调用
 */

import { ref, watch, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { NButton, NSpace, NModal, NTag, NDrawer, NDrawerContent, NTabs, NTabPane, NCode, useMessage, NTooltip, NSelect } from 'naive-ui'
import { store } from '@/utils/visualEditor/core/store'
import { registerAllSchemas } from '@/utils/visualEditor/core/schemas'
import { registerCorePlugin } from '@/utils/visualEditor/core/plugins'
import { handleKeydown } from '@/utils/visualEditor/core/keymap'
import { toTemplateHTML, fromTemplateHTML, toJSON, toStandaloneHTML } from '@/utils/visualEditor/core/serialize'
import { getEntityFields, toSelectOptions, groupFieldsByCategory, type EntityFieldDef } from '@/api/template-entity-fields'
import EditorShell from '@/utils/visualEditor/shell/EditorShell.vue'
import type { EditorType } from '@/utils/visualEditor/core/types'

registerAllSchemas()
registerCorePlugin()

const props = withDefaults(defineProps<{
  html: string
  entityType: string
  show: boolean
}>(), {
  show: true,
})

const emit = defineEmits<{
  'update:html': [html: string]
  'update:show': [show: boolean]
  applied: [html: string]
}>()

const message = useMessage()
const doc = computed(() => store.doc)
const isReady = ref(false)
const showCodeGenerator = ref(false)
const generatedCode = ref('')
const codeLanguage = ref<'html' | 'go' | 'json'>('html')

const showVarPanel = ref(false)
const selectedField = ref('')
const insertFormat = ref('raw')
const formatOptions = [
  { label: '原始', value: 'raw' },
  { label: '货币', value: 'currency' },
  { label: '日期', value: 'date' },
  { label: '日期时间', value: 'datetime' },
  { label: '数字', value: 'number' },
  { label: '百分比', value: 'percent' },
  { label: '是/否', value: 'yesno' },
  { label: '合格/不合格', value: 'passfail' },
]

const currentFields = computed<EntityFieldDef[]>(() => {
  return getEntityFields(props.entityType || 'general')
})

const groupedFields = computed(() => {
  return groupFieldsByCategory(currentFields.value)
})

const fieldOptions = computed(() => {
  return toSelectOptions(currentFields.value)
})

function insertTemplateVar(fieldKey: string, format = 'raw') {
  if (!doc.value) return
  const root = doc.value.nodes[doc.value.rootId]
  if (!root) return
  const node = store.createNode('templateVar', root.id, {
    props: { field: fieldKey, format, prefix: '', suffix: ''},
  })
  store.select(node.id)
  message.success(`已插入变量{{.${fieldKey}|format:${format}}}`)
}

function insertSelectedVar() {
  if (!selectedField.value) {
    message.warning('请先选择字段')
    return
  }
  insertTemplateVar(selectedField.value, insertFormat.value)
  selectedField.value = ''
}

function insertAllVars() {
  if (!doc.value) return
  const root = doc.value.nodes[doc.value.rootId]
  if (!root) return
  currentFields.value.forEach((field) => {
    store.createNode('templateVar', root.id, {
      props: { field: field.key, format: 'raw', prefix: `${field.label}：`, suffix: '\n' },
    })
  })
  message.success(`已插入${currentFields.value.length} 个字段`)
  showVarPanel.value = false
}

function initDocument() {
  if (props.html && props.html.trim()) {
    const imported = fromTemplateHTML(props.html, '编辑模板')
    if (imported) {
      store.loadDocument(imported)
      isReady.value = true
      return
    }
  }
  store.createDocument('document' as EditorType, '报告模板')
  const currentDoc = store.doc
  if (currentDoc) {
    store.createNode('heading', currentDoc.rootId, { props: { text: '报告标题', level: 1, align: 'center' } })
    store.createNode('templateVar', currentDoc.rootId, { props: { field: 'InspectionNo', format: 'raw', prefix: '单据号码：', suffix: ''} })
    store.createNode('divider', currentDoc.rootId, {})
    store.createNode('paragraph', currentDoc.rootId, { props: { text: '在此编辑模板内容，从右侧字段列表插入模板变量' } })
  }
  isReady.value = true
}

function applyToTemplate() {
  if (!doc.value) return
  const html = toTemplateHTML(doc.value)
  emit('update:html', html)
  emit('applied', html)
  message.success('已应用可视化编辑内容到模板')
  emit('update:show', false)
}

function previewTemplate() {
  if (!doc.value) return
  const html = toTemplateHTML(doc.value)
  const previewWindow = window.open('', '_blank')
  if (previewWindow) {
    previewWindow.document.write(html)
    previewWindow.document.close()
  }
}

function cancel() {
  emit('update:show', false)
}

function generateGoTemplate(): string {
  if (!doc.value) return ''
  const html = toTemplateHTML(doc.value)
  const entityType = props.entityType || 'report'
  const structName = entityType
    .split(/[^a-zA-Z0-9]+/)
    .filter(Boolean)
    .map((s) => s.charAt(0).toUpperCase() + s.slice(1).toLowerCase())
    .join('')
  const fields = currentFields.value.map((f) => {
    const goType = f.type === 'number' || f.type === 'currency' ? 'float64' : f.type === 'date' ? 'time.Time' : f.type === 'boolean' ? 'bool' : 'string'
    return `\t${f.key}  ${goType}  \`json:"${f.key.toLowerCase()}"\``
  }).join('\n')

  return `// ${structName}ReportData 报告渲染数据
type ${structName}ReportData struct {
${fields}
}

/*
 * 模板内容（Go html/template 语法）
 * 将以下 HTML 保存为模板，使用 html/template 渲染：
 *   tmpl := template.Must(template.New("report").Parse(tplHTML))
 *   tmpl.Execute(w, data)
 */
const tplHTML = \`${html}\`
`
}

function generateStandaloneHTML(): string {
  if (!doc.value) return ''
  return toStandaloneHTML(doc.value)
}

function generateJSON(): string {
  if (!doc.value) return ''
  return toJSON(doc.value)
}

function openCodeGenerator(lang: 'html' | 'go' | 'json') {
  codeLanguage.value = lang
  switch (lang) {
    case 'go':
      generatedCode.value = generateGoTemplate()
      break
    case 'html': generatedCode.value = generateStandaloneHTML()
      break
    case 'json': generatedCode.value = generateJSON()
      break
  }
  showCodeGenerator.value = true
}

async function copyCode() {
  try {
    await navigator.clipboard.writeText(generatedCode.value)
    message.success('代码已复制到剪贴板')
  } catch {
    message.error('复制失败，请手动选择代码复制')
  }
}

function downloadCode() {
  const ext = codeLanguage.value === 'go' ? 'go' : codeLanguage.value === 'json' ? 'json' : 'html'
  const filename = `report-template-${Date.now()}.${ext}`
  const blob = new Blob([generatedCode.value], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
  message.success(`已下载 ${filename}`)
}

function onKeydown(e: KeyboardEvent) {
  if (!doc.value) return
  const target = e.target as HTMLElement
  if (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable) {
    if (!(e.ctrlKey || e.metaKey) || !['z', 'y'].includes(e.key.toLowerCase())) return
  }
  handleKeydown(e, store.getContext())
}

watch(
  () => props.show,
  (visible) => {
    if (visible && !isReady.value) {
      nextTick(() => {
        initDocument()
      })
    }
  },
  { immediate: true },
)

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <NModal
    :show="show" @update:show="(v) => emit('update:show', v)"
    preset="card"
    title="可视化编辑模板" style="max-width: 1400px; width: 95vw"
    :body-style="{ padding: '0', height: '80vh', overflow: 'hidden' }"
  >
    <div class="ve-bridge">
      <!-- 字段快捷键+ 代码生成器入库-->
      <div class="field-bar">
        <div class="field-bar-left">
          <span class="field-bar-title">可用字段名</span>
          <NButton size="small" ghost type="info" @click="showVarPanel = true">
            打开字段面板
          </NButton>
          <NSelect v-model:value="selectedField"
            :options="fieldOptions"
            placeholder="选择字段插入" style="width: 200px"
            clearable
            @keydown.enter="insertSelectedVar"
          />
          <NSelect v-model:value="insertFormat"
            :options="formatOptions"
            placeholder="格式" style="width: 120px"
          />
          <NButton size="small" type="primary" @click="insertSelectedVar" :disabled="!selectedField">
            插入变量
          </NButton>
        </div>
        <div class="field-bar-right">
          <NButton size="small" ghost type="info" @click="previewTemplate">
            预览模板
          </NButton>
          <NButton size="small" ghost type="info" @click="openCodeGenerator('go')">
            生成 Go 代码
          </NButton>
          <NButton size="small" ghost type="info" @click="openCodeGenerator('html')">
            导出 HTML
          </NButton>
          <NButton size="small" ghost type="info" @click="openCodeGenerator('json')">
            导出 JSON
          </NButton>
        </div>
      </div>

      <!-- 编辑器主题-->
      <div class="editor-container">
        <EditorShell
          @back="cancel"
          @export="() => openCodeGenerator('html')"
          @import="() => {}"
        />
      </div>

      <!-- 底部操作 -->
      <div class="bridge-footer">
        <NSpace justify="end">
          <NButton @click="cancel">取消</NButton>
          <NButton type="primary" @click="applyToTemplate">应用到模板</NButton>
        </NSpace>
      </div>
    </div>

    <!-- 字段选择面板 -->
    <NDrawer v-model:show="showVarPanel" :width="420" placement="left">
      <NDrawerContent title="字段选择面板" closable>
        <div class="var-panel-header">
          <NSpace>
            <NSelect v-model:value="insertFormat"
              :options="formatOptions"
              placeholder="默认格式" style="width: 140px"
            />
            <NButton size="small" type="primary" @click="insertAllVars">
              插入全部字段
            </NButton>
          </NSpace>
        </div>
        <div class="var-panel-content">
          <div v-for="(fields, groupName) in groupedFields" :key="groupName" class="var-group">
            <div class="var-group-title">{{ groupName }}</div>
            <div class="var-grid">
              <NTooltip v-for="f in fields" :key="f.key"
                :content="f.description || f.label"
                trigger="hover"
              >
                <div
                  class="var-item"
                  @click="insertTemplateVar(f.key, insertFormat)"
                >
                  <code class="var-key">{{ f.key }}</code>
                  <span class="var-label">{{ f.label }}</span>
                  <NTag v-if="f.required" type="error" size="tiny">必填</NTag>
                  <NTag v-if="f.type === 'currency'" type="success" size="tiny">金额</NTag>
                  <NTag v-if="f.type === 'date'" type="info" size="tiny">日期</NTag>
                </div>
              </NTooltip>
            </div>
          </div>
        </div>
        <div class="var-panel-hint">
          <strong>变量格式说明细</strong>
          <p><span v-text="'{{.Field}}'"></span> - 基础变量</p>
          <p><span v-text="'{{.Field|format:currency}}'"></span> - 货币格式化</p>
          <p><span v-text="'{{.Field|format:date}}'"></span> - 日期格式化</p>
          <p><span v-text="'{{.Field|default:默认值}}'"></span> - 默认值</p>
        </div>
      </NDrawerContent>
    </NDrawer>

    <!-- 代码生成器抽取-->
    <NDrawer v-model:show="showCodeGenerator" :width="640" placement="right">
      <NDrawerContent title="代码生成器" closable>
        <NTabs type="line" v-model:value="codeLanguage" @update:value="(v: string) => openCodeGenerator(v as 'html' | 'go' | 'json')">
          <NTabPane name="go" tab="Go Template">
            <p class="code-hint">生成 Go 结构体定义+ html/template 模板字符串，可直接粘贴到后端代码中使用</p>
          </NTabPane>
          <NTabPane name="html" tab="独立 HTML">
            <p class="code-hint">生成可独立打开的完成HTML 文档（含样式与打印支持）</p>
          </NTabPane>
          <NTabPane name="json" tab="JSON 结构">
            <p class="code-hint">导出可视化编辑器类JSON 文档结构，可用于备份或导入恢复</p>
          </NTabPane>
        </NTabs>
        <div class="code-toolbar">
          <NSpace size="small">
            <NButton size="small" type="primary" @click="copyCode">复制代码</NButton>
            <NButton size="small" @click="downloadCode">下载文件</NButton>
          </NSpace>
        </div>
        <div class="code-viewer">
          <NCode :code="generatedCode" :language="codeLanguage" word-wrap />
        </div>
      </NDrawerContent>
    </NDrawer>
  </NModal>
</template>

<style scoped>
.ve-bridge {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.field-bar {
  padding: 8px 16px;
  background: var(--n-color, #181d24);
  border-bottom: 1px solid var(--n-border-color, #2a323d);
  max-height: 100px;
  overflow-y: auto;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
}

.field-bar-left {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.field-bar-right {
  flex-shrink: 0;
  display: flex;
  gap: 4px;
}

.field-bar-title {
  font-size: 12px;
  color: var(--n-text-color-3, #a8b3c5);
}

.editor-container {
  flex: 1;
  overflow: hidden;
  min-height: 0;
}

.bridge-footer {
  padding: 12px 16px;
  border-top: 1px solid var(--n-border-color, #2a323d);
  background: var(--n-color, #181d24);
}

.var-panel-header {
  padding: 8px 0 12px;
  border-bottom: 1px solid var(--n-border-color);
  margin-bottom: 12px;
}

.var-panel-content {
  max-height: calc(100vh - 400px);
  overflow-y: auto;
}

.var-group {
  margin-bottom: 16px;
}

.var-group-title {
  font-size: 12px;
  font-weight: 600;
  color: #a8b3c5;
  margin-bottom: 8px;
  padding-left: 4px;
  border-left: 3px solid #38bdf8;
}

.var-grid {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.var-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: rgba(255, 255, 255, 0.04);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.var-item:hover {
  background: rgba(56, 189, 248, 0.12);
}

.var-key {
  font-family: 'Consolas', monospace;
  font-size: 12px;
  color: #38bdf8;
  min-width: 120px;
}

.var-label {
  font-size: 13px;
  color: #e2e8f0;
  flex: 1;
}

.var-panel-hint {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px dashed var(--n-border-color);
  font-size: 12px;
  color: #64748b;
}

.var-panel-hint p {
  margin: 4px 0;
}

.var-panel-hint code {
  background: rgba(255, 255, 255, 0.08);
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11px;
}

.code-hint {
  font-size: 12px;
  color: #a8b3c5;
  margin: 0 0 12px 0;
}

.code-toolbar {
  margin-bottom: 12px;
}

.code-viewer {
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 6px;
  overflow: auto;
  max-height: calc(100vh - 280px);
}
</style>
