import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { nextTick } from 'vue'
import {
  NLayout,
  NLayoutHeader,
  NLayoutSider,
  NLayoutContent,
  NMenu,
  NButton,
  NAvatar,
} from 'naive-ui'
import AppShell from './AppShell.vue'

const mockPush = vi.fn()
const mockReplace = vi.fn()
const mockRoute = { name: 'dashboard' as string }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, replace: mockReplace }),
  useRoute: () => mockRoute,
  RouterView: { name: 'RouterView', template: '<div class="router-view-stub" />' },
  RouterLink: {
    name: 'RouterLink',
    props: ['to'],
    template: '<a class="router-link-stub" @click="$emit(\'click\')"><slot /></a>',
  },
}))

const { breakpointState, authState, capState, navState } = vi.hoisted(() => ({
  breakpointState: { isMobile: false, isDesktop: true },
  authState: {
    user: { display_name: '张三' },
    logout: vi.fn(),
  },
  capState: { bootstrap: vi.fn(async () => {}) },
  navState: {
    navSections: [
      { key: 'dashboard', label: '首页', type: 'item' as const },
      { key: 'procurement-group', label: '采购', type: 'group' as const, children: [
        { key: 'purchase-orders', label: '采购订单' },
      ]},
    ],
    reload: vi.fn(async () => {}),
  },
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({
      isMobile: computed(() => breakpointState.isMobile),
      isDesktop: computed(() => breakpointState.isDesktop),
    }),
  }
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))

vi.mock('@/stores/capabilities', () => ({
  useCapabilitiesStore: () => capState,
}))

vi.mock('@/composables/useNavigation', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useNavigation: () => ({
      navSections: computed(() => navState.navSections),
      reload: navState.reload,
    }),
  }
})

vi.mock('@/composables/usePermissionsStale', () => ({
  usePermissionsStale: vi.fn(),
}))

vi.mock('@/config/navIcons', () => ({
  getNavIcon: () => null,
}))

vi.mock('@/components/WorkContextBar.vue', () => ({
  default: { name: 'WorkContextBar', template: '<div class="work-context-bar-stub" />' },
}))
vi.mock('@/components/ProjectScopeTreeSelect.vue', () => ({
  default: { name: 'ProjectScopeTreeSelect', template: '<div class="scope-select-stub" />' },
}))
vi.mock('@/components/NavIcon.vue', () => ({
  default: { name: 'NavIcon', props: ['name', 'size'], template: '<span class="nav-icon-stub" />' },
}))

const stubs = {
  [NLayout.name]: { template: '<div class="n-layout"><slot /></div>' },
  [NLayoutHeader.name]: { template: '<div class="n-layout-header"><slot /></div>' },
  [NLayoutSider.name]: {
    props: ['collapsed', 'width', 'collapsedWidth'],
    template: '<div class="n-layout-sider"><slot /></div>',
  },
  [NLayoutContent.name]: { template: '<div class="n-layout-content"><slot /></div>' },
  [NMenu.name]: {
    props: ['value', 'options', 'collapsed', 'expandedKeys'],
    template: '<div class="n-menu" :data-value="value"><div v-for="opt in options" :key="opt.key" class="menu-item">{{ opt.label || opt.key }}</div></div>',
  },
  [NButton.name]: {
    props: ['quaternary', 'circle'],
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NAvatar.name]: { template: '<div class="n-avatar"><slot /></div>' },
}

function mountShell() {
  return mountWithPlugins(AppShell, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('AppShell', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockReplace.mockClear()
    mockRoute.name = 'dashboard'
    breakpointState.isMobile = false
    breakpointState.isDesktop = true
    authState.isLoggedIn = true
    authState.user = { display_name: '张三' }
    authState.logout.mockClear()
    capState.bootstrap.mockClear()
    navState.reload.mockClear()
  })

  it('渲染品牌标识"智造系统"', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.sidebar-brand').exists()).toBe(true)
    expect(wrapper.text()).toContain('智造系统')
  })

  it('渲染顶栏标题（桌面端）', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.topbar-title').exists()).toBe(true)
    expect(wrapper.text()).toContain('智造全链路管控系统')
  })

  it('渲染用户名（桌面端）', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.user-name').exists()).toBe(true)
    expect(wrapper.text()).toContain('张三')
  })

  it('渲染退出按钮', () => {
    const wrapper = mountShell()
    const logoutBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('退出'))
    expect(logoutBtn).toBeTruthy()
  })

  it('点击退出按钮调用 auth.logout 和 router.replace', async () => {
    const wrapper = mountShell()
    const logoutBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('退出'))
    await logoutBtn!.trigger('click')
    expect(authState.logout).toHaveBeenCalled()
    expect(mockReplace).toHaveBeenCalledWith({ name: 'login' })
  })

  it('渲染菜单导航', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.n-menu').exists()).toBe(true)
    // group 类型的 label 是字符串，直接渲染
    expect(wrapper.text()).toContain('采购')
    // item 类型的 label 是渲染函数，NMenu stub 渲染 key
    const menuItems = wrapper.findAll('.menu-item')
    expect(menuItems.length).toBeGreaterThan(0)
  })

  it('渲染 RouterView', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.router-view-stub').exists()).toBe(true)
  })

  it('渲染 WorkContextBar', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.work-context-bar-stub').exists()).toBe(true)
  })

  it('渲染 ProjectScopeTreeSelect', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.scope-select-stub').exists()).toBe(true)
  })

  it('onMounted 时调用 capStore.bootstrap 和 navigation.reload', () => {
    mountShell()
    expect(capState.bootstrap).toHaveBeenCalled()
    expect(navState.reload).toHaveBeenCalled()
  })

  it('桌面端不渲染底部导航', () => {
    const wrapper = mountShell()
    expect(wrapper.find('.app-bottom-nav').exists()).toBe(false)
  })

  it('移动端渲染底部导航', () => {
    breakpointState.isMobile = true
    breakpointState.isDesktop = false
    const wrapper = mountShell()
    const bottomNav = wrapper.find('.app-bottom-nav')
    expect(bottomNav.exists()).toBe(true)
    const items = bottomNav.findAll('.bottom-nav-item')
    expect(items).toHaveLength(4)
  })

  it('移动端点击底部导航"首页"调用 router.push', async () => {
    breakpointState.isMobile = true
    breakpointState.isDesktop = false
    const wrapper = mountShell()
    const items = wrapper.findAll('.bottom-nav-item')
    const dashboardBtn = items[0]
    await dashboardBtn.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('移动端点击底部导航"更多"打开侧边栏', async () => {
    breakpointState.isMobile = true
    breakpointState.isDesktop = false
    const wrapper = mountShell()
    const items = wrapper.findAll('.bottom-nav-item')
    const moreBtn = items[3]
    await moreBtn.trigger('click')
    // "更多"按钮应该打开侧边栏（sidebarVisible = true）
    // 侧边栏 overlay 应该出现
    expect(wrapper.find('.app-sidebar-overlay').exists()).toBe(true)
  })

  it('点击切换菜单按钮切换折叠状态（桌面端）', async () => {
    const wrapper = mountShell()
    // 点击前 brand-text 存在
    expect(wrapper.find('.brand-text').exists()).toBe(true)
    // 通过 NButton stub 的组件实例直接 emit click 事件
    const appShell = wrapper.findComponent(AppShell)
    const navButtons = appShell.findAllComponents(NButton)
    // 第一个 NButton 是切换菜单按钮（在 topbar-left 中）
    expect(navButtons.length).toBeGreaterThan(0)
    navButtons[0].vm.$emit('click')
    await nextTick()
    // collapsed=true 且 isDesktop=true 时，brand-text 隐藏
    expect(wrapper.find('.brand-text').exists()).toBe(false)
  })

  it('activeKey 根据 route.name 计算', () => {
    mockRoute.name = 'purchase-orders'
    const wrapper = mountShell()
    const menu = wrapper.find('.n-menu')
    expect(menu.attributes('data-value')).toBe('purchase-orders')
  })

  it('activeKey 根据 detailMenuMap 映射', () => {
    mockRoute.name = 'purchase-order-detail'
    const wrapper = mountShell()
    const menu = wrapper.find('.n-menu')
    // detail -> list 映射
    expect(menu.attributes('data-value')).toBe('purchase-orders')
  })

  it('移动端不显示顶栏标题', () => {
    breakpointState.isMobile = true
    breakpointState.isDesktop = false
    const wrapper = mountShell()
    expect(wrapper.find('.topbar-title').exists()).toBe(false)
  })

  it('移动端不显示用户名', () => {
    breakpointState.isMobile = true
    breakpointState.isDesktop = false
    const wrapper = mountShell()
    expect(wrapper.find('.user-name').exists()).toBe(false)
  })

  it('NAvatar 显示用户名首字母', () => {
    const wrapper = mountShell()
    const avatar = wrapper.find('.n-avatar')
    expect(avatar.exists()).toBe(true)
    expect(avatar.text()).toContain('张')
  })

  it('NAvatar 无用户名时显示默认字母 A', () => {
    authState.user = null as any
    const wrapper = mountShell()
    const avatar = wrapper.find('.n-avatar')
    expect(avatar.text()).toContain('A')
  })

  describe('登录后固定定位', () => {
    it('登录后顶栏应用 is-sticky 类（桌面端）', () => {
      authState.isLoggedIn = true
      const wrapper = mountShell()
      const topbar = wrapper.find('.app-topbar')
      expect(topbar.exists()).toBe(true)
      expect(topbar.classes()).toContain('is-sticky')
    })

    it('未登录时不应用 is-sticky 类', () => {
      authState.isLoggedIn = false
      const wrapper = mountShell()
      const topbar = wrapper.find('.app-topbar')
      expect(topbar.classes()).not.toContain('is-sticky')
    })

    it('登录后侧边栏应用 is-sticky 类（桌面端）', () => {
      authState.isLoggedIn = true
      const wrapper = mountShell()
      const sidebar = wrapper.find('.app-sidebar')
      expect(sidebar.exists()).toBe(true)
      expect(sidebar.classes()).toContain('is-sticky')
    })

    it('登录后内容区应用 is-sticky 类（桌面端）', () => {
      authState.isLoggedIn = true
      const wrapper = mountShell()
      const content = wrapper.find('.app-content')
      expect(content.exists()).toBe(true)
      expect(content.classes()).toContain('is-sticky')
    })

    it('桌面端登录后内容区应用 is-sidebar-collapsed 类（折叠时）', async () => {
      authState.isLoggedIn = true
      const wrapper = mountShell()
      const appShell = wrapper.findComponent(AppShell)
      const navButtons = appShell.findAllComponents(NButton)
      navButtons[0].vm.$emit('click')
      await nextTick()
      const content = wrapper.find('.app-content')
      expect(content.classes()).toContain('is-sidebar-collapsed')
    })

    it('移动端登录后顶栏应用 is-sticky 类', () => {
      authState.isLoggedIn = true
      breakpointState.isMobile = true
      breakpointState.isDesktop = false
      const wrapper = mountShell()
      const topbar = wrapper.find('.app-topbar')
      expect(topbar.classes()).toContain('is-sticky')
    })

    it('移动端登录后侧边栏应用 is-sticky 类', () => {
      authState.isLoggedIn = true
      breakpointState.isMobile = true
      breakpointState.isDesktop = false
      const wrapper = mountShell()
      const sidebar = wrapper.find('.app-sidebar')
      expect(sidebar.classes()).toContain('is-sticky')
    })
  })
})
