<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NForm, NFormItem, NInput, NInputNumber, NSelect, NButton, NSpace, useMessage,
} from 'naive-ui'
import { createBatch, listProjects } from '@/api/project'
import { FLOW_LINES, STAGES_CHRONOLOGICAL, type FlowLineId, type ProcessStageKey } from '@/config/processFlow'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const loading = ref(false)

const form = ref({
  project_id: (route.query.project_id as string) ?? '',
  lot_no: '',
  material_name: '',
  quantity: 1,
  unit: 'pcs',
  flow_line_id: 'standard' as FlowLineId,
  current_stage: 'procurement' as ProcessStageKey,
  remark: '',
})

const projectOptions = ref<{ label: string; value: string }[]>([])
const flowOptions = FLOW_LINES.map((f) => ({ label: f.name, value: f.id }))
const stageOptions = STAGES_CHRONOLOGICAL.map((s) => ({ label: s.label, value: s.key }))

onMounted(async () => {
  try {
    const list = await listProjects({ page_size: 50 })
    projectOptions.value = list.items.map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id }))
    if (!form.value.project_id && projectOptions.value[0]) {
      form.value.project_id = projectOptions.value[0].value
    }
  } catch { /* ignore */ }
})

async function submit() {
  if (!form.value.project_id || !form.value.lot_no || !form.value.material_name) {
    message.warning('请填写必填项')
    return
  }
  loading.value = true
  try {
    const res = await createBatch(form.value)
    message.success('批次已创建')
    router.push({ name: 'batch-detail', params: { id: res.id } })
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
        <h2>新建货物批次</h2>
        <p class="subtitle">批次创建时自动生成链路标识，后续采购/生产/质检单据将挂载此标识</p>
      </div>
    </header>

    <div class="glass-card form-card form-card--narrow">
      <NForm label-placement="top" :disabled="loading">
        <NFormItem label="所属项目" required>
          <NSelect v-model:value="form.project_id" :options="projectOptions" filterable />
        </NFormItem>
        <NFormItem label="批次号" required>
          <NInput v-model:value="form.lot_no" placeholder="如 PC-2026-0001" />
        </NFormItem>
        <NFormItem label="物料/成品名称" required>
          <NInput v-model:value="form.material_name" />
        </NFormItem>
        <NFormItem label="数量">
          <NInputNumber v-model:value="form.quantity" :min="0.001" style="width: 100%" />
        </NFormItem>
        <NFormItem label="工序主线（可覆盖项目默认）">
          <NSelect v-model:value="form.flow_line_id" :options="flowOptions" />
        </NFormItem>
        <NFormItem label="起始工序">
          <NSelect v-model:value="form.current_stage" :options="stageOptions" />
        </NFormItem>
        <NFormItem label="备注">
          <NInput v-model:value="form.remark" type="textarea" :rows="2" />
        </NFormItem>
        <NSpace>
          <NButton type="primary" :loading="loading" @click="submit">创建</NButton>
          <NButton @click="router.back()">取消</NButton>
        </NSpace>
      </NForm>
    </div>
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
