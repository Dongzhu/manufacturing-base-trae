<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NForm, NFormItem, NInput, NSelect, NDatePicker, NButton, NSpace, NSpin, NGrid, NGi, useMessage } from 'naive-ui'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { getFieldModule } from '@/config/fieldModules'
import request from '@/api/request'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const moduleKey = computed(() => (route.meta.fieldModuleKey as string) ?? 'delivery-receipts')
const mod = computed(() => getFieldModule(moduleKey.value))
const isEdit = computed(() => !!route.meta.edit)
const recordId = computed(() => route.params.id as string)

const loading = ref(false)
const saving = ref(false)
const form = ref({
  project_id: '',
  record_type: '',
  record_date: null as number | null,
  content: '',
  photos: [] as string[],
})

const typeOptions = [
  { label: '送货签收', value: 'delivery' },
  { label: '安装记录', value: 'installation' },
  { label: '验收记录', value: 'acceptance' },
  { label: '资产登记', value: 'asset' },
]

async function load() {
  if (!isEdit.value || !recordId.value) return
  loading.value = true
  try {
    const res = await request.get<unknown, any>(`/field/records/${recordId.value}`)
    const d = res
    form.value = {
      project_id: d.project_id ?? '',
      record_type: d.record_type ?? '',
      record_date: d.record_date ? new Date(d.record_date).getTime() : null,
      content: d.content ?? '',
      photos: d.photos ?? [],
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const payload = {
      ...form.value,
      module_key: moduleKey.value,
      record_date: form.value.record_date ? new Date(form.value.record_date).toISOString().slice(0, 10) : undefined,
    }
    if (isEdit.value) {
      await request.put(`/field/records/${recordId.value}`, payload)
      message.success('已更新')
    } else {
      await request.post('/field/records', payload)
      message.success('已创建')
    }
    router.back()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

function resetForm() {
  form.value = {
    project_id: '',
    record_type: '',
    record_date: null,
    content: '',
    photos: [],
  }
}

onMounted(load)

watch([moduleKey, recordId, isEdit], () => {
  resetForm()
  load()
})
</script>

<template>
  <NSpin :show="loading">
    <div class="page field-record-form">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ isEdit ? '编辑' : '新建' }}{{ mod?.title || '现场记录' }}</h2>
        </div>
        <NSpace class="page-actions">
          <NButton @click="router.back()">取消</NButton>
          <NButton type="primary" :loading="saving" @click="save">保存</NButton>
        </NSpace>
      </header>

      <div class="glass-card form-card">
        <NForm
          :label-placement="isMobile ? 'top' : 'left'"
          :label-width="isMobile ? undefined : '120px'"
          :disabled="saving"
        >
          <h3 class="section-title">基本信息</h3>
          <div class="form-section">
            <NGrid :cols="isMobile ? 1 : 2" :x-gap="24" :y-gap="0" responsive="screen">
              <NGi>
                <NFormItem label="关联项目" required>
                  <NInput v-model:value="form.project_id" placeholder="请输入关联项目ID" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="记录类型" required>
                  <NSelect v-model:value="form.record_type" :options="typeOptions" placeholder="请选择记录类型" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="记录日期">
                  <NDatePicker
                    v-model:value="form.record_date"
                    type="date"
                    clearable
                    style="width: 100%"
                    value-format="yyyy-MM-dd"
                    placeholder="请选择日期"
                  />
                </NFormItem>
              </NGi>
            </NGrid>
          </div>

          <h3 class="section-title" style="margin-top: var(--space-lg)">详细内容</h3>
          <div class="form-section">
            <NFormItem label="记录内容">
              <NInput
                v-model:value="form.content"
                type="textarea"
                :autosize="{ minRows: 4, maxRows: 10 }"
                placeholder="请输入现场记录详细内容"
              />
            </NFormItem>
          </div>

          <div class="form-actions">
            <NSpace :size="12" justify="end" :wrap="false">
              <NButton @click="router.back()">取消</NButton>
              <NButton type="primary" :loading="saving" @click="save">
                {{ isEdit ? '保存修改' : '创建记录' }}
              </NButton>
            </NSpace>
          </div>
        </NForm>
      </div>
    </div>
  </NSpin>
</template>

<style scoped>
.field-record-form {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.form-card {
  padding: var(--space-lg);
  max-width: var(--form-max-width, 800px);
}

.section-title {
  margin: 0 0 var(--space-md);
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.section-title::before {
  content: '';
  width: 3px;
  height: 16px;
  background: var(--color-primary);
  border-radius: 2px;
}

.form-section {
  padding-left: 0;
}

.form-actions {
  margin-top: var(--space-lg);
  padding-top: var(--space-md);
  border-top: 1px solid var(--border-color);
}

@media (max-width: 768px) {
  .form-card {
    padding: var(--space-md);
  }

  .form-actions :deep(.n-space) {
    justify-content: stretch;
  }

  .form-actions :deep(.n-button) {
    flex: 1;
  }
}
</style>
