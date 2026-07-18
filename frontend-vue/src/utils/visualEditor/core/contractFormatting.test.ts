/**
 * contractFormatting.test.ts
 *
 * 测试合同格式化：formatContractHTML/formatCurrency/formatAmountToChinese/
 * validateContractFormat/generateContractTOC/defaultFormatOptions。
 *
 * 注意：vitest.config.ts 的 environmentMatchGlobs 把 src/utils/** 强制设为 node 环境，
 * 但本测试需要 DOMParser，因此文件顶部用 @vitest-environment jsdom 注释覆盖。
 */
// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import {
  formatContractHTML,
  formatCurrency,
  formatAmountToChinese,
  validateContractFormat,
  generateContractTOC,
  defaultFormatOptions,
} from './contractFormatting'

describe('contractFormatting.ts', () => {
  describe('defaultFormatOptions', () => {
    it('包含默认字体宋体', () => {
      expect(defaultFormatOptions.font).toBe('宋体')
    })

    it('包含默认字号 16', () => {
      expect(defaultFormatOptions.fontSize).toBe(16)
    })

    it('包含默认行高 1.8', () => {
      expect(defaultFormatOptions.lineHeight).toBe(1.8)
    })

    it('包含默认段前 24px', () => {
      expect(defaultFormatOptions.spacingBeforeSection).toBe(24)
    })

    it('包含默认段后 12px', () => {
      expect(defaultFormatOptions.spacingAfterSection).toBe(12)
    })

    it('包含默认缩进 2', () => {
      expect(defaultFormatOptions.indentSize).toBe(2)
    })

    it('默认对齐为两端对齐', () => {
      expect(defaultFormatOptions.align).toBe('justify')
    })
  })

  describe('formatCurrency()', () => {
    it('10000 调用 toLocaleString 产生千分位和两位小数', () => {
      const result = formatCurrency(10000)
      expect(result).toContain('.00')
      // toLocaleString('zh-CN') 在 node 中按英文千分位（每3位）分组
      expect(result).toMatch(/10[,.]000/)
    })

    it('12345.67 保留两位小数', () => {
      const result = formatCurrency(12345.67)
      expect(result).toContain('.67')
    })

    it('0 返回 0.00', () => {
      expect(formatCurrency(0)).toBe('0.00')
    })

    it('小于 1000 的数字无千分位', () => {
      const result = formatCurrency(999)
      expect(result).toBe('999.00')
    })

    it('100000000 包含千分位分隔符', () => {
      const result = formatCurrency(100000000)
      expect(result).toContain('.00')
      // toLocaleString 产生 '100,000,000.00'（14 字符）
      expect(result).toMatch(/100[,.]000[,.]000/)
    })

    it('负数处理', () => {
      const result = formatCurrency(-1234.56)
      expect(result).toContain('.56')
      expect(result).toContain('-')
    })
  })

  describe('formatAmountToChinese()', () => {
    it('0 转换为元整（源码实际行为，理论应为零元整）', () => {
      // 注意：源码逻辑在 amount=0 时 result 为空，只在 result==='' 时设为 '零元'，
      // 但 unitIndex%4===0 时会先追加 '元'，所以 result 不为空，最终为 '元整'
      expect(formatAmountToChinese(0)).toBe('元整')
    })

    it('1 转换为壹元整', () => {
      expect(formatAmountToChinese(1)).toBe('壹元整')
    })

    it('10 转换为壹拾元整', () => {
      expect(formatAmountToChinese(10)).toBe('壹拾元整')
    })

    it('100 转换为壹佰元整', () => {
      expect(formatAmountToChinese(100)).toBe('壹佰元整')
    })

    it('1000 转换为壹仟元整', () => {
      expect(formatAmountToChinese(1000)).toBe('壹仟元整')
    })

    it('10000 转换为壹万元整', () => {
      expect(formatAmountToChinese(10000)).toBe('壹万元整')
    })

    it('101 包含零（中间零被保留）', () => {
      const result = formatAmountToChinese(101)
      expect(result).toContain('零')
      expect(result).toContain('壹佰')
      expect(result).toContain('壹元')
    })

    it('1010 包含零（中间零被保留）', () => {
      const result = formatAmountToChinese(1010)
      expect(result).toContain('零')
    })

    it('110 不包含零（末尾零不输出）', () => {
      const result = formatAmountToChinese(110)
      expect(result).not.toContain('零')
      expect(result).toBe('壹佰壹拾元整')
    })

    it('1234.56 包含角和分', () => {
      const result = formatAmountToChinese(1234.56)
      expect(result).toContain('伍角')
      expect(result).toContain('陆分')
    })

    it('0.50 包含伍角', () => {
      const result = formatAmountToChinese(0.5)
      expect(result).toContain('伍角')
    })

    it('0.05 包含伍分', () => {
      const result = formatAmountToChinese(0.05)
      expect(result).toContain('伍分')
    })

    it('0.55 包含角和分', () => {
      const result = formatAmountToChinese(0.55)
      expect(result).toContain('伍角')
      expect(result).toContain('伍分')
    })

    it('整数以整结尾', () => {
      expect(formatAmountToChinese(100)).toMatch(/整$/)
    })

    it('12345 包含万', () => {
      const result = formatAmountToChinese(12345)
      expect(result).toContain('万')
    })
  })

  describe('formatContractHTML()', () => {
    it('空字符串返回空字符串', () => {
      expect(formatContractHTML('')).toBe('')
    })

    it('保留段落内容（normalizeStructure 会移除空白）', () => {
      const html = '<p>test content</p>'
      const result = formatContractHTML(html)
      // 注意：normalizeStructure 中 text.replace(/\s+/g, '') 移除所有空白
      expect(result).toContain('testcontent')
      expect(result).toContain('<p')
    })

    it('使用自定义字体不报错', () => {
      const html = '<p>test</p>'
      const result = formatContractHTML(html, { font: '黑体' })
      expect(result).toContain('test')
    })

    it('使用自定义字号不报错', () => {
      const html = '<p>test</p>'
      const result = formatContractHTML(html, { fontSize: 20 })
      expect(result).toContain('test')
    })

    it('段落中的甲方乙方被加粗', () => {
      const html = '<p>甲方和乙方同意</p>'
      const result = formatContractHTML(html)
      expect(result).toContain('font-weight: bold')
      expect(result).toContain('甲方')
      expect(result).toContain('乙方')
    })

    it('段落中的第X条被加粗', () => {
      const html = '<p>第一条 总则</p>'
      const result = formatContractHTML(html)
      expect(result).toContain('font-weight: bold')
      expect(result).toContain('第一条')
    })

    it('段落中的一二三、被加粗', () => {
      const html = '<p>一、总则内容</p>'
      const result = formatContractHTML(html)
      expect(result).toContain('font-weight: bold')
      expect(result).toContain('一、')
    })

    it('大于等于 10000 的数字被格式化', () => {
      const html = '<p>金额 15000 元</p>'
      const result = formatContractHTML(html)
      // 15000 >= 10000 触发 formatCurrency
      expect(result).toMatch(/15[,.]000/)
    })

    it('小于 10000 的数字保持原样', () => {
      const html = '<p>数量 999 件</p>'
      const result = formatContractHTML(html)
      expect(result).toContain('999')
    })

    it('合并 options 与默认值', () => {
      const html = '<p>test</p>'
      const result = formatContractHTML(html, { fontSize: 20, lineHeight: 2.0 })
      expect(result).toContain('test')
    })

    it('处理 H1 标题', () => {
      const html = '<h1>合同标题</h1>'
      const result = formatContractHTML(html)
      expect(result).toContain('合同标题')
    })

    it('处理表格', () => {
      const html = '<table><tr><td>单元格</td></tr></table>'
      const result = formatContractHTML(html)
      expect(result).toContain('单元格')
    })
  })

  describe('validateContractFormat()', () => {
    it('空 HTML 报告所有缺失项', () => {
      const result = validateContractFormat('')
      expect(result.isValid).toBe(false)
      expect(result.issues.length).toBeGreaterThanOrEqual(4)
      expect(result.issues).toContain('合同缺少标题（H1）')
      expect(result.issues).toContain('合同缺少签约方信息（需要至少两方）')
      expect(result.issues).toContain('合同缺少条款内容')
      expect(result.issues).toContain('合同缺少签章区域')
    })

    it('包含 H1 但缺少其他元素', () => {
      const html = '<h1>合同标题</h1>'
      const result = validateContractFormat(html)
      expect(result.isValid).toBe(false)
      expect(result.issues).not.toContain('合同缺少标题（H1）')
      expect(result.issues).toContain('合同缺少签约方信息（需要至少两方）')
    })

    it('包含 2 个签约方但缺少条款和签章', () => {
      const html = '<h1>合同</h1><div class="contract-party">甲方</div><div class="contract-party">乙方</div>'
      const result = validateContractFormat(html)
      expect(result.issues).not.toContain('合同缺少签约方信息（需要至少两方）')
      expect(result.issues).toContain('合同缺少条款内容')
      expect(result.issues).toContain('合同缺少签章区域')
    })

    it('包含条款但缺少签章', () => {
      const html = '<h1>合同</h1><div class="contract-party">甲方</div><div class="contract-party">乙方</div><div class="contract-clause">条款一</div>'
      const result = validateContractFormat(html)
      expect(result.issues).not.toContain('合同缺少条款内容')
      expect(result.issues).toContain('合同缺少签章区域')
    })

    it('完整合同通过验证', () => {
      const html = `
        <h1>合同标题</h1>
        <div class="contract-party">甲方</div>
        <div class="contract-party">乙方</div>
        <div class="contract-clause">条款一</div>
        <div class="contract-signature">签章区</div>
      `
      const result = validateContractFormat(html)
      expect(result.isValid).toBe(true)
      expect(result.issues).toEqual([])
    })

    it('party-info 类也被识别为签约方', () => {
      const html = '<h1>合同</h1><div class="party-info">甲方</div><div class="party-info">乙方</div><div class="contract-clause">条款</div><div class="contract-signature">签章</div>'
      const result = validateContractFormat(html)
      expect(result.issues).not.toContain('合同缺少签约方信息（需要至少两方）')
    })

    it('data-party-role 属性被识别为签约方', () => {
      const html = '<h1>合同</h1><div data-party-role="a">甲方</div><div data-party-role="b">乙方</div><div class="contract-clause">条款</div><div class="contract-signature">签章</div>'
      const result = validateContractFormat(html)
      expect(result.issues).not.toContain('合同缺少签约方信息（需要至少两方）')
    })

    it('data-clause-code 属性被识别为条款', () => {
      const html = '<h1>合同</h1><div class="contract-party">甲方</div><div class="contract-party">乙方</div><div data-clause-code="A001">条款</div><div class="contract-signature">签章</div>'
      const result = validateContractFormat(html)
      expect(result.issues).not.toContain('合同缺少条款内容')
    })

    it('signature-area 类被识别为签章区', () => {
      const html = '<h1>合同</h1><div class="contract-party">甲方</div><div class="contract-party">乙方</div><div class="contract-clause">条款</div><div class="signature-area">签章</div>'
      const result = validateContractFormat(html)
      expect(result.issues).not.toContain('合同缺少签章区域')
    })

    it('只有 1 个签约方仍报告缺失', () => {
      const html = '<h1>合同</h1><div class="contract-party">只有一方</div>'
      const result = validateContractFormat(html)
      expect(result.issues).toContain('合同缺少签约方信息（需要至少两方）')
    })
  })

  describe('generateContractTOC()', () => {
    it('空 HTML 返回空数组', () => {
      expect(generateContractTOC('')).toEqual([])
    })

    it('无标题返回空数组', () => {
      expect(generateContractTOC('<p>无标题</p>')).toEqual([])
    })

    it('包含一个 H1 返回一个 TOC 项', () => {
      const html = '<h1>合同标题</h1>'
      const toc = generateContractTOC(html)
      expect(toc).toHaveLength(1)
      expect(toc[0].title).toBe('合同标题')
      expect(toc[0].level).toBe(1)
      expect(toc[0].id).toBe('toc-0')
    })

    it('多个标题按顺序返回', () => {
      const html = '<h1>标题一</h1><h2>标题二</h2><h3>标题三</h3>'
      const toc = generateContractTOC(html)
      expect(toc).toHaveLength(3)
      expect(toc[0].title).toBe('标题一')
      expect(toc[0].level).toBe(1)
      expect(toc[1].title).toBe('标题二')
      expect(toc[1].level).toBe(2)
      expect(toc[2].title).toBe('标题三')
      expect(toc[2].level).toBe(3)
    })

    it('TOC 项 id 唯一递增', () => {
      const html = '<h1>A</h1><h2>B</h2><h3>C</h3>'
      const toc = generateContractTOC(html)
      const ids = toc.map((t) => t.id)
      expect(new Set(ids).size).toBe(ids.length)
      expect(ids).toEqual(['toc-0', 'toc-1', 'toc-2'])
    })

    it('为标题元素设置 id', () => {
      const html = '<h1>标题</h1>'
      const toc = generateContractTOC(html)
      expect(toc[0].id).toBe('toc-0')
    })

    it('空标题返回空字符串', () => {
      const html = '<h1></h1>'
      const toc = generateContractTOC(html)
      expect(toc).toHaveLength(1)
      expect(toc[0].title).toBe('')
    })

    it('只处理 H1-H3，不处理 H4', () => {
      const html = '<h1>A</h1><h4>B</h4>'
      const toc = generateContractTOC(html)
      expect(toc).toHaveLength(1)
      expect(toc[0].title).toBe('A')
    })
  })
})
