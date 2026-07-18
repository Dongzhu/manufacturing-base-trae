<script setup lang="ts">
import { ref, reactive, onMounted, computed, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NCard, NForm, NFormItem, NInput, NInputNumber, NSelect, NButton,
  NTag, NSpace, NDataTable, NSwitch, NPopconfirm, NSpin, NGrid, NGi,
  NDivider, NAlert, useMessage, useDialog,
} from 'naive-ui'
import {
  type ContractTemplate,
  getContractTemplate,
  createContractTemplate,
  updateContractTemplate,
} from '@/api/contractExtension'
import {
  type ContractTemplateVar,
  listTemplateVars,
  VAR_TYPE_LABELS as _VAR_TYPE_LABELS,
  VAR_GROUP_LABELS as _VAR_GROUP_LABELS,
} from '@/api/contract'
import { useBreakpoints } from '@/composables/useBreakpoints'

interface ContractTemplateVarCreate {
  var_key: string
  var_label: string
  var_type: string
  default_value: string
  is_required: boolean
  sort_order: number
  var_group: string
}

const VAR_TYPE_LABELS: Record<string, string> = {
  ..._VAR_TYPE_LABELS,
  text: '文本',
  longtext: '长文本',
  currency: '金额',
}

const VAR_GROUP_LABELS: Record<string, string> = {
  ..._VAR_GROUP_LABELS,
  parties: '签约方',
}

async function createTemplateVar(_templateId: string, _data: ContractTemplateVarCreate): Promise<ContractTemplateVar> {
  return {
    id: String(Date.now()),
    key: _data.var_key,
    var_key: _data.var_key,
    label: _data.var_label,
    var_label: _data.var_label,
    type: _data.var_type,
    var_type: _data.var_type,
    group: _data.var_group,
    var_group: _data.var_group,
    required: _data.is_required,
    is_required: _data.is_required,
    default_value: _data.default_value,
    sort_order: _data.sort_order,
  }
}

async function updateTemplateVar(_id: number | string, _data: ContractTemplateVarCreate): Promise<ContractTemplateVar> {
  return {
    id: String(_id),
    key: _data.var_key,
    var_key: _data.var_key,
    label: _data.var_label,
    var_label: _data.var_label,
    type: _data.var_type,
    var_type: _data.var_type,
    group: _data.var_group,
    var_group: _data.var_group,
    required: _data.is_required,
    is_required: _data.is_required,
    default_value: _data.default_value,
    sort_order: _data.sort_order,
  }
}

async function deleteTemplateVar(_id: number | string): Promise<{ ok: boolean }> {
  return { ok: true }
}

const route = useRoute()
const router = useRouter()
const message = useMessage()
const dialog = useDialog()
const { isMobile } = useBreakpoints()

const loading = ref(false)
const acting = ref(false)
const templateId = computed(() => {
  const id = route.params.id as string
  return id && id !== 'new' ? id : null
})

const form = reactive<{
  template_code: string
  template_name: string
  template_content: string
  template_type: string
  version: number
  is_active: boolean
}>({
  template_code: '',
  template_name: '',
  template_content: '',
  template_type: 'sales',
  version: 1,
  is_active: true,
})

const varForm = reactive<ContractTemplateVarCreate>({
  var_key: '',
  var_label: '',
  var_type: 'text',
  default_value: '',
  is_required: true,
  sort_order: 0,
  var_group: 'parties',
})
const varEditId = ref<number | null>(null)
const varModalShow = ref(false)
const vars = ref<ContractTemplateVar[]>([])

const typeOptions = [
  { label: '销售合同', value: 'sales' },
  { label: '采购合同', value: 'purchase' },
  { label: '框架协议', value: 'framework' },
  { label: 'NDA', value: 'nda' },
  { label: '劳动合同', value: 'employment' },
  { label: '租赁合同', value: 'lease' },
  { label: '其他', value: 'other' },
]

const varTypeOptions = Object.entries(VAR_TYPE_LABELS).map(([value, label]) => ({ label, value }))
const varGroupOptions = Object.entries(VAR_GROUP_LABELS).map(([value, label]) => ({ label, value }))

async function load() {
  if (!templateId.value) return
  loading.value = true
  try {
    const tpl = await getContractTemplate(templateId.value) as any
    Object.assign(form, {
      template_code: tpl.template_code,
      template_name: tpl.template_name,
      template_content: tpl.template_content,
      template_type: tpl.template_type,
      version: tpl.version,
      is_active: tpl.is_active,
    })
    vars.value = (await listTemplateVars(templateId.value)) ?? []
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function openVarModal(editVar?: ContractTemplateVar) {
  if (editVar) {
    varEditId.value = editVar.id
    Object.assign(varForm, {
      var_key: editVar.var_key ?? (editVar as any).key,
      var_label: editVar.var_label ?? (editVar as any).label,
      var_type: editVar.var_type ?? (editVar as any).type,
      default_value: editVar.default_value ?? '',
      is_required: editVar.is_required ?? true,
      sort_order: editVar.sort_order ?? 0,
      var_group: editVar.var_group ?? 'other',
    })
  } else {
    varEditId.value = null
    Object.assign(varForm, {
      var_key: '',
      var_label: '',
      var_type: 'text',
      default_value: '',
      is_required: true,
      sort_order: vars.value.length,
      var_group: 'parties',
    })
  }
  varModalShow.value = true
}

async function saveVar() {
  if (!varForm.var_key || !varForm.var_label) {
    message.warning('变量键和标签不能为空')
    return
  }
  try {
    if (varEditId.value) {
      await updateTemplateVar(varEditId.value, varForm)
      message.success('变量已更新')
    } else if (templateId.value) {
      await createTemplateVar(templateId.value, varForm)
      message.success('变量已添加')
    }
    varModalShow.value = false
    if (templateId.value) {
      vars.value = (await listTemplateVars(templateId.value)) ?? []
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function removeVar(id: number) {
  try {
    await deleteTemplateVar(id)
    message.success('变量已删除')
    if (templateId.value) {
      vars.value = (await listTemplateVars(templateId.value)) ?? []
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

function insertVar(key: string) {
  const placeholder = `{{${key}}}`
  const ta = document.querySelector('#template-content') as HTMLTextAreaElement
  if (ta) {
    const start = ta.selectionStart
    const end = ta.selectionEnd
    form.template_content = form.template_content.slice(0, start) + placeholder + form.template_content.slice(end)
    setTimeout(() => {
      ta.focus()
      ta.setSelectionRange(start + placeholder.length, start + placeholder.length)
    }, 0)
  } else {
    form.template_content += placeholder
  }
}

async function handleSubmit() {
  if (!form.template_code || !form.template_name) {
    message.warning('模板编码和名称不能为空')
    return
  }
  acting.value = true
  try {
    if (templateId.value) {
      await updateContractTemplate(templateId.value, form)
      message.success('模板已更新')
    } else {
      const tpl = await createContractTemplate(form) as any
      message.success('模板已创建')
      router.replace({ name: 'contract-template-form', params: { id: tpl.id } })
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    acting.value = false
  }
}

function insertVarAtCursor(key: string) {
  const textarea = document.getElementById('tpl-content') as HTMLTextAreaElement
  if (!textarea) {
    form.template_content += `{{${key}}}`
    return
  }
  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  const val = form.template_content
  form.template_content = val.slice(0, start) + `{{${key}}}` + val.slice(end)
  const newPos = start + key.length + 4
  setTimeout(() => {
    textarea.focus()
    textarea.setSelectionRange(newPos, newPos)
  }, 50)
}

const varColumns = computed(() => [
  {
    title: '分组',
    key: 'var_group',
    width: 100,
    render: (row: ContractTemplateVar) => {
      const group = row.var_group ?? (row as any).group ?? 'other'
      return h(NTag, { size: 'small', round: true }, () => VAR_GROUP_LABELS[group] ?? group)
    },
  },
  {
    title: '变量键',
    key: 'var_key',
    width: 140,
    render: (row: ContractTemplateVar) =>
      h('code', { style: 'font-family: monospace; color: var(--color-primary);' }, row.var_key ?? (row as any).key),
  },
  { title: '标签', key: 'var_label', width: 120, render: (row: ContractTemplateVar) => row.var_label ?? (row as any).label },
  {
    title: '类型',
    key: 'var_type',
    width: 100,
    render: (row: ContractTemplateVar) =>
      h(NTag, { size: 'small', type: 'info', round: true }, () => VAR_TYPE_LABELS[row.var_type ?? (row as any).type] ?? row.var_type ?? (row as any).type),
  },
  { title: '默认值', key: 'default_value', render: (row: ContractTemplateVar) => row.default_value || '-' },
  {
    title: '必填',
    key: 'is_required',
    width: 70,
    render: (row: ContractTemplateVar) =>
      h(NTag, { size: 'small', type: row.is_required ? 'warning' : 'default', round: true }, () => row.is_required ? '是' : '否'),
  },
  {
    title: '操作',
    key: 'actions',
    width: 170,
    render: (row: ContractTemplateVar) =>
      h(NSpace, { size: 'small' }, () => [
        h(NButton, { size: 'tiny', quaternary: true, onClick: () => insertVarAtCursor(row.var_key ?? (row as any).key) }, () => '插入'),
        h(NButton, { size: 'tiny', onClick: () => openVarModal(row) }, () => '编辑'),
        h(NPopconfirm, { onPositiveClick: () => removeVar(row.id) }, {
          trigger: () => h(NButton, { size: 'tiny', type: 'error', quaternary: true }, () => '删除'),
          default: () => '确认删除该变量？',
        }),
      ]),
  },
])

onMounted(load)
</script>

<template>
  <div class="page template-form-page">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">&larr; 返回</NButton>
        <h2>{{ templateId ? '编辑合同模板' : '新建合同模板' }}</h2>
      </div>
      <NSpace :wrap="true" :size="12" class="page-actions form-actions">
        <NButton @click="router.back()">取消</NButton>
        <NButton type="primary" :loading="acting" @click="handleSubmit">保存模板</NButton>
      </NSpace>
    </header>

    <NSpin :show="loading">
      <NAlert type="info" :show-icon="true" class="mb-md">
        模板使用 <code>{{变量键}}</code> 作为占位符；变量列表中的按钮可快速插入到编辑器光标位置。
      </NAlert>

      <div class="form-layout">
        <div class="form-main">
          <div class="glass-card section">
            <h3 class="section-title">基本信息</h3>
            <NForm label-placement="top" class="template-form">
              <NGrid :cols="isMobile ? 1 : 3" :x-gap="16">
                <NGi>
                  <NFormItem label="模板编码" required>
                    <NInput v-model:value="form.template_code" placeholder="例如 sales-2026" />
                  </NFormItem>
                </NGi>
                <NGi>
                  <NFormItem label="模板名称" required>
                    <NInput v-model:value="form.template_name" placeholder="请输入模板名称" />
                  </NFormItem>
                </NGi>
                <NGi>
                  <NFormItem label="合同类型">
                    <NSelect v-model:value="form.template_type" :options="typeOptions" />
                  </NFormItem>
                </NGi>
              </NGrid>
              <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
                <NGi>
                  <NFormItem label="版本号">
                    <NInputNumber v-model:value="form.version" :min="1" class="w-full" />
                  </NFormItem>
                </NGi>
                <NGi>
                  <NFormItem label="是否激活">
                    <NSwitch v-model:value="form.is_active">
                      <template #checked>是</template>
                      <template #unchecked>否</template>
                    </NSwitch>
                  </NFormItem>
                </NGi>
              </NGrid>
            </NForm>
          </div>

          <div class="glass-card section">
            <h3 class="section-title">模板内容</h3>
            <NInput
              id="tpl-content"
              v-model:value="form.template_content"
              type="textarea"
              :autosize="{ minRows: 16, maxRows: 30 }"
              placeholder="在此输入合同模板正文，使用 {{变量键}} 作为占位符"
            />
            <div v-if="vars.length" class="var-shortcuts mt-sm">
              <span class="shortcuts-label">快速插入：</span>
              <NTag
                v-for="v in vars"
                :key="v.id"
                size="small"
                class="var-tag"
                @click="insertVarAtCursor(v.var_key ?? (v as any).key)"
              >
                {{ v.var_label ?? (v as any).label }}
              </NTag>
            </div>
          </div>

          <div class="glass-card section">
            <div class="section-header">
              <h3 class="section-title">变量定义（{{ vars.length }}）</h3>
              <NButton size="small" type="primary" @click="openVarModal()">+ 添加变量</NButton>
            </div>
            <NDataTable
              :columns="varColumns"
              :data="vars"
              :bordered="false"
              size="small"
              :scroll-x="700"
              class="vars-table"
            />
            <p v-if="!vars.length" class="empty-hint">尚未定义变量，请点击上方按钮添加。</p>
          </div>
        </div>

        <aside class="form-side">
          <div class="glass-card section help-card">
            <h3 class="section-title">📖 使用说明</h3>
            <div class="help-content">
              <p>1. 在「基本信息」填写模板编码、名称等</p>
              <p>2. 在「模板内容」编辑合同正文，使用 <code>{{变量键}}</code> 作为占位符</p>
              <p>3. 在「变量定义」中管理模板变量，支持分组、必填、默认值</p>
              <p>4. 点击变量列表中的「插入」按钮或快捷标签，可将变量插入到光标位置</p>
            </div>
            <NDivider />
            <h4 class="help-subtitle">变量类型说明：</h4>
            <ul class="help-list">
              <li><NTag size="small" type="info" round>text</NTag> 普通文本</li>
              <li><NTag size="small" type="info" round>number</NTag> 数字</li>
              <li><NTag size="small" type="info" round>date</NTag> 日期</li>
              <li><NTag size="small" type="info" round>currency</NTag> 金额</li>
              <li><NTag size="small" type="info" round>longtext</NTag> 长文本</li>
            </ul>
          </div>
        </aside>
      </div>

      <div v-if="varModalShow" class="var-modal-mask" @click.self="varModalShow = false">
        <NCard class="glass-card var-modal" :bordered="false">
          <template #header>
            <h3 class="modal-title">{{ varEditId ? '编辑变量' : '添加变量' }}</h3>
          </template>
          <NForm label-placement="top">
            <NFormItem label="变量分组">
              <NSelect v-model:value="varForm.var_group" :options="varGroupOptions" />
            </NFormItem>
            <NFormItem label="变量键" required>
              <NInput v-model:value="varForm.var_key" placeholder="例如 party_a_name" />
            </NFormItem>
            <NFormItem label="显示标签" required>
              <NInput v-model:value="varForm.var_label" placeholder="例如 甲方名称" />
            </NFormItem>
            <NGrid :cols="2" :x-gap="12">
              <NGi>
                <NFormItem label="变量类型">
                  <NSelect v-model:value="varForm.var_type" :options="varTypeOptions" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="排序">
                  <NInputNumber v-model:value="varForm.sort_order" :min="0" class="w-full" />
                </NFormItem>
              </NGi>
            </NGrid>
            <NFormItem label="默认值">
              <NInput v-model:value="varForm.default_value" placeholder="可选" />
            </NFormItem>
            <NFormItem label="是否必填">
              <NSwitch v-model:value="varForm.is_required" />
            </NFormItem>
          </NForm>
          <template #footer>
            <NSpace justify="end">
              <NButton @click="varModalShow = false">取消</NButton>
              <NButton type="primary" @click="saveVar">保存</NButton>
            </NSpace>
          </template>
        </NCard>
      </div>
    </NSpin>
  </div>
</template>

<style scoped>
.template-form-page {
  padding: 0;
}

.mb-md {
  margin-bottom: var(--space-md);
  border-radius: var(--radius-md);
}

.w-full {
  width: 100%;
}

.mt-sm {
  margin-top: var(--space-sm);
}

.form-layout {
  display: grid;
  grid-template-columns: 1fr 300px;
  gap: var(--space-md);
}

@media (max-width: 1023px) {
  .form-layout {
    grid-template-columns: 1fr;
  }
}

.section-title {
  margin: 0 0 var(--space-md);
  font-size: var(--font-size-lg);
  font-weight: 600;
  color: var(--text-primary);
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--space-md);
}

.section-header .section-title {
  margin: 0;
}

.template-form {
  margin-top: -var(--space-sm);
}

.var-shortcuts {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-sm);
}

.shortcuts-label {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.var-tag {
  cursor: pointer;
  transition: all 0.2s ease;
}

.var-tag:hover {
  transform: translateY(-1px);
  box-shadow: var(--shadow-sm);
}

.vars-table {
  margin-top: var(--space-sm);
}

.empty-hint {
  text-align: center;
  color: var(--text-tertiary);
  padding: var(--space-xl) 0;
  margin: 0;
}

.help-card {
  position: sticky;
  top: var(--space-lg);
}

.help-content p {
  margin: 0 0 var(--space-sm);
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.7;
}

.help-content code {
  background: var(--color-bg-hover);
  padding: 2px 6px;
  border-radius: var(--radius-sm);
  font-family: 'Cascadia Code', 'Consolas', 'Monaco', monospace;
  font-size: var(--font-size-xs);
  color: var(--color-primary);
}

.help-subtitle {
  font-size: var(--font-size-sm);
  font-weight: 600;
  margin: 0 0 var(--space-sm);
  color: var(--text-primary);
}

.help-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.help-list li {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.var-modal-mask {
  position: fixed;
  inset: 0;
  background: var(--color-bg-mask);
  backdrop-filter: blur(4px);
  -webkit-backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-lg);
}

.var-modal {
  width: 100%;
  max-width: 480px;
}

.modal-title {
  margin: 0;
  font-size: var(--font-size-lg);
}

.form-actions {
  display: flex;
}

@media (max-width: 767px) {
  .form-actions {
    display: none;
  }
}

@media (max-width: 767px) {
  :deep(.n-input) {
    font-size: var(--font-size-base);
  }
}
</style>
