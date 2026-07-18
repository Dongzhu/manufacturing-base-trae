<script setup lang="ts">
import { ref, computed, watch, defineAsyncComponent, h } from 'vue'
import { NTabs, NTabPane, NSpace, NTag, NText, NEmpty, NIcon, NTooltip } from 'naive-ui'
import BomOperationLogPanel from './BomOperationLogPanel.vue'
import BomAuditLogPanel from './BomAuditLogPanel.vue'
import BomDirectApprovalList from './BomDirectApprovalList.vue'

// 快照面板需要 bomId,懒加载避免无选中 BOM 时的空载入
const BomSnapshotPanel = defineAsyncComponent(() => import('./BomSnapshotPanel.vue'))

const props = defineProps<{ bomId?: string }>()

const activeTab = ref<'operation' | 'field' | 'snapshot' | 'approvals'>('operation')

// 当 bomId 变化时回到操作日志 tab
watch(() => props.bomId, () => {
  if (activeTab.value === 'snapshot' && !props.bomId) {
    activeTab.value = 'operation'
  }
})

const hasBom = computed(() => !!props.bomId)

// tab 上的图标(SVG 内联,避免额外依赖)
const IconShield = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z' }),
])
const IconList = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('line', { x1: '8', y1: '6', x2: '21', y2: '6' }),
  h('line', { x1: '8', y1: '12', x2: '21', y2: '12' }),
  h('line', { x1: '8', y1: '18', x2: '21', y2: '18' }),
  h('line', { x1: '3', y1: '6', x2: '3.01', y2: '6' }),
  h('line', { x1: '3', y1: '12', x2: '3.01', y2: '12' }),
  h('line', { x1: '3', y1: '18', x2: '3.01', y2: '18' }),
])
const IconArchive = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '21 8 21 21 3 21 3 8' }),
  h('rect', { x: '1', y: '3', width: '22', height: '5' }),
  h('line', { x1: '10', y1: '12', x2: '14', y2: '12' }),
])
const IconCheckCircle = () => h('svg', { viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M22 11.08V12a10 10 0 1 1-5.93-9.14' }),
  h('polyline', { points: '22 4 12 14.01 9 11.01' }),
])
</script>

<template>
  <div class="bom-audit-trail">
    <!-- 顶部说明条 -->
    <div class="audit-trail-header">
      <NSpace align="center" :size="10">
        <NIcon size="16" class="header-icon"><IconShield /></NIcon>
        <span class="header-title">数据安全审计追踪</span>
        <NTag v-if="hasBom" size="small" type="info" :bordered="false">
          当前 BOM: {{ bomId!.slice(0, 12) }}…
        </NTag>
        <NTag v-else size="small" :bordered="false">全局视图</NTag>
      </NSpace>
      <NText depth="3" class="header-hint">
        所有 BOM 写操作均经审批保护并记录可追溯日志
      </NText>
    </div>

    <NTabs v-model:value="activeTab" type="line" animated pane-style="padding: 12px 4px">
      <!-- Tab 1: BOM Guard 操作日志(沙箱/审批/提交/回滚) -->
      <NTabPane name="operation">
        <template #tab>
          <NSpace align="center" :size="6">
            <NIcon size="13"><IconShield /></NIcon>
            <span>Guard 操作日志</span>
          </NSpace>
        </template>
        <BomOperationLogPanel :bom-id="bomId" />
      </NTabPane>

      <!-- Tab 2: 字段级审计日志(旧值/新值/恢复) -->
      <NTabPane name="field">
        <template #tab>
          <NSpace align="center" :size="6">
            <NIcon size="13"><IconList /></NIcon>
            <span>字段级变更</span>
          </NSpace>
        </template>
        <BomAuditLogPanel />
      </NTabPane>

      <!-- Tab 3: 操作前快照(回滚) -->
      <NTabPane name="snapshot" :disabled="!hasBom">
        <template #tab>
          <NTooltip>
            <template #trigger>
              <NSpace align="center" :size="6" :class="{ 'tab-disabled-hint': !hasBom }">
                <NIcon size="13"><IconArchive /></NIcon>
                <span>操作前快照</span>
              </NSpace>
            </template>
            {{ hasBom ? '查看并回滚到历史快照' : '请先选择一个 BOM 以查看快照' }}
          </NTooltip>
        </template>
        <BomSnapshotPanel v-if="hasBom" :bom-id="bomId!" />
        <NEmpty v-else description="请先选择 BOM 节点以查看快照" size="small" style="padding: 32px" />
      </NTabPane>

      <!-- Tab 4: 直接审批列表(待我审批/我发起的) -->
      <NTabPane name="approvals">
        <template #tab>
          <NSpace align="center" :size="6">
            <NIcon size="13"><IconCheckCircle /></NIcon>
            <span>审批列表</span>
          </NSpace>
        </template>
        <BomDirectApprovalList />
      </NTabPane>
    </NTabs>
  </div>
</template>

<style scoped>
.bom-audit-trail {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  background: var(--color-bg-surface, #fff);
}

.audit-trail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border-color, #e5e7eb);
  flex-shrink: 0;
  flex-wrap: wrap;
}

.header-icon {
  color: #6366f1;
}

.header-title {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-primary, #1f2937);
}

.header-hint {
  font-size: 12px;
}

.tab-disabled-hint {
  opacity: 0.5;
}

.bom-audit-trail :deep(.n-tabs) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 0 12px;
}

.bom-audit-trail :deep(.n-tabs-nav) {
  flex-shrink: 0;
}

.bom-audit-trail :deep(.n-tabs-pane-wrapper) {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
}

@media (max-width: 768px) {
  .audit-trail-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 6px;
  }
  .header-hint {
    font-size: 11px;
  }
}
</style>
