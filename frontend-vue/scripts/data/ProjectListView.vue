<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NTag, NButton, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listProjects, deleteProject } from '@/api/project'
import type { Project } from '@/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@/config/processFlow'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkContextStore } from '@/stores/workContext'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'

const router = useRouter()
const message = useMessage()
const workCtx = useWorkContextStore()
const { isMobile } = useBreakpoints()
const loading = ref(false)
const projects = ref<Project[]>([])

const statusType: Record<string, 'default' | 'info' | 'warning' | 'success'> = {
  planning: 'default', executing: 'info', delivering: 'warning', completed: 'success',
}
const statusLabel: Record<string, string> = {
  planning: '规划中', executing: '执行中', delivering: '交付中', completed: '已完工',
}

async function load() {
  loading.value = true
  try {
    projects.value = (await listProjects({ page_size: 50 })).data.items
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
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

const columns: DataTableColumns<Project> = [
  { title: '项目编号', key: 'code', width: 140 },
  { title: '项目名称', key: 'name', minWidth: 180 },
  { title: '客户', key: 'customer', width: 140 },
  { title: '默认主线', key: 'flow_line_id', width: 150, render: (r) => FLOW_LINE_MAP[r.flow_line_id]?.name ?? r.flow_line_id },
  { title: '汇总工序', key: 'current_stage', width: 110, render: (r) => STAGE_MAP[r.current_stage]?.label ?? r.current_stage },
  { title: '状态', key: 'status', width: 90, render: (r) => h(NTag, { type: statusType[r.status] }, () => statusLabel[r.status]) },
  {
    title: '操作',
    key: 'actions',
    width: 320,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'project-detail', params: { id: r.id } }) }, () => '详情'),
        h(NButton, { quaternary: true, onClick: () => enterProject(r) }, () => '进入全链路'),
        h(NButton, { quaternary: true, onClick: () => router.push({ name: 'project-edit', params: { id: r.id } }) }, () => '编辑'),
        h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, {
          trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
          default: () => '确认删除该项目？（需无活跃批次）',
        }),
      ]),
  },
]

onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>项目管理</h2>
        <p class="subtitle">项目为业务容器，可含多批次货物；每批次独立链路标识承载全链路单据</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="projects" /></div>
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar entity="projects" label="项目" :importable="false" />
        <NButton type="primary" @click="router.push({ name: 'project-create' })">新建项目</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint
        v-if="!loading && !projects.length"
        title="暂无项目"
        description="创建项目后可管理多批次货物与全链路单据"
        action-label="新建项目"
        @action="router.push({ name: 'project-create' })"
      />
      <NDataTable v-else :loading="loading" :columns="columns" :data="projects" :scroll-x="isMobile ? 900 : undefined" striped />
    </div>
  </div>
</template>
