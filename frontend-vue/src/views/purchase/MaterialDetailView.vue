<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NDescriptions, NDescriptionsItem, NButton, NSpace, NSpin, NModal, NForm, NFormItem, NInput, useMessage,
} from 'naive-ui'
import { getMaterial, updateMaterial, type Material } from '@/api/purchase'
import { getMaterialReferences, type MaterialReferences } from '@/api/references'
import ReferenceListPanel from '@/components/ReferenceListPanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { formatUnit } from '@/config/displayLabels'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { canEditCapability } = useEntityPermission()

const loading = ref(true)
const material = ref<Material | null>(null)
const refs = ref<MaterialReferences | null>(null)
const showEdit = ref(false)
const form = ref({ code: '', name: '', spec: '', unit: '件', category: '' })

const materialId = computed(() => route.params.id as string)
const canEdit = computed(() => canEditCapability('materials'))

async function load() {
  loading.value = true
  try {
    const [mRes, rRes] = await Promise.all([
      getMaterial(materialId.value),
      getMaterialReferences(materialId.value),
    ])
    material.value = mRes
    refs.value = rRes
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function openEdit() {
  if (!material.value) return
  form.value = {
    code: material.value.code,
    name: material.value.name,
    spec: material.value.spec ?? '',
    unit: material.value.unit,
    category: material.value.category ?? '',
  }
  showEdit.value = true
}

async function saveEdit() {
  try {
    const res = await updateMaterial(materialId.value, form.value)
    material.value = res
    showEdit.value = false
    message.success('已保存')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <NSpin :show="loading">
      <header v-if="material" class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.push({ name: 'purchase-materials' })">← 返回</NButton>
          <h2>物料 · {{ material.code }}</h2>
          <EntityCapabilityTags entity-key="materials" />
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton v-if="canEdit" @click="openEdit">编辑</NButton>
        </NSpace>
      </header>

      <div v-if="material" class="glass-card section">
        <h3>基本信息</h3>
        <NDescriptions label-placement="left" :column="isMobile ? 1 : 2" bordered>
          <NDescriptionsItem label="编码">{{ material.code }}</NDescriptionsItem>
          <NDescriptionsItem label="名称">{{ material.name }}</NDescriptionsItem>
          <NDescriptionsItem label="规格">{{ material.spec ?? '—' }}</NDescriptionsItem>
          <NDescriptionsItem label="单位">{{ formatUnit(material.unit) }}</NDescriptionsItem>
          <NDescriptionsItem label="分类">{{ material.category ?? '—' }}</NDescriptionsItem>
        </NDescriptions>
      </div>

      <ReferenceListPanel title="采购引用" :items="refs?.purchase_orders" class="mt-section" />
      <ReferenceListPanel title="物料清单组成引用" :items="refs?.bom_usages" class="mt-section" />
      <ReferenceListPanel title="库存记录" :items="refs?.inventory" class="mt-section" />
      <ReferenceListPanel title="出库引用" :items="refs?.outbound_orders" class="mt-section" />
    </NSpin>

    <NModal v-model:show="showEdit" preset="card" title="编辑物料" style="max-width: 480px">
      <NForm label-placement="top">
        <NFormItem label="编码" required><NInput v-model:value="form.code" /></NFormItem>
        <NFormItem label="名称" required><NInput v-model:value="form.name" /></NFormItem>
        <NFormItem label="规格"><NInput v-model:value="form.spec" /></NFormItem>
        <NFormItem label="单位"><NInput v-model:value="form.unit" placeholder="如 件、千克" /></NFormItem>
        <NFormItem label="分类"><NInput v-model:value="form.category" /></NFormItem>
        <NButton type="primary" block @click="saveEdit">保存</NButton>
      </NForm>
    </NModal>
  </div>
</template>
