<script setup lang="ts">
import { computed } from 'vue'
import { NForm, NFormItem, NInput, NInputNumber, NSelect } from 'naive-ui'

export interface SchemaField {
  key: string
  type: string
  label?: string
  required?: boolean
  min?: number
  max?: number
  options?: string[]
}

const props = defineProps<{
  schema: { fields?: SchemaField[] } | null
  modelValue: Record<string, unknown>
}>()

const emit = defineEmits<{ 'update:modelValue': [value: Record<string, unknown>] }>()

const fields = computed(() => props.schema?.fields ?? [])

function update(key: string, val: unknown) {
  emit('update:modelValue', { ...props.modelValue, [key]: val })
}
</script>

<template>
  <NForm label-placement="top">
    <NFormItem
      v-for="field in fields"
      :key="field.key"
      :label="field.label ?? field.key"
      :required="field.required"
    >
      <NInputNumber
        v-if="field.type === 'number'"
        :value="(modelValue[field.key] as number) ?? null"
        :min="field.min"
        :max="field.max"
        :step="0.01"
        style="width: 100%"
        @update:value="update(field.key, $event)"
      />
      <NSelect
        v-else-if="field.options?.length"
        :value="(modelValue[field.key] as string) ?? null"
        :options="field.options.map((o) => ({ label: o, value: o }))"
        @update:value="update(field.key, $event)"
      />
      <NInput
        v-else
        :value="String(modelValue[field.key] ?? '')"
        @update:value="update(field.key, $event)"
      />
    </NFormItem>
  </NForm>
</template>
