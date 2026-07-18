<template>
  <div class="bom-management">
    <!-- 面包屑导航 -->
    <BomBreadcrumb :bom-id="selectedBomId" @navigate="handleBreadcrumbNavigate" />

    <!-- 主布局 -->
    <div class="bom-layout">
      <!-- 侧边栏：层级树 -->
      <div class="bom-layout-sider" :style="{ display: siderCollapsed ? 'none' : 'block' }">
        <div style="padding: 8px 0; font-weight: 600; font-size: 14px; color: var(--bom-text-primary);">BOM层级导航</div>
        <BomHierarchyTree @select="handleTreeSelect" />
      </div>

      <!-- 主内容区 -->
      <div class="bom-layout-content">
        <n-card :bordered="false" style="border-radius: var(--bom-radius);">
          <template #header-extra>
            <n-space>
              <n-button size="small" @click="siderCollapsed = !siderCollapsed">
                <template #icon>
                  <n-icon><menu-outline /></n-icon>
                </template>
              </n-button>
              <n-button type="primary" size="small" :disabled="!canWrite" @click="handleCreateBOM">
                <template #icon>
                  <n-icon><add /></n-icon>
                </template>
                新建BOM
              </n-button>
              <n-button size="small" @click="handleRefresh">
                <template #icon>
                  <n-icon><refresh /></n-icon>
                </template>
                刷新
              </n-button>
              <n-button size="small" @click="globalSearchRef?.open()" title="Ctrl+K">
                <template #icon>
                  <n-icon><search-outline /></n-icon>
                </template>
                搜索
              </n-button>
            </n-space>
          </template>

          <n-tabs v-model:value="activeTab" type="line" animated>
            <n-tab-pane name="project" tab="项目级BOM">
              <project-bom ref="projectBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
            </n-tab-pane>
            <n-tab-pane name="batch" tab="批次级BOM">
              <batch-bom ref="batchBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
            </n-tab-pane>
            <n-tab-pane name="product" tab="产品级BOM">
              <product-bom ref="productBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
            </n-tab-pane>
            <n-tab-pane name="relations" tab="关系可视化">
              <BOMRelations />
            </n-tab-pane>
            <n-tab-pane name="tree" tab="BOM结构树">
              <BOMTree />
            </n-tab-pane>
            <n-tab-pane name="lineage" tab="数据溯源">
              <BomLineageView :bom-id="selectedBomId" @navigate="handleLineageNavigate" />
            </n-tab-pane>
            <n-tab-pane name="diff" tab="BOM对比">
              <BOMDiff />
            </n-tab-pane>
            <n-tab-pane name="audit" tab="审计追踪">
              <BomAuditTrail :bom-id="selectedBomId" />
            </n-tab-pane>
            <n-tab-pane name="templates" tab="配置模板">
              <BOMConfigTemplates :show="true" />
            </n-tab-pane>
            <n-tab-pane name="studio" tab="BOM Studio">
              <BomStudioEmbed
                v-if="selectedBomId"
                :bom-id="selectedBomId"
                :scope="currentBomScope"
                :mode="canWrite ? studioMode : 'view'"
                :editable="canWrite"
                @dirty="onStudioDirty"
                @saved="onStudioSaved"
              />
              <n-empty v-else description="请从左侧层级树或数据表中选择一个BOM进行编辑" />
            </n-tab-pane>
            <n-tab-pane name="consistency" tab="一致性校验">
              <ConsistencyPanel v-if="selectedBomId" :bom-id="selectedBomId" />
              <n-empty v-else description="请选择一个BOM进行一致性校验" />
            </n-tab-pane>
          </n-tabs>
        </n-card>
      </div>
    </div>

    <!-- 全局搜索 -->
    <GlobalSearch ref="globalSearchRef" />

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
        <n-button type="primary" :disabled="!canWrite" @click="submitCreateForm">确定</n-button>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { NCard, NTabs, NTabPane, NButton, NIcon, NSpace, NModal, NForm, NFormItem, NInput, NSelect, NEmpty, useMessage } from 'naive-ui'
import { Add, Refresh, MenuOutline } from '@vicons/ionicons5'
import ProjectBom from './project-bom.vue'
import BatchBom from './batch-bom.vue'
import ProductBom from './product-bom.vue'
import BOMRelations from './components/BOMRelations.vue'
import BOMTree from './components/BOMTree.vue'
import BOMDiff from './components/BOMDiff.vue'
import BOMConfigTemplates from './components/BOMConfigTemplates.vue'
import BomBreadcrumb from './components/BomBreadcrumb.vue'
import BomHierarchyTree from './components/BomHierarchyTree.vue'
import BomAuditTrail from './components/BomAuditTrail.vue'
import BomLineageView from './components/BomLineageView.vue'
import BomStudioEmbed from './components/BomStudioEmbed.vue'
import ConsistencyPanel from './components/ConsistencyPanel.vue'
import GlobalSearch from './components/GlobalSearch.vue'
import { bomScopeAPI } from '@/api/bom-scope'
import { useEntityPermission } from '@/composables/useEntityPermission'

const message = useMessage()
const { canEditCapability } = useEntityPermission()
const canWrite = computed(() => canEditCapability('production_orders'))
const activeTab = ref('project')
const showCreateDialog = ref(false)
const formRef = ref()
const siderCollapsed = ref(false)
const selectedBomId = ref<string | undefined>(undefined)
const currentBomScope = ref<'project' | 'batch' | 'product'>('project')
const studioMode = ref<'edit' | 'view'>('edit')

const projectBomRef = ref()
const batchBomRef = ref()
const productBomRef = ref()
const globalSearchRef = ref()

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

const handleBreadcrumbNavigate = (bomId: string, level: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = (level as any) || 'project'
  const tabMap: Record<string, string> = { project: 'project', batch: 'batch', product: 'product' }
  activeTab.value = tabMap[level] || 'lineage'
}

const handleTreeSelect = (bomId: string, level: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = (level as any) || 'project'
  const tabMap: Record<string, string> = { project: 'project', batch: 'batch', product: 'product' }
  activeTab.value = tabMap[level] || 'lineage'
}

const handleLineageNavigate = (bomId: string, _level: string) => {
  selectedBomId.value = bomId
}

const handleEditBOM = (bomId: string, scope: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = scope as any
  studioMode.value = 'edit'
  activeTab.value = 'studio'
}

const handleViewBOM = (bomId: string, scope: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = scope as any
  studioMode.value = 'view'
  activeTab.value = 'studio'
}

const onStudioDirty = (_val: boolean) => {
  // 标签页标题可显示未保存标记
}

const onStudioSaved = (_bomId?: string) => {
  message.success('BOM已保存')
  handleRefresh()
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
        parent_bom_id: formData.projectId!,
        bom_no: formData.bomNo,
        version: formData.version,
        remark: formData.remark
      })
    } else if (formData.scope === 'product') {
      response = await bomScopeAPI.createProductBOM(formData.productId!, {
        parent_bom_id: formData.batchId,
        bom_no: formData.bomNo,
        version: formData.version,
        remark: formData.remark
      })
    }

    if (response) {
      message.success('BOM创建成功')
      showCreateDialog.value = false
      handleRefresh()
    } else {
      message.error('创建失败')
    }
  } catch (error: any) {
    console.error('创建BOM失败:', error)
    message.error(error?.message || '创建BOM失败')
  }
}

onMounted(() => {
  loadOptions()
})

const loadOptions = async () => {
  try {
    const projectsRes: any = await bomScopeAPI.listProjects()
    const projectList = Array.isArray(projectsRes) ? projectsRes : (projectsRes?.items || projectsRes || [])
    projectOptions.value = projectList.map((p: any) => ({
      label: p.name,
      value: p.id
    }))

    const batchesRes: any = await bomScopeAPI.listBatches()
    const batchList = Array.isArray(batchesRes) ? batchesRes : (batchesRes?.items || batchesRes || [])
    batchOptions.value = batchList.map((b: any) => ({
      label: b.lot_no || b.batch_no,
      value: b.id
    }))

    const productsRes: any = await bomScopeAPI.listProducts()
    const productList = Array.isArray(productsRes) ? productsRes : (productsRes?.items || productsRes || [])
    productOptions.value = productList.map((p: any) => ({
      label: p.name,
      value: p.id
    }))
  } catch (error: any) {
    console.error('加载选项失败:', error)
  }
}
</script>

<style scoped>
@import '@/styles/bom-theme.css';

.bom-management {
  padding: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
}
</style>