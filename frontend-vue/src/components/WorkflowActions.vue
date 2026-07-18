<script setup lang="ts">
/**
 * WorkflowActions - 审批流程操作按钮组件
 * 根据当前状态动态显示审批流按钮组（提交、审批通过、驳回、确认发货、确认收货等法
 * 支持权限控制、审批历史、响应式设计
 */
import { computed, ref } from 'vue'
import { NButton, NSpace, NPopconfirm, NIcon, NTooltip, NModal, NTimeline, NTimelineItem, NText } from 'naive-ui'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { WorkflowActionsProps, WorkflowActionConfig, ButtonSize } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<WorkflowActionsProps>(), {
  size: COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE,
  showHistory: false,
})

const emit = defineEmits<{
  action: [actionKey: string]
}>()

const { canWorkflowAction } = useEntityPermission()
const { isMobile } = useBreakpoints()

const showHistoryModal = ref(false)
const executing = ref(false)

/** 可用操作列表（按权限过滤*/
const availableActions = computed<WorkflowActionConfig[]>(() => {
  const actions = props.actionMap[props.status] ?? []
  return actions.filter(a => canWorkflowAction(props.entityKey, a.key))
})

/** 响应式尺寸*/
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return props.size ?? COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

/** 执行操作（由父组件处理API 与提示） */
function handleAction(action: WorkflowActionConfig) {
  if (executing.value || props.loading) return
  executing.value = true
  emit('action', action.key)
  // 防重复点击：短暂锁定，父组件应通过loading prop控制持续状态
  // 300ms后自动重置，防止快速连续点击
  setTimeout(() => {
    executing.value = false
  }, 300)
}

/** 显示审批历史 */
function showApprovalHistory() {
  showHistoryModal.value = true
}

/** 获取操作按钮类型 */
function getButtonType(action: WorkflowActionConfig): 'primary' | 'warning' | 'error' | 'success' | 'default' {
  if (action.danger) return 'error'
  const t = action.type
  if (t === 'info' || t === 'primary') return 'primary'
  if (t === 'success') return 'success'
  if (t === 'warning') return 'warning'
  if (t === 'error') return 'error'
  return 'default'
}
</script>

<template>
  <NSpace :wrap="!isMobile" :vertical="isMobile" :size="isMobile ? 'small' : 'medium'">
    <!-- 操作按钮 -->
    <template v-for="action in availableActions" :key="action.key">
      <!-- 需要确认的操作 -->
      <NPopconfirm
        v-if="action.confirmText"
        @positive-click="handleAction(action)"
      >
        <template #trigger>
          <NButton
            :type="getButtonType(action)"
            :loading="loading || executing" ghost :size="adaptiveSize"
          >
            <template #icon>
              <NIcon v-if="action.icon">
                <span>{{ action.icon }}</span>
              </NIcon>
            </template>
            {{ action.label }}
          </NButton>
        </template>
        {{ action.confirmText }}
      </NPopconfirm>

      <!-- 不需要确认的操作 -->
      <NTooltip v-else-if="action.description">
        <template #trigger>
          <NButton
            :type="getButtonType(action)"
            :loading="loading || executing" ghost :size="adaptiveSize"
            @click="handleAction(action)"
          >
            <template #icon>
              <NIcon v-if="action.icon">
                <span>{{ action.icon }}</span>
              </NIcon>
            </template>
            {{ action.label }}
          </NButton>
        </template>
        {{ action.description }}
      </NTooltip>

      <!-- 普通操作-->
      <NButton v-else :type="getButtonType(action)"
        :loading="loading || executing" ghost :size="adaptiveSize"
        @click="handleAction(action)"
      >
        <template #icon>
          <NIcon v-if="action.icon">
            <span>{{ action.icon }}</span>
          </NIcon>
        </template>
        {{ action.label }}
      </NButton>
    </template>

    <!-- 审批历史按钮 -->
    <NButton
      v-if="showHistory && approvalHistory?.length" ghost :size="adaptiveSize"
      @click="showApprovalHistory"
    >
      <template #icon>
        <NIcon>
          <span>历史</span>
        </NIcon>
      </template>
      审批历史
    </NButton>
  </NSpace>

  <!-- 审批历史弹窗 -->
  <NModal v-model:show="showHistoryModal"
    preset="card" title="审批历史" :style="{ maxWidth: isMobile ? '100%': '480px' }"
  >
    <NTimeline>
      <NTimelineItem v-for="(record, index) in approvalHistory" :key="index"
        :type="record.action === 'approve' ? 'success' :record.action === 'reject' ? 'error' : 'default'"
      >
        <template #header>
          <NSpace align="center" :size="4">
            <NText strong>{{ record.action }}</NText>
            <NText depth="3">{{ record.operator }}</NText>
            <NText depth="3">{{ record.time }}</NText>
          </NSpace>
        </template>
        <NText v-if="record.comment">{{ record.comment }}</NText>
        <NText v-else depth="3">无审批意见</NText>
      </NTimelineItem>
    </NTimeline>
  </NModal>
</template>

<style scoped>
/* 移动端触摸目标优先*/
.n-button {
  min-height: var(--touch-target-min, 44px);
}

@media (max-width: 767px) {
  .n-space {
    width: 100%;
  }
  
  .n-button {
    width: 100%;
  }
}
</style>