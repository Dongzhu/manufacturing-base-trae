<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import {
  NModal, NSpace, NButton, NInput, NSelect, NText, NDivider,
  NAlert, useMessage,
} from 'naive-ui'
import { useBomGuardStore } from '@/stores/bomGuardStore'
import BomRiskBadge from './BomRiskBadge.vue'

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ 'update:show': [boolean]; 'submitted': [string] }>()

const store = useBomGuardStore()
const message = useMessage()

const action = ref<string>('update')
const requestReason = ref<string>('')
const passwords = ref<string[]>([''])

const actionOptions = [
  { label: '新建 (create)', value: 'create' },
  { label: '编辑 (update)', value: 'update' },
  { label: '删除 (delete)', value: 'delete' },
  { label: '同步 (sync)', value: 'sync' },
  { label: '回滚 (rollback)', value: 'rollback' },
]

// 提交时实时拉取风险评估
async function refreshRisk() {
  if (!action.value) return
  try {
    const data = await store.permissionCheck(action.value)
    // 补齐密码输入框
    while (passwords.value.length < data.required_levels) passwords.value.push('')
    while (passwords.value.length > data.required_levels) passwords.value.pop()
  } catch {
    // 静默失败
  }
}

watch(() => props.show, async (v) => {
  if (v) {
    action.value = 'update'
    requestReason.value = ''
    passwords.value = ['']
    await refreshRisk()
  }
})

watch(action, () => refreshRisk())

const canSubmit = computed(() => {
  if (!requestReason.value.trim()) return false
  return passwords.value.every(p => p.length >= 4)
})

async function handleSubmit() {
  try {
    const res = await store.submitApproval({
      action: action.value,
      request_reason: requestReason.value,
      level_passwords: passwords.value,
    })
    message.success('审批请求已提交')
    emit('submitted', res.request.id)
    emit('update:show', false)
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '提交审核失败')
  }
}
</script>

<template>
  <NModal :show="show" @update:show="(v) => emit('update:show', v)" preset="card" style="width: 560px" :mask-closable="false">
    <template #header>
      <span class="dialog-title">📋 提交审核</span>
    </template>
    <NSpace vertical :size="14">
      <div class="row">
        <NText depth="3">操作类型</NText>
        <NSelect v-model:value="action" :options="actionOptions" style="margin-top: 4px" />
      </div>
      <div class="row">
        <NText depth="3">风险等级</NText>
        <div style="margin-top: 4px">
          <BomRiskBadge :level="store.riskLevel" :required-levels="store.requiredLevels" />
        </div>
      </div>
      <div class="row">
        <NText depth="3">申请说明</NText>
        <NInput v-model:value="requestReason" type="textarea" :rows="3" placeholder="说明本次操作的原因和影响范围" style="margin-top: 4px" />
      </div>
      <NDivider style="margin: 4px 0">
        <NText depth="3">审批密码</NText>
      </NDivider>
      <NAlert v-if="store.requiredLevels === 0" type="info" :show-icon="false">
        当前为低风险操作,无需密码即可提交
      </NAlert>
      <div v-for="(_, i) in passwords" :key="i" class="row">
        <NText :depth="3">第 {{ i + 1 }} 级密码</NText>
        <NInput
          v-model:value="passwords[i]"
          type="password"
          :placeholder="`请输入 ${i + 1} 级审批密码 (≥4 位)`"
          show-password-on="click"
          style="margin-top: 4px"
        />
      </div>
    </NSpace>
    <NDivider />
    <NSpace justify="end">
      <NButton @click="emit('update:show', false)">取消</NButton>
      <NButton type="primary" :loading="store.loading" :disabled="!canSubmit" @click="handleSubmit">提交审核</NButton>
    </NSpace>
  </NModal>
</template>

<style scoped>
.dialog-title { font-size: 16px; font-weight: 600; }
.row { display: block; }
</style>
