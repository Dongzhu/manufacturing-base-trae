<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  NModal, NSpace, NButton, NInput, NText, NDivider,
  NSwitch, useMessage,
} from 'naive-ui'
import { useBomGuardStore } from '@/stores/bomGuardStore'

const props = defineProps<{ show: boolean; level: number }>()
const emit = defineEmits<{ 'update:show': [boolean]; 'submitted': [boolean] }>()

const store = useBomGuardStore()
const message = useMessage()

const password = ref<string>('')
const comment = ref<string>('')
const approve = ref<boolean>(true)

watch(() => props.show, (v) => {
  if (v) {
    password.value = ''
    comment.value = ''
    approve.value = true
  }
})

async function handleSubmit() {
  if (password.value.length < 4) {
    message.warning('密码至少 4 位')
    return
  }
  try {
    const res = await store.submitStep({
      level: props.level,
      password: password.value,
      comment: comment.value,
      approve: approve.value,
    })
    message.success(approve.value ? '已批准' : '已驳回')
    emit('submitted', res.all_approved)
    emit('update:show', false)
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '提交失败')
  }
}
</script>

<template>
  <NModal :show="show" @update:show="(v) => emit('update:show', v)" preset="card" style="width: 480px" :mask-closable="false">
    <template #header>
      <span class="dialog-title">🧑‍⚖️ 第 {{ level }} 级审批</span>
    </template>
    <NSpace vertical :size="14">
      <NText depth="3">审批结果</NText>
      <NSwitch v-model:value="approve" :rail-style="() => ({ background: approve ? '#10b981' : '#ef4444' })">
        <template #checked>批准</template>
        <template #unchecked>驳回</template>
      </NSwitch>
      <div>
        <NText depth="3">审批密码</NText>
        <NInput v-model:value="password" type="password" show-password-on="click" placeholder="请输入该级别审批密码" style="margin-top: 4px" />
      </div>
      <div>
        <NText depth="3">审批意见</NText>
        <NInput v-model:value="comment" type="textarea" :rows="3" placeholder="请说明审批理由" style="margin-top: 4px" />
      </div>
    </NSpace>
    <NDivider />
    <NSpace justify="end">
      <NButton @click="emit('update:show', false)">取消</NButton>
      <NButton :type="approve ? 'primary' : 'error'" :loading="store.loading" @click="handleSubmit">
        {{ approve ? '确认批准' : '确认驳回' }}
      </NButton>
    </NSpace>
  </NModal>
</template>

<style scoped>
.dialog-title { font-size: 16px; font-weight: 600; }
</style>
