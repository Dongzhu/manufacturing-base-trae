<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NForm, NFormItem, NSelect, NInput, NInputNumber, NButton, NSteps, NStep, NSpace, NDynamicInput, useMessage,
} from 'naive-ui'
import { listSuppliers, listMaterials, createOrder } from '@/api/purchase'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope } from '@/composables/useWorkScope'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams, ctx } = useWorkScope()

const step = ref(1)
const loading = ref(false)
const supplierOptions = ref<{ label: string; value: string }[]>([])
const materialOptions = ref<{ label: string; value: string }[]>([])

const form = ref({
  supplier_id: null as string | null,
  remark: '',
  items: [{ material_id: null as string | null, quantity: 1, unit_price: 0, lot_no: '' }],
})

const totalAmount = computed(() =>
  form.value.items.reduce((sum, it) => sum + (it.quantity || 0) * (it.unit_price || 0), 0),
)

onMounted(async () => {
  try {
    const [sup, mat] = await Promise.all([
      listSuppliers({ page: 1, page_size: 100 }),
      listMaterials({ page: 1, page_size: 100 }),
    ])
    supplierOptions.value = sup.items.map((s) => ({ label: `${s.code} - ${s.name}`, value: s.id }))
    materialOptions.value = mat.items.map((m) => ({ label: `${m.code} - ${m.name}`, value: m.id }))
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载基础数据失败')
  }
})

async function submit() {
  if (!form.value.supplier_id) {
    message.warning('请选择供应商')
    return
  }
  const items = form.value.items.filter((it) => it.material_id && it.quantity > 0)
  if (items.length === 0) {
    message.warning('请添加至少一条明细')
    return
  }
  loading.value = true
  try {
    const res = await createOrder({
      supplier_id: form.value.supplier_id,
      remark: form.value.remark,
      ...scopeParams.value,
      items: items.map((it) => ({
        material_id: it.material_id!,
        quantity: it.quantity,
        unit_price: it.unit_price,
        lot_no: it.lot_no || undefined,
      })),
    })
    message.success('采购单创建成功')
    router.push({ name: 'purchase-order-detail', params: { id: res.id } })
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
        <h2>新建采购单</h2>
        <p class="subtitle">选择供应商、填写明细并提交审批</p>
      </div>
    </header>

    <NSteps :current="step" :vertical="isMobile" style="margin-bottom: 24px">
      <NStep title="选择供应商" />
      <NStep title="填写明细" />
      <NStep title="确认提交" />
    </NSteps>

    <div class="glass-card form-card">
      <NForm label-placement="top">
        <template v-if="step === 1">
          <NFormItem label="供应商" required>
            <NSelect
              v-model:value="form.supplier_id"
              :options="supplierOptions"
              placeholder="选择供应商"
              filterable
            />
          </NFormItem>
          <NFormItem label="备注">
            <NInput v-model:value="form.remark" type="textarea" placeholder="可选" :rows="2" />
          </NFormItem>
        </template>

        <template v-if="step === 2">
          <NDynamicInput v-model:value="form.items" #="{ value }">
            <NSpace :vertical="isMobile" style="width: 100%">
              <NSelect
                v-model:value="value.material_id"
                :options="materialOptions"
                placeholder="物料"
                filterable
                style="min-width: 200px; flex: 1"
              />
              <NInputNumber v-model:value="value.quantity" :min="0.001" placeholder="数量" />
              <NInputNumber v-model:value="value.unit_price" :min="0" placeholder="单价" />
            </NSpace>
          </NDynamicInput>
          <p class="total text-total">合计：¥{{ totalAmount.toFixed(2) }}</p>
        </template>

        <template v-if="step === 3">
          <p>供应商：{{ supplierOptions.find((o) => o.value === form.supplier_id)?.label }}</p>
          <p>明细行数：{{ form.items.length }}</p>
          <p class="total text-total">合计金额：¥{{ totalAmount.toFixed(2) }}</p>
        </template>
      </NForm>

      <NSpace justify="end" class="modal-footer-actions">
        <NButton v-if="step > 1" @click="step--">上一步</NButton>
        <NButton v-if="step < 3" type="primary" @click="step++">下一步</NButton>
        <NButton v-if="step === 3" type="primary" :loading="loading" @click="submit">创建订单</NButton>
      </NSpace>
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
