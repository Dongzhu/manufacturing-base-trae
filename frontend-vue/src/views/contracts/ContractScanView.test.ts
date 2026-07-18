import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NTag, NDataTable, NSpin, NSpace, NEmpty, NCard, NUpload,
  NPopconfirm, NDescriptions, NDescriptionsItem,
} from 'naive-ui'
import ContractScanView from './ContractScanView.vue'

const mockPush = vi.fn()

const { state, listOCRFn, scanUploadFn, applyOCRFn } = vi.hoisted(() => ({
  state: {
    ocrResults: [] as any[],
    throwError: false,
  },
  listOCRFn: vi.fn(async () => []),
  scanUploadFn: vi.fn(async () => ({ data: null })),
  applyOCRFn: vi.fn(async () => ({})),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { id: 'c-1' } }),
  useRouter: () => ({ push: mockPush }),
}))

vi.mock('@/api/contract', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listContractOCRResults: (...args: any[]) => {
      if (state.throwError) return Promise.reject(new Error('网络错误'))
      return listOCRFn(...args)
    },
    scanUploadContract: (...args: any[]) => scanUploadFn(...args),
    applyContractOCRResult: (...args: any[]) => applyOCRFn(...args),
  }
})

const stubs = {
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NDataTable.name]: { props: ['data'], template: '<div class="n-data-table"><div v-for="(r,i) in data" :key="i" class="data-row">{{ r.id }}</div></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NEmpty.name]: { props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
  [NCard.name]: { props: ['title'], template: '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot name="header-extra" /><slot /></div>' },
  [NUpload.name]: { template: '<div class="n-upload"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item"><span class="desc-label">{{ label }}</span><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(ContractScanView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ContractScanView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listOCRFn.mockClear()
    scanUploadFn.mockClear()
    applyOCRFn.mockClear()
    state.ocrResults = []
    state.throwError = false
    listOCRFn.mockResolvedValue([])
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('纸质合同扫描')
    expect(text).toContain('OCR 结构化')
  })

  it('渲染返回编辑与刷新状态按钮', () => {
    const wrapper = mountView()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('返回编辑'))).toBe(true)
    expect(btns.some((b) => b.text().includes('刷新状态'))).toBe(true)
  })

  it('渲染扫描上传卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('扫描上传')
    expect(wrapper.find('.n-upload').exists()).toBe(true)
  })

  it('点击返回编辑跳转路由', async () => {
    const wrapper = mountView()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回编辑'))
    await backBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-editor', params: { id: 'c-1' } })
  })

  it('onMounted 调用 listContractOCRResults', async () => {
    mountView()
    await flushPromises()
    expect(listOCRFn).toHaveBeenCalledWith('c-1')
  })

  it('空 OCR 结果时渲染 NEmpty', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
    expect(wrapper.find('.n-empty').text()).toContain('暂无 OCR 识别记录')
  })

  it('有 OCR 结果时渲染数据表格', async () => {
    state.ocrResults = [
      { id: 'ocr-1', ocr_status: 'completed', confidence: 95.5, ocr_source: 'tencent', file_hash: 'abc123def456', processed_at: '2024-01-01T10:00:00Z' },
    ]
    listOCRFn.mockResolvedValue(state.ocrResults)
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.data-row').text()).toContain('ocr-1')
  })

  it('listContractOCRResults 失败时不崩溃', async () => {
    state.throwError = true
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.page').exists()).toBe(true)
  })

  it('渲染 OCR 识别结果列表卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('OCR 识别结果列表')
  })

  it('点击刷新状态重新调用 listContractOCRResults', async () => {
    state.ocrResults = [
      { id: 'ocr-1', ocr_status: 'completed', confidence: 95, ocr_source: 'tencent', file_hash: 'abc', processed_at: '2024-01-01T10:00:00Z' },
    ]
    listOCRFn.mockResolvedValue(state.ocrResults)
    const wrapper = mountView()
    await flushPromises()
    listOCRFn.mockClear()
    const refreshBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('刷新状态'))
    await refreshBtn!.trigger('click')
    await flushPromises()
    expect(listOCRFn).toHaveBeenCalled()
  })
})
