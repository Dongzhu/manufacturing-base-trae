<template>
  <div class="project-bom">
    <n-data-table
      :columns="columns"
      :data="bomList"
      :loading="loading"
      :pagination="pagination"
      :bordered="false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, h, onMounted } from 'vue'
import { NDataTable, NButton, NSpace, NTag, NPopconfirm, useMessage } from 'naive-ui'
import { bomScopeAPI } from '@/api/bom-scope'

const message = useMessage()
const loading = ref(false)
const bomList = ref([])

const pagination = {
  pageSize: 10
}

const columns = [
  {
    title: 'BOM编号',
    key: 'bom_no',
    width: 150
  },
  {
    title: '版本',
    key: 'version',
    width: 100
  },
  {
    title: '项目',
    key: 'project_name',
    width: 200
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render(row) {
      const statusMap = {
        draft: { label: '草稿', type: 'default' },
        active: { label: '启用', type: 'success' },
        inactive: { label: '停用', type: 'warning' }
      }
      const status = statusMap[row.status] || statusMap.draft
      return h(NTag, { type: status.type, size: 'small' }, { default: () => status.label })
    }
  },
  {
    title: '物料数量',
    key: 'item_count',
    width: 100
  },
  {
    title: '创建时间',
    key: 'created_at',
    width: 180
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render(row) {
      return h(NSpace, null, {
        default: () => [
          h(NButton, {
            size: 'small',
            onClick: () => handleEdit(row)
          }, { default: () => '编辑' }),
          h(NButton, {
            size: 'small',
            type: 'info',
            onClick: () => handleView(row)
          }, { default: () => '查看' }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row)
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => '删除' }),
            default: () => '确定要删除吗？'
          })
        ]
      })
    }
  }
]

const loadData = async () => {
  loading.value = true
  try {
    // TODO: 获取项目列表，然后加载每个项目的BOM
    const response = await bomScopeAPI.listProjectBOMs('all')
    if (response.code === 0) {
      bomList.value = response.data || []
    }
  } catch (error) {
    console.error('加载项目级BOM失败:', error)
    message.error('加载数据失败')
  } finally {
    loading.value = false
  }
}

const handleEdit = (row) => {
  message.info(`编辑BOM: ${row.bom_no}`)
  // TODO: 打开编辑对话框
}

const handleView = (row) => {
  message.info(`查看BOM: ${row.bom_no}`)
  // TODO: 打开详情页面
}

const handleDelete = async (row) => {
  try {
    const response = await bomScopeAPI.deleteProjectBOM(row.project_id, row.id)
    if (response.code === 0) {
      message.success('删除成功')
      loadData()
    } else {
      message.error(response.message || '删除失败')
    }
  } catch (error) {
    console.error('删除BOM失败:', error)
    message.error('删除失败')
  }
}

const refresh = () => {
  loadData()
}

defineExpose({
  refresh
})

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.project-bom {
  padding: 10px 0;
}
</style>
