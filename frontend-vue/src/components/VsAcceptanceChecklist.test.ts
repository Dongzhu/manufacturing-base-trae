import { describe, it, expect, vi, beforeEach } from 'vitest'
import { NDataTable, NTag } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import VsAcceptanceChecklist from './VsAcceptanceChecklist.vue'

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountChecklist(props: Record<string, unknown> = {}) {
  return mountWithPlugins(VsAcceptanceChecklist, {
    props: {
      extData: null,
      ...props,
    },
    global: {
      stubs: {
        [NDataTable.name]: NoAttrs(
          '<div class="n-data-table" :data="JSON.stringify(data)" :columns="JSON.stringify(columns)"><slot /></div>',
          ['data', 'columns'],
        ),
        [NTag.name]: NoAttrs('<span class="n-tag" :type="type"><slot /></span>', ['type']),
      },
    },
  })
}

describe('VsAcceptanceChecklist', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('extData 为 null 时不渲染面板', () => {
    const wrapper = mountChecklist({ extData: null })
    expect(wrapper.find('.vs-acceptance-panel').exists()).toBe(false)
  })

  it('extData 为 undefined 时不渲染面板', () => {
    const wrapper = mountChecklist({ extData: undefined })
    expect(wrapper.find('.vs-acceptance-panel').exists()).toBe(false)
  })

  it('extData 为空对象时不渲染面板', () => {
    const wrapper = mountChecklist({ extData: {} })
    expect(wrapper.find('.vs-acceptance-panel').exists()).toBe(false)
  })

  it('默认 standard 为 DL/T 283.3-2018', () => {
    const wrapper = mountChecklist({
      extData: { installation_checks: [{ item: 'x', result: '合格' }] },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.standard).toBe('DL/T 283.3-2018')
    expect(wrapper.html()).toContain('DL/T 283.3-2018')
  })

  it('自定义 acceptance_standard', () => {
    const wrapper = mountChecklist({
      extData: {
        acceptance_standard: 'GB/T 1234-2020',
        installation_checks: [{ item: 'x', result: '合格' }],
      },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.standard).toBe('GB/T 1234-2020')
    expect(wrapper.html()).toContain('GB/T 1234-2020')
  })

  it('有 installation_checks 时渲染设备安装检查表', () => {
    const wrapper = mountChecklist({
      extData: {
        installation_checks: [
          { item: '摄像头', location: 'A区', fix_method: '壁装', wiring: '规范', result: '合格' },
        ],
      },
    })
    expect(wrapper.find('.vs-acceptance-panel').exists()).toBe(true)
    expect(wrapper.html()).toContain('设备安装检查表')
  })

  it('有 function_tests 时渲染系统功能测试表', () => {
    const wrapper = mountChecklist({
      extData: {
        function_tests: [
          { item: '录像', method: '持续录像', expected: '正常', actual: '正常', result: '合格' },
        ],
      },
    })
    expect(wrapper.find('.vs-acceptance-panel').exists()).toBe(true)
    expect(wrapper.html()).toContain('系统功能测试表')
  })

  it('有 image_quality_tests 时渲染图像质量测试表', () => {
    const wrapper = mountChecklist({
      extData: {
        image_quality_tests: [
          { point: '中心', resolution: '4K', color: '良好', low_light: '清晰', result: '合格' },
        ],
      },
    })
    expect(wrapper.find('.vs-acceptance-panel').exists()).toBe(true)
    expect(wrapper.html()).toContain('图像质量测试表')
  })

  it('有 storage_tests 时渲染存储功能测试表', () => {
    const wrapper = mountChecklist({
      extData: {
        storage_tests: [
          { item: '硬盘录像', duration: '30天', policy: '循环覆盖', playback: '流畅', result: '合格' },
        ],
      },
    })
    expect(wrapper.find('.vs-acceptance-panel').exists()).toBe(true)
    expect(wrapper.html()).toContain('存储功能测试表')
  })

  it('show 在所有数组为空时为 false', () => {
    const wrapper = mountChecklist({ extData: {} })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.show).toBe(false)
  })

  it('show 在有数据时为 true', () => {
    const wrapper = mountChecklist({
      extData: { installation_checks: [{ item: 'x' }] },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.show).toBe(true)
  })

  it('installationChecks 返回数组', () => {
    const wrapper = mountChecklist({
      extData: {
        installation_checks: [{ item: 'a' }, { item: 'b' }],
      },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.installationChecks).toHaveLength(2)
  })

  it('installationChecks 处理非数组返回空数组', () => {
    const wrapper = mountChecklist({
      extData: { installation_checks: 'not an array' },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.installationChecks).toEqual([])
  })

  it('functionTests 处理 undefined 返回空数组', () => {
    const wrapper = mountChecklist({
      extData: { installation_checks: [{ item: 'x' }] },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.functionTests).toEqual([])
    expect(vm.imageQualityTests).toEqual([])
    expect(vm.storageTests).toEqual([])
  })

  it('四类数据同时存在时渲染全部四个表格', () => {
    const wrapper = mountChecklist({
      extData: {
        installation_checks: [{ item: 'a', result: '合格' }],
        function_tests: [{ item: 'b', result: '合格' }],
        image_quality_tests: [{ point: 'c', result: '不合格' }],
        storage_tests: [{ item: 'd', result: '合格' }],
      },
    })
    const html = wrapper.html()
    expect(html).toContain('设备安装检查表')
    expect(html).toContain('系统功能测试表')
    expect(html).toContain('图像质量测试表')
    expect(html).toContain('存储功能测试表')
  })

  it('渲染 NDataTable 子组件', () => {
    const wrapper = mountChecklist({
      extData: { installation_checks: [{ item: 'x', result: '合格' }] },
    })
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('standard 为非字符串时强制转为字符串', () => {
    const wrapper = mountChecklist({
      extData: {
        acceptance_standard: 12345,
        installation_checks: [{ item: 'x' }],
      },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.standard).toBe('12345')
  })

  it('acceptance_standard 为 null 时回退到默认标准', () => {
    const wrapper = mountChecklist({
      extData: {
        acceptance_standard: null,
        installation_checks: [{ item: 'x' }],
      },
    })
    const comp = wrapper.findComponent(VsAcceptanceChecklist)
    const vm = comp.vm as any
    expect(vm.standard).toBe('DL/T 283.3-2018')
  })

  it('标题包含 DL/T 283.3 验收检测表', () => {
    const wrapper = mountChecklist({
      extData: { installation_checks: [{ item: 'x' }] },
    })
    expect(wrapper.html()).toContain('DL/T 283.3 验收检测表')
  })
})
