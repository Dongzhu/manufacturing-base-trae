<script setup lang="ts">
import { computed, h } from 'vue'
import { NCard, NGrid, NGi, NButton, NSpace, NDescriptions, NDescriptionsItem, NTag, NStatistic, NIcon, NTooltip } from 'naive-ui'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { formatRole } from '@/config/displayLabels'
import { useTheme } from '@/composables/useTheme'
import NavIcon from '@/components/NavIcon.vue'

const router = useRouter()
const auth = useAuthStore()
const { theme, themes, setTheme } = useTheme()

const runModeLabel = computed(() => 'MySQL 生产数据')

const userSummary = computed(() => {
  const u = auth.user
  if (!u) return '未登录'
  return `${u.display_name || u.username}（${u.username}）`
})

interface SettingSection {
  id: string
  title: string
  desc: string
  icon: string
  iconBg: string
  category: 'security' | 'organization' | 'business' | 'appearance' | 'tools' | 'system'
  status?: { label: string; type: 'success' | 'warning' | 'info' | 'error' | 'default' }
  actions: Array<{ label: string; route?: string; onClick?: () => void; primary?: boolean; icon?: string }>
}

const settingGroups = computed(() => [
  {
    groupTitle: '账户与安全',
    groupIcon: '🔐',
    items: [
      {
        id: 'users',
        title: '用户管理',
        desc: '管理系统用户账号、启用/禁用状态、密码重置',
        icon: '👥',
        iconBg: 'linear-gradient(135deg, #165DFF 0%, #4080FF 100%)',
        category: 'organization' as const,
        status: { label: '可管理', type: 'success' as const },
        actions: [
          { label: '用户列表', route: 'settings-users', primary: true },
        ],
      },
      {
        id: 'roles',
        title: '角色与权限',
        desc: '配置系统角色、权限分配、数据访问范围',
        icon: '🛡️',
        iconBg: 'linear-gradient(135deg, #722ED1 0%, #9254DE 100%)',
        category: 'security' as const,
        status: { label: '可配置', type: 'success' as const },
        actions: [
          { label: '角色管理', route: 'settings-roles', primary: true },
        ],
      },
      {
        id: 'audit',
        title: '审计日志',
        desc: '查看所有系统操作记录，追踪数据变更历史',
        icon: '📋',
        iconBg: 'linear-gradient(135deg, #F7BA1E 0%, #FFC53D 100%)',
        category: 'security' as const,
        status: { label: '实时记录', type: 'info' as const },
        actions: [
          { label: '查看日志', route: 'settings-audit-logs', primary: true },
        ],
      },
      {
        id: 'bom-approval',
        title: 'BOM 审批中心',
        desc: '多级审批流程管理，待审核、我提交的、已完成',
        icon: '🔒',
        iconBg: 'linear-gradient(135deg, #F53F3F 0%, #F76560 100%)',
        category: 'security' as const,
        status: { label: '30s刷新', type: 'warning' as const },
        actions: [
          { label: '进入审批', route: 'bom-approval-center', primary: true },
        ],
      },
    ],
  },
  {
    groupTitle: '业务配置',
    groupIcon: '⚙️',
    items: [
      {
        id: 'params',
        title: '系统参数',
        desc: '编号规则、通知策略、集成Webhook等运行参数',
        icon: '🔧',
        iconBg: 'linear-gradient(135deg, #00B42A 0%, #23C343 100%)',
        category: 'system' as const,
        status: { label: '可编辑', type: 'success' as const },
        actions: [
          { label: '配置参数', route: 'settings-params', primary: true },
        ],
      },
      {
        id: 'signatures',
        title: '电子签章',
        desc: '管理电子印章、手写签名、报告签章位置配置',
        icon: '🏷️',
        iconBg: 'linear-gradient(135deg, #13C2C2 0%, #36CFC9 100%)',
        category: 'business' as const,
        status: { label: '可用', type: 'success' as const },
        actions: [
          { label: '管理签章', route: 'signature-manage', primary: true },
        ],
      },
      {
        id: 'bom-sandbox',
        title: 'BOM 沙箱',
        desc: 'BOM安全编辑沙箱状态监控、重建与维护',
        icon: '🛡️',
        iconBg: 'linear-gradient(135deg, #F77234 0%, #FF9A48 100%)',
        category: 'security' as const,
        actions: [
          { label: '查看状态', route: 'settings-bom-sandbox', primary: true },
        ],
      },
    ],
  },
  {
    groupTitle: '外观与个性化',
    groupIcon: '🎨',
    items: [
      {
        id: 'theme',
        title: '主题外观',
        desc: '14套高端主题皮肤：经典、电力、奢华、科技、自然、浪漫系列',
        icon: '🎨',
        iconBg: 'linear-gradient(135deg, #EB2F96 0%, #F759AB 100%)',
        category: 'appearance' as const,
        status: { label: `${themes.length}套可选`, type: 'info' as const },
        actions: [],
      },
    ],
  },
])

function navigateTo(routeName: string) {
  router.push({ name: routeName })
}

function getStatusTagType(type: string) {
  return type as 'success' | 'warning' | 'info' | 'error' | 'default'
}
</script>

<template>
  <div class="page settings-page">
    <header class="page-header page-header--top">
      <div>
        <h2>⚙️ 系统设置</h2>
        <p class="subtitle">配置管理功能位于导航最底部，与业务工序模块分离，集中管理系统级配置</p>
      </div>
      <NStatistic label="当前用户" :value="userSummary" :label-style="{ fontSize: '12px' }" :value-style="{ fontSize: '14px', fontWeight: 500 }" />
    </header>

    <div class="settings-user-card glass-card">
      <div class="user-avatar">
        {{ auth.user?.display_name?.[0] || 'A' }}
      </div>
      <div class="user-info">
        <div class="user-name">{{ auth.user?.display_name || auth.user?.username }}</div>
        <div class="user-meta">
          <NSpace :size="8" align="center">
            <span class="user-username">@{{ auth.user?.username }}</span>
            <NTag v-for="role in auth.user?.roles" :key="role" size="small" :bordered="false">{{ formatRole(role) }}</NTag>
          </NSpace>
        </div>
      </div>
      <div class="user-status">
        <NTag type="success" size="small" :bordered="false">● {{ runModeLabel }}</NTag>
      </div>
    </div>

    <div v-for="group in settingGroups" :key="group.groupTitle" class="settings-group">
      <div class="settings-group-header">
        <span class="group-icon">{{ group.groupIcon }}</span>
        <span class="group-title">{{ group.groupTitle }}</span>
      </div>
      <NGrid :cols="1" :x-gap="12" :y-gap="12" responsive="screen" :item-responsive="true">
        <NGi v-for="item in group.items" :key="item.id" span="1 m:2 l:2 xl:3">
          <NCard class="glass-card setting-card" :bordered="false" hoverable>
            <div class="setting-card-header">
              <div class="setting-icon-wrap" :style="{ background: item.iconBg }">
                <span class="setting-icon-emoji">{{ item.icon }}</span>
              </div>
              <div class="setting-title-area">
                <div class="setting-title-row">
                  <span class="setting-title">{{ item.title }}</span>
                  <NTag v-if="item.status" size="small" :type="getStatusTagType(item.status.type)" :bordered="false">
                    {{ item.status.label }}
                  </NTag>
                </div>
                <div class="setting-desc">{{ item.desc }}</div>
              </div>
            </div>

            <NSpace v-if="item.id !== 'theme'" class="setting-actions" :size="8">
              <NButton
                v-for="act in item.actions"
                :key="act.label"
                :type="act.primary ? 'primary' : 'default'"
                :ghost="act.primary"
                size="small"
                @click="act.route ? navigateTo(act.route) : act.onClick?.()"
              >
                {{ act.label }}
              </NButton>
            </NSpace>

            <div v-else class="theme-picker">
              <div class="theme-picker-grid">
                <button
                  v-for="t in themes"
                  :key="t.id"
                  type="button"
                  class="theme-picker-card"
                  :class="{ 'is-active': t.id === theme }"
                  :aria-pressed="t.id === theme"
                  @click="setTheme(t.id)"
                >
                  <div class="theme-picker-preview" aria-hidden="true">
                    <span
                      class="theme-picker-swatch theme-picker-swatch--primary"
                      :style="{ background: t.preview.primary }"
                    />
                    <span
                      class="theme-picker-swatch theme-picker-swatch--bg"
                      :style="{ background: t.preview.bg, borderColor: t.preview.primary }"
                    />
                    <span
                      class="theme-picker-swatch theme-picker-swatch--accent"
                      :style="{ background: t.preview.accent }"
                    />
                  </div>
                  <div class="theme-picker-meta">
                    <div class="theme-picker-label">
                      {{ t.label }}
                      <NTag
                        v-if="t.id === theme"
                        size="tiny"
                        type="primary"
                        round
                        style="margin-left: 6px"
                      >
                        当前
                      </NTag>
                    </div>
                    <div class="theme-picker-desc">{{ t.description }}</div>
                  </div>
                </button>
              </div>
            </div>
          </NCard>
        </NGi>
      </NGrid>
    </div>
  </div>
</template>

<style scoped>
.settings-page {
  max-width: 1400px;
}

.settings-user-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px 20px;
  margin-bottom: 20px;
}

.user-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--color-primary) 0%, var(--color-primary-hover) 100%);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 600;
  flex-shrink: 0;
}

.user-info {
  flex: 1;
  min-width: 0;
}

.user-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.user-username {
  font-size: 13px;
  color: var(--text-secondary);
}

.user-status {
  flex-shrink: 0;
}

.settings-group {
  margin-bottom: 24px;
}

.settings-group-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--glass-border);
}

.group-icon {
  font-size: 18px;
}

.group-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
}

.setting-card {
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  height: 100%;
}

.setting-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.setting-card-header {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 12px;
}

.setting-icon-wrap {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.setting-icon-emoji {
  font-size: 22px;
}

.setting-title-area {
  flex: 1;
  min-width: 0;
}

.setting-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
  flex-wrap: wrap;
}

.setting-title {
  font-weight: 600;
  font-size: 14px;
  color: var(--text-primary);
}

.setting-desc {
  font-size: 12.5px;
  color: var(--text-secondary);
  line-height: 1.5;
}

.setting-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--border-color-light);
}

.theme-picker {
  margin-top: 4px;
}

.theme-picker-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 8px;
}

.theme-picker-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  background: var(--color-bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  color: var(--text-primary);
  font-family: inherit;
  text-align: left;
  cursor: pointer;
  transition: transform 0.15s, border-color 0.15s, box-shadow 0.15s, background 0.15s;
  min-height: 56px;
}

.theme-picker-card:hover {
  transform: translateY(-1px);
  border-color: var(--color-primary);
  box-shadow: 0 4px 12px rgba(24, 144, 255, 0.12);
}

.theme-picker-card.is-active {
  border-color: var(--color-primary);
  background: var(--color-primary-light);
  box-shadow: 0 0 0 1px var(--color-primary), 0 4px 12px rgba(24, 144, 255, 0.18);
}

.theme-picker-card:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.theme-picker-preview {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  padding: 3px;
  border-radius: 999px;
  background: var(--color-card-bg);
  border: 1px solid var(--border-color-light);
}

.theme-picker-swatch {
  display: inline-block;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  border: 1px solid rgba(0, 0, 0, 0.1);
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.15) inset;
}

.theme-picker-swatch + .theme-picker-swatch {
  margin-left: -6px;
}

.theme-picker-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1;
}

.theme-picker-label {
  display: flex;
  align-items: center;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.theme-picker-desc {
  font-size: 11.5px;
  color: var(--text-secondary);
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

@media (max-width: 768px) {
  .settings-user-card {
    flex-direction: column;
    text-align: center;
    padding: 16px;
  }

  .theme-picker-grid {
    grid-template-columns: 1fr;
  }
}
</style>
