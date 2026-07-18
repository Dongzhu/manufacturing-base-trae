<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NPopconfirm, NSpin, NDataTable, useMessage, type DataTableColumns } from 'naive-ui'
import { getSalesOrder, deleteSalesOrder, SALES_ORDER_STATUS, type SalesOrder, type SalesOrderItem } from '@/api/logistics'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { formatLinkCode } from '@/config/displayLabels'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const acting = ref(false)
const order = ref<SalesOrder | null>(null)

const orderId = computed(() => route.params.id as string)

const itemColumns: DataTableColumns<SalesOrderItem> = [
  { title: '产品', key: 'product', render: (row) => row.product?.name ?? row.product_id },
  { title: '数量', key: 'quantity', width: 80 },
  { title: '单价', key: 'unit_price', width: 100, render: (r) => `¥${r.unit_price}` },
  { title: '金额', key: 'amount', width: 100, render: (r) => `¥${r.amount.toFixed(2)}` },
]

async function load() {
  loading.value = true
  try {
    const res = await getSalesOrder(orderId.value)
    order.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  acting.value = true
  try {
    await deleteSalesOrder(orderId.value)
    message.success('已删除')
    router.push({ name: 'sales-orders' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  } finally {
    acting.value = false
  }
}

onMounted(load)

const itemScrollX = useScrollX(itemColumns, { minWidth: 480 })

const {
  hoveredItem: hoveredOrderItem,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<SalesOrderItem>({ cardClass: 'sales-order-item-hover-info' })
</script>

<template>
  <NSpin :show="loading">
    <div v-if="order" class="page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ order.order_no }}</h2>
          <NTag :type="order.status === 'closed' ? 'success' : order.status === 'cancelled' ? 'error' : 'default'">
            {{ SALES_ORDER_STATUS[order.status] ?? order.status }}
          </NTag>
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton @click="router.push({ name: 'sales-orders' })">返回列表</NButton>
          <NButton @click="router.push({ name: 'sales-orders-create' })">新建销售订单</NButton>
          <NPopconfirm v-if="order.status === 'draft'" @positive-click="handleDelete">
            <template #trigger>
              <NButton quaternary type="error" :loading="acting">删除</NButton>
            </template>
            确认删除该销售订单？
          </NPopconfirm>
        </NSpace>
      </header>

      <div class="glass-card section">
        <h3>基本信息</h3>
        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
          <NDescriptionsItem label="订单号">{{ order.order_no }}</NDescriptionsItem>
          <NDescriptionsItem label="客户">{{ order.customer?.name ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">{{ SALES_ORDER_STATUS[order.status] ?? order.status }}</NDescriptionsItem>
          <NDescriptionsItem label="金额">¥{{ order.total_amount.toFixed(2) }}</NDescriptionsItem>
          <NDescriptionsItem label="创建时间">{{ order.created_at?.slice(0, 19) }}</NDescriptionsItem>
          <NDescriptionsItem label="链路标识">{{ formatLinkCode(order.correlation_id) }}</NDescriptionsItem>
          <NDescriptionsItem v-if="order.remark" label="备注">{{ order.remark }}</NDescriptionsItem>
        </NDescriptions>
      </div>

      <div class="glass-card section mt-section">
        <h3>订单明细</h3>
        <div class="table-scroll-area table-scroll--auto">
          <NDataTable
            v-if="order.items?.length"
            :columns="itemColumns"
            :data="order.items"
            :scroll-x="itemScrollX"
            :row-props="getRowProps"
            striped
          />
        </div>
      </div>

      <HoverInfoCard
        :visible="hoverCardVisible && !!hoveredOrderItem"
        :style="hoverCardStyle"
        class="sales-order-item-hover-info"
        @mouseenter="handleCardEnter"
        @mouseleave="handleCardLeave"
      >
        <template #header>
          <span class="hover-info-card__code">{{ hoveredOrderItem?.product?.code ?? hoveredOrderItem?.product_id }}</span>
        </template>
        <div class="hover-info-card__title">{{ hoveredOrderItem?.product?.name ?? '—' }}</div>
        <div class="hover-info-card__grid" v-if="hoveredOrderItem">
          <div>
            <dt>数量</dt>
            <dd>{{ hoveredOrderItem.quantity }}</dd>
          </div>
          <div>
            <dt>单价</dt>
            <dd>¥{{ hoveredOrderItem.unit_price }}</dd>
          </div>
          <div class="hover-info-card__full">
            <dt>金额</dt>
            <dd>¥{{ hoveredOrderItem.amount.toFixed(2) }}</dd>
          </div>
        </div>
      </HoverInfoCard>
    </div>
  </NSpin>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
