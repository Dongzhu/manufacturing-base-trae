/** 将后端技术错误转为带引导的业务提示 */
const GUIDED_ERRORS: Array<{ pattern: RegExp; message: string }> = [
  {
    pattern: /来料检验不合格.*阻断|已阻断工序流转|IQC.*fail|iqc.*blocked/i,
    message: '该批次来料检验不合格，已阻断工序流转。请前往【质量检验 → 检验记录】处理不合格品后重试，或联系质检员进行特采评估。',
  },
  {
    pattern: /来料检验尚未完成|IQC.*pending/i,
    message: '来料检验尚未完成。请先在【质量检验 → 检验记录】完成来料检验（IQC）合格后再创建生产工单。',
  },
  {
    pattern: /库存不足|insufficient.*stock/i,
    message: '库存不足，无法完成出库。请前往【仓储库存】核对可用库存，或前往【原料采购】补录采购单。',
  },
  {
    pattern: /状态流转不合法|invalid.*transition/i,
    message: '当前单据状态不允许此操作。请检查工序前置条件是否已满足，或刷新页面后重试。',
  },
  {
    pattern: /NullPointer|Error Code 500|internal server error/i,
    message: '系统处理异常，请稍后重试。如持续失败，请联系管理员并说明操作步骤。',
  },
]

export function toFriendlyError(raw: string): string {
  for (const { pattern, message } of GUIDED_ERRORS) {
    if (pattern.test(raw)) return message
  }
  if (raw.includes('请前往') || raw.includes('无法进入')) return raw
  return raw || '操作失败，请稍后重试'}
