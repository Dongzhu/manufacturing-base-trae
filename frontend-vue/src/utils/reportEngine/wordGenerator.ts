import {
  Document,
  Packer,
  Paragraph,
  TextRun,
  HeadingLevel,
  Table,
  TableRow,
  TableCell,
  WidthType,
  AlignmentType,
  BorderStyle,
  ImageRun,
  PageBreak,
  ShadingType,
  Header,
  Footer,
  PageNumber,
  LevelFormat,
  convertInchesToTwip,
  TableLayoutType,
} from 'docx'
import type { ReportContext, StyleConfig, GenerateResult, WordSection } from './types'
import { DESIGN_TOKENS, formatValue } from './designSystem'
export const DEFAULT_WORD_STYLE : StyleConfig = {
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

function hexToDocxColor(hex: string): string {
  return hex.replace('#', '').toUpperCase()
}

function toAlignment(align?: string): (typeof AlignmentType)[keyof typeof AlignmentType] {
  switch (align) {
    case 'center': return AlignmentType.CENTER
    case 'right':
      return AlignmentType.RIGHT
    case 'justify':
      return AlignmentType.JUSTIFIED
  default: return AlignmentType.LEFT
  }
}

export async function generateWordFromSections(
  sections: WordSection[],
  context: ReportContext,
  filename: string,
  style: StyleConfig = DEFAULT_WORD_STYLE,
): Promise<GenerateResult> {
  const primaryColor = hexToDocxColor(style.primaryColor)
  const textColor = hexToDocxColor(style.textColor)
  const secondaryColor = hexToDocxColor(style.secondaryColor)

  const children: (Paragraph | Table)[] = []

  children.push(
    new Paragraph({
      alignment: AlignmentType.CENTER,
      spacing: { after: 300 },
      children: [
        new TextRun({
          text: context.title,
          bold: true,
          size: style.titleFontSize * 2,
          color: primaryColor,
          font: 'Microsoft YaHei',
        }),
      ],
    }),
  )

  if (context.reportNo) {
    children.push(
      new Paragraph({
        alignment: AlignmentType.CENTER,
        spacing: { after: 100 },
        children: [
          new TextRun({
            text: `报告编号: ${context.reportNo}`,
            size: (style.bodyFontSize - 2) * 2,
            color: '808080',
            font: 'Microsoft YaHei',
          }),
        ],
      }),
    )
  }

  children.push(
    new Paragraph({
      alignment: AlignmentType.CENTER,
      spacing: { after: 400 },
      children: [
        new TextRun({
          text: `生成时间: ${context.generatedAt}    生成人: ${context.generatedBy || '系统'}`,
          size: (style.bodyFontSize - 2) * 2,
          color: '808080',
          font: 'Microsoft YaHei',
        }),
      ],
    }),
  )

  children.push(
    new Paragraph({
      spacing: { after: 300 },
      border: {
        bottom: { color: primaryColor, space: 1, style: BorderStyle.SINGLE, size: 8 },
      },
    }),
  )

  for (const section of sections) {
    switch (section.type) {
      case 'heading': {
        const level = section.level || 2
const headingMap : Record<number, (typeof HeadingLevel)[keyof typeof HeadingLevel]> = {
          1: HeadingLevel.HEADING_1,
          2: HeadingLevel.HEADING_2,
          3: HeadingLevel.HEADING_3,
          4: HeadingLevel.HEADING_4,
          5: HeadingLevel.HEADING_5,
          6: HeadingLevel.HEADING_6,
        }
        children.push(
          new Paragraph({
            heading: headingMap[level] || HeadingLevel.HEADING_2,
            spacing: { before: section.spacing?.before || 300, after: section.spacing?.after || 150 },
            children: [
              new TextRun({
                text: section.text || '',
                bold: section.style?.bold ?? true,
                color: section.style?.color ? hexToDocxColor(section.style.color) : primaryColor,
                size: (section.style?.fontSize || style.bodyFontSize + 4) * 2,
                font: 'Microsoft YaHei',
              }),
            ],
          }),
        )
        break
      }

      case 'paragraph': {
        children.push(
          new Paragraph({
            alignment: toAlignment(section.style?.alignment),
            spacing: { before: section.spacing?.before || 60, after: section.spacing?.after || 60 },
            children: [
              new TextRun({
                text: section.text || '',
                bold: section.style?.bold || false,
                italics: section.style?.italic || false,
                underline: section.style?.underline ? {} : undefined,
                color: section.style?.color ? hexToDocxColor(section.style.color) : textColor,
                size: (section.style?.fontSize || style.bodyFontSize) * 2,
                font: 'Microsoft YaHei',
              }),
            ],
          }),
        )
        break
      }

      case 'list': {
        if (section.list) {
          for (const item of section.list.items) {
            children.push(
              new Paragraph({
                numbering: section.list.ordered
                  ? { reference: 'numbered-list', level: 0 }
                  : { reference: 'bullet-list', level: 0 },
                spacing: { after: 60 },
                children: [
                  new TextRun({
                    text: item,
                    size: style.bodyFontSize * 2,
                    color: textColor,
                    font: 'Microsoft YaHei',
                  }),
                ],
              }),
            )
          }
        }
        break
      }

      case 'table': {
        if (section.table) {
          const { columns, rows } = section.table
const tableRows : TableRow[] = []

          tableRows.push(
            new TableRow({
              tableHeader: true,
              children: columns.map((col) =>
                new TableCell({
                  shading: { type: ShadingType.SOLID, color: primaryColor, fill: primaryColor },
                  children: [
                    new Paragraph({
                      alignment: AlignmentType.CENTER,
                      spacing: { after: 0 },
                      children: [
                        new TextRun({
                          text: col,
                          bold: true,
                          color: 'FFFFFF',
                          size: style.bodyFontSize * 2,
                          font: 'Microsoft YaHei',
                        }),
                      ],
                    }),
                  ],
                }),
              ),
            }),
          )

          rows.forEach((row, rowIdx) => {
            tableRows.push(
              new TableRow({
                children: row.map((cell) =>
                  new TableCell({
                    shading: rowIdx % 2 === 1
                      ? { type: ShadingType.SOLID, color: 'F5F7FA', fill: 'F5F7FA' }
                      : undefined,
                    children: [
                      new Paragraph({
                        spacing: { after: 0 },
                        children: [
                          new TextRun({
                            text: cell,
                            size: (style.bodyFontSize - 1) * 2,
                            color: textColor,
                            font: 'Microsoft YaHei',
                          }),
                        ],
                      }),
                    ],
                  }),
                ),
              }),
            )
          })

          children.push(
            new Table({
              rows: tableRows,
              width: { size: 100, type: WidthType.PERCENTAGE },
              borders: {
                top: { style: BorderStyle.SINGLE, size: 2, color: primaryColor },
                bottom: { style: BorderStyle.SINGLE, size: 2, color: primaryColor },
                left: { style: BorderStyle.SINGLE, size: 2, color: primaryColor },
                right: { style: BorderStyle.SINGLE, size: 2, color: primaryColor },
                insideHorizontal: { style: BorderStyle.SINGLE, size: 1, color: 'E0E0E0' },
                insideVertical: { style: BorderStyle.SINGLE, size: 1, color: 'E0E0E0' },
              },
              layout: TableLayoutType.AUTOFIT,
            }),
          )
          children.push(new Paragraph({ spacing: { after: 200 } }))
        }
        break
      }

      case 'image': {
        if (section.image && section.image.src) {
          try {
            const imageData = section.image.src
const base64Match = imageData.match(/^data:image\/(\w+);base64,(.+)$/)
            if (base64Match) {
              const imageBuffer = Uint8Array.from(atob(base64Match[2]), (c) => c.charCodeAt(0))
              children.push(
                new Paragraph({
                  alignment: toAlignment(section.image.alignment || 'center'),
                  spacing: { before: 150, after: 150 },
                  children: [
                    new ImageRun({
                      data: imageBuffer,
                      type: base64Match[1].toLowerCase() === 'jpeg' ? 'jpg' : 'png',
                      transformation: {
                        width: section.image.width || 450,
                        height: section.image.height || 350,
                      },
                    }),
                  ],
                }),
              )
            }
          } catch {
          }
        }
        break
      }

      case 'signature': {
        if (section.signature) {
          const sig = section.signature
          const sigName = String(context.fields[sig.nameField] || '')
          const sigRole = String(context.fields[sig.roleField] || '')
          const sigDate = String(context.fields[sig.dateField] || '')

          children.push(
            new Paragraph({
              spacing: { before: 400, after: 80 },
              children: [
                new TextRun({
                  text: sig.label,
                  bold: true,
                  size: (style.bodyFontSize + 1) * 2,
                  color: primaryColor,
                  font: 'Microsoft YaHei',
                }),
              ],
            }),
          )
          children.push(
            new Paragraph({
              spacing: { after: 40 },
              children: [
                new TextRun({ text: `签名: ${sigName || '________________________'}`, size: style.bodyFontSize * 2, font: 'Microsoft YaHei', color: textColor }),
              ],
            }),
          )
          if (sigRole) {
            children.push(
              new Paragraph({
                spacing: { after: 40 },
                children: [
                  new TextRun({ text: `职务: ${sigRole}`, size: (style.bodyFontSize - 1) * 2, font: 'Microsoft YaHei', color: '808080' }),
                ],
              }),
            )
          }
          if (sigDate) {
            children.push(
              new Paragraph({
                spacing: { after: 40 },
                children: [
                  new TextRun({ text: `日期: ${sigDate}`, size: (style.bodyFontSize - 1) * 2, font: 'Microsoft YaHei', color: '808080' }),
                ],
              }),
            )
          }
        }
        break
      }

      case 'pageBreak': {
        children.push(
          new Paragraph({
            children: [new PageBreak()],
          }),
        )
        break
      }

      case 'spacer': {
        children.push(new Paragraph({ spacing: { after: 300 } }))
        break
      }
    }
  }

  const doc = new Document({
    numbering: {
      config: [
        {
          reference: 'bullet-list',
          levels: [
            {
              level: 0,
              format: LevelFormat.BULLET,
              text: '•',
              alignment: AlignmentType.LEFT,
              style: { paragraph: { indent: { left: convertInchesToTwip(0.3), hanging: 260 } } },
            },
          ],
        },
        {
          reference: 'numbered-list',
          levels: [
            {
              level: 0,
              format: LevelFormat.DECIMAL,
              text: '%1.',
              alignment: AlignmentType.LEFT,
              style: { paragraph: { indent: { left: convertInchesToTwip(0.3), hanging: 260 } } },
            },
          ],
        },
      ],
    },
    styles: {
      paragraphStyles: [
        {
          id: 'Heading1',
          name: 'Heading 1',
          basedOn: 'Normal',
          next: 'Normal',
          quickFormat: true,
          run: {
            bold: true,
            size: 36,
            color: primaryColor,
            font: 'Microsoft YaHei',
          },
          paragraph: {
            spacing: { before: 400, after: 200 },
            keepNext: true,
          },
        },
        {
          id: 'Heading2',
          name: 'Heading 2',
          basedOn: 'Normal',
          next: 'Normal',
          quickFormat: true,
          run: {
            bold: true,
            size: 28,
            color: primaryColor,
            font: 'Microsoft YaHei',
          },
          paragraph: {
            spacing: { before: 300, after: 150 },
            keepNext: false,
          },
        },
        {
          id: 'Heading3',
          name: 'Heading 3',
          basedOn: 'Normal',
          next: 'Normal',
          quickFormat: true,
          run: {
            bold: true,
            size: 24,
            color: secondaryColor,
            font: 'Microsoft YaHei',
          },
          paragraph: {
            spacing: { before: 200, after: 100 },
          },
        },
      ],
    },
    sections: [
      {
        properties: {
          page: {
            margin: {
              top: convertInchesToTwip(style.margin / 25.4),
              bottom: convertInchesToTwip(style.margin / 25.4),
              left: convertInchesToTwip(style.margin / 25.4),
              right: convertInchesToTwip(style.margin / 25.4),
            },
          },
        },
        headers: {
          default: new Header({
            children: [
              new Paragraph({
                alignment: AlignmentType.RIGHT,
                spacing: { after: 0 },
                border: { bottom: { color: primaryColor, space: 1, style: BorderStyle.SINGLE, size: 4 } },
                children: [
                  new TextRun({
                    text: '智造全链路管控系统',
                    size: 16,
                    color: '808080',
                    font: 'Microsoft YaHei',
                  }),
                ],
              }),
            ],
          }),
        },
        footers: {
          default: new Footer({
            children: [
              new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 0 },
                children: [
                  new TextRun({ text: '第 ', size: 16, color: '808080', font: 'Microsoft YaHei' }),
                  new TextRun({ children: [PageNumber.CURRENT], size: 16, color: '808080', font: 'Microsoft YaHei' }),
                  new TextRun({ text: ' 页 / 共 ', size: 16, color: '808080', font: 'Microsoft YaHei' }),
                  new TextRun({ children: [PageNumber.TOTAL_PAGES], size: 16, color: '808080', font: 'Microsoft YaHei' }),
                  new TextRun({ text: ' 页', size: 16, color: '808080', font: 'Microsoft YaHei' }),
                ],
              }),
            ],
          }),
        },
        children,
      },
    ],
  })

  const blob = await Packer.toBlob(doc)
  return {
    blob,
    filename: filename.endsWith('.docx') ? filename : filename + '.docx',
    mimeType: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    format: 'word',
    size: blob.size,
  }
}

export function autoGenerateWordSections(context: ReportContext): WordSection[] {
  const sections: WordSection[] = []

  sections.push({
    type: 'heading',
    level: 2,
    text: '一、基本信息',
    spacing: { before: 200, after: 100 },
  })

  const fieldEntries = Object.entries(context.fields)
  if (fieldEntries.length > 0) {
    const rows = fieldEntries.map(([key, value]) => [
      key.replace(/_/g, '').replace(/\b\w/g, (c) => c.toUpperCase()),
      formatValue(value),
    ])
    sections.push({
      type: 'table',
      table: { columns: ['字段', '值'], rows },
    })
  }

  if (context.tables) {
    for (const table of context.tables) {
      if (table.title) {
        sections.push({
          type: 'heading',
          level: 3,
          text: table.title,
          spacing: { before: 200, after: 80 },
        })
      }
      const columns = table.columns.map((c) => c.label)
      const rows = table.rows.map((row) =>
        table.columns.map((col) => formatValue(row[col.key], col.format)),
      )
      sections.push({
        type: 'table',
        table: { columns, rows },
      })
    }
  }

  if (context.images && context.images.length > 0) {
    sections.push({ type: 'spacer' })
    sections.push({
      type: 'heading',
      level: 3,
      text: '附件图片',
      spacing: { before: 200, after: 80 },
    })
    for (const img of context.images) {
      sections.push({
        type: 'image',
        image: { src: img.src, width: img.width || 450, height: img.height || 350, alignment: 'center' },
      })
    }
  }

  if (context.signatures && context.signatures.length > 0) {
    sections.push({ type: 'spacer' })
    sections.push({
      type: 'heading',
      level: 3,
      text: '审批签名',
      spacing: { before: 200, after: 80 },
    })
    for (const sig of context.signatures) {
      sections.push({
        type: 'signature',
        signature: {
          label: sig.label,
          nameField: '__sig_name__',
          roleField: '__sig_role__',
          dateField: '__sig_date__',
        },
      })
    }
  }

  return sections
}

export function downloadWord(result: GenerateResult): void {
  const url = URL.createObjectURL(result.blob)
  const a = document.createElement('a')
  a.href = url
  a.download = result.filename
  a.click()
  URL.revokeObjectURL(url)
}