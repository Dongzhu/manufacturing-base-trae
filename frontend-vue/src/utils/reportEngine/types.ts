/**
 * reportEngine/types.ts
 *
 * 报告生成引擎统一类型定义。
 * 支持 PDF / Word / Excel / HTML 四种输出格式，
 * 以及可视化、代码级、样式级、脚本级四层定制。
 */

/** 报告输出格式 */
export type ReportFormat = 'pdf' | 'word' | 'excel' | 'html'

/** 定制层级 */
export type CustomizationLevel = 'visual' | 'code' | 'style' | 'script'

/** 模板技术代次 */
export type WebGeneration = 'web2' | 'web3' | 'web4'

/** 报告字段值类型 */
export type FieldValue = string | number | boolean | Date | null | undefined | FieldValue[] | { [key: string]: FieldValue }

/** 报告数据上下文 */
export interface ReportContext {
  /** 实体类型（quality_report / purchase_order / shipment / acceptance_report 等） */
  entityType: string
  /** 实体标题 */
  title: string
  /** 报告编号 */
  reportNo?: string
  /** 生成时间 */
  generatedAt: string
  /** 生成人 */
  generatedBy?: string
  /** 字段数据 */
  fields: Record<string, FieldValue>
  /** 表格数据（多行） */
  tables?: ReportTable[]
  /** 签名信息 */
  signatures?: SignatureBlock[]
  /** 附件图片（base64 或 URL） */
  images?: ReportImage[]
  /** 自定义元数据 */
  meta?: Record<string, string>
}

/** 报告表格 */
export interface ReportTable {
  /** 表格标识 */
  key: string
  /** 表格标题 */
  title?: string
  /** 列定义 */
  columns: ReportColumn[]
  /** 数据行 */
  rows: Record<string, FieldValue>[]
  /** 汇总行 */
  summary?: Record<string, FieldValue>
}

/** 报告列定义 */
export interface ReportColumn {
  key: string
  label: string
  width?: number
  align?: 'left' | 'center' | 'right'
format?: 'text' | 'number' | 'currency' | 'percent' | 'date' | 'image'
formatPattern?: string
}

/** 签名块 */
export interface SignatureBlock {
  label: string
  name?: string
  role?: string
  date?: string
  signatureImage?: string
}

/** 报告图片 */
export interface ReportImage {
  key: string
  src: string
  alt?: string
  width?: number
  height?: number
  caption?: string
}

/** 样式配置 */
export interface StyleConfig {
  /** 主色调 */
  primaryColor: string
  /** 辅助色 */
  secondaryColor: string
  /** 成功色 */
  successColor?: string
  /** 警告色 */
  warningColor?: string
  /** 危险色 */
  dangerColor?: string
  /** 信息色 */
  infoColor?: string
  /** 文字颜色 */
  textColor: string
  /** 次要文字颜色 */
  textSecondaryColor?: string
  /** 背景色 */
  backgroundColor: string
  /** 卡片背景色 */
  cardBackgroundColor?: string
  /** 边框色 */
  borderColor: string
  /** 字体族 */
  fontFamily: string
  /** 标题字号 */
  titleFontSize: number
  /** 正文字号 */
  bodyFontSize: number
  /** 小标题字号 */
  subtitleFontSize?: number
  /** 页边距 (mm) */
  margin: number
  /** 页眉高度 (mm) */
  headerHeight: number
  /** 页脚高度 (mm) */
  footerHeight: number
  /** 是否显示页码 */
  showPageNumber: boolean
  /** 是否显示水印 */
  watermark?: string
  /** 自定义 CSS */
  customCSS?: string
  /** 圆角大小 */
  borderRadius?: number
  /** 阴影配置 */
  shadowEnabled?: boolean
  /** 渐变效果 */
  gradientEnabled?: boolean
  /** 是否启用深色模式 */
  darkModeEnabled?: boolean
  /** 文字行高 */
  lineHeight?: number
  /** 字间距 */
  letterSpacing?: number
}

/** 默认样式配置 */
export const DEFAULT_STYLE: StyleConfig = {
  primaryColor: '#165DFF',
  secondaryColor: '#00B42A',
  successColor: '#00B42A',
  warningColor: '#FF9A00',
  dangerColor: '#F53F3F',
  infoColor: '#0FC6FF',
  textColor: '#1D2129',
  textSecondaryColor: '#8F959E',
  backgroundColor: '#FFFFFF',
  cardBackgroundColor: '#FFFFFF',
  borderColor: '#E5E6EB',
  fontFamily: "'PingFang SC', 'Microsoft YaHei', 'Helvetica Neue', Arial, sans-serif",
  titleFontSize: 20,
  bodyFontSize: 12,
  subtitleFontSize: 14,
  margin: 20,
  headerHeight: 15,
  footerHeight: 12,
  showPageNumber: true,
  borderRadius: 8,
  shadowEnabled: true,
  gradientEnabled: true,
  darkModeEnabled: false,
  lineHeight: 1.5,
  letterSpacing: 0,
}

/** 脚本配置（安全沙箱内执行） */
export interface ScriptConfig {
  /** 数据预处理脚本（在渲染前对数据做转换） */
  preProcess?: string
  /** 后处理脚本（在生成后对输出做修改） */
  postProcess?: string
  /** 自定义计算函数 */
  calculations?: Array<{
    name: string
  description: string
  code: string
  }>
}

/** 报告模板定义 */
export interface ReportTemplate {
  /** 模板 ID */
  id: string
  /** 模板名称 */
  name: string
  /** 模板描述 */
  description: string
  /** 输出格式 */
  format: ReportFormat
  /** 实体类型 */
  entityType: string
  /** Web 代次 */
  webGeneration?: WebGeneration
  /** 模板分类 */
  category: 'preset' | 'custom'
  /** 模板标签 */
  tags: string[]
  /** 样式配置 */
  style: StyleConfig
  /** HTML 内容（用于 HTML/PDF 格式） */
  htmlContent?: string
  /** 自定义 CSS */
  customCSS?: string
  /** 自定义脚本 */
  scripts?: ScriptConfig
  /** Word 文档结构（用于 Word 格式） */
  wordStructure?: WordSection[]
  /** Excel 工作表定义（用于 Excel 格式） */
  excelSheets?: ExcelSheetDef[]
  /** 缩略图（base64 或 URL） */
  thumbnail?: string
  /** 是否启用 */
  isActive: boolean
  /** 排序权重 */
  sortOrder: number
}

/** Word 文档节定义 */
export interface WordSection {
  type: 'heading' | 'paragraph' | 'table' | 'image' | 'pageBreak' | 'spacer' | 'signature' | 'list'
  level?: number // heading level 1-6
  text?: string
  style?: {
    bold?: boolean
  italic?: boolean
  underline?: boolean
  color?: string
  fontSize?: number
  alignment?: 'left' | 'center' | 'right' | 'justify'
  backgroundColor?: string
  }
  table?: {
    columns: string[]
    rows: string[][]
    headerStyle?: Record<string, string>
    cellStyle?: Record<string, string>
  }
  image?: {
    src: string
  width?: number
  height?: number
  alignment?: 'left' | 'center' | 'right'
  }
  list?: {
    items: string[]
    ordered?: boolean
  }
  signature?: {
    label: string
  nameField: string
  roleField: string
  dateField: string
  }
  spacing?: { before?: number; after?: number }
}

/** Excel 工作表定义 */
export interface ExcelSheetDef {
  /** 工作表名称 */
  name: string
  /** 标题行 */
  title?: string
  /** 列定义 */
  columns: ExcelColumnDef[]
  /** 数据行（每行是字段名到值的映射，或直接值数组） */
  dataRows: Record<string, FieldValue>[]
  /** 合并单元格 */
  merges?: Array<{
    start: { row: number; col: number }
    end: { row: number; col: number }
  }>
  /** 汇总区 */
  summary?: Array<{
    label: string
  value: string
  colSpan?: number
  }>
  /** 条件格式 */
  conditionalFormatting?: Array<{
    range: string
  rule: 'greaterThan' | 'lessThan' | 'between' | 'containsText' | 'expression'
  value?: number | string
  style: {
      backgroundColor?: string
  fontColor?: string
  bold?: boolean
    }
  }>
  /** 图表定义 */
  charts?: ExcelChartDef[]
  /** 冻结行 */
  freezeRows?: number
  /** 冻结列 */
  freezeCols?: number
}

/** Excel 列定义 */
export interface ExcelColumnDef {
  key: string
  header: string
  width?: number
  format?: 'text' | 'number' | 'currency' | 'percent' | 'date' | 'datetime'
formatPattern?: string
  align?: 'left' | 'center' | 'right'
}

/** Excel 图表定义 */
export interface ExcelChartDef {
  type: 'bar' | 'line' | 'pie' | 'doughnut' | 'scatter'
  title: string
  dataRange: string
  categoryRange?: string
  position: { row: number; col: number }
  size: { width: number; height: number }
}

/** 报告生成选项 */
export interface GenerateOptions {
  format: ReportFormat
  template: ReportTemplate
  context: ReportContext
  /** 输出文件名 */
  filename?: string
  /** 是否返回 Blob（否则直接下载） */
  returnBlob?: boolean
  /** DPI（用于 PDF） */
  dpi?: number
  /** 是否压缩 */
  compress?: boolean
}

/** 报告生成结果 */
export interface GenerateResult {
  blob: Blob
  filename: string
  mimeType: string
  format: ReportFormat
  size: number
}

/** 预览配置 */
export interface PreviewConfig {
  /** 预览类型 */
  type: 'inline' | 'modal' | 'newWindow'
  /** 是否显示工具栏 */
  showToolbar?: boolean
  /** 是否显示下载按钮 */
  showDownload?: boolean
  /** 是否显示打印按钮 */
  showPrint?: boolean
  /** 是否显示缩放控制 */
  showZoom?: boolean
  /** 是否显示页面导航 */
  showNavigation?: boolean
  /** 默认缩放级别 */
  defaultZoom?: number
  /** 是否启用所见即所得模式 */
  wysiwygMode?: boolean
  /** 预览宽度 */
  width?: string | number
  /** 预览高度 */
  height?: string | number
  /** 是否显示格式选择器 */
  showFormatSelector?: boolean
  /** 可用格式列表 */
  availableFormats?: ReportFormat[]
}

/** 默认预览配置 */
export const DEFAULT_PREVIEW_CONFIG: PreviewConfig = {
  type: 'modal',
  showToolbar: true,
  showDownload: true,
  showPrint: true,
  showZoom: true,
  showNavigation: true,
  defaultZoom: 100,
  wysiwygMode: true,
  showFormatSelector: true,
  availableFormats: ['pdf', 'word', 'excel', 'html'],
}

/** 预览状态 */
export interface PreviewState {
  /** 是否正在加载 */
  loading: boolean
  /** 是否显示预览 */
  visible: boolean
  /** 当前缩放级别 */
  zoom: number
  /** 当前页码（PDF） */
  currentPage: number
  /** 总页数 */
  totalPages: number
  /** 当前格式 */
  currentFormat: ReportFormat
  /** 预览内容（HTML字符串或Blob URL） */
  content: string | null
}

/** 预览回调 */
export interface PreviewCallbacks {
  /** 关闭预览 */
  onClose?: () => void
  /** 下载文件 */
  onDownload?: (format: ReportFormat) => void
  /** 打印文件 */
  onPrint?: () => void
  /** 切换格式 */
  onFormatChange?: (format: ReportFormat) => void
  /** 缩放变化 */
  onZoomChange?: (zoom: number) => void
}
