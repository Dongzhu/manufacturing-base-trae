import { describe, it, expect } from 'vitest'
import { NAV_ICON_MAP, getNavIcon } from './navIcons'

/**
 * navIcons.ts 测试：导航图标映射配置
 *
 * 测试范围：
 * - NAV_ICON_MAP：完整映射表验证
 * - getNavIcon：图标查询函数
 * - 所有导航key是否有对应图标
 * - v1.7.2-correction-phase1 新增的4个缩略图验证
 *
 * 业务关键性：
 * - 下游使用广泛的核心模块（所有导航UI都依赖）
 * - 缺少测试覆盖会导致导航图标缺失不易被发现
 * - 新增图标补全需要回归测试保护
 */

describe('NAV_ICON_MAP', () => {
  describe('核心导航图标覆盖', () => {
    it('仪表盘入口有图标', () => {
      expect(NAV_ICON_MAP['dashboard']).toBeDefined()
    })

    it('采购组导航图标', () => {
      expect(NAV_ICON_MAP['procurement-group']).toBeDefined()
      expect(NAV_ICON_MAP['purchase-suppliers']).toBeDefined()
      expect(NAV_ICON_MAP['purchase-materials']).toBeDefined()
      expect(NAV_ICON_MAP['purchase-orders']).toBeDefined()
    })

    it('生产组导航图标', () => {
      expect(NAV_ICON_MAP['production-group']).toBeDefined()
      expect(NAV_ICON_MAP['production-orders']).toBeDefined()
      expect(NAV_ICON_MAP['production-products']).toBeDefined()
      expect(NAV_ICON_MAP['production-boms']).toBeDefined()
    })

    it('质量组导航图标', () => {
      expect(NAV_ICON_MAP['quality-group']).toBeDefined()
      expect(NAV_ICON_MAP['quality-inspections']).toBeDefined()
      expect(NAV_ICON_MAP['quality-templates']).toBeDefined()
    })

    it('仓储组导航图标', () => {
      expect(NAV_ICON_MAP['outbound-group']).toBeDefined()
      expect(NAV_ICON_MAP['warehouse-outbound']).toBeDefined()
      expect(NAV_ICON_MAP['warehouse-inventory']).toBeDefined()
    })

    it('发货组导航图标', () => {
      expect(NAV_ICON_MAP['shipping-group']).toBeDefined()
      expect(NAV_ICON_MAP['shipments']).toBeDefined()
      expect(NAV_ICON_MAP['logistics-customers']).toBeDefined()
      expect(NAV_ICON_MAP['sales-orders']).toBeDefined()
    })

    it('现场组导航图标', () => {
      expect(NAV_ICON_MAP['installations']).toBeDefined()
      expect(NAV_ICON_MAP['acceptances']).toBeDefined()
      expect(NAV_ICON_MAP['delivery-receipts']).toBeDefined()
      expect(NAV_ICON_MAP['assets']).toBeDefined()
    })

    it('财务组导航图标', () => {
      expect(NAV_ICON_MAP['finance-invoices']).toBeDefined()
      expect(NAV_ICON_MAP['finance-invoice-templates']).toBeDefined()
      expect(NAV_ICON_MAP['finance-invoice-design']).toBeDefined()
      expect(NAV_ICON_MAP['finance-payments']).toBeDefined()
      expect(NAV_ICON_MAP['finance-dashboard']).toBeDefined()
      expect(NAV_ICON_MAP['cash-receipts']).toBeDefined()
      expect(NAV_ICON_MAP['customs-payments']).toBeDefined()
      expect(NAV_ICON_MAP['goods-settlement']).toBeDefined()
      expect(NAV_ICON_MAP['project-settlement']).toBeDefined()
      expect(NAV_ICON_MAP['purchase-invoices']).toBeDefined()
    })

    it('项目/合同组导航图标', () => {
      expect(NAV_ICON_MAP['projects']).toBeDefined()
      expect(NAV_ICON_MAP['contracts']).toBeDefined()
      expect(NAV_ICON_MAP['contract-template-list']).toBeDefined()
    })

    it('追溯组导航图标', () => {
      expect(NAV_ICON_MAP['trace-graph']).toBeDefined()
    })

    it('系统组导航图标', () => {
      expect(NAV_ICON_MAP['custom-templates']).toBeDefined()
      expect(NAV_ICON_MAP['settings']).toBeDefined()
    })
  })

  describe('V2.0 十步工序导航图标覆盖', () => {
    it('工序分组导航图标（V2.0侧栏结构）', () => {
      // V2.0侧栏工序分组图标
      expect(NAV_ICON_MAP['shipping-group']).toBeDefined()
      expect(NAV_ICON_MAP['outbound-group']).toBeDefined()
      expect(NAV_ICON_MAP['quality-group']).toBeDefined()
      expect(NAV_ICON_MAP['production-group']).toBeDefined()
      expect(NAV_ICON_MAP['procurement-group']).toBeDefined()
    })
  })

  describe('v1.7.2-correction-phase1 新增缩略图验证', () => {
    it('新增的4个导航缩略图有对应图标', () => {
      // v1.7.2-correction-phase1: 补全缺失的导航缩略图
      expect(NAV_ICON_MAP['field-dashboard']).toBeDefined()
      expect(NAV_ICON_MAP['finance-dashboard']).toBeDefined()
      expect(NAV_ICON_MAP['template-samples']).toBeDefined()
      expect(NAV_ICON_MAP['template-data-sources']).toBeDefined()
    })

    it('新增图标为有效的 LucideIcon 函数组件', () => {
      // LucideIcon 是 Vue 函数组件，typeof 为 'function'
      expect(typeof NAV_ICON_MAP['field-dashboard']).toBe('function')
      expect(typeof NAV_ICON_MAP['finance-dashboard']).toBe('function')
      expect(typeof NAV_ICON_MAP['template-samples']).toBe('function')
      expect(typeof NAV_ICON_MAP['template-data-sources']).toBe('function')
    })
  })

  describe('图标类型验证', () => {
    it('所有图标都是有效的 LucideIcon 函数组件', () => {
      const keys = Object.keys(NAV_ICON_MAP)
      for (const key of keys) {
        const icon = NAV_ICON_MAP[key]
        expect(icon).toBeDefined()
        // LucideIcon 是 Vue 函数组件，typeof 为 'function'
        expect(typeof icon).toBe('function')
      }
    })

    it('映射表包含关键图标', () => {
      const dashboardIcon = NAV_ICON_MAP['dashboard']
      expect(dashboardIcon).toBeDefined()
      expect(typeof dashboardIcon).toBe('function')
    })
  })

  describe('映射完整性', () => {
    it('映射表无重复key', () => {
      const keys = Object.keys(NAV_ICON_MAP)
      const uniqueKeys = new Set(keys)
      expect(keys.length).toBe(uniqueKeys.size)
    })

    it('映射表包含足够数量的导航key', () => {
      // 映射表已覆盖主要导航
      const keys = Object.keys(NAV_ICON_MAP)
      expect(keys.length).toBeGreaterThan(40)
    })
  })

  describe('特殊导航key', () => {
    it('其他辅助导航key有图标', () => {
      expect(NAV_ICON_MAP['more']).toBeDefined()
      expect(NAV_ICON_MAP['brand']).toBeDefined()
      expect(NAV_ICON_MAP['visual-editor']).toBeDefined()
    })
  })
})

describe('getNavIcon', () => {
  describe('有效key查询', () => {
    it('返回有效导航key的图标', () => {
      const icon = getNavIcon('dashboard')
      expect(icon).toBeDefined()
      expect(typeof icon).toBe('function')
    })

    it('返回工序分组图标', () => {
      const icon = getNavIcon('procurement-group')
      expect(icon).toBeDefined()
      expect(typeof icon).toBe('function')
    })

    it('返回财务分组图标', () => {
      const icon = getNavIcon('finance-dashboard')
      expect(icon).toBeDefined()
      expect(typeof icon).toBe('function')
    })

    it('返回v1.7.2新增缩略图图标', () => {
      const fieldDashboard = getNavIcon('field-dashboard')
      expect(fieldDashboard).toBeDefined()
      expect(typeof fieldDashboard).toBe('function')

      const financeDashboard = getNavIcon('finance-dashboard')
      expect(financeDashboard).toBeDefined()
      expect(typeof financeDashboard).toBe('function')

      const templateSamples = getNavIcon('template-samples')
      expect(templateSamples).toBeDefined()
      expect(typeof templateSamples).toBe('function')

      const templateDataSources = getNavIcon('template-data-sources')
      expect(templateDataSources).toBeDefined()
      expect(typeof templateDataSources).toBe('function')
    })
  })

  describe('无效key查询', () => {
    it('无效key返回 undefined', () => {
      expect(getNavIcon('non-existent-key')).toBeUndefined()
    })

    it('空字符串返回 undefined', () => {
      expect(getNavIcon('')).toBeUndefined()
    })

    it('大小写敏感查询', () => {
      // navIcons key是大小写敏感的
      expect(getNavIcon('Dashboard')).toBeUndefined()
      expect(getNavIcon('DASHBOARD')).toBeUndefined()
      expect(getNavIcon('dashboard')).toBeDefined()
    })
  })

  describe('典型使用场景', () => {
    it('侧栏导航菜单查询', () => {
      // 侧栏导航通常会查询这些key
      const sidebarKeys = [
        'dashboard',
        'procurement-group',
        'purchase-orders',
        'production-group',
        'quality-group',
        'shipping-group',
        'outbound-group',
      ]

      for (const key of sidebarKeys) {
        const icon = getNavIcon(key)
        expect(icon).toBeDefined()
      }
    })

    it('顶部导航菜单查询', () => {
      // 顶部导航可能查询这些key
      const topbarKeys = ['settings', 'more', 'brand']

      for (const key of topbarKeys) {
        const icon = getNavIcon(key)
        expect(icon).toBeDefined()
      }
    })

    it('面包屑导航图标查询', () => {
      // 面包屑可能查询的导航key
      const breadcrumbKeys = ['projects', 'contracts', 'shipments', 'acceptances']

      for (const key of breadcrumbKeys) {
        const icon = getNavIcon(key)
        expect(icon).toBeDefined()
      }
    })
  })

  describe('业务场景覆盖', () => {
    it('采购场景导航图标', () => {
      expect(getNavIcon('purchase-orders')).toBeDefined()
      expect(getNavIcon('purchase-suppliers')).toBeDefined()
      expect(getNavIcon('purchase-materials')).toBeDefined()
    })

    it('生产场景导航图标', () => {
      expect(getNavIcon('production-orders')).toBeDefined()
      expect(getNavIcon('production-products')).toBeDefined()
      expect(getNavIcon('production-boms')).toBeDefined()
    })

    it('质检场景导航图标', () => {
      expect(getNavIcon('quality-inspections')).toBeDefined()
      expect(getNavIcon('quality-templates')).toBeDefined()
    })

    it('仓储场景导航图标', () => {
      expect(getNavIcon('warehouse-outbound')).toBeDefined()
      expect(getNavIcon('warehouse-inventory')).toBeDefined()
    })

    it('发货场景导航图标', () => {
      expect(getNavIcon('shipments')).toBeDefined()
      expect(getNavIcon('sales-orders')).toBeDefined()
    })

    it('现场场景导航图标', () => {
      expect(getNavIcon('installations')).toBeDefined()
      expect(getNavIcon('acceptances')).toBeDefined()
      expect(getNavIcon('delivery-receipts')).toBeDefined()
    })

    it('财务场景导航图标', () => {
      expect(getNavIcon('finance-invoices')).toBeDefined()
      expect(getNavIcon('finance-payments')).toBeDefined()
      expect(getNavIcon('finance-dashboard')).toBeDefined()
    })
  })
})