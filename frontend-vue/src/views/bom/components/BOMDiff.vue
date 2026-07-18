<template>
  <div class="bom-diff">
    <n-card title="BOM对比工具" :bordered="false">
      <template #header-extra>
        <n-space>
          <n-select
            v-model:value="leftBomId"
            :options="bomOptions"
            placeholder="选择左侧BOM"
            style="width: 200px"
            @update:value="handleLeftChange"
          />
          <n-select
            v-model:value="rightBomId"
            :options="bomOptions"
            placeholder="选择右侧BOM"
            style="width: 200px"
            @update:value="handleRightChange"
          />
          <n-button @click="compare" :disabled="!leftBomId || !rightBomId">
            <template #icon>
              <n-icon><swap-horizontal /></n-icon>
            </template>
            对比
          </n-button>
        </n-space>
      </template>

      <n-spin :show="loading">
        <div v-if="!leftBomId || !rightBomId" class="empty-state">
          <n-empty description="请选择两个BOM进行对比" />
        </div>
        <div v-else-if="diffResult" class="diff-container">
          <!-- 统计信息 -->
          <n-alert type="info" class="diff-summary">
            <n-space>
              <n-tag type="success">新增: {{ diffResult.added.length }}</n-tag>
              <n-tag type="error">删除: {{ diffResult.removed.length }}</n-tag>
              <n-tag type="warning">修改: {{ diffResult.modified.length }}</n-tag>
              <n-tag type="info">未变更: {{ diffResult.unchanged.length }}</n-tag>
            </n-space>
          </n-alert>

          <!-- 对比表格 -->
          <div class="table-scroll table-scroll--auto">
            <n-data-table
              :columns="columns"
              :data="diffTableData"
              :bordered="false"
              :scroll-x="diffScrollX"
              :pagination="false"
              :row-class-name="getRowClassName"
            />
          </div>
        </div>
      </n-spin>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  NCard, NSpace, NButton, NIcon, NSelect, NSpin, NEmpty,
  NDataTable, NAlert, NTag, useMessage, type DataTableColumns
} from 'naive-ui'
import { SwapHorizontal } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'
import { useScrollX } from '@/composables/useScrollX'

const message = useMessage()
const loading = ref(false)
const leftBomId = ref<string | null>(null)
const rightBomId = ref<string | null>(null)
const bomOptions = ref<any[]>([])
const leftBomData = ref<any>(null)
const rightBomData = ref<any>(null)
const diffResult = ref<any>(null)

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

// 加载BOM数据
const loadBomData = async (bomId: string, side: 'left' | 'right') => {
  try {
    const response = await bomScopeAPI.expandBOM(bomId)
    if (response) {
      if (side === 'left') {
        leftBomData.value = response
      } else {
        rightBomData.value = response
      }
    }
  } catch (error) {
    console.error('加载BOM数据失败:', error)
  }
}

// 对比BOM
const compare = async () => {
  if (!leftBomId.value || !rightBomId.value) return

  loading.value = true
  try {
    await Promise.all([
      loadBomData(leftBomId.value, 'left'),
      loadBomData(rightBomId.value, 'right')
    ])

    // 执行对比
    diffResult.value = performDiff()
  } catch (error) {
    console.error('对比失败:', error)
    message.error('对比失败')
  } finally {
    loading.value = false
  }
}

// 执行对比逻辑
const performDiff = () => {
  const leftItems = leftBomData.value?.items || []
  const rightItems = rightBomData.value?.items || []

  const leftMap = new Map<string, any>()
  const rightMap = new Map<string, any>()
  leftItems.forEach((item: any) => leftMap.set(item.material_id, item))
  rightItems.forEach((item: any) => rightMap.set(item.material_id, item))

  const added: any[] = []
  const removed: any[] = []
  const modified: any[] = []
  const unchanged: any[] = []

  // 查找新增和修改的项
  rightMap.forEach((rightItem, materialId) => {
    const mid = materialId as string
    const leftItem = leftMap.get(mid)
    if (!leftItem) {
      added.push({ materialId: mid, right: rightItem })
    } else {
      // 检查是否有修改
      if (
        leftItem.quantity !== rightItem.quantity ||
        leftItem.unit !== rightItem.unit ||
        leftItem.level !== rightItem.level
      ) {
        modified.push({ materialId: mid, left: leftItem, right: rightItem })
      } else {
        unchanged.push({ materialId: mid, left: leftItem, right: rightItem })
      }
    }
  })

  // 查找删除的项
  leftMap.forEach((leftItem, materialId) => {
    const mid = materialId as string
    if (!rightMap.has(mid)) {
      removed.push({ materialId: mid, left: leftItem })
    }
  })

  return { added, removed, modified, unchanged }
}

// 表格数据
const diffTableData = computed(() => {
  if (!diffResult.value) return []

  const data: any[] = []

  // 新增项
  diffResult.value.added.forEach((item: any) => {
    data.push({
      type: 'added',
      material: item.right.material,
      leftQuantity: '-',
      rightQuantity: `${item.right.quantity} ${item.right.unit}`,
      leftLevel: '-',
      rightLevel: item.right.level,
      change: '新增'
    })
  })

  // 删除项
  diffResult.value.removed.forEach((item: any) => {
    data.push({
      type: 'removed',
      material: item.left.material,
      leftQuantity: `${item.left.quantity} ${item.left.unit}`,
      rightQuantity: '-',
      leftLevel: item.left.level,
      rightLevel: '-',
      change: '删除'
    })
  })

  // 修改项
  diffResult.value.modified.forEach((item: any) => {
    const changes: string[] = []
    if (item.left.quantity !== item.right.quantity) {
      changes.push(`数量: ${item.left.quantity} → ${item.right.quantity}`)
    }
    if (item.left.unit !== item.right.unit) {
      changes.push(`单位: ${item.left.unit} → ${item.right.unit}`)
    }
    if (item.left.level !== item.right.level) {
      changes.push(`层级: ${item.left.level} → ${item.right.level}`)
    }

    data.push({
      type: 'modified',
      material: item.right.material,
      leftQuantity: `${item.left.quantity} ${item.left.unit}`,
      rightQuantity: `${item.right.quantity} ${item.right.unit}`,
      leftLevel: item.left.level,
      rightLevel: item.right.level,
      change: changes.join(', ')
    })
  })

  // 未变更项
  diffResult.value.unchanged.forEach((item: any) => {
    data.push({
      type: 'unchanged',
      material: item.right.material,
      leftQuantity: `${item.left.quantity} ${item.left.unit}`,
      rightQuantity: `${item.right.quantity} ${item.right.unit}`,
      leftLevel: item.left.level,
      rightLevel: item.right.level,
      change: '无变化'
    })
  })

  return data
})

// 表格列定义
const columns: DataTableColumns<any> = [
  {
    title: '物料',
    key: 'material',
    minWidth: 200,
    render: (row: any) => row.material?.name || '-'
  },
  {
    title: '规格',
    key: 'spec',
    minWidth: 150,
    render: (row: any) => row.material?.spec || '-'
  },
  {
    title: '左侧数量',
    key: 'leftQuantity',
    width: 120
  },
  {
    title: '右侧数量',
    key: 'rightQuantity',
    width: 120
  },
  {
    title: '左侧层级',
    key: 'leftLevel',
    width: 100
  },
  {
    title: '右侧层级',
    key: 'rightLevel',
    width: 100
  },
  {
    title: '变更',
    key: 'change',
    minWidth: 200
  }
]

const diffScrollX = useScrollX(columns, { minWidth: 1100 })

// 行样式
const getRowClassName = (row: any) => {
  return `diff-row-${row.type}`
}

// BOM选择变化
const handleLeftChange = () => {
  if (leftBomId.value && rightBomId.value) {
    compare()
  }
}

const handleRightChange = () => {
  if (leftBomId.value && rightBomId.value) {
    compare()
  }
}

onMounted(() => {
  loadBomOptions()
})
</script>

<style scoped>
.bom-diff {
  padding: 10px 0;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 400px;
}

.diff-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.diff-summary {
  margin-bottom: 16px;
}

:deep(.diff-row-added) {
  background-color: rgba(24, 160, 88, 0.1);
}

:deep(.diff-row-removed) {
  background-color: rgba(208, 48, 80, 0.1);
}

:deep(.diff-row-modified) {
  background-color: rgba(240, 160, 32, 0.1);
}

:deep(.diff-row-unchanged) {
  background-color: transparent;
}
</style>
