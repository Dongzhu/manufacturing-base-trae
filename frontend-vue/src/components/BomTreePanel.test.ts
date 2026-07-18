import { describe, it, expect, vi, beforeEach } from 'vitest'
import { NTree, NEmpty, NButton, NTag, NSpace } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import BomTreePanel from './BomTreePanel.vue'
import type { BomTreeNode as ApiBomTreeNode } from '@/api/production'

// buildVsBomTree 默认 mock：返回带根节点的树（模拟真实行为）
const mockBuildVsBomTree = vi.fn(() => [
  { key: 'l1-root', label: '110kV变电站视频监控系统', level: 'L1', children: [] },
])
vi.mock('@/config/vsBomTree', () => ({
  buildVsBomTree: (...args: unknown[]) => mockBuildVsBomTree(...args),
}))

const apiTreeData: ApiBomTreeNode[] = [
  {
    id: 'l1',
    label: '110kV变电站视频监控系统',
    name: '110kV变电站视频监控系统',
    level: 1,
    children: [
      {
        id: 'l2-1',
        label: '前端采集子系统',
        name: '前端采集子系统',
        level: 2,
        children: [
          {
            id: 'l3-1',
            label: '高清网络球型摄像机',
            name: '高清网络球型摄像机',
            level: 3,
            quantity: 5,
            unit: '台',
            is_key_part: true,
            spec: '1080P',
            children: [
              {
                id: 'l4-1',
                label: '球机电源适配器',
                name: '球机电源适配器',
                level: 4,
                quantity: 5,
                unit: 'pcs',
                spec: 'DC24V/3A',
              },
            ],
          },
        ],
      },
      {
        id: 'l2-2',
        label: '存储管理子系统',
        name: '存储管理子系统',
        level: 2,
      },
    ],
  },
]

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountPanel(props: Record<string, unknown> = {}) {
  return mountWithPlugins(BomTreePanel, {
    props: {
      treeData: apiTreeData,
      ...props,
    },
    global: {
      stubs: {
        [NTree.name]: NoAttrs('<div class="n-tree-stub"><slot /></div>', ['data', 'defaultExpandedKeys']),
        [NEmpty.name]: NoAttrs('<div class="n-empty-stub">{{ description }}<slot /></div>', ['description']),
        [NButton.name]: NoAttrs('<button class="n-button"><slot /></button>'),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
      },
    },
  })
}

describe('BomTreePanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // 默认 mock：返回带根节点的树
    mockBuildVsBomTree.mockReturnValue([
      { key: 'l1-root', label: '110kV变电站视频监控系统', level: 'L1', children: [] },
    ])
  })

  it('渲染标题"四级 BOM 结构"', () => {
    const wrapper = mountPanel()
    expect(wrapper.html()).toContain('四级 BOM 结构')
  })

  it('渲染节点总数（递归 5 节点）', () => {
    const wrapper = mountPanel()
    expect(wrapper.html()).toContain('共 5 节点')
  })

  it('渲染关键件数量', () => {
    const wrapper = mountPanel()
    expect(wrapper.html()).toContain('1 关键件')
  })

  it('渲染层级图例（L1/L2/L3/L4）', () => {
    const wrapper = mountPanel()
    expect(wrapper.html()).toContain('L1成品')
    expect(wrapper.html()).toContain('L2子系统')
    expect(wrapper.html()).toContain('L3设备')
    expect(wrapper.html()).toContain('L4物料')
  })

  it('有 options 时渲染 NTree', () => {
    const wrapper = mountPanel()
    expect(wrapper.find('.n-tree-stub').exists()).toBe(true)
    expect(wrapper.find('.n-empty-stub').exists()).toBe(false)
  })

  it('treeData 为空数组且 legacyTree 也为空时渲染 NEmpty', () => {
    mockBuildVsBomTree.mockReturnValue([])
    const wrapper = mountPanel({ treeData: [] })
    expect(wrapper.find('.n-empty-stub').exists()).toBe(true)
    expect(wrapper.find('.n-tree-stub').exists()).toBe(false)
    expect(wrapper.html()).toContain('暂无 BOM 树数据')
  })

  it('treeData 为 undefined 且 legacyTree 为空时也渲染 NEmpty', () => {
    mockBuildVsBomTree.mockReturnValue([])
    const wrapper = mountPanel({ treeData: undefined, bom: null, productName: '产品A' })
    expect(wrapper.find('.n-empty-stub').exists()).toBe(true)
  })

  it('有节点时渲染底部 footer 操作区', () => {
    const wrapper = mountPanel()
    expect(wrapper.find('.bom-tree-footer').exists()).toBe(true)
  })

  it('无节点时不渲染 footer', () => {
    mockBuildVsBomTree.mockReturnValue([])
    const wrapper = mountPanel({ treeData: [] })
    expect(wrapper.find('.bom-tree-footer').exists()).toBe(false)
  })

  it('初始 expandedKeys 为空时显示「展开全部」按钮', () => {
    const wrapper = mountPanel()
    const footer = wrapper.find('.bom-tree-footer')
    expect(footer.text()).toContain('展开全部')
  })

  it('调用 handleExpand 更新 expandedKeys', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    vm.handleExpand(['l1', 'l2-1'])
    expect(vm.expandedKeys).toEqual(['l1', 'l2-1'])
  })

  it('expandedKeys 覆盖所有节点时不再显示「展开全部」', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    vm.expandedKeys = vm.defaultExpanded
    await wrapper.vm.$nextTick()
    expect(wrapper.find('.bom-tree-footer').text()).not.toContain('展开全部')
    expect(wrapper.find('.bom-tree-footer').text()).toContain('收起全部')
  })

  it('apiToUnified 使用 fallback id（api-{code}）当 id 缺失', () => {
    const wrapper = mountPanel({
      treeData: [
        { id: '', code: 'C-1', name: '无名节点', level: 1 },
      ],
    })
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    expect(vm.unifiedNodes[0].key).toBe('api-C-1')
  })

  it('apiToUnified 处理 children 递归', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    expect(vm.unifiedNodes[0].children).toHaveLength(2)
    expect(vm.unifiedNodes[0].children[0].children).toHaveLength(1)
  })

  it('nodeCount 计算包含深层子节点', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    expect(vm.nodeCount).toBe(5)
  })

  it('keyPartCount 仅统计 is_key_part=true 的节点', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    expect(vm.keyPartCount).toBe(1)
  })

  it('renderLabel 在 level=1 时不附加 quantity', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    const label = vm.renderLabel({
      label: '成品A',
      quantity: 10,
      level: 1,
    })
    expect(label).toBe('成品A')
  })

  it('renderLabel 在 level=4 时附加 ×数量+单位', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    const label = vm.renderLabel({
      label: '电源适配器',
      quantity: 5,
      unit: 'pcs',
      level: 4,
    })
    expect(label).toBe('电源适配器×5 pcs')
  })

  it('使用 legacyTree 回退（无 treeData 但有 bom）', () => {
    mockBuildVsBomTree.mockImplementation((productName: string) => [
      { key: 'l1-root', label: productName || '110kV变电站视频监控系统', level: 'L1', children: [] },
    ])
    const wrapper = mountPanel({
      treeData: undefined,
      productName: '产品A',
      bom: {
        id: 'bom-1',
        product_id: 'p-1',
        version: 'v1',
        is_active: true,
        items: [
          {
            id: 'i1',
            material_id: 'm1',
            material: { name: '球机', code: 'HW-A-PTZ', spec: '1080P' },
            quantity: 2,
            unit: '台',
          },
        ],
      },
    })
    const comp = wrapper.findComponent(BomTreePanel)
    const vm = comp.vm as any
    // legacyTree 至少有一个根节点
    expect(vm.unifiedNodes.length).toBeGreaterThanOrEqual(1)
    expect(vm.unifiedNodes[0].label).toBe('产品A')
    expect(mockBuildVsBomTree).toHaveBeenCalledWith('产品A', expect.anything())
  })
})
