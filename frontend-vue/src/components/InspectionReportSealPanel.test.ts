import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NEmpty, NSelect, NSwitch } from 'naive-ui'
import InspectionReportSealPanel from './InspectionReportSealPanel.vue'
import { mountWithPlugins } from '@/test-utils'

const mockListSeals = vi.fn()
vi.mock('@/api/signature', async () => {
  const actual = await vi.importActual<typeof import('@/api/signature')>('@/api/signature')
  return {
    ...actual,
    listSeals: (...args: unknown[]) => mockListSeals(...args),
  }
})

beforeEach(() => {
  document.body.innerHTML = ''
  mockListSeals.mockReset()
  mockListSeals.mockResolvedValue([])
})

afterEach(() => {
  document.body.innerHTML = ''
})

function makeSeal(overrides: Record<string, unknown> = {}) {
  return {
    id: 'seal-1',
    seal_name: '公司公章',
    seal_type: 'company',
    image_url: 'http://example.com/seal.png',
    mime_type: 'image/png',
    file_size: 1024,
    is_default: true,
    is_active: true,
    width: 200,
    height: 200,
    position_x: 0,
    position_y: 0,
    rotation: 0,
    opacity: 1,
    created_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-01T00:00:00Z',
    ...overrides,
  }
}

function mountPanel(props: Record<string, unknown> = {}) {
  return mountWithPlugins(InspectionReportSealPanel, {
    props: {
      entityId: 'insp-1',
      documentType: 'inspection_report',
      readonly: false,
      ...props,
    },
    global: {
      stubs: {
        [NEmpty.name]: { template: '<div class="n-empty-stub"><slot /></div>' },
        [NSelect.name]: { template: '<div class="n-select-stub"></div>' },
        [NSwitch.name]: { template: '<div class="n-switch-stub"></div>' },
      },
    },
  })
}

async function waitForLoad() {
  await new Promise(r => setTimeout(r, 50))
}

describe('InspectionReportSealPanel', () => {
  it('渲染面板标题"印章配置"', () => {
    const wrapper = mountPanel()
    expect(wrapper.find('.seal-panel__header h4').text()).toBe('印章配置')
  })

  it('渲染"启用印章"开关字段', () => {
    const wrapper = mountPanel()
    expect(wrapper.text()).toContain('启用印章')
    expect(wrapper.find('.n-switch-stub').exists()).toBe(true)
  })

  it('默认未启用印章，显示 NEmpty "未启用印章"', async () => {
    const wrapper = mountPanel()
    await waitForLoad()
    expect(wrapper.find('.n-empty-stub').exists()).toBe(true)
  })

  it('启用印章后显示「选择印章」下拉', async () => {
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    vm.sealEnabled = true
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('选择印章')
    expect(wrapper.findAll('.n-select-stub').length).toBeGreaterThanOrEqual(1)
  })

  it('onMounted 调用 listSeals', async () => {
    mountPanel()
    await waitForLoad()
    expect(mockListSeals).toHaveBeenCalled()
  })

  it('loadSeals 失败时 message.error 显示错误信息', async () => {
    mockListSeals.mockRejectedValue(new Error('网络错误'))
    const wrapper = mountPanel()
    await waitForLoad()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('网络错误')
  })

  it('loadSeals 失败时非 Error 对象显示「加载印章失败」', async () => {
    mockListSeals.mockRejectedValue('some string error')
    const wrapper = mountPanel()
    await waitForLoad()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载印章失败')
  })

  it('loadSeals 成功后填充 seals', async () => {
    mockListSeals.mockResolvedValue([makeSeal(), makeSeal({ id: 'seal-2' })])
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.seals).toHaveLength(2)
  })

  it('loadSeals 接受数组格式返回', async () => {
    mockListSeals.mockResolvedValue([makeSeal()])
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.seals).toHaveLength(1)
  })

  it('loadSeals 接受 { data: [...] } 格式返回', async () => {
    mockListSeals.mockResolvedValue({ data: [makeSeal(), makeSeal({ id: 'seal-2' })] })
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.seals).toHaveLength(2)
  })

  it('loadSeals 成功后 loading 状态正确恢复', async () => {
    mockListSeals.mockResolvedValue([])
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.loading).toBe(false)
  })

  it('sealOptions 只显示 is_active=true 的印章', async () => {
    mockListSeals.mockResolvedValue([
      makeSeal({ id: 'active-1', is_active: true, seal_name: 'active' }),
      makeSeal({ id: 'inactive-1', is_active: false, seal_name: 'inactive' }),
    ])
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.sealOptions).toHaveLength(1)
    expect(vm.sealOptions[0].value).toBe('active-1')
  })

  it('sealOptions label 格式为 "seal_name (类型标签)"', async () => {
    mockListSeals.mockResolvedValue([
      makeSeal({ id: 's1', seal_name: '公司章', seal_type: 'company' }),
      makeSeal({ id: 's2', seal_name: '人事章', seal_type: 'personal' }),
      makeSeal({ id: 's3', seal_name: '财务章', seal_type: 'department' }),
    ])
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.sealOptions[0].label).toBe('公司章 (公司章)')
    expect(vm.sealOptions[1].label).toBe('人事章 (人名章)')
    expect(vm.sealOptions[2].label).toBe('财务章 (部门章)')
  })

  it('sealOptions 未知 seal_type 时 label 显示原值', async () => {
    mockListSeals.mockResolvedValue([
      makeSeal({ id: 's1', seal_name: '其他章', seal_type: 'unknown_type' as any }),
    ])
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.sealOptions[0].label).toBe('其他章 (unknown_type)')
  })

  it('loadSeals 可以手动再次调用', async () => {
    mockListSeals.mockResolvedValue([makeSeal()])
    const wrapper = mountPanel()
    await waitForLoad()
    mockListSeals.mockClear()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    await vm.loadSeals()
    expect(mockListSeals).toHaveBeenCalled()
  })

  it('loadSeals 无参数调用', async () => {
    mockListSeals.mockResolvedValue([])
    mountPanel()
    await waitForLoad()
    expect(mockListSeals).toHaveBeenCalledWith()
  })

  it('sealEnabled 默认为 false', async () => {
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.sealEnabled).toBe(false)
  })

  it('selectedSealId 默认为 null', async () => {
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.selectedSealId).toBeNull()
  })

  it('sealOptions 为空时（无 is_active 印章）', async () => {
    mockListSeals.mockResolvedValue([makeSeal({ is_active: false })])
    const wrapper = mountPanel()
    await waitForLoad()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.sealOptions).toEqual([])
  })

  it('seals 默认为空数组', async () => {
    const wrapper = mountPanel()
    const vm = wrapper.findComponent(InspectionReportSealPanel).vm as any
    expect(vm.seals).toEqual([])
  })
})
