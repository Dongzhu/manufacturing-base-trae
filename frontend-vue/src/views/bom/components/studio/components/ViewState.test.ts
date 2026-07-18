/**
 * ViewState 组件测试
 *
 * 覆盖：loading/error/empty 三种状态切换
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import ViewState from './ViewState.vue'

describe('ViewState', () => {
  it('默认状态渲染空容器', () => {
    const wrapper = mount(ViewState, {
      props: { loading: false, error: null, empty: false },
    })
    expect(wrapper.find('.view-state-container').exists()).toBe(true)
    expect(wrapper.find('.loading-state').exists()).toBe(false)
    expect(wrapper.find('.error-state').exists()).toBe(false)
    expect(wrapper.find('.empty-state').exists()).toBe(false)
  })

  it('loading 状态显示旋转图标与文本', () => {
    const wrapper = mount(ViewState, {
      props: { loading: true, loadingText: '加载中...' },
    })
    expect(wrapper.find('.loading-state').exists()).toBe(true)
    expect(wrapper.text()).toContain('加载中...')
  })

  it('error 状态显示错误信息和重试按钮', () => {
    const wrapper = mount(ViewState, {
      props: { error: '网络异常' },
    })
    expect(wrapper.find('.error-state').exists()).toBe(true)
    expect(wrapper.text()).toContain('网络异常')
    const retryBtn = wrapper.find('button')
    expect(retryBtn.exists()).toBe(true)
  })

  it('empty 状态显示空数据提示', () => {
    const wrapper = mount(ViewState, {
      props: { empty: true, emptyDescription: '暂无 BOM 数据' },
    })
    expect(wrapper.find('.empty-state').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无 BOM 数据')
  })

  it('重试按钮点击触发 retry 事件', async () => {
    const wrapper = mount(ViewState, {
      props: { error: '加载失败' },
    })
    await wrapper.find('button').trigger('click')
    expect(wrapper.emitted('retry')).toBeTruthy()
  })

  it('loading 优先级高于 error', () => {
    const wrapper = mount(ViewState, {
      props: { loading: true, error: '网络错误' },
    })
    expect(wrapper.find('.loading-state').exists()).toBe(true)
    expect(wrapper.find('.error-state').exists()).toBe(false)
  })
})
