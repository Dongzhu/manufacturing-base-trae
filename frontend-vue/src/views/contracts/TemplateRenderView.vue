<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NCard, NSpace, NButton, NTag, NForm, NFormItem, NInput, NEmpty,
  NSpin, NDivider, NAlert, NGrid, NGi, useMessage,
} from 'naive-ui'
import {
  listTemplateVars, renderTemplate, createContractFromTemplate, listActiveTemplates,
  VAR_TYPE_LABELS, VAR_GROUP_LABELS,
  type ContractTemplateVar,
} from '@/api/contract'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(false)
const acting = ref(false)
const templateId = computed(() => route.params.id as string)
const vars = ref<ContractTemplateVar[]>([])
const variableValues = ref<Record<string, string>>({})
const renderedHTML = ref('')
const renderResult = ref<{ replaced: number; unresolved: string[] } | null>(null)
const activeTemplates = ref<unknown[]>([])

async function load() {
  loading.value = true
  try {
    if (templateId.value && templateId.value !== 'new') {
      vars.value = (await listTemplateVars(templateId.value)) ?? []
      for (const v of vars.value) {
        if (v.default_value) {
          variableValues.value[v.var_key ?? v.key] = v.default_value
        }
      }
      await doRender()
    } else {
      activeTemplates.value = (await listActiveTemplates()) ?? []
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function doRender() {
  if (!templateId.value || templateId.value === 'new') return
  try {
    const result = await renderTemplate(templateId.value, variableValues.value)
    renderedHTML.value = result.html
    renderResult.value = { replaced: result.replaced, unresolved: result.unresolved }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '渲染失败')
  }
}

async function handleCreateContract() {
  acting.value = true
  try {
    const contract = await createContractFromTemplate(templateId.value, variableValues.value)
    message.success('合同已创建')
    router.push({ name: 'contract-editor', params: { id: contract.id } })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '创建失败')
  } finally {
    acting.value = false
  }
}

const groupedVars = computed(() => {
  const groups: Record<string, ContractTemplateVar[]> = {}
  for (const v of vars.value) {
    const g = v.var_group || 'other'
    if (!groups[g]) groups[g] = []
    groups[g].push(v)
  }
  return groups
})

onMounted(load)
</script>

<template>
  <div class="page template-render-page">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">&larr; 返回</NButton>
        <h2>合同模板渲染</h2>
      </div>
      <NSpace :wrap="true" :size="12" class="page-actions render-actions">
        <NButton v-if="templateId !== 'new'" @click="doRender">重新渲染</NButton>
        <NButton v-if="templateId !== 'new'" type="primary" :loading="acting" @click="handleCreateContract">
          创建合同
        </NButton>
      </NSpace>
    </header>

    <NAlert type="info" :show-icon="true" class="mb-md">
      选择模板 → 填写变量 → 预览渲染 → 创建合同
    </NAlert>

    <NSpin :show="loading">
      <div v-if="templateId === 'new'" class="template-select-section">
        <div class="glass-card section">
          <h3>选择活跃模板</h3>
          <NEmpty v-if="!activeTemplates.length" description="暂无活跃模板" class="empty-state" />
          <div v-else class="template-list">
            <div
              v-for="tpl in activeTemplates"
              :key="(tpl as any).id"
              class="template-item"
              @click="router.push({ name: 'contract-template-render', params: { id: (tpl as any).id } })"
            >
              <div class="tpl-icon">📋</div>
              <div class="tpl-info">
                <div class="tpl-name">{{ (tpl as any).template_name }}</div>
                <div class="tpl-code">{{ (tpl as any).template_code }}</div>
              </div>
              <NTag size="small" type="success" round>已发布</NTag>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="render-layout">
        <div class="glass-card section vars-panel">
          <h3>变量填写</h3>
          <NEmpty v-if="!vars.length" description="该模板未定义变量" class="empty-state--compact" />
          <NForm v-else label-placement="top" class="vars-form">
            <template v-for="(groupVars, groupKey) in groupedVars" :key="groupKey">
              <NDivider title-placement="left" class="group-divider">
                {{ VAR_GROUP_LABELS[groupKey] ?? groupKey }}
              </NDivider>
              <NGrid :cols="isMobile ? 1 : 2" :x-gap="16" :y-gap="4">
                <NGi v-for="v in groupVars" :key="v.id">
                  <NFormItem
                    :label="`${v.var_label} ({{ v.var_key }})`"
                    class="var-form-item"
                  >
                    <NInput
                      v-model:value="variableValues[v.var_key ?? v.key]"
                      :placeholder="`${VAR_TYPE_LABELS[v.var_type ?? v.type] ?? v.var_type ?? v.type}${v.default_value ? ' / 默认: ' + v.default_value : ''}`"
                      @blur="doRender"
                      clearable
                    />
                  </NFormItem>
                </NGi>
              </NGrid>
            </template>
          </NForm>
        </div>

        <div class="glass-card section preview-panel">
          <h3>渲染预览</h3>
          <div v-if="renderResult" class="render-stats">
            <NTag size="small" type="success" round>已替换 {{ renderResult.replaced }} 个变量</NTag>
            <NTag
              v-if="renderResult.unresolved.length"
              size="small"
              type="warning"
              round
            >
              未解析 {{ renderResult.unresolved.length }} 个
            </NTag>
          </div>
          <div v-if="renderedHTML" class="rendered-html" v-html="renderedHTML"></div>
          <NEmpty v-else description="请填写变量后查看渲染结果" class="empty-state--compact" />
        </div>
      </div>

      <div v-if="templateId !== 'new' && !isMobile" class="form-footer-actions">
        <NSpace justify="end" :size="12">
          <NButton @click="router.back()">取消</NButton>
          <NButton type="primary" :loading="acting" @click="handleCreateContract">创建合同</NButton>
        </NSpace>
      </div>
    </NSpin>
  </div>
</template>

<style scoped>
.template-render-page {
  padding: 0;
}

.mb-md {
  margin-bottom: var(--space-md);
  border-radius: var(--radius-md);
}

.empty-state {
  padding: var(--space-xl) 0;
}

.empty-state--compact {
  padding: var(--space-lg) 0;
}

.template-select-section {
  max-width: 960px;
}

.template-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--space-md);
  margin-top: var(--space-md);
}

.template-item {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-md);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  background: var(--color-card-bg);
  cursor: pointer;
  transition: all 0.2s ease;
}

.template-item:hover {
  border-color: var(--color-primary);
  background: var(--color-primary-light);
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.tpl-icon {
  font-size: 32px;
  flex-shrink: 0;
}

.tpl-info {
  flex: 1;
  min-width: 0;
}

.tpl-name {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tpl-code {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-family: 'Cascadia Code', 'Consolas', 'Monaco', monospace;
}

.render-layout {
  display: grid;
  grid-template-columns: 380px 1fr;
  gap: var(--space-md);
}

@media (max-width: 1023px) {
  .render-layout {
    grid-template-columns: 1fr;
  }
}

.vars-panel,
.preview-panel {
  display: flex;
  flex-direction: column;
}

.vars-form {
  margin-top: var(--space-sm);
}

.group-divider {
  margin: var(--space-md) 0 var(--space-sm);
  font-weight: 600;
}

.var-form-item {
  margin-bottom: var(--space-sm);
}

.render-stats {
  display: flex;
  gap: var(--space-sm);
  margin-bottom: var(--space-md);
  flex-wrap: wrap;
  padding-bottom: var(--space-sm);
  border-bottom: 1px solid var(--border-color-light);
}

.rendered-html {
  padding: var(--space-lg);
  line-height: 1.9;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  min-height: 400px;
  background: var(--color-card-bg);
  font-size: var(--font-size-base);
  overflow-y: auto;
  max-height: 70vh;
}

.rendered-html :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: var(--space-md) 0;
}

.rendered-html :deep(td),
.rendered-html :deep(th) {
  border: 1px solid var(--border-color);
  padding: var(--space-sm) var(--space-md);
}

.rendered-html :deep(th) {
  background: var(--color-bg-hover);
  font-weight: 600;
}

.rendered-html :deep(p) {
  margin: var(--space-sm) 0;
}

.form-footer-actions {
  margin-top: var(--space-lg);
  padding: var(--space-md) 0;
  border-top: 1px solid var(--border-color-light);
}

.render-actions {
  display: flex;
}

@media (max-width: 767px) {
  .render-actions {
    display: none;
  }
}
</style>
