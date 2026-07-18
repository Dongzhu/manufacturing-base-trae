<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NModal, NInput } from 'naive-ui'

defineProps<{ loading?: boolean; disabled?: boolean; label?: string }>()
const emit = defineEmits<{ revise: [reason: string] }>()

const show = ref(false)
const reason = ref('')

function open() {
  reason.value = ''
  show.value = true
}

function submit() {
  emit('revise', reason.value.trim())
  show.value = false
}

defineExpose({ open })
</script>

<template>
  <NButton :disabled="disabled" :loading="loading" type="warning" ghost @click="open">
    {{ label ?? '退回修正' }}
  </NButton>
  <NModal v-model:show="show" preset="dialog" title="退回修正" positive-text="确认退回" @positive-click="submit">
    <NInput v-model:value="reason" type="textarea" placeholder="修正原因（可选）" :rows="3" />
  </NModal>
</template>
