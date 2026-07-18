<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NSpin, NDataTable, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { getBOM, deleteBOM, type BOM, type BOMItem } from '@/api/production'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { formatLinkCode, formatUnit } from '@/config/displayLabels'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const bom = ref<BOM | null>(null)

const bomId = computed(() => route.params.id as string)

async function load() {
  loading.value = true
  try {
    const res = await getBOM(bomId.value)
    bom.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  try {
    await deleteBOM(bomId.value)
    message.success('已删除')
    router.push({ name: 'production-boms' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)

const bomItemColumns: DataTableColumns<BOMItem> = [
  {
    title: '物料编码',
    key: 'material_code',
    minWidth: 120,
    render: (row: BOMItem) => row.material?.code ?? row.material_id?.slice(0, 8) ?? '—',
  },
  {
    title: '物料名称',
    key: 'material_name',
    minWidth: 140,
    render: (row: BOMItem) => row.material?.name ?? '—',
  },
  { title: '用量', key: 'quantity', width: 100 },
  {
    title: '单位',
    key: 'unit',
    width: 80,
    render: (row: BOMItem) => formatUnit(row.unit ?? row.material?.unit ?? '件'),
  },
]
const bomItemScrollX = useScrollX(bomItemColumns, { minWidth: 440 })

const {
  hoveredItem: hoveredBomItem,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<BOMItem>({ cardClass: 'bom-item-hover-info' })
</script>

<template>
  <NSpin :show="loading">
    <div v-if="bom" class="page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ bom.version }}</h2>
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton @click="message.info('编辑功能开发中')">编辑</NButton>
          <NPopconfirm @positive-click="handleDelete">
            <template #trigger>
              <NButton type="error">删除</NButton>
            </template>
            确认删除该BOM？
          </NPopconfirm>
        </NSpace>
      </header>

      <div class="glass-card section">
        <h3>基本信息</h3>
        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
          <NDescriptionsItem label="BOM 编号">{{ (bom as any).bom_no ?? '—' }}</NDescriptionsItem>
          <NDescriptionsItem label="BOM 编码">{{ formatLinkCode(bom.id) }}</NDescriptionsItem>
          <NDescriptionsItem label="产品编码">{{ formatLinkCode(bom.product_id) }}</NDescriptionsItem>
          <NDescriptionsItem label="版本">{{ bom.version }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">
            <NTag :type="bom.is_active ? 'success' : 'default'">
              {{ bom.is_active ? '启用' : '停用' }}
            </NTag>
          </NDescriptionsItem>
          <NDescriptionsItem v-if="bom.remark" label="备注" :span="2">{{ bom.remark }}</NDescriptionsItem>
        </NDescriptions>
      </div>

      <div class="glass-card section mt-section">
        <h3>物料清单</h3>
        <div class="table-scroll-area table-scroll--auto">
          <NDataTable
            v-if="bom.items?.length"
            :columns="bomItemColumns"
            :data="bom.items"
            :scroll-x="bomItemScrollX"
            :row-props="getRowProps"
            striped
          />
        </div>
      </div>

      <HoverInfoCard
        :visible="hoverCardVisible && !!hoveredBomItem"
        :style="hoverCardStyle"
        class="bom-item-hover-info"
        @mouseenter="handleCardEnter"
        @mouseleave="handleCardLeave"
      >
        <template #header>
          <span class="hover-info-card__code">{{ hoveredBomItem?.material?.code ?? hoveredBomItem?.material_id }}</span>
          <NTag v-if="hoveredBomItem?.is_key_part" size="small" type="warning" :bordered="false">关键件</NTag>
        </template>
        <div class="hover-info-card__title">{{ hoveredBomItem?.material?.name ?? '—' }}</div>
        <div class="hover-info-card__grid" v-if="hoveredBomItem">
          <div>
            <dt>用量</dt>
            <dd>{{ hoveredBomItem.quantity }}</dd>
          </div>
          <div>
            <dt>单位</dt>
            <dd>{{ formatUnit(hoveredBomItem.unit ?? hoveredBomItem.material?.unit ?? '件') }}</dd>
          </div>
          <div v-if="hoveredBomItem.material?.spec">
            <dt>规格</dt>
            <dd :title="hoveredBomItem.material.spec">{{ hoveredBomItem.material.spec }}</dd>
          </div>
          <div v-if="hoveredBomItem.scrap_rate">
            <dt>损耗率</dt>
            <dd>{{ (hoveredBomItem.scrap_rate * 100).toFixed(1) }}%</dd>
          </div>
          <div v-if="hoveredBomItem.position_no" class="hover-info-card__full">
            <dt>位号</dt>
            <dd>{{ hoveredBomItem.position_no }}</dd>
          </div>
          <div v-if="hoveredBomItem.remark" class="hover-info-card__full">
            <dt>备注</dt>
            <dd>{{ hoveredBomItem.remark }}</dd>
          </div>
        </div>
      </HoverInfoCard>
    </div>
  </NSpin>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
