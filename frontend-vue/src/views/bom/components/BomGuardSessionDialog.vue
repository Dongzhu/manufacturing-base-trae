<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  NModal, NSpace, NButton, NSelect, NInput, NText, NDivider, NAlert,
  useMessage,
} from 'naive-ui'
import { useBomGuardStore } from '@/stores/bomGuardStore'
import type { BomScope } from '@/types/bom-guard'

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ 'update:show': [boolean]; 'opened': [string] }>()

const store = useBomGuardStore()
const message = useMessage()

const scope = ref<BomScope>('product')
const bomId = ref<string>('')
const remark = ref<string>('')

const scopeOptions = [
  { label: '项目级 BOM', value: 'project' },
  { label: '批次级 BOM', value: 'batch' },
  { label: '产品级 BOM', value: 'product' },
]

watch(() => props.show, (v) => {
  if (v) {
    scope.value = 'product'
    bomId.value = ''
    remark.value = ''
  }
})

async function handleOpen() {
  if (!bomId.value) {
    message.warning('请填写 BOM ID')
    return
  }
  try {
    const sess = await store.openSession(bomId.value, scope.value)
    message.success('沙箱已开启: ' + sess.id.slice(0, 8))
    emit('opened', sess.id)
    emit('update:show', false)
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '打开沙箱失败')
  }
}
</script>

<template>
  <NModal :show="show" @update:show="(v) => emit('update:show', v)" preset="card" style="width: 520px" :mask-closable="false">
    <template #header>
      <span class="dialog-title">🛡️ 开启 BOM 安全沙箱</span>
    </template>
    <NAlert type="info" :show-icon="true" style="margin-bottom: 12px">
      所有编辑操作将先在沙箱中累积,经过校验、备份、审核、测试库验证后才写入主库。
    </NAlert>
    <NSpace vertical :size="12">
      <div>
        <NText depth="3">BOM 作用域</NText>
        <NSelect v-model:value="scope" :options="scopeOptions" style="margin-top: 4px" />
      </div>
      <div>
        <NText depth="3">BOM ID</NText>
        <NInput v-model:value="bomId" placeholder="例如: b0c1a2d3-..." style="margin-top: 4px" />
      </div>
      <div>
        <NText depth="3">备注 (可选)</NText>
        <NInput v-model:value="remark" type="textarea" :rows="2" placeholder="说明本次编辑目的" style="margin-top: 4px" />
      </div>
    </NSpace>
    <NDivider />
    <NSpace justify="end">
      <NButton @click="emit('update:show', false)">取消</NButton>
      <NButton type="primary" :loading="store.loading" @click="handleOpen">开启沙箱</NButton>
    </NSpace>
  </NModal>
</template>

<style scoped>
.dialog-title { font-size: 16px; font-weight: 600; }
</style>
