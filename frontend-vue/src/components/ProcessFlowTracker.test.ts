import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, computed } from 'vue'
import { NSelect, NProgress, NTag, NSpace, NButton } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import ProcessFlowTracker from './ProcessFlowTracker.vue'
import { useWorkContextStore } from '@/stores/workContext'
import { STAGE_MAP } from '@/config/processFlow'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

// mock useProcessFlow — 使用真正的 ref 才能触发响应式更新
const prefsRef = ref<any>({
  activeFlowLineId: 'standard',
  trackerMode: 'project',
  selectedProjectId: 'p1',
  selectedBatchId: '',
})
const projectsRef = ref<any[]>([])
const batchesRef = ref<any[]>([])
const loadingRef = ref(false)
const trackerContextRef = ref<any>({
  mode: 'project',
  id: 'p1',
  label: '项目一',
  code: 'PRJ001',
  flowLineId: 'standard',
  currentStage: 'procurement',
  correlationId: 'corr-1',
  status: 'executing',
})
const mockSetFlowLine = vi.fn()
const mockReloadPrefs = vi.fn()
const mockGetTrackerProgress = vi.fn(() => 30)
const mockGetTrackerStages = vi.fn(() => [])

vi.mock('@/composables/useProcessFlow', () => ({
  useProcessFlow: () => ({
    prefs: prefsRef,
    flowLines: [
      { id: 'standard', name: '标准制造交付线', description: '标准十步闭环', stages: [] },
      { id: 'direct-ship', name: '直发调拨线', description: '直发交付', stages: [] },
    ],
    activeFlowLine: computed(() => ({
      id: prefsRef.value.activeFlowLineId,
      name: '标准制造交付线',
      description: '标准十步闭环',
      stages: ['procurement', 'production'],
    })),
    selectedProject: computed(() => projectsRef.value[0] ?? null),
    selectedBatch: computed(() => batchesRef.value[0] ?? null),
    trackerContext: trackerContextRef,
    projects: projectsRef,
    batches: batchesRef,
    loading: loadingRef,
    loadTrackerData: vi.fn(),
    setFlowLine: mockSetFlowLine,
    setTrackerMode: vi.fn(),
    setSelectedProject: vi.fn(),
    setSelectedBatch: vi.fn(),
    reloadPrefs: mockReloadPrefs,
    getTrackerStages: mockGetTrackerStages,
    getTrackerProgress: mockGetTrackerProgress,
  }),
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountTracker(props: Record<string, unknown> = {}) {
  return mountWithPlugins(ProcessFlowTracker, {
    props: {
      embedded: false,
      ...props,
    },
    global: {
      stubs: {
        [NSelect.name]: NoAttrs(
          '<div class="n-select" :value="value" @update:value="$emit(\'update:value\', $event)"></div>',
          ['value'],
        ),
        [NProgress.name]: NoAttrs('<div class="n-progress" :percentage="percentage"></div>', ['percentage']),
        [NTag.name]: NoAttrs('<span class="n-tag" :type="type"><slot /></span>', ['type']),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
        [NButton.name]: NoAttrs(
          '<button class="n-button" @click="$emit(\'click\', $event)"><slot /></button>',
        ),
        ProjectScopeTreeSelect: NoAttrs(
          '<div class="project-scope-tree-select-stub"></div>',
        ),
      },
    },
  })
}

describe('ProcessFlowTracker', () => {
  beforeEach(() => {
    mockPush.mockReset()
    mockSetFlowLine.mockReset()
    mockReloadPrefs.mockReset()
    mockGetTrackerProgress.mockReset()
    mockGetTrackerProgress.mockReturnValue(30)
    prefsRef.value = {
      activeFlowLineId: 'standard',
      trackerMode: 'project',
      selectedProjectId: 'p1',
      selectedBatchId: '',
    }
    projectsRef.value = []
    batchesRef.value = []
    loadingRef.value = false
    trackerContextRef.value = {
      mode: 'project',
      id: 'p1',
      label: '项目一',
      code: 'PRJ001',
      flowLineId: 'standard',
      currentStage: 'procurement',
      correlationId: 'corr-1',
      status: 'executing',
    }
  })

  it('默认 embedded=false', () => {
    const wrapper = mountTracker()
    const comp = wrapper.findComponent(ProcessFlowTracker)
    const vm = comp.vm as any
    expect(vm.embedded).toBe(false)
  })

  it('embedded=true 时根元素有 embedded class', () => {
    const wrapper = mountTracker({ embedded: true })
    expect(wrapper.find('.flow-tracker.embedded').exists()).toBe(true)
  })

  it('embedded=false 时根元素没有 embedded class', () => {
    const wrapper = mountTracker({ embedded: false })
    expect(wrapper.find('.flow-tracker.embedded').exists()).toBe(false)
  })

  it('渲染 ProjectScopeTreeSelect 子组件', () => {
    const wrapper = mountTracker()
    expect(wrapper.find('.project-scope-tree-select-stub').exists()).toBe(true)
  })

  it('embedded=false 时渲染流程主线 NSelect', () => {
    const wrapper = mountTracker({ embedded: false })
    expect(wrapper.find('.n-select').exists()).toBe(true)
  })

  it('embedded=true 时不渲染流程主线 NSelect', () => {
    const wrapper = mountTracker({ embedded: true })
    expect(wrapper.find('.n-select').exists()).toBe(false)
  })

  it('渲染 tracker-title 显示 trackerContext.label', () => {
    const wrapper = mountTracker()
    expect(wrapper.find('.tracker-title').text()).toContain('项目一')
  })

  it('渲染进度条 NProgress', () => {
    const wrapper = mountTracker()
    expect(wrapper.find('.n-progress').exists()).toBe(true)
  })

  it('progress 值来自 getTrackerProgress', () => {
    mockGetTrackerProgress.mockReturnValue(75)
    const wrapper = mountTracker()
    const progressEl = wrapper.find('.n-progress')
    expect(progressEl.attributes('percentage')).toBe('75')
    expect(wrapper.find('.progress-pct').text()).toContain('75')
  })

  it('渲染"进入隔离视图"按钮', () => {
    const wrapper = mountTracker()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('进入隔离视图'))
    expect(btn).toBeTruthy()
  })

  it('渲染"追溯图谱"按钮', () => {
    const wrapper = mountTracker()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('追溯图谱'))
    expect(btn).toBeTruthy()
  })

  it('有 currentStageInfo 时渲染"处理当前工序"按钮', () => {
    const wrapper = mountTracker()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('处理当前工序'))
    expect(btn).toBeTruthy()
  })

  it('点击"追溯图谱"按钮调用 openTrace 跳转', async () => {
    const wrapper = mountTracker()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('追溯图谱'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({
      name: 'trace-graph',
      query: { id: 'corr-1' },
    })
  })

  it('openTrace 无 correlationId 时不跳转（null guard）', () => {
    // 源码 openTrace 有 if (!id) return 守卫，correlationId 为空时不调用 router.push
    trackerContextRef.value = { ...trackerContextRef.value, correlationId: '' }
    const wrapper = mountTracker()
    const comp = wrapper.findComponent(ProcessFlowTracker)
    const vm = comp.vm as any
    vm.openTrace()
    expect(mockPush).not.toHaveBeenCalled()
  })

  it('点击"处理当前工序"按钮跳转到当前工序路由', async () => {
    trackerContextRef.value = {
      ...trackerContextRef.value,
      currentStage: 'production',
    }
    const wrapper = mountTracker()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('处理当前工序'))
    await btn!.trigger('click')
    const expectedRoute = STAGE_MAP.production.route
    expect(mockPush).toHaveBeenCalledWith({ name: expectedRoute })
  })

  it('goCurrentStage 在 currentStageInfo 为空时不跳转', () => {
    trackerContextRef.value = {
      ...trackerContextRef.value,
      currentStage: 'nonexistent_stage' as any,
    }
    const wrapper = mountTracker()
    const comp = wrapper.findComponent(ProcessFlowTracker)
    const vm = comp.vm as any
    vm.goCurrentStage()
    expect(mockPush).not.toHaveBeenCalled()
  })

  it('enterWorkContext 在 project 模式调用 enterProject', () => {
    projectsRef.value = [
      {
        id: 'p1',
        code: 'PRJ001',
        name: '项目A',
        flowLineId: 'standard',
        currentStage: 'procurement',
        correlationId: 'corr-p1',
      },
    ]
    const wrapper = mountTracker()
    const comp = wrapper.findComponent(ProcessFlowTracker)
    const vm = comp.vm as any
    vm.enterWorkContext()
    const workCtx = useWorkContextStore()
    expect(workCtx.mode).toBe('project')
    expect(workCtx.project_id).toBe('p1')
  })

  it('enterWorkContext 在 batch 模式调用 enterBatch', () => {
    trackerContextRef.value = {
      mode: 'batch',
      id: 'b1',
      label: '物料A',
      code: 'LOT001',
      flowLineId: 'standard',
      currentStage: 'production',
      correlationId: 'corr-b1',
      status: 'executing',
    }
    batchesRef.value = [
      {
        id: 'b1',
        lotNo: 'LOT001',
        materialName: '物料A',
        projectId: 'p1',
        flowLineId: 'standard',
        currentStage: 'production',
        correlationId: 'corr-b1',
      },
    ]
    const wrapper = mountTracker()
    const comp = wrapper.findComponent(ProcessFlowTracker)
    const vm = comp.vm as any
    vm.enterWorkContext()
    const workCtx = useWorkContextStore()
    expect(workCtx.mode).toBe('batch')
    expect(workCtx.batch_id).toBe('b1')
  })

  it('enterWorkContext 在 project 模式但项目不存在时不切换', () => {
    projectsRef.value = []
    const wrapper = mountTracker()
    const comp = wrapper.findComponent(ProcessFlowTracker)
    const vm = comp.vm as any
    vm.enterWorkContext()
    const workCtx = useWorkContextStore()
    expect(workCtx.mode).toBe('global')
  })

  it('embedded=false 时渲染 tracker-desc 描述', () => {
    const wrapper = mountTracker({ embedded: false })
    expect(wrapper.find('.tracker-desc').exists()).toBe(true)
  })

  it('embedded=true 时不渲染 tracker-desc', () => {
    const wrapper = mountTracker({ embedded: true })
    expect(wrapper.find('.tracker-desc').exists()).toBe(false)
  })

  it('currentStageInfo 渲染工序提示', () => {
    trackerContextRef.value = {
      ...trackerContextRef.value,
      currentStage: 'production',
    }
    const wrapper = mountTracker()
    const hint = wrapper.find('.tracker-stage-hint')
    expect(hint.exists()).toBe(true)
    expect(hint.text()).toContain(STAGE_MAP.production.label)
  })

  it('project 模式渲染 status NTag', () => {
    const wrapper = mountTracker()
    const tag = wrapper.find('.tracker-meta .n-tag')
    expect(tag.exists()).toBe(true)
    expect(tag.text()).toContain('执行中')
  })
})
