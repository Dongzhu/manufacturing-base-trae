import request from './request'

export interface Operation {
  id: string
  operation_code: string
  operation_name: string
  operation_type: string
  sequence_no: number
  is_key_point: boolean
  standard_cycle_time: number
  workstation_pattern: string
  defect_handling: string
  is_required: boolean
}

export interface ProductionLine {
  id: string
  line_code: string
  line_name: string
  line_type: string
  workshop: string
  capacity_per_hour: number
  shift_count: number
  status: string
}

export interface Workstation {
  id: string
  station_code: string
  station_name: string
  line_id: string
  line_code: string
  operation_code: string
  sequence_no: number
  station_type: string
  equipment_id: string
  ip_address: string
  status: string
}

export interface SerialNumber {
  id: string
  sn_no: string
  product_code: string
  product_name: string
  production_order_no: string
  batch_no: string
  project_code: string
  current_status: string
  current_operation_code: string
  current_workstation: string
  line_code: string
  first_pass_yield: boolean
  rework_count: number
  created_at: string
}

export interface SNPassRecord {
  id: string
  sn_no: string
  operation_code: string
  operation_name: string
  workstation: string
  equipment_name: string
  operator_name: string
  pass_status: string
  defect_codes: string[]
  defect_description: string
  duration_seconds: number
  created_at: string
}

export interface TestLog {
  id: string
  test_no: string
  test_type: string
  sn_no: string
  workstation: string
  equipment_name: string
  test_program: string
  test_program_version?: string
  operator_name: string
  test_result: string
  total_items: number
  pass_items: number
  fail_items: number
  duration_seconds: number
  defect_codes?: string[]
  remark?: string
  created_at: string
}

export interface FeederConfig {
  id: string
  bom_id: string
  production_line_id: string
  station_code: string
  feeder_slot: string
  material_code: string
  material_name: string
  material_spec: string
  quantity_per_panel: number
  feed_type: string
  is_key_material: boolean
  scan_required: boolean
}

export interface MaterialFeedingRecord {
  id: string
  feed_no: string
  production_order_no: string
  line_code: string
  station_code: string
  feeder_slot: string
  material_code: string
  material_batch_no: string
  quantity_loaded: number
  operator_name: string
  feed_type: string
  verify_result: string
  verify_message: string
  created_at: string
}

export interface EquipmentRecord {
  id: string
  equipment_id: string
  equipment_name: string
  equipment_type: string
  workstation: string
  status: string
  alarm_code: string
  alarm_message: string
  running_duration_seconds: number
  collected_at: string
}

export interface DefectCode {
  id: string
  defect_code: string
  defect_name: string
  defect_type: string
  operation_code: string
  severity: string
  description: string
  disposition: string
}

export interface DashboardStats {
  today_input: number
  today_output: number
  today_defect: number
  first_pass_yield: number
  in_progress_sns: number
  status_breakdown: Record<string, number>
  station_output: Record<string, number>
}

export interface ProductionDailyStats {
  date: string
  line_code: string
  input_count: number
  output_count: number
  defect_count: number
  first_pass_yield: number
  rework_count: number
  scrap_count: number
  equipment_alarm_count: number
}

export interface PageResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

const BASE = '/mes'

export const mesApi = {
  initAdapter: () => request.post(`${BASE}/adapter/init`),

  getOperations: () => request.get<Operation[]>(`${BASE}/operations`),
  getDefectCodes: (params?: { operation_code?: string; defect_type?: string }) =>
    request.get<DefectCode[]>(`${BASE}/defect-codes`, { params }),

  getProductionLines: () => request.get<ProductionLine[]>(`${BASE}/production-lines`),
  getWorkstations: (params?: { line_code?: string }) =>
    request.get<Workstation[]>(`${BASE}/workstations`, { params }),

  getDashboardStats: (params?: { line_code?: string }) =>
    request.get<DashboardStats>(`${BASE}/dashboard`, { params }),
  getProductionStats: (params?: { line_code?: string; days?: number }) =>
    request.get<ProductionDailyStats[]>(`${BASE}/stats`, { params }),

  generateSNs: (data: {
    product_id?: string
    product_code: string
    product_name?: string
    bom_id?: string
    production_order_id?: string
    production_order_no?: string
    batch_id?: string
    batch_no?: string
    project_id?: string
    project_code?: string
    line_code?: string
    quantity: number
  }) => request.post<{ sns: string[]; first_sn: string; last_sn: string; quantity: number }>(`${BASE}/sn/generate`, data),

  listSNs: (params: {
    page?: number
    page_size?: number
    sn_no?: string
    status?: string
    product_code?: string
    production_order_no?: string
    batch_no?: string
  }) => request.get<PageResult<SerialNumber>>(`${BASE}/sn`, { params }),
  getSN: (sn: string) => request.get<SerialNumber>(`${BASE}/sn/${sn}`),
  getSNTrace: (sn: string) => request.get(`${BASE}/sn/${sn}/trace`),

  scanPass: (data: {
    sn_no: string
    workstation: string
    operation_code?: string
    operator_id?: string
    operator_name?: string
    pass_status?: string
    defect_codes?: string[]
    defect_description?: string
    test_data?: Record<string, unknown>
    equipment_id?: string
    equipment_name?: string
    equipment_params?: Record<string, unknown>
    remark?: string
    force_pass?: boolean
  }) => request.post(`${BASE}/scan-pass`, data),

  getPassRecords: (params: {
    page?: number
    page_size?: number
    sn_no?: string
    production_order_no?: string
    workstation?: string
    pass_status?: string
  }) => request.get<PageResult<SNPassRecord>>(`${BASE}/pass-records`, { params }),

  createTestLog: (data: {
    test_type: string
    sn_no?: string
    production_order_id?: string
    batch_id?: string
    material_id?: string
    material_batch_no?: string
    workstation: string
    equipment_id?: string
    equipment_name?: string
    test_program?: string
    test_program_version?: string
    operator_id?: string
    operator_name?: string
    test_result: string
    total_items?: number
    pass_items?: number
    fail_items?: number
    fail_item_details?: unknown[]
    test_values?: Record<string, unknown>
    test_data_file_url?: string
    test_screenshot_url?: string
    defect_codes?: string[]
    remark?: string
    duration_seconds?: number
  }) => request.post<TestLog>(`${BASE}/test-logs`, data),
  listTestLogs: (params: {
    page?: number
    page_size?: number
    test_type?: string
    sn_no?: string
    workstation?: string
    test_result?: string
  }) => request.get<PageResult<TestLog>>(`${BASE}/test-logs`, { params }),
  getTestLog: (id: string) => request.get<TestLog>(`${BASE}/test-logs/${id}`),

  upsertFeederConfig: (data: {
    bom_id: string
    production_line_id: string
    station_code: string
    feeder_slot: string
    feeder_id?: string
    material_id: string
    material_code: string
    material_name?: string
    material_spec?: string
    bom_item_id?: string
    quantity_per_panel?: number
    panel_size?: number
    alternative_materials?: string[]
    feed_type?: string
    is_key_material?: boolean
    scan_required?: boolean
    remark?: string
  }) => request.post<FeederConfig>(`${BASE}/feeder-configs`, data),
  listFeederConfigs: (params?: { bom_id?: string; production_line_id?: string; station_code?: string }) =>
    request.get<FeederConfig[]>(`${BASE}/feeder-configs`, { params }),
  verifyFeeding: (params: {
    bom_id: string
    line_code: string
    station_code: string
    feeder_slot: string
    material_code: string
    material_batch_no?: string
  }) => request.get<{ pass: boolean; message: string }>(`${BASE}/feeder/verify`, { params }),

  recordFeeding: (data: {
    production_order_id: string
    production_order_no?: string
    bom_id: string
    line_code: string
    station_code: string
    feeder_slot: string
    feeder_id?: string
    material_id: string
    material_code: string
    material_batch_no: string
    material_lot_no?: string
    quantity_loaded?: number
    operator_id?: string
    operator_name?: string
    feed_type: string
    material_sn?: string
    remark?: string
  }) => request.post<MaterialFeedingRecord>(`${BASE}/feeding`, data),
  listFeedingRecords: (params: {
    page?: number
    page_size?: number
    production_order_no?: string
    line_code?: string
    station_code?: string
    material_code?: string
  }) => request.get<PageResult<MaterialFeedingRecord>>(`${BASE}/feeding-records`, { params }),

  recordEquipmentData: (data: {
    equipment_id: string
    equipment_name?: string
    equipment_type?: string
    production_line_id?: string
    workstation?: string
    production_order_id?: string
    sn_no?: string
    status: string
    running_duration_seconds?: number
    alarm_code?: string
    alarm_message?: string
    params?: Record<string, unknown>
    counters?: Record<string, unknown>
    oee_data?: Record<string, unknown>
  }) => request.post<EquipmentRecord>(`${BASE}/equipment/data`, data),
  listEquipmentRecords: (params: {
    page?: number
    page_size?: number
    equipment_id?: string
    status?: string
    workstation?: string
    start_time?: string
    end_time?: string
  }) => request.get<PageResult<EquipmentRecord>>(`${BASE}/equipment/records`, { params }),
  getEquipmentStatus: (equipmentId: string) => request.get<EquipmentRecord>(`${BASE}/equipment/${equipmentId}/status`),
}

export const TEST_TYPE_LABELS: Record<string, string> = {
  iqc: '来料检验(IQC)',
  aoi: 'AOI光学检测',
  ict: 'ICT在线测试',
  fct: '功能测试(FCT)',
  aging: '老化测试',
  final: '终检',
  oqc: '出货检验(OQC)',
}

export const TEST_RESULT_LABELS: Record<string, { label: string; type: 'success' | 'error' | 'warning' | 'info' | 'default' }> = {
  pass: { label: '通过', type: 'success' },
  fail: { label: '失败', type: 'error' },
  running: { label: '测试中', type: 'info' },
  abort: { label: '中止', type: 'warning' },
  error: { label: '异常', type: 'error' },
}

export const SN_STATUS_LABELS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  created: { label: '已生成', type: 'default' },
  in_production: { label: '生产中', type: 'info' },
  testing: { label: '测试中', type: 'warning' },
  rework: { label: '返修中', type: 'error' },
  packaged: { label: '已包装', type: 'success' },
  warehoused: { label: '已入库', type: 'success' },
  shipped: { label: '已发货', type: 'success' },
  delivered: { label: '已签收', type: 'success' },
  scrapped: { label: '已报废', type: 'error' },
}

export const PASS_STATUS_LABELS: Record<string, { label: string; type: 'success' | 'error' | 'warning' | 'default' }> = {
  pass: { label: '通过', type: 'success' },
  fail: { label: '不良', type: 'error' },
  rework: { label: '返修', type: 'warning' },
  scrap: { label: '报废', type: 'default' },
}

export const EQUIPMENT_STATUS_LABELS: Record<string, { label: string; type: 'success' | 'warning' | 'error' | 'info' | 'default' }> = {
  idle: { label: '空闲', type: 'default' },
  running: { label: '运行中', type: 'success' },
  waiting: { label: '等待中', type: 'info' },
  alarm: { label: '报警', type: 'error' },
  maintenance: { label: '维护中', type: 'warning' },
  setup: { label: '换型中', type: 'info' },
}

export const FEED_TYPE_LABELS: Record<string, string> = {
  first_load: '首盘上料',
  reload: '续料',
  change: '换料',
  unload: '退料',
}
