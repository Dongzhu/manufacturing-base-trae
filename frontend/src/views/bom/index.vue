<template>
  <div class="bom-management">
    <n-card title="BOM管理中心" :bordered="false">
      <template #header-extra>
        <n-space>
          <n-button type="primary" @click="handleCreateBOM">
            <template #icon>
              <n-icon><add /></n-icon>
            </template>
            新建BOM
          </n-button>
          <n-button @click="handleRefresh">
            <template #icon>
              <n-icon><refresh /></n-icon>
            </template>
            刷新
          </n-button>
        </n-space>
      </template>

      <n-tabs v-model:value="activeTab" type="line" animated>
        <n-tab-pane name="project" tab="项目级BOM">
          <project-bom ref="projectBomRef" />
        </n-tab-pane>
        <n-tab-pane name="batch" tab="批次级BOM">
          <batch-bom ref="batchBomRef" />
        </n-tab-pane>
        <n-tab-pane name="product" tab="产品级BOM">
          <product-bom ref="productBomRef" />
        </n-tab-pane>
      </n-tabs>
    </n-card>

    <!-- 新建BOM对话框 -->
    <n-modal v-model:show="showCreateDialog" preset="dialog" title="新建BOM" style="width: 600px">
      <n-form ref="formRef" :model="formData" :rules="formRules" label-placement="left" label-width="100">
        <n-form-item label="BOM类型" path="scope">
          <n-select v-model:value="formData.scope" :options="scopeOptions" placeholder="请选择BOM类型" />
        </n-form-item>
        <n-form-item label="BOM编号" path="bomNo">
          <n-input v-model:value="formData.bomNo" placeholder="请输入BOM编号" />
        </n-form-item>
        <n-form-item label="版本" path="version">
          <n-input v-model:value="formData.version" placeholder="请输入版本号" />
        </n-form-item>
        <n-form-item v-if="formData.scope === 'project'" label="项目" path="projectId">
          <n-select v-model:value="formData.projectId" :options="projectOptions" placeholder="请选择项目" />
        </n-form-item>
        <n-form-item v-if="formData.scope === 'batch'" label="批次" path="batchId">
          <n-select v-model:value="formData.batchId" :options="batchOptions" placeholder="请选择批次" />
        </n-form-item>
        <n-form-item v-if="formData.scope === 'product'" label="产品" path="productId">
          <n-select v-model:value="formData.productId" :options="productOptions" placeholder="请选择产品" />
        </n-form-item>
        <n-form-item label="备注" path="remark">
          <n-input v-model:value="formData.remark" type="textarea" placeholder="请输入备注信息" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showCreateDialog = false">取消</n-button>
        <n-button type="primary" @click="submitCreateForm">确定</n-button>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { NCard, NTabs, NTabPane, NButton, NIcon, NSpace, NModal, NForm, NFormItem, NInput, NSelect, useMessage } from 'naive-ui'
import { Add, Refresh } from '@vicons/ionicons5'
import ProjectBom from './project-bom.vue'
import BatchBom from './batch-bom.vue'
import ProductBom from './product-bom.vue'
import { bomScopeAPI } from '@/api/bom-scope'

const message = useMessage()
const activeTab = ref('project')
const showCreateDialog = ref(false)
const formRef = ref()

const projectBomRef = ref()
const batchBomRef = ref()
const productBomRef = ref()

const formData = reactive({
  scope: 'project',
  bomNo: '',
  version: '1.0',
  projectId: null as string | null,
  batchId: null as string | null,
  productId: null as string | null,
  remark: ''
})

const formRules = {
  scope: { required: true, message: '请选择BOM类型', trigger: 'change' },
  bomNo: { required: true, message: '请输入BOM编号', trigger: 'blur' },
  version: { required: true, message: '请输入版本号', trigger: 'blur' }
}

const scopeOptions = [
  { label: '项目级BOM', value: 'project' },
  { label: '批次级BOM', value: 'batch' },
  { label: '产品级BOM', value: 'product' }
]

const projectOptions = ref([])
const batchOptions = ref([])
const productOptions = ref([])

const handleCreateBOM = () => {
  showCreateDialog.value = true
}

const handleRefresh = () => {
  if (activeTab.value === 'project') {
    projectBomRef.value?.refresh()
  } else if (activeTab.value === 'batch') {
    batchBomRef.value?.refresh()
  } else if (activeTab.value === 'product') {
    productBomRef.value?.refresh()
  }
}

const submitCreateForm = async () => {
  try {
    await formRef.value?.validate()

    let response
    if (formData.scope === 'project') {
      response = await bomScopeAPI.createProjectBOM(formData.projectId!, {
        bom_no: formData.bomNo,
        version: formData.version,
        remark: formData.remark
      })
    } else if (formData.scope === 'batch') {
      response = await bomScopeAPI.createBatchBOM(formData.batchId!, {
        bom_no: formData.bomNo,
        version: formData.version,
        remark: formData.remark
      })
    } else if (formData.scope === 'product') {
      response = await bomScopeAPI.createProductBOM(formData.productId!, {
        bom_no: formData.bomNo,
        version: formData.version,
        remark: formData.remark
      })
    }

    if (response.code === 0) {
      message.success('BOM创建成功')
      showCreateDialog.value = false
      handleRefresh()
    } else {
      message.error(response.message || '创建失败')
    }
  } catch (error) {
    console.error('创建BOM失败:', error)
    message.error('创建BOM失败')
  }
}

onMounted(() => {
  // 加载项目、批次、产品选项
  loadOptions()
})

const loadOptions = async () => {
  try {
    // 加载项目列表
    const projectsRes = await bomScopeAPI.listProjects()
    if (projectsRes.code === 0) {
      projectOptions.value = projectsRes.data.map((p: any) => ({
        label: p.name,
        value: p.id
      }))
    }

    // 加载批次列表
    const batchesRes = await bomScopeAPI.listBatches()
    if (batchesRes.code === 0) {
      batchOptions.value = batchesRes.data.map((b: any) => ({
        label: b.batch_no,
        value: b.id
      }))
    }

    // 加载产品列表
    const productsRes = await bomScopeAPI.listProducts()
    if (productsRes.code === 0) {
      productOptions.value = productsRes.data.map((p: any) => ({
        label: p.name,
        value: p.id
      }))
    }
  } catch (error) {
    console.error('加载选项失败:', error)
  }
}
</script>

<style scoped>
.bom-management {
  padding: 20px;
}
</style>
