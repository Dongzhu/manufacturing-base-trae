<script setup lang="ts">
import { computed } from 'vue'
import { NTag, NButton, NSpace, NTooltip, useMessage } from 'naive-ui'
import { useBomStudioStore } from '@/stores/bomStudio'

const store = useBomStudioStore()
const message = useMessage()

const statusConfig: Record<string, { label: string; type: 'default' | 'warning' | 'info' | 'success' | 'error'; color: string; desc: string }> = {
  idle: { label: '只读模式', type: 'default', color: '#909399', desc: '当前为只读模式，所有写操作已被禁止。点击「进入编辑」在沙箱中进行修改。' },
  editing: { label: '沙箱编辑中', type: 'warning', color: '#f0a020', desc: '您正在沙箱中编辑，所有修改不会影响主数据。提交时需验证二级密码并经审批后方可写回主库。' },
  committing: { label: '提交审批中', type: 'info', color: '#165dff', desc: '正在验证密码并提交审批，请稍候...' },
  committed: { label: '已提交主库', type: 'success', color: '#18a058', desc: '修改已通过审批并成功写回主数据库，所有变更已记录审计日志。' },
  discarded: { label: '已放弃修改', type: 'default', color: '#909399', desc: '沙箱中的修改已放弃，主数据未受影响。' },
}

const current = computed(() => statusConfig[store.sandboxStatus] || statusConfig.idle)

const canEnter = computed(() => store.currentBomId && (store.sandboxStatus === 'idle' || store.sandboxStatus === 'committed' || store.sandboxStatus === 'discarded'))
const canCommit = computed(() => store.sandboxStatus === 'editing')
const canDiscard = computed(() => store.sandboxStatus === 'editing')

async function enterSandbox() {
  if (!store.currentBomId) {
    message.warning('请先选择 BOM')
    return
  }
  try {
    await store.enterSandbox(store.currentBomId, store.scope)
    message.success('已进入沙箱编辑模式')
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '进入沙箱失败')
  }
}

function commitSandbox() {
  store.requestScopePassword('commit')
}

async function discardSandbox() {
  try {
    await store.discardSandbox()
    message.info('已放弃沙箱修改')
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '放弃失败')
  }
}
</script>

<template>
  <div class="sandbox-indicator">
    <NTooltip placement="bottom">
      <template #trigger>
        <NTag :type="current.type" size="small" :bordered="false" round class="status-tag">
          <span class="status-dot" :style="{ background: current.color }"></span>
          {{ current.label }}
        </NTag>
      </template>
      <div class="tooltip-content">
        <div class="tooltip-title">🔒 BOM数据安全隔离机制</div>
        <div class="tooltip-desc">{{ current.desc }}</div>
        <div class="tooltip-flow">
          <span>沙箱编辑</span> → <span>二级密码验证</span> → <span>多级权限审核</span> → <span>写回主数据</span>
        </div>
        <template v-if="store.sandboxSessionId">
          <div class="tooltip-session">会话ID: {{ store.sandboxSessionId.slice(0, 8) }}...</div>
        </template>
      </div>
    </NTooltip>

    <NSpace :size="4" align="center">
      <NButton v-if="canEnter" size="tiny" type="warning" ghost @click="enterSandbox">
        🔓 进入沙箱编辑
      </NButton>
      <NButton v-if="canCommit" size="tiny" type="success" @click="commitSandbox">
        🔐 提交审批写回
      </NButton>
      <NButton v-if="canDiscard" size="tiny" type="error" ghost @click="discardSandbox">
        放弃修改
      </NButton>
      <NButton v-if="store.sandboxStatus === 'committing'" size="tiny" loading disabled>
        审批中…
      </NButton>
    </NSpace>
  </div>
</template>

<style scoped>
.sandbox-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}
.status-dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  margin-right: 4px;
}
.status-tag {
  font-weight: 500;
}
.tooltip-content {
  max-width: 360px;
}
.tooltip-title {
  font-weight: 600;
  margin-bottom: 4px;
  font-size: 13px;
}
.tooltip-desc {
  font-size: 12px;
  color: rgba(255,255,255,0.85);
  margin-bottom: 6px;
  line-height: 1.5;
}
.tooltip-flow {
  font-size: 11px;
  color: rgba(255,255,255,0.7);
  background: rgba(0,0,0,0.2);
  padding: 4px 8px;
  border-radius: 4px;
}
.tooltip-flow span {
  color: #7fe0a4;
}
.tooltip-session {
  font-size: 11px;
  color: rgba(255,255,255,0.5);
  margin-top: 4px;
  font-family: monospace;
}
</style>
