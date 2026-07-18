import { describe, it, expect, vi, beforeEach } from 'vitest'
import { NButton, NSpace } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import NotFoundView from './NotFoundView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
}))

function mountNotFound() {
  return mountWithPlugins(NotFoundView, {
    global: {
      stubs: {
        [NButton.name]: {
          template: '<button class="n-button" @click="$emit(\'click\')"><slot/></button>',
        },
        [NSpace.name]: { template: '<div class="n-space"><slot/></div>' },
      },
    },
  })
}

describe('views/NotFoundView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('渲染 404 错误码', () => {
    const wrapper = mountNotFound()
    expect(wrapper.html()).toContain('404')
  })

  it('渲染错误消息', () => {
    const wrapper = mountNotFound()
    expect(wrapper.html()).toContain('页面未找到')
  })

  it('渲染错误提示', () => {
    const wrapper = mountNotFound()
    expect(wrapper.html()).toContain('您访问的页面不存在或已被移除')
  })

  it('渲染返回首页按钮', () => {
    const wrapper = mountNotFound()
    const buttons = wrapper.findAll('.n-button')
    expect(buttons.length).toBeGreaterThanOrEqual(2)
    expect(buttons[0].text()).toContain('返回首页')
  })

  it('渲染返回上一页按钮', () => {
    const wrapper = mountNotFound()
    const buttons = wrapper.findAll('.n-button')
    expect(buttons[1].text()).toContain('返回上一页')
  })

  it('点击返回首页按钮调用 router.push({ name: dashboard })', async () => {
    const wrapper = mountNotFound()
    const buttons = wrapper.findAll('.n-button')
    await buttons[0].trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('点击返回上一页按钮调用 router.back()', async () => {
    const wrapper = mountNotFound()
    const buttons = wrapper.findAll('.n-button')
    await buttons[1].trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('goHome 方法调用 router.push({ name: dashboard })', () => {
    const wrapper = mountNotFound()
    const vm = wrapper.findComponent(NotFoundView).vm as any
    vm.goHome()
    expect(mockPush).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('goBack 方法调用 router.back()', () => {
    const wrapper = mountNotFound()
    const vm = wrapper.findComponent(NotFoundView).vm as any
    vm.goBack()
    expect(mockBack).toHaveBeenCalled()
  })
})
