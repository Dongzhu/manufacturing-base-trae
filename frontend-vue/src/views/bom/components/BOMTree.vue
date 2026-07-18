<template>
  <div class="bom-tree">
    <n-card title="BOM结构树" :bordered="false">
      <template #header-extra>
        <n-space>
          <n-select
            v-model:value="selectedBomId"
            :options="bomOptions"
            :render-label="renderSelectLabel"
            placeholder="选择BOM"
            style="width: 200px"
            @update:value="handleBomChange"
          />
          <n-button @click="expandAll">
            <template #icon>
              <n-icon><add /></n-icon>
            </template>
            展开全部
          </n-button>
          <n-button @click="collapseAll">
            <template #icon>
              <n-icon><remove /></n-icon>
            </template>
            折叠全部
          </n-button>
        </n-space>
      </template>

      <n-spin :show="loading">
        <div v-if="!selectedBomId" class="empty-state">
          <n-empty description="请选择一个BOM查看结构树" />
        </div>
        <n-tree
          v-else
          :data="treeData"
          :expanded-keys="expandedKeys"
          :selected-keys="selectedKeys"
          block-line
          selectable
          expand-on-click
          :render-label="renderTreeLabel"
          @update:expanded-keys="handleExpand"
          @update:selected-keys="handleSelect"
        />
      </n-spin>
    </n-card>

    <HoverInfoCard
      :visible="hoverNodeVisible && !!hoveredNode"
      :style="hoverNodeStyle"
      class="bom-tree-node-hover-info"
      @mouseenter="handleNodeCardEnter"
      @mouseleave="handleNodeCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredNode" size="small" :bordered="false" type="info">
          L{{ hoveredNode.level || '-' }}
        </NTag>
        <span class="hover-info-card__code">{{ hoveredNode?.material?.code || hoveredNode?.key }}</span>
      </template>
      <template v-if="hoveredNode">
        <div class="hover-info-card__title" :title="hoveredNode.material?.name">
          {{ hoveredNode.material?.name || '未命名物料' }}
        </div>
        <dl class="hover-info-card__grid">
          <div v-if="hoveredNode.quantity != null">
            <dt>数量</dt>
            <dd>{{ hoveredNode.quantity }} {{ hoveredNode.unit || '件' }}</dd>
          </div>
          <div v-if="hoveredNode.material?.spec">
            <dt>规格</dt>
            <dd>{{ hoveredNode.material.spec }}</dd>
          </div>
        </dl>
      </template>
    </HoverInfoCard>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NCard, NSpace, NButton, NIcon, NSelect, NSpin, NEmpty, NTree, NTag, useMessage } from 'naive-ui'
import { Add, Remove } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'
import { useSelectLabel } from '@/composables/useSafeLabel'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

interface BomTreeNode {
  key: string
  label: string
  isLeaf: boolean
  material?: {
    code?: string
    name?: string
    spec?: string
  }
  quantity?: number
  unit?: string
  level?: number
  children?: BomTreeNode[]
}

const message = useMessage()
const loading = ref(false)
const selectedBomId = ref<string | null>(null)
const bomOptions = ref<any[]>([])
const treeData = ref<BomTreeNode[]>([])
const expandedKeys = ref<string[]>([])
const selectedKeys = ref<string[]>([])

const {
  hoveredItem: hoveredNode,
  cardStyle: hoverNodeStyle,
  isVisible: hoverNodeVisible,
  handleEnter: handleNodeEnter,
  handleLeave: handleNodeLeave,
  handleCardEnter: handleNodeCardEnter,
  handleCardLeave: handleNodeCardLeave,
} = useHoverInfo<BomTreeNode>({ cardClass: 'bom-tree-node-hover-info' })

// 树节点 label 渲染：单行 ellipsis + title 兜底（防长物料名被切）
// 直接用 .safe-label 全局类，无需独立 CSS
const renderTreeLabel = ({ option }: { option: any }) => {
  const node = option as BomTreeNode
  const text = String(node?.label ?? '')
  return h('span', {
    title: text,
    class: 'safe-label bom-tree-node-label-wrap',
    style: { display: 'inline-flex', alignItems: 'center', gap: '6px', width: '100%', minWidth: 0 },
    onMouseenter: (e: MouseEvent) => handleNodeEnter(node, e),
    onMouseleave: (e: MouseEvent) => handleNodeLeave(e),
  }, text || '—')
}
// BOM 选择下拉：单行 ellipsis + title 兜底
const renderSelectLabel = useSelectLabel()

// 加载BOM列表
const loadBomOptions = async () => {
  try {
    const [projectRes, batchRes, productRes] = await Promise.all([
      bomScopeAPI.listProjectBOMs('all'),
      bomScopeAPI.listBatchBOMs('all'),
      bomScopeAPI.listProductBOMs('all')
    ])

    const options: any[] = []

    if (Array.isArray(projectRes)) {
      projectRes.forEach((bom: any) => {
        options.push({
          label: `[项目] ${bom.bom_no} v${bom.version}`,
          value: bom.id
        })
      })
    }

    if (Array.isArray(batchRes)) {
      batchRes.forEach((bom: any) => {
        options.push({
          label: `[批次] ${bom.bom_no} v${bom.version}`,
          value: bom.id
        })
      })
    }

    if (Array.isArray(productRes)) {
      productRes.forEach((bom: any) => {
        options.push({
          label: `[产品] ${bom.bom_no} v${bom.version}`,
          value: bom.id
        })
      })
    }

    bomOptions.value = options
  } catch (error) {
    console.error('加载BOM列表失败:', error)
  }
}

// 加载BOM结构树
const loadTree = async () => {
  if (!selectedBomId.value) {
    treeData.value = []
    return
  }

  loading.value = true
  try {
    const response = await bomScopeAPI.expandBOM(selectedBomId.value)
    if (response) {
      treeData.value = buildTreeData(response)
      expandedKeys.value = treeData.value.map(node => node.key)
    } else {
      message.error('加载BOM结构失败')
    }
  } catch (error) {
    console.error('加载BOM结构失败:', error)
    message.error('加载BOM结构失败')
  } finally {
    loading.value = false
  }
}

// 构建树形数据
const buildTreeData = (data: any): BomTreeNode[] => {
  if (!data || !data.items) return []

  const itemMap = new Map<string, BomTreeNode>()
  const roots: BomTreeNode[] = []

  // 创建所有节点
  data.items.forEach((item: any) => {
    itemMap.set(item.id, {
      key: item.id,
      label: `${item.material?.name || '未命名物料'} (${item.quantity} ${item.unit || '件'})`,
      isLeaf: true,
      material: item.material,
      quantity: item.quantity,
      unit: item.unit,
      level: item.level
    })
  })

  // 建立父子关系
  data.items.forEach((item: any) => {
    const node = itemMap.get(item.id)
    if (item.parent_item_id && itemMap.has(item.parent_item_id)) {
      const parent = itemMap.get(item.parent_item_id)!
      if (!parent.children) {
        parent.children = []
      }
      parent.children.push(node!)
      parent.isLeaf = false
    } else {
      roots.push(node!)
    }
  })

  return roots
}

// BOM选择变化
const handleBomChange = () => {
  loadTree()
}

// 展开节点
const handleExpand = (keys: string[]) => {
  expandedKeys.value = keys
}

// 选择节点
const handleSelect = (keys: string[]) => {
  selectedKeys.value = keys
}

// 展开全部
const expandAll = () => {
  const allKeys: string[] = []
  const traverse = (nodes: any[]) => {
    nodes.forEach(node => {
      allKeys.push(node.key)
      if (node.children) {
        traverse(node.children)
      }
    })
  }
  traverse(treeData.value)
  expandedKeys.value = allKeys
}

// 折叠全部
const collapseAll = () => {
  expandedKeys.value = []
}

onMounted(() => {
  loadBomOptions()
})
</script>

<style scoped>
.bom-tree {
  padding: 10px 0;
  min-width: 0;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 300px;
}

.bom-tree-label {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: middle;
}
</style>
