<template>
  <div class="bom-editor">
    <n-card :title="`BOM编辑器 - ${bomData?.bom_no || ''}`" :bordered="false">
      <template #header-extra>
        <n-space>
          <n-button type="primary" size="small" @click="handleAddItem">
            <template #icon>
              <n-icon><add /></n-icon>
            </template>
            添加物料
          </n-button>
          <n-button size="small" @click="handleBatchAdd">
            <template #icon>
              <n-icon><list /></n-icon>
            </template>
            批量添加
          </n-button>
          <n-button size="small" @click="handleSave">
            <template #icon>
              <n-icon><save /></n-icon>
            </template>
            保存
          </n-button>
        </n-space>
      </template>

      <n-spin :show="loading">
        <n-data-table
          :columns="columns"
          :data="items"
          :bordered="false"
          :pagination="false"
          :row-key="(row: any) => row.id"
          :scroll-x="1200"
        />
      </n-spin>
    </n-card>

    <!-- 添加物料对话框 -->
    <n-modal v-model:show="showAddDialog" preset="dialog" title="添加物料" style="width: 600px">
      <n-form ref="formRef" :model="formData" :rules="formRules" label-placement="left" label-width="100">
        <n-form-item label="物料" path="materialId">
          <n-select
            v-model:value="formData.materialId"
            :options="materialOptions"
            placeholder="请选择物料"
            filterable
          />
        </n-form-item>
        <n-form-item label="数量" path="quantity">
          <n-input-number v-model:value="formData.quantity" :min="0.001" :precision="3" />
        </n-form-item>
        <n-form-item label="单位" path="unit">
          <n-input v-model:value="formData.unit" placeholder="请输入单位" />
        </n-form-item>
        <n-form-item label="层级" path="level">
          <n-input-number v-model:value="formData.level" :min="0" :max="10" />
        </n-form-item>
        <n-form-item label="父物料" path="parentItemId">
          <n-select
            v-model:value="formData.parentItemId"
            :options="parentItemOptions"
            placeholder="请选择父物料（可选）"
            clearable
          />
        </n-form-item>
        <n-form-item label="备注" path="remark">
          <n-input v-model:value="formData.remark" type="textarea" placeholder="请输入备注" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showAddDialog = false">取消</n-button>
        <n-button type="primary" @click="submitAddForm">确定</n-button>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, h, computed, onMounted, watch } from 'vue'
import {
  NCard, NButton, NIcon, NSpace, NDataTable, NSpin, NModal,
  NForm, NFormItem, NInput, NInputNumber, NSelect, NPopconfirm,
  useMessage
} from 'naive-ui'
import { Add, List, Save, Trash } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'

const message = useMessage()
const loading = ref(false)
const items = ref<any[]>([])
const showAddDialog = ref(false)
const formRef = ref()

const props = defineProps<{
  bomId?: string
  bomData?: any
}>()

const emit = defineEmits<{
  (e: 'update'): void
}>()

const formData = ref({
  materialId: null as string | null,
  quantity: 1,
  unit: '件',
  level: 0,
  parentItemId: null as string | null,
  remark: ''
})

const formRules = {
  materialId: { required: true, message: '请选择物料', trigger: 'change' },
  quantity: { required: true, type: 'number', message: '请输入数量', trigger: 'blur' },
  unit: { required: true, message: '请输入单位', trigger: 'blur' }
}

const materialOptions = ref<any[]>([])
const parentItemOptions = computed(() => {
  return items.value.map(item => ({
    label: `${item.material?.name || '未命名'} (${item.quantity} ${item.unit || '件'})`,
    value: item.id
  }))
})

const columns = [
  {
    title: '物料编码',
    key: 'materialCode',
    width: 120,
    render: (row: any) => row.material?.code || '-'
  },
  {
    title: '物料名称',
    key: 'materialName',
    width: 200,
    render: (row: any) => row.material?.name || '-'
  },
  {
    title: '规格',
    key: 'spec',
    width: 150,
    render: (row: any) => row.material?.spec || '-'
  },
  {
    title: '数量',
    key: 'quantity',
    width: 100,
    render: (row: any) => `${row.quantity} ${row.unit || '件'}`
  },
  {
    title: '层级',
    key: 'level',
    width: 80
  },
  {
    title: '备注',
    key: 'remark',
    width: 200
  },
  {
    title: '操作',
    key: 'actions',
    width: 120,
    fixed: 'right',
    render: (row: any) => {
      return h(NSpace, null, {
        default: () => [
          h(NButton, {
            size: 'small',
            quaternary: true,
            onClick: () => handleEditItem(row)
          }, { default: () => '编辑' }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDeleteItem(row)
          }, {
            trigger: () => h(NButton, {
              size: 'small',
              quaternary: true,
              type: 'error'
            }, {
              default: () => '删除',
              icon: () => h(NIcon, { component: Trash })
            }),
            default: () => '确定要删除该物料吗？'
          })
        ]
      })
    }
  }
]

// 加载BOM物料列表
const loadItems = async () => {
  if (!props.bomId) {
    items.value = []
    return
  }

  loading.value = true
  try {
    const response = await bomScopeAPI.expandBOM(props.bomId)
    if (response.code === 0) {
      items.value = response.data.items || []
    } else {
      message.error(response.message || '加载物料列表失败')
    }
  } catch (error) {
    console.error('加载物料列表失败:', error)
    message.error('加载物料列表失败')
  } finally {
    loading.value = false
  }
}

// 加载物料选项
const loadMaterialOptions = async () => {
  try {
    const response = await bomScopeAPI.listMaterials()
    if (response.code === 0) {
      materialOptions.value = response.data.map((m: any) => ({
        label: `${m.code} - ${m.name}`,
        value: m.id
      }))
    }
  } catch (error) {
    console.error('加载物料选项失败:', error)
  }
}

// 添加物料
const handleAddItem = () => {
  formData.value = {
    materialId: null,
    quantity: 1,
    unit: '件',
    level: 0,
    parentItemId: null,
    remark: ''
  }
  showAddDialog.value = true
}

// 批量添加
const handleBatchAdd = () => {
  message.info('批量添加功能开发中')
}

// 编辑物料
const handleEditItem = (row: any) => {
  message.info(`编辑物料: ${row.material?.name}`)
}

// 删除物料
const handleDeleteItem = async (row: any) => {
  try {
    const response = await bomScopeAPI.batchDeleteItems({
      itemIds: [row.id]
    })
    if (response.code === 0) {
      message.success('删除成功')
      loadItems()
      emit('update')
    } else {
      message.error(response.message || '删除失败')
    }
  } catch (error) {
    console.error('删除物料失败:', error)
    message.error('删除物料失败')
  }
}

// 提交添加表单
const submitAddForm = async () => {
  try {
    await formRef.value?.validate()

    const response = await bomScopeAPI.batchCreateItems({
      bomId: props.bomId,
      items: [{
        materialId: formData.value.materialId,
        quantity: formData.value.quantity,
        unit: formData.value.unit,
        level: formData.value.level,
        parentItemId: formData.value.parentItemId,
        remark: formData.value.remark
      }]
    })

    if (response.code === 0) {
      message.success('添加成功')
      showAddDialog.value = false
      loadItems()
      emit('update')
    } else {
      message.error(response.message || '添加失败')
    }
  } catch (error) {
    console.error('添加物料失败:', error)
    message.error('添加物料失败')
  }
}

// 保存
const handleSave = () => {
  message.success('保存成功')
  emit('update')
}

// 监听bomId变化
watch(() => props.bomId, () => {
  if (props.bomId) {
    loadItems()
  }
})

onMounted(() => {
  loadMaterialOptions()
  if (props.bomId) {
    loadItems()
  }
})
</script>

<style scoped>
.bom-editor {
  height: 100%;
}
</style>
