import type { WorkflowActionMap } from '@/components/types/componentTypes'

/** 采购订单工作流按钮映射 */
export const PURCHASE_ORDER_WORKFLOW: WorkflowActionMap = {
  draft: [{ key: 'submit', label: '提交审批', type: 'primary' }],
  submitted: [
    { key: 'approve', label: '审批通过', type: 'primary' },
    { key: 'reject', label: '驳回', type: 'error', confirmText: '确认驳回该采购单？'},
  ],
  approved: [{ key: 'ship', label: '确认发货', type: 'primary', confirmText: '确认供应商已发货？'}],
  shipped: [{ key: 'receive', label: '确认收货', type: 'primary', confirmText: '确认已收货并触发来料检验？'}],
  received: [{ key: 'close', label: '关闭订单', type: 'primary' }],
  rejected: [{ key: 'cancel', label: '取消', type: 'warning', confirmText: '确认取消该采购单？'}],
}

/** 生产工单工作流（报工由详情页单独处理） */
export const PRODUCTION_ORDER_WORKFLOW: WorkflowActionMap = {
  planned: [{ key: 'release', label: '下达', type: 'primary' }],
  released: [{ key: 'start', label: '开工', type: 'primary', confirmText: '确认开工并自动领料？'}],
  in_progress: [
    { key: 'inspect', label: '送检', type: 'primary' },
    { key: 'pause', label: '暂停', type: 'warning' },
  ],
  paused: [{ key: 'resume', label: '恢复', type: 'primary' }],
  quality_check: [{ key: 'complete', label: '完工', type: 'primary', confirmText: '确认完工并触发成品检验？'}],
  completed: [{ key: 'close', label: '关闭', type: 'default' }],
}

/** 发货单工作流 */
export const SHIPMENT_WORKFLOW: WorkflowActionMap = {
  created: [{ key: 'ship', label: '确认发运', type: 'primary' }],
  picking: [{ key: 'ship', label: '确认发运', type: 'primary' }],
  shipped: [
    { key: 'track', label: '更新在途', type: 'default' },
    { key: 'deliver', label: '确认送达', type: 'primary' },
  ],
  in_transit: [
    { key: 'track', label: '更新在途', type: 'default' },
    { key: 'deliver', label: '确认送达', type: 'primary' },
  ],
  delivered: [],
  received: [{ key: 'close', label: '关闭', type: 'default' }],
}

/** 销售订单工作流 */
export const SALES_ORDER_WORKFLOW: WorkflowActionMap = {
  draft: [
    { key: 'confirm', label: '确认订单', type: 'primary' },
    { key: 'cancel', label: '取消', type: 'warning', confirmText: '确认取消该销售订单？'},
  ],
  confirmed: [
    { key: 'ship', label: '标记已发货', type: 'primary' },
    { key: 'cancel', label: '取消', type: 'warning', confirmText: '确认取消该销售订单？'},
  ],
  shipped: [{ key: 'close', label: '关闭', type: 'default' }],
}

/** 出库单工作流 */
export const OUTBOUND_ORDER_WORKFLOW: WorkflowActionMap = {
  draft: [{ key: 'confirm', label: '确认出库', type: 'primary', confirmText: '确认出库并扣减库存？'}],
}
