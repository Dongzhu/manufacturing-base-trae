import { describe, it, expect } from 'vitest'
import { nextTick } from 'vue'
import ReviseAction from './ReviseAction.vue'
import { mountWithPlugins } from '@/test-utils'

describe('ReviseAction', () => {
  it('渲染默认按钮文案「退回修正」', () => {
    const wrapper = mountWithPlugins(ReviseAction)
    const btn = wrapper.find('button')
    expect(btn.text()).toContain('退回修正')
  })

  it('自定义 label', () => {
    const wrapper = mountWithPlugins(ReviseAction, {
      props: { label: '驳回' },
    })
    expect(wrapper.find('button').text()).toContain('驳回')
  })

  it('disabled 时按钮禁用', () => {
    const wrapper = mountWithPlugins(ReviseAction, {
      props: { disabled: true },
    })
    expect(wrapper.find('button').attributes('disabled')).toBeDefined()
  })

  it('loading 时按钮显示加载状态', () => {
    const wrapper = mountWithPlugins(ReviseAction, {
      props: { loading: true },
    })
    const btn = wrapper.find('button')
    expect(btn.classes().some((c) => c.includes('loading'))).toBe(true)
  })

  it('点击按钮打开 modal', async () => {
    const wrapper = mountWithPlugins(ReviseAction)
    const comp = wrapper.findComponent(ReviseAction)
    await wrapper.find('button').trigger('click')
    await nextTick()
    expect((comp.vm as any).show).toBe(true)
  })

  it('open 方法暴露给父组件', () => {
    const wrapper = mountWithPlugins(ReviseAction)
    const vm = wrapper.findComponent(ReviseAction).vm as any
    expect(vm.open).toBeTypeOf('function')
  })

  it('输入修正原因并提交触发 revise 事件', async () => {
    const wrapper = mountWithPlugins(ReviseAction)
    const comp = wrapper.findComponent(ReviseAction)
    const vm = comp.vm as any
    vm.open()
    await nextTick()
    vm.reason = '数据错误'
    vm.submit()
    await nextTick()
    expect(comp.emitted('revise')).toBeTruthy()
    expect(comp.emitted('revise')![0]).toEqual(['数据错误'])
  })

  it('open 重置 reason 为空字符串', async () => {
    const wrapper = mountWithPlugins(ReviseAction)
    const vm = wrapper.findComponent(ReviseAction).vm as any
    vm.reason = '残留原因'
    vm.open()
    expect(vm.reason).toBe('')
    expect(vm.show).toBe(true)
  })
})
