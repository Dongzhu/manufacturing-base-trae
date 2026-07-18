<template>
  <div class="bom-relations">
    <n-card title="BOM关系可视化" :bordered="false">
      <template #header-extra>
        <n-space>
          <n-select
            v-model:value="selectedBomId"
            :options="bomOptions"
            placeholder="选择BOM"
            style="width: 200px"
            @update:value="handleBomChange"
          />
          <n-button @click="loadRelations" :disabled="!selectedBomId">
            <template #icon>
              <n-icon><refresh /></n-icon>
            </template>
            刷新
          </n-button>
        </n-space>
      </template>

      <n-spin :show="loading">
        <div v-if="!selectedBomId" class="empty-state">
          <n-empty description="请选择一个BOM查看关系图" />
        </div>
        <div v-else ref="chartRef" class="chart-container"></div>
      </n-spin>
    </n-card>

    <!-- 关系详情面板 -->
    <n-drawer v-model:show="showDetail" :width="400" placement="right">
      <n-drawer-content :title="selectedNode?.name || '详情'" closable>
        <div v-if="selectedNode">
          <n-descriptions label-placement="left" bordered :column="1">
            <n-descriptions-item label="BOM编号">{{ selectedNode.bomNo }}</n-descriptions-item>
            <n-descriptions-item label="版本">{{ selectedNode.version }}</n-descriptions-item>
            <n-descriptions-item label="类型">
              <n-tag :type="getScopeType(selectedNode.scope)">{{ getScopeLabel(selectedNode.scope) }}</n-tag>
            </n-descriptions-item>
            <n-descriptions-item label="状态">
              <n-tag :type="getStatusType(selectedNode.status)">{{ getStatusLabel(selectedNode.status) }}</n-tag>
            </n-descriptions-item>
          </n-descriptions>

          <n-divider>关联关系</n-divider>

          <n-space vertical>
            <div v-if="selectedNode.parentBom">
              <n-text depth="3">父BOM:</n-text>
              <n-tag type="info" size="small">{{ selectedNode.parentBom.bomNo }}</n-tag>
            </div>
            <div v-if="selectedNode.childBoms && selectedNode.childBoms.length > 0">
              <n-text depth="3">子BOM:</n-text>
              <n-space>
                <n-tag v-for="child in selectedNode.childBoms" :key="child.id" type="success" size="small">
                  {{ child.bomNo }}
                </n-tag>
              </n-space>
            </div>
            <div v-if="selectedNode.componentBoms && selectedNode.componentBoms.length > 0">
              <n-text depth="3">组件BOM:</n-text>
              <n-space>
                <n-tag v-for="comp in selectedNode.componentBoms" :key="comp.id" type="warning" size="small">
                  {{ comp.bomNo }}
                </n-tag>
              </n-space>
            </div>
          </n-space>
        </div>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import {
  NCard, NSpace, NButton, NIcon, NSelect, NSpin, NEmpty,
  NDrawer, NDrawerContent, NDescriptions, NDescriptionsItem,
  NDivider, NTag, NText, useMessage
} from 'naive-ui'
import { Refresh } from '@vicons/ionicons5'
import * as echarts from 'echarts'
import { bomScopeAPI } from '@/api/bom-scope'

const message = useMessage()
const chartRef = ref<HTMLElement>()
const loading = ref(false)
const selectedBomId = ref<string | null>(null)
const bomOptions = ref<any[]>([])
const showDetail = ref(false)
const selectedNode = ref<any>(null)

let chartInstance: echarts.ECharts | null = null

// 加载BOM列表
const loadBomOptions = async () => {
  try {
    const [projectRes, batchRes, productRes] = await Promise.all([
      bomScopeAPI.listProjectBOMs('all'),
      bomScopeAPI.listBatchBOMs('all'),
      bomScopeAPI.listProductBOMs('all')
    ])

    const options: any[] = []

    const projectList = Array.isArray(projectRes) ? projectRes : ((projectRes as any)?.items || [])
    projectList.forEach((bom: any) => {
      options.push({
        label: `[项目] ${bom.bom_no} v${bom.version}`,
        value: bom.id,
        scope: 'project',
        bomNo: bom.bom_no,
        version: bom.version,
        status: bom.status
      })
    })

    const batchList = Array.isArray(batchRes) ? batchRes : ((batchRes as any)?.items || [])
    batchList.forEach((bom: any) => {
      options.push({
        label: `[批次] ${bom.bom_no} v${bom.version}`,
        value: bom.id,
        scope: 'batch',
        bomNo: bom.bom_no,
        version: bom.version,
        status: bom.status
      })
    })

    const productList = Array.isArray(productRes) ? productRes : ((productRes as any)?.items || [])
    productList.forEach((bom: any) => {
      options.push({
        label: `[产品] ${bom.bom_no} v${bom.version}`,
        value: bom.id,
        scope: 'product',
        bomNo: bom.bom_no,
        version: bom.version,
        status: bom.status
      })
    })

    bomOptions.value = options
  } catch (error) {
    console.error('加载BOM列表失败:', error)
  }
}

// 加载关系数据
const loadRelations = async () => {
  if (!selectedBomId.value) return

  loading.value = true
  try {
    // 获取当前BOM信息
    const currentBom = bomOptions.value.find(b => b.value === selectedBomId.value)
    if (!currentBom) return

    // 并行获取关系数据
    const [parentResRaw, childrenResRaw, componentsResRaw] = await Promise.all([
      bomScopeAPI.getParentBOM(selectedBomId.value).catch(() => null),
      bomScopeAPI.listChildBOMs(selectedBomId.value).catch(() => null),
      bomScopeAPI.listComponentBOMs(selectedBomId.value).catch(() => null)
    ])
    const parentRes = parentResRaw as any
    const childrenRes = childrenResRaw as any
    const componentsRes = componentsResRaw as any

    // 构建节点和边
    const nodes: any[] = []
    const edges: any[] = []

    // 添加当前节点
    nodes.push({
      id: selectedBomId.value,
      name: currentBom.bomNo,
      symbolSize: 60,
      category: getScopeCategory(currentBom.scope),
      itemStyle: {
        color: getScopeColor(currentBom.scope)
      },
      label: {
        show: true,
        formatter: `{b}\n{c|${currentBom.version}}`,
        rich: {
          c: {
            fontSize: 10,
            color: '#999'
          }
        }
      },
      bomNo: currentBom.bomNo,
      version: currentBom.version,
      scope: currentBom.scope,
      status: currentBom.status,
      parentBom: null,
      childBoms: [],
      componentBoms: []
    })

    // 添加父BOM
    if (parentRes) {
      const parent = parentRes
      nodes.push({
        id: parent.id,
        name: parent.bom_no,
        symbolSize: 50,
        category: getScopeCategory(parent.bom_scope),
        itemStyle: {
          color: getScopeColor(parent.bom_scope)
        },
        bomNo: parent.bom_no,
        version: parent.version,
        scope: parent.bom_scope,
        status: parent.status
      })
      edges.push({
        source: parent.id,
        target: selectedBomId.value,
        lineStyle: {
          type: 'solid',
          color: '#18a058',
          width: 2
        },
        label: {
          show: true,
          formatter: '继承',
          color: '#18a058'
        }
      })
      nodes[0].parentBom = parent
    }

    // 添加子BOM
    const childList = childrenRes ? (Array.isArray(childrenRes) ? childrenRes : ((childrenRes as any)?.items || [])) : []
    childList.forEach((child: any) => {
      nodes.push({
        id: child.id,
        name: child.bom_no,
        symbolSize: 45,
        category: getScopeCategory(child.bom_scope),
        itemStyle: {
          color: getScopeColor(child.bom_scope)
        },
        bomNo: child.bom_no,
        version: child.version,
        scope: child.bom_scope,
        status: child.status
      })
      edges.push({
        source: selectedBomId.value,
        target: child.id,
        lineStyle: {
          type: 'solid',
          color: '#2080f0',
          width: 2
        },
        label: {
          show: true,
          formatter: '继承',
          color: '#2080f0'
        }
      })
      nodes[0].childBoms.push(child)
    })

    // 添加组件BOM
    const compList = componentsRes ? (Array.isArray(componentsRes) ? componentsRes : ((componentsRes as any)?.items || [])) : []
    compList.forEach((comp: any) => {
      nodes.push({
        id: comp.id,
        name: comp.bom_no,
        symbolSize: 45,
        category: getScopeCategory(comp.bom_scope),
        itemStyle: {
          color: getScopeColor(comp.bom_scope)
        },
        bomNo: comp.bom_no,
        version: comp.version,
        scope: comp.bom_scope,
        status: comp.status
      })
      edges.push({
        source: selectedBomId.value,
        target: comp.id,
        lineStyle: {
          type: 'dashed',
          color: '#f0a020',
          width: 2
        },
        label: {
          show: true,
          formatter: '组装',
          color: '#f0a020'
        }
      })
      nodes[0].componentBoms.push(comp)
    })

    renderChart(nodes, edges)
  } catch (error) {
    console.error('加载关系数据失败:', error)
    message.error('加载关系数据失败')
  } finally {
    loading.value = false
  }
}

// 渲染图表
const renderChart = (nodes: any[], edges: any[]) => {
  if (!chartRef.value) return

  if (!chartInstance) {
    chartInstance = echarts.init(chartRef.value)
    chartInstance.on('click', handleNodeClick)
  }

  const option = {
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        if (params.dataType === 'node') {
          return `${params.name}<br/>版本: ${params.version}<br/>类型: ${getScopeLabel(params.scope)}`
        } else if (params.dataType === 'edge') {
          return params.label?.formatter || ''
        }
        return ''
      }
    },
    legend: {
      data: ['项目级', '批次级', '产品级'],
      orient: 'vertical',
      left: 10,
      top: 10
    },
    series: [{
      type: 'graph',
      layout: 'force',
      animation: true,
      animationDuration: 1500,
      roam: true,
      draggable: true,
      categories: [
        { name: '项目级', itemStyle: { color: '#18a058' } },
        { name: '批次级', itemStyle: { color: '#2080f0' } },
        { name: '产品级', itemStyle: { color: '#f0a020' } }
      ],
      data: nodes,
      links: edges,
      force: {
        repulsion: 300,
        edgeLength: 150,
        gravity: 0.1
      },
      emphasis: {
        focus: 'adjacency',
        lineStyle: {
          width: 4
        }
      },
      lineStyle: {
        opacity: 0.9,
        curveness: 0.3
      },
      label: {
        position: 'inside',
        fontSize: 12
      }
    }]
  }

  chartInstance.setOption(option)
}

// 节点点击事件
const handleNodeClick = (params: any) => {
  if (params.dataType === 'node') {
    selectedNode.value = params.data
    showDetail.value = true
  }
}

// BOM选择变化
const handleBomChange = () => {
  loadRelations()
}

// 辅助函数
const getScopeCategory = (scope: string) => {
  const map: Record<string, number> = {
    project: 0,
    batch: 1,
    product: 2
  }
  return map[scope] ?? 0
}

const getScopeColor = (scope: string) => {
  const map: Record<string, string> = {
    project: '#18a058',
    batch: '#2080f0',
    product: '#f0a020'
  }
  return map[scope] || '#999'
}

const getScopeLabel = (scope: string) => {
  const map: Record<string, string> = {
    project: '项目级',
    batch: '批次级',
    product: '产品级'
  }
  return map[scope] || scope
}

const getScopeType = (scope: string): any => {
  const map: Record<string, any> = {
    project: 'success',
    batch: 'info',
    product: 'warning'
  }
  return map[scope] || 'default'
}

const getStatusLabel = (status: string) => {
  const map: Record<string, string> = {
    draft: '草稿',
    active: '启用',
    inactive: '停用'
  }
  return map[status] || status
}

const getStatusType = (status: string): any => {
  const map: Record<string, any> = {
    draft: 'default',
    active: 'success',
    inactive: 'warning'
  }
  return map[status] || 'default'
}

// 窗口大小变化时重新调整图表
const handleResize = () => {
  chartInstance?.resize()
}

onMounted(() => {
  loadBomOptions()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  chartInstance?.dispose()
  chartInstance = null
})
</script>

<style scoped>
.bom-relations {
  padding: 10px 0;
}

.chart-container {
  width: 100%;
  height: 500px;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 400px;
}
</style>
