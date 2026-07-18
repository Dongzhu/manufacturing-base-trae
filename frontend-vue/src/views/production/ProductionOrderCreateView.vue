<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { NForm, NFormItem, NSelect, NInputNumber, NInput, NButton, useMessage } from 'naive-ui'
import { listProducts, listBOMs, createProductionOrder } from '@/api/production'
import { useWorkScope } from '@/composables/useWorkScope'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'

const router = useRouter()
const message = useMessage()
const { scopeParams, ctx } = useWorkScope()
const loading = ref(false)
const productOptions = ref<{ label: string; value: string }[]>([])
const bomOptions = ref<{ label: string; value: string }[]>([])
const form = ref({ product_id: null as string | null, bom_id: null as string | null, planned_qty: 1, remark: '' })

onMounted(async () => {
  const res = await listProducts({ page: 1, page_size: 100 })
  productOptions.value = res.items.map((p) => ({ label: `${p.code} - ${p.name}`, value: p.id }))
})

async function onProductChange(id: string) {
  form.value.bom_id = null
  bomOptions.value = []
  if (!id) return
  const res = await listBOMs(id)
  bomOptions.value = res.filter((b) => b.is_active).map((b) => ({ label: `物料清单 v${b.version}`, value: b.id }))
  if (bomOptions.value.length) form.value.bom_id = bomOptions.value[0].value
}

async function submit() {
  if (!form.value.product_id) return message.warning('请选择产品')
  loading.value = true
  try {
    const res = await createProductionOrder({
      product_id: form.value.product_id,
      bom_id: form.value.bom_id ?? undefined,
      planned_qty: form.value.planned_qty,
      remark: form.value.remark,
      ...scopeParams.value,
    })
    message.success('工单创建成功')
    router.push({ name: 'production-order-detail', params: { id: res.id } })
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
        <h2>新建生产工单</h2>
        <p class="subtitle">选择产品与物料清单，下达制造任务</p>
      </div>
    </header>
    <div class="glass-card form-card form-card--narrow">
      <NForm label-placement="top">
        <NFormItem label="产品" required>
          <NSelect v-model:value="form.product_id" :options="productOptions" filterable @update:value="onProductChange" />
        </NFormItem>
        <NFormItem label="物料清单">
          <NSelect v-model:value="form.bom_id" :options="bomOptions" clearable />
        </NFormItem>
        <NFormItem label="计划数量" required>
          <NInputNumber v-model:value="form.planned_qty" :min="1" style="width: 100%" />
        </NFormItem>
        <NFormItem label="备注">
          <NInput v-model:value="form.remark" type="textarea" :rows="2" />
        </NFormItem>
        <NButton type="primary" :loading="loading" @click="submit">创建</NButton>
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
