import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { NButton, NForm, NFormItem, NInput, NCard, NAlert } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import LoginView from './LoginView.vue'

// 用 vi.hoisted 让 mock 工厂能访问动态状态
const { mockPush, mockReplace, mockAuth, routeQueryRef } = vi.hoisted(() => ({
  mockPush: vi.fn(),
  mockReplace: vi.fn(),
  mockAuth: {
    isLoggedIn: false,
    login: vi.fn(),
  },
  routeQueryRef: {} as Record<string, string>,
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, replace: mockReplace }),
  useRoute: () => ({ query: routeQueryRef }),
  RouterLink: { template: '<a><slot/></a>' },
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => mockAuth,
}))

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: { value: false },
    isDesktop: { value: true },
  }),
}))

function mountLogin(query: Record<string, string> = {}) {
  // 清空并设置 routeQueryRef
  for (const k of Object.keys(routeQueryRef)) delete routeQueryRef[k]
  Object.assign(routeQueryRef, query)

  return mountWithPlugins(LoginView, {
    global: {
      stubs: {
        [NCard.name]: { template: '<div class="n-card"><slot/></div>' },
        [NForm.name]: { template: '<form class="n-form"><slot/></form>' },
        [NFormItem.name]: { template: '<div class="n-form-item"><label/><slot/></div>' },
        [NInput.name]: { template: '<input class="n-input" />' },
        [NButton.name]: {
          template: '<button class="n-button" @click="$emit(\'click\')"><slot/></button>',
        },
        [NAlert.name]: { template: '<div class="n-alert"><slot/></div>' },
      },
    },
  })
}

describe('views/LoginView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockAuth.isLoggedIn = false
    mockAuth.login.mockReset()
    // 重置 routeQueryRef
    for (const k of Object.keys(routeQueryRef)) delete routeQueryRef[k]
  })

  it('渲染登录卡片标题', () => {
    const wrapper = mountLogin()
    expect(wrapper.html()).toContain('智造全链路管控系统')
  })

  it('渲染副标题', () => {
    const wrapper = mountLogin()
    expect(wrapper.html()).toContain('智能制造 · 全链路追溯 · 多端协同')
  })

  it('渲染默认账号提示', () => {
    const wrapper = mountLogin()
    expect(wrapper.html()).toContain('admin / admin123')
  })

  it('渲染登录按钮', () => {
    const wrapper = mountLogin()
    const btn = wrapper.find('.login-btn')
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toContain('登')
  })

  it('route.query.expired=1 时渲染会话过期提示', () => {
    const wrapper = mountLogin({ expired: '1' })
    expect(wrapper.html()).toContain('登录已过期')
  })

  it('route.query.reason=permissions_stale 时渲染权限变更提示', () => {
    const wrapper = mountLogin({ reason: 'permissions_stale' })
    expect(wrapper.html()).toContain('权限已变更')
  })

  it('无 query 参数时不渲染任何 alert', () => {
    const wrapper = mountLogin()
    const alerts = wrapper.findAll('.n-alert')
    expect(alerts).toHaveLength(0)
  })

  it('点击登录按钮调用 auth.login', async () => {
    mockAuth.login.mockResolvedValue(undefined)
    const wrapper = mountLogin()
    const form = wrapper.find('form.login-form')
    await form.trigger('submit')
    await flushPromises()
    expect(mockAuth.login).toHaveBeenCalled()
  })

  it('登录成功后调用 message.success 并跳转', async () => {
    mockAuth.login.mockResolvedValue(undefined)
    const wrapper = mountLogin()
    const form = wrapper.find('form.login-form')
    await form.trigger('submit')
    await flushPromises()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('登录成功')
    expect(mockReplace).toHaveBeenCalled()
  })

  it('登录失败时调用 message.error', async () => {
    mockAuth.login.mockRejectedValue(new Error('密码错误'))
    const wrapper = mountLogin()
    const form = wrapper.find('form.login-form')
    await form.trigger('submit')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('密码错误')
  })

  it('登录失败时错误非 Error 实例显示默认文案', async () => {
    mockAuth.login.mockRejectedValue('some string')
    const wrapper = mountLogin()
    const form = wrapper.find('form.login-form')
    await form.trigger('submit')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith(
      '登录失败，请确认数据库与后端服务已启动',
    )
  })

  it('登录期间 loading=true', async () => {
    let resolveLogin: (v: unknown) => void
    mockAuth.login.mockReturnValue(new Promise((r) => { resolveLogin = r }))
    const wrapper = mountLogin()
    const form = wrapper.find('form.login-form')
    await form.trigger('submit')
    await flushPromises()
    // loading 期间检查 loading 状态（通过 vm 访问）
    const comp = wrapper.findComponent(LoginView)
    const vm = comp.vm as any
    expect(vm.loading).toBe(true)
    resolveLogin!(undefined)
    await flushPromises()
    expect(vm.loading).toBe(false)
  })

  it('handleLogin 调用 auth.login 时传入表单用户名和密码', async () => {
    mockAuth.login.mockResolvedValue(undefined)
    const wrapper = mountLogin()
    const comp = wrapper.findComponent(LoginView)
    const vm = comp.vm as any
    vm.form.username = 'alice'
    vm.form.password = 'secret'
    await vm.handleLogin()
    expect(mockAuth.login).toHaveBeenCalledWith('alice', 'secret')
  })

  it('goDashboard 带 redirect 参数且为安全路径时跳转到 redirect', async () => {
    mockAuth.login.mockResolvedValue(undefined)
    const wrapper = mountLogin({ redirect: '/settings' })
    const comp = wrapper.findComponent(LoginView)
    const vm = comp.vm as any
    await vm.handleLogin()
    expect(mockReplace).toHaveBeenCalledWith('/settings')
  })

  it('goDashboard 带 redirect=/login 时不跳转到 redirect，而是到 dashboard', async () => {
    mockAuth.login.mockResolvedValue(undefined)
    const wrapper = mountLogin({ redirect: '/login' })
    const comp = wrapper.findComponent(LoginView)
    const vm = comp.vm as any
    await vm.handleLogin()
    expect(mockReplace).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('goDashboard 带 redirect=//evil.com 时拒绝跳转到 dashboard', async () => {
    mockAuth.login.mockResolvedValue(undefined)
    const wrapper = mountLogin({ redirect: '//evil.com' })
    const comp = wrapper.findComponent(LoginView)
    const vm = comp.vm as any
    await vm.handleLogin()
    expect(mockReplace).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('goDashboard 无 redirect 参数时跳转到 dashboard', async () => {
    mockAuth.login.mockResolvedValue(undefined)
    const wrapper = mountLogin()
    const comp = wrapper.findComponent(LoginView)
    const vm = comp.vm as any
    await vm.handleLogin()
    expect(mockReplace).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('组件挂载时若已登录则跳转到 dashboard', async () => {
    mockAuth.isLoggedIn = true
    mountLogin()
    await flushPromises()
    expect(mockReplace).toHaveBeenCalled()
  })
})
