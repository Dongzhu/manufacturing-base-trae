<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NTag, NButton, NSpace, NGrid, NGi,
  NSpin, NForm, NFormItem, NInput, NInputNumber, NSelect, NDatePicker,
  useMessage,
} from 'naive-ui'
import { getContract, updateContract, CONTRACT_TYPES, CONTRACT_STATUS, type Contract } from '@/api/contract'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const saving = ref(false)
const contract = ref<Contract | null>(null)
const content = ref('')
const editorRef = ref<HTMLElement | null>(null)

const form = ref({
  title: '',
  contract_type: 'purchase',
  total_amount: 0,
  party_a: '',
  party_b: '',
  sign_date: null as number | null,
  effective_date: null as number | null,
  expiry_date: null as number | null,
})

const contractTypeOptions = Object.entries(CONTRACT_TYPES).map(([value, label]) => ({ value, label }))

const contractId = computed(() => route.params.id as string)

const statusInfo = computed(() => {
  const s = contract.value?.status ?? ''
  return CONTRACT_STATUS[s] ?? { label: s, type: 'default' as const }
})

async function load() {
  loading.value = true
  try {
    const res = await getContract(contractId.value)
    contract.value = res
    form.value = {
      title: res.title ?? '',
      contract_type: res.contract_type ?? 'purchase',
      total_amount: res.total_amount ?? 0,
      party_a: res.party_name ?? '',
      party_b: '',
      sign_date: res.sign_date ? new Date(res.sign_date).getTime() : null,
      effective_date: res.effective_date ? new Date(res.effective_date).getTime() : null,
      expiry_date: res.expiry_date ? new Date(res.expiry_date).getTime() : null,
    }
    content.value = res.remark ?? ''
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function execCmd(cmd: string, val?: string) {
  document.execCommand(cmd, false, val)
}

async function save() {
  saving.value = true
  try {
    await updateContract(contractId.value, {
      title: form.value.title,
      contract_type: form.value.contract_type,
      total_amount: form.value.total_amount,
      sign_date: form.value.sign_date ? new Date(form.value.sign_date).toISOString().slice(0, 10) : undefined,
      effective_date: form.value.effective_date ? new Date(form.value.effective_date).toISOString().slice(0, 10) : undefined,
      expiry_date: form.value.expiry_date ? new Date(form.value.expiry_date).toISOString().slice(0, 10) : undefined,
      remark: content.value,
    })
    message.success('保存成功')
    router.back()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div class="page contract-editor-page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>合同编辑</h2>
          <NTag v-if="contract" :type="(statusInfo.type as any)" round size="small">
            {{ statusInfo.label }}
          </NTag>
        </div>
        <NSpace :vertical="isMobile" class="page-actions editor-actions">
          <NButton @click="router.back()">取消</NButton>
          <NButton type="primary" :loading="saving" @click="save">保存</NButton>
        </NSpace>
      </header>

      <div class="editor-content">
        <div class="glass-card section">
          <h3>基本信息</h3>
          <NForm
            :label-placement="isMobile ? 'top' : 'left'"
            :label-width="isMobile ? undefined : '100px'"
            class="editor-form"
          >
            <NGrid :cols="isMobile ? 1 : 2" :x-gap="20" :y-gap="16" responsive="screen">
              <NGi>
                <NFormItem label="合同名称" required>
                  <NInput v-model:value="form.title" placeholder="请输入合同名称" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="合同类型" required>
                  <NSelect v-model:value="form.contract_type" :options="contractTypeOptions" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="合同金额" required>
                  <NInputNumber v-model:value="form.total_amount" :min="0" :precision="2" class="w-full" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="签约日期">
                  <NDatePicker v-model:value="form.sign_date" type="date" clearable class="w-full" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="生效日期">
                  <NDatePicker v-model:value="form.effective_date" type="date" clearable class="w-full" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="到期日期">
                  <NDatePicker v-model:value="form.expiry_date" type="date" clearable class="w-full" />
                </NFormItem>
              </NGi>
            </NGrid>
          </NForm>
        </div>

        <div class="glass-card section mt-section">
          <h3>签约方信息</h3>
          <NForm
            :label-placement="isMobile ? 'top' : 'left'"
            :label-width="isMobile ? undefined : '100px'"
            class="editor-form"
          >
            <NGrid :cols="isMobile ? 1 : 2" :x-gap="20" :y-gap="16" responsive="screen">
              <NGi>
                <NFormItem label="甲方名称">
                  <NInput v-model:value="form.party_a" placeholder="甲方名称" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="乙方名称">
                  <NInput v-model:value="form.party_b" placeholder="乙方名称" />
                </NFormItem>
              </NGi>
            </NGrid>
          </NForm>
        </div>

        <div class="glass-card section mt-section">
          <h3>合同内容</h3>
          <div class="editor-toolbar">
            <NSpace :size="4" align="center">
              <NButton size="small" quaternary @click="execCmd('bold')"><b>B</b></NButton>
              <NButton size="small" quaternary @click="execCmd('italic')"><i>I</i></NButton>
              <NButton size="small" quaternary @click="execCmd('underline')"><u>U</u></NButton>
              <div class="toolbar-divider" />
              <NButton size="small" quaternary @click="execCmd('justifyLeft')">&#9776;</NButton>
              <NButton size="small" quaternary @click="execCmd('justifyCenter')">&#9634;</NButton>
              <NButton size="small" quaternary @click="execCmd('justifyRight')">&#9646;</NButton>
            </NSpace>
          </div>
          <div
            ref="editorRef"
            class="rich-editor"
            contenteditable="true"
            v-html="content"
            @input="(e: Event) => content = (e.target as HTMLElement).innerHTML"
          />
        </div>

        <div class="form-footer-actions" v-if="!isMobile">
          <NSpace justify="end" :size="12">
            <NButton @click="router.back()">取消</NButton>
            <NButton type="primary" :loading="saving" @click="save">保存</NButton>
          </NSpace>
        </div>
      </div>
    </div>
  </NSpin>
</template>

<style scoped>
.contract-editor-page {
  padding: 0;
}

.editor-content {
  max-width: 960px;
}

.editor-form {
  margin-top: var(--space-sm);
}

.w-full {
  width: 100%;
}

.editor-toolbar {
  display: flex;
  gap: var(--space-sm);
  margin-bottom: var(--space-sm);
  padding-bottom: var(--space-sm);
  border-bottom: 1px solid var(--border-color-light);
}

.toolbar-divider {
  width: 1px;
  height: 20px;
  background: var(--border-color);
  margin: 0 var(--space-xs);
}

.rich-editor {
  min-height: 360px;
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-sm);
  padding: var(--space-md);
  outline: none;
  line-height: 1.8;
  font-size: var(--font-size-base);
  background: var(--color-input-bg);
  color: var(--text-primary);
  transition: border-color 0.2s ease;
}

.rich-editor:focus {
  border-color: var(--color-input-focus-border);
  box-shadow: var(--shadow-focus);
}

.form-footer-actions {
  margin-top: var(--space-lg);
  padding: var(--space-md) 0;
  border-top: 1px solid var(--border-color-light);
}

.editor-actions {
  display: flex;
}

@media (max-width: 767px) {
  .editor-actions {
    display: none;
  }
}
</style>
