<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDescriptions, NDescriptionsItem, NButton, NSpace, NPopconfirm, NSpin, useMessage } from 'naive-ui'
import { getCustomer, deleteCustomer, type Customer } from '@/api/logistics'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const acting = ref(false)
const customer = ref<Customer | null>(null)

const customerId = computed(() => route.params.id as string)

async function load() {
  loading.value = true
  try {
    const res = await getCustomer(customerId.value)
    customer.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  acting.value = true
  try {
    await deleteCustomer(customerId.value)
    message.success('已删除')
    router.push({ name: 'logistics-customers' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div v-if="customer" class="page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ customer.name }}</h2>
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton @click="router.push({ name: 'logistics-customers' })">客户列表</NButton>
          <NPopconfirm @positive-click="handleDelete">
            <template #trigger>
              <NButton quaternary type="error" :loading="acting">删除</NButton>
            </template>
            确认删除该客户？
          </NPopconfirm>
        </NSpace>
      </header>

      <div class="glass-card section">
        <h3>基本信息</h3>
        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
          <NDescriptionsItem label="编码">{{ customer.code }}</NDescriptionsItem>
          <NDescriptionsItem label="名称">{{ customer.name }}</NDescriptionsItem>
          <NDescriptionsItem label="联系人">{{ customer.contact_name ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="电话">{{ customer.contact_phone ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="邮箱">{{ customer.contact_email ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="地址" :span="2">{{ customer.address ?? '-' }}</NDescriptionsItem>
        </NDescriptions>
      </div>
    </div>
  </NSpin>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
