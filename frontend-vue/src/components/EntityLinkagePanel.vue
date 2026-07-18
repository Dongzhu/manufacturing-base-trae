<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { useRouter } from 'vue-router'
import { NCard, NTag, NSpin, NButton, NEmpty, NCollapse, NCollapseItem, NSpace } from 'naive-ui'
import { getTraceLinks, type EntityLink, type LinkGraph } from '@/api/traceability'
import { STAGE_MAP, type ProcessStageKey } from '@/config/processFlow'
import { formatStatus, formatEntityType } from '@/config/displayLabels'
import { navigateLinkageHint } from '@/config/traceEvents'
import { useEntityPermission } from '@/composables/useEntityPermission'
import ScopeLink from '@/components/ScopeLink.vue'
import { getFileDownloadUrl } from '@/api/files'
import { formatFileCategory } from '@/config/displayLabels'

const props = defineProps<{
  correlationId?: string
  projectId?: string
  batchId?: string
  compact?: boolean
  /** 当前页面实体 ID，用于高亮 */
  currentEntityId?: string
}>()

const router = useRouter()
const { canEdit, editRoute } = useEntityPermission()
const loading = ref(false)
const graph = ref<LinkGraph | null>(null)

const stageLabel = (key: string) => STAGE_MAP[key as ProcessStageKey]?.label ?? key

const sortedLinks = computed(() => {
  if (!graph.value?.links) return []
  return [...graph.value.links].sort((a, b) => {
    const oa = STAGE_MAP[a.stage as ProcessStageKey]?.order ?? 99
    const ob = STAGE_MAP[b.stage as ProcessStageKey]?.order ?? 99
    return oa - ob
  })
})

const linksByStage = computed(() => {
  const groups = new Map<string, EntityLink[]>()
  for (const link of sortedLinks.value) {
    const stage = link.stage || 'other'
    if (!groups.has(stage)) groups.set(stage, [])
    groups.get(stage)!.push(link)
  }
  return [...groups.entries()].map(([stage, links]) => ({ stage, label: stageLabel(stage), links }))
})

const defaultExpanded = computed(() => {
  if (props.compact) return ['docs']
  return ['scope', 'docs']
})

const projectLink = computed(() => graph.value?.project)
const batchLink = computed(() => graph.value?.batch)
const ctx = computed(() => graph.value?.context)
const attachments = computed(() => graph.value?.attachments ?? [])

async function load() {
  if (!props.correlationId) {
    graph.value = null
    return
  }
  loading.value = true
  try {
    const res = await getTraceLinks(props.correlationId)
    graph.value = res
  } catch {
    graph.value = null
  } finally {
    loading.value = false
  }
}

function openLink(link: EntityLink) {
  if (!link.route_hint && !link.entity_type) return
  navigateLinkageHint(router, link.route_hint, link.entity_id, link.entity_type, link.source_type)
}

function openEdit(link: EntityLink, e: Event) {
  e.stopPropagation()
  const route = editRoute(link.entity_type, link.source_type)
  if (!route || !canEdit(link.entity_type, link.source_type)) return
  if (route.useEditRoute) {
    void router.push({ name: route.routeName, params: { id: link.entity_id } })
  } else {
    navigateLinkageHint(router, route.routeName, link.entity_id, link.entity_type, link.source_type)
  }
}

function openDelivery() {
  const d = ctx.value?.delivery
  if (!d?.route_hint || !d.entity_id) return
  navigateLinkageHint(router, d.route_hint, d.entity_id, d.entity_type)
}

function openTrace() {
  if (!props.correlationId) return
  void router.push({ name: 'trace-graph', query: { id: props.correlationId } })
}

function openProject() {
  const id = projectLink.value?.id ?? props.projectId
  if (id) void router.push({ name: 'project-detail', params: { id } })
}

function openBatch() {
  const id = batchLink.value?.id ?? props.batchId
  if (id) void router.push({ name: 'batch-detail', params: { id } })
}

function openBom() {
  void router.push({ name: 'production-boms' })
}

watch(() => props.correlationId, load, { immediate: true })
</script>

<template>
  <NCard v-if="correlationId" class="linkage-panel" :bordered="false">
    <template #header>
      <div class="panel-header">
        <span>关联上下文</span>
        <NSpace v-if="!compact" :size="8">
          <NTag v-if="ctx?.delivery" type="warning" :bordered="false" class="delivery-badge" @click="openDelivery">
            交付 · {{ formatStatus(ctx.delivery.status) }}
          </NTag>
          <NButton quaternary type="primary" @click="openTrace">追溯图谱</NButton>
        </NSpace>
      </div>
    </template>

    <NSpin :show="loading">
      <!-- 摘要行：始终可见 -->
      <div class="scope-row">
        <div class="scope-item">
          <span class="scope-label">链路</span>
          <code class="scope-value">{{ correlationId?.slice(0, 8) }}…</code>
        </div>
        <div v-if="projectLink || projectId" class="scope-item">
          <span class="scope-label">项目</span>
          <a class="scope-link" @click="openProject">
            {{ projectLink ? `${projectLink.code} · ${projectLink.name}` : '查看项目' }}
          </a>
        </div>
        <div v-if="batchLink || batchId" class="scope-item">
          <span class="scope-label">批次</span>
          <a class="scope-link" @click="openBatch">
            {{ batchLink ? batchLink.code : '查看批次' }}
          </a>
        </div>
        <div v-if="graph?.current_stage" class="scope-item">
          <span class="scope-label">工序</span>
          <NTag type="info" :bordered="false">{{ stageLabel(graph.current_stage) }}</NTag>
        </div>
        <div v-if="ctx?.product" class="scope-item">
          <span class="scope-label">产品</span>
          <span class="scope-value">{{ ctx.product.name }}</span>
        </div>
      </div>

      <NCollapse v-if="!compact || sortedLinks.length || ctx" :default-expanded-names="defaultExpanded" class="linkage-collapse">
        <!-- 项目与批次 -->
        <NCollapseItem v-if="projectLink || batchLink || projectId || batchId" title="项目与批次" name="scope">
          <div class="context-grid">
            <div v-if="projectLink || projectId" class="context-row">
              <span class="context-label">关联项目</span>
              <ScopeLink
                :project-id="projectLink?.id ?? projectId"
                :project-label="projectLink ? `${projectLink.code} · ${projectLink.name}` : undefined"
              />
            </div>
            <div v-if="batchLink || batchId" class="context-row">
              <span class="context-label">关联批次</span>
              <ScopeLink
                :batch-id="batchLink?.id ?? batchId"
                :batch-label="batchLink ? `${batchLink.code} · ${batchLink.name}` : undefined"
              />
            </div>
            <div v-if="graph?.flow_line_id" class="context-row">
              <span class="context-label">主线流程</span>
              <span>{{ graph.flow_line_id }}</span>
            </div>
          </div>
        </NCollapseItem>

        <!-- 货品与组成 -->
        <NCollapseItem v-if="ctx?.goods || ctx?.product || ctx?.components?.length" title="货品与组成" name="goods">
          <div class="context-grid">
            <div v-if="ctx?.goods" class="context-row">
              <span class="context-label">货品名称</span>
              <span>{{ ctx.goods.material_name }}</span>
            </div>
            <div v-if="ctx?.goods?.material_spec" class="context-row">
              <span class="context-label">货品规格</span>
              <span>{{ ctx.goods.material_spec }}</span>
            </div>
            <div v-if="ctx?.goods" class="context-row">
              <span class="context-label">批次号</span>
              <ScopeLink :batch-id="ctx.goods.batch_id" :batch-label="ctx.goods.lot_no" />
            </div>
            <div v-if="ctx?.product" class="context-row">
              <span class="context-label">产品</span>
              <span>{{ ctx.product.code }} · {{ ctx.product.name }}</span>
            </div>
            <div v-if="ctx?.product?.spec" class="context-row">
              <span class="context-label">产品规格</span>
              <span>{{ ctx.product.spec }}</span>
            </div>
            <div v-if="ctx?.components?.length" class="context-row context-row--block">
              <span class="context-label">组成部件 / 核心原材料</span>
              <div class="components-list">
                <div v-for="(c, i) in ctx.components" :key="i" class="component-item">
                  <span>{{ c.material_code }} · {{ c.material_name }}</span>
                  <span v-if="c.spec" class="component-spec">{{ c.spec }}</span>
                  <NTag :bordered="false" size="small">{{ c.quantity }} {{ c.unit }}</NTag>
                </div>
              </div>
              <NButton quaternary type="primary" size="small" class="mt-sm" @click="openBom">查看物料清单</NButton>
            </div>
          </div>
        </NCollapseItem>

        <!-- 关联单据 -->
        <NCollapseItem v-if="sortedLinks.length" :title="`关联单据（${sortedLinks.length}）`" name="docs">
          <div v-for="group in linksByStage" :key="group.stage" class="stage-group">
            <div class="stage-group-title">{{ group.label }}</div>
            <div class="links-list" :class="{ compact }">
              <div
                v-for="link in group.links"
                :key="`${link.entity_type}-${link.entity_id}`"
                class="link-item"
                :class="{ 'link-item--current': currentEntityId === link.entity_id }"
                @click="openLink(link)"
              >
                <NTag :bordered="false" size="small">{{ formatEntityType(link.entity_type) }}</NTag>
                <span class="link-doc">{{ link.doc_no }}</span>
                <NTag :type="link.status === 'draft' ? 'default' : 'success'" size="small">{{ formatStatus(link.status) }}</NTag>
                <NButton
                  v-if="canEdit(link.entity_type, link.source_type)"
                  quaternary
                  type="primary"
                  size="tiny"
                  class="link-edit"
                  @click="openEdit(link, $event)"
                >
                  编辑
                </NButton>
              </div>
            </div>
          </div>
        </NCollapseItem>

        <!-- 报告与附件 -->
        <NCollapseItem v-if="attachments.length" :title="`报告与附件（${attachments.length}）`" name="attachments">
          <div class="attachments-list">
            <div v-for="att in attachments" :key="att.id" class="attachment-item">
              <div class="attachment-meta">
                <span class="attachment-name">{{ att.original_name }}</span>
                <span class="attachment-sub">
                  {{ att.entity_doc_no ? `${att.entity_doc_no} · ` : '' }}{{ formatFileCategory(att.file_category) }}
                </span>
              </div>
              <NSpace :size="4">
                <NButton quaternary type="primary" size="tiny" tag="a" :href="getFileDownloadUrl(att.id)" target="_blank">下载</NButton>
                <NButton v-if="att.route_hint" quaternary size="tiny" @click="navigateLinkageHint(router, att.route_hint, att.entity_id, att.entity_type)">来源单据</NButton>
              </NSpace>
            </div>
          </div>
        </NCollapseItem>

        <!-- 交付状态 -->
        <NCollapseItem v-if="ctx?.delivery" title="交付状态" name="delivery">
          <div class="context-grid">
            <div class="context-row">
              <span class="context-label">当前环节</span>
              <NTag type="info">{{ stageLabel(ctx.delivery.stage) }}</NTag>
            </div>
            <div class="context-row">
              <span class="context-label">状态</span>
              <NTag :type="ctx.delivery.status === 'delivered' || ctx.delivery.status === 'completed' ? 'success' : 'warning'">
                {{ formatStatus(ctx.delivery.status) }}
              </NTag>
            </div>
            <div v-if="ctx.delivery.doc_no" class="context-row">
              <span class="context-label">关联单号</span>
              <a v-if="ctx.delivery.route_hint" class="scope-link" @click="openDelivery">{{ ctx.delivery.doc_no }}</a>
              <span v-else>{{ ctx.delivery.doc_no }}</span>
            </div>
          </div>
        </NCollapseItem>
      </NCollapse>

      <!-- compact 模式：无 collapse 时的精简列表 -->
      <div v-else-if="compact && sortedLinks.length" class="links-list compact">
        <div
          v-for="link in sortedLinks"
          :key="`${link.entity_type}-${link.entity_id}`"
          class="link-item"
          @click="openLink(link)"
        >
          <NTag :bordered="false" size="small">{{ stageLabel(link.stage) }}</NTag>
          <span class="link-doc">{{ formatEntityType(link.entity_type) }} · {{ link.doc_no }}</span>
          <NTag :type="link.status === 'draft' ? 'default' : 'success'" size="small">{{ formatStatus(link.status) }}</NTag>
        </div>
      </div>

      <NEmpty v-else-if="!loading && !sortedLinks.length && !ctx" description="暂无关联内容" />
    </NSpin>
  </NCard>
</template>
