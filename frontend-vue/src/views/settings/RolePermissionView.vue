<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NDescriptions,
  NDescriptionsItem,
  NTag,
  NButton,
  NSpace,
  NSpin,
  NDataTable,
  NPopconfirm,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { useWorkScope } from '@/composables/useWorkScope'
import { useScrollX } from '@/composables/useScrollX'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useHoverInfo } from '@/composables/useHoverInfo'

interface Permission {
  id: string
  name: string
  code: string
}

interface Role {
  id: string
  name: string
  code: string
  description?: string
  is_system: boolean
  permissions?: Permission[]
  created_at?: string
}

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isScoped, label: _scopeLabel } = useWorkScope()
void isScoped
void _scopeLabel

const {
  hoveredItem: hoveredPermission,
  cardStyle: permissionHoverCardStyle,
  isVisible: permissionHoverCardVisible,
  getRowProps: getPermissionRowProps,
  handleCardEnter: handlePermissionCardEnter,
  handleCardLeave: handlePermissionCardLeave,
} = useHoverInfo<Permission>({ cardClass: 'role-permission-hover-info' })

const loading = ref(true)
const role = ref<Role | null>(null)

const roleId = computed(() => route.params.id as string)

const permissionColumns = computed<DataTableColumns<Permission>>(() => [
  { title: '权限名称', key: 'name', width: 180 },
  { title: '权限编码', key: 'code', minWidth: 200, ellipsis: { tooltip: true } },
])

const permissionScrollX = useScrollX(permissionColumns as any)

async function load() {
  loading.value = true
  try {
    // TODO: 替换为实际 API 调用
    role.value = {
      id: roleId.value,
      name: '加载中...',
      code: '-',
      description: '',
      is_system: false,
      permissions: [],
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  try {
    message.success('删除成功')
    router.push({ name: 'settings' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div v-if="role" class="page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ role.name }}</h2>
        </div>
        <NSpace class="page-actions">
          <NButton @click="message.info('编辑功能开发中')">编辑</NButton>
          <NPopconfirm v-if="!role.is_system" @positive-click="handleDelete">
            <template #trigger>
              <NButton type="error">删除</NButton>
            </template>
            确认删除该角色？
          </NPopconfirm>
        </NSpace>
      </header>

      <div class="detail-grid">
        <div class="glass-card section">
          <h3>角色信息</h3>
          <NDescriptions :column="1" label-placement="left" bordered>
            <NDescriptionsItem label="角色ID">{{ role.id }}</NDescriptionsItem>
            <NDescriptionsItem label="角色名称">{{ role.name }}</NDescriptionsItem>
            <NDescriptionsItem label="角色编码">{{ role.code }}</NDescriptionsItem>
            <NDescriptionsItem label="系统角色">
              <NTag :type="role.is_system ? 'warning' : 'default'">
                {{ role.is_system ? '是' : '否' }}
              </NTag>
            </NDescriptionsItem>
            <NDescriptionsItem v-if="role.description" label="描述">
              {{ role.description }}
            </NDescriptionsItem>
          </NDescriptions>
        </div>

        <div class="glass-card section">
          <h3>权限列表</h3>
          <div class="table-scroll-area table-scroll--auto">
            <NDataTable
              v-if="role.permissions?.length"
              :columns="permissionColumns"
              :data="role.permissions"
              :scroll-x="permissionScrollX"
              :row-props="getPermissionRowProps"
              striped
            />
            <p v-else class="placeholder-body">暂无权限配置</p>
          </div>
        </div>
      </div>
    </div>
  </NSpin>

  <HoverInfoCard
    :visible="permissionHoverCardVisible && !!hoveredPermission"
    :style="permissionHoverCardStyle"
    class="role-permission-hover-info"
    @mouseenter="handlePermissionCardEnter"
    @mouseleave="handlePermissionCardLeave"
  >
    <template #header>
      <span class="hover-info-card__code">{{ hoveredPermission?.code }}</span>
    </template>
    <div class="hover-info-card__title">{{ hoveredPermission?.name }}</div>
    <div class="hover-info-card__grid" v-if="hoveredPermission">
      <div class="hover-info-card__full">
        <dt>权限ID</dt>
        <dd>{{ hoveredPermission.id }}</dd>
      </div>
    </div>
  </HoverInfoCard>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
