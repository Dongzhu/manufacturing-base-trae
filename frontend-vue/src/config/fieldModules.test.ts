import { describe, it, expect } from 'vitest'
import { FIELD_MODULES, getFieldModule } from './fieldModules'

describe('config/fieldModules.ts', () => {
  describe('FIELD_MODULES 数据完整性', () => {
    it('包含 4 个现场模块', () => {
      expect(Object.keys(FIELD_MODULES).sort()).toEqual(
        ['acceptances', 'assets', 'delivery-receipts', 'installations'].sort(),
      )
    })

    it('每个模块都有完整字段', () => {
      for (const [key, m] of Object.entries(FIELD_MODULES)) {
        expect(m.key).toBe(key)
        expect(m.apiPath).toBeTruthy()
        expect(m.storeKey).toBeTruthy()
        expect(m.title).toBeTruthy()
        expect(m.stage).toBeTruthy()
        expect(m.noPrefix).toBeTruthy()
        expect(m.description).toBeTruthy()
        expect(m.listRoute).toBeTruthy()
        expect(m.createRoute).toBeTruthy()
        expect(m.detailRoute).toBeTruthy()
        expect(m.editRoute).toBeTruthy()
      }
    })

    it('storeKey 唯一', () => {
      const storeKeys = Object.values(FIELD_MODULES).map((m) => m.storeKey)
      expect(new Set(storeKeys).size).toBe(storeKeys.length)
    })

    it('noPrefix 唯一', () => {
      const prefixes = Object.values(FIELD_MODULES).map((m) => m.noPrefix)
      expect(new Set(prefixes).size).toBe(prefixes.length)
    })

    it('apiPath 以 field/ 开头', () => {
      for (const m of Object.values(FIELD_MODULES)) {
        expect(m.apiPath.startsWith('field/')).toBe(true)
      }
    })
  })

  describe('delivery-receipts 模块', () => {
    it('配置正确', () => {
      const m = FIELD_MODULES['delivery-receipts']
      expect(m.title).toBe('签收入库')
      expect(m.stage).toBe('delivery-receipt')
      expect(m.noPrefix).toBe('DR')
      expect(m.storeKey).toBe('deliveryReceipts')
      expect(m.apiPath).toBe('field/delivery-receipts')
      expect(m.listRoute).toBe('delivery-receipts')
      expect(m.createRoute).toBe('delivery-receipt-create')
      expect(m.detailRoute).toBe('delivery-receipt-detail')
      expect(m.editRoute).toBe('delivery-receipt-edit')
    })
  })

  describe('installations 模块', () => {
    it('配置正确', () => {
      const m = FIELD_MODULES['installations']
      expect(m.title).toBe('安装调试')
      expect(m.stage).toBe('installation')
      expect(m.noPrefix).toBe('INS')
      expect(m.storeKey).toBe('installations')
      expect(m.listRoute).toBe('installations')
      expect(m.createRoute).toBe('installation-create')
      expect(m.detailRoute).toBe('installation-detail')
      expect(m.editRoute).toBe('installation-edit')
    })
  })

  describe('acceptances 模块', () => {
    it('配置正确', () => {
      const m = FIELD_MODULES['acceptances']
      expect(m.title).toBe('验收上线')
      expect(m.stage).toBe('acceptance')
      expect(m.noPrefix).toBe('ACC')
      expect(m.storeKey).toBe('acceptances')
      expect(m.listRoute).toBe('acceptances')
      expect(m.createRoute).toBe('acceptance-create')
      expect(m.detailRoute).toBe('acceptance-detail')
      expect(m.editRoute).toBe('acceptance-edit')
    })
  })

  describe('assets 模块', () => {
    it('配置正确', () => {
      const m = FIELD_MODULES['assets']
      expect(m.title).toBe('资产管理')
      expect(m.stage).toBe('assets')
      expect(m.noPrefix).toBe('AST')
      expect(m.storeKey).toBe('assets')
      expect(m.listRoute).toBe('assets')
      expect(m.createRoute).toBe('asset-create')
      expect(m.detailRoute).toBe('asset-detail')
      expect(m.editRoute).toBe('asset-edit')
    })
  })

  describe('getFieldModule', () => {
    it('返回存在的模块', () => {
      const m = getFieldModule('delivery-receipts')
      expect(m.key).toBe('delivery-receipts')
      expect(m.title).toBe('签收入库')
    })

    it('未知模块抛出错误', () => {
      expect(() => getFieldModule('unknown')).toThrow('未知现场模块: unknown')
    })

    it('错误消息包含传入的 key', () => {
      try {
        getFieldModule('nonexistent')
        throw new Error('应该抛出错误')
      } catch (e) {
        expect(e instanceof Error).toBe(true)
        expect((e as Error).message).toContain('nonexistent')
      }
    })
  })
})
