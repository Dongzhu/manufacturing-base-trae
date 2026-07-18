<script setup lang="ts">

import { ref, computed, onMounted } from 'vue'

import { useRoute, useRouter } from 'vue-router'

import {

  NButton, NSpace, NSpin, NTag, NDescriptions, NDescriptionsItem, NDataTable, NModal, NForm, NFormItem,

  NInput, NSelect, NInputNumber, NDynamicInput, NPopconfirm, useMessage, type DataTableColumns,

} from 'naive-ui'

import {

  getSalesOrder, salesOrderAction, updateSalesOrder, deleteSalesOrder,

  SALES_ORDER_STATUS, SALES_ORDER_ACTION_LABELS,

  type SalesOrder, type SalesOrderItem,

} from '@/api/logistics'

import { listProducts } from '@/api/production'

import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'

import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'

import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'

import ApprovalHistoryPanel from '@/components/ApprovalHistoryPanel.vue'

import { useBreakpoints } from '@/composables/useBreakpoints'

import { useEntityPermission } from '@/composables/useEntityPermission'



const route = useRoute()

const router = useRouter()

const message = useMessage()

const { isMobile } = useBreakpoints()

const { canWorkflowAction } = useEntityPermission()



const loading = ref(true)

const acting = ref(false)

const order = ref<SalesOrder | null>(null)

const traceReloadToken = ref(0)

const approvalReloadToken = ref(0)

const showEdit = ref(false)

const productOptions = ref<{ label: string; value: string }[]>([])

const editForm = ref({

  remark: '',

  items: [{ product_id: null as string | null, quantity: 1, unit_price: 0 }],

})



const itemColumns: DataTableColumns<SalesOrderItem> = [

  { title: '产品', key: 'product', render: (r) => r.product?.name ?? r.product_id },

  { title: '数量', key: 'quantity', width: 80 },

  { title: '单价', key: 'unit_price', width: 100, render: (r) => `¥${r.unit_price.toFixed(2)}` },

  { title: '金额', key: 'amount', width: 100, render: (r) => `¥${r.amount.toFixed(2)}` },

]



const orderId = computed(() => route.params.id as string)

const canEdit = computed(() => order.value?.status === 'draft')

const canDelete = computed(() => order.value?.status === 'draft')



const editTotal = computed(() =>

  editForm.value.items.reduce((sum, it) => sum + (it.quantity || 0) * (it.unit_price || 0), 0),

)



const actions = computed(() => {

  const s = order.value?.status

  const map: Record<string, string[]> = {

    draft: ['confirm', 'cancel'],

    confirmed: ['ship', 'cancel'],

    shipped: ['close'],

  }

  return (map[s ?? ''] ?? []).filter((a) => canWorkflowAction('sales_orders', a))

})



const canCreateShipment = computed(() => {

  const s = order.value?.status

  return s === 'confirmed' || s === 'shipped'

})



async function load() {

  loading.value = true

  try {

    order.value = (await getSalesOrder(orderId.value)).data

    traceReloadToken.value += 1

    approvalReloadToken.value += 1

  } catch (e) {

    message.error(e instanceof Error ? e.message : '加载失败')

  } finally {

    loading.value = false

  }

}



async function doAction(action: string) {

  acting.value = true

  try {

    const res = await salesOrderAction(order.value!.id, action)

    order.value = res.data

    traceReloadToken.value += 1

    approvalReloadToken.value += 1

    message.success('操作成功')

  } catch (e) {

    message.error(e instanceof Error ? e.message : '操作失败')

  } finally {

    acting.value = false

  }

}



async function openEdit() {

  const prod = await listProducts({ page: 1, page_size: 100 })

  productOptions.value = prod.data.items.map((p) => ({ label: `${p.code} - ${p.name}`, value: p.id }))

  editForm.value = {

    remark: order.value?.remark ?? '',

    items: (order.value?.items ?? []).map((it) => ({

      product_id: it.product_id,

      quantity: it.quantity,

      unit_price: it.unit_price,

    })),

  }

  if (!editForm.value.items.length) {

    editForm.value.items = [{ product_id: null, quantity: 1, unit_price: 0 }]

  }

  showEdit.value = true

}



async function saveEdit() {

  const items = editForm.value.items.filter((it) => it.product_id && it.quantity > 0)

  if (!items.length) return message.warning('请添加至少一条明细')

  acting.value = true

  try {

    const res = await updateSalesOrder(orderId.value, {

      remark: editForm.value.remark,

      items: items.map((it) => ({

        product_id: it.product_id!,

        quantity: it.quantity,

        unit_price: it.unit_price,

      })),

    })

    order.value = res.data

    showEdit.value = false

    message.success('已保存')

  } catch (e) {

    message.error(e instanceof Error ? e.message : '保存失败')

  } finally {

    acting.value = false

  }

}



async function handleDelete() {

  try {

    await deleteSalesOrder(orderId.value)

    message.success('已删除')

    router.push({ name: 'sales-orders' })

  } catch (e) {

    message.error(e instanceof Error ? e.message : '删除失败')

  }

}



onMounted(load)

</script>



<template>

  <NSpin :show="loading">

    <div v-if="order" class="page">

      <header class="page-header page-header--detail">

        <div class="page-title-block">

          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>

          <h2>{{ order.order_no }}</h2>

          <NTag type="info">{{ SALES_ORDER_STATUS[order.status] ?? order.status }}</NTag>

          <EntityCapabilityTags entity-key="sales_orders" />

        </div>

        <NSpace :vertical="isMobile" class="page-actions">

          <NButton v-if="canEdit" @click="openEdit">编辑</NButton>

          <NPopconfirm v-if="canDelete" @positive-click="handleDelete">

            <template #trigger><NButton type="error" quaternary>删除</NButton></template>

            确认删除该销售订单？

          </NPopconfirm>

          <NButton

            v-for="action in actions"

            :key="action"

            :type="action === 'cancel' ? 'default' : 'primary'"

            :loading="acting"

            @click="doAction(action)"

          >

            {{ SALES_ORDER_ACTION_LABELS[action] ?? action }}

          </NButton>

          <NButton

            v-if="canCreateShipment"

            type="primary"

            ghost

            @click="router.push({ name: 'shipment-create', query: { sales_order_id: order.id } })"

          >

            创建发货

          </NButton>

          <NButton @click="router.push({ name: 'trace-graph', query: { id: order.correlation_id } })">全链路追溯</NButton>

        </NSpace>

      </header>



      <div class="glass-card section">

        <h3>基本信息</h3>

        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>

          <NDescriptionsItem label="客户">{{ order.customer?.name ?? '—' }}</NDescriptionsItem>

          <NDescriptionsItem label="金额">¥{{ order.total_amount.toFixed(2) }}</NDescriptionsItem>

          <NDescriptionsItem label="链路标识">{{ order.correlation_id }}</NDescriptionsItem>

          <NDescriptionsItem label="备注">{{ order.remark ?? '—' }}</NDescriptionsItem>

          <NDescriptionsItem label="创建时间">{{ order.created_at?.slice(0, 19) ?? '—' }}</NDescriptionsItem>

        </NDescriptions>

      </div>



      <div class="glass-card section mt-section">

        <h3>订单明细</h3>

        <NDataTable :columns="itemColumns" :data="order.items ?? []" :scroll-x="480" />

      </div>



      <ApprovalHistoryPanel

        :key="approvalReloadToken"

        entity-type="sales_order"

        :entity-id="order.id"

        class="mt-section"

      />



      <EntityLinkagePanel :correlation-id="order.correlation_id" :project-id="order.project_id" :batch-id="order.batch_id" class="mt-section" />



      <TraceTimelinePanel

        :key="traceReloadToken"

        :correlation-id="order.correlation_id"

        :highlight-entity-id="order.id"

        class="mt-section"

      />



      <NModal v-model:show="showEdit" preset="card" title="编辑销售订单" style="max-width: 640px">

        <NForm label-placement="top">

          <NFormItem label="备注"><NInput v-model:value="editForm.remark" type="textarea" :rows="2" /></NFormItem>

          <NFormItem label="订单明细">

            <NDynamicInput v-model:value="editForm.items" #="{ value }">

              <NSpace :vertical="isMobile" style="width: 100%">

                <NSelect v-model:value="value.product_id" :options="productOptions" placeholder="产品" filterable style="min-width: 180px; flex: 1" />

                <NInputNumber v-model:value="value.quantity" :min="1" placeholder="数量" />

                <NInputNumber v-model:value="value.unit_price" :min="0" placeholder="单价" />

              </NSpace>

            </NDynamicInput>

          </NFormItem>

        </NForm>

        <p class="text-total" style="margin-top: 8px">合计：¥{{ editTotal.toFixed(2) }}</p>

        <template #footer>

          <NButton @click="showEdit = false">取消</NButton>

          <NButton type="primary" :loading="acting" @click="saveEdit">保存</NButton>

        </template>

      </NModal>

    </div>

    <p v-else-if="!loading" class="meta">销售订单不存在或加载失败</p>

  </NSpin>

</template>

