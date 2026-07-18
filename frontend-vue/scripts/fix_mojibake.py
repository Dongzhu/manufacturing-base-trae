# -*- coding: utf-8 -*-
"""Rewrite Vue files with correct UTF-8 Chinese (workaround for editor encoding issues)."""
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent / "src"

FILES: dict[str, str] = {}

def register(rel: str, content: str) -> None:
    FILES[rel] = content

# --- ProjectDetailView.vue ---
register("views/project/ProjectDetailView.vue", r'''<script setup lang="ts">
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
        <NDescriptionsItem label="链路 KPI 进度"><NProgress type="line" :percentage="kpi?.flow_progress ?? 0" style="max-width: 200px" /></NDescriptionsItem>
        <NDescriptionsItem label="关联采购单">{{ kpi?.purchase_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="关联生产工单">{{ kpi?.production_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="根链路 ID" :span="2">{{ project.root_correlation_id }}</NDescriptionsItem>
      </NDescriptions>
    </div>
    <div class="glass-card section mt-section">
      <header class="section-header">
        <h3>货物批次</h3>
        <p class="hint">每批次独立 correlation_id，承载采购/生产/质检/出库/发货等全链路单据</p>
      </header>
      <NDataTable v-if="project.batches.length" :columns="batchColumns" :data="project.batches" striped :scroll-x="800" />
      <EmptyHint v-else title="暂无批次" description="创建批次后可管理全链路单据与 KPI" action-label="新建批次" @action="router.push({ name: 'batch-create', query: { project_id: project.id } })" />
    </div>
    <EntityLinkagePanel :correlation-id="project.root_correlation_id" class="mt-section" />
    <div class="glass-card section mt-section">
      <h3>治理说明</h3>
      <ul class="gov-list">
        <li>项目级 root_correlation_id 用于汇总视图与跨批次 KPI 统计</li>
        <li>批次级 correlation_id 关联采购/生产/质检/出库/发货/现场/发票等单据</li>
        <li>拆分后原批次 lifecycle=split，子批次继承独立 correlation_id 继续流转</li>
        <li>合并后源批次 lifecycle=merged，目标批次承接合并后的 correlation_id</li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
''')

DATA_DIR = Path(__file__).resolve().parent / "data"

DATA_FILES = {
    "views/project/BatchDetailView.vue": "BatchDetailView.vue",
    "views/warehouse/OutboundView.vue": "OutboundView.vue",
    "views/templates/CustomTemplateListView.vue": "CustomTemplateListView.vue",
    "views/quality/QualityTemplateListView.vue": "QualityTemplateListView.vue",
    "views/quality/InspectionListView.vue": "InspectionListView.vue",
    "views/production/ProductionOrderListView.vue": "ProductionOrderListView.vue",
    "views/logistics/ShipmentListView.vue": "ShipmentListView.vue",
    "views/purchase/SupplierListView.vue": "SupplierListView.vue",
    "views/purchase/PurchaseOrderListView.vue": "PurchaseOrderListView.vue",
    "views/finance/InvoiceListView.vue": "InvoiceListView.vue",
}

for rel, fname in DATA_FILES.items():
    FILES[rel] = (DATA_DIR / fname).read_text(encoding="utf-8")

def main() -> None:
    for rel, content in FILES.items():
        path = ROOT / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8", newline="\n")
        print(f"fixed: {rel}")

if __name__ == "__main__":
    main()
