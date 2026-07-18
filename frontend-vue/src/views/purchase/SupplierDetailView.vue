<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NDescriptions, NDescriptionsItem, NButton, NSpace, NSpin, NModal, NForm, NFormItem, NInput, NTag, useMessage,
} from 'naive-ui'
import { getSupplier, updateSupplier, type Supplier } from '@/api/purchase'
import { getSupplierReferences, type SupplierReferences } from '@/api/references'
import ReferenceListPanel from '@/components/ReferenceListPanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { canEditCapability } = useEntityPermission()

const loading = ref(true)
const supplier = ref<Supplier | null>(null)
const refs = ref<SupplierReferences | null>(null)
const showEdit = ref(false)
const form = ref({ code: '', name: '', contact_name: '', contact_phone: '', address: '' })

const supplierId = computed(() => route.params.id as string)
const canEdit = computed(() => canEditCapability('suppliers'))

async function load() {
  loading.value = true
  try {
    const [sRes, rRes] = await Promise.all([
      getSupplier(supplierId.value),
      getSupplierReferences(supplierId.value),
    ])
    supplier.value = sRes
    refs.value = rRes
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function openEdit() {
  if (!supplier.value) return
  form.value = {
    code: supplier.value.code,
    name: supplier.value.name,
    contact_name: supplier.value.contact_name ?? '',
    contact_phone: supplier.value.contact_phone ?? '',
    address: supplier.value.address ?? '',
  }
  showEdit.value = true
}

async function saveEdit() {
  try {
    const res = await updateSupplier(supplierId.value, form.value)
    supplier.value = res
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
      <header v-if="supplier" class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.push({ name: 'purchase-suppliers' })">← 返回</NButton>
          <h2>供应商 · {{ supplier.code }}</h2>
          <NTag>{{ supplier.status }}</NTag>
          <EntityCapabilityTags entity-key="suppliers" />
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton v-if="canEdit" @click="openEdit">编辑</NButton>
        </NSpace>
      </header>

      <div v-if="supplier" class="glass-card section">
        <h3>基本信息</h3>
        <NDescriptions label-placement="left" :column="isMobile ? 1 : 2" bordered>
          <NDescriptionsItem label="编码">{{ supplier.code }}</NDescriptionsItem>
          <NDescriptionsItem label="名称">{{ supplier.name }}</NDescriptionsItem>
          <NDescriptionsItem label="联系人">{{ supplier.contact_name ?? '—' }}</NDescriptionsItem>
          <NDescriptionsItem label="电话">{{ supplier.contact_phone ?? '—' }}</NDescriptionsItem>
          <NDescriptionsItem label="地址">{{ supplier.address ?? '—' }}</NDescriptionsItem>
          <NDescriptionsItem label="评级">{{ supplier.rating ?? '—' }}</NDescriptionsItem>
        </NDescriptions>
      </div>

      <ReferenceListPanel title="关联采购单" :items="refs?.purchase_orders" class="mt-section" />
    </NSpin>

    <NModal v-model:show="showEdit" preset="card" title="编辑供应商" style="max-width: 480px">
      <NForm label-placement="top">
        <NFormItem label="编码" required><NInput v-model:value="form.code" /></NFormItem>
        <NFormItem label="名称" required><NInput v-model:value="form.name" /></NFormItem>
        <NFormItem label="联系人"><NInput v-model:value="form.contact_name" /></NFormItem>
        <NFormItem label="电话"><NInput v-model:value="form.contact_phone" /></NFormItem>
        <NFormItem label="地址"><NInput v-model:value="form.address" /></NFormItem>
        <NButton type="primary" block @click="saveEdit">保存</NButton>
      </NForm>
    </NModal>
  </div>
</template>
