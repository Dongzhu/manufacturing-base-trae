<script setup lang="ts">
import { computed, onMounted, ref, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NTag, NButton, NSpace, NPopconfirm, NDrawer, NDrawerContent,
  NTooltip, useMessage, type DataTableColumns,
} from 'naive-ui'
import { listProjects, deleteProject } from '@/api/project'
import type { Project } from '@/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@/config/processFlow'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkContextStore } from '@/stores/workContext'
import { useWorkScope } from '@/composables/useWorkScope'
import { useHoverInfo } from '@/composables/useHoverInfo'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import ProjectScopeTreeSelect from '@/components/ProjectScopeTreeSelect.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useListTable } from '@/composables/useListTable'

const router = useRouter()
const message = useMessage()
const workCtx = useWorkContextStore()
const { isMobile } = useBreakpoints()
const { isScoped, label: scopeLabel } = useWorkScope()

const statusType: Record<string, 'default' | 'info' | 'warning' | 'success'> = {
  planning: 'default', executing: 'info', delivering: 'warning', completed: 'success',
}
const statusLabel: Record<string, string> = {
  planning: '规划中', executing: '执行中', delivering: '交付中', completed: '已完工',
}

const currentProjectId = computed(() => workCtx.project_id)
const currentBatchId = computed(() => workCtx.batch_id)

const navDrawerVisible = ref(false)
const drawerWidth = computed(() => (isMobile.value ? '100%' : 420))

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<Project>({ cardClass: 'project-hover-info' })

function openNavDrawer() {
  navDrawerVisible.value = true
}

function formatTime(v?: string) {
  if (!v) return '—'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return v
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount,
  load, handlePageChange, handlePageSizeChange, handleCheck, getRowKey, batchDelete,
} = useListTable<Project>(
  async (params) => {
    const res = await listProjects({
      page: params.page as number,
      page_size: params.page_size as number,
    })
    return { items: res.items, total: res.total }
  },
  { initialPageSize: 50 },
)

function isCurrentProject(p: Project): boolean {
  if (currentBatchId.value) {
    return p.id === currentProjectId.value
  }
  return currentProjectId.value === p.id
}

function enterProject(p: Project) {
  workCtx.enterProject(p)
  router.push({ name: 'dashboard' })
}

async function handleDelete(p: Project) {
  try {
    await deleteProject(p.id)
    message.success('项目已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteProject(id as string)
  }, '项目已删除')
  load()
}

const columns: DataTableColumns<Project> = [
  { type: 'selection', width: 36 },
  {
    title: '',
    key: '_current',
    width: 44,
    render: (r) => isCurrentProject(r)
      ? h(NTag, { type: 'success', size: 'small', bordered: false }, () => '当前')
      : null,
  },
  { title: '项目编号', key: 'code', width: 122, ellipsis: { tooltip: true } },
  { title: '项目名称', key: 'name', minWidth: 180, ellipsis: { tooltip: true } },
  { title: '客户', key: 'customer', width: 104, ellipsis: { tooltip: true } },
  { title: '默认主线', key: 'flow_line_id', width: 84, render: (r) => FLOW_LINE_MAP[r.flow_line_id]?.name ?? r.flow_line_id, ellipsis: { tooltip: true } },
  { title: '汇总工序', key: 'current_stage', width: 76, render: (r) => STAGE_MAP[r.current_stage]?.label ?? r.current_stage, ellipsis: { tooltip: true } },
  { title: '状态', key: 'status', width: 68, render: (r) => h(NTag, { type: statusType[r.status], size: 'small' }, () => statusLabel[r.status]) },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    fixed: 'right',
    render: (row) =>
      h(TableActions, {
        row,
        size: 'small',
        gap: 4,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: Project) => router.push({ name: 'project-detail', params: { id: r.id } }),
          },
          {
            key: 'enter',
            label: isCurrentProject(row) ? '已选' : '进入',
            disabled: () => isCurrentProject(row),
            handler: (r: Project) => enterProject(r),
          },
          {
            key: 'edit',
            label: '编辑',
            handler: (r: Project) => router.push({ name: 'project-edit', params: { id: r.id } }),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该项目？（需无活跃批次）',
            handler: (r: Project) => handleDelete(r),
          },
        ],
      }),
  },
]

onMounted(load)


</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>项目管理</h2>
        <p class="subtitle">
          <template v-if="isScoped">当前隔离视图：{{ scopeLabel }} · 点击「进入全链路」切换项目</template>
          <template v-else>项目为业务容器，可含多批次货物；支持层级、关联关系与批量导入</template>
        </p>
      </div>
      <NSpace class="page-actions" wrap>
        <NTooltip placement="bottom" :delay="400">
          <template #trigger>
            <NButton
              class="project-nav-trigger"
              :class="{ 'is-active': workCtx.isScoped }"
              :aria-label="'项目导航'"
              data-testid="project-nav-trigger"
              @click="openNavDrawer"
            >
              <span class="nav-trigger-icon" aria-hidden="true">📁</span>
              <span class="nav-trigger-text">项目导航</span>
            </NButton>
          </template>
          按项目层级 / 批次关联快速筛选
        </NTooltip>
        <NButton type="primary" @click="router.push({ name: 'project-create' })">新建项目</NButton>
        <ImportExportToolbar entity="projects" label="项目" :importable="false" />
        <ImportExportToolbar entity="project_relations" label="关联" @imported="load" />
      </NSpace>
    </header>
    <div class="project-layout">
      <div class="project-main">
        <div v-if="hasSelection" class="batch-toolbar glass-card">
          <span class="batch-info">已选 {{ selectedCount }} 项</span>
          <NPopconfirm @positive-click="handleBatchDelete">
            <template #trigger>
              <NButton type="error" ghost>批量删除</NButton>
            </template>
            确认删除选中的项目？
          </NPopconfirm>
        </div>
        <div class="glass-card table-wrap">
          <EmptyHint
            v-if="!loading && !data.length"
            title="暂无项目"
            description="创建项目后可管理多批次货物与全链路单据"
            action-label="新建项目"
            @action="router.push({ name: 'project-create' })"
          />
          <NDataTable
            v-else
            :loading="loading"
            :columns="columns"
            :data="data"
            :scroll-x="isMobile ? 860 : 940"
            :row-class-name="(r: Project) => isCurrentProject(r) ? 'row-current' : ''"
            :row-props="getRowProps"
            striped
            :checked-row-keys="checkedRowKeys"
            @update:checked-row-keys="handleCheck"
            :row-key="getRowKey"
            :pagination="{
              page,
              pageSize,
              itemCount: total,
              onUpdatePage: (p: number) => { handlePageChange(p); load() },
              onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
            }"
          />
        </div>
      </div>
    </div>

    <NDrawer
      v-model:show="navDrawerVisible"
      :width="drawerWidth"
      placement="left"
      :native-scrollbar="false"
      class="project-nav-drawer"
    >
      <NDrawerContent
        title="项目导航"
        closable
        :native-scrollbar="false"
        class="project-nav-drawer__content"
      >
        <template #header>
          <div class="project-nav-drawer__header">
            <span class="project-nav-drawer__title">项目导航</span>
            <span class="project-nav-drawer__hint">按项目层级 / 批次关联，可搜索单号 / 关键字</span>
          </div>
        </template>
        <ProjectScopeTreeSelect
          variant="panel"
          :auto-scope="true"
          width="100%"
          @select="navDrawerVisible = false"
          @hit="navDrawerVisible = false"
        />
      </NDrawerContent>
    </NDrawer>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="project-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredRow" :type="statusType[hoveredRow.status] || 'default'" size="small" :bordered="false">
          {{ statusLabel[hoveredRow.status] || hoveredRow.status }}
        </NTag>
        <span class="hover-info-card__code">{{ hoveredRow?.code }}</span>
      </template>
      <template v-if="hoveredRow">
        <div class="hover-info-card__title" :title="hoveredRow.name">{{ hoveredRow.name }}</div>
        <dl class="hover-info-card__grid">
          <div>
            <dt>客户</dt>
            <dd>{{ hoveredRow.customer_name || hoveredRow.customer || '—' }}</dd>
          </div>
          <div>
            <dt>默认主线</dt>
            <dd>{{ FLOW_LINE_MAP[hoveredRow.flow_line_id]?.name || hoveredRow.flow_line_id || '—' }}</dd>
          </div>
          <div>
            <dt>汇总工序</dt>
            <dd>{{ STAGE_MAP[hoveredRow.current_stage]?.label || hoveredRow.current_stage || '—' }}</dd>
          </div>
          <div>
            <dt>更新时间</dt>
            <dd>{{ formatTime(hoveredRow.updated_at || hoveredRow.created_at) }}</dd>
          </div>
        </dl>
        <div v-if="hoveredRow.remark" class="hover-info-card__remark">{{ hoveredRow.remark }}</div>
      </template>
      <template #footer>
        <NButton v-if="hoveredRow" size="small" tertiary @click="enterProject(hoveredRow)">进入项目</NButton>
        <NButton v-if="hoveredRow" size="small" tertiary @click="router.push({ name: 'project-detail', params: { id: hoveredRow.id } })">查看详情</NButton>
      </template>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.project-layout {
  display: block;
  min-width: 0;
}

.project-main {
  min-width: 0;
  overflow: hidden;
  max-width: 100%;
}

.project-nav-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0 12px;
  height: 32px;
  border-radius: 8px;
  font-size: 13px;
  line-height: 1;
  color: var(--text-color-2, rgba(0, 0, 0, 0.78));
  background: rgba(22, 93, 255, 0.04);
  border: 1px solid rgba(22, 93, 255, 0.18);
  transition: all 0.18s ease;
}
.project-nav-trigger:hover {
  background: rgba(22, 93, 255, 0.1);
  border-color: rgba(22, 93, 255, 0.32);
  transform: translateY(-1px);
}
.project-nav-trigger.is-active {
  background: rgba(22, 93, 255, 0.12);
  border-color: rgba(22, 93, 255, 0.5);
  color: var(--color-primary, #165DFF);
}
.nav-trigger-icon {
  font-size: 14px;
  line-height: 1;
}
.nav-trigger-text {
  font-weight: 500;
}

.project-nav-drawer__content :deep(.project-scope-tree) {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.project-nav-drawer__content :deep(.scope-panel--inline) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  max-height: none !important;
}
.project-nav-drawer__content :deep(.scope-tree-area) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.project-nav-drawer__content :deep(.scope-tree) {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
}

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 14px;
  margin-bottom: 12px;
}
.batch-info {
  color: var(--text-color-2);
  font-size: 14px;
}

:deep(.row-current) {
  background: rgba(22, 93, 255, 0.06) !important;
}
:deep(.row-current td) {
  background: transparent !important;
}

@media (max-width: 900px) {
  .nav-trigger-text {
    display: none;
  }
  .project-nav-trigger {
    padding: 0 10px;
  }
}
</style>

<style>
.n-drawer.project-nav-drawer .n-drawer-content-wrapper,
.n-drawer.project-nav-drawer .n-drawer-content {
  height: 100% !important;
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-height: 0;
}
.n-drawer.project-nav-drawer .n-drawer-body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  display: flex;
  flex-direction: column;
}
.n-drawer.project-nav-drawer .n-drawer-content .project-scope-tree,
.n-drawer.project-nav-drawer .n-drawer-content .scope-panel--inline,
.n-drawer.project-nav-drawer .n-drawer-content .scope-tree-area {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.n-drawer.project-nav-drawer .n-drawer-content .scope-tree {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
}
</style>
