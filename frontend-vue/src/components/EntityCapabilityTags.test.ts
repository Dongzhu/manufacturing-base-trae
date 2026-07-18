import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import EntityCapabilityTags from './EntityCapabilityTags.vue'
import { mountWithPlugins } from '@/test-utils'

vi.mock('@/stores/capabilities', () => ({
  useCapabilitiesStore: vi.fn(),
}))

vi.mock('@/config/entityCapabilities', () => ({
  capabilityTags: vi.fn((cap: any) => {
    if (!cap) return []
    return [cap.label, cap.category]
  }),
}))

import { useCapabilitiesStore } from '@/stores/capabilities'
import { capabilityTags } from '@/config/entityCapabilities'

function makeStoreMock(cap: any | null) {
  return {
    bootstrap: vi.fn().mockResolvedValue(undefined),
    resolve: vi.fn().mockReturnValue(cap),
  }
}

describe('EntityCapabilityTags', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('挂载时调用 capStore.bootstrap()', () => {
    const store = makeStoreMock(null)
    vi.mocked(useCapabilitiesStore).mockReturnValue(store as any)
    mountWithPlugins(EntityCapabilityTags, {
      props: { entityKey: 'quality.iqc' },
    })
    expect(store.bootstrap).toHaveBeenCalledTimes(1)
  })

  it('resolve 返回 capability 时渲染 tags', async () => {
    const cap = { label: 'IQC', category: 'quality' }
    const store = makeStoreMock(cap)
    vi.mocked(useCapabilitiesStore).mockReturnValue(store as any)
    const wrapper = mountWithPlugins(EntityCapabilityTags, {
      props: { entityKey: 'quality.iqc' },
    })
    await nextTick()
    expect(store.resolve).toHaveBeenCalledWith('quality.iqc')
    expect(capabilityTags).toHaveBeenCalledWith(cap)
    const tags = wrapper.findAll('.n-tag')
    expect(tags.length).toBe(2)
  })

  it('resolve 返回 null 时不渲染 tags', async () => {
    const store = makeStoreMock(null)
    vi.mocked(useCapabilitiesStore).mockReturnValue(store as any)
    const wrapper = mountWithPlugins(EntityCapabilityTags, {
      props: { entityKey: 'unknown.type' },
    })
    await nextTick()
    expect(wrapper.findAll('.n-tag')).toHaveLength(0)
    expect(wrapper.find('.capability-tags').exists()).toBe(false)
  })

  it('capabilityTags 返回空数组时不渲染', async () => {
    const store = makeStoreMock({ label: '', category: '' })
    vi.mocked(useCapabilitiesStore).mockReturnValue(store as any)
    vi.mocked(capabilityTags).mockReturnValue([])
    const wrapper = mountWithPlugins(EntityCapabilityTags, {
      props: { entityKey: 'quality.iqc' },
    })
    await nextTick()
    expect(wrapper.find('.capability-tags').exists()).toBe(false)
  })
})
