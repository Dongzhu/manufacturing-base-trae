<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NGrid, NGi, NSelect, NForm, NFormItem, NInput, NInputNumber, useMessage } from 'naive-ui'
import { createShipment, listSalesOrders } from '@/api/logistics'
import { useWorkScope } from '@/composables/useWorkScope'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'

const router = useRouter()
const message = useMessage()
const { ctx, scopeParams } = useWorkScope()

const loading = ref(false)
const salesOrders = ref<{ label: string; value: string }[]>([])
const form = ref({
  sales_order_id: null as string | null,
  product_model: '',
  carrier: '',
  tracking_no: '',
  quantity: 1,
  address: '',
  remark: '',
})

onMounted(async () => {
  try {
    const res = await listSalesOrders({ page: 1, page_size: 100, ...scopeParams.value })
    salesOrders.value = res.items.map((o) => ({ label: `${o.order_no}`, value: o.id }))
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载销售订单失败')
  }
})

async function submit() {
  if (!form.value.product_model.trim()) {
    return message.warning('请填写产品型号')
  }
  if (!form.value.tracking_no.trim()) {
    return message.warning('请填写运单号/发货单号')
  }
  loading.value = true
  try {
    await createShipment({
      sales_order_id: form.value.sales_order_id ?? undefined,
      product_model: form.value.product_model,
      carrier: form.value.carrier || undefined,
      tracking_no: form.value.tracking_no,
      quantity: form.value.quantity,
      address: form.value.address || undefined,
      remark: form.value.remark || undefined,
      ...scopeParams.value,
    })
    message.success('发货登记成功')
    router.push({ name: 'shipments' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '提交失败')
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
        <h2>整机发货登记</h2>
        <p class="subtitle">录入发货单号与产品信息</p>
      </div>
    </header>
    <div class="glass-card form-card form-card--narrow">
      <NForm label-placement="top">
        <NGrid cols="1 s:1 m:2" :x-gap="16" :y-gap="4" responsive="screen" item-responsive>
          <NGi>
            <NFormItem label="关联销售订单">
              <NSelect
                v-model:value="form.sales_order_id"
                :options="salesOrders"
                placeholder="选择销售订单（可选）"
                filterable
                clearable
              />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="产品型号" required>
              <NInput v-model:value="form.product_model" placeholder="枪机SYY-432501" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="承运商">
              <NInput v-model:value="form.carrier" placeholder="承运商名称" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="运单号/发货单号" required>
              <NInput v-model:value="form.tracking_no" placeholder="运单号或发货单号" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="发货数量">
              <NInputNumber v-model:value="form.quantity" :min="1" placeholder="数量" style="width: 100%" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="收货地址">
              <NInput v-model:value="form.address" placeholder="收货地址" />
            </NFormItem>
          </NGi>
          <NGi span="2">
            <NFormItem label="备注">
              <NInput v-model:value="form.remark" type="textarea" placeholder="备注信息" :rows="3" />
            </NFormItem>
          </NGi>
        </NGrid>
        <NButton type="primary" block :loading="loading" @click="submit">提交登记</NButton>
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
/* 布局样式见 styles/page.css */
</style>
