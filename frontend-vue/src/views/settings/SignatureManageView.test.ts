import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, computed, h } from 'vue'
import {
  NCard, NTabs, NTabPane, NButton, NDataTable, NModal, NForm, NFormItem,
  NInput, NSwitch, NSpace, NPopconfirm, NUpload, NGrid, NGi, NInputNumber,
  NSelect, NText, NDivider, NAlert,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import SignatureManageView from './SignatureManageView.vue'
import { createPinia, setActivePinia } from 'pinia'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const state = vi.hoisted(() => ({
  seals: [] as any[],
  sigs: [] as any[],
  positions: [] as any[],
  listSealsFn: vi.fn(),
  listSigsFn: vi.fn(),
  listPositionsFn: vi.fn(),
  createSealFn: vi.fn(),
  createSigFn: vi.fn(),
  deleteSealFn: vi.fn(),
  deleteSigFn: vi.fn(),
  deletePosFn: vi.fn(),
  setDefaultSealFn: vi.fn(),
  setDefaultSigFn: vi.fn(),
  upsertPosFn: vi.fn(),
}))

vi.mock('@/api/signature', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listSeals: (...args: any[]) => state.listSealsFn(...args),
    listSignatures: (...args: any[]) => state.listSigsFn(...args),
    listPositions: (...args: any[]) => state.listPositionsFn(...args),
    createSeal: (...args: any[]) => state.createSealFn(...args),
    createSignature: (...args: any[]) => state.createSigFn(...args),
    deleteSeal: (...args: any[]) => state.deleteSealFn(...args),
    deleteSignature: (...args: any[]) => state.deleteSigFn(...args),
    deletePosition: (...args: any[]) => state.deletePosFn(...args),
    setDefaultSeal: (...args: any[]) => state.setDefaultSealFn(...args),
    setDefaultSignature: (...args: any[]) => state.setDefaultSigFn(...args),
    upsertPosition: (...args: any[]) => state.upsertPosFn(...args),
    ENTITY_TYPE_LABELS: { quality_report: '质检报告', purchase_order: '采购订单' },
    SEAL_TYPE_LABELS: { company: '公章', personal: '个人章', department: '部门章' },
  }
})

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    permissions: ref(['system:admin']),
    canEditCapability: (cap: string) => ref(true),
    canView: (entity: string) => true,
    canEdit: (entity: string) => true,
  }),
}))

// 为 3 个 useListTable 实例分别返回不同数据
let callCount = 0
vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: (fn: any) => {
      callCount++
      const instanceId = callCount
      const items = instanceId === 1 ? state.seals : instanceId === 2 ? state.sigs : state.positions
      return {
        loading: ref(false),
        data: ref(items),
        total: ref(items.length),
        page: ref(1),
        pageSize: ref(20),
        checkedRowKeys: ref<(string | number)[]>([]),
        hasSelection: computed(() => false),
        selectedCount: computed(() => 0),
        load: vi.fn(async () => {
          if (fn) await fn()
        }),
        handlePageChange: vi.fn(),
        handlePageSizeChange: vi.fn(),
        handleCheck: vi.fn(),
        getRowKey: (row: any) => row.id,
        batchDelete: vi.fn(async () => {}),
      }
    },
  }
})

vi.mock('@/components/TableActions.vue', async () => {
  const { defineComponent, h } = await vi.importActual('vue')
  return {
    default: defineComponent({
      name: 'TableActions',
      props: ['row', 'actions'],
      setup(props) {
        return () => {
          const visible = (props.actions || []).filter((a: any) => !a.showWhen || a.showWhen(props.row))
          return h('div', { class: 'table-actions-stub' },
            visible.map((action: any) =>
              h('button', {
                class: 'table-action-btn',
                'data-action-key': action.key,
                onClick: () => action.handler(props.row),
              }, typeof action.label === 'function' ? action.label(props.row) : action.label),
            ),
          )
        }
      },
    }),
  }
})

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  callCount = 0
  return mountWithPlugins(SignatureManageView, {
    global: {
      stubs: {
        [NCard.name]: NoAttrs(
          '<div class="n-card"><slot name="header-extra" /><slot /></div>',
        ),
        [NTabs.name]: NoAttrs('<div class="n-tabs"><slot /></div>'),
        [NTabPane.name]: NoAttrs('<div class="n-tab-pane">{{ tab }}<slot /></div>', ['name', 'tab']),
        [NButton.name]: NoAttrs(
          '<button class="n-button" :loading="loading" @click="$emit(\'click\')"><slot /></button>',
          ['loading'],
        ),
        [NDataTable.name]: {
          props: ['data', 'columns', 'loading'],
          setup(props: any) {
            return () => {
              const data = props.data || []
              const columns = props.columns || []
              return h('div', { class: 'n-data-table' },
                data.map((row: any, i: number) =>
                  h('div', { class: 'data-row', 'data-row-index': i, key: i },
                    columns.map((col: any, j: number) => {
                      if (col.type === 'selection') return null
                      try {
                        if (typeof col.render === 'function') {
                          const v = col.render(row)
                          return h('span', { class: 'cell', 'data-col-key': col.key, key: j }, [v])
                        }
                        return h('span', { class: 'cell', 'data-col-key': col.key, key: j }, String(row[col.key] ?? ''))
                      } catch (e) {
                        return h('span', { class: 'cell error', key: j }, 'render error')
                      }
                    }),
                  ),
                ),
              )
            }
          },
        },
        [NModal.name]: NoAttrs(
          '<div v-if="show" class="n-modal"><div v-if="title" class="modal-title">{{ title }}</div><slot /><slot name="footer" /></div>',
          ['show', 'title'],
        ),
        [NForm.name]: NoAttrs('<div class="n-form"><slot /></div>'),
        [NFormItem.name]: NoAttrs(
          '<div class="n-form-item"><label v-if="label">{{ label }}</label><slot /></div>',
          ['label'],
        ),
        [NInput.name]: NoAttrs(
          '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />',
          ['value', 'placeholder'],
        ),
        [NSwitch.name]: NoAttrs(
          '<div class="n-switch" :value="value" @click="$emit(\'update:value\', !value)"></div>',
          ['value'],
        ),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
        [NPopconfirm.name]: NoAttrs(
          '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>',
        ),
        [NUpload.name]: {
          props: [],
          emits: ['change'],
          inheritAttrs: false,
          methods: {
            uploadFile() {
              this.$emit('change', { file: { file: new File([''], 'test.png', { type: 'image/png' }) } })
            },
          },
          template: '<div class="n-upload"><slot /><button class="n-upload-trigger" @click="uploadFile">上传文件</button></div>',
        },
        [NGrid.name]: NoAttrs('<div class="n-grid"><slot /></div>'),
        [NGi.name]: NoAttrs('<div class="n-gi"><slot /></div>'),
        [NInputNumber.name]: NoAttrs(
          '<input class="n-input-number" :value="value" />',
          ['value', 'min', 'max', 'step'],
        ),
        [NSelect.name]: NoAttrs(
          '<select class="n-select" :value="value" @change="$emit(\'update:value\', $event.target.value)"><option v-for="o in (options || [])" :key="o.value" :value="o.value">{{ o.label }}</option></select>',
          ['value', 'options'],
        ),
        [NText.name]: NoAttrs('<span class="n-text"><slot /></span>'),
        [NDivider.name]: NoAttrs('<div class="n-divider"><slot /></div>'),
        [NAlert.name]: NoAttrs('<div class="n-alert"><slot /></div>'),
      },
    },
  })
}

describe('SignatureManageView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockPush.mockClear()
    state.seals = []
    state.sigs = []
    state.positions = []
    state.listSealsFn.mockReset()
    state.listSigsFn.mockReset()
    state.listPositionsFn.mockReset()
    state.createSealFn.mockReset()
    state.createSigFn.mockReset()
    state.deleteSealFn.mockReset()
    state.deleteSigFn.mockReset()
    state.deletePosFn.mockReset()
    state.setDefaultSealFn.mockReset()
    state.setDefaultSigFn.mockReset()
    state.upsertPosFn.mockReset()
    state.listSealsFn.mockResolvedValue([])
    state.listSigsFn.mockResolvedValue([])
    state.listPositionsFn.mockResolvedValue([])
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.find('h2').text()).toContain('电子签章管理')
  })

  it('渲染返回设置按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回设置'))
    expect(btn).toBeTruthy()
  })

  it('点击返回设置跳转路由', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回设置'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'settings' })
  })

  it('渲染 3 个 Tab（印章管理、签名管理、签章位置）', () => {
    const wrapper = mountView()
    const tabs = wrapper.findAll('.n-tab-pane').map((t) => t.text())
    expect(tabs.some((t) => t.includes('印章管理'))).toBe(true)
    expect(tabs.some((t) => t.includes('签名管理'))).toBe(true)
    expect(tabs.some((t) => t.includes('签章位置'))).toBe(true)
  })

  it('渲染新建印章按钮（canEdit=true）', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建印章'))
    expect(btn).toBeTruthy()
  })

  it('渲染新建签名按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建签名'))
    expect(btn).toBeTruthy()
  })

  it('渲染添加位置按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    expect(btn).toBeTruthy()
  })

  it('点击新建印章按钮打开印章模态框', async () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建印章'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('点击新建签名按钮打开签名模态框', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建签名'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('有印章数据时渲染数据行', () => {
    state.seals = [
      { id: 's1', seal_name: '公章', seal_type: 'company', is_default: true, width: 100, height: 100 },
      { id: 's2', seal_name: '财务章', seal_type: 'financial', is_default: false, width: 80, height: 80 },
    ]
    const wrapper = mountView()
    const rows = wrapper.findAll('.data-row')
    expect(rows.length).toBeGreaterThanOrEqual(2)
  })

  it('onMounted 调用 listSeals/listSignatures/listPositions', async () => {
    mountView()
    await vi.dynamicImportSettled()
    expect(state.listSealsFn).toHaveBeenCalled()
    expect(state.listSigsFn).toHaveBeenCalled()
    expect(state.listPositionsFn).toHaveBeenCalled()
  })

  // === 列渲染测试 ===
  it('印章列渲染类型标签与尺寸', () => {
    state.seals = [
      { id: 's1', seal_name: '测试印章A', seal_type: 'company', is_default: true, width: 120, height: 80 },
      { id: 's2', seal_name: '测试印章B', seal_type: 'personal', is_default: false, width: 60, height: 60 },
    ]
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('公章') // SEAL_TYPE_LABELS.company
    expect(text).toContain('个人章') // SEAL_TYPE_LABELS.personal
    expect(text).toContain('120×80')
    expect(text).toContain('60×60')
    expect(text).toContain('是') // is_default true -> '是'
    expect(text).toContain('否') // is_default false -> '否'
  })

  it('签名列渲染签署人信息', () => {
    state.sigs = [
      { id: 'sig1', signature_name: '质量签名', signer_name: '张三', signer_title: '主管', is_default: false, width: 150, height: 60 },
    ]
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('张三')
    expect(text).toContain('主管')
    expect(text).toContain('150×60')
  })

  it('位置列渲染单据类型、坐标与启用状态', () => {
    state.positions = [
      { id: 'pos1', entity_type: 'quality_report', seal_id: 's1', signature_id: null, position_x: 100, position_y: 200, page_number: 1, sequence: 0, is_enabled: true },
    ]
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('质检报告') // ENTITY_TYPE_LABELS.quality_report
    expect(text).toContain('(100, 200)')
  })

  // === 操作按钮测试 ===
  it('点击印章"设为默认"调用 setDefaultSeal', async () => {
    state.seals = [
      { id: 's1', seal_name: '公章', seal_type: 'company', is_default: false, width: 100, height: 100 },
    ]
    state.setDefaultSealFn.mockResolvedValue({})
    const wrapper = mountView()
    const defaultBtn = wrapper.find('.table-action-btn[data-action-key="default"]')
    expect(defaultBtn.exists()).toBe(true)
    await defaultBtn.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.setDefaultSealFn).toHaveBeenCalledWith('s1')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已设为默认')
  })

  it('点击印章"删除"调用 deleteSeal', async () => {
    state.seals = [
      { id: 's1', seal_name: '公章', seal_type: 'company', is_default: false, width: 100, height: 100 },
    ]
    state.deleteSealFn.mockResolvedValue({})
    const wrapper = mountView()
    const deleteBtn = wrapper.find('.table-action-btn[data-action-key="delete"]')
    await deleteBtn.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.deleteSealFn).toHaveBeenCalledWith('s1')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已删除')
  })

  it('印章已是默认时不显示"设为默认"按钮', () => {
    state.seals = [
      { id: 's1', seal_name: '公章', seal_type: 'company', is_default: true, width: 100, height: 100 },
    ]
    const wrapper = mountView()
    const defaultBtn = wrapper.find('.table-action-btn[data-action-key="default"]')
    expect(defaultBtn.exists()).toBe(false)
  })

  it('点击签名"设为默认"调用 setDefaultSignature', async () => {
    state.sigs = [
      { id: 'sig1', signature_name: '签名1', signer_name: '张三', is_default: false, width: 150, height: 60 },
    ]
    state.setDefaultSigFn.mockResolvedValue({})
    const wrapper = mountView()
    const defaultBtn = wrapper.find('.table-action-btn[data-action-key="default"]')
    await defaultBtn.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.setDefaultSigFn).toHaveBeenCalledWith('sig1')
  })

  it('点击签名"删除"调用 deleteSignature', async () => {
    state.sigs = [
      { id: 'sig1', signature_name: '签名1', signer_name: '张三', is_default: false, width: 150, height: 60 },
    ]
    state.deleteSigFn.mockResolvedValue({})
    const wrapper = mountView()
    const deleteBtn = wrapper.find('.table-action-btn[data-action-key="delete"]')
    await deleteBtn.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.deleteSigFn).toHaveBeenCalledWith('sig1')
  })

  it('点击位置"删除"调用 deletePosition', async () => {
    state.positions = [
      { id: 'pos1', entity_type: 'quality_report', seal_id: null, signature_id: null, position_x: 100, position_y: 200, page_number: 1, sequence: 0, is_enabled: true },
    ]
    state.deletePosFn.mockResolvedValue({})
    const wrapper = mountView()
    const deleteBtn = wrapper.find('.table-action-btn[data-action-key="delete"]')
    await deleteBtn.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.deletePosFn).toHaveBeenCalledWith('pos1')
  })

  it('设为默认失败时显示错误消息', async () => {
    state.seals = [
      { id: 's1', seal_name: '公章', seal_type: 'company', is_default: false, width: 100, height: 100 },
    ]
    state.setDefaultSealFn.mockRejectedValueOnce(new Error('网络错误'))
    const wrapper = mountView()
    const defaultBtn = wrapper.find('.table-action-btn[data-action-key="default"]')
    await defaultBtn.trigger('click')
    await vi.dynamicImportSettled()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('删除签名失败时显示错误消息', async () => {
    state.sigs = [
      { id: 'sig1', signature_name: '签名1', signer_name: '张三', is_default: false, width: 150, height: 60 },
    ]
    state.deleteSigFn.mockRejectedValueOnce(new Error('删除失败'))
    const wrapper = mountView()
    const deleteBtn = wrapper.find('.table-action-btn[data-action-key="delete"]')
    await deleteBtn.trigger('click')
    await vi.dynamicImportSettled()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  // === 印章表单提交测试 ===
  it('印章表单校验：未填名称时显示警告', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建印章'))
    await btn!.trigger('click')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请填写印章名称')
  })

  it('印章表单校验：未上传图片时显示警告', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建印章'))
    await btn!.trigger('click')
    const nameInput = wrapper.find('.n-modal .n-input')
    await nameInput.setValue('测试印章')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请上传印章图标')
  })

  it('印章表单提交成功', async () => {
    state.createSealFn.mockResolvedValue({})
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建印章'))
    await btn!.trigger('click')
    const nameInput = wrapper.find('.n-modal .n-input')
    await nameInput.setValue('测试印章')
    const uploadTrigger = wrapper.find('.n-upload-trigger')
    await uploadTrigger.trigger('click')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.createSealFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已保存')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('印章表单提交失败显示错误', async () => {
    state.createSealFn.mockRejectedValueOnce(new Error('服务器错误'))
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建印章'))
    await btn!.trigger('click')
    const nameInput = wrapper.find('.n-modal .n-input')
    await nameInput.setValue('测试印章')
    const uploadTrigger = wrapper.find('.n-upload-trigger')
    await uploadTrigger.trigger('click')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('点击印章弹窗取消按钮关闭弹窗', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建印章'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text() === '取消')
    await cancelBtn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  // === 签名表单提交测试 ===
  it('签名表单校验：未填名称和签署人时显示警告', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建签名'))
    await btn!.trigger('click')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请填写签名名称和签署人')
  })

  it('签名表单校验：未上传图片时显示警告', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建签名'))
    await btn!.trigger('click')
    const inputs = wrapper.findAll('.n-modal .n-input')
    await inputs[0].setValue('测试签名')
    await inputs[1].setValue('张三')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请上传签名图标')
  })

  it('签名表单提交成功', async () => {
    state.createSigFn.mockResolvedValue({})
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建签名'))
    await btn!.trigger('click')
    const inputs = wrapper.findAll('.n-modal .n-input')
    await inputs[0].setValue('测试签名')
    await inputs[1].setValue('张三')
    const uploadTrigger = wrapper.find('.n-upload-trigger')
    await uploadTrigger.trigger('click')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.createSigFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已保存')
  })

  it('点击签名弹窗取消按钮关闭弹窗', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建签名'))
    await btn!.trigger('click')
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text() === '取消')
    await cancelBtn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  // === 位置配置表单测试 ===
  it('点击添加位置按钮打开位置弹窗', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('位置弹窗显示文档预览标题', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    expect(wrapper.text()).toContain('质量检验报告') // docPreviewTitle for quality_report
  })

  it('位置表单校验：未选择印章或签名时显示警告', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请选择印章或签名')
  })

  it('位置表单提交成功', async () => {
    state.upsertPosFn.mockResolvedValue({})
    state.seals = [{ id: 's1', seal_name: '公章', seal_type: 'company', is_default: false, width: 100, height: 100 }]
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    // 选择印章
    const selects = wrapper.findAll('.n-modal .n-select')
    // selects[0] = entity_type, selects[1] = seal, selects[2] = signature
    const sealSelect = selects[1]
    sealSelect.element.value = 's1'
    await sealSelect.trigger('change')
    await wrapper.vm.$nextTick()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.upsertPosFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已保存')
  })

  it('位置表单提交失败显示错误', async () => {
    state.upsertPosFn.mockRejectedValueOnce(new Error('保存失败'))
    state.seals = [{ id: 's1', seal_name: '公章', seal_type: 'company', is_default: false, width: 100, height: 100 }]
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    const selects = wrapper.findAll('.n-modal .n-select')
    selects[1].element.value = 's1'
    await selects[1].trigger('change')
    await wrapper.vm.$nextTick()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('点击位置弹窗取消按钮关闭弹窗', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text() === '取消')
    await cancelBtn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('切换单据类型重置位置坐标', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    const selects = wrapper.findAll('.n-modal .n-select')
    selects[0].element.value = 'purchase_order'
    await selects[0].trigger('change')
    await wrapper.vm.$nextTick()
    // onEntityTypeChange resets position_x=380, position_y=620
    const numberInputs = wrapper.findAll('.n-modal .n-input-number')
    const values = numberInputs.map((i) => String(i.element.value))
    expect(values).toContain('380')
    expect(values).toContain('620')
  })

  it('选择印章后显示签章预览', async () => {
    state.seals = [{ id: 's1', seal_name: '公章', seal_type: 'company', is_default: false, width: 100, height: 100 }]
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    expect(wrapper.find('.draggable-stamp').exists()).toBe(false)
    const selects = wrapper.findAll('.n-modal .n-select')
    selects[1].element.value = 's1'
    await selects[1].trigger('change')
    await wrapper.vm.$nextTick()
    expect(wrapper.find('.draggable-stamp').exists()).toBe(true)
  })

  it('点击画布更新签章位置坐标', async () => {
    state.seals = [{ id: 's1', seal_name: '公章', seal_type: 'company', is_default: false, width: 100, height: 100 }]
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('添加位置'))
    await btn!.trigger('click')
    const selects = wrapper.findAll('.n-modal .n-select')
    selects[1].element.value = 's1'
    await selects[1].trigger('change')
    await wrapper.vm.$nextTick()
    const canvas = wrapper.find('.doc-canvas')
    await canvas.trigger('click', { clientX: 150, clientY: 100 })
    await wrapper.vm.$nextTick()
    // position_x = max(0, 150 - 0 - 50) = 100, position_y = max(0, 100 - 0 - 30) = 70
    const numberInputs = wrapper.findAll('.n-modal .n-input-number')
    const values = numberInputs.map((i) => String(i.element.value))
    expect(values).toContain('100')
    expect(values).toContain('70')
  })
})
