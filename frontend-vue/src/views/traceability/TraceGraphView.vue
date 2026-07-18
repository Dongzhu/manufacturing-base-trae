<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NInput, NButton, NSpin, NSpace, NSelect, NCard, NGrid, NGi,
  NStatistic, useMessage, NTag, NText
} from 'naive-ui'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import TraceTimeline from '@/components/TraceTimeline.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope } from '@/composables/useWorkScope'
import { useTraceTimeline } from '@/composables/useTraceTimeline'
import { useTraceTimelineSort } from '@/composables/useTraceTimelineSort'
import PageHeader from '@/components/PageHeader.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { ctx, isScoped, label: scopeLabel } = useWorkScope()

const traceId = ref((route.query.id as string) || ctx.correlation_id || '')
const correlationRef = computed(() => traceId.value || undefined)
const { items: timelineItems, loading, error: timelineError, reload } = useTraceTimeline(correlationRef)
const { sortMode, sortOptions } = useTraceTimelineSort()

const stats = computed(() => {
  const total = timelineItems.value.length
  const errorCount = timelineItems.value.filter(i => i.status === 'error').length
  const warningCount = timelineItems.value.filter(i => i.status === 'warning').length
  return { total, errorCount, warningCount }
})

const subtitle = computed(() => {
  if (isScoped.value && traceId.value === ctx.correlation_id) {
    return `当前工作上下文 · ${scopeLabel.value}`
  }
  return '输入链路标识，查看跨模块关联节点与时间线'
})

function search() {
  if (!traceId.value.trim()) {
    message.warning('请输入链路标识')
    return
  }
  reload()
}

watch(() => route.query.id, (id) => {
  if (id) traceId.value = id as string
})

watch(() => ctx.correlation_id, (id) => {
  if (!route.query.id && id) traceId.value = id
})

onMounted(() => {
  if (traceId.value) reload()
})
</script>

<template>
  <div class="page trace-page">
    <PageHeader
      title="全链路追溯"
      :subtitle="subtitle"
    >
      <template #actions>
        <NButton quaternary @click="router.back()">← 返回</NButton>
        <NButton v-if="traceId" :loading="loading" @click="reload">
          <template #icon>
            <span>↻</span>
          </template>
          刷新
        </NButton>
      </template>
    </PageHeader>

    <NCard class="glass-card search-card" :bordered="false">
      <div class="search-bar">
        <NInput
          v-model:value="traceId"
          placeholder="输入链路标识（correlation_id）"
          size="large"
          clearable
          @keyup.enter="search"
        >
          <template #prefix>
            <span class="search-icon">🔍</span>
          </template>
        </NInput>
        <NButton type="primary" size="large" :loading="loading" @click="search">
          查询追溯
        </NButton>
      </div>
      <div v-if="isScoped && !traceId" class="scope-hint">
        <NTag type="info" :bordered="false" size="small">💡 当前工作上下文</NTag>
        <span class="scope-text">在项目/批次/工单工作台中可自动加载对应链路</span>
      </div>
    </NCard>

    <NSpin :show="loading">
      <template v-if="traceId && timelineItems.length">
        <NGrid :cols="isMobile ? 2 : 3" :x-gap="12" :y-gap="12" class="trace-kpi-grid mt-section">
          <NGi :span="1">
            <NCard class="kpi-card glass-card" :bordered="false">
              <div class="kpi-label">追溯节点</div>
              <div class="kpi-value">{{ stats.total }}</div>
              <div class="kpi-desc">全链路事件记录</div>
            </NCard>
          </NGi>
          <NGi :span="1">
            <NCard class="kpi-card glass-card" :bordered="false">
              <div class="kpi-label">异常节点</div>
              <div class="kpi-value" :style="{ color: stats.errorCount > 0 ? 'var(--color-error)' : 'var(--text-tertiary)' }">
                {{ stats.errorCount }}
              </div>
              <div class="kpi-desc">错误/失败事件</div>
            </NCard>
          </NGi>
          <NGi :span="1" v-if="!isMobile">
            <NCard class="kpi-card glass-card" :bordered="false">
              <div class="kpi-label">警告节点</div>
              <div class="kpi-value" :style="{ color: stats.warningCount > 0 ? 'var(--color-warning)' : 'var(--text-tertiary)' }">
                {{ stats.warningCount }}
              </div>
              <div class="kpi-desc">需关注的事件</div>
            </NCard>
          </NGi>
        </NGrid>

        <NCard class="glass-card section mt-section" :bordered="false">
          <template #header>
            <div class="timeline-header">
              <div>
                <h3 class="section-title">追溯时间轴</h3>
                <p class="section-hint">共 {{ timelineItems.length }} 条追溯记录，按时间排序展示</p>
              </div>
              <NSpace align="center" :size="8">
                <NText depth="3" class="sort-label">排序</NText>
                <NSelect
                  v-model:value="sortMode"
                  :options="sortOptions"
                  size="small"
                  :consistent-menu-width="false"
                  style="width: 120px"
                />
              </NSpace>
            </div>
          </template>
          <TraceTimeline :items="timelineItems" :sort-mode="sortMode" />
        </NCard>

        <EntityLinkagePanel :correlation-id="traceId" class="mt-section" />
      </template>

      <div v-else-if="timelineError" class="error-card glass-card">
        <div class="error-icon">⚠️</div>
        <p class="error-message">{{ timelineError }}</p>
        <NSpace :size="8" justify="center">
          <NButton type="primary" @click="reload">重试查询</NButton>
          <NButton @click="traceId = ''">重新输入</NButton>
        </NSpace>
      </div>

      <EmptyHint
        v-else-if="!loading && traceId"
        title="暂无追溯节点"
        description="该链路标识尚无事件记录，可查看下方关联单据面板"
        class="mt-section"
      />

      <NCard v-else-if="!loading && !traceId" class="glass-card welcome-card mt-section" :bordered="false">
        <div class="welcome-content">
          <div class="welcome-icon">🔗</div>
          <h3 class="welcome-title">开始链路追溯</h3>
          <p class="welcome-desc">
            输入链路标识（correlation_id）可跨模块追踪业务单据的完整流转过程，
            包括采购、生产、质检、入库、交付等各环节事件。
          </p>
          <div class="welcome-tips">
            <div class="tip-line">
              <span class="tip-dot">💡</span>
              <span>在项目/批次/工单详情页可直接查看关联追溯</span>
            </div>
            <div class="tip-line">
              <span class="tip-dot">📋</span>
              <span>支持按时间正序/倒序查看事件时间线</span>
            </div>
            <div class="tip-line">
              <span class="tip-dot">🔄</span>
              <span>自动关联上下游单据，一键跳转查看详情</span>
            </div>
          </div>
        </div>
      </NCard>
    </NSpin>
  </div>
</template>

<style scoped>
.trace-page {
  padding: 0;
}

.search-card {
  border-radius: var(--radius-lg);
  background: linear-gradient(135deg, var(--color-primary-light), transparent);
}

.search-bar {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

@media (min-width: 768px) {
  .search-bar {
    flex-direction: row;
    align-items: center;
  }

  .search-bar :deep(.n-input) {
    flex: 1;
    max-width: 560px;
  }
}

.search-icon {
  font-size: 18px;
}

.scope-hint {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  margin-top: var(--space-md);
  padding-top: var(--space-md);
  border-top: 1px solid var(--border-color);
}

.scope-text {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.trace-kpi-grid {
  margin-top: 0;
}

.kpi-card {
  cursor: default;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  border-radius: var(--radius-md);
  text-align: center;
  padding: var(--space-md) 0;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-label {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 500;
}

.kpi-value {
  font-size: clamp(28px, 5vw, 36px);
  font-weight: 700;
  margin: 8px 0 4px;
  color: var(--text-primary);
}

.kpi-desc {
  font-size: var(--font-size-sm);
  color: var(--text-tertiary);
}

.section {
  border-radius: var(--radius-md);
}

.timeline-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-md);
  flex-wrap: wrap;
}

.section-title {
  margin: 0 0 4px;
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
}

.section-hint {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.sort-label {
  white-space: nowrap;
  font-size: var(--font-size-sm);
}

.error-card {
  margin: var(--space-md) 0;
  padding: var(--space-xl);
  border-radius: var(--radius-lg);
  text-align: center;
  border: 1px solid var(--color-error-light);
}

.error-icon {
  font-size: 48px;
  margin-bottom: var(--space-md);
}

.error-message {
  margin: 0 0 var(--space-md);
  color: var(--color-error);
  font-size: var(--font-size-base);
}

.welcome-card {
  border-radius: var(--radius-lg);
}

.welcome-content {
  text-align: center;
  padding: var(--space-lg) var(--space-md);
  max-width: 600px;
  margin: 0 auto;
}

.welcome-icon {
  font-size: 64px;
  margin-bottom: var(--space-md);
}

.welcome-title {
  margin: 0 0 var(--space-sm);
  font-size: var(--font-size-xl);
  font-weight: 600;
  color: var(--text-primary);
}

.welcome-desc {
  margin: 0 0 var(--space-lg);
  font-size: var(--font-size-base);
  color: var(--text-secondary);
  line-height: 1.6;
}

.welcome-tips {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
  text-align: left;
  background: var(--color-bg-hover);
  padding: var(--space-md);
  border-radius: var(--radius-md);
}

.tip-line {
  display: flex;
  align-items: flex-start;
  gap: var(--space-sm);
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.tip-dot {
  flex-shrink: 0;
}

@media (max-width: 767px) {
  .timeline-header {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
