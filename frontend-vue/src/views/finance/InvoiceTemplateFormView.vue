<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NForm, NFormItem, NInput, NSelect, NButton, NSpace, NSpin, NCard, useMessage,
} from 'naive-ui'
import request from '@/api/request'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(false)
const saving = ref(false)
const formRef = ref<InstanceType<typeof NForm> | null>(null)
const form = ref({
  name: '',
  template_type: 'standard',
  content: '',
  header_text: '',
  footer_text: '',
})

const isEdit = computed(() => !!route.meta.edit || !!route.params.id)
const templateId = computed(() => route.params.id as string)

const typeOptions = [
  { label: '标准发票', value: 'standard' },
  { label: '增值税专用发票', value: 'vat_special' },
  { label: '增值税普通发票', value: 'vat_general' },
  { label: '收据', value: 'receipt' },
]

const formRules = {
  name: [{ required: true, message: '请输入模板名称', trigger: 'blur' }],
  template_type: [{ required: true, message: '请选择模板类型', trigger: 'change' }],
  content: [{ required: true, message: '请输入模板内容', trigger: 'blur' }],
}

async function load() {
  if (!isEdit.value || !templateId.value) return
  loading.value = true
  try {
    const res = await request.get<unknown, any>(`/finance/invoice-templates/${templateId.value}`)
    const d = res
    form.value = {
      name: d.name ?? '',
      template_type: d.template_type ?? 'standard',
      content: d.content ?? '',
      header_text: d.header_text ?? '',
      footer_text: d.footer_text ?? '',
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!formRef.value) return
  try {
    await formRef.value.validate()
  } catch {
    return
  }
  saving.value = true
  try {
    if (isEdit.value) {
      await request.put(`/finance/invoice-templates/${templateId.value}`, form.value)
      message.success('已更新')
    } else {
      await request.post('/finance/invoice-templates', form.value)
      message.success('已创建')
    }
    router.back()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

function handleCancel() {
  router.back()
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div class="page form-page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ isEdit ? '编辑发票模板' : '新建发票模板' }}</h2>
        </div>
      </header>

      <NCard class="form-card section glass-card" :bordered="false">
        <template #header>
          <div class="section-header">
            <h3>模板信息</h3>
            <p class="section-desc">配置发票模板的基本信息和内容</p>
          </div>
        </template>

        <NForm
          ref="formRef"
          :model="form"
          :rules="formRules"
          :label-placement="isMobile ? 'top' : 'left'"
          :label-width="isMobile ? undefined : '120px'"
          require-mark-placement="right-hanging"
          class="template-form"
        >
          <NFormItem label="模板名称" path="name">
            <NInput v-model:value="form.name" placeholder="请输入模板名称" maxlength="100" show-count />
          </NFormItem>
          <NFormItem label="模板类型" path="template_type">
            <NSelect v-model:value="form.template_type" :options="typeOptions" style="max-width: 300px" />
          </NFormItem>
          <NFormItem label="页眉文字" path="header_text">
            <NInput
              v-model:value="form.header_text"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 4 }"
              placeholder="发票页眉显示的文字（可选）"
            />
          </NFormItem>
          <NFormItem label="页脚文字" path="footer_text">
            <NInput
              v-model:value="form.footer_text"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 4 }"
              placeholder="发票页脚显示的文字（可选）"
            />
          </NFormItem>
          <NFormItem label="模板内容" path="content">
            <NInput
              v-model:value="form.content"
              type="textarea"
              :autosize="{ minRows: 8, maxRows: 20 }"
              placeholder="请输入发票模板内容（支持占位符，如 {{customer_name}}、{{amount}} 等）"
            />
          </NFormItem>
        </NForm>
      </NCard>

      <div class="form-actions">
        <NSpace :size="12" :wrap="false">
          <NButton size="large" @click="handleCancel" :disabled="saving">取消</NButton>
          <NButton size="large" type="primary" :loading="saving" @click="save">
            {{ isEdit ? '保存修改' : '创建模板' }}
          </NButton>
        </NSpace>
      </div>
    </div>
  </NSpin>
</template>

<style scoped>
.form-page {
  padding: var(--space-md);
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
  max-width: 900px;
  margin: 0 auto;
}

.form-card {
  border-radius: var(--radius-md);
}

.section-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.section-desc {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--text-secondary);
}

.template-form {
  padding: var(--space-sm) 0;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  padding: var(--space-md) 0;
  border-top: 1px solid var(--border-color);
  margin-top: var(--space-sm);
}

@media (max-width: 768px) {
  .form-page {
    padding: var(--space-sm);
  }

  .form-actions {
    justify-content: stretch;
  }

  .form-actions :deep(.n-space) {
    width: 100%;
  }

  .form-actions :deep(.n-button) {
    flex: 1;
  }
}
</style>
