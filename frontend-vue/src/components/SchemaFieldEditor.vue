<script setup lang="ts">
import { NButton, NFormItem, NInput, NInputNumber, NSelect, NSpace } from 'naive-ui'
import type { SchemaField } from '@/api/quality'

const props = defineProps<{
  fields: SchemaField[]
}>()

const emit = defineEmits<{ 'update:fields': [value: SchemaField[]] }>()

const typeOptions = [
  { label: '数字', value: 'number' },
  { label: '文本', value: 'text' },
  { label: '选项', value: 'select' },
]

function update(idx: number, patch: Partial<SchemaField>) {
  const next = props.fields.map((f, i) => (i === idx ? { ...f, ...patch } : f))
  emit('update:fields', next)
}

function addField() {
  emit('update:fields', [
    ...props.fields,
    { key: `field_${props.fields.length + 1}`, type: 'text', label: '新字段', required: false },
  ])
}

function removeField(idx: number) {
  emit('update:fields', props.fields.filter((_, i) => i !== idx))
}

function moveField(idx: number, dir: -1 | 1) {
  const target = idx + dir
  if (target < 0 || target >= props.fields.length) return
  const next = [...props.fields]
  ;[next[idx], next[target]] = [next[target], next[idx]]
  emit('update:fields', next)
}
</script>

<template>
  <div class="schema-editor">
    <div v-for="(field, idx) in fields" :key="idx" class="schema-row glass-card">
      <NSpace vertical>
        <NSpace :wrap="true">
          <NFormItem label="标识" label-placement="top" style="min-width: 120px">
            <NInput :value="field.key" @update:value="update(idx, { key: $event })" />
          </NFormItem>
          <NFormItem label="标签" label-placement="top" style="min-width: 140px">
            <NInput :value="field.label ?? ''" @update:value="update(idx, { label: $event })" />
          </NFormItem>
          <NFormItem label="类型" label-placement="top" style="min-width: 100px">
            <NSelect :value="field.type" :options="typeOptions" @update:value="update(idx, { type: $event })" />
          </NFormItem>
        </NSpace>
        <NSpace v-if="field.type === 'number'" :wrap="true">
          <NFormItem label="最小值" label-placement="top">
            <NInputNumber :value="field.min ?? null" :step="0.01" @update:value="update(idx, { min: $event ?? undefined })" />
          </NFormItem>
          <NFormItem label="最大值" label-placement="top">
            <NInputNumber :value="field.max ?? null" :step="0.01" @update:value="update(idx, { max: $event ?? undefined })" />
          </NFormItem>
        </NSpace>
        <NFormItem v-if="field.type === 'select'" label="选项（逗号分隔）" label-placement="top">
          <NInput
            :value="(field.options ?? []).join(', ')"
            placeholder="合格, 不合格"
            @update:value="update(idx, { options: $event.split(/[,，]/).map((s) => s.trim()).filter(Boolean) })"
          />
        </NFormItem>
        <NSpace class="page-actions">
          <NButton :disabled="idx === 0" @click="moveField(idx, -1)">上移</NButton>
          <NButton :disabled="idx === fields.length - 1" @click="moveField(idx, 1)">下移</NButton>
          <NButton type="error" quaternary @click="removeField(idx)">删除</NButton>
        </NSpace>
      </NSpace>
    </div>
    <NButton dashed block @click="addField">+ 添加字段</NButton>
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
