<script setup lang="ts">
import { computed, h, ref } from 'vue'
import { NTree, NTag, NEmpty, NSpace, NButton } from 'naive-ui'
import type { TreeOption } from 'naive-ui'
import type { BOM } from '@/api/production'
import type { BomTreeNode as ApiBomTreeNode } from '@/api/production'
import { buildVsBomTree, type BomTreeNode as VsBomTreeNode } from '@/config/vsBomTree'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from './HoverInfoCard.vue'

const props = defineProps<{
  productName?: string
  bom?: BOM | null | undefined
  treeData?: ApiBomTreeNode[]
}>()

const expandedKeys = ref<string[]>([])

interface UnifiedNode {
  key: string
  label: string
  name: string
  code?: string
  level: string | number
  quantity?: number
  unit?: string
  spec?: string
  is_key_part?: boolean
  process_stage?: string
  sub_process?: string
  children?: UnifiedNode[]
}

const {
  hoveredItem: hoveredNode,
  cardStyle: hoverNodeStyle,
  isVisible: hoverNodeVisible,
  handleEnter: handleNodeEnter,
  handleLeave: handleNodeLeave,
  handleCardEnter: handleNodeCardEnter,
  handleCardLeave: handleNodeCardLeave,
} = useHoverInfo<UnifiedNode>({ cardClass: 'bom-panel-tree-hover-info' })

function apiToUnified(n: ApiBomTreeNode): UnifiedNode {
  const name = n.name || n.code || ''
  return {
    key: n.id || `api-${n.code}`,
    label: name,
    name,
    code: n.code,
    level: n.level ?? 4,
    quantity: n.quantity,
    unit: n.unit,
    spec: n.spec,
    is_key_part: n.is_key_part,
    process_stage: n.process_stage,
    sub_process: n.sub_process,
    children: n.children?.map(apiToUnified),
  }
}

function vsToUnified(n: VsBomTreeNode): UnifiedNode {
  return {
    ...n,
    name: n.label,
  } as unknown as UnifiedNode
}

const legacyTree = computed(() => buildVsBomTree(props.productName ?? '', props.bom))

const unifiedNodes = computed((): UnifiedNode[] => {
  if (props.treeData && props.treeData.length > 0) {
    return props.treeData.map(apiToUnified)
  }
  return legacyTree.value.map(vsToUnified)
})

const nodeCount = computed(() => {
  let n = 0
function count(nodes: UnifiedNode[]) {
    for (const node of nodes) {
      n++
      if (node.children?.length) count(node.children)
    }
  }
  count(unifiedNodes.value)
  return n
})

const keyPartCount = computed(() => {
  let n = 0
function count(nodes: UnifiedNode[]) {
    for (const node of nodes) {
      if (node.is_key_part) n++
      if (node.children?.length) count(node.children)
    }
  }
  count(unifiedNodes.value)
  return n
})

const levelTag: Record<string, { label: string; type: 'success' | 'info' | 'warning' | 'default' }> = {
  '1': { label: '成品', type: 'success' },
  '2': { label: '子系统', type: 'info' },
  '3': { label: '设备', type: 'warning' },
  '4': { label: '物料', type: 'default' },
  L1: { label: '成品', type: 'success' },
  L2: { label: '子系统', type: 'info' },
  L3: { label: '设备', type: 'warning' },
  L4: { label: '物料', type: 'default' },
}

function renderLabel(node: UnifiedNode): string {
  const parts = [node.label]
  if (node.quantity != null && node.level !== 1 && node.level !== '1' && node.level !== 'L1' && node.level !== 'L2' && node.level !== '2') {
    parts.push(`×${node.quantity}${node.unit ? ' ' + node.unit: ''}`)
  }
  return parts.join('')
}

function hTag(label: string, type: 'success' | 'info' | 'warning' | 'default') {
  return h(NTag, { size: 'small', type, bordered: false, style: 'margin-right: 6px' }, () => label)
}

function renderNodeContent(node: UnifiedNode) {
  const levelStr = String(node.level)
  const tag = levelTag[levelStr]
  const elements: any[] = []
  if (tag) {
    elements.push(hTag(tag.label, tag.type))
  }
  elements.push(renderLabel(node))
  if (node.is_key_part) {
    elements.push(h(NTag, { type: 'error', size: 'tiny', bordered: false, round: true }, () => '关键'))
  }
  if (node.spec) {
    elements.push(h('span', { style: 'font-size: 0.8em; color: var(--text-secondary)' }, () => `(${node.spec})`))
  }
  return h(NSpace, { size: 4, wrap: true, align: 'center' }, () => elements)
}

function renderTreeLabel({ option }: { option: any }) {
  const node = option._node as UnifiedNode
  return h('span', {
    class: 'bom-panel-node-label-wrap',
    style: { display: 'inline-flex', alignItems: 'center', gap: '6px', width: '100%', minWidth: 0 },
    onMouseenter: (e: MouseEvent) => handleNodeEnter(node, e),
    onMouseleave: (e: MouseEvent) => handleNodeLeave(e),
  }, [renderNodeContent(node)])
}

function toTreeOption(node: UnifiedNode): TreeOption {
  return {
    key: node.key,
    label: node.name,
    _node: node,
    children: node.children?.map(toTreeOption),
  } as TreeOption
}

const options = computed((): TreeOption[] => unifiedNodes.value.map(toTreeOption))

const defaultExpanded = computed(() => {
  const keys: string[] = []
  function collect(nodes: UnifiedNode[]) {
    for (const node of nodes) {
      keys.push(node.key)
      if (node.children?.length) collect(node.children)
    }
  }
  collect(unifiedNodes.value)
  return keys
})

function handleExpand(keys: string[]) {
  expandedKeys.value = keys
}
</script>

<template>
  <div class="bom-tree-panel">
    <div class="bom-tree-header">
      <div class="bom-tree-title-row">
        <span class="bom-tree-title">四级 BOM 结构</span>
        <NSpace :size="8">
          <NTag size="small" :bordered="false" type="info">共 {{ nodeCount }} 节点</NTag>
          <NTag v-if="keyPartCount > 0" size="small" :bordered="false" type="error">{{ keyPartCount }} 关键件</NTag>
        </NSpace>
      </div>
      <p class="bom-tree-hint">
        <span class="level-legend">
          <NTag size="tiny" type="success" :bordered="false">L1成品</NTag>
          <NTag size="tiny" type="info" :bordered="false">L2子系统</NTag>
          <NTag size="tiny" type="warning" :bordered="false">L3设备</NTag>
          <NTag size="tiny" :bordered="false">L4物料</NTag>
          <NTag size="tiny" type="error" :bordered="false">关键件</NTag>
        </span>
      </p>
    </div>
    
    <div class="bom-tree-content">
      <NTree
        v-if="options.length"
        block-line
        selectable
        :data="options"
        :expanded-keys="expandedKeys.length ? expandedKeys : defaultExpanded"
        :default-expanded-keys="defaultExpanded"
        :render-label="renderTreeLabel"
        @update:expanded-keys="handleExpand"
        class="bom-tree"
      />
      <NEmpty v-else description="暂无 BOM 树数据" size="small" />
    </div>
    
    <div class="bom-tree-footer" v-if="options.length > 0">
      <div class="expand-actions">
        <NButton 
          v-if="expandedKeys.length < nodeCount" 
          size="small" 
          text 
          @click="expandedKeys = defaultExpanded"
        >
          展开全部
        </NButton>
        <NButton 
          v-if="expandedKeys.length > 0" 
          size="small" 
          text 
          @click="expandedKeys = []"
        >
          收起全部
        </NButton>
      </div>
    </div>

    <HoverInfoCard
      :visible="hoverNodeVisible && !!hoveredNode"
      :style="hoverNodeStyle"
      class="bom-panel-tree-hover-info"
      @mouseenter="handleNodeCardEnter"
      @mouseleave="handleNodeCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredNode" size="small" :bordered="false" :type="levelTag[String(hoveredNode.level)]?.type || 'default'">
          {{ levelTag[String(hoveredNode.level)]?.label || 'L' + hoveredNode.level }}
        </NTag>
        <NTag v-if="hoveredNode?.is_key_part" size="small" :bordered="false" type="error" round>
          关键件
        </NTag>
        <span class="hover-info-card__code">{{ hoveredNode?.code || hoveredNode?.key }}</span>
      </template>
      <template v-if="hoveredNode">
        <div class="hover-info-card__title" :title="hoveredNode.name">
          {{ hoveredNode.name || hoveredNode.label }}
        </div>
        <dl class="hover-info-card__grid">
          <div v-if="hoveredNode.quantity != null && hoveredNode.level !== 1 && hoveredNode.level !== '1' && hoveredNode.level !== 'L1'">
            <dt>数量</dt>
            <dd>{{ hoveredNode.quantity }} {{ hoveredNode.unit || '' }}</dd>
          </div>
          <div v-if="hoveredNode.spec">
            <dt>规格</dt>
            <dd>{{ hoveredNode.spec }}</dd>
          </div>
          <div v-if="hoveredNode.process_stage">
            <dt>工序阶段</dt>
            <dd>{{ hoveredNode.process_stage }}</dd>
          </div>
          <div v-if="hoveredNode.sub_process">
            <dt>子工序</dt>
            <dd>{{ hoveredNode.sub_process }}</dd>
          </div>
          <div v-if="hoveredNode.children?.length">
            <dt>子节点</dt>
            <dd>{{ hoveredNode.children.length }} 个</dd>
          </div>
        </dl>
      </template>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.bom-tree-panel {
  padding: var(--space-md);
  background: rgba(255, 255, 255, 0.03);
  border-radius: var(--radius-md);
  border: 1px solid var(--glass-border);
}

.bom-tree-header {
  margin-bottom: var(--space-sm);
}

.bom-tree-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}

.bom-tree-title {
  font-weight: 600;
  font-size: var(--font-size-base);
}

.bom-tree-hint {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin: 0;
  line-height: 1.5;
}

.level-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
}

.bom-tree-content {
  max-height: 500px;
  overflow-y: auto;
  overflow-x: hidden;
}

.bom-tree {
  font-size: var(--font-size-base);
}

.bom-tree-footer {
  margin-top: var(--space-sm);
  padding-top: var(--space-sm);
  border-top: 1px solid var(--glass-border);
}

.expand-actions {
  display: flex;
  gap: var(--space-sm);
  justify-content: flex-end;
}

:deep(.n-tree-node-content) {
  min-height: 36px;
  align-items: center;
}

:deep(.n-tree-node-label) {
  flex: 1;
  min-width: 0;
}

:deep(.n-tree-node-icon) {
  flex-shrink: 0;
}

:deep(.n-tree-node-expand-icon) {
  padding: 2px;
}

@media (max-width: 767px) {
  .bom-tree-panel {
    padding: var(--space-sm);
  }
  
  .bom-tree-title-row {
    flex-direction: column;
    align-items: flex-start;
  }
  
  .bom-tree-hint {
    font-size: var(--font-size-xs);
  }
  
  .level-legend {
    flex-wrap: wrap;
    gap: 4px;
  }
  
  .bom-tree-content {
    max-height: 350px;
  }
}
</style>
