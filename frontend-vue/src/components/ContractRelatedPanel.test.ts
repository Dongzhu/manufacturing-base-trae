import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import ContractRelatedPanel from './ContractRelatedPanel.vue'
import { mountWithPlugins } from '@/test-utils'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const mockListContracts = vi.fn()
const mockContractAction = vi.fn()
vi.mock('@/api/contract', () => ({
  listContracts: (...args: unknown[]) => mockListContracts(...args),
  contractAction: (...args: unknown[]) => mockContractAction(...args),
  CONTRACT_TYPES: { sales: '销售合同', purchase: '采购合同' },
  CONTRACT_STATUS: {
    draft: { label: '草稿', type: 'default' },
    pending: { label: '待签', type: 'info' },
    signed: { label: '已签', type: 'success' },
  },
}))

beforeEach(() => {
  mockPush.mockClear()
  mockListContracts.mockReset()
  mockContractAction.mockReset()
})

describe('ContractRelatedPanel', () => {
  it('无任何 id 时不渲染', () => {
    const wrapper = mountWithPlugins(ContractRelatedPanel, { props: {} })
    expect(wrapper.find('.contract-panel').exists()).toBe(false)
  })

  it('有 correlationId 时渲染面板', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.find('.contract-panel').exists()).toBe(true)
    expect(wrapper.text()).toContain('关联合同')
  })

  it('自定义 title 渲染', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1', title: '销售合同' },
    })
    await nextTick()
    expect(wrapper.text()).toContain('销售合同')
  })

  it('无合同时显示空状态', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('暂无关联合同')
  })

  it('有合同时渲染数据表格', async () => {
    mockListContracts.mockResolvedValue({
      data: {
        items: [
          {
            id: 'ct1',
            contract_no: 'HT-001',
            title: '采购合同A',
            contract_type: 'purchase',
            status: 'signed',
          },
        ],
      },
    })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('HT-001')
    expect(wrapper.text()).toContain('采购合同A')
    expect(wrapper.text()).toContain('采购合同')
    expect(wrapper.text()).toContain('已签')
  })

  it('excludeId 过滤指定合同', async () => {
    mockListContracts.mockResolvedValue({
      data: {
        items: [
          { id: 'ct1', contract_no: 'HT-001', title: 'A', contract_type: 'sales', status: 'signed' },
          { id: 'ct2', contract_no: 'HT-002', title: 'B', contract_type: 'sales', status: 'signed' },
        ],
      },
    })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1', excludeId: 'ct1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).not.toContain('HT-001')
    expect(wrapper.text()).toContain('HT-002')
  })

  it('点击「合同中心」跳转', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1' },
    })
    await nextTick()
    await nextTick()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('合同中心'))
    expect(btn).toBeTruthy()
    if (btn) {
      await btn.trigger('click')
    }
    expect(mockPush).toHaveBeenCalledWith(expect.objectContaining({ name: 'contracts' }))
  })

  it('load 失败时 items 为空', async () => {
    mockListContracts.mockRejectedValue(new Error('network'))
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('暂无关联合同')
  })

  it('referenceType + referenceId 组合查询', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { referenceType: 'order', referenceId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(mockListContracts).toHaveBeenCalledWith(
      expect.objectContaining({
        reference_type: 'order',
        reference_id: 'o1',
      }),
    )
  })

  it('projectId 查询', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { projectId: 'p1' },
    })
    await nextTick()
    await nextTick()
    expect(mockListContracts).toHaveBeenCalledWith(
      expect.objectContaining({ project_id: 'p1' }),
    )
  })

  it('batchId 查询', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { batchId: 'b1' },
    })
    await nextTick()
    await nextTick()
    expect(mockListContracts).toHaveBeenCalledWith(
      expect.objectContaining({ batch_id: 'b1' }),
    )
  })

  it('stage 参数传递', async () => {
    mockListContracts.mockResolvedValue({ data: { items: [] } })
    const wrapper = mountWithPlugins(ContractRelatedPanel, {
      props: { correlationId: 'c1', stage: 'production' },
    })
    await nextTick()
    await nextTick()
    expect(mockListContracts).toHaveBeenCalledWith(
      expect.objectContaining({ stage: 'production' }),
    )
  })
})
