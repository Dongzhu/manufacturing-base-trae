<script setup lang="ts">
import { ref, computed } from 'vue'
import { NSelect, NSpace, NButton, NCard, NTag, NTooltip, useMessage } from 'naive-ui'
import { REPORT_TEMPLATE_VARIABLES, insertTemplateVariable } from '@/config/reportVariables'

const props = defineProps<{
  entityType: string
  modelValue: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const message = useMessage()
const selectedVar = ref<string>('')
const showVariables = ref(true)

const availableVariables = computed(() => {
  return REPORT_TEMPLATE_VARIABLES[props.entityType] || []
})

const variableOptions = computed(() => {
  return availableVariables.value.map((v) => ({
    value: v.name,
    label: `${v.name} - ${v.desc}`,
  }))
})

function insertVariable() {
  if (!selectedVar.value) {
    message.warning('请先选择一个变量')
    return
  }
  const newContent = insertTemplateVariable(props.modelValue, selectedVar.value)
  emit('update:modelValue', newContent)
  selectedVar.value = ''
  message.success('变量已插入')
}

function insertAllVariables() {
  let content = props.modelValue
  availableVariables.value.forEach((v) => {
    content = insertTemplateVariable(content, v.name)
  })
  emit('update:modelValue', content)
  message.success(`已插入 ${availableVariables.value.length} 个变量`)
}

function quickInsert(name: string) {
  const newContent = insertTemplateVariable(props.modelValue, name)
  emit('update:modelValue', newContent)
  message.success(`已插入变量: ${name}`)
}

const varFormatExample = '{{.变量名}}'
const varExample = '{{.ContractNo}}'
const loopExample = '{{range $key, $value := .Measurements}}...{{end}}'

const entityTypeName = computed(() => {
  const names: Record<string, string> = {
    quality_report: '质检报告',
    purchase_order: '采购单',
    shipment: '发货单',
    acceptance_report: '验收报告',
  }
  return names[props.entityType] || props.entityType
})
</script>

<template>
  <div class="variable-selector">
    <NSpace :wrap="true" align="center" class="selector-header">
      <NSelect v-model:value="selectedVar"
        :options="variableOptions"
        placeholder="选择模板变量" style="min-width: 200px"
        clearable
      />
      <NButton @click="insertVariable" type="primary" :disabled="!selectedVar">
        插入变量
      </NButton>
      <NButton @click="insertAllVariables" :disabled="availableVariables.length === 0">
        插入全部变量
      </NButton>
      <NButton @click="showVariables = !showVariables" text>
        {{ showVariables ? '收起变量列表': '展开变量列表'}}
      </NButton>
    </NSpace>
    
    <NCard v-if="showVariables && availableVariables.length > 0" class="variables-panel">
      <template #header>
        <NSpace>
          <span class="panel-title">{{ entityTypeName }}可用变量</span>
          <NTag type="info" round>{{ availableVariables.length }} 个变量</NTag>
        </NSpace>
      </template>
      <div class="variables-grid">
        <NTooltip v-for="v in availableVariables" :key="v.name" trigger="hover" :content="v.desc">
          <div
class="variable-item" :title="`${v.name} - ${v.desc}`"
            @click="quickInsert(v.name)"
          >
            <code class="var-name">{{ v.name }}</code>
            <span class="var-desc">{{ v.desc }}</span>
            <NTag class="var-tag" type="primary" size="small">点击插入</NTag>
          </div>
        </NTooltip>
      </div>
      <div class="usage-hint">
        <strong>使用说明：</strong>
        <p>变量格式：<code v-text="varFormatExample"></code>，例如 <code v-text="varExample"></code> 将渲染为合同号</p>
        <p>复杂类型变量（如Items、Measurements）可使用循环遍历：<code v-text="loopExample"></code></p>
      </div>
    </NCard>
    
    <div v-if="availableVariables.length === 0" class="empty-hint">
      当前实体类型暂无可供使用的变量
    </div>
  </div>
</template>

<style scoped>
.variable-selector {
  padding: 12px;
  background: #f8f9fa;
  border-radius: 8px;
  margin-bottom: 12px;
}

.selector-header {
  margin-bottom: 12px;
}

.variables-panel {
  margin-top: 8px;
}

.panel-title {
  font-weight: 600;
}

.variables-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  padding: 8px 0;
}

.variable-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #fff;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.variable-item:hover {
  background: #e3f2fd;
  border-color: #1a73e8;
}

.var-name {
  font-family: monospace;
  font-size: 13px;
  color: #1a73e8;
  font-weight: 500;
}

.var-desc {
  font-size: 12px;
  color: #666;
}

.var-tag {
  font-size: 10px;
  padding: 2px 6px;
}

.usage-hint {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px dashed #e0e0e0;
  font-size: 13px;
  color: #666;
}

.usage-hint code {
  background: #f1f3f4;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
}

.empty-hint {
  text-align: center;
  padding: 16px;
  color: #999;
  font-size: 14px;
}
</style>