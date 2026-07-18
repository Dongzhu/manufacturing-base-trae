<template>
  <div class="bom-hierarchy-tree">
    <n-spin :show="loading">
      <n-tree
        v-if="treeData.length > 0"
        :data="treeData"
        :default-expand-all="true"
        key-field="key"
        label-field="label"
        children-field="children"
        block-line
        :render-label="renderTreeLabel"
        @node-click="handleNodeClick"
      />
      <n-empty v-else-if="!loading" description="暂无层级数据" />
    </n-spin>

    <HoverInfoCard
      :visible="hoverNodeVisible && !!hoveredNode"
      :style="hoverNodeStyle"
      class="bom-hierarchy-hover-info"
      @mouseenter="handleNodeCardEnter"
      @mouseleave="handleNodeCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredNode" size="small" :bordered="false" :type="levelTagTypeMap[hoveredNode.level || ''] || 'default'">
          {{ levelLabelMap[hoveredNode.level || ''] || 'BOM' }}
        </NTag>
        <span class="hover-info-card__code">{{ hoveredNode?.bomNo || hoveredNode?.bomId }}</span>
      </template>
      <template v-if="hoveredNode">
        <div class="hover-info-card__title" :title="hoveredNode.label">
          {{ hoveredNode.label }}
        </div>
        <dl class="hover-info-card__grid">
          <div v-if="hoveredNode.bomId">
            <dt>BOM ID</dt>
            <dd>{{ hoveredNode.bomId }}</dd>
          </div>
          <div v-if="hoveredNode.children?.length">
            <dt>子节点数</dt>
            <dd>{{ hoveredNode.children.length }} 个</dd>
          </div>
        </dl>
      </template>
    </HoverInfoCard>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NTree, NSpin, NEmpty, NTag } from 'naive-ui'
import { bomScopeAPI } from '@/api/bom-scope'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

interface TreeNode {
  key: string
  label: string
  level?: string
  bomId?: string
  bomNo?: string
  children?: TreeNode[]
}

const emit = defineEmits<{ select: [bomId: string, level: string] }>()

const loading = ref(false)
const treeData = ref<TreeNode[]>([])

const {
  hoveredItem: hoveredNode,
  cardStyle: hoverNodeStyle,
  isVisible: hoverNodeVisible,
  handleEnter: handleNodeEnter,
  handleLeave: handleNodeLeave,
  handleCardEnter: handleNodeCardEnter,
  handleCardLeave: handleNodeCardLeave,
} = useHoverInfo<TreeNode>({ cardClass: 'bom-hierarchy-hover-info' })

const levelLabelMap: Record<string, string> = {
  project: '项目',
  batch: '批次',
  product: '产品',
}

const levelTagTypeMap: Record<string, 'success' | 'info' | 'warning' | 'default'> = {
  project: 'success',
  batch: 'warning',
  product: 'info',
}

const buildTree = async () => {
  loading.value = true
  try {
    const projRes = await bomScopeAPI.listProjectBOMs('all')
    const projectData = projRes || []
    const projects = Array.isArray(projectData) ? projectData : ((projectData as any)?.items || [])

    let batches: any[] = []
    try {
      const batchRes = await bomScopeAPI.listBatchBOMs('all')
      const batchData = batchRes || []
      batches = Array.isArray(batchData) ? batchData : ((batchData as any)?.items || [])
    } catch { /* skip */ }

    // 一次性加载所有产品级BOM
    let products: any[] = []
    try {
      const prodRes = await bomScopeAPI.listProductBOMs('all')
      const prodData = prodRes || []
      products = Array.isArray(prodData) ? prodData : ((prodData as any)?.items || [])
    } catch { /* skip */ }

    // 构建 batchId -> products[] 映射
    const productMap: Record<string, any[]> = {}
    for (const prod of products) {
      const bid = prod.batch_id || ''
      if (!productMap[bid]) productMap[bid] = []
      productMap[bid].push(prod)
    }

    // 构建 projectId -> batchNodes[] 映射
    const batchMap: Record<string, TreeNode[]> = {}
    for (const batch of batches) {
      const pid = batch.project_id || ''
      if (!batchMap[pid]) batchMap[pid] = []

      const batchNode: TreeNode = {
        key: `batch-${batch.id}`,
        label: `批次: ${batch.bom_no || batch.id}`,
        level: 'batch',
        bomId: batch.id,
        bomNo: batch.bom_no,
        children: [],
      }

      // 添加该批次下的产品级BOM子节点
      const prods = productMap[batch.id] || []
      for (const prod of prods) {
        batchNode.children!.push({
          key: `product-${prod.id}`,
          label: `产品: ${prod.bom_no || prod.id}`,
          level: 'product',
          bomId: prod.id,
          bomNo: prod.bom_no,
          children: [],
        })
      }

      batchMap[pid].push(batchNode)
    }

    const nodes: TreeNode[] = []
    for (const proj of projects) {
      nodes.push({
        key: `project-${proj.id}`,
        label: `项目: ${proj.bom_no || proj.id}`,
        level: 'project',
        bomId: proj.id,
        bomNo: proj.bom_no,
        children: batchMap[proj.id] || [],
      })
    }

    treeData.value = nodes
  } catch {
    treeData.value = []
  } finally {
    loading.value = false
  }
}

const handleNodeClick = (data: TreeNode) => {
  if (data.bomId) {
    emit('select', data.bomId, data.level || '')
  }
}

// 树节点 label 渲染：单行 ellipsis + title 兜底（防长批次/项目号被切）
// 直接用 .safe-label 全局类，无需独立 CSS
const renderTreeLabel = ({ option }: { option: any }) => {
  const node = option as TreeNode
  const text = String(node?.label ?? '')
  return h('span', {
    title: text,
    class: 'safe-label bom-hierarchy-node-label-wrap',
    style: { display: 'inline-flex', alignItems: 'center', gap: '6px', width: '100%', minWidth: 0 },
    onMouseenter: (e: MouseEvent) => handleNodeEnter(node, e),
    onMouseleave: (e: MouseEvent) => handleNodeLeave(e),
  }, text || '—')
}

onMounted(buildTree)
</script>