<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import {
  NLayout, NLayoutSider, NLayoutContent,
  NInput, NSelect, NButton, NSpace, NCard, NTag, NEmpty, NSpin,
  NModal, NForm, NFormItem, NSwitch, NDrawer, NDrawerContent,
  NDescriptions, NDescriptionsItem, NTimeline, NTimelineItem, NUpload, NPopconfirm,
  NGrid, NGi, NPagination, NDivider, NText, NEllipsis, NScrollbar, NFlex,
  useMessage,
} from 'naive-ui'
import { useModelAssetsStore } from '@/stores/modelAssets'
import type { ModelAsset } from '@/api/model-assets'
import { useBomItemModelStore } from '@/stores/bomItemModel'
import { useBomStudioStore } from '@/stores/bomStudio'

const store = useModelAssetsStore()
const bimStore = useBomItemModelStore()
const bomStore = useBomStudioStore()
const message = useMessage()

// ───────── 筛选 ─────────
const categoryOptions = [
  { label: '变压器', value: 'transformer' },
  { label: '开关柜', value: 'switchgear' },
  { label: 'GIS 组合电器', value: 'gis' },
  { label: '汇控柜', value: 'control_cabinet' },
  { label: '断路器', value: 'circuit_breaker' },
  { label: '互感器', value: 'transformer_ct' },
  { label: '避雷器', value: 'arrester' },
  { label: '母线', value: 'busbar' },
  { label: '其他', value: 'other' },
]
const industryOptions = [
  { label: '电力', value: 'power' },
  { label: '轨道交通', value: 'rail' },
  { label: '机场', value: 'airport' },
  { label: '通用', value: 'general' },
]
const statusOptions = [
  { label: '启用', value: 'active' },
  { label: '草稿', value: 'draft' },
  { label: '已弃用', value: 'deprecated' },
  { label: '已归档', value: 'archived' },
]

// ───────── 上传弹窗 ─────────
const uploadVisible = ref(false)
const uploadForm = ref({
  name: '',
  category: '',
  industry: 'power',
  manufacturer: '',
  model_no: '',
  spec_params: '',
  tags: '',
  is_public: false,
  file: null as File | null,
})
const uploadSubmitting = ref(false)

function resetUploadForm() {
  uploadForm.value = {
    name: '', category: '', industry: 'power', manufacturer: '',
    model_no: '', spec_params: '', tags: '', is_public: false, file: null,
  }
}

function handleUploadFile(data: { file: { file?: File | null } }) {
  uploadForm.value.file = data.file?.file || null
}

async function handleUploadConfirm() {
  if (!uploadForm.value.file) {
    message.error('请选择模型文件')
    return
  }
  if (!uploadForm.value.name || !uploadForm.value.category) {
    message.error('名称和类别必填')
    return
  }
  uploadSubmitting.value = true
  try {
    // 二次密码提示
    const pwd = await promptOperationPassword('上传模型资产')
    if (pwd === null) {
      uploadSubmitting.value = false
      return
    }
    const fd = new FormData()
    fd.append('file', uploadForm.value.file)
    fd.append('name', uploadForm.value.name)
    fd.append('category', uploadForm.value.category)
    fd.append('industry', uploadForm.value.industry)
    if (uploadForm.value.manufacturer) fd.append('manufacturer', uploadForm.value.manufacturer)
    if (uploadForm.value.model_no) fd.append('model_no', uploadForm.value.model_no)
    if (uploadForm.value.spec_params) fd.append('spec_params', uploadForm.value.spec_params)
    if (uploadForm.value.tags) fd.append('tags', uploadForm.value.tags)
    if (uploadForm.value.is_public) fd.append('is_public', 'true')
    fd.append('source_type', 'local')

    await store.createAsset(fd, pwd)
    message.success('模型上传成功')
    uploadVisible.value = false
    resetUploadForm()
    await store.fetchList()
  } catch (e: any) {
    message.error(e?.message || '上传失败')
  } finally {
    uploadSubmitting.value = false
  }
}

// ───────── 详情弹窗 ─────────
const detailVisible = ref(false)
const detailLoading = ref(false)

async function openDetail(asset: ModelAsset) {
  detailVisible.value = true
  detailLoading.value = true
  try {
    await store.fetchDetail(asset.id)
  } catch (e: any) {
    message.error(e?.message || '加载详情失败')
  } finally {
    detailLoading.value = false
  }
}

// ───────── 替换/绑定 弹窗 ─────────
const replaceVisible = ref(false)
const replaceTargetItemId = ref<string | null>(null)
const replaceSelected = ref<string | null>(null)
const replaceSearch = ref('')

async function handleReplaceConfirm() {
  if (!replaceTargetItemId.value || !replaceSelected.value) {
    message.error('请选择要绑定的模型')
    return
  }
  try {
    const pwd = await promptOperationPassword('绑定模型到 BOM 物料')
    if (pwd === null) return
    await bimStore.bind(replaceTargetItemId.value, {
      model_asset_id: replaceSelected.value,
    }, pwd)
    message.success('绑定成功')
    replaceVisible.value = false
  } catch (e: any) {
    message.error(e?.message || '绑定失败')
  }
}

const filteredReplaceList = computed(() => {
  const kw = replaceSearch.value.toLowerCase()
  return store.list.filter((a) => {
    if (!kw) return true
    return a.name.toLowerCase().includes(kw) ||
      a.asset_no.toLowerCase().includes(kw) ||
      (a.manufacturer || '').toLowerCase().includes(kw)
  })
})

// ───────── 删除 ─────────
async function handleDelete(asset: ModelAsset) {
  try {
    const pwd = await promptOperationPassword('删除模型资产')
    if (pwd === null) return
    await store.deleteAsset(asset.id, pwd)
    message.success('删除成功')
  } catch (e: any) {
    message.error(e?.message || '删除失败')
  }
}

// ───────── 二次密码 简易弹窗 ─────────
const passwordPromptVisible = ref(false)
const passwordPromptAction = ref('')
const passwordPromptPwd = ref('')
const passwordPromptResolve = ref<((v: string | null) => void) | null>(null)

function promptOperationPassword(action: string): Promise<string | null> {
  return new Promise((resolve) => {
    passwordPromptAction.value = action
    passwordPromptPwd.value = ''
    passwordPromptResolve.value = resolve
    passwordPromptVisible.value = true
  })
}

function handlePasswordConfirm() {
  if (!passwordPromptPwd.value) {
    message.error('请输入二次密码')
    return
  }
  passwordPromptResolve.value?.(passwordPromptPwd.value)
  passwordPromptVisible.value = false
}

function handlePasswordCancel() {
  passwordPromptResolve.value?.(null)
  passwordPromptVisible.value = false
}

// ───────── 分页 ─────────
function handlePageChange(p: number) {
  store.setPage(p)
  store.fetchList()
}

// ───────── 联动：快速绑定到当前选中 BOM 节点 ─────────
async function quickBindToCurrent(asset: ModelAsset) {
  if (!bomStore.selectedItemId) {
    message.warning('请先在 BOM Studio 中选中一个物料节点')
    return
  }
  try {
    const pwd = await promptOperationPassword(`绑定模型「${asset.name}」到当前物料`)
    if (pwd === null) return
    await bimStore.bind(bomStore.selectedItemId, {
      model_asset_id: asset.id,
      version: asset.current_version,
    }, pwd)
    message.success('绑定成功')
  } catch (e: any) {
    message.error(e?.message || '绑定失败')
  }
}

const showQuickBind = computed(() => !!bomStore.selectedItemId)

function formatFileSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(2)} KB`
  return `${(bytes / 1024 / 1024).toFixed(2)} MB`
}

// ───────── 初始化 ─────────
onMounted(() => {
  store.fetchList()
  store.fetchSources()
})

watch(() => store.filters, () => {
  store.fetchList()
}, { deep: true })

const cardLayoutCols = ref<number>(4)
function updateLayoutCols() {
  const w = window.innerWidth
  if (w >= 1400) cardLayoutCols.value = 4
  else if (w >= 1100) cardLayoutCols.value = 3
  else if (w >= 800) cardLayoutCols.value = 2
  else cardLayoutCols.value = 1
}
onMounted(() => {
  updateLayoutCols()
  window.addEventListener('resize', updateLayoutCols)
})
</script>

<template>
  <NLayout class="model-library-root" has-sider style="height: calc(100vh - 64px);">
    <NLayoutSider :width="280" bordered content-style="padding: 16px;">
      <NText depth="2" style="font-size: 12px; font-weight: 600; letter-spacing: 0.5px; text-transform: uppercase;">筛选</NText>
      <NDivider />
      <NForm label-placement="top" size="small">
        <NFormItem label="关键字">
          <NInput
            :value="store.filters.keyword"
            placeholder="名称 / 编号 / 厂家"
            clearable
            @update:value="(v) => store.setFilter('keyword', v)"
          />
        </NFormItem>
        <NFormItem label="行业">
          <NSelect
            :value="store.filters.industry"
            :options="industryOptions"
            placeholder="全部"
            clearable
            @update:value="(v) => store.setFilter('industry', v || '')"
          />
        </NFormItem>
        <NFormItem label="类别">
          <NSelect
            :value="store.filters.category"
            :options="categoryOptions"
            placeholder="全部"
            clearable
            @update:value="(v) => store.setFilter('category', v || '')"
          />
        </NFormItem>
        <NFormItem label="状态">
          <NSelect
            :value="store.filters.status"
            :options="statusOptions"
            placeholder="全部"
            clearable
            @update:value="(v) => store.setFilter('status', v || '')"
          />
        </NFormItem>
        <NFormItem label="来源">
          <NInput
            :value="store.filters.source_type"
            placeholder="local / traceparts / ..."
            clearable
            @update:value="(v) => store.setFilter('source_type', v)"
          />
        </NFormItem>
        <NSpace vertical>
          <NButton block @click="store.resetFilters(); store.fetchList()">重置筛选</NButton>
        </NSpace>
      </NForm>
    </NLayoutSider>

    <NLayoutContent content-style="padding: 16px 24px;">
      <NSpace align="center" justify="space-between" style="margin-bottom: 16px;">
        <NSpace align="center">
          <NText style="font-size: 20px; font-weight: 600;">BOM 模型库</NText>
          <NTag :bordered="false" type="info">共 {{ store.total }} 项</NTag>
          <NTag v-if="showQuickBind" type="success" :bordered="false">已选中物料</NTag>
        </NSpace>
        <NSpace>
          <NButton type="primary" @click="uploadVisible = true; resetUploadForm()">+ 上传模型</NButton>
        </NSpace>
      </NSpace>

      <NSpin :show="store.loading">
        <NEmpty v-if="!store.loading && store.list.length === 0" description="暂无模型资产">
          <template #extra>
            <NButton type="primary" @click="uploadVisible = true">上传第一个模型</NButton>
          </template>
        </NEmpty>

        <NGrid v-else :x-gap="16" :y-gap="16" :cols="cardLayoutCols" responsive="screen">
          <NGi v-for="asset in store.list" :key="asset.id" :span="1">
            <NCard
              hoverable
              class="model-asset-card"
              :bordered="true"
              content-style="padding: 0;"
            >
              <div class="model-asset-card__thumb">
                <div class="model-asset-card__thumb-placeholder">
                  <span>3D</span>
                </div>
                <NTag class="model-asset-card__version" size="small" :bordered="false">v{{ asset.current_version }}</NTag>
                <NTag
                  v-if="asset.status !== 'active'"
                  class="model-asset-card__status"
                  size="small"
                  :type="asset.status === 'deprecated' ? 'warning' : 'default'"
                  :bordered="false"
                >
                  {{ asset.status }}
                </NTag>
              </div>
              <div class="model-asset-card__body">
                <div class="model-asset-card__title">
                  <NEllipsis :line-clamp="1" :tooltip="true">
                    <NText strong>{{ asset.name }}</NText>
                  </NEllipsis>
                </div>
                <div class="model-asset-card__meta">
                  <NTag size="tiny" :bordered="false">{{ asset.asset_no }}</NTag>
                  <NTag size="tiny" type="info" :bordered="false">{{ asset.category }}</NTag>
                </div>
                <div class="model-asset-card__info">
                  <NEllipsis :line-clamp="1" :tooltip="true">
                    <NText depth="3" style="font-size: 12px;">{{ asset.manufacturer || '—' }} · {{ asset.model_no || '—' }}</NText>
                  </NEllipsis>
                </div>
              </div>
              <div class="model-asset-card__actions">
                <NButton size="tiny" @click="openDetail(asset)">详情</NButton>
                <NButton
                  v-if="showQuickBind"
                  size="tiny"
                  type="primary"
                  @click="quickBindToCurrent(asset)"
                >
                  绑定当前
                </NButton>
                <NPopconfirm @positive-click="handleDelete(asset)">
                  <template #trigger>
                    <NButton size="tiny" type="error" ghost>删除</NButton>
                  </template>
                  确认删除「{{ asset.name }}」？将需要二次密码验证。
                </NPopconfirm>
              </div>
            </NCard>
          </NGi>
        </NGrid>
      </NSpin>

      <NFlex v-if="store.total > store.pageSize" justify="center" style="margin-top: 24px;">
        <NPagination
          :page="store.page"
          :page-size="store.pageSize"
          :item-count="store.total"
          show-size-picker
          :page-sizes="[12, 24, 48, 96]"
          @update:page="handlePageChange"
          @update:page-size="(s) => { store.setPageSize(s); store.fetchList() }"
        />
      </NFlex>
    </NLayoutContent>
  </NLayout>

  <!-- 上传弹窗 -->
  <NModal
    v-model:show="uploadVisible"
    preset="card"
    title="上传 3D 模型"
    style="max-width: 640px;"
    :mask-closable="false"
  >
    <NForm label-placement="top">
      <NFormItem label="模型文件" required>
        <NUpload
          :default-upload="false"
          :max="1"
          accept=".glb,.gltf,.obj,.fbx,.step,.stp,.iges,.igs"
          @change="handleUploadFile"
        >
          <NButton>选择文件 (GLB/GLTF/OBJ/FBX/STEP/IGES, ≤200MB)</NButton>
        </NUpload>
        <NText v-if="uploadForm.file" depth="2" style="font-size: 12px; margin-left: 8px;">
          {{ uploadForm.file.name }} · {{ formatFileSize(uploadForm.file.size) }}
        </NText>
      </NFormItem>
      <NFormItem label="名称" required>
        <NInput v-model:value="uploadForm.name" placeholder="如：10kV 油浸式变压器" />
      </NFormItem>
      <NFormItem label="类别" required>
        <NSelect v-model:value="uploadForm.category" :options="categoryOptions" placeholder="选择类别" />
      </NFormItem>
      <NGrid :x-gap="12" :cols="2">
        <NGi>
          <NFormItem label="行业">
            <NSelect v-model:value="uploadForm.industry" :options="industryOptions" />
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem label="厂家">
            <NInput v-model:value="uploadForm.manufacturer" placeholder="如：特变电工" />
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem label="型号">
            <NInput v-model:value="uploadForm.model_no" placeholder="如：S11-M-400" />
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem label="公开">
            <NSwitch v-model:value="uploadForm.is_public" />
          </NFormItem>
        </NGi>
      </NGrid>
      <NFormItem label="电力参数 (JSON)">
        <NInput
          v-model:value="uploadForm.spec_params"
          type="textarea"
          :autosize="{ minRows: 2, maxRows: 4 }"
          placeholder='如：{"rated_voltage_kv": 10, "rated_current_a": 400, "capacity_kva": 400, "ip_class": "IP54"}'
        />
      </NFormItem>
      <NFormItem label="标签 (JSON 数组)">
        <NInput
          v-model:value="uploadForm.tags"
          placeholder='如：["10kV", "油浸式", "配电"]'
        />
      </NFormItem>
    </NForm>
    <template #footer>
      <NSpace justify="end">
        <NButton @click="uploadVisible = false">取消</NButton>
        <NButton type="primary" :loading="uploadSubmitting" @click="handleUploadConfirm">
          上传
        </NButton>
      </NSpace>
    </template>
  </NModal>

  <!-- 详情抽屉 -->
  <NDrawer v-model:show="detailVisible" :width="520" placement="right">
    <NDrawerContent :title="store.currentAsset?.name || '模型详情'" closable>
      <NSpin :show="detailLoading">
        <NDescriptions v-if="store.currentAsset" :column="1" bordered size="small">
          <NDescriptionsItem label="资产编号">{{ store.currentAsset.asset_no }}</NDescriptionsItem>
          <NDescriptionsItem label="名称">{{ store.currentAsset.name }}</NDescriptionsItem>
          <NDescriptionsItem label="类别">{{ store.currentAsset.category }}</NDescriptionsItem>
          <NDescriptionsItem label="行业">{{ store.currentAsset.industry }}</NDescriptionsItem>
          <NDescriptionsItem label="厂家">{{ store.currentAsset.manufacturer || '—' }}</NDescriptionsItem>
          <NDescriptionsItem label="型号">{{ store.currentAsset.model_no || '—' }}</NDescriptionsItem>
          <NDescriptionsItem label="当前版本">v{{ store.currentAsset.current_version }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">{{ store.currentAsset.status }}</NDescriptionsItem>
          <NDescriptionsItem label="绑定物料数">{{ store.currentBindCount }}</NDescriptionsItem>
        </NDescriptions>

        <template v-if="store.currentVersions.length > 0">
          <NDivider>版本历史</NDivider>
          <NTimeline>
            <NTimelineItem
              v-for="ver in store.currentVersions"
              :key="ver.id"
              :type="ver.version === store.currentAsset?.current_version ? 'success' : 'default'"
              :title="`v${ver.version}`"
              :content="ver.change_note || '无说明'"
              :time="ver.created_at"
            />
          </NTimeline>
        </template>
      </NSpin>
    </NDrawerContent>
  </NDrawer>

  <!-- 替换/绑定弹窗 -->
  <NModal
    v-model:show="replaceVisible"
    preset="card"
    title="选择模型资产"
    style="max-width: 720px;"
  >
    <NSpace vertical>
      <NInput v-model:value="replaceSearch" placeholder="搜索名称/编号/厂家" clearable />
      <NScrollbar style="max-height: 480px;">
        <NGrid :x-gap="12" :y-gap="12" :cols="2">
          <NGi v-for="asset in filteredReplaceList" :key="asset.id" :span="1">
            <NCard
              size="small"
              hoverable
              :class="['replace-card', { 'replace-card--selected': replaceSelected === asset.id }]"
              @click="replaceSelected = asset.id"
            >
              <NSpace align="center" justify="space-between">
                <div>
                  <NText strong>{{ asset.name }}</NText>
                  <br />
                  <NText depth="3" style="font-size: 12px;">{{ asset.asset_no }} · v{{ asset.current_version }}</NText>
                </div>
                <NTag v-if="replaceSelected === asset.id" type="primary" :bordered="false">已选</NTag>
              </NSpace>
            </NCard>
          </NGi>
        </NGrid>
      </NScrollbar>
    </NSpace>
    <template #footer>
      <NSpace justify="end">
        <NButton @click="replaceVisible = false">取消</NButton>
        <NButton type="primary" :disabled="!replaceSelected" @click="handleReplaceConfirm">
          绑定到物料
        </NButton>
      </NSpace>
    </template>
  </NModal>

  <!-- 二次密码弹窗 -->
  <NModal
    v-model:show="passwordPromptVisible"
    preset="card"
    :title="`二次密码验证 — ${passwordPromptAction}`"
    style="max-width: 420px;"
    :mask-closable="false"
    @close="handlePasswordCancel"
  >
    <NText>此操作将触发二次密码验证，请输入您的操作密码：</NText>
    <NInput
      v-model:value="passwordPromptPwd"
      type="password"
      placeholder="操作密码"
      style="margin-top: 12px;"
      @keyup.enter="handlePasswordConfirm"
    />
    <template #footer>
      <NSpace justify="end">
        <NButton @click="handlePasswordCancel">取消</NButton>
        <NButton type="primary" @click="handlePasswordConfirm">确认</NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped>
.model-library-root {
  background: var(--n-body-color, #f5f7fa);
}
.model-asset-card {
  transition: transform 0.15s, box-shadow 0.15s;
}
.model-asset-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}
.model-asset-card__thumb {
  position: relative;
  width: 100%;
  height: 128px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
}
.model-asset-card__thumb-placeholder {
  color: rgba(255, 255, 255, 0.9);
  font-size: 28px;
  font-weight: 600;
  letter-spacing: 2px;
}
.model-asset-card__version {
  position: absolute;
  top: 8px;
  right: 8px;
}
.model-asset-card__status {
  position: absolute;
  top: 8px;
  left: 8px;
}
.model-asset-card__body {
  padding: 12px;
}
.model-asset-card__title {
  margin-bottom: 6px;
}
.model-asset-card__meta {
  margin-bottom: 6px;
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}
.model-asset-card__info {
  margin-bottom: 4px;
}
.model-asset-card__actions {
  padding: 8px 12px;
  border-top: 1px solid var(--n-border-color, #e5e7eb);
  display: flex;
  gap: 6px;
  justify-content: flex-end;
}
.replace-card {
  cursor: pointer;
  transition: border-color 0.15s;
}
.replace-card--selected {
  border-color: var(--n-primary-color, #18a058);
  background: var(--n-primary-color-hover, #f0fdf4);
}
</style>
