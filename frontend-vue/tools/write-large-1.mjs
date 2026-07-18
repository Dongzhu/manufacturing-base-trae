import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const viewsRoot = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'views')

const projectDetail = `<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NSpace, NTag, NDescriptions, NDescriptionsItem, NDataTable, NProgress, useMessage, type DataTableColumns } from 'naive-ui'
import { getProject } from '@/api/project'
import { getDashboardSummary } from '@/api/dashboard'
import type { ProjectDetail } from '@/api/project'
import type { GoodsBatch } from '@/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@/config/processFlow'
import { useWorkContextStore } from '@/stores/workContext'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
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
  { title: '状态', key: 'lifecycle', width: 80, render: (r) => h(NTag, { type: r.lifecycle === 'active' ? 'success' : 'default' }, () => lifecycleLabel[r.lifecycle] ?? r.lifecycle) },
  { title: '操作', key: 'actions', width: 200, render: (r) => h(NSpace, { size: 4 }, () => [
    h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'batch-detail', params: { id: r.id } }) }, () => '详情'),
    r.lifecycle === 'active' ? h(NButton, { quaternary: true, onClick: () => enterBatch(r) }, () => '进入全链路') : null,
  ]) },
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

function enterProject() { if (!project.value) return; workCtx.enterProject(project.value); router.push({ name: 'dashboard' }) }
function enterBatch(b: GoodsBatch) { workCtx.enterBatch(b); router.push({ name: 'dashboard' }) }
onMounted(load)
</script>

<template>
  <div v-if="project" class="page">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
        <h2>{{ project.name }}</h2>
        <p class="subtitle">{{ project.code }} · {{ project.customer }}</p>
      </div>
      <NSpace wrap class="page-actions">
        <NButton type="primary" @click="enterProject">进入项目全链路</NButton>
        <NButton @click="router.push({ name: 'project-edit', params: { id: project.id } })">编辑</NButton>
        <NButton @click="router.push({ name: 'batch-create', query: { project_id: project.id } })">新建批次</NButton>
      </NSpace>
    </header>
    <div class="glass-card section">
      <h3>项目概览</h3>
      <NDescriptions :column="2" label-placement="left" bordered>
        <NDescriptionsItem label="默认主线">{{ FLOW_LINE_MAP[project.flow_line_id]?.name }}</NDescriptionsItem>
        <NDescriptionsItem label="汇总工序">{{ STAGE_MAP[project.current_stage]?.label }}</NDescriptionsItem>
        <NDescriptionsItem label="活跃批次数">{{ activeBatches.length }}</NDescriptionsItem>
        <NDescriptionsItem label="项目 KPI 进度"><NProgress type="line" :percentage="kpi?.flow_progress ?? 0" style="max-width: 200px" /></NDescriptionsItem>
        <NDescriptionsItem label="采购单（本项目）">{{ kpi?.purchase_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="生产工单（本项目）">{{ kpi?.production_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="根追溯 ID" :span="2">{{ project.root_correlation_id }}</NDescriptionsItem>
      </NDescriptions>
    </div>
    <div class="glass-card section mt-section">
      <header class="section-header"><h3>批次清单</h3><p class="hint">一项目多批次；批次可拆分、跨项目合并；每批次独立 correlation_id</p></header>
      <NDataTable v-if="project.batches.length" :columns="batchColumns" :data="project.batches" striped :scroll-x="800" />
      <EmptyHint v-else title="暂无批次" description="新建批次后将在此展示，支持拆分与跨项目合并" action-label="新建批次" @action="router.push({ name: 'batch-create', query: { project_id: project.id } })" />
    </div>
    <EntityLinkagePanel :correlation-id="project.root_correlation_id" class="mt-section" />
    <div class="glass-card section mt-section">
      <h3>业务治理说明</h3>
      <ul class="gov-list">
        <li>项目进入全链路：聚合该项目下所有批次的 KPI 与单据视图</li>
        <li>批次进入全链路：仅展示该批次 correlation_id 关联的采购/生产/质检/物流/财务</li>
        <li>拆分：原批次 lifecycle=split，子批次继承物料并分配数量，各自独立 correlation_id</li>
        <li>合并：源批次 lifecycle=merged，新批次可归属不同项目（跨项目调拨场景）</li>
      </ul>
    </div>
  </div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`

const files = {
  'project/ProjectDetailView.vue': projectDetail,
}

for (const [rel, content] of Object.entries(files)) {
  const out = path.join(viewsRoot, rel)
  fs.writeFileSync(out, content, 'utf8')
  if (fs.readFileSync(out, 'utf8').includes('????')) throw new Error(rel)
  console.log('OK', rel)
}
