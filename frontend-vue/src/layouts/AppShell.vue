<script setup lang="ts">
import { ref, computed, watch, h, onMounted } from 'vue'
import { useRouter, useRoute, RouterView, RouterLink } from 'vue-router'
import { NLayout, NLayoutHeader, NLayoutSider, NLayoutContent, NMenu, NButton, NAvatar } from 'naive-ui'
import type { MenuOption } from 'naive-ui'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useAuthStore } from '@/stores/auth'
import { useCapabilitiesStore } from '@/stores/capabilities'
import { type NavMenuItem, type NavSection } from '@/config/processFlow'
import { getNavIcon } from '@/config/navIcons'
import WorkContextBar from '@/components/WorkContextBar.vue'
import ProjectScopeTreeSelect from '@/components/ProjectScopeTreeSelect.vue'
import NavIcon from '@/components/NavIcon.vue'
import ThemeSwitcher from '@/components/ThemeSwitcher.vue'
import BackendSwitcher from '@/components/BackendSwitcher.vue'
import { useTheme } from '@/composables/useTheme'
import { usePermissionsStale } from '@/composables/usePermissionsStale'
import { useNavigation } from '@/composables/useNavigation'

const SIDEBAR_COLLAPSED_WIDTH = 52
const SIDEBAR_WIDTH = 160

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const capStore = useCapabilitiesStore()
const { theme } = useTheme()
const { isMobile, isDesktop } = useBreakpoints()

const isAuthenticated = computed(() => auth.isLoggedIn)

/** 顶栏头像背景色：跟随当前主题的主色 */
const avatarBg = computed(() => {
  switch (theme.value) {
    // 经典
    case 'dark':                 return 'linear-gradient(135deg, #165DFF 0%, #4080FF 100%)'
    case 'light':                return 'linear-gradient(135deg, #2563eb 0%, #3b82f6 100%)'
    // 电力
    case 'power-blue-dark':      return 'linear-gradient(135deg, #1890ff 0%, #13c2c2 100%)'
    case 'power-blue-light':     return 'linear-gradient(135deg, #096dd9 0%, #08979c 100%)'
    // 科技
    case 'cyber-neon':           return 'linear-gradient(135deg, #ff2a6d 0%, #05d9e8 100%)'
    case 'cosmic':               return 'linear-gradient(135deg, #6366f1 0%, #06b6d4 100%)'
    case 'steel':                return 'linear-gradient(135deg, #60a5fa 0%, #3b82f6 100%)'
    // 自然
    case 'aurora':               return 'linear-gradient(135deg, #00ff9d 0%, #7c3aed 100%)'
    case 'jade':                 return 'linear-gradient(135deg, #059669 0%, #14b8a6 100%)'
    // 奢华
    case 'sunset-gold':          return 'linear-gradient(135deg, #fbbf24 0%, #fb923c 100%)'
    case 'crimson':              return 'linear-gradient(135deg, #dc2626 0%, #fbbf24 100%)'
    case 'royal-purple':         return 'linear-gradient(135deg, #a855f7 0%, #fbbf24 100%)'
    // 浪漫
    case 'sakura':               return 'linear-gradient(135deg, #ec4899 0%, #f472b6 100%)'
    case 'dusk':                 return 'linear-gradient(135deg, #a78bfa 0%, #f0abfc 100%)'
    default:                     return 'linear-gradient(135deg, #165DFF 0%, #4080FF 100%)'
  }
})

onMounted(() => {
  void capStore.bootstrap()
  void navigation.reload()
})

usePermissionsStale()

const sidebarVisible = ref(false)
const collapsed = ref(false)

// 使用动态导航：先加载后端 navigation_menus 配置，失败则 fallback 到本地静态配置
const navigation = useNavigation()
const navSections = computed(() => navigation.navSections.value)

function renderNavIcon(key: string) {
  const Icon = getNavIcon(key)
  if (!Icon) return undefined
  return () =>
    h(Icon, {
      class: 'nav-svg-icon',
      size: 18,
      strokeWidth: 1.75,
    })
}

function linkLabel(item: { key: string; label: string }) {
  return () =>
    h(
      RouterLink,
      {
        to: { name: item.key },
        class: 'sidebar-menu-link',
        onClick: () => handleMenu(item.key),
      },
      { default: () => item.label },
    )
}

function navItemToOption(item: NavMenuItem): MenuOption {
  const icon = renderNavIcon(item.key)
  if (item.children?.length) {
    return {
      label: item.label,
      key: item.key,
      icon,
      children: item.children.map(navItemToOption),
    }
  }
  return {
    label: linkLabel(item),
    key: item.key,
    icon,
  }
}

function sectionToOptions(section: NavSection): MenuOption[] {
  if (section.type === 'divider') {
    return [{ type: 'divider', key: section.key }]
  }
  if (section.type === 'item') {
    return [
      {
        label: linkLabel({ key: section.key, label: section.label ?? '' }),
        key: section.key,
        icon: renderNavIcon(section.key),
      },
    ]
  }
  return [
    {
      label: section.label,
      key: section.key,
      type: 'group',
      children: section.children?.map(navItemToOption) ?? [],
    },
  ]
}

const menuOptions = computed<MenuOption[]>(() => navSections.value.flatMap(sectionToOptions))

const detailMenuMap: Record<string, string> = {
  // 采购相关
  'purchase-order-detail': 'purchase-orders',
  'purchase-orders-create': 'purchase-orders',
  'purchase-supplier-detail': 'purchase-suppliers',
  'purchase-material-detail': 'purchase-materials',
  // 生产相关
  'production-order-detail': 'production-orders',
  'production-order-create': 'production-orders',
  'production-bom-detail': 'production-boms',
  'production-bom-v2': 'production-boms',
  'production-product-detail': 'production-products',
  // MES相关
  'mes-dashboard': 'mes-dashboard',
  'mes-sn': 'mes-sn',
  'mes-scan': 'mes-scan',
  'mes-testlogs': 'mes-testlogs',
  'mes-equipment': 'mes-equipment',
  // 质检相关
  'inspection-detail': 'quality-inspections',
  // 仓储相关
  'warehouse-outbound-detail': 'warehouse-outbound',
  // 物流相关
  'shipment-detail': 'shipments',
  'shipment-create': 'shipments',
  'logistics-customer-detail': 'logistics-customers',
  'sales-orders-create': 'sales-orders',
  'sales-order-detail': 'sales-orders',
  // 现场交付相关
  'delivery-receipt-create': 'delivery-receipts',
  'delivery-receipt-detail': 'delivery-receipts',
  'delivery-receipt-edit': 'delivery-receipts',
  'installation-create': 'installations',
  'installation-detail': 'installations',
  'installation-edit': 'installations',
  'acceptance-create': 'acceptances',
  'acceptance-detail': 'acceptances',
  'acceptance-edit': 'acceptances',
  'asset-create': 'assets',
  'asset-detail': 'assets',
  'asset-edit': 'assets',
  // 项目相关
  'project-create': 'projects',
  'project-detail': 'projects',
  'project-edit': 'projects',
  'batch-create': 'projects',
  'batch-detail': 'projects',
  // 合同相关
  'contract-create': 'contracts',
  'contract-detail': 'contracts',
  'contract-edit': 'contracts',
  'contract-scan': 'contracts',
  'contract-sign': 'contracts',
  'contract-archive': 'contracts',
  'contract-render': 'contracts',
  'contract-create-from-template': 'contracts',
  'contract-template-create': 'contract-template-list',
  'contract-template-detail': 'contract-template-list',
  'contract-template-edit': 'contract-template-list',
  // 财务相关
  'finance-invoice-detail': 'finance-invoices',
  'finance-invoice-template-create': 'finance-invoice-templates',
  'finance-invoice-template-edit': 'finance-invoice-templates',
  'finance-cash-receipt-detail': 'cash-receipts',
  'finance-receivable-imprest': 'finance-receivable',
  'finance-receivable-guarantee': 'finance-receivable',
  'finance-receivable-goods': 'finance-receivable',
  'finance-payable-imprest': 'finance-payable',
  'finance-payable-guarantee': 'finance-payable',
  'finance-payable-goods': 'finance-payable',
  // 模板相关
  'visual-editor-type': 'visual-editor',
  // 系统设置相关
  'settings-users': 'settings',
  'settings-roles': 'settings',
  'settings-params': 'settings',
  'settings-audit-logs': 'settings',
  'settings-signatures': 'signature-manage',
}

const activeKey = computed(() => detailMenuMap[route.name as string] ?? (route.name as string) ?? 'dashboard')

const isFullscreenPage = computed(() => {
  const fullscreenRoutes = ['production-bom-studio']
  return fullscreenRoutes.includes(route.name as string)
})

const defaultExpandedKeys = ['nav-group-process', 'mes-group', 'nav-group-support', 'nav-group-system', 'procurement-group', 'production-group', 'outbound-group', 'shipping-group']

const expandedKeys = ref<string[]>([...defaultExpandedKeys])

// 分组key与子路由key的映射，用于自动展开父级分组
const groupKeyMap: Record<string, string> = {
  // 采购
  'purchase-suppliers': 'procurement-group',
  'purchase-materials': 'procurement-group',
  'purchase-orders': 'procurement-group',
  // 生产
  'production-orders': 'production-group',
  'production-boms': 'production-group',
  'production-bom-studio': 'production-group',
  'production-bom-v2': 'production-group',
  'production-products': 'production-group',
  // MES
  'mes-dashboard': 'mes-group',
  'mes-sn': 'mes-group',
  'mes-scan': 'mes-group',
  'mes-testlogs': 'mes-group',
  'mes-equipment': 'mes-group',
  // 质检
  'quality-inspections': 'nav-group-process',
  'quality-templates': 'nav-group-process',
  // 出库
  'warehouse-outbound': 'outbound-group',
  'warehouse-inventory': 'outbound-group',
  // 物流
  'shipments': 'shipping-group',
  'logistics-customers': 'shipping-group',
  'sales-orders': 'shipping-group',
  // 现场交付（直接在全链路工序分组下）
  'delivery-receipts': 'nav-group-process',
  'installations': 'nav-group-process',
  'acceptances': 'nav-group-process',
  'assets': 'nav-group-process',
  // 协同支撑
  'contracts': 'nav-group-support',
  'contract-template-list': 'nav-group-support',
  'finance-invoices': 'nav-group-support',
  'finance-invoice-templates': 'nav-group-support',
  'finance-invoice-design': 'nav-group-support',
  'finance-payments': 'nav-group-support',
  'finance-dashboard': 'nav-group-support',
  'cash-receipts': 'nav-group-support',
  'finance-receivable': 'nav-group-support',
  'finance-payable': 'nav-group-support',
  'customs-payments': 'nav-group-support',
  'goods-settlement': 'nav-group-support',
  'project-settlement': 'nav-group-support',
  'purchase-invoices': 'nav-group-support',
  'finance-receipt-hub': 'nav-group-support',
  'custom-templates': 'nav-group-support',
  'report-seals': 'nav-group-support',
  'template-data-sources': 'nav-group-support',
  'template-samples': 'nav-group-support',
  'visual-editor': 'nav-group-support',
  'trace-graph': 'nav-group-support',
  'field-dashboard': 'nav-group-support',
  'signature-manage': 'nav-group-support',
  'process-flow': 'nav-group-support',
  'api-help-center': 'nav-group-system',
  // 系统
  'settings': 'nav-group-system',
  'bom-approval-center': 'nav-group-system',
  'settings-bom-sandbox': 'nav-group-system',
}

watch(
  activeKey,
  (key) => {
    const groupKey = groupKeyMap[key]
    if (groupKey && !expandedKeys.value.includes(groupKey)) {
      expandedKeys.value = [...expandedKeys.value, groupKey]
    }
  },
  { immediate: true },
)

function handleMenu(key: string) {
  router.push({ name: key })
  if (isMobile.value) sidebarVisible.value = false
}

watch(() => route.name, () => {
  if (isMobile.value) sidebarVisible.value = false
})

function toggleSidebar() {
  if (isMobile.value) {
    sidebarVisible.value = !sidebarVisible.value
  } else {
    collapsed.value = !collapsed.value
  }
}

function logout() {
  auth.logout()
  router.replace({ name: 'login' })
}

const bottomNavItems = [
  { key: 'dashboard', label: '首页' },
  { key: 'projects', label: '项目' },
  { key: 'purchase-orders', label: '采购' },
  { key: 'more', label: '更多' },
]

function onBottomNav(key: string) {
  if (key === 'more') {
    sidebarVisible.value = true
    return
  }
  handleMenu(key)
}
</script>

<template>
  <div class="app-shell">
    <div
      v-if="isMobile && sidebarVisible"
      class="app-sidebar-overlay"
      @click="sidebarVisible = false"
    />

    <NLayout has-sider class="app-layout">
      <NLayoutSider
        bordered
        collapse-mode="width"
        :collapsed="isDesktop && collapsed"
        :collapsed-width="SIDEBAR_COLLAPSED_WIDTH"
        :width="SIDEBAR_WIDTH"
        :native-scrollbar="false"
        class="app-sidebar glass-card"
        :class="{
          'is-sticky': isAuthenticated,
          'is-mobile-hidden': isMobile && !sidebarVisible,
          'is-mobile-visible': isMobile && sidebarVisible,
          'is-collapsed': collapsed,
        }"
        :style="{
          background: 'var(--sidebar-bg)',
          backdropFilter: 'blur(12px)',
        }"
      >
        <div class="sidebar-brand" :class="{ 'is-collapsed': collapsed && isDesktop }">
          <span class="brand-icon" title="智造系统">
            <NavIcon name="brand" :size="collapsed && isDesktop ? 22 : 20" />
          </span>
          <span v-if="!collapsed || isMobile" class="brand-text">智造系统</span>
        </div>
        <NMenu
          class="sidebar-menu"
          :value="activeKey"
          :collapsed="isDesktop && collapsed"
          :collapsed-width="SIDEBAR_COLLAPSED_WIDTH"
          :collapsed-icon-size="20"
          :icon-size="16"
          :indent="14"
          :root-indent="10"
          :options="menuOptions"
          :expanded-keys="expandedKeys"
          @update:value="handleMenu"
          @update:expanded-keys="(keys) => (expandedKeys = keys)"
        />
      </NLayoutSider>

      <NLayout class="app-main" :class="{ 'is-sticky': isAuthenticated, 'is-sidebar-collapsed': collapsed && isDesktop }">
        <NLayoutHeader
          class="app-topbar glass-card"
          bordered
          :class="{ 'is-sticky': isAuthenticated }"
        >
          <div class="topbar-left">
            <NButton quaternary circle @click="toggleSidebar" aria-label="切换菜单">
              ☰
            </NButton>
            <span v-if="isDesktop" class="topbar-title">智造全链路管控系统</span>
          </div>
          <div class="topbar-center">
            <ProjectScopeTreeSelect variant="compact" :auto-scope="true" :width="isMobile ? 220 : 'auto'" />
          </div>
          <div class="topbar-right">
            <BackendSwitcher />
            <ThemeSwitcher />
            <NAvatar round :size="32" :style="{ background: avatarBg }">
              {{ auth.user?.display_name?.[0] || 'A' }}
            </NAvatar>
            <span v-if="!isMobile" class="user-name">{{ auth.user?.display_name }}</span>
            <NButton quaternary size="small" @click="logout">退出</NButton>
          </div>
        </NLayoutHeader>

        <NLayoutContent
          class="app-content"
          :class="{
            'is-sticky': isAuthenticated,
            'is-sidebar-collapsed': collapsed,
            'is-fullscreen-page': isFullscreenPage,
          }"
        >
          <WorkContextBar class="work-context-bar" />
          <div class="router-view-container">
            <RouterView />
          </div>
        </NLayoutContent>
      </NLayout>
    </NLayout>

    <nav v-if="isMobile" class="app-bottom-nav" aria-label="底部导航">
      <button
        v-for="item in bottomNavItems"
        :key="item.key"
        type="button"
        class="bottom-nav-item"
        :class="{ active: activeKey === item.key }"
        @click="onBottomNav(item.key)"
      >
        <NavIcon :name="item.key" :size="22" />
        <span class="nav-label">{{ item.label }}</span>
      </button>
    </nav>
  </div>
</template>

<style scoped>
.app-shell {
  display: flex;
  flex-direction: column;
  width: 100%;
  min-height: 100dvh;
  height: 100dvh;
  overflow: hidden;
}

.app-layout {
  flex: 1;
  min-height: 0;
  height: 100%;
}

.app-sidebar {
  display: flex;
  flex-direction: column;
  transition: top 0.3s ease, transform 0.3s ease, width 0.3s ease, height 0.3s ease;
}

.app-sidebar.is-sticky {
  position: fixed;
  top: var(--topbar-height);
  left: 0;
  bottom: 0;
  width: var(--sidebar-width);
  height: calc(100vh - var(--topbar-height));
  z-index: 1000;
  background: var(--sidebar-bg) !important;
  backdrop-filter: blur(16px) saturate(140%);
  -webkit-backdrop-filter: blur(16px) saturate(140%);
  box-shadow: 2px 0 12px rgba(0, 0, 0, 0.22);
}

.app-sidebar.is-sticky.is-collapsed {
  width: var(--sidebar-collapsed);
}

.app-sidebar.is-sticky.is-mobile-hidden {
  transform: translateX(-100%);
}

.app-sidebar.is-sticky.is-mobile-visible {
  transform: translateX(0);
}

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 12px 10px 10px;
  font-weight: 700;
  font-size: 15px;
  flex-shrink: 0;
  border-bottom: 1px solid var(--glass-border);
  transition: padding 0.3s ease, justify-content 0.3s ease;
  white-space: nowrap;
  overflow: hidden;
}

.sidebar-brand.is-collapsed {
  justify-content: center;
  padding: 12px 6px 10px;
}

.brand-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-md);
  background: var(--brand-icon-bg, rgba(22, 93, 255, 0.15));
  color: var(--brand-icon-color, var(--color-primary));
  flex-shrink: 0;
  transition: width 0.3s ease, height 0.3s ease, background 0.3s ease, color 0.3s ease;
}

.sidebar-brand.is-collapsed .brand-icon {
  width: 28px;
  height: 28px;
}

.brand-text {
  white-space: nowrap;
  overflow: hidden;
  background: var(--brand-text-gradient, linear-gradient(90deg, var(--color-primary) 0%, var(--color-primary-hover) 100%));
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.app-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: var(--topbar-height);
  padding: 0 16px;
  background: var(--topbar-bg) !important;
  backdrop-filter: blur(12px);
  flex-shrink: 0;
  z-index: 10;
  transition: background-color 0.3s ease, box-shadow 0.3s ease, transform 0.3s ease;
}

.app-topbar.is-sticky {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1001;
  background: var(--topbar-bg-sticky) !important;
  backdrop-filter: blur(16px) saturate(140%);
  -webkit-backdrop-filter: blur(16px) saturate(140%);
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.28);
}

.topbar-left,
.topbar-right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.topbar-center {
  display: flex;
  align-items: center;
  flex: 1 1 auto;
  min-width: 0;
  justify-content: center;
  padding: 0 16px;
}

.topbar-center :deep(.project-scope-tree) {
  width: 100%;
  max-width: 680px;
}

.topbar-center :deep(.scope-trigger) {
  width: 100%;
  max-width: none;
}

.topbar-center :deep(.trigger-label) {
  max-width: none;
  flex: 1 1 auto;
}

.app-main {
  background: transparent;
  transition: margin-left 0.3s ease;
  min-width: 0;
  max-width: 100%;
  flex: 1 1 auto;
  width: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  overflow: hidden;
  position: relative;
}

.app-main.is-sticky {
  margin-left: var(--sidebar-width);
}

.app-main.is-sticky.is-sidebar-collapsed {
  margin-left: var(--sidebar-collapsed);
}

@media (max-width: 1023px) {
  .app-main.is-sticky,
  .app-main.is-sticky.is-sidebar-collapsed {
    margin-left: 0;
  }
}

.app-content {
  padding: var(--space-md) !important;
  padding-bottom: var(--space-xl) !important;
  overflow-x: hidden;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  transition: padding-top 0.3s ease;
  min-width: 0;
  max-width: 100%;
  box-sizing: border-box;
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.work-context-bar {
  flex-shrink: 0;
}

.router-view-container {
  flex: 1 1 auto;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.app-content.is-sticky {
  padding-top: calc(var(--topbar-height) + var(--space-sm)) !important;
}

.app-content.is-fullscreen-page {
  padding: 0 !important;
  gap: 0;
  overflow: hidden;
  position: absolute;
  top: var(--topbar-height);
  left: 0;
  right: 0;
  bottom: 0;
  flex: none;
  height: auto;
  width: auto;
}

.app-content.is-fullscreen-page.is-sticky {
  padding-top: 0 !important;
}

.app-content.is-fullscreen-page .work-context-bar {
  display: none;
}

.app-content.is-fullscreen-page .router-view-container {
  border-radius: 0;
  overflow: hidden;
  flex: 1 1 auto;
  min-height: 0;
  height: 100%;
  width: 100%;
}

@media (min-width: 1280px) {
  .app-content {
    padding-left: var(--space-lg) !important;
    padding-right: var(--space-lg) !important;
  }
}

@media (max-width: 1023px) {
  .app-content {
    padding: var(--space-sm) !important;
    padding-bottom: calc(var(--bottom-nav-height) + var(--space-md)) !important;
  }

  .app-content.is-sticky {
    margin-left: 0;
    padding-top: calc(var(--topbar-height) + var(--space-xs)) !important;
  }

  .topbar-center {
    padding: 0 8px;
  }

  .topbar-center :deep(.project-scope-tree) {
    max-width: none;
  }
}

@media (max-width: 767px) {
  .app-content {
    padding: var(--space-sm) !important;
    padding-top: var(--space-sm) !important;
    padding-bottom: calc(var(--bottom-nav-height) + var(--space-sm)) !important;
  }

  .app-content.is-sticky {
    padding-top: calc(var(--topbar-height) + var(--space-xs)) !important;
  }

  .topbar-title {
    display: none;
  }

  .topbar-center {
    padding: 0 4px;
  }

  .user-name {
    display: none;
  }
}

.topbar-title {
  font-weight: 600;
  font-size: clamp(16px, 2vw, 18px);
  color: var(--text-primary);
}

.user-name {
  color: var(--text-secondary);
  font-size: var(--font-size-base);
  font-weight: 500;
}

.app-topbar :deep(.n-button) {
  color: var(--text-secondary);
}
.app-topbar :deep(.n-button:hover) {
  color: var(--text-primary);
}

.bottom-nav-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  min-width: var(--touch-target-min);
  min-height: var(--touch-target-min);
  background: none;
  border: none;
  color: var(--text-secondary);
  font-size: var(--font-size-nav);
  cursor: pointer;
  touch-action: manipulation;
  transition: color 0.2s ease;
}

.bottom-nav-item.active {
  color: var(--color-primary);
  font-weight: 600;
}

.bottom-nav-item.active :deep(.nav-svg-icon) {
  color: var(--color-primary);
}

:deep(.sidebar-menu-link) {
  color: inherit;
  text-decoration: none;
  display: block;
  width: 100%;
}

:deep(.nav-svg-icon) {
  display: block;
  color: currentColor;
  stroke: currentColor;
  fill: none;
}
:deep(.nav-svg-icon path),
:deep(.nav-svg-icon circle),
:deep(.nav-svg-icon rect),
:deep(.nav-svg-icon polyline),
:deep(.nav-svg-icon polygon),
:deep(.nav-svg-icon line) {
  stroke: currentColor;
  fill: none;
}

.bottom-nav-item:hover {
  color: var(--color-primary);
}
.bottom-nav-item:hover :deep(.nav-svg-icon) {
  color: var(--color-primary);
}

.app-sidebar.is-collapsed :deep(.n-menu-item) {
  margin-top: 4px;
}

.app-sidebar.is-collapsed :deep(.n-submenu) {
  margin-top: 4px;
}

.app-sidebar.is-collapsed :deep(.n-menu-item-group-title) {
  display: none;
}

.app-sidebar.is-collapsed :deep(.n-menu-divider) {
  margin: 6px 14px;
  opacity: 0.35;
}

.app-sidebar.is-collapsed :deep(.n-menu-item-content) {
  justify-content: center;
  padding-right: 0;
}

.app-sidebar.is-collapsed :deep(.n-menu-item-content__icon) {
  margin-right: 0 !important;
}

.app-sidebar.is-collapsed :deep(.n-menu-item-content--selected::before) {
  left: 8px;
  right: 8px;
  border-radius: var(--radius-sm);
}

.app-sidebar :deep(.n-menu-item-content-header) {
  font-size: 12.5px;
  line-height: 1.4;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* ============================================================
 * 侧边栏导航样式 - WCAG AA 对比度 ≥ 4.5:1
 * 统一图标、文字、箭头在所有状态下的颜色，添加hover/active背景
 * ============================================================ */

/* 菜单项基础布局 */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content) {
  margin: 1px 6px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  color: var(--sidebar-item-text) !important;
  background-color: transparent !important;
  transition: color 0.2s ease, background-color 0.2s ease;
}

/* 覆盖 Naive UI 菜单项默认背景 */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item) {
  background: transparent !important;
}
.app-sidebar :deep(.n-menu.n-menu .n-submenu .n-menu-item-content) {
  background: transparent !important;
}

/* 默认态：图标、文字统一使用 sidebar-item-text */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content__icon) {
  color: var(--sidebar-item-text) !important;
  transition: color 0.2s ease;
}
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content-header) {
  color: var(--sidebar-item-text) !important;
  transition: color 0.2s ease;
}
/* 箭头使用稍低亮度的颜色，视觉层次区分 */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content__arrow) {
  color: var(--sidebar-arrow-color) !important;
  transition: color 0.2s ease;
}
/* 箭头 SVG 始终使用描边样式 */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content__arrow svg) {
  stroke: currentColor !important;
  fill: none !important;
}
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content__arrow svg path) {
  stroke: currentColor !important;
  fill: none !important;
}

/* Hover 态：文字和图标变亮 + 背景色（背景只加在容器上） */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content:hover) {
  color: var(--sidebar-item-text-hover) !important;
  background-color: var(--sidebar-item-hover-bg) !important;
}
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content:hover .n-menu-item-content__icon),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content:hover .n-menu-item-content-header),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content:hover .n-menu-item-content__arrow),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content:hover .n-menu-item-content__arrow svg),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content:hover .nav-svg-icon) {
  color: var(--sidebar-item-text-hover) !important;
}

/* 选中态：白色文字 + 主题色背景（背景只加在容器上） */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected) {
  color: var(--sidebar-item-text-active) !important;
  background-color: var(--sidebar-item-bg-active) !important;
  font-weight: 600;
}
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected .n-menu-item-content__icon),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected .n-menu-item-content-header),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected .n-menu-item-content__arrow),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected .n-menu-item-content__arrow svg),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected .nav-svg-icon) {
  color: var(--sidebar-item-text-active) !important;
}

/* 子项激活态（父菜单当子项被选中时的高亮） */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active) {
  color: var(--sidebar-item-text-active) !important;
}
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active .n-menu-item-content__icon),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active .n-menu-item-content-header),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active .n-menu-item-content__arrow),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active .n-menu-item-content__arrow svg),
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active .nav-svg-icon) {
  color: var(--sidebar-item-text-active) !important;
}

/* 分组标题：使用专用低亮度变量（不再用opacity叠加导致对比度不足） */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-group-title) {
  color: var(--sidebar-group-text) !important;
  opacity: 1;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.5px;
  text-transform: uppercase;
  padding: 14px 14px 5px;
  margin: 0;
}

/* 子菜单项缩进 */
.app-sidebar :deep(.n-menu.n-menu .n-submenu-children .n-menu-item-content) {
  margin: 1px 6px 1px 10px;
  padding: 0 10px 0 28px;
}

/* 折叠态（缩略图标） */
.app-sidebar.is-collapsed :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected .nav-svg-icon),
.app-sidebar.is-collapsed :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--selected .n-menu-item-content__icon),
.app-sidebar.is-collapsed :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active .nav-svg-icon),
.app-sidebar.is-collapsed :deep(.n-menu.n-menu .n-menu-item-content.n-menu-item-content--child-active .n-menu-item-content__icon) {
  color: var(--sidebar-item-text-active) !important;
}

/* 选中态左侧指示条 - 确保可见，主题可自定义 */
.app-sidebar :deep(.n-menu.n-menu .n-menu-item-content--selected::before) {
  opacity: 1 !important;
}

/* NavIcon 组件内 SVG 始终使用 currentColor */
.app-sidebar :deep(.n-menu.n-menu .nav-svg-icon) {
  color: currentColor !important;
  stroke: currentColor !important;
  fill: none !important;
}
.app-sidebar :deep(.n-menu.n-menu .nav-svg-icon path) {
  stroke: currentColor !important;
  fill: none !important;
}

.sidebar-menu {
  flex: 1;
  padding: 8px 0 16px;
  overflow: hidden auto;
}
</style>
