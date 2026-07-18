<template>
  <NModal
    :show="visible"
    preset="dialog"
    title="BOM 已被他人修改"
    style="max-width: 720px"
    @update:show="handleClose"
  >
    <NAlert type="warning" :show-icon="true" :bordered="false" style="margin-bottom: 12px">
      <template #header>检测到并发修改</template>
      当前服务端版本 <strong>v{{ serverVersion }}</strong>，
      你的本地版本 <strong>v{{ yourVersion }}</strong>。
      请选择如何处理本次冲突。
    </NAlert>

    <NCollapse v-if="diffItems.length > 0 || diffFields.length > 0" :default-expanded-names="['items']" style="margin-bottom: 16px">
      <NCollapseItem v-if="diffItems.length > 0" name="items" :title="`物料项差异（${diffItems.length} 条）`">
        <div class="table-scroll table-scroll--auto">
          <NDataTable
            :columns="itemColumns"
            :data="diffItems"
            :bordered="false"
            :single-line="false"
            :scroll-x="itemScrollX"
            size="small"
            :max-height="240"
          />
        </div>
      </NCollapseItem>
      <NCollapseItem v-if="diffFields.length > 0" name="fields" :title="`字段差异（${diffFields.length} 条）`">
        <div class="table-scroll table-scroll--auto">
          <NDataTable
            :columns="fieldColumns"
            :data="diffFields"
            :bordered="false"
            :single-line="false"
            :scroll-x="fieldScrollX"
            size="small"
            :max-height="180"
          />
        </div>
      </NCollapseItem>
    </NCollapse>
    <NEmpty v-else description="无字段级差异，仅版本号变化" />

    <NRadioGroup v-model:value="choice" style="margin-top: 8px">
      <NSpace vertical :size="8">
        <NRadio value="force">
          <NText strong>强制覆盖</NText>
          <div class="choice-desc">保留我的本地修改并强制写入（系统会 bump lock_version，可能覆盖他人修改）</div>
        </NRadio>
        <NRadio value="reload">
          <NText strong>重新加载</NText>
          <div class="choice-desc">放弃本地修改，从服务端拉取最新版本</div>
        </NRadio>
        <NRadio value="discard">
          <NText strong>放弃修改</NText>
          <div class="choice-desc">关闭弹窗，保留本地草稿，下次保存时再次检测</div>
        </NRadio>
      </NSpace>
    </NRadioGroup>

    <template #action>
      <NSpace justify="end">
        <NButton @click="handleClose">取消</NButton>
        <NButton type="primary" :loading="applying" @click="handleConfirm">应用选择</NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal, NAlert, NCollapse, NCollapseItem, NDataTable, NRadioGroup, NRadio, NSpace, NButton, NText, NEmpty, type DataTableColumns } from 'naive-ui'
import { useScrollX } from '@/composables/useScrollX'

const props = defineProps<{
  visible: boolean
  conflict?: any
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'resolve', choice: 'force' | 'reload' | 'discard'): void
}>()

const choice = ref<'force' | 'reload' | 'discard'>('reload')
const applying = ref(false)

const serverVersion = computed(() => props.conflict?.current_version ?? '?')
const yourVersion = computed(() => props.conflict?.your_version ?? '?')

const diffFields = computed(() => props.conflict?.fields || [])
const diffItems = computed(() => props.conflict?.items || [])

const fieldColumns: DataTableColumns<any> = [
  { title: '字段', key: 'field', width: 140 },
  { title: '你的值', key: 'old', minWidth: 160 },
  { title: '当前值', key: 'new', minWidth: 160 },
]

const itemColumns: DataTableColumns<any> = [
  { title: '物料行', key: 'item_id', width: 140 },
  {
    title: '差异字段',
    key: 'fields',
    minWidth: 240,
    render(row: any) {
      if (!row.fields || row.fields.length === 0) return '-'
      return row.fields.map((f: any) => `${f.field}: ${f.old} → ${f.new}`).join('; ')
    },
  },
]

const fieldScrollX = useScrollX(fieldColumns, { minWidth: 540 })
const itemScrollX = useScrollX(itemColumns, { minWidth: 460 })

watch(() => props.visible, (v) => {
  if (v) {
    choice.value = 'reload'
    applying.value = false
  }
})

function handleClose() {
  emit('close')
}

function handleConfirm() {
  applying.value = true
  emit('resolve', choice.value)
}
</script>

<style scoped>
.choice-desc {
  font-size: 12px;
  color: var(--text-secondary, #888);
  margin-top: 2px;
  margin-left: 24px;
  line-height: 1.5;
}
</style>
