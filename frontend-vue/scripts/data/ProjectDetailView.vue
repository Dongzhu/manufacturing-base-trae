<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NSpace, NTag, NDescriptions, NDescriptionsItem, NDataTable, NProgress, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { getProject, deleteProject } from '@/api/project'
import { getDashboardSummary } from '@/api/dashboard'
import type { ProjectDetail } from '@/api/project'
import type { GoodsBatch } from '@/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@/config/processFlow'
import { useWorkContextStore } from '@/stores/workContext'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const workCtx = useWorkContextStore()
const loading = ref(true)
const project = ref<ProjectDetail | null>(null)
const kpi = ref<{ flow_progress?: number; purchase_orders?: number; production_orders?: number } | null>(null)

const lifecycleLabel: Record<string, string> = { active: '活跃', split: '已拆分', merged: '已合并', closed: '已关闭' }

const batchColumns: DataTableColumns<GoodsBatch> = [
  { title: '批次号', key: 'lot_no', width: 160 },
  { title: '物料', key: 'material_name', minWidth: 140 },
  { title: '数量', key: 'quantity', width: 80 },
  { title: '主线', key: 'flow_line_id', width: 120, render: (r) => FLOW_LINE_MAP[r.flow_line_id]?.name ?? r.flow_line_id },
  { title: '当前工序', key: 'current_stage', width: 100, render: (r) => STAGE_MAP[r.current_stage]?.label ?? r.current_stage },
  { title: '生命周期', key: 'lifecycle', width: 80, render: (r) => h(NTag, { type: r.lifecycle === 'active' ? 'success' : 'default' }, () => lifecycleLabel[r.lifecycle] ?? r.lifecycle) },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'batch-detail', params: { id: r.id } }) }, () => '详情'),
        r.lifecycle === 'active' ? h(NButton, { quaternary: true, onClick: () => enterBatch(r) }, () => '进入全链路') : null,
      ]),
  },
]

const activeBatches = computed(() => project.value?.batches.filter((b) => b.lifecycle === 'active') ?? [])

async function load() {
  loading.value = true
  try {
    const id = String(route.params.id)
    const [projRes, dashRes] = await Promise.all([getProject(id), getDashboardSummary({ project_id: id })])
    project.value = projRes.data
    kpi.value = dashRes.data
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function enterProject() {
  if (!project.value) return
  workCtx.enterProject(project.value)
  router.push({ name: 'dashboard' })
}

function enterBatch(b: GoodsBatch) {
  workCtx.enterBatch(b)
  router.push({ name: 'dashboard' })
}

async function handleDelete() {
  if (!project.value) return
  try {
    await deleteProject(project.value.id)
    message.success('项目已删除')
    router.push({ name: 'projects' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)
</script>

<template>
  <div v-if="project" class="page">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
        <h2>{{ project.name }}</h2>
        <p class="subtitle">{{ project.code }} · {{ project.customer }}</p>
        <EntityCapabilityTags entity-key="projects" />
      </div>
      <NSpace wrap class="page-actions">
        <NButton type="primary" @click="enterProject">进入全链路工作台</NButton>
        <NButton @click="router.push({ name: 'project-edit', params: { id: project.id } })">编辑</NButton>
        <NButton @click="router.push({ name: 'batch-create', query: { project_id: project.id } })">新建批次</NButton>
        <NPopconfirm @positive-click="handleDelete">
          <template #trigger><NButton type="error" quaternary>删除项目</NButton></template>
          确认删除该项目？（需无活跃批次）
        </NPopconfirm>
      </NSpace>
    </header>
    <div class="glass-card section">
      <h3>项目概览</h3>
      <NDescriptions :column="2" label-placement="left" bordered>
        <NDescriptionsItem label="默认主线">{{ FLOW_LINE_MAP[project.flow_line_id]?.name }}</NDescriptionsItem>
        <NDescriptionsItem label="汇总工序">{{ STAGE_MAP[project.current_stage]?.label }}</NDescriptionsItem>
        <NDescriptionsItem label="活跃批次数">{{ activeBatches.length }}</NDescriptionsItem>
        <NDescriptionsItem label="流程进度"><NProgress type="line" :percentage="kpi?.flow_progress ?? 0" style="max-width: 200px" /></NDescriptionsItem>
        <NDescriptionsItem label="关联采购单">{{ kpi?.purchase_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="关联生产工单">{{ kpi?.production_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="根链路标识" :span="2">{{ project.root_correlation_id }}</NDescriptionsItem>
      </NDescriptions>
    </div>
    <div class="glass-card section mt-section">
      <header class="section-header">
        <h3>货物批次</h3>
        <p class="hint">每批次独立链路标识，承载采购/生产/质检/出库/发货等全链路单据</p>
      </header>
      <NDataTable v-if="project.batches.length" :columns="batchColumns" :data="project.batches" striped :scroll-x="800" />
      <EmptyHint v-else title="暂无批次" description="创建批次后可管理全链路单据与进度指标" action-label="新建批次" @action="router.push({ name: 'batch-create', query: { project_id: project.id } })" />
    </div>
    <EntityLinkagePanel :correlation-id="project.root_correlation_id" class="mt-section" />
    <div class="glass-card section mt-section">
      <h3>治理说明</h3>
      <ul class="gov-list">
        <li>项目级根链路标识用于汇总视图与跨批次进度统计</li>
        <li>批次级链路标识关联采购/生产/质检/出库/发货/现场/发票等单据</li>
        <li>拆分后原批次生命周期变为「已拆分」，子批次继承独立链路标识继续流转</li>
        <li>合并后源批次生命周期变为「已合并」，目标批次承接合并后的链路标识</li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
