<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NTag, NSpace, NModal, NSelect, useMessage, type DataTableColumns,
} from 'naive-ui'
import { listUsers, type UserListItem } from '@/api/auth'
import { listRoles, updateUserRoles, type RoleItem } from '@/api/rbac'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useListTable } from '@/composables/useListTable'
import { formatRole } from '@/config/displayLabels'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const message = useMessage()
const auth = useAuthStore()
const { permissions: myPerms } = useEntityPermission()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<UserListItem>({ cardClass: 'user-hover-info' })

const saving = ref(false)
const roles = ref<RoleItem[]>([])
const showRoles = ref(false)
const editingUser = ref<UserListItem | null>(null)
const selectedRoles = ref<string[]>([])

const canManage = computed(() =>
  auth.user?.roles.includes('admin') || myPerms.value.includes('system:admin'),
)

const roleOptions = computed(() =>
  roles.value.map((r) => ({ label: `${r.name}（${r.code}）`, value: r.code })),
)

const {
  loading, data,
  checkedRowKeys, hasSelection, selectedCount,
  load, handleCheck, getRowKey,
} = useListTable<UserListItem>(
  async () => {
    const res = await listUsers()
    const items = res ?? []
    return { items, total: items.length }
  },
)

const columns = computed<DataTableColumns<UserListItem>>(() => [
  { type: 'selection' },
  { title: '用户名', key: 'username', width: 120 },
  { title: '显示名', key: 'display_name', width: 140 },
  { title: '邮箱', key: 'email', minWidth: 180, ellipsis: { tooltip: true } },
  {
    title: '角色',
    key: 'roles',
    width: 160,
    render: (row) =>
      h('span', row.roles.map((r) => formatRole(r)).join('、') || '—'),
  },
  {
    title: '状态',
    key: 'is_active',
    width: 90,
    render: (row) =>
      h(NTag, { type: row.is_active ? 'success' : 'default' }, () => (row.is_active ? '启用' : '禁用')),
  },
  {
    title: '最近登录',
    key: 'last_login_at',
    width: 170,
    render: (row) => row.last_login_at?.slice(0, 19) ?? '—',
  },
  ...(canManage.value
    ? [{
        title: '操作',
        key: 'actions',
        width: 120,
        render: (row: UserListItem) =>
          h(TableActions, {
            row,
            actions: [
              {
                key: 'roles',
                label: '分配角色',
                type: 'primary',
                handler: (r: UserListItem) => openRoles(r),
              },
            ],
          }),
      }]
    : []),
])

const userScrollX = useScrollX(columns)

async function loadRoles() {
  if (!canManage.value) return
  try {
    roles.value = await listRoles()
  } catch {
    roles.value = []
  }
}

function openRoles(user: UserListItem) {
  editingUser.value = user
  selectedRoles.value = [...user.roles]
  showRoles.value = true
}

async function saveRoles() {
  if (!editingUser.value) return
  saving.value = true
  try {
    const res = await updateUserRoles(editingUser.value.id, selectedRoles.value)
    const idx = data.value.findIndex((u) => u.id === res.user.id)
    if (idx >= 0) data.value[idx] = res.user
    showRoles.value = false
    if (res.session_refresh_needed) {
      message.info('已更新，该用户下次访问时将提示重新登录以生效')
    } else {
      message.success('用户角色已更新')
    }
    if (editingUser.value.id === auth.user?.id) {
      await auth.refreshUser()
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await Promise.all([load(), loadRoles()])
})
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <NButton quaternary class="page-back" @click="router.push({ name: 'settings' })">← 返回设置</NButton>
        <h2>👥 用户列表</h2>
        <p class="subtitle">查看系统账号，管理员可分配角色</p>
      </div>
      <NSpace class="page-actions">
        <NButton quaternary @click="() => load()">刷新</NButton>
      </NSpace>
    </header>

    <div v-if="hasSelection" class="batch-toolbar" style="display:flex;align-items:center;gap:12px;padding:8px 16px;margin-bottom:12px;background:rgba(22,93,255,0.06);border-radius:8px">
      <span style="color:var(--text-color-2);font-size:14px">已选 {{ selectedCount }} 项</span>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无用户" description="系统中尚未配置用户账号" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="userScrollX"
        :checked-row-keys="checkedRowKeys"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        :row-props="getRowProps"
        :pagination="false"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="user-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.username }}</span>
        <NTag :type="hoveredRow?.is_active ? 'success' : 'default'" size="small" style="margin-left: 8px">
          {{ hoveredRow?.is_active ? '启用' : '禁用' }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.display_name }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div v-if="hoveredRow.roles?.length">
          <dt>角色</dt>
          <dd>{{ hoveredRow.roles.map(r => formatRole(r)).join('、') }}</dd>
        </div>
        <div v-if="hoveredRow.email">
          <dt>邮箱</dt>
          <dd>{{ hoveredRow.email }}</dd>
        </div>
        <div v-if="hoveredRow.last_login_at">
          <dt>最近登录</dt>
          <dd>{{ hoveredRow.last_login_at?.slice(0, 19) }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showRoles" preset="card" title="分配角色" style="max-width: 420px">
      <p v-if="editingUser" class="modal-user">用户：{{ editingUser.display_name }}（{{ editingUser.username }}）</p>
      <NSelect v-model:value="selectedRoles" :options="roleOptions" multiple placeholder="选择角色" />
      <NButton type="primary" block :loading="saving" style="margin-top: 16px" @click="saveRoles">保存</NButton>
    </NModal>
  </div>
</template>

<style scoped>
.modal-user {
  margin: 0 0 12px;
  color: var(--text-secondary);
}
</style>
