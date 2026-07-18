<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import {
  NCard, NDataTable, NSpace, NButton, NTag, NInput, NModal, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { useBomGuardStore } from '@/stores/bomGuardStore'
import type { BOMGuardSnapshot } from '@/types/bom-guard'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'

const props = defineProps<{ bomId: string }>()
const store = useBomGuardStore()
const message = useMessage()

const {
  hoveredItem: hoveredSnapshot,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<BOMGuardSnapshot>({ cardClass: 'bom-snapshot-hover-info' })

const showRollbackDialog = ref(false)
const rollbackSnapshotId = ref<string>('')
const rollbackReason = ref<string>('')
const rollbackPassword = ref<string>('')

const columns: DataTableColumns<BOMGuardSnapshot> = [
  { title: 'ID', key: 'id', width: 110, render: (r) => r.id.slice(0, 8) + '…' },
  { title: '表名', key: 'table_name', width: 160 },
  { title: '行数', key: 'row_count', width: 70 },
  {
    title: 'Hash',
    key: 'payload_hash',
    width: 100,
    render: (r) => h(NTag, { size: 'small', type: 'default' }, () => r.payload_hash.slice(0, 8) + '…'),
  },
  { title: '创建时间', key: 'created_at', width: 160, render: (r) => new Date(r.created_at).toLocaleString('zh-CN') },
  { title: '过期时间', key: 'expire_at', width: 160, render: (r) => new Date(r.expire_at).toLocaleString('zh-CN') },
  {
    title: '状态',
    key: 'consumed_at',
    width: 80,
    render: (r) => r.consumed_at
      ? h(NTag, { size: 'small', type: 'default' }, () => '已消费')
      : h(NTag, { size: 'small', type: 'success' }, () => '可用'),
  },
  {
    title: '操作',
    key: 'action',
    width: 100,
    render: (r) => h(NButton, {
      size: 'tiny',
      type: 'error',
      ghost: true,
      disabled: !!r.consumed_at,
      onClick: () => openRollback(r.id),
    }, () => '回滚至此'),
  },
]

const snapshotScrollX = useScrollX(columns, { fixedRightPadding: 48, minWidth: 900 })

function openRollback(snapshotId: string) {
  rollbackSnapshotId.value = snapshotId
  rollbackReason.value = ''
  rollbackPassword.value = ''
  showRollbackDialog.value = true
}

async function handleRollback() {
  if (rollbackPassword.value.length < 4) {
    message.warning('请输入回滚操作密码 (≥4 位)')
    return
  }
  if (!rollbackReason.value.trim()) {
    message.warning('请填写回滚原因')
    return
  }
  try {
    await store.rollbackToSnapshot(rollbackSnapshotId.value, `[手动] ${rollbackReason.value}`)
    message.success('回滚成功')
    showRollbackDialog.value = false
    await store.loadSnapshots(props.bomId)
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '回滚失败')
  }
}

onMounted(() => store.loadSnapshots(props.bomId))
</script>

<template>
  <NCard title="📦 操作前快照" size="small" :bordered="true">
    <template #header-extra>
      <NButton size="small" @click="store.loadSnapshots(bomId)">刷新</NButton>
    </template>
    <NDataTable
      :columns="columns"
      :data="store.snapshots"
      :bordered="false"
      size="small"
      :max-height="380"
      :row-key="(r) => r.id"
      :row-props="getRowProps"
      :scroll-x="snapshotScrollX"
    />
  </NCard>

  <HoverInfoCard
    :visible="hoverCardVisible && !!hoveredSnapshot"
    :style="hoverCardStyle"
    class="bom-snapshot-hover-info"
    @mouseenter="handleCardEnter"
    @mouseleave="handleCardLeave"
  >
    <template #header>
      <span class="hover-info-card__code">{{ hoveredSnapshot?.id }}</span>
      <NTag size="small" :bordered="false" :type="hoveredSnapshot?.consumed_at ? 'default' : 'success'">
        {{ hoveredSnapshot?.consumed_at ? '已消费' : '可用' }}
      </NTag>
    </template>
    <div class="hover-info-card__grid" v-if="hoveredSnapshot">
      <div>
        <dt>表名</dt>
        <dd>{{ hoveredSnapshot.table_name }}</dd>
      </div>
      <div>
        <dt>行数</dt>
        <dd>{{ hoveredSnapshot.row_count }}</dd>
      </div>
      <div>
        <dt>Payload Hash</dt>
        <dd class="hover-info-card__code">{{ hoveredSnapshot.payload_hash }}</dd>
      </div>
      <div>
        <dt>创建时间</dt>
        <dd>{{ new Date(hoveredSnapshot.created_at).toLocaleString('zh-CN') }}</dd>
      </div>
      <div>
        <dt>过期时间</dt>
        <dd>{{ new Date(hoveredSnapshot.expire_at).toLocaleString('zh-CN') }}</dd>
      </div>
      <div v-if="hoveredSnapshot.consumed_at">
        <dt>消费时间</dt>
        <dd>{{ new Date(hoveredSnapshot.consumed_at).toLocaleString('zh-CN') }}</dd>
      </div>
    </div>
  </HoverInfoCard>

  <NModal
    v-model:show="showRollbackDialog"
    preset="card"
    title="回滚至指定快照"
    style="width: 460px"
  >
    <NSpace vertical :size="12">
      <div>
        快照 ID: <code>{{ rollbackSnapshotId.slice(0, 12) }}…</code>
      </div>
      <NInput v-model:value="rollbackReason" type="textarea" :rows="2" placeholder="回滚原因 (必填)" />
      <NInput v-model:value="rollbackPassword" type="password" placeholder="操作密码 (≥4 位)" show-password-on="click" />
    </NSpace>
    <template #footer>
      <NSpace justify="end">
        <NButton @click="showRollbackDialog = false">取消</NButton>
        <NButton type="error" :loading="store.loading" @click="handleRollback">确认回滚</NButton>
      </NSpace>
    </template>
  </NModal>
</template>
