import request from './request'

/**
 * 全局聚合搜索结果项
 *
 * 后端返回的字段统一使用下划线命名，覆盖：
 *   - type:           实体类型（project / contract / field_document / batch / purchase_order ...）
 *   - id:             实体主键 ? *   - title : 主标题（编号 + 名称）
 *   - subtitle:       副标题（业务说明）
 *   - code:           编号（合同号 / 项目号 / 单号 / 物料号 ...）
 *   - status:         状态 ? *   - project_id : 关联项目 ? *   - batch_id : 关联批次 ? *   - correlation_id : 关联链路 ID ? *   - extra : 类型相关的额外字段
 */
export interface SearchHit {
  type: string
  id: string
  title: string
  subtitle?: string
  code?: string
  status?: string
  project_id?: string
  batch_id?: string
    correlation_id?: string
  extra?: Record<string, unknown>
}

export interface SearchGlobalResponse {
  keyword: string
  exact: boolean
  groups: Record<string, SearchHit[]>
  items: SearchHit[]
  total: number
}

export interface SearchQuickResponse {
  items: SearchHit[]
  total: number
}

/**
 * 全局搜索可选参数
 *
 *   - exact:        是否精确匹配（默认 false，使用 LIKE 模糊匹配）
 *   - types:        限定实体类型；可传 ['project', 'contract', ...] 或中文别名 ? *   - field : 限定搜索字段（如 'contract_no'、'field_doc_no'、'code'）
 *   - limit:        每个实体类型最多返回条数（默认 5；快搜模式默认 8）
 */
export interface SearchOptions {
  exact?: boolean
  types?: string[]
  field?: string
  limit?: number
}

function buildSearchParams(query: string, options: SearchOptions = {}): Record<string, string> {
  const params: Record<string, string> = { query }
  if (options.exact) params.exact = '1'
  if (options.types?.length) params.types = options.types.join(',')
  if (options.field) params.field = options.field
  if (options.limit && options.limit > 0) params.limit = String(options.limit)
  return params
}

/**
 * 全局聚合搜索 — 同时返回分组结果与扁平结果，支持精确/模糊、类型过滤、字段限定。
 *
 * 覆盖搜索维度：
 *   - 项目：项目编号(code)、项目名称(name)、备注、状态、当前阶段、项目ID
 *   - 合同：合同编号、标题、合同类型、阶段、ID、关联项目编号/名称、签约方、标的物、链路ID
 *   - 表单：单号、备注、模块类型、关联项目编号/名称、链路ID
 *   - 批次：批次号、物料名、备注、当前阶段、生命周期
 *   - 采购/生产/销售单：单号、备注、状态
 *   - 发货：发货单号、运单号、承运商、状态
 *   - 回单：回单号、签收人、状态
 *   - 发票：发票号、票代码、购买方、销售方、状态
 *   - 客户/供应商：编号、名称、联系人/电话
 *   - 物料/产品：编号、名称、规格、分类
 *   - 链路ID：跨实体精确定位
 */
export async function globalSearch(query: string, options: SearchOptions = {}): Promise<SearchGlobalResponse> {
  const trimmed = (query || '').trim()
  if (!trimmed) {
    return { keyword: '', exact: false, groups: {}, items: [], total: 0 }
  }
  const data = await request.get<SearchGlobalResponse>('/search/global', {
    params: buildSearchParams(trimmed, options),
  })
  return data
}

/**
 * 顶栏快搜（仅扁平列表）。默认 limit=8，体验更轻量。
 */
export async function quickSearch(query: string, options: SearchOptions = {}): Promise<SearchHit[]> {
  const trimmed = (query || '').trim()
  if (!trimmed) return []
  const data = await request.get<SearchQuickResponse>('/search/quick', {
    params: buildSearchParams(trimmed, options),
  })
  return data?.items || []
}
