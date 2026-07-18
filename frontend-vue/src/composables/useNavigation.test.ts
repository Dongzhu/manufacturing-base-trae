import { describe, expect, it, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

vi.mock('@/api/config', () => ({
  getNavigationMenus: vi.fn(),
}))

vi.mock('@/config/processFlow', () => ({
  buildNavSections: vi.fn(() => [
    { type: 'item', key: 'dashboard', label: '仪表盘', icon: '📊'},
    { type: 'divider', key: 'nav-div-process' },
    { type: 'group', key: 'procurement-group', label: '采购管理', icon: '🛒', children: [{ key: 'purchase-orders', label: '采购订单', icon: '📋'}] },
    { type: 'divider', key: 'nav-div-system' },
    { type: 'group', key: 'system-group', label: '系统', icon: '⚙️', children: [{ key: 'settings', label: '系统设置', icon: '⚙️'}] },
  ]),
}))

describe('useNavigation', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  describe('初始化状态', () => {
    it('默认初始状态正确', async () => {
      const { useNavigation } = await import('./useNavigation')
      const nav = useNavigation()

      expect(nav.loaded.value).toBe(true)
      expect(nav.fromApi.value).toBe(false)
      expect(nav.navSections.value).toBeDefined()
      expect(nav.navSections.value.length).toBeGreaterThan(0)
    })

    it('navSections 包含 dashboard', async () => {
      const { useNavigation } = await import('./useNavigation')
      const nav = useNavigation()

      const dashboard = nav.navSections.value.find((s) => s.key === 'dashboard')
      expect(dashboard).toBeDefined()
      expect(dashboard?.type).toBe('item')
      expect(dashboard?.label).toBe('仪表盘')
    })
  })

  describe('dbMenusToNavSections', () => {
    it('转换简单菜单为 NavSection', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        { code: 'dashboard', name: '仪表盘', icon: '📊', isActive: true, isGroup: false, path: '/dashboard' },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections).toHaveLength(1)
      expect(sections[0].key).toBe('dashboard')
      expect(sections[0].label).toBe('仪表盘')
    })

    it('转换分组菜单为 NavSection', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        {
          code: 'procurement-group',
          name: '采购管理',
          icon: '🛒',
          isActive: true,
          isGroup: true,
          children: [
            { code: 'purchase-orders', name: '采购订单', icon: '📋', isActive: true, sortOrder: 1 },
            { code: 'purchase-suppliers', name: '供应商', icon: '🏢', isActive: true, sortOrder: 2 },
          ],
        },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections).toHaveLength(1)
      expect(sections[0].type).toBe('group')
      expect(sections[0].key).toBe('procurement-group')
      expect(sections[0].children).toHaveLength(2)
    })

    it('过滤非活跃菜单', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        { code: 'active-menu', name: '活跃菜单', icon: '✅', isActive: true, isGroup: false, path: '/active' },
        { code: 'inactive-menu', name: '非活跃菜单', icon: '❌', isActive: false, isGroup: false, path: '/inactive' },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections).toHaveLength(1)
      expect(sections[0].key).toBe('active-menu')
    })

    it('按 sortOrder 排序子菜单', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        {
          code: 'test-group',
          name: '测试分组',
          icon: '📦',
          isActive: true,
          isGroup: true,
          children: [
            { code: 'item-b', name: 'B项', icon: 'B', isActive: true, sortOrder: 2 },
            { code: 'item-a', name: 'A项', icon: 'A', isActive: true, sortOrder: 1 },
            { code: 'item-c', name: 'C项', icon: 'C', isActive: true, sortOrder: 3 },
          ],
        },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections[0].children).toHaveLength(3)
      expect(sections[0].children![0].key).toBe('item-a')
      expect(sections[0].children![1].key).toBe('item-b')
      expect(sections[0].children![2].key).toBe('item-c')
    })

    it('单子项且名称相同时合并为 item', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        {
          code: 'project-group',
          name: '项目管理',
          icon: '📁',
          isActive: true,
          isGroup: true,
          children: [
            { code: 'projects', name: '项目管理', icon: '📁', isActive: true, sortOrder: 1 },
          ],
        },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections).toHaveLength(1)
      expect(sections[0].type).toBe('item')
      expect(sections[0].key).toBe('projects')
    })

    it('dashboard 和 settings 即使没有 path 也会被包含', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        { code: 'dashboard', name: '仪表盘', icon: '📊', isActive: true, isGroup: false },
        { code: 'settings', name: '系统设置', icon: '⚙️', isActive: true, isGroup: false },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections).toHaveLength(2)
      expect(sections[0].key).toBe('dashboard')
      expect(sections[1].key).toBe('settings')
    })
  })

  describe('load', () => {
    it('成功从 API 加载菜单', async () => {
      const { getNavigationMenus } = await import('@/api/config')
      getNavigationMenus.mockResolvedValue([
        { code: 'dashboard', name: '仪表盘', icon: '📊', isActive: true, isGroup: false, path: '/dashboard' },
        {
          code: 'procurement-group',
          name: '采购管理',
          icon: '🛒',
          isActive: true,
          isGroup: true,
          children: [
            { code: 'purchase-orders', name: '采购订单', icon: '📋', isActive: true, sortOrder: 1 },
          ],
        },
      ])

      const { useNavigation } = await import('./useNavigation')
      const nav = useNavigation()

      await nav.reload()

      expect(getNavigationMenus).toHaveBeenCalled()
      expect(nav.loaded.value).toBe(true)
      expect(nav.fromApi.value).toBe(true)
    })

    it('API 失败时使用 fallback', async () => {
      const { getNavigationMenus } = await import('@/api/config')
      getNavigationMenus.mockRejectedValue(new Error('API error'))

      const { useNavigation } = await import('./useNavigation')
      const nav = useNavigation()

      await nav.reload()

      expect(getNavigationMenus).toHaveBeenCalled()
      expect(nav.loaded.value).toBe(true)
      expect(nav.fromApi.value).toBe(false)
    })

    it('API 返回空数组时使用 fallback', async () => {
      const { getNavigationMenus } = await import('@/api/config')
      getNavigationMenus.mockResolvedValue([])

      const { useNavigation } = await import('./useNavigation')
      const nav = useNavigation()

      await nav.reload()

      expect(getNavigationMenus).toHaveBeenCalled()
      expect(nav.loaded.value).toBe(true)
    })
  })

  describe('业务场景', () => {
    it('采购管理菜单分组包含子项', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        {
          code: 'procurement-group',
          name: '采购管理',
          icon: '🛒',
          isActive: true,
          isGroup: true,
          children: [
            { code: 'purchase-orders', name: '采购订单', icon: '📋', isActive: true, sortOrder: 1 },
            { code: 'purchase-suppliers', name: '供应商', icon: '🏢', isActive: true, sortOrder: 2 },
            { code: 'purchase-materials', name: '物料主数据', icon: '📦', isActive: true, sortOrder: 3 },
          ],
        },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections[0].type).toBe('group')
      expect(sections[0].children).toHaveLength(3)
    })

    it('项目管理单菜单项合并', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        {
          code: 'project-group',
          name: '项目管理',
          icon: '📁',
          isActive: true,
          isGroup: true,
          children: [
            { code: 'projects', name: '项目管理', icon: '📁', isActive: true, sortOrder: 1 },
          ],
        },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections[0].type).toBe('item')
      expect(sections[0].key).toBe('projects')
    })

    it('合同管理多菜单项保留分组', async () => {
      const { dbMenusToNavSections } = await import('./useNavigation')

      const menus = [
        {
          code: 'contract-group',
          name: '合同管理',
          icon: '📜',
          isActive: true,
          isGroup: true,
          children: [
            { code: 'contracts', name: '合同管理', icon: '📜', isActive: true, sortOrder: 1 },
            { code: 'contract-templates', name: '合同模板', icon: '📄', isActive: true, sortOrder: 2 },
            { code: 'contract-archives', name: '合同归档', icon: '📁', isActive: true, sortOrder: 3 },
          ],
        },
      ]

      const sections = dbMenusToNavSections(menus)
      expect(sections[0].type).toBe('group')
      expect(sections[0].children).toHaveLength(3)
    })
  })
})