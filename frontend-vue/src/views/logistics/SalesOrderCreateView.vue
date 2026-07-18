<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NSelect, NForm, NFormItem, NInputNumber, NDynamicInput, useMessage } from 'naive-ui'
import { listCustomers, createSalesOrder } from '@/api/logistics'
import { listProducts } from '@/api/production'
import { useWorkScope } from '@/composables/useWorkScope'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { ctx, scopeParams } = useWorkScope()

const loading = ref(false)
const customers = ref<{ label: string; value: string }[]>([])
const products = ref<{ label: string; value: string }[]>([])
const form = ref({
  customer_id: (route.query.customer_id as string) || null as string | null,
  items: [{ product_id: null as string | null, quantity: 1, unit_price: 0 }],
})

const totalAmount = computed(() =>
  form.value.items.reduce((sum, it) => sum + (it.quantity || 0) * (it.unit_price || 0), 0),
)

onMounted(async () => {
  try {
    const [cust, prod] = await Promise.all([listCustomers(), listProducts({ page: 1, page_size: 100 })])
    customers.value = cust.items.map((c: { code: string; name: string; id: string }) => ({ label: `${c.code} - ${c.name}`, value: c.id }))
    products.value = prod.items.map((p: { code: string; name: string; id: string }) => ({ label: `${p.code} - ${p.name}`, value: p.id }))
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载基础数据失败')
  }
})

async function submit() {
  if (!form.value.customer_id) return message.warning('请选择客户')
  const items = form.value.items.filter((it) => it.product_id && it.quantity > 0)
  if (!items.length) return message.warning('请添加至少一条明细')
  loading.value = true
  try {
    const res = await createSalesOrder({
      customer_id: form.value.customer_id,
      items: items.map((it) => ({
        product_id: it.product_id!,
        quantity: it.quantity,
        unit_price: it.unit_price,
      })),
      ...scopeParams.value,
    })
    message.success('销售订单已创建')
    router.push({ name: 'sales-order-detail', params: { id: res.id } })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '创建失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
        <h2>新建销售订单</h2>
        <p class="subtitle">选择客户并填写明细 · 合计 ¥{{ totalAmount.toFixed(2) }}</p>
      </div>
    </header>
    <div class="glass-card form-card form-card--narrow">
      <NForm label-placement="top">
        <NFormItem label="客户">
          <NSelect v-model:value="form.customer_id" :options="customers" placeholder="选择客户" filterable />
        </NFormItem>
        <NFormItem label="订单明细">
          <NDynamicInput v-model:value="form.items" #="{ value }">
            <div class="so-item-row">
              <NSelect v-model:value="value.product_id" :options="products" placeholder="产品" style="flex: 1" />
              <NInputNumber v-model:value="value.quantity" :min="1" placeholder="数量" style="width: 100px" />
              <NInputNumber v-model:value="value.unit_price" :min="0" placeholder="单价" style="width: 120px" />
            </div>
          </NDynamicInput>
        </NFormItem>
        <NButton type="primary" block :loading="loading" @click="submit">创建销售订单</NButton>
      </NForm>
    </div>

    <EntityLinkagePanel
      v-if="ctx.correlation_id"
      :correlation-id="ctx.correlation_id"
      :project-id="ctx.project_id"
      :batch-id="ctx.batch_id"
      compact
      class="mt-section"
    />
  </div>
</template>

<style scoped>
.so-item-row { display: flex; gap: 8px; align-items: center; width: 100%; }
</style>
