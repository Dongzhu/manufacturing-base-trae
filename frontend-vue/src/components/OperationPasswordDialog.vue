<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { NModal, NForm, NFormItem, NInput, NButton, NSpace, NAlert, useMessage } from 'naive-ui'
import { verifyOperationPassword, setOperationPassword, getOperationPasswordStatus } from '@/api/auth'

const props = defineProps<{
  show: boolean
  /** verify: 敏感操作前验证密码; setup: 首次设置/修改操作密码 */
  mode: 'verify' | 'setup'
  /** 验证模式下的操作描述，如"BOM 保存"、"删除 BOM" */
  actionLabel?: string
}>()

const emit = defineEmits<{
  'update:show': [val: boolean]
  /** 验证成功时返回操作密码，供调用方加入请求头 */
  success: [operationPassword: string]
  cancel: []
}>()

const message = useMessage()
const password = ref('')
const loginPassword = ref('')
const oldPassword = ref('')
const verifying = ref(false)
const error = ref('')
const hasOperationPassword = ref(true)

watch(() => props.show, async (v) => {
  if (v) {
    password.value = ''
    loginPassword.value = ''
    oldPassword.value = ''
    error.value = ''
    verifying.value = false
    // 验证模式下检查是否已设置操作密码
    if (props.mode === 'verify') {
      try {
        const r: any = await getOperationPasswordStatus()
        hasOperationPassword.value = r?.has_operation_password ?? false
        if (!hasOperationPassword.value) {
          error.value = '操作密码未设置，请先在用户设置中配置操作密码'
        }
      } catch {
        // 状态查询失败不阻塞
      }
    }
  }
})

const title = computed(() => props.mode === 'setup' ? '设置操作密码' : '操作密码验证')
const canSubmit = computed(() => {
  if (props.mode === 'verify') return password.value.length >= 4 && hasOperationPassword.value
  return password.value.length >= 4 && loginPassword.value.length >= 1
})

async function handleConfirm() {
  if (!canSubmit.value || verifying.value) return
  verifying.value = true
  error.value = ''
  try {
    if (props.mode === 'verify') {
      await verifyOperationPassword(password.value)
      emit('success', password.value)
      emit('update:show', false)
      message.success('操作密码验证通过')
    } else {
      await setOperationPassword({
        new_operation_password: password.value,
        login_password: loginPassword.value,
        old_password: oldPassword.value || undefined,
      })
      emit('success', password.value)
      emit('update:show', false)
      message.success('操作密码设置成功')
    }
  } catch (e: any) {
    error.value = e?.response?.data?.message || e?.message || '操作失败'
  } finally {
    verifying.value = false
  }
}

function handleCancel() {
  emit('cancel')
  emit('update:show', false)
}
</script>

<template>
  <NModal :show="show" preset="card" :title="title" :mask-closable="false"
    style="width: 420px; max-width: 92vw" @update:show="(v) => emit('update:show', v)">
    <NAlert v-if="mode === 'verify' && actionLabel" type="warning" :bordered="false" style="margin-bottom: 16px">
      此操作为敏感操作（{{ actionLabel }}），请输入操作密码以确认。
    </NAlert>
    <NAlert v-if="mode === 'setup'" type="info" :bordered="false" style="margin-bottom: 16px">
      操作密码用于 BOM 写回/删除/拆解等敏感操作的二次验证，防止数据被误改或篡改。
    </NAlert>

    <NForm @keyup.enter="handleConfirm">
      <NFormItem v-if="mode === 'setup' && hasOperationPassword" label="旧操作密码">
        <NInput v-model:value="oldPassword" type="password" show-password-on="click"
          placeholder="首次设置可留空，修改时需填写" />
      </NFormItem>
      <NFormItem :label="mode === 'setup' ? '新操作密码' : '操作密码'">
        <NInput v-model:value="password" type="password" show-password-on="click"
          placeholder="请输入操作密码（4-64位）" />
      </NFormItem>
      <NFormItem v-if="mode === 'setup'" label="登录密码确认">
        <NInput v-model:value="loginPassword" type="password" show-password-on="click"
          placeholder="请输入登录密码以确认身份" />
      </NFormItem>
    </NForm>

    <div v-if="error" style="color: var(--color-error, #d03050); font-size: 13px; margin-top: 8px">
      {{ error }}
    </div>

    <template #footer>
      <NSpace justify="end">
        <NButton @click="handleCancel">取消</NButton>
        <NButton type="primary" :loading="verifying" :disabled="!canSubmit" @click="handleConfirm">
          {{ mode === 'setup' ? '确认设置' : '确认' }}
        </NButton>
      </NSpace>
    </template>
  </NModal>
</template>
