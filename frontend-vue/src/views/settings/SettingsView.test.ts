import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  NCard, NGrid, NGi, NButton, NSpace, NDescriptions, NDescriptionsItem, NTag,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import SettingsView from './SettingsView.vue'
import { useAuthStore } from '@/stores/auth'
import { createPinia, setActivePinia } from 'pinia'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  return mountWithPlugins(SettingsView, {
    global: {
      stubs: {
        [NCard.name]: NoAttrs(
          '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot /><slot name="header-extra" /></div>',
          ['title', 'bordered', 'hoverable'],
        ),
        [NGrid.name]: NoAttrs('<div class="n-grid"><slot /></div>', ['cols', 'yGap']),
        [NGi.name]: NoAttrs('<div class="n-gi"><slot /></div>'),
        [NButton.name]: NoAttrs(
          '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
        ),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
        [NDescriptions.name]: NoAttrs('<div class="n-descriptions"><slot /></div>'),
        [NDescriptionsItem.name]: NoAttrs(
          '<div class="n-descriptions-item"><label v-if="label">{{ label }}</label><slot /></div>',
          ['label'],
        ),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
      },
    },
  })
}

describe('SettingsView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockPush.mockClear()
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.find('h2').text()).toContain('系统设置')
  })

  it('渲染副标题', () => {
    const wrapper = mountView()
    expect(wrapper.find('.subtitle').text()).toContain('配置管理功能')
  })

  it('渲染 7 个设置卡片', () => {
    const wrapper = mountView()
    const cards = wrapper.findAll('.n-card')
    expect(cards.length).toBe(7)
  })

  it('第一个卡片为组织与用户', () => {
    const wrapper = mountView()
    const titles = wrapper.findAll('.setting-title').map((t) => t.text())
    expect(titles).toContain('组织与用户')
  })

  it('渲染主数据卡片', () => {
    const wrapper = mountView()
    const titles = wrapper.findAll('.setting-title').map((t) => t.text())
    expect(titles).toContain('主数据')
  })

  it('渲染模板与报告卡片', () => {
    const wrapper = mountView()
    const titles = wrapper.findAll('.setting-title').map((t) => t.text())
    expect(titles).toContain('模板与报告')
  })

  it('渲染系统参数卡片', () => {
    const wrapper = mountView()
    const titles = wrapper.findAll('.setting-title').map((t) => t.text())
    expect(titles).toContain('系统参数')
  })

  it('点击按钮跳转对应路由', async () => {
    const wrapper = mountView()
    const buttons = wrapper.findAll('.n-button')
    const userBtn = buttons.find((b) => b.text().includes('查看用户列表'))
    await userBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'settings-users' })
  })

  it('点击角色与权限按钮跳转', async () => {
    const wrapper = mountView()
    const buttons = wrapper.findAll('.n-button')
    const roleBtn = buttons.find((b) => b.text().includes('角色与权限'))
    await roleBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'settings-roles' })
  })

  it('渲染多个操作按钮', () => {
    const wrapper = mountView()
    const buttons = wrapper.findAll('.n-button')
    expect(buttons.length).toBeGreaterThanOrEqual(10)
  })

  it('未登录时不渲染用户信息描述', () => {
    const wrapper = mountView()
    // 未设置 auth.user，setting-user-desc 不渲染
    expect(wrapper.find('.setting-user-desc').exists()).toBe(false)
  })
})
