import { describe, it, expect } from 'vitest'
import {
  PURCHASE_ORDER_WORKFLOW,
  PRODUCTION_ORDER_WORKFLOW,
  SHIPMENT_WORKFLOW,
  SALES_ORDER_WORKFLOW,
  OUTBOUND_ORDER_WORKFLOW,
} from './workflowActions'

describe('config/workflowActions.ts', () => {
  describe('PURCHASE_ORDER_WORKFLOW', () => {
    it('包含 draft 状态', () => {
      expect(PURCHASE_ORDER_WORKFLOW.draft).toBeDefined()
      expect(PURCHASE_ORDER_WORKFLOW.draft.length).toBeGreaterThan(0)
    })

    it('draft 状态有提交审批按钮', () => {
      const submit = PURCHASE_ORDER_WORKFLOW.draft.find((a) => a.key === 'submit')
      expect(submit).toBeDefined()
      expect(submit!.label).toContain('提交')
    })

    it('submitted 状态有审批通过和驳回按钮', () => {
      expect(PURCHASE_ORDER_WORKFLOW.submitted.find((a) => a.key === 'approve')).toBeDefined()
      expect(PURCHASE_ORDER_WORKFLOW.submitted.find((a) => a.key === 'reject')).toBeDefined()
    })

    it('rejected 状态有取消按钮', () => {
      expect(PURCHASE_ORDER_WORKFLOW.rejected.find((a) => a.key === 'cancel')).toBeDefined()
    })

    it('每个按钮包含 key/label/type', () => {
      Object.values(PURCHASE_ORDER_WORKFLOW).forEach((actions) => {
        actions.forEach((a) => {
          expect(a.key).toBeTruthy()
          expect(a.label).toBeTruthy()
          expect(a.type).toBeTruthy()
        })
      })
    })

    it('reject 按钮有 confirmText', () => {
      const reject = PURCHASE_ORDER_WORKFLOW.submitted.find((a) => a.key === 'reject')
      expect(reject!.confirmText).toBeTruthy()
    })
  })

  describe('PRODUCTION_ORDER_WORKFLOW', () => {
    it('包含 planned 状态有下达按钮', () => {
      expect(PRODUCTION_ORDER_WORKFLOW.planned.find((a) => a.key === 'release')).toBeDefined()
    })

    it('released 状态有开工按钮', () => {
      expect(PRODUCTION_ORDER_WORKFLOW.released.find((a) => a.key === 'start')).toBeDefined()
    })

    it('in_progress 状态有送检和暂停按钮', () => {
      expect(PRODUCTION_ORDER_WORKFLOW.in_progress.find((a) => a.key === 'inspect')).toBeDefined()
      expect(PRODUCTION_ORDER_WORKFLOW.in_progress.find((a) => a.key === 'pause')).toBeDefined()
    })

    it('paused 状态有恢复按钮', () => {
      expect(PRODUCTION_ORDER_WORKFLOW.paused.find((a) => a.key === 'resume')).toBeDefined()
    })

    it('quality_check 状态有完工按钮', () => {
      expect(PRODUCTION_ORDER_WORKFLOW.quality_check.find((a) => a.key === 'complete')).toBeDefined()
    })

    it('completed 状态有关闭按钮', () => {
      expect(PRODUCTION_ORDER_WORKFLOW.completed.find((a) => a.key === 'close')).toBeDefined()
    })
  })

  describe('SHIPMENT_WORKFLOW', () => {
    it('created 状态有确认发运按钮', () => {
      expect(SHIPMENT_WORKFLOW.created.find((a) => a.key === 'ship')).toBeDefined()
    })

    it('shipped 状态有更新在途和确认送达按钮', () => {
      expect(SHIPMENT_WORKFLOW.shipped.find((a) => a.key === 'track')).toBeDefined()
      expect(SHIPMENT_WORKFLOW.shipped.find((a) => a.key === 'deliver')).toBeDefined()
    })

    it('delivered 状态为空数组（无操作）', () => {
      expect(SHIPMENT_WORKFLOW.delivered).toEqual([])
    })

    it('received 状态有关闭按钮', () => {
      expect(SHIPMENT_WORKFLOW.received.find((a) => a.key === 'close')).toBeDefined()
    })
  })

  describe('SALES_ORDER_WORKFLOW', () => {
    it('draft 状态有确认订单和取消按钮', () => {
      expect(SALES_ORDER_WORKFLOW.draft.find((a) => a.key === 'confirm')).toBeDefined()
      expect(SALES_ORDER_WORKFLOW.draft.find((a) => a.key === 'cancel')).toBeDefined()
    })

    it('confirmed 状态有标记已发货和取消按钮', () => {
      expect(SALES_ORDER_WORKFLOW.confirmed.find((a) => a.key === 'ship')).toBeDefined()
      expect(SALES_ORDER_WORKFLOW.confirmed.find((a) => a.key === 'cancel')).toBeDefined()
    })

    it('shipped 状态有关闭按钮', () => {
      expect(SALES_ORDER_WORKFLOW.shipped.find((a) => a.key === 'close')).toBeDefined()
    })
  })

  describe('OUTBOUND_ORDER_WORKFLOW', () => {
    it('draft 状态有确认出库按钮', () => {
      expect(OUTBOUND_ORDER_WORKFLOW.draft.find((a) => a.key === 'confirm')).toBeDefined()
    })

    it('确认出库按钮有 confirmText', () => {
      const confirm = OUTBOUND_ORDER_WORKFLOW.draft.find((a) => a.key === 'confirm')
      expect(confirm!.confirmText).toBeTruthy()
    })
  })

  describe('所有工作流通用验证', () => {
    it('所有按钮 type 为有效值', () => {
      const validTypes = ['primary', 'default', 'error', 'warning']
      const allWorkflows = [
        ...Object.values(PURCHASE_ORDER_WORKFLOW),
        ...Object.values(PRODUCTION_ORDER_WORKFLOW),
        ...Object.values(SHIPMENT_WORKFLOW),
        ...Object.values(SALES_ORDER_WORKFLOW),
        ...Object.values(OUTBOUND_ORDER_WORKFLOW),
      ]
      allWorkflows.forEach((actions) => {
        actions.forEach((a) => {
          expect(validTypes).toContain(a.type)
        })
      })
    })
  })
})
