import { describe, expect, it } from 'vitest'
import { toFriendlyError } from './businessErrors'

/**
 * businessErrors.ts 测试：业务错误友好转换
 *
 * 测试范围：
 * - toFriendlyError：将后端技术错误转换为带引导的业务提示
 *
 * 业务关键性：
 * - 用户体验核心模块，错误提示直接影响用户操作引导
 * - 涉及质量检验（IQC）、库存、状态流转等关键业务场景
 * - 确保每种错误场景都有明确的用户引导路径
 */

describe('toFriendlyError', () => {
  describe('IQC 来料检验阻断错误', () => {
    it('识别中文 IQC 阻断错误', () => {
      const msg = '来料检验不合格，已阻断工序流转'
      const result = toFriendlyError(msg)
      expect(result).toContain('来料检验不合格')
      expect(result).toContain('质量检验')
      expect(result).toContain('检验记录')
    })

    it('识别 IQC fail 英文错误', () => {
      const msg = 'IQC check failed, blocked'
      const result = toFriendlyError(msg)
      expect(result).toContain('来料检验不合格')
      expect(result).toContain('特采评估')
    })

    it('识别 iqc blocked 小写错误', () => {
      const msg = 'iqc is blocked'
      const result = toFriendlyError(msg)
      expect(result).toContain('来料检验不合格')
    })

    it('识别已阻断工序流转错误', () => {
      const msg = '已阻断工序流转，请处理不合格品'
      const result = toFriendlyError(msg)
      expect(result).toContain('来料检验不合格')
    })
  })

  describe('IQC 未完成错误', () => {
    it('识别来料检验尚未完成错误', () => {
      const msg = '来料检验尚未完成，无法创建生产工单'
      const result = toFriendlyError(msg)
      expect(result).toContain('来料检验尚未完成')
      expect(result).toContain('IQC')
      expect(result).toContain('生产工单')
    })

    it('识别 IQC pending 错误', () => {
      const msg = 'IQC is pending, please wait'
      const result = toFriendlyError(msg)
      expect(result).toContain('来料检验尚未完成')
    })
  })

  describe('库存不足错误', () => {
    it('识别中文库存不足错误', () => {
      const msg = '库存不足，无法出库'
      const result = toFriendlyError(msg)
      expect(result).toContain('库存不足')
      expect(result).toContain('仓储库存')
      expect(result).toContain('原料采购')
    })

    it('识别 insufficient stock 英文错误', () => {
      const msg = 'insufficient stock for this operation'
      const result = toFriendlyError(msg)
      expect(result).toContain('库存不足')
    })
  })

  describe('状态流转不合法错误', () => {
    it('识别状态流转不合法错误', () => {
      const msg = '状态流转不合法，当前状态不允许此操作'
      const result = toFriendlyError(msg)
      expect(result).toContain('当前单据状态不允许此操作')
      expect(result).toContain('工序前置条件')
    })

    it('识别 invalid transition 英文错误', () => {
      const msg = 'invalid state transition detected'
      const result = toFriendlyError(msg)
      expect(result).toContain('当前单据状态不允许此操作')
    })
  })

  describe('系统内部错误', () => {
    it('识别 NullPointerException', () => {
      const msg = 'NullPointerException at line 42'
      const result = toFriendlyError(msg)
      expect(result).toContain('系统处理异常')
      expect(result).toContain('联系管理员')
    })

    it('识别 Error Code 500', () => {
      const msg = 'Error Code 500: Internal Server Error'
      const result = toFriendlyError(msg)
      expect(result).toContain('系统处理异常')
    })

    it('识别 internal server error', () => {
      const msg = 'An internal server error occurred'
      const result = toFriendlyError(msg)
      expect(result).toContain('系统处理异常')
    })
  })

  describe('透传已有业务提示', () => {
    it('包含"请前往"的消息直接透传', () => {
      const msg = '请前往系统设置配置参数'
      const result = toFriendlyError(msg)
      expect(result).toBe(msg)
    })

    it('包含"无法进入"的消息直接透传', () => {
      const msg = '无法进入该页面，请联系管理员'
      const result = toFriendlyError(msg)
      expect(result).toBe(msg)
    })
  })

  describe('普通错误消息', () => {
    it('普通错误消息原样返回', () => {
      const msg = '参数校验失败，请检查输入'
      const result = toFriendlyError(msg)
      expect(result).toBe(msg)
    })

    it('空字符串返回默认提示', () => {
      const result = toFriendlyError('')
      expect(result).toBe('操作失败，请稍后重试')
    })
  })

  describe('边界情况', () => {
    it('完全不匹配的错误原样返回', () => {
      const msg = 'some random error message'
      const result = toFriendlyError(msg)
      expect(result).toBe(msg)
    })

    it('部分匹配关键词返回友好提示', () => {
      const msg = '库存不足，请稍后重试'
      const result = toFriendlyError(msg)
      expect(result).toContain('库存不足')
      expect(result).toContain('仓储库存')
    })

    it('大小写不敏感匹配', () => {
      const msg = 'INSUFFICIENT STOCK'
      const result = toFriendlyError(msg)
      expect(result).toContain('库存不足')
    })
  })

  describe('业务场景覆盖', () => {
    it('生产场景 - IQC 未完成', () => {
      const msg = 'IQC pending - cannot start production'
      const result = toFriendlyError(msg)
      expect(result).toContain('来料检验')
      expect(result).toContain('生产工单')
    })

    it('出库场景 - 库存不足', () => {
      const msg = 'insufficient stock for outbound'
      const result = toFriendlyError(msg)
      expect(result).toContain('库存不足')
      expect(result).toContain('出库')
    })

    it('审批场景 - 状态流转', () => {
      const msg = 'invalid transition: draft -> approved'
      const result = toFriendlyError(msg)
      expect(result).toContain('单据状态')
      expect(result).toContain('前置条件')
    })
  })
})
