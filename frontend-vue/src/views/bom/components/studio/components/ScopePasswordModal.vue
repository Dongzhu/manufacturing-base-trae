<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { NModal, NForm, NFormItem, NInput, NButton, NSpace, NAlert, useMessage } from 'naive-ui'
import { useBomStudioStore } from '@/stores/bomStudio'
import { bomSafetyApi } from '@/api/bom-safety'

const emit = defineEmits<{
  verified: [password: string]
}>()

const store = useBomStudioStore()
const message = useMessage()

const password = ref('')
const verifying = ref(false)
const error = ref('')
const failCount = ref(0)

const modalVisible = computed(() => store.scopePasswordModal.visible)

const actionLabelMap: Record<string, string> = {
  commit: '提交沙箱到主库',
  rollback: '回滚操作',
  approve: '审批通过',
  set_password: '设置作用域密码',
  property_save: '保存属性修改',
}

const actionLabel = computed(() => {
  const a = store.scopePasswordModal.action
  return actionLabelMap[a] || '敏感操作'
})

const title = computed(() => `作用域密码验证 — ${actionLabel.value}`)

watch(modalVisible, (v) => {
  if (v) {
    password.value = ''
    error.value = ''
    verifying.value = false
    failCount.value = 0
  }
})

async function handleConfirm() {
  if (!password.value || verifying.value) return
  const { scope, refId, action } = store.scopePasswordModal
  if (!scope || !refId) {
    error.value = '缺少作用域上下文，无法验证'
    return
  }
  verifying.value = true
  error.value = ''
  try {
    if (action === 'set_password') {
      await bomSafetyApi.setScopePassword(scope, refId, password.value)
    } else {
      await bomSafetyApi.verifyScopePassword(scope, refId, password.value)
    }
    emit('verified', password.value)
    message.success('作用域密码验证通过')
  } catch (e: any) {
    failCount.value++
    const msg = e?.response?.data?.message || e?.message || '验证失败'
    if (failCount.value >= 3) {
      error.value = `${msg}（连续错误 ${failCount.value} 次，会话已锁定，请稍后重试）`
    } else {
      error.value = `${msg}（剩余 ${3 - failCount.value} 次尝试）`
    }
  } finally {
    verifying.value = false
  }
}

function handleCancel() {
  store.closeScopePasswordModal()
}
</script>

<template>
  <NModal :show="modalVisible" preset="card" :title="title" :mask-closable="false"
    style="width: 420px; max-width: 92vw" @update:show="(v: boolean) => { if (!v) handleCancel() }">
    <NAlert type="warning" :bordered="false" style="margin-bottom: 16px">
      此操作（{{ actionLabel }}）需要验证作用域密码，确认无误后方可写回主库。
    </NAlert>

    <NForm @keyup.enter="handleConfirm">
      <NFormItem label="作用域">
        <span style="font-size: 13px">{{ store.scopePasswordModal.scope }} · {{ store.scopePasswordModal.refId }}</span>
      </NFormItem>
      <NFormItem label="作用域密码">
        <NInput v-model:value="password" type="password" show-password-on="click"
          placeholder="请输入作用域防篡改密码" />
      </NFormItem>
    </NForm>

    <div v-if="error" style="color: var(--color-error, #d03050); font-size: 13px; margin-top: 8px">
      {{ error }}
    </div>

    <template #footer>
      <NSpace justify="end">
        <NButton @click="handleCancel">取消</NButton>
        <NButton type="primary" :loading="verifying" :disabled="!password" @click="handleConfirm">
          确认验证
        </NButton>
      </NSpace>
    </template>
  </NModal>
</template>
