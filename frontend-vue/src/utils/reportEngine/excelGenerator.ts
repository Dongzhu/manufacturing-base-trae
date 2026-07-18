import ExcelJS from 'exceljs'
import type { ReportContext, StyleConfig, GenerateResult, ExcelSheetDef, ExcelColumnDef, FieldValue } from './types'
import { DESIGN_TOKENS, hexToARGB } from './designSystem'
export const DEFAULT_EXCEL_STYLE : StyleConfig = {
  primaryColor: DESIGN_TOKENS.colors.primary[500],
  secondaryColor: DESIGN_TOKENS.colors.success[500],
  textColor: DESIGN_TOKENS.colors.neutral[800],
  backgroundColor: DESIGN_TOKENS.colors.neutral[50],
  borderColor: DESIGN_TOKENS.colors.neutral[200],
  fontFamily: DESIGN_TOKENS.font.family,
  titleFontSize: DESIGN_TOKENS.font.sizes.xl,
  bodyFontSize: DESIGN_TOKENS.font.sizes.base,
  margin: 20,
  headerHeight: 15,
  footerHeight: 12,
  showPageNumber: true,
}

function formatCellValue(value: FieldValue, format?: string): string | number | Date {
  if (value == null || value === '') return ''
  switch (format) {
    case 'currency':
      return Number(value)
    case 'percent':
      return Number(value)
    case 'number':
      return Number(value)
    case 'date':
      try { return new Date(value as string) } catch { return String(value) }
    case 'datetime':
      try { return new Date(value as string) } catch { return String(value) }
    default:
      return String(value)
  }
}

function getFormatCode(format?: string, pattern?: string): string {
  switch (format) {
    case 'currency': return pattern || '¥#,##0.00'
    case 'percent':
      return pattern || '0.0%'
    case 'number': return pattern || '#,##0.##'
    case 'date': return pattern || 'yyyy-mm-dd'
    case 'datetime':
      return pattern || 'yyyy-mm-dd hh:mm:ss'
    default:
      return pattern || '@'
  }
}

export async function generateExcelFromSheets(
  sheets: ExcelSheetDef[],
  context: ReportContext,
  filename: string,
  style: StyleConfig = DEFAULT_EXCEL_STYLE,
): Promise<GenerateResult> {
  const workbook = new ExcelJS.Workbook()
  workbook.creator = context.generatedBy || '智造系统'
  workbook.created = new Date()
  workbook.modified = new Date()

  const primaryARGB = hexToARGB(style.primaryColor)
  const textARGB = hexToARGB(style.textColor)
  const borderARGB = hexToARGB(style.borderColor)
  const secondaryARGB = hexToARGB(style.secondaryColor)
  const successARGB = hexToARGB(DESIGN_TOKENS.colors.success[500])
  const dangerARGB = hexToARGB(DESIGN_TOKENS.colors.danger[500])

  for (const sheetDef of sheets) {
    const worksheet = workbook.addWorksheet(sheetDef.name, {
      properties: {
        defaultRowHeight: 24,
        tabColor: { argb: primaryARGB },
      },
      pageSetup: {
        paperSize: 9,
        orientation: 'landscape',
        fitToPage: true,
        margins: {
          left: 0.5, right: 0.5, top: 0.5, bottom: 0.5, header: 0.2, footer: 0.2,
        },
      },
    })

    let currentRow = 1

    if (sheetDef.title) {
      worksheet.mergeCells(1, 1, 1, sheetDef.columns.length)
      const titleCell = worksheet.getCell(1, 1)
      titleCell.value = sheetDef.title
      titleCell.font = {
        name: 'Microsoft YaHei',
        size: style.titleFontSize + 2,
        bold: true,
        color: { argb: primaryARGB },
      }
      titleCell.alignment = { horizontal: 'center', vertical: 'middle' }
      titleCell.fill = {
        type: 'pattern',
        pattern: 'solid',
        fgColor: { argb: 'FFF0F5FF' },
      }
      worksheet.getRow(1).height = 42
      currentRow = 2
    }

    worksheet.mergeCells(currentRow, 1, currentRow, sheetDef.columns.length)
    const infoCell = worksheet.getCell(currentRow, 1)
    infoCell.value = `报告编号: ${context.reportNo || '-'}    生成时间: ${context.generatedAt}    生成人: ${context.generatedBy || '系统'}`
    infoCell.font = {
      name: 'Microsoft YaHei',
      size: style.bodyFontSize - 1,
      color: { argb: 'FF808080' },
    }
    infoCell.alignment = { horizontal: 'center', vertical: 'middle' }
    worksheet.getRow(currentRow).height = 22
    currentRow++

    currentRow++

    const headerRowNum = currentRow
    const headerRow = worksheet.getRow(headerRowNum)

    sheetDef.columns.forEach((col: ExcelColumnDef, idx: number) => {
      const cell = headerRow.getCell(idx + 1)
      cell.value = col.header
      cell.font = {
        name: 'Microsoft YaHei',
        size: style.bodyFontSize,
        bold: true,
        color: { argb: 'FFFFFFFF' },
      }
      cell.fill = {
        type: 'pattern',
        pattern: 'solid',
        fgColor: { argb: primaryARGB },
      }
      cell.alignment = {
        horizontal: col.align || 'center',
        vertical: 'middle',
      }
      cell.border = {
        top: { style: 'thin', color: { argb: borderARGB } },
        bottom: { style: 'thin', color: { argb: borderARGB } },
        left: { style: 'thin', color: { argb: borderARGB } },
        right: { style: 'thin', color: { argb: borderARGB } },
      }
    })
    headerRow.height = 30
    currentRow++

    const dataStartRow = currentRow
    for (const dataRow of sheetDef.dataRows) {
      const row = worksheet.getRow(currentRow)
      sheetDef.columns.forEach((col: ExcelColumnDef, idx: number) => {
        const cell = row.getCell(idx + 1)
        const rawValue = dataRow[col.key]
        cell.value = formatCellValue(rawValue, col.format)
        cell.font = {
          name: 'Microsoft YaHei',
          size: style.bodyFontSize - 1,
          color: { argb: textARGB },
        }
        cell.alignment = {
          horizontal: col.align || 'left',
          vertical: 'middle',
        }
        cell.numFmt = getFormatCode(col.format, col.formatPattern)
        cell.border = {
          top: { style: 'thin', color: { argb: 'FFE0E0E0' } },
          bottom: { style: 'thin', color: { argb: 'FFE0E0E0' } },
          left: { style: 'thin', color: { argb: 'FFE0E0E0' } },
          right: { style: 'thin', color: { argb: 'FFE0E0E0' } },
        }
        if ((currentRow - dataStartRow) % 2 === 1) {
          cell.fill = {
            type: 'pattern',
            pattern: 'solid',
            fgColor: { argb: 'FFF5F7FA' },
          }
        }

        if (col.format === 'number' || col.format === 'currency') {
          const numValue = Number(rawValue)
          if (!isNaN(numValue)) {
            if (numValue < 0) {
              cell.font.color = { argb: dangerARGB }
            } else if (numValue > 0) {
              cell.font.color = { argb: successARGB }
            }
          }
        }
      })
      row.height = 24
      currentRow++
    }
    const dataEndRow = currentRow - 1

    if (sheetDef.summary && sheetDef.summary.length > 0) {
      const summaryRow = worksheet.getRow(currentRow)
      summaryRow.height = 26

      const summaryLabelCell = summaryRow.getCell(1)
      summaryLabelCell.value = sheetDef.summary.map(s => s.label).join('')
      summaryLabelCell.font = {
        name: 'Microsoft YaHei',
        size: style.bodyFontSize,
        bold: true,
        color: { argb: primaryARGB },
      }
      summaryLabelCell.fill = {
        type: 'pattern',
        pattern: 'solid',
        fgColor: { argb: 'FFF0F5FF' },
      }
      summaryLabelCell.alignment = { horizontal: 'right', vertical: 'middle' }
      summaryLabelCell.border = {
        top: { style: 'medium', color: { argb: primaryARGB } },
        bottom: { style: 'thin', color: { argb: borderARGB } },
        left: { style: 'thin', color: { argb: borderARGB } },
        right: { style: 'thin', color: { argb: borderARGB } },
      }

      worksheet.mergeCells(currentRow, 1, currentRow, sheetDef.columns.length - 1)

      const summaryValueCell = summaryRow.getCell(sheetDef.columns.length)
      summaryValueCell.value = sheetDef.summary[0].value
      summaryValueCell.font = {
        name: 'Microsoft YaHei',
        size: style.bodyFontSize + 1,
        bold: true,
        color: { argb: secondaryARGB },
      }
      summaryValueCell.fill = {
        type: 'pattern',
        pattern: 'solid',
        fgColor: { argb: 'FFE8FFEA' },
      }
      summaryValueCell.alignment = { horizontal: 'center', vertical: 'middle' }
      summaryValueCell.border = {
        top: { style: 'medium', color: { argb: primaryARGB } },
        bottom: { style: 'thin', color: { argb: borderARGB } },
        left: { style: 'thin', color: { argb: borderARGB } },
        right: { style: 'thin', color: { argb: borderARGB } },
      }
      currentRow++
    }

    if (sheetDef.merges) {
      for (const merge of sheetDef.merges) {
        worksheet.mergeCells(
          merge.start.row,
          merge.start.col,
          merge.end.row,
          merge.end.col,
        )
      }
    }

    if (sheetDef.conditionalFormatting) {
      for (const cf of sheetDef.conditionalFormatting) {
        const range = cf.range
        if (cf.rule === 'greaterThan' && typeof cf.value === 'number') {
          worksheet.addConditionalFormatting({
            ref: range,
            rules: [
              {
                type: 'cellIs',
                priority: 1,
                operator: 'greaterThan',
                formulae: [String(cf.value)],
                style: {
                  fill: { type: 'pattern', pattern: 'solid', bgColor: { argb: hexToARGB(cf.style.backgroundColor || '#E8FFEA') } },
                  font: { color: { argb: hexToARGB(cf.style.fontColor || '#00B42A') }, bold: cf.style.bold },
                },
              },
            ],
          })
        } else if (cf.rule === 'lessThan' && typeof cf.value === 'number') {
          worksheet.addConditionalFormatting({
            ref: range,
            rules: [
              {
                type: 'cellIs',
                priority: 1,
                operator: 'lessThan',
                formulae: [String(cf.value)],
                style: {
                  fill: { type: 'pattern', pattern: 'solid', bgColor: { argb: hexToARGB(cf.style.backgroundColor || '#FFF7E8') } },
                  font: { color: { argb: hexToARGB(cf.style.fontColor || '#FF9A00') }, bold: cf.style.bold },
                },
              },
            ],
          })
        } else if (cf.rule === 'containsText' && typeof cf.value === 'string') {
          worksheet.addConditionalFormatting({
            ref: range,
            rules: [
              {
                type: 'containsText',
                priority: 1,
                operator: 'containsText',
                text: cf.value,
                style: {
                  fill: { type: 'pattern', pattern: 'solid', bgColor: { argb: hexToARGB(cf.style.backgroundColor || '#E8FFEA') } },
                  font: { color: { argb: hexToARGB(cf.style.fontColor || '#00B42A') }, bold: cf.style.bold },
                },
              },
            ],
          })
        } else if (cf.rule === 'between' && typeof cf.value === 'number') {
          worksheet.addConditionalFormatting({
            ref: range,
            rules: [
              {
                type: 'cellIs',
                priority: 1,
                operator: 'between',
                formulae: [String(cf.value), String((cf.value as number) * 1.5)],
                style: {
                  fill: { type: 'pattern', pattern: 'solid', bgColor: { argb: 'FFF0F5FF' } },
                  font: { color: { argb: primaryARGB }, bold: true },
                },
              },
            ],
          })
        }
      }
    }

    if (dataEndRow >= dataStartRow) {
      const numCols = sheetDef.columns.length
      const lastCol = String.fromCharCode(64 + numCols)
      const dataRange = `${lastCol}${dataStartRow}:${lastCol}${dataEndRow}`

      try {
        const numDataRows = dataEndRow - dataStartRow + 1
        if (numDataRows > 0) {
          worksheet.addConditionalFormatting({
            ref: dataRange,
            rules: [
              {
                type: 'cellIs',
                priority: 2,
                operator: 'greaterThan',
                formulae: ['0'],
                style: {
                  fill: { type: 'pattern', pattern: 'solid', bgColor: { argb: 'FFE8F0FF' } },
                },
              },
            ],
          })
        }
      } catch {
      }
    }

    if (sheetDef.freezeRows || sheetDef.freezeCols) {
      const freezeRow = (sheetDef.freezeRows || 0) + 1
      const freezeCol = sheetDef.freezeCols || 0
      worksheet.views = [
        { state: 'frozen', xSplit: freezeCol, ySplit: freezeRow, activeCell: 'A1' },
      ]
    }

    if (sheetDef.charts) {
      for (const chartDef of sheetDef.charts) {
        try {
          const chartAnchorRow = chartDef.position.row
          const chartAnchorCol = chartDef.position.col
          worksheet.getCell(chartAnchorRow, chartAnchorCol).value = `[${chartDef.type}图表: ${chartDef.title}]`
          worksheet.getCell(chartAnchorRow, chartAnchorCol).font = {
            name: 'Microsoft YaHei',
            size: 10,
            italic: true,
            color: { argb: 'FF808080' },
          }
        } catch {
        }
      }
    }

    if (dataEndRow >= dataStartRow) {
      worksheet.autoFilter = {
        from: { row: headerRowNum, column: 1 },
        to: { row: dataEndRow, column: sheetDef.columns.length },
      }
    }
  }

  const buffer = await workbook.xlsx.writeBuffer()
  const blob = new Blob([buffer], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })

  return {
    blob,
    filename: filename.endsWith('.xlsx') ? filename : filename + '.xlsx',
    mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
    format: 'excel',
    size: blob.size,
  }
}

export function autoGenerateExcelSheets(context: ReportContext): ExcelSheetDef[] {
  const sheets: ExcelSheetDef[] = []

  const infoColumns: ExcelColumnDef[] = [
    { key: 'field', header: '字段', width: 28, align: 'left' },
    { key: 'value', header: '值', width: 45, align: 'left' },
  ]
  const infoRows = Object.entries(context.fields).map(([key, value]) => ({
    field: key.replace(/_/g, '').replace(/\b\w/g, (c) => c.toUpperCase()),
    value: String(value ?? '-'),
  }))

  sheets.push({
    name: '基本信息',
    title: context.title,
    columns: infoColumns,
    dataRows: infoRows,
    freezeRows: 1,
  })

  if (context.tables) {
    for (const table of context.tables) {
      const columns: ExcelColumnDef[] = table.columns.map((col) => ({
        key: col.key,
        header: col.label,
        width: col.width || 20,
        format: col.format === 'currency' ? 'currency' : col.format === 'percent' ? 'percent' : col.format === 'number' ? 'number' : 'text',
        align: col.align || 'left',
      }))

      const numericCols = columns.filter(c => c.format === 'number' || c.format === 'currency')
      const hasNumeric = numericCols.length > 0

      sheets.push({
        name: table.title || table.key,
        title: table.title || table.key,
        columns,
        dataRows: table.rows,
        summary: table.summary
          ? Object.entries(table.summary).map(([key, value]) => ({
              label: key,
              value: String(value ?? '-'),
            }))
          : undefined,
        freezeRows: 2,
        conditionalFormatting: hasNumeric
          ? [{
              range: `A3:${String.fromCharCode(65 + columns.length - 1)}${table.rows.length + 2}`,
              rule: 'greaterThan',
              value: 0,
              style: { backgroundColor: '#E8FFEA', fontColor: '#00B42A', bold: false },
            }, {
              range: `A3:${String.fromCharCode(65 + columns.length - 1)}${table.rows.length + 2}`,
              rule: 'lessThan',
              value: 0,
              style: { backgroundColor: '#FFE8E8', fontColor: '#F53F3F', bold: false },
            }]
          : undefined,
      })
    }
  }

  return sheets
}

export function downloadExcel(result: GenerateResult): void {
  const url = URL.createObjectURL(result.blob)
  const a = document.createElement('a')
  a.href = url
  a.download = result.filename
  a.click()
  URL.revokeObjectURL(url)
}