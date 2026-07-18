import jsPDF from 'jspdf'
import html2canvas from 'html2canvas'
import type { ReportContext, StyleConfig, GenerateResult } from './types'
import { DESIGN_TOKENS, formatValue, hexToRgb } from './designSystem'
export const DEFAULT_PDF_STYLE : StyleConfig = {
  primaryColor: DESIGN_TOKENS.colors.primary[500],
  secondaryColor: DESIGN_TOKENS.colors.success[500],
  textColor: DESIGN_TOKENS.colors.neutral[800],
  backgroundColor: DESIGN_TOKENS.colors.neutral[50],
  borderColor: DESIGN_TOKENS.colors.neutral[200],
  fontFamily: DESIGN_TOKENS.font.family,
  titleFontSize: DESIGN_TOKENS.font.sizes['3xl'],
  bodyFontSize: DESIGN_TOKENS.font.sizes.base,
  margin: 20,
  headerHeight: 15,
  footerHeight: 12,
  showPageNumber: true,
}

export function contextToHTML(context: ReportContext, style: StyleConfig): string {
  const [pr, pg, pb] = hexToRgb(style.primaryColor)
  const [tr, tg, tb] = hexToRgb(style.textColor)
  const [sr, sg, sb] = hexToRgb(style.secondaryColor)
  const [br, bg, bb] = hexToRgb(style.borderColor)

  const fieldsHTML = Object.entries(context.fields).map(([key, value]) => {
    const label = key.replace(/_/g, '').replace(/\b\w/g, (c) => c.toUpperCase())
    return `<div class="field-card">
      <div class="field-label">${label}</div>
      <div class="field-value">${formatValue(value)}</div>
    </div>`
  }).join('')

  const tablesHTML = (context.tables || []).map(table => {
    const headerCells = table.columns.map(col => `<th style="text-align:${col.align || 'left'}">${col.label}</th>`).join('')
    const dataRows = table.rows.map((row, idx) => {
      const cells = table.columns.map(col => {
        const val = formatValue(row[col.key], col.format)
        return `<td style="text-align:${col.align || 'left'}">${val}</td>`
      }).join('')
      return `<tr class="${idx % 2 === 1 ? 'zebra' : ''}">${cells}</tr>`
    }).join('')

    const summaryRow = table.summary
      ? `<tr class="summary-row">${table.columns.map(col => {
          const val = table.summary![col.key]
          return `<td style="text-align:${col.align || 'left'}">${val != null ? formatValue(val, col.format) : ''}</td>`
        }).join('')}</tr>`
       : ''

    return `
      <div class="table-section">
        ${table.title ? `<div class="table-header">
          <div class="table-title-icon"></div>
          <h3 class="table-title">${table.title}</h3>
        </div>` : ''}
        <div class="table-container">
          <table class="data-table">
            <thead><tr>${headerCells}</tr></thead>
            <tbody>${dataRows}${summaryRow}</tbody>
          </table>
        </div>
      </div>`
  }).join('')

  const signaturesHTML = (context.signatures && context.signatures.length > 0) ? `
    <div class="signature-section">
      <div class="section-header">
        <div class="section-icon"></div>
        <h3 class="section-title">审批签名</h3>
      </div>
      <div class="signature-grid">
        ${context.signatures.map(sig => `
          <div class="signature-card">
            <div class="sig-label">${sig.label}</div>
            <div class="sig-line"></div>
            <div class="sig-name">${sig.name || ''}</div>
            <div class="sig-role">${sig.role || ''}</div>
            ${sig.date ? `<div class="sig-date">${sig.date}</div>` : ''}
          </div>`).join('')}
      </div>
    </div>`  : ''

  const imagesHTML = (context.images && context.images.length > 0) ? `
    <div class="images-section">
      <div class="section-header">
        <div class="section-icon"></div>
        <h3 class="section-title">附件图片</h3>
      </div>
      <div class="images-grid">
        ${context.images.map(img => `
          <div class="image-card">
            <img src="${img.src}" alt="${img.alt || ''}" />
            ${img.caption ? `<div class="image-caption">${img.caption}</div>` : ''}
          </div>`).join('')}
      </div>
    </div>`  : ''

  return `
  <div class="report-root" style="font-family:${style.fontFamily};color:rgb(${tr},${tg},${tb});">
    <style>
      .report-root { 
        width: 794px; 
        padding: ${style.margin}px; 
        box-sizing: border-box; 
        font-size: ${style.bodyFontSize}px; 
        line-height: ${DESIGN_TOKENS.font.lineHeights.normal};
        background: ${style.backgroundColor};
        position: relative;
      }
      .report-root::before {
        content: '';
        position: absolute;
        top: 0; left: 0; right: 0; bottom: 0;
        background: linear-gradient(180deg, rgba(${pr},${pg},${pb},0.03) 0%, transparent 20%);
        pointer-events: none;
      }
      .corner-decoration {
        position: absolute;
        width: 60px;
        height: 60px;
        border: 2px solid rgba(${pr},${pg},${pb},0.2);
        pointer-events: none;
      }
      .corner-decoration.top-left { top: ${style.margin}px; left: ${style.margin}px; border-right: none; border-bottom: none; }
      .corner-decoration.top-right { top: ${style.margin}px; right: ${style.margin}px; border-left: none; border-bottom: none; }
      .corner-decoration.bottom-left { bottom: ${style.margin}px; left: ${style.margin}px; border-right: none; border-top: none; }
      .corner-decoration.bottom-right { bottom: ${style.margin}px; right: ${style.margin}px; border-left: none; border-top: none; }
      .report-header { 
        text-align: center; 
        margin-bottom: 32px; 
        padding: 24px;
        background: linear-gradient(135deg, rgb(${pr},${pg},${pb}) 0%, rgb(${sr},${sg},${sb}) 100%);
        border-radius: ${DESIGN_TOKENS.border.radius.lg}px;
        position: relative;
        overflow: hidden;
      }
      .report-header::after {
        content: '';
        position: absolute;
        top: -50%; right: -20%;
        width: 200px; height: 200px;
        background: rgba(255,255,255,0.1);
        border-radius: 50%;
      }
      .report-header::before {
        content: '';
        position: absolute;
        bottom: -30%; left: -10%;
        width: 150px; height: 150px;
        background: rgba(255,255,255,0.08);
        border-radius: 50%;
      }
      .report-title { 
        font-size: ${style.titleFontSize}px; 
        font-weight: ${DESIGN_TOKENS.font.weights.extrabold}; 
        color: #fff; 
        margin: 0 0 8px; 
        position: relative;
        z-index: 1;
        letter-spacing: 1px;
      }
      .report-meta { 
        font-size: ${style.bodyFontSize - 2}px; 
        color: rgba(255,255,255,0.85);
        position: relative;
        z-index: 1;
      }
      .fields-grid { 
        display: grid; 
        grid-template-columns: repeat(3, 1fr); 
        gap: 12px; 
        margin-bottom: 24px;
      }
      .field-card {
        background: #fff;
        padding: 14px 16px;
        border-radius: ${DESIGN_TOKENS.border.radius.md}px;
        border: 1px solid rgba(${pr},${pg},${pb},0.1);
        box-shadow: ${DESIGN_TOKENS.shadow.sm};
        transition: all 0.3s ease;
      }
      .field-card:hover {
        box-shadow: ${DESIGN_TOKENS.shadow.md};
        border-color: rgba(${pr},${pg},${pb},0.2);
      }
      .field-label { 
        font-size: ${style.bodyFontSize - 2}px; 
        color: ${DESIGN_TOKENS.colors.neutral[400]};
        margin-bottom: 4px;
        text-transform: uppercase;
        letter-spacing: 0.5px;
      }
      .field-value { 
        font-size: ${style.bodyFontSize}px;
        font-weight: ${DESIGN_TOKENS.font.weights.semibold};
        color: rgb(${tr},${tg},${tb});
      }
      .table-section { margin-bottom: 24px; }
      .table-header {
        display: flex;
        align-items: center;
        gap: 8px;
        margin-bottom: 12px;
      }
      .table-title-icon {
        width: 4px;
        height: 20px;
        background: linear-gradient(180deg, rgb(${pr},${pg},${pb}), rgb(${sr},${sg},${sb}));
        border-radius: 2px;
      }
      .table-title { 
        font-size: ${style.bodyFontSize + 2}px; 
        color: rgb(${tr},${tg},${tb}); 
        margin: 0;
        font-weight: ${DESIGN_TOKENS.font.weights.bold};
      }
      .table-container {
        background: #fff;
        border-radius: ${DESIGN_TOKENS.border.radius.lg}px;
        overflow: hidden;
        box-shadow: ${DESIGN_TOKENS.shadow.md};
        border: 1px solid rgba(${br},${bg},${bb},0.5);
      }
      .data-table { 
        width: 100%; 
        border-collapse: collapse; 
        font-size: ${style.bodyFontSize - 1}px; 
      }
      .data-table th { 
        padding: 12px 14px; 
        font-weight: ${DESIGN_TOKENS.font.weights.semibold}; 
        white-space: nowrap;
        background: linear-gradient(135deg, rgb(${pr},${pg},${pb}) 0%, rgb(${pr},${pg},${pb}) 100%);
        color: #fff;
        text-align: left;
      }
      .data-table th:first-child { border-radius: ${DESIGN_TOKENS.border.radius.lg}px 0 0 0; }
      .data-table th:last-child { border-radius: 0 ${DESIGN_TOKENS.border.radius.lg}px 0 0; }
      .data-table td { 
        padding: 10px 14px; 
        border-bottom: 1px solid rgba(${br},${bg},${bb},0.3);
        vertical-align: middle;
      }
      .data-table tr.zebra td { background: ${DESIGN_TOKENS.colors.neutral[50]}; }
      .data-table tr:hover td { background: rgba(${pr},${pg},${pb},0.05); }
      .data-table tr.summary-row td { 
        background: rgba(${pr},${pg},${pb},0.08); 
        font-weight: ${DESIGN_TOKENS.font.weights.bold}; 
        color: rgb(${pr},${pg},${pb}); 
        border-top: 2px solid rgb(${pr},${pg},${pb});
      }
      .signature-section { 
        margin-top: 32px; 
        padding-top: 24px; 
        border-top: 2px solid rgb(${pr},${pg},${pb});
      }
      .section-header {
        display: flex;
        align-items: center;
        gap: 8px;
        margin-bottom: 16px;
      }
      .section-icon {
        width: 4px;
        height: 20px;
        background: linear-gradient(180deg, rgb(${pr},${pg},${pb}), rgb(${sr},${sg},${sb}));
        border-radius: 2px;
      }
      .section-title { 
        font-size: ${style.bodyFontSize + 2}px; 
        color: rgb(${tr},${tg},${tb}); 
        margin: 0;
        font-weight: ${DESIGN_TOKENS.font.weights.bold};
      }
      .signature-grid { 
        display: flex; 
        gap: 32px; 
        flex-wrap: wrap; 
        justify-content: center;
      }
      .signature-card {
        min-width: 160px;
        text-align: center;
        padding: 20px;
        background: #fff;
        border-radius: ${DESIGN_TOKENS.border.radius.lg}px;
        border: 1px solid rgba(${br},${bg},${bb},0.5);
        box-shadow: ${DESIGN_TOKENS.shadow.sm};
      }
      .sig-label { 
        font-size: ${style.bodyFontSize - 1}px; 
        color: ${DESIGN_TOKENS.colors.neutral[400]}; 
        margin-bottom: 12px; 
        font-weight: ${DESIGN_TOKENS.font.weights.medium};
      }
      .sig-line { 
        height: 2px; 
        background: linear-gradient(90deg, transparent, rgb(${pr},${pg},${pb}), transparent);
        margin-bottom: 12px;
      }
      .sig-name { 
        font-size: ${style.bodyFontSize}px; 
        font-weight: ${DESIGN_TOKENS.font.weights.bold}; 
        margin-bottom: 4px;
      }
      .sig-role { 
        font-size: ${style.bodyFontSize - 2}px; 
        color: ${DESIGN_TOKENS.colors.neutral[400]};
      }
      .sig-date { 
        font-size: ${style.bodyFontSize - 2}px; 
        color: ${DESIGN_TOKENS.colors.neutral[400]};
      }
      .images-section {
        margin-top: 24px;
        padding-top: 16px;
        border-top: 1px solid rgba(${br},${bg},${bb},0.5);
      }
      .images-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
        gap: 16px;
      }
      .image-card {
        background: #fff;
        border-radius: ${DESIGN_TOKENS.border.radius.md}px;
        overflow: hidden;
        box-shadow: ${DESIGN_TOKENS.shadow.sm};
        border: 1px solid rgba(${br},${bg},${bb},0.5);
      }
      .image-card img {
        width: 100%;
        height: 150px;
        object-fit: cover;
      }
      .image-caption {
        padding: 8px 12px;
        font-size: ${style.bodyFontSize - 2}px;
        color: ${DESIGN_TOKENS.colors.neutral[500]};
        background: ${DESIGN_TOKENS.colors.neutral[50]};
      }
      .report-footer { 
        margin-top: 24px; 
        padding-top: 16px; 
        border-top: 1px solid rgba(${br},${bg},${bb},0.5); 
        text-align: center; 
        font-size: ${style.bodyFontSize - 3}px; 
        color: ${DESIGN_TOKENS.colors.neutral[400]};
      }
    </style>
    <div class="corner-decoration top-left"></div>
    <div class="corner-decoration top-right"></div>
    <div class="corner-decoration bottom-left"></div>
    <div class="corner-decoration bottom-right"></div>
    <div class="report-header">
      <h1 class="report-title">${context.title}</h1>
      ${context.reportNo ? `<div class="report-meta">报告编号: ${context.reportNo}</div>` : ''}
      <div class="report-meta">生成时间: ${context.generatedAt} · 生成人: ${context.generatedBy || '系统'}</div>
    </div>
    <div class="fields-grid">${fieldsHTML}</div>
    ${tablesHTML}
    ${imagesHTML}
    ${signaturesHTML}
    <div class="report-footer">本报告由智造全链路管控系统自动生成 · 仅供内部使用</div>
  </div>`
}

export async function generatePDFFromHTML(
  htmlElement: HTMLElement,
  filename: string,
  style: StyleConfig = DEFAULT_PDF_STYLE,
  dpi = 200,
): Promise<GenerateResult> {
  htmlElement.style.position = 'absolute'
  htmlElement.style.left = '-9999px'
  htmlElement.style.top = '0'
  htmlElement.style.zIndex = '-1'
  if (!htmlElement.parentElement) {
    document.body.appendChild(htmlElement)
  }

  try {
    const canvas = await html2canvas(htmlElement, {
      scale: dpi / 96,
      useCORS: true,
      backgroundColor: style.backgroundColor,
      logging: false,
      width: htmlElement.scrollWidth,
      height: htmlElement.scrollHeight,
    })

    const pdf = new jsPDF({
      orientation: 'portrait',
      unit: 'mm',
      format: 'a4',
      compress: true,
    })

    const pageWidth = pdf.internal.pageSize.getWidth()
    const pageHeight = pdf.internal.pageSize.getHeight()
    const margin = style.margin
    const contentWidth = pageWidth - margin * 2
    const contentHeight = pageHeight - margin * 2 - style.headerHeight - style.footerHeight

    const imgWidth = contentWidth
    const imgHeight = (canvas.height * imgWidth) / canvas.width

    let position = margin + style.headerHeight
    let heightLeft = imgHeight

    const imgData = canvas.toDataURL('image/jpeg', 0.95)

    pdf.addImage(imgData, 'JPEG', margin, position, imgWidth, Math.min(imgHeight, contentHeight))
    heightLeft -= contentHeight

    while (heightLeft > 0) {
      position = margin + style.headerHeight - (imgHeight - heightLeft)
      pdf.addPage()
      pdf.addImage(imgData, 'JPEG', margin, position, imgWidth, imgHeight)
      heightLeft -= contentHeight
    }

    const pageCount = pdf.getNumberOfPages()
    for (let i = 1; i <= pageCount; i++) {
      pdf.setPage(i)
      addHeaderFooter(pdf, style, i, pageCount, pageWidth, pageHeight, margin)
    }

    const blob = pdf.output('blob')
    return {
      blob,
      filename: filename.endsWith('.pdf') ? filename : filename + '.pdf',
      mimeType: 'application/pdf',
      format: 'pdf',
      size: blob.size,
    }
  } finally {
    if (htmlElement.parentElement && htmlElement.style.left === '-9999px') {
      htmlElement.parentElement.removeChild(htmlElement)
    }
  }
}

function addHeaderFooter(
  pdf: jsPDF,
  style: StyleConfig,
  pageNum: number,
  totalPages: number,
  pageWidth: number,
  pageHeight: number,
  margin: number,
) {
  const [pr, pg, pb] = hexToRgb(style.primaryColor)

  pdf.setDrawColor(pr, pg, pb)
  pdf.setLineWidth(0.5)
  pdf.line(margin, margin + style.headerHeight - 2, pageWidth - margin, margin + style.headerHeight - 2)

  pdf.setFontSize(8)
  pdf.setTextColor(100, 100, 100)
  pdf.text('智造全链路管控系统', margin, margin + 5)

  pdf.setDrawColor(200, 200, 200)
  pdf.setLineWidth(0.3)
  pdf.line(margin, pageHeight - margin - style.footerHeight + 2, pageWidth - margin, pageHeight - margin - style.footerHeight + 2)

  if (style.showPageNumber) {
    pdf.setFontSize(8)
    pdf.setTextColor(120, 120, 120)
    pdf.text(`第 ${pageNum} 页 / 共 ${totalPages} 页`, pageWidth / 2, pageHeight - margin - 2, { align: 'center' })
  }

  if (style.watermark) {
    pdf.setFontSize(60)
    pdf.setTextColor(230, 230, 230)
    pdf.saveGraphicsState()
    pdf.setGState(pdf.GState({ opacity: 0.08 }))
    pdf.text(style.watermark, pageWidth / 2, pageHeight / 2, { align: 'center', angle: 45 })
    pdf.restoreGraphicsState()
  }
}

export async function generateStructuredPDF(
  context: ReportContext,
  filename: string,
  style: StyleConfig = DEFAULT_PDF_STYLE,
): Promise<GenerateResult> {
  const htmlString = contextToHTML(context, style)
  const container = document.createElement('div')
  container.innerHTML = htmlString
  return generatePDFFromHTML(container, filename, style)
}

export function downloadPDF(result: GenerateResult): void {
  const url = URL.createObjectURL(result.blob)
  const a = document.createElement('a')
  a.href = url
  a.download = result.filename
  a.click()
  URL.revokeObjectURL(url)
}