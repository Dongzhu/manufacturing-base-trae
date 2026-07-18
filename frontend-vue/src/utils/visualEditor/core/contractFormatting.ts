export interface ContractFormatOptions {
  font: string
  fontSize: number
  lineHeight: number
  spacingBeforeSection: number
  spacingAfterSection: number
  indentSize: number
  align: 'left' | 'right' | 'center' | 'justify'
}

export const defaultFormatOptions: ContractFormatOptions = {
  font: '宋体',
  fontSize: 16,
  lineHeight: 1.8,
  spacingBeforeSection: 24,
  spacingAfterSection: 12,
  indentSize: 2,
  align: 'justify',
}

export function formatContractHTML(html: string, options: Partial<ContractFormatOptions> = {}): string {
  const opts = { ...defaultFormatOptions, ...options }
  const doc = new DOMParser().parseFromString(html, 'text/html')

  applyStyles(doc, opts)
  normalizeStructure(doc)
  formatNumbers(doc)

  return doc.body.innerHTML
}

function applyStyles(doc: Document, opts: ContractFormatOptions): void {
  const styles = `
    body {
      font-family: ${opts.font};
      font-size: ${opts.fontSize}px;
      line-height: ${opts.lineHeight};
      text-align: ${opts.align};
      margin: 0;
      padding: 40px;
    }
    h1, h2, h3, h4, h5, h6 {
      text-align: center;
      font-weight: bold;
      margin-top: ${opts.spacingBeforeSection}px;
      margin-bottom: ${opts.spacingAfterSection}px;
    }
    h1 { font-size: ${opts.fontSize * 1.6}px; }
    h2 { font-size: ${opts.fontSize * 1.4}px; }
    h3 { font-size: ${opts.fontSize * 1.2}px; }
    p {
      text-indent: ${opts.indentSize}em;
      margin: ${opts.lineHeight * 8}px 0;
    }
    .contract-party {
      margin-top: 20px;
      margin-bottom: 20px;
    }
    .contract-clause {
      margin-bottom: 16px;
    }
    .contract-signature {
      margin-top: 60px;
      text-align: left;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      margin: ${opts.lineHeight * 8}px 0;
    }
    th, td {
      border: 1px solid #000;
      padding: 8px 12px;
      text-align: center;
    }
    th {
      font-weight: bold;
    }
  `

  const styleEl = doc.createElement('style')
  styleEl.textContent = styles
  doc.head.appendChild(styleEl)
}

function normalizeStructure(doc: Document): void {
  const paragraphs = doc.querySelectorAll('p')
  paragraphs.forEach((p) => {
    let text = p.textContent || ''
    text = text.replace(/\s+/g, '')
    text = text.replace(/([一二三四五六七八九十]+、)/g, '<span style="font-weight: bold;">$1</span>')
    text = text.replace(/(第[一二三四五六七八九十]+条)/g, '<span style="font-weight: bold;">$1</span>')
    text = text.replace(/(甲方|乙方)/g, '<span style="font-weight: bold;">$1</span>')
    p.innerHTML = text
  })
}

function formatNumbers(doc: Document): void {
  const walker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT)
  let node

  while ((node = walker.nextNode())) {
    const text = node.textContent || ''
    const formatted = text.replace(/(\d+(?:\.\d+)?)/g, (match) => {
      const num = parseFloat(match)
      if (num >= 10000) {
        return formatCurrency(num)
      }
      return match
    })
    if (formatted !== text) {
      node.textContent = formatted
    }
  }
}

export function formatCurrency(amount: number): string {
  const str = amount.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
  const parts = str.split('.')
  parts[0] = parts[0].replace(/(\d)(?=(\d{4})+$)/g, '$1,')
  return parts.join('.')
}

export function formatAmountToChinese(amount: number): string {
  const digits = ['零', '壹', '贰', '叁', '肆', '伍', '陆', '柒', '捌', '玖']
  const units = ['元', '拾', '佰', '仟', '万', '拾', '佰', '仟', '亿']
  const decimals = ['角', '分']

  const str = amount.toFixed(2)
  const [integerPart, decimalPart] = str.split('.')

  let result = ''
  for (let i = 0; i < integerPart.length; i++) {
    const digit = parseInt(integerPart[i], 10)
    const unitIndex = integerPart.length - 1 - i

    if (digit !== 0) {
      if (i > 0 && parseInt(integerPart[i - 1], 10) === 0) {
        result += '零'
      }
      result += digits[digit] + units[unitIndex]
    } else {
      if (unitIndex % 4 === 0 && result.slice(-1) !== '零') {
        result += units[unitIndex]
      }
    }
  }

  if (result === '') {
    result = '零元'
  }

  if (parseInt(decimalPart[0], 10) !== 0) {
    result += digits[parseInt(decimalPart[0], 10)] + decimals[0]
  }
  if (parseInt(decimalPart[1], 10) !== 0) {
    result += digits[parseInt(decimalPart[1], 10)] + decimals[1]
  } else if (parseInt(decimalPart[0], 10) === 0) {
    result += '整'}

  return result
}

export function validateContractFormat(html: string): { isValid: boolean; issues: string[] } {
  const issues: string[] = []
  const doc = new DOMParser().parseFromString(html, 'text/html')

  if (!doc.querySelector('h1')) {
    issues.push('合同缺少标题（H1）')
  }

  const partyNodes = doc.querySelectorAll('.contract-party, .party-info, [data-party-role]')
  if (partyNodes.length < 2) {
    issues.push('合同缺少签约方信息（需要至少两方）')
  }

  const clauseNodes = doc.querySelectorAll('.contract-clause, [data-clause-code]')
  if (clauseNodes.length === 0) {
    issues.push('合同缺少条款内容')
  }

  const signatureNodes = doc.querySelectorAll('.contract-signature, .signature-area')
  if (signatureNodes.length === 0) {
    issues.push('合同缺少签章区域')
  }

  return {
    isValid: issues.length === 0,
    issues,
  }
}

export function generateContractTOC(html: string): { title: string; level: number; id: string }[] {
  const doc = new DOMParser().parseFromString(html, 'text/html')
  const headings = doc.querySelectorAll('h1, h2, h3')
  const toc: { title: string; level: number; id: string }[] = []

  headings.forEach((heading, index) => {
    const level = parseInt(heading.tagName[1], 10)
    const id = `toc-${index}`
    heading.id = id
    toc.push({
      title: heading.textContent || '',
      level,
      id,
    })
  })

  return toc
}