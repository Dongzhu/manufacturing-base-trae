<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { NModal, NSpace, NRadioGroup, NRadio, NButton, NTag, NSpin, NEmpty } from 'naive-ui'
import { bomScopeAPI } from '@/api/bom-scope'

defineProps<{
  show: boolean
  productCode?: string
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'select', templateId: string): void
}>()

// v2.1 P2: 从后端 listConfigTemplates 拉取
const builtInTemplates = [
  { id: 'auto', label: '自动推荐', desc: '系统根据当前产品类型自动填充标准BOM模板', recommended: true, kind: 'builtin' },
  { id: 'blank', label: '空白BOM', desc: '手动逐行添加物料，适用于特殊定制产品', recommended: false, kind: 'builtin' },
]

const serverTemplates = ref<Array<{ id: string; label: string; desc: string; recommended: boolean; kind: 'server' }>>([])
const loading = ref(false)
const loadError = ref<string | null>(null)
const selected = ref('auto')

const templates = computed(() => [...builtInTemplates, ...serverTemplates.value])
const selectedTemplate = computed(() => templates.value.find(t => t.id === selected.value))

async function loadServerTemplates() {
  loading.value = true
  loadError.value = null
  try {
    const res: any = await bomScopeAPI.listConfigTemplates()
    const list = Array.isArray(res) ? res : (res?.items || [])
    serverTemplates.value = (Array.isArray(list) ? list : []).map((t: any) => ({
      id: `tpl_${t.id}`,
      label: t.name || t.code || `模板 ${t.id}`,
      desc: t.description || t.tags || `${t.scope || 'product'} · ${t.industry_type || 'manufacturing'}`,
      recommended: false,
      kind: 'server',
    }))
  } catch (err: any) {
    console.error('[BomTemplatePicker] 加载模板失败:', err)
    loadError.value = err?.message || '加载模板失败'
  } finally {
    loading.value = false
  }
}

function handleConfirm() {
  emit('select', selected.value)
  emit('update:show', false)
}

function handleCancel() {
  emit('update:show', false)
}

onMounted(() => {
  loadServerTemplates()
})
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    title="选择 BOM 创建方式" style="max-width: 560px" @update:show="handleCancel"
    class="template-picker-modal"
  >
    <div class="template-picker-content">
      <p class="picker-hint">
        当前产品：<code>{{ productCode || '未选择产品'}}</code>
      </p>

      <div v-if="loading" class="picker-loading">
        <n-spin size="small" />
        <span>正在加载模板…</span>
      </div>

      <template v-else>
        <NRadioGroup v-model:value="selected" class="template-radio-group">
          <NSpace vertical :size="12" class="template-list">
            <div v-for="t in templates"  :key="t.id"
class="template-card" :class="{ 'is-selected': selected === t.id, 'is-recommended': t.recommended }"
              @click="selected = t.id"
            >
              <div class="template-card-header">
                <NRadio :value="t.id" class="template-radio">
                  <NSpace align="center" :size="12">
                    <div class="template-icon-wrapper" :class="{ 'is-recommended': t.recommended }">
                      <span class="template-icon">{{ t.recommended ? '✨': (t.kind === 'server' ? '📚' : '📄')}}</span>
                    </div>
                    <div class="template-info">
                      <span class="template-label">{{ t.label }}</span>
                      <NTag v-if="t.recommended" type="success" size="tiny" :bordered="false">推荐</NTag>
                      <NTag v-else-if="t.kind === 'server'" type="info" size="tiny" :bordered="false">已有模板</NTag>
                    </div>
                  </NSpace>
                </NRadio>
              </div>
              <p class="template-desc">{{ t.desc }}</p>
            </div>
          </NSpace>
        </NRadioGroup>

        <NEmpty v-if="serverTemplates.length === 0 && !loadError" size="small" description="暂无可用模板（自动推荐/空白BOM 仍可用）" style="margin-top: 12px" />
        <NEmpty v-else-if="loadError" size="small" :description="`模板加载失败：${loadError}`" style="margin-top: 12px">
          <template #extra>
            <NButton size="small" @click="loadServerTemplates">重试</NButton>
          </template>
        </NEmpty>
      </template>
    </div>

    <template #footer>
      <NSpace justify="end" class="footer-actions">
        <NButton size="small" @click="handleCancel">取消</NButton>
        <NButton type="primary" size="small" @click="handleConfirm" :disabled="!selectedTemplate">
          确认创建
        </NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped>
.template-picker-modal :deep(.n-modal-body) {
  padding: var(--space-md);
}

.template-picker-content {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.picker-loading {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
  font-size: 13px;
  color: var(--text-secondary, #888);
}

.picker-hint {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin: 0;
  padding: var(--space-sm);
  background: rgba(255, 255, 255, 0.03);
  border-radius: var(--radius-sm);
}

.template-radio-group {
  width: 100%;
}

.template-list {
  width: 100%;
}

.template-card {
  padding: var(--space-md);
  border: 2px solid transparent;
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s ease;
  background: rgba(255, 255, 255, 0.03);
}

.template-card:hover {
  background: rgba(255, 255, 255, 0.06);
  border-color: var(--glass-border);
}

.template-card.is-selected {
  border-color: var(--color-primary);
  background: rgba(99, 226, 183, 0.08);
}

.template-card.is-recommended {
  border-color: rgba(0, 180, 42, 0.2);
}

.template-card-header {
  display: flex;
  align-items: center;
}

.template-icon-wrapper {
  width: 36px;
  height: 36px;
  border-radius: var(--radius-md);
  background: rgba(255, 255, 255, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
}

.template-icon-wrapper.is-recommended {
  background: rgba(0, 180, 42, 0.15);
}

.template-icon {
  font-size: 18px;
}

.template-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.template-label {
  font-weight: 600;
  font-size: var(--font-size-base);
}

.template-desc {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin: 8px 0 0 44px;
  line-height: 1.5;
}

.footer-actions {
  padding-top: var(--space-sm);
  border-top: 1px solid var(--glass-border);
}

@media (max-width: 767px) {
  .template-card {
    padding: var(--space-sm);
  }

  .template-desc {
    margin-left: 0;
    padding-left: 44px;
  }
}
</style>
