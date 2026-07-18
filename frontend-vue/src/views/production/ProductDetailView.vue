<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDescriptions, NDescriptionsItem, NButton, NSpace, NSpin, useMessage } from 'naive-ui'
import { getProduct, listBOMs, type Product, type BOM } from '@/api/production'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const product = ref<Product | null>(null)
const boms = ref<BOM[]>([])
const activeBom = ref<BOM | null>(null)

const productId = computed(() => route.params.id as string)

async function load() {
  loading.value = true
  try {
    const res = await getProduct(productId.value)
    product.value = res
    const bomRes = await listBOMs(productId.value)
    boms.value = bomRes
    activeBom.value = bomRes.find((b) => b.is_active) ?? bomRes[0] ?? null
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div v-if="product" class="page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ product.name }}</h2>
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton @click="router.push({ name: 'production-products' })">产品列表</NButton>
          <NButton @click="router.push({ name: 'production-boms' })">管理BOM</NButton>
        </NSpace>
      </header>

      <div class="glass-card section">
        <h3>基本信息</h3>
        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
          <NDescriptionsItem label="编码">{{ product.code }}</NDescriptionsItem>
          <NDescriptionsItem label="名称">{{ product.name }}</NDescriptionsItem>
          <NDescriptionsItem label="规格">{{ product.spec ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="单位">{{ product.unit }}</NDescriptionsItem>
          <NDescriptionsItem label="分类">{{ product.category ?? '-' }}</NDescriptionsItem>
        </NDescriptions>
      </div>

      <div class="glass-card section mt-section">
        <h3>BOM信息</h3>
        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
          <NDescriptionsItem label="BOM版本">{{ activeBom?.version ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="物料数量">{{ activeBom?.items?.length ?? 0 }}</NDescriptionsItem>
          <NDescriptionsItem v-if="activeBom?.remark" label="备注" :span="2">{{ activeBom.remark }}</NDescriptionsItem>
        </NDescriptions>
      </div>
    </div>
  </NSpin>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
