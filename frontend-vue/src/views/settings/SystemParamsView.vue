<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton, NCard, NForm, NFormItem, NInput, NSwitch, NSpin, NGrid, NGi, useMessage,
} from 'naive-ui'
import { listSettings, updateSettings, SETTING_CATEGORY_LABELS, type SystemSetting } from '@/api/settings'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const message = useMessage()
const auth = useAuthStore()

const loading = ref(true)
const saving = ref(false)
const settings = ref<SystemSetting[]>([])
const formValues = ref<Record<string, string>>({})

const canEdit = computed(() =>
  auth.user?.roles?.some((r) => ['admin', 'super_admin'].includes(r)) ||
  auth.user?.permissions?.includes('system:admin'),
)

const grouped = computed(() => {
  const map = new Map<string, SystemSetting[]>()
  for (const s of settings.value) {
    const list = map.get(s.category) ?? []
    list.push(s)
    map.set(s.category, list)
  }
  return [...map.entries()].map(([category, items]) => ({
    category,
    label: SETTING_CATEGORY_LABELS[category] ?? category,
    items,
  }))
})

async function load() {
  loading.value = true
  try {
    settings.value = await listSettings()
    const values: Record<string, string> = {}
    for (const s of settings.value) values[s.key] = s.value
    formValues.value = values
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    settings.value = await updateSettings(formValues.value)
    message.success('系统参数已保存')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <NButton quaternary class="page-back" @click="router.push({ name: 'settings' })">← 返回设置</NButton>
        <h2>🔧 系统参数</h2>
        <p class="subtitle">编号规则、通知策略与集成配置（{{ canEdit ? '可编辑' : '只读' }}）</p>
      </div>
      <NButton v-if="canEdit" type="primary" :loading="saving" @click="save">保存</NButton>
    </header>

    <NSpin :show="loading">
      <NGrid :cols="1" :y-gap="12">
        <NGi v-for="group in grouped" :key="group.category">
          <NCard class="glass-card" :title="group.label" :bordered="false">
            <NForm label-placement="left" :label-width="140">
              <NFormItem
                v-for="item in group.items"
                :key="item.key"
                :label="item.label"
                :feedback="item.description"
              >
                <NSwitch
                  v-if="item.value_type === 'boolean'"
                  :value="formValues[item.key] === 'true'"
                  :disabled="!canEdit"
                  @update:value="(v: boolean) => { formValues[item.key] = v ? 'true' : 'false' }"
                />
                <NInput
                  v-else
                  v-model:value="formValues[item.key]"
                  :disabled="!canEdit"
                  :placeholder="item.description"
                />
              </NFormItem>
            </NForm>
          </NCard>
        </NGi>
      </NGrid>
    </NSpin>
  </div>
</template>
