<script setup lang="ts">
import { computed } from 'vue'
import {
  NSpace, NButton, NTag, NTooltip, NSwitch, useMessage,
} from 'naive-ui'
import { useBomGuardStore } from '@/stores/bomGuardStore'
import BomRiskBadge from './BomRiskBadge.vue'

const store = useBomGuardStore()
const message = useMessage()

const emit = defineEmits<{
  'open-session': []
  'submit-approval': []
  'view-staging': []
  'rollback': []
  'goto-approval-center': []
  'backup': []
  'commit': []
}>()

const stepLabel = computed(() => {
  switch (store.workflowStep) {
    case 'idle': return '未开启'
    case 'editing': return '编辑中'
    case 'backed_up': return '已备份'
    case 'awaiting_approval': return '等待审核'
    case 'staging': return '推 staging'
    case 'staged': return 'staging 通过'
    case 'committing': return '提交主库'
    case 'committed': return '已提交'
    case 'rolled_back': return '已回滚'
    default: return '未知'
  }
})

const stepColor = computed(() => {
  switch (store.workflowStep) {
    case 'idle': return '#909399'
    case 'editing': return '#8b5cf6'
    case 'backed_up': return '#3b82f6'
    case 'awaiting_approval': return '#f59e0b'
    case 'staging':
    case 'staged': return '#06b6d4'
    case 'committing':
    case 'committed': return '#10b981'
    case 'rolled_back': return '#ef4444'
    default: return '#909399'
  }
})

async function handleBackup() {
  try {
    await store.createBackup()
    message.success('快照已创建')
    emit('backup')
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '创建备份失败')
  }
}

async function handleCommit() {
  try {
    await store.commit()
    message.success('已成功写入主库')
    emit('commit')
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '提交失败')
  }
}

async function handleRollback() {
  try {
    await store.rollback('用户在 UI 触发回滚')
    message.warning('已回滚')
    emit('rollback')
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '回滚失败')
  }
}
</script>

<template>
  <div class="bom-guard-toolbar">
    <NSpace align="center" :size="8">
      <NTooltip>
        <template #trigger>
          <NTag :color="{ color: stepColor, textColor: '#fff' }" :bordered="false" size="small">
            ● {{ stepLabel }}
          </NTag>
        </template>
        当前工作流阶段
      </NTooltip>

      <BomRiskBadge v-if="store.riskLevel !== 'low'" :level="store.riskLevel" :required-levels="store.requiredLevels" small />

      <NTag v-if="store.currentSession" size="small" type="info">
        会话 {{ store.currentSession.id.slice(0, 8) }} · {{ store.editCount }} 项编辑
      </NTag>
    </NSpace>

    <div class="spacer" />

    <NSpace align="center" :size="6">
      <NTooltip>
        <template #trigger>
          <NSwitch
            :value="store.guardEnabled"
            @update:value="(v) => store.setGuardEnabled(v)"
            size="small"
          />
        </template>
        启用 BOM 安全沙箱(关闭时旧接口直接写主库)
      </NTooltip>
      <span class="guard-label">沙箱防护</span>
    </NSpace>

    <div class="divider" />

    <NSpace :size="4">
      <NButton
        v-if="!store.hasActiveSession"
        size="small"
        type="primary"
        ghost
        @click="emit('open-session')"
      >
        🛡️ 开启沙箱
      </NButton>

      <NButton
        v-if="store.canBackup"
        size="small"
        color="#3b82f6"
        ghost
        :loading="store.loading"
        @click="handleBackup"
      >
        💾 创建快照
      </NButton>

      <NButton
        v-if="store.canSubmitApproval"
        size="small"
        color="#f59e0b"
        ghost
        @click="emit('submit-approval')"
      >
        📋 提交审核
      </NButton>

      <NButton
        v-if="store.canPushStaging"
        size="small"
        color="#06b6d4"
        ghost
        @click="emit('view-staging')"
      >
        🧪 推测试库
      </NButton>

      <NButton
        v-if="store.canCommit"
        size="small"
        type="primary"
        :loading="store.loading"
        @click="handleCommit"
      >
        ✅ 写入主库
      </NButton>

      <NButton
        v-if="store.hasActiveSession"
        size="small"
        color="#ef4444"
        ghost
        :loading="store.loading"
        @click="handleRollback"
      >
        ↩️ 回滚
      </NButton>

      <NButton
        size="small"
        quaternary
        @click="emit('goto-approval-center')"
      >
        🔒 审批中心
      </NButton>
    </NSpace>
  </div>
</template>

<style scoped>
.bom-guard-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: linear-gradient(90deg, rgba(139, 92, 246, 0.04), rgba(59, 130, 246, 0.04));
  border-bottom: 1px solid rgba(139, 92, 246, 0.2);
  flex-wrap: wrap;
  min-height: 44px;
}
.spacer { flex: 1; }
.divider {
  width: 1px;
  height: 22px;
  background: #e0e0e6;
  margin: 0 4px;
}
.guard-label {
  font-size: 12px;
  color: #6b7280;
}
</style>
