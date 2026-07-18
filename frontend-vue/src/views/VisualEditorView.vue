<script setup lang="ts">
/**
 * 可视化编辑器导航中心
 * 集中调度：文档/画布/流程/表单/思维导图/架构图
 * 委托给各专业子模块，自身仅做导航与状态汇总
 */
import { NCard, NGrid, NGi, NButton, NTag, NSpace, NDivider, NList, NListItem, NText } from 'naive-ui'
import { useRouter, useRoute } from 'vue-router'
import { ref, computed, onMounted } from 'vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import PageHeader from '@/components/PageHeader.vue'

const router = useRouter()
const route = useRoute()
const { isMobile } = useBreakpoints()

interface EditorModule {
  type: string
  title: string
  icon: string
  desc: string
  route: string
  colorVar: string
  tags: string[]
  available: boolean
}

const editorModules: EditorModule[] = [
  {
    type: 'document',
    title: '文档编辑器',
    icon: '📄',
    desc: 'Word-like 富文本文档编辑，支持样式、表格、图片、版本对比',
    route: '/templates/samples',
    colorVar: '--color-primary',
    tags: ['富文本', '样式', '导出'],
    available: true,
  },
  {
    type: 'canvas',
    title: '画布编辑器',
    icon: '🎨',
    desc: '自由画布、图形绘制、图层管理、缩放与对齐',
    route: '/templates/samples',
    colorVar: '--color-warning',
    tags: ['SVG', 'Canvas', '图层'],
    available: true,
  },
  {
    type: 'flow',
    title: '流程图',
    icon: '🔀',
    desc: '流程图、BPMN 建模、节点连线、条件分支',
    route: '/process-flow',
    colorVar: '--color-success',
    tags: ['BPMN', '工作流', '条件'],
    available: true,
  },
  {
    type: 'form',
    title: '表单设计器',
    icon: '📋',
    desc: '可视化表单设计、字段拖拽、校验规则、数据绑定',
    route: '/templates/samples',
    colorVar: '--color-warning',
    tags: ['拖拽', '校验', '绑定'],
    available: true,
  },
  {
    type: 'mindmap',
    title: '思维导图',
    icon: '🧠',
    desc: '思维导图编辑、节点展开、样式定制、导出图片',
    route: '/templates/samples',
    colorVar: '--color-info',
    tags: ['脑图', '节点', '导出'],
    available: true,
  },
  {
    type: 'architecture',
    title: '架构图',
    icon: '🏗️',
    desc: '系统架构图设计、组件关系、依赖分析',
    route: '/templates/samples',
    colorVar: '--color-error',
    tags: ['架构', '组件', '依赖'],
    available: true,
  },
]

const activeType = computed<string | null>(() => (route.params.type as string) || null)

const availableCount = computed(() => editorModules.filter(m => m.available).length)

function openEditor(m: EditorModule) {
  router.push(m.route)
}

function goBack() {
  router.push({ name: 'dashboard' })
}

const recentEdits = ref([
  { name: '出厂检验报告模板 v2.1', time: '2 小时前', type: 'document', icon: '📄' },
  { name: '采购审批流程图', time: '昨天 14:30', type: 'flow', icon: '🔀' },
  { name: '资产登记表单', time: '3 天前', type: 'form', icon: '📋' },
])

onMounted(() => {
  if (activeType.value) {
    const m = editorModules.find(x => x.type === activeType.value)
    if (m) {
      // 仅设置active不跳转，避免无限循环
    }
  }
})
</script>

<template>
  <div class="page dashboard visual-editor-hub">
    <PageHeader
      title="可视化编辑器中心"
      subtitle="为各业务模块提供可视化编辑能力，点击下方卡片进入对应编辑器"
    >
      <template #actions>
        <NButton @click="router.push({ name: 'custom-templates' })" quaternary>
          <template #icon>📄</template>
          报告模板
        </NButton>
        <NButton @click="router.push({ name: 'template-samples' })" quaternary>
          <template #icon>📋</template>
          模板样例
        </NButton>
        <NButton @click="router.push({ name: 'signature-manage' })" quaternary>
          <template #icon>✍️</template>
          签章管理
        </NButton>
        <NTag :bordered="false" type="success" size="small">
          {{ availableCount }} 个模块 · 全部可用
        </NTag>
        <NButton @click="goBack" type="default" quaternary>返回首页</NButton>
      </template>
    </PageHeader>

    <NGrid :cols="isMobile ? 1 : 3" :x-gap="16" :y-gap="16" class="editor-grid" responsive="screen">
      <NGi v-for="m in editorModules" :key="m.type" :span="1">
        <NCard
          hoverable
          class="editor-card glass-card"
          :class="{ active: activeType === m.type, available: m.available }"
          @click="openEditor(m)"
        >
          <div class="editor-card-inner">
            <div class="editor-icon" :style="{ background: `var(${m.colorVar})15`, color: `var(${m.colorVar})` }">
              <span>{{ m.icon }}</span>
            </div>
            <div class="editor-title">{{ m.title }}</div>
            <div class="editor-desc">{{ m.desc }}</div>
            <div class="editor-tags">
              <NTag
                v-for="t in m.tags"
                :key="t"
                size="small"
                :bordered="false"
                :style="{ background: `var(${m.colorVar})10`, color: `var(${m.colorVar})` }"
              >
                {{ t }}
              </NTag>
            </div>
            <div class="editor-action">
              <NButton type="primary" size="small" :color="`var(${m.colorVar})`">进入编辑器 →</NButton>
            </div>
          </div>
        </NCard>
      </NGi>
    </NGrid>

    <NDivider style="margin: var(--space-lg) 0" />

    <NCard class="glass-card recent-card" :bordered="false">
      <template #header>
        <div class="section-header">
          <span class="section-title">最近编辑</span>
          <NText depth="3" class="section-hint">快速恢复工作上下文</NText>
        </div>
      </template>
      <div v-if="recentEdits.length === 0" class="empty-tip">暂无最近编辑记录</div>
      <NList v-else hoverable>
        <NListItem v-for="(r, i) in recentEdits" :key="i" class="recent-item">
          <div class="recent-item-inner">
            <span class="recent-icon">{{ r.icon }}</span>
            <div class="recent-info">
              <span class="recent-name">{{ r.name }}</span>
              <span class="recent-meta">
                <NTag size="small" :bordered="false">{{ r.type }}</NTag>
                <span class="recent-time">{{ r.time }}</span>
              </span>
            </div>
            <NButton quaternary size="small" type="primary">继续编辑 →</NButton>
          </div>
        </NListItem>
      </NList>
    </NCard>

    <NCard class="glass-card mt-section tips-card" :bordered="false">
      <template #header>
        <div class="section-header">
          <span class="section-title">使用提示</span>
        </div>
      </template>
      <div class="tips-grid">
        <div class="tip-item">
          <span class="tip-icon">💡</span>
          <div class="tip-content">
            <div class="tip-title">文档编辑器</div>
            <p class="tip-desc">支持类似 Word 的富文本编辑，可插入表格、图片、变量占位符</p>
          </div>
        </div>
        <div class="tip-item">
          <span class="tip-icon">🔀</span>
          <div class="tip-content">
            <div class="tip-title">流程图</div>
            <p class="tip-desc">BPMN 2.0 标准支持，可直接生成可执行的工作流定义</p>
          </div>
        </div>
        <div class="tip-item">
          <span class="tip-icon">📋</span>
          <div class="tip-content">
            <div class="tip-title">表单设计器</div>
            <p class="tip-desc">拖拽式设计，自动生成校验规则和数据绑定配置</p>
          </div>
        </div>
      </div>
    </NCard>
  </div>
</template>

<style scoped>
.visual-editor-hub {
  padding: 0;
}

.editor-grid {
  margin-top: var(--space-sm);
}

.editor-card {
  cursor: pointer;
  transition: all 0.25s ease;
  border-radius: var(--radius-lg);
  height: 100%;
  border: 1px solid var(--border-color);
}

.editor-card:hover {
  transform: translateY(-4px);
  box-shadow: var(--shadow-lg);
  border-color: var(--color-primary);
}

.editor-card.active {
  border: 2px solid var(--color-primary);
  box-shadow: var(--shadow-glow);
}

.editor-card-inner {
  text-align: center;
  padding: var(--space-md) var(--space-sm);
}

.editor-icon {
  width: 72px;
  height: 72px;
  border-radius: var(--radius-lg);
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto var(--space-md);
  font-size: 36px;
  transition: transform 0.2s ease;
}

.editor-card:hover .editor-icon {
  transform: scale(1.08);
}

.editor-title {
  font-size: var(--font-size-lg);
  font-weight: 600;
  margin-bottom: var(--space-sm);
  color: var(--text-primary);
}

.editor-desc {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.6;
  min-height: 44px;
  margin-bottom: var(--space-md);
}

.editor-tags {
  display: flex;
  justify-content: center;
  gap: var(--space-xs);
  flex-wrap: wrap;
  margin-bottom: var(--space-md);
}

.editor-action {
  margin-top: var(--space-sm);
}

.section-header {
  display: flex;
  align-items: baseline;
  gap: var(--space-sm);
  flex-wrap: wrap;
}

.section-title {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
}

.section-hint {
  font-size: var(--font-size-sm);
}

.recent-card {
  border-radius: var(--radius-md);
}

.empty-tip {
  text-align: center;
  padding: var(--space-xl);
  color: var(--text-secondary);
}

.recent-item {
  border-radius: var(--radius-sm);
  transition: background 0.15s;
}

.recent-item:hover {
  background: var(--color-bg-hover);
}

.recent-item-inner {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  width: 100%;
  padding: var(--space-xs) 0;
}

.recent-icon {
  font-size: 24px;
  flex-shrink: 0;
}

.recent-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.recent-name {
  font-weight: 500;
  font-size: var(--font-size-base);
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recent-meta {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.recent-time {
  color: var(--text-tertiary);
  font-size: var(--font-size-sm);
}

.tips-card {
  border-radius: var(--radius-md);
}

.tips-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: var(--space-md);
}

.tip-item {
  display: flex;
  gap: var(--space-md);
  padding: var(--space-md);
  border-radius: var(--radius-md);
  background: var(--color-bg-hover);
  border: 1px solid var(--border-color);
  transition: all 0.2s ease;
}

.tip-item:hover {
  border-color: var(--color-primary);
  background: var(--color-primary-light);
}

.tip-icon {
  font-size: 28px;
  flex-shrink: 0;
}

.tip-content {
  flex: 1;
  min-width: 0;
}

.tip-title {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
  margin-bottom: 4px;
}

.tip-desc {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.5;
}

@media (max-width: 767px) {
  .editor-card-inner {
    padding: var(--space-md);
  }

  .editor-icon {
    width: 56px;
    height: 56px;
    font-size: 28px;
  }

  .editor-desc {
    min-height: auto;
  }

  .tips-grid {
    grid-template-columns: 1fr;
  }
}
</style>
