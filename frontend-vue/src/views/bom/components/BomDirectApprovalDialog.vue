<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  NModal, NSpace, NButton, NInput, NText, NTag, NDescriptions,
  NDescriptionsItem, NDivider, NSwitch, NSpin, NAlert, NSteps, NStep, useMessage,
} from 'naive-ui'
import { useBomWriteGuard } from '@/composables/useBomWriteGuard'

const guard = useBomWriteGuard()
const message = useMessage()

// 分级密码输入(创建审批时)
const levelPasswords = ref<string[]>([])
const requestReason = ref('')
// 审批密码输入(审批步骤时)
const approvePassword = ref('')
const approveComment = ref('')
const approveSwitch = ref(true)

// 是否处于"创建审批"阶段(尚无 requestId)
const isCreatePhase = computed(() => !guard.approval.requestId)

// 风险等级标签颜色
const riskTagType = computed(() => {
  switch (guard.approval.riskLevel) {
    case 'low': return 'success'
    case 'mid': return 'warning'
    case 'high': return 'error'
    default: return 'default'
  }
})

// 审批状态标签颜色
const statusTagType = computed(() => {
  switch (guard.approval.status) {
    case 'approved': return 'success'
    case 'pending':
    case 'reviewing': return 'warning'
    case 'rejected':
    case 'canceled': return 'error'
    default: return 'default'
  }
})

// 审批进度步骤(NSteps 组件用)
const progressSteps = computed(() => {
  const total = guard.approval.requiredLevels
  const steps: Array<{ title: string; status: 'process' | 'finish' | 'error' | 'wait'; description: string }> = []
  const statuses = guard.stepStatuses.value
  for (let i = 1; i <= total; i++) {
    const s = statuses.find(x => x.level === i)
    let status: 'process' | 'finish' | 'error' | 'wait' = 'wait'
    let desc = '等待审批'
    if (s) {
      if (s.status === 'approved') { status = 'finish'; desc = '已批准' }
      else if (s.status === 'rejected') { status = 'error'; desc = '已驳回' }
      else { status = 'process'; desc = '审批中' }
    } else if (i === guard.approval.currentLevel) {
      status = 'process'
      desc = '当前层级'
    }
    steps.push({ title: `第 ${i} 级`, status, description: desc })
  }
  return steps
})

// 当前操作描述
const actionLabel = computed(() => {
  const action = guard.pendingWrite.value?.action || ''
  const labels: Record<string, string> = {
    create: '创建',
    update: '更新',
    delete: '删除',
    sync: '同步',
    rollback: '回滚',
    batch_update: '批量更新',
    batch_delete: '批量删除',
    decompose: '拆解',
    inherit: '继承',
    assemble: '组装',
    override: '覆盖',
  }
  return labels[action] || action
})

// 监听对话框打开,重置表单
watch(() => guard.dialogVisible.value, (visible) => {
  if (visible) {
    levelPasswords.value = []
    requestReason.value = ''
    approvePassword.value = ''
    approveComment.value = ''
    approveSwitch.value = true
  }
})

// 创建审批请求
async function handleCreateApproval() {
  // 初次创建时 requiredLevels 还未知,用户至少输入1个密码
  if (levelPasswords.value.length === 0) {
    message.warning('请至少输入1级审批密码')
    return
  }
  for (let i = 0; i < levelPasswords.value.length; i++) {
    if (levelPasswords.value[i].length < 4) {
      message.warning(`第 ${i + 1} 级密码至少 4 位`)
      return
    }
  }
  try {
    await guard.createApproval(levelPasswords.value)
    message.success('审批请求已创建')
    // 如果低风险自审通过,guardedWrite 会自动重试
  } catch {
    // 错误已在 composable 中设置 errorMsg
  }
}

// 提交审批步骤
async function handleSubmitApproval() {
  if (approvePassword.value.length < 4) {
    message.warning('密码至少 4 位')
    return
  }
  try {
    await guard.submitApproval(
      guard.approval.currentLevel,
      approvePassword.value,
      approveSwitch.value,
      approveComment.value,
    )
    if (guard.approval.status === 'approved') {
      message.success('审批通过,操作已执行')
    }
  } catch {
    // 错误已在 composable 中设置 errorMsg
  }
}

// 取消
async function handleCancel() {
  if (guard.approval.requestId) {
    await guard.cancelApproval()
  } else {
    guard.closeDialog()
  }
}

// 添加密码输入框
function addPasswordLevel() {
  levelPasswords.value.push('')
}

// 移除密码输入框
function removePasswordLevel(index: number) {
  levelPasswords.value.splice(index, 1)
}
</script>

<template>
  <NModal
    :show="guard.dialogVisible.value"
    preset="card"
    style="width: 560px; max-width: 90vw"
    :mask-closable="false"
    :title="isCreatePhase ? 'BOM 写操作审批' : '审批进行中'"
  >
    <NSpace vertical :size="16">
      <!-- 操作信息 -->
      <NDescriptions bordered :column="2" size="small" label-placement="left">
        <NDescriptionsItem label="操作类型">
          <NTag size="small" type="info">{{ actionLabel }}</NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="BOM 作用域">
          <NTag size="small">{{ guard.pendingWrite.value?.scope || '-' }}</NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="BOM ID" :span="2">
          <NText code>{{ guard.pendingWrite.value?.bomId || '-' }}</NText>
        </NDescriptionsItem>
      </NDescriptions>

      <!-- 错误提示 -->
      <NAlert v-if="guard.errorMsg.value" type="error" :show-icon="true" closable>
        {{ guard.errorMsg.value }}
      </NAlert>

      <!-- 阶段1: 创建审批(输入分级密码) -->
      <template v-if="isCreatePhase">
        <NDivider title-placement="left" style="margin: 0">设置审批密码</NDivider>
        <NText depth="3" style="font-size: 12px">
          根据操作风险等级,系统将要求对应数量的审批密码。
          低风险(1级)可自审通过,中风险(2级)需复核,高风险(3级)需终审。
        </NText>

        <NInput
          v-model:value="requestReason"
          type="textarea"
          placeholder="操作理由(可选)"
          :autosize="{ minRows: 1, maxRows: 2 }"
        />

        <div v-for="(_, i) in levelPasswords" :key="i">
          <NSpace align="center" :size="8">
            <NText depth="3" style="width: 60px; flex-shrink: 0">第 {{ i + 1 }} 级</NText>
            <NInput
              v-model:value="levelPasswords[i]"
              type="password"
              show-password-on="click"
              :placeholder="`第 ${i + 1} 级审批密码 (至少4位)`"
              style="flex: 1"
            />
            <NButton
              v-if="levelPasswords.length > 1"
              size="small"
              quaternary
              type="error"
              @click="removePasswordLevel(i)"
            >
              移除
            </NButton>
          </NSpace>
        </div>

        <NSpace>
          <NButton size="small" dashed @click="addPasswordLevel" :disabled="levelPasswords.length >= 3">
            + 添加审批层级
          </NButton>
          <NText depth="3" style="font-size: 12px; line-height: 28px">
            最多 3 级 (1=复核, 2=终审, 3=管理员)
          </NText>
        </NSpace>
      </template>

      <!-- 阶段2: 审批进行中(显示状态+审批表单) -->
      <template v-else>
        <NDivider title-placement="left" style="margin: 0">审批状态</NDivider>

        <NDescriptions bordered :column="2" size="small" label-placement="left">
          <NDescriptionsItem label="风险等级">
            <NTag size="small" :type="riskTagType">{{ guard.approval.riskLevel }}</NTag>
          </NDescriptionsItem>
          <NDescriptionsItem label="审批状态">
            <NTag size="small" :type="statusTagType">{{ guard.approval.status }}</NTag>
          </NDescriptionsItem>
          <NDescriptionsItem label="当前层级">
            第 {{ guard.approval.currentLevel }} / {{ guard.approval.requiredLevels }} 级
          </NDescriptionsItem>
          <NDescriptionsItem label="请求 ID">
            <NText code style="font-size: 11px">{{ guard.approval.requestId.slice(0, 8) }}...</NText>
          </NDescriptionsItem>
        </NDescriptions>

        <!-- 审批进度可视化:各层级状态 -->
        <div v-if="progressSteps.length > 0" class="approval-progress">
          <NSteps :current="guard.approval.currentLevel" size="small" :status="guard.approval.status === 'rejected' ? 'error' : 'process'">
            <NStep
              v-for="step in progressSteps"
              :key="step.title"
              :title="step.title"
              :description="step.description"
              :status="step.status"
            />
          </NSteps>
        </div>

        <!-- 轮询等待中 -->
        <div v-if="guard.polling.value" style="text-align: center; padding: 12px">
          <NSpin size="small" />
          <NText depth="3" style="margin-left: 8px; font-size: 12px">
            等待第 {{ guard.approval.currentLevel }} 级审批人审核...
          </NText>
        </div>

        <!-- 审批表单(当前用户可审) -->
        <template v-else>
          <NDivider title-placement="left" style="margin: 0">
            第 {{ guard.approval.currentLevel }} 级审批
          </NDivider>

          <NSpace vertical :size="10">
            <NSpace align="center" :size="8">
              <NText depth="3" style="width: 60px; flex-shrink: 0">审批结果</NText>
              <NSwitch
                v-model:value="approveSwitch"
                :rail-style="() => ({ background: approveSwitch ? '#10b981' : '#ef4444' })"
              >
                <template #checked>批准</template>
                <template #unchecked>驳回</template>
              </NSwitch>
            </NSpace>

            <NInput
              v-model:value="approvePassword"
              type="password"
              show-password-on="click"
              placeholder="审批密码"
            />

            <NInput
              v-model:value="approveComment"
              type="textarea"
              placeholder="审批意见(可选)"
              :autosize="{ minRows: 1, maxRows: 2 }"
            />

            <NButton
              type="primary"
              block
              :loading="guard.submitting.value"
              :disabled="approvePassword.length < 4"
              @click="handleSubmitApproval"
            >
              提交审批
            </NButton>
          </NSpace>
        </template>
      </template>
    </NSpace>

    <!-- 底部操作栏 -->
    <template #footer>
      <NSpace justify="space-between" align="center">
        <NText depth="3" style="font-size: 11px">
          BOM 数据安全保护 · 审批通过后操作将自动执行
        </NText>
        <NSpace :size="8">
          <NButton quaternary @click="handleCancel">取消</NButton>
          <NButton
            v-if="isCreatePhase"
            type="primary"
            :loading="guard.creating.value"
            @click="handleCreateApproval"
          >
            创建审批请求
          </NButton>
        </NSpace>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped>
.approval-progress {
  padding: 12px 8px;
  background: var(--color-bg-hover, rgba(0, 0, 0, 0.02));
  border-radius: 6px;
  border: 1px solid var(--border-color, #e5e7eb);
}
.approval-progress :deep(.n-steps) {
  flex-wrap: wrap;
}
</style>
