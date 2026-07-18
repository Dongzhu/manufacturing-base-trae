<template>
  <div class="bom-tree">
    <n-card title="BOM结构树" :bordered="false">
      <template #header-extra>
        <n-space>
          <n-button size="small" @click="handleExpandAll">
            <template #icon>
              <n-icon><expand /></n-icon>
            </template>
            展开全部
          </n-button>
          <n-button size="small" @click="handleCollapseAll">
            <template #icon>
              <n-icon><contract /></n-icon>
            </template>
            折叠全部
          </n-button>
        </n-space>
      </template>

      <n-spin :show="loading">
        <n-tree
          :data="treeData"
          :expanded-keys="expandedKeys"
          :selected-keys="selectedKeys"
          :on-load="handleLoad"
          :render-prefix="renderPrefix"
          :render-suffix="renderSuffix"
          block-line
          selectable
          expand-on-click
          @update:expanded-keys="handleUpdateExpandedKeys"
          @update:selected-keys="handleUpdateSelectedKeys"
        />
      </n-spin>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, h, onMounted } from 'vue'
import { NCard, NButton, NIcon, NSpace, NTree, NSpin, useMessage } from 'naive-ui'
import { Expand, Contract, Cube, Layers, CubeOutline } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'

const message = useMessage()
const loading = ref(false)
const treeData = ref<any[]>([])
const expandedKeys = ref<string[]>([])
const selectedKeys = ref<string[]>([])

const props = defineProps<{
  bomId?: string
  scope?: 'project' | 'batch' | 'product'
}>()

const emit = defineEmits<{
  (e: 'select', bom: any): void
}>()

// 加载BOM树数据
const loadBOMTree = async () => {
  if (!props.bomId) {
    treeData.value = []
    return
  }

  loading.value = true
  try {
    const response = await bomScopeAPI.expandBOM(props.bomId)
    if (response.code === 0) {
      treeData.value = buildTreeData(response.data)
    } else {
      message.error(response.message || '加载BOM树失败')
    }
  } catch (error) {
    console.error('加载BOM树失败:', error)
    message.error('加载BOM树失败')
  } finally {
    loading.value = false
  }
}

// 构建树形数据结构
const buildTreeData = (bomData: any): any[] => {
  if (!bomData) return []

  const rootNode = {
    key: bomData.bom.id,
    label: `${bomData.bom.bom_no} - ${bomData.bom.version}`,
    isLeaf: false,
    children: buildItemsTree(bomData.items || []),
    bomData: bomData.bom
  }

  return [rootNode]
}

// 构建物料项树形结构
const buildItemsTree = (items: any[]): any[] => {
  const itemMap = new Map<string, any>()
  const rootItems: any[] = []

  // 创建物料项映射
  items.forEach(item => {
    itemMap.set(item.id, {
      key: item.id,
      label: `${item.material?.name || '未命名物料'} (${item.quantity} ${item.unit || '件'})`,
      isLeaf: !item.children || item.children.length === 0,
      children: [],
      itemData: item
    })
  })

  // 构建树形结构
  items.forEach(item => {
    const node = itemMap.get(item.id)
    if (item.parent_item_id && itemMap.has(item.parent_item_id)) {
      const parent = itemMap.get(item.parent_item_id)
      parent.children.push(node)
    } else {
      rootItems.push(node)
    }
  })

  return rootItems
}

// 渲染节点前缀图标
const renderPrefix = ({ option }: { option: any }) => {
  if (option.bomData) {
    // BOM节点
    const scopeIcon = {
      project: Layers,
      batch: CubeOutline,
      product: Cube
    }[option.bomData.bom_scope] || Cube
    return h(NIcon, { component: scopeIcon, color: '#18a058' })
  }
  // 物料项节点
  return h(NIcon, { component: CubeOutline, color: '#2080f0' })
}

// 渲染节点后缀（显示状态标签）
const renderSuffix = ({ option }: { option: any }) => {
  if (option.bomData) {
    const statusMap: Record<string, { label: string, color: string }> = {
      draft: { label: '草稿', color: '#909399' },
      active: { label: '启用', color: '#67c23a' },
      inactive: { label: '停用', color: '#e6a23c' }
    }
    const status = statusMap[option.bomData.status] || statusMap.draft
    return h('span', {
      style: {
        marginLeft: '8px',
        padding: '2px 6px',
        fontSize: '12px',
        borderRadius: '3px',
        backgroundColor: status.color,
        color: '#fff'
      }
    }, status.label)
  }
  return null
}

// 异步加载子节点
const handleLoad = (node: any): Promise<void> => {
  return new Promise((resolve) => {
    // 如果是物料项节点且有子节点，可以异步加载
    if (node.itemData && node.itemData.children && node.itemData.children.length > 0) {
      // 已经加载过了
      resolve()
      return
    }
    resolve()
  })
}

// 展开全部
const handleExpandAll = () => {
  const allKeys: string[] = []
  const collectKeys = (nodes: any[]) => {
    nodes.forEach(node => {
      allKeys.push(node.key)
      if (node.children && node.children.length > 0) {
        collectKeys(node.children)
      }
    })
  }
  collectKeys(treeData.value)
  expandedKeys.value = allKeys
}

// 折叠全部
const handleCollapseAll = () => {
  expandedKeys.value = []
}

// 更新展开的节点
const handleUpdateExpandedKeys = (keys: string[]) => {
  expandedKeys.value = keys
}

// 更新选中的节点
const handleUpdateSelectedKeys = (keys: string[]) => {
  selectedKeys.value = keys
  if (keys.length > 0) {
    const selectedNode = findNodeByKey(treeData.value, keys[0])
    if (selectedNode) {
      emit('select', selectedNode.bomData || selectedNode.itemData)
    }
  }
}

// 根据key查找节点
const findNodeByKey = (nodes: any[], key: string): any => {
  for (const node of nodes) {
    if (node.key === key) return node
    if (node.children) {
      const found = findNodeByKey(node.children, key)
      if (found) return found
    }
  }
  return null
}

// 暴露方法给父组件
const refresh = () => {
  loadBOMTree()
}

defineExpose({
  refresh
})

onMounted(() => {
  if (props.bomId) {
    loadBOMTree()
  }
})
</script>

<style scoped>
.bom-tree {
  height: 100%;
}
</style>
