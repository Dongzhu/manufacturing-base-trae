<script setup lang="ts">
/**
 * TemplateVariableInspector.vue
 *
 * 面板组件：展示当前模板可使用的所有变量、字段与示例值。
 *
 * - schemaFields：由 @/api/quality.ts 中 SchemaField 数组驱动
 * - sampleData：当前检验数据（用于在字段后显示示例值）
 *
 * 行为：
 * - 点击一个字段自动复制到剪贴板
 * - 若 emit 'insert'，同时向父组件抛出字段名
 */
import { computed } from 'vue'
import { NCard, NTag, NSpace, NButton, useMessage } from 'naive-ui'
import type { SchemaField } from '@/api/quality'

const props = withDefaults(
  defineProps<{
    schemaFields?: SchemaField[]
    sampleData?: Record<string, unknown>
  }>(),
  {
    schemaFields: () => [],
    sampleData: () => ({}),
  },
)

const emit = defineEmits<{
  insert: [field: string]
}>()

const message = useMessage()

// 分组：有数值/状态、文本
const structured = computed(() => {
  const fields = props.schemaFields || []
  if (fields.length === 0) {
    return []
  }
  // 将 sampleData 中的键也视为字段
  const keys = new Set<string>(fields.map((f) => f.key))
  const extras = Object.keys(props.sampleData || {})
    .filter((k) => !keys.has(k))
    .map((k) => ({ key: k, label: k, type: typeof (props.sampleData as Record<string, unknown>)[k] || 'string' } as SchemaField))
  return [...fields, ...extras]
})

function formatValue(val: unknown): string {
  if (val == null) return '—'
  if (typeof val === 'object') {
    try {
      return JSON.stringify(val)
    } catch {
      return String(val)
    }
  }
  return String(val)
}

function sampleOf(field: SchemaField): string {
  const data = props.sampleData || {}
  if (Object.prototype.hasOwnProperty.call(data, field.key)) {
    return formatValue(data[field.key])
  }
  if (field.defaultValue != null) return formatValue(field.defaultValue)
  return '—'}

async function copyToClipboard(field: SchemaField): Promise<void> {
  const snippet = '{{ .' + field.key + '}}'
  try {
    if (navigator && navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(snippet)
    } else {
      // 兼容老环境：使用临时 textarea
      const ta = document.createElement('textarea')
      ta.value = snippet
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    message.success('已复制：' + snippet)
    emit('insert', field.key)
  } catch {
    // 失败时降级：仍然向上游广播，由上层负责插入
    emit('insert', field.key)
    message.info('已选择字段：' + field.key)
  }
}

function typeTag(type: string): string {
  if (!type) return 'info'
  const t = String(type).toLowerCase()
  if (t.includes('number')) return 'warning'
  if (t.includes('bool')) return 'success'
  if (t.includes('string')) return 'info'
  return 'default'
}
</script>

<template>
  <n-card size="small" title="模板字段一览" :bordered="true">
    <div v-if="structured.length === 0" class="tvi-empty">
      暂无字段。点击下方按钮可从示例数据中提取字段。
    </div>
    <div v-else class="tvi-list">
      <div v-for="field in structured" :key="field.key" class="tvi-item" @click="() => copyToClipboard(field)">
        <div class="tvi-head">
          <span class="tvi-key" v-text="'{{ .' + field.key + '}}'"></span>
          <n-tag :type="(typeTag(field.type) as any)" size="small" round>{{ field.type }}</n-tag>
        </div>
        <div class="tvi-label" v-if="field.label && field.label !== field.key">{{ field.label }}</div>
        <div class="tvi-sample">
          <span class="tvi-sample-k">示例：</span>
          <span class="tvi-sample-v">{{ sampleOf(field) }}</span>
        </div>
      </div>
    </div>

    <template #footer>
      <n-space justify="space-between" align="center">
        <span class="tvi-count">共 {{ structured.length }} 个字段</span>
        <n-button size="small" @click="() => message.info('点击字段即可复制 {{ .字段名 }}')">提示</n-button>
      </n-space>
    </template>
  </n-card>
</template>

<style scoped>
.tvi-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 380px;
  overflow: auto;
}
.tvi-item {
  padding: 8px 10px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  cursor: pointer;
  background: #fff;
  transition: border-color 0.15s, background 0.15s;
}
.tvi-item:hover {
  border-color: #165dff;
  background: rgba(22, 93, 255, 0.04);
}
.tvi-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.tvi-key {
  font-family: 'SFMono-Regular', Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: #00b42a;
  font-weight: 600;
}
.tvi-label {
  font-size: 12px;
  color: #4e5969;
  margin-top: 4px;
}
.tvi-sample {
  margin-top: 4px;
  font-size: 12px;
  color: #86909c;
}
.tvi-sample-v {
  color: #1d2129;
  word-break: break-all;
}
.tvi-count {
  font-size: 12px;
  color: #86909c;
}
.tvi-empty {
  padding: 24px 12px;
  text-align: center;
  color: #86909c;
  font-size: 13px;
}
</style>
