import { describe, it, expect } from 'vitest'
import {
  LayoutRenderer,
  renderLayoutToHTML,
  renderLayoutToDocument,
} from './renderer'
import type { LayoutConfigV2, LayoutArea } from './types'

// ============ 测试辅助 ============

function makeConfig(overrides: Partial<LayoutConfigV2> = {}): LayoutConfigV2 {
  return {
    version: '2.0',
    direction: 'column',
    areas: [],
    components: [],
    gap: '16px',
    padding: '16px',
    background: '#ffffff',
    ...overrides,
  }
}

function makeArea(overrides: Partial<LayoutArea> = {}): LayoutArea {
  return {
    id: 'a1',
    name: '区域1',
    ...overrides,
  }
}

function makeComponent(type: string, props: Record<string, unknown> = {}, children: any[] = []): any {
  return { id: `c_${type}`, type, index: 'n0', props, children }
}

// ============ LayoutRenderer - 构造 ============

describe('LayoutRenderer - 构造', () => {
  it('构造时深拷贝配置（外部修改不影响渲染）', () => {
    const config = makeConfig({ gap: '16px' })
    const renderer = new LayoutRenderer(config)
    config.gap = '999px'
    const html = renderer.render()
    expect(html).toContain('16px')
    expect(html).not.toContain('999px')
  })

  it('接受上下文参数', () => {
    const config = makeConfig({
      components: [makeComponent('header', { title: '报告' })],
    })
    const renderer = new LayoutRenderer(config, { templateName: '上下文模板' })
    const html = renderer.render()
    expect(html).toContain('报告')
  })
})

// ============ render 主入口 ============

describe('LayoutRenderer - render', () => {
  it('生成 layout-container 包裹的 HTML', () => {
    const renderer = new LayoutRenderer(makeConfig())
    const html = renderer.render()
    expect(html).toContain('class="layout-container"')
  })

  it('渲染区域和组件', () => {
    const config = makeConfig({
      areas: [makeArea({ id: 'main', name: '主区' })],
      components: [makeComponent('text', { text: 'hello' })],
    })
    const renderer = new LayoutRenderer(config)
    const html = renderer.render()
    expect(html).toContain('data-area="main"')
    expect(html).toContain('hello')
  })
})

// ============ 容器样式 ============

describe('LayoutRenderer - 容器样式', () => {
  it('row 方向生成 display:flex 和 flex-direction:row', () => {
    const renderer = new LayoutRenderer(makeConfig({ direction: 'row' }))
    const html = renderer.render()
    expect(html).toContain('display: flex')
    expect(html).toContain('flex-direction: row')
  })

  it('column 方向生成 display:flex 和 flex-direction:column', () => {
    const renderer = new LayoutRenderer(makeConfig({ direction: 'column' }))
    const html = renderer.render()
    expect(html).toContain('display: flex')
    expect(html).toContain('flex-direction: column')
  })

  it('grid 方向生成 display:grid', () => {
    const renderer = new LayoutRenderer(
      makeConfig({ direction: 'grid', gridTemplateColumns: '1fr 1fr' }),
    )
    const html = renderer.render()
    expect(html).toContain('display: grid')
    expect(html).toContain('grid-template-columns: 1fr 1fr')
  })

  it('absolute 方向生成 display:block', () => {
    const renderer = new LayoutRenderer(makeConfig({ direction: 'absolute' }))
    const html = renderer.render()
    expect(html).toContain('display: block')
  })

  it('包含 gap/padding/background 样式', () => {
    const renderer = new LayoutRenderer(
      makeConfig({ gap: '12px', padding: '20px', background: '#f5f5f5' }),
    )
    const html = renderer.render()
    expect(html).toContain('gap: 12px')
    expect(html).toContain('padding: 20px')
    expect(html).toContain('background: #f5f5f5')
  })
})

// ============ 区域渲染 ============

describe('LayoutRenderer - 区域渲染', () => {
  it('渲染区域包含 data-area 属性和名称', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        areas: [makeArea({ id: 'sidebar', name: '侧边栏' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('data-area="sidebar"')
    expect(html).toContain('侧边栏')
    expect(html).toContain('area-label')
  })

  it('区域包含 grid-area 样式', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        areas: [makeArea({ id: 'main', name: '主区', gridArea: 'main' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('grid-area: main')
  })

  it('区域的 width 使用 sizeToCss 转换', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        areas: [
          makeArea({
            id: 'a',
            name: '区域',
            width: { strategy: 'fixed', value: 200 } as any,
          }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('width: 200px')
  })

  it('空区域列表不生成区域 HTML', () => {
    const renderer = new LayoutRenderer(makeConfig({ areas: [] }))
    const html = renderer.render()
    expect(html).not.toContain('data-area=')
  })
})

// ============ 组件渲染 - 容器类 ============

describe('LayoutRenderer - header 组件', () => {
  it('渲染标题和副标题', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('header', { title: '质量报告', subtitle: '2026年度' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('质量报告')
    expect(html).toContain('2026年度')
    expect(html).toContain('<h1')
  })

  it('使用上下文 templateName 作为默认标题', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('header', {})],
      }),
      { templateName: '默认模板名' },
    )
    const html = renderer.render()
    expect(html).toContain('默认模板名')
  })

  it('无标题时使用默认标题', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('header', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('质量检验报告')
  })

  it('自定义 accent 颜色', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('header', { title: 'T', accent: '#FF0000' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('#FF0000')
  })

  it('无副标题时不渲染副标题段落', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('header', { title: '仅标题' })],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('font-size:13px;color:#4e5969')
  })
})

describe('LayoutRenderer - section 组件', () => {
  it('渲染带标题的 section', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('section', { title: '基本信息' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('基本信息')
    expect(html).toContain('<h3')
  })

  it('无标题的 section 不渲染 h3', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('section', {})],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('<h3')
  })

  it('渲染子组件', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('section', { title: '父' }, [
            makeComponent('text', { text: '子内容' }),
          ]),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('父')
    expect(html).toContain('子内容')
  })
})

describe('LayoutRenderer - card 组件', () => {
  it('渲染带标题和边框的 card', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('card', { title: '卡片', bordered: true }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('卡片')
    expect(html).toContain('border:1px solid #e5e6eb')
  })

  it('bordered=false 时不生成边框', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('card', { bordered: false })],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('border:1px solid #e5e6eb')
  })

  it('shadow=true 生成阴影', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('card', { shadow: true })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('box-shadow')
  })

  it('自定义 padding', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('card', { padding: '24px' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('padding:24px')
  })
})

describe('LayoutRenderer - flex-row/flex-col 组件', () => {
  it('flex-row 生成 display:flex 和 row 方向', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('flex-row', { gap: '8px', justify: 'center', align: 'center' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('display:flex')
    expect(html).toContain('flex-direction:row')
    expect(html).toContain('gap:8px')
    expect(html).toContain('justify-content:center')
    expect(html).toContain('align-items:center')
  })

  it('flex-col 生成 column 方向', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('flex-col', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('flex-direction:column')
  })

  it('wrap=true 生成 flex-wrap', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('flex-row', { wrap: true })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('flex-wrap:wrap')
  })
})

describe('LayoutRenderer - grid 组件', () => {
  it('生成 grid 布局', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('grid', { columns: 3, gap: '12px' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('display:grid')
    expect(html).toContain('grid-template-columns:repeat(3, minmax(0, 1fr))')
    expect(html).toContain('gap:12px')
  })

  it('自定义 templateColumns 覆盖 columns', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('grid', { templateColumns: '1fr 2fr 1fr' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('grid-template-columns:1fr 2fr 1fr')
  })

  it('columns 限制在 1-12 之间', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('grid', { columns: 20 })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('repeat(12, minmax(0, 1fr))')
  })

  it('columns=0 时回退到默认值 3（0 是 falsy）', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('grid', { columns: 0 })],
      }),
    )
    const html = renderer.render()
    // Number(0) || 3 = 3，因此 0 被当作未提供处理
    expect(html).toContain('repeat(3, minmax(0, 1fr))')
  })
})

describe('LayoutRenderer - tabs 组件', () => {
  it('渲染标签页和内容', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent(
            'tabs',
            { tabLabels: ['标签A', '标签B'], activeIndex: 0 },
            [makeComponent('text', { text: '内容A' }), makeComponent('text', { text: '内容B' })],
          ),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('标签A')
    expect(html).toContain('标签B')
    expect(html).toContain('内容A')
  })

  it('activeIndex 切换显示对应内容', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent(
            'tabs',
            { tabLabels: ['A', 'B'], activeIndex: 1 },
            [makeComponent('text', { text: '内容A' }), makeComponent('text', { text: '内容B' })],
          ),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('内容B')
    expect(html).not.toContain('内容A')
  })

  it('使用默认 tabLabels', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('tabs', {}, [])],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('标签1')
    expect(html).toContain('标签2')
  })
})

describe('LayoutRenderer - absolute 组件', () => {
  it('生成相对定位容器', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('absolute', { width: '500px', height: '300px' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('position:relative')
    expect(html).toContain('width:500px')
    expect(html).toContain('height:300px')
  })

  it('使用默认宽高', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('absolute', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('width:100%')
    expect(html).toContain('height:400px')
  })
})

describe('LayoutRenderer - columns 组件', () => {
  it('将子组件分配到多列', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent(
            'columns',
            { columns: 2, gap: '16px' },
            [
              makeComponent('text', { text: 'A' }),
              makeComponent('text', { text: 'B' }),
              makeComponent('text', { text: 'C' }),
              makeComponent('text', { text: 'D' }),
            ],
          ),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('display:flex')
    expect(html).toContain('gap:16px')
    expect(html).toContain('A')
    expect(html).toContain('D')
  })

  it('columns 限制在 1-4 之间', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('columns', { columns: 10 }, [])],
      }),
    )
    const html = renderer.render()
    // 4 列，每列 0 个子组件
    const colCount = (html.match(/flex:1;min-width:0/g) || []).length
    expect(colCount).toBe(4)
  })
})

// ============ 组件渲染 - 内容类 ============

describe('LayoutRenderer - heading 组件', () => {
  it('渲染指定级别的标题', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('heading', { level: 2, text: '二级标题' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<h2')
    expect(html).toContain('二级标题')
  })

  it('level 限制在 1-6 之间', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('heading', { level: 10, text: 'X' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<h6')
  })

  it('默认 level 为 3', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('heading', { text: '默认' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<h3')
  })
})

describe('LayoutRenderer - text 组件', () => {
  it('渲染文本段落', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('text', { text: '这是一段文字' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<p')
    expect(html).toContain('这是一段文字')
  })

  it('HTML 注入防护 - 转义特殊字符', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('text', { text: '<script>alert(1)</script>' })],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('<script>')
    expect(html).toContain('&lt;script&gt;')
  })
})

describe('LayoutRenderer - table 组件', () => {
  it('渲染表头和数据行', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('table', {
            headers: ['项目', '值'],
            rows: [
              ['尺寸', '10.5'],
              ['重量', '50g'],
            ],
          }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<table')
    expect(html).toContain('项目')
    expect(html).toContain('值')
    expect(html).toContain('尺寸')
    expect(html).toContain('10.5')
    expect(html).toContain('50g')
  })

  it('striped=true 生成斑马纹', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('table', {
            headers: ['A'],
            rows: [['1'], ['2'], ['3']],
            striped: true,
          }),
        ],
      }),
    )
    const html = renderer.render()
    // 第二行（i=1）应该有 background
    expect(html).toContain('background:#fafafa')
  })

  it('striped=false 不生成斑马纹', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('table', {
            headers: ['A'],
            rows: [['1'], ['2']],
            striped: false,
          }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('background:#fafafa')
  })
})

describe('LayoutRenderer - measurement-grid 组件', () => {
  it('无字段定义时显示提示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('measurement-grid', {})],
      }),
      {},
    )
    const html = renderer.render()
    expect(html).toContain('暂无测量字段定义')
  })

  it('渲染测量字段和值', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('measurement-grid', { columns: 2 })],
      }),
      {
        schemaFields: [
          { key: 'size', label: '尺寸', unit: 'mm', type: 'number', min: 9, max: 11 },
          { key: 'weight', label: '重量', unit: 'g', type: 'number' },
        ],
        measurements: { size: 10.5, weight: 50 },
      },
    )
    const html = renderer.render()
    expect(html).toContain('尺寸')
    expect(html).toContain('10.5')
    expect(html).toContain('mm')
    expect(html).toContain('重量')
    expect(html).toContain('50')
  })

  it('值在范围内显示合格', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('measurement-grid', {})],
      }),
      {
        schemaFields: [{ key: 'size', label: '尺寸', type: 'number', min: 9, max: 11 }],
        measurements: { size: 10 },
      },
    )
    const html = renderer.render()
    expect(html).toContain('合格')
  })

  it('值超出范围显示超差', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('measurement-grid', {})],
      }),
      {
        schemaFields: [{ key: 'size', label: '尺寸', type: 'number', min: 9, max: 11 }],
        measurements: { size: 15 },
      },
    )
    const html = renderer.render()
    expect(html).toContain('超差')
  })

  it('值为 null 时显示破折号', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('measurement-grid', {})],
      }),
      {
        schemaFields: [{ key: 'size', label: '尺寸', type: 'number' }],
        measurements: {},
      },
    )
    const html = renderer.render()
    expect(html).toContain('—')
  })

  it('required 字段显示星号', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('measurement-grid', {})],
      }),
      {
        schemaFields: [{ key: 'size', label: '尺寸', type: 'number', required: true }],
        measurements: { size: 10 },
      },
    )
    const html = renderer.render()
    expect(html).toContain('*')
  })
})

describe('LayoutRenderer - meta-info 组件', () => {
  it('渲染元信息字段', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('meta-info', {
            fields: ['inspection_no', 'result'],
            columns: 2,
          }),
        ],
      }),
      { inspection_no: 'IQC-001', result: '合格' },
    )
    const html = renderer.render()
    expect(html).toContain('检验单号')
    expect(html).toContain('IQC-001')
    expect(html).toContain('检验结果')
    expect(html).toContain('合格')
  })

  it('未知字段使用 key 作为标签', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('meta-info', { fields: ['custom_field'] })],
      }),
      { custom_field: '值' },
    )
    const html = renderer.render()
    expect(html).toContain('custom_field')
    expect(html).toContain('值')
  })

  it('值为空时显示破折号', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('meta-info', { fields: ['missing'] })],
      }),
      {},
    )
    const html = renderer.render()
    expect(html).toContain('—')
  })

  it('使用默认字段列表', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('meta-info', {})],
      }),
      { inspection_no: '001', result: '合格' },
    )
    const html = renderer.render()
    expect(html).toContain('检验单号')
    expect(html).toContain('检验结果')
  })
})

// ============ 组件渲染 - 媒体类 ============

describe('LayoutRenderer - image 组件', () => {
  it('渲染安全的 http 图片', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('image', { src: 'https://example.com/img.png', alt: '图片' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<img')
    expect(html).toContain('https://example.com/img.png')
    expect(html).toContain('图片')
  })

  it('渲染 data:image URL', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('image', { src: 'data:image/png;base64,abc' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<img')
    expect(html).toContain('data:image/png;base64,abc')
  })

  it('javascript: URL 显示占位符（XSS 防护）', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('image', { src: 'javascript:alert(1)' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('javascript:alert(1)')
    expect(html).toContain('图片占位')
  })

  it('空 src 显示占位符', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('image', { src: '' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('图片占位')
  })

  it('自定义宽度', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('image', { src: 'https://a.com/i.png', width: '300px' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('width:300px')
  })
})

describe('LayoutRenderer - signature 组件', () => {
  it('渲染签名区域', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('signature', { roles: ['检验员', '审核员'] })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('检验员')
    expect(html).toContain('审核员')
    expect(html).toContain('签字 / 日期')
  })

  it('使用默认角色', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('signature', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('检验员')
    expect(html).toContain('审核员')
  })
})

describe('LayoutRenderer - barcode 组件', () => {
  it('渲染条码', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('barcode', { type: 'bar', field: 'inspection_no' }),
        ],
      }),
      { inspection_no: 'BC-001' },
    )
    const html = renderer.render()
    expect(html).toContain('条码')
    expect(html).toContain('BC-001')
  })

  it('type=qr 渲染二维码标签', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('barcode', { type: 'qr', field: 'code' })],
      }),
      { code: 'QR-002' },
    )
    const html = renderer.render()
    expect(html).toContain('二维码')
    expect(html).toContain('QR-002')
  })

  it('使用默认字段', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('barcode', {})],
      }),
      { inspection_no: 'DEF-001' },
    )
    const html = renderer.render()
    expect(html).toContain('DEF-001')
  })
})

describe('LayoutRenderer - qrcode 组件', () => {
  it('渲染二维码', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('qrcode', { binding: 'inspection_no', size: 100, caption: '扫码' }),
        ],
      }),
      { inspection_no: 'QR-123' },
    )
    const html = renderer.render()
    expect(html).toContain('width:100px')
    expect(html).toContain('height:100px')
    expect(html).toContain('扫码')
  })

  it('size 限制在 64-240 之间', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('qrcode', { size: 500 })],
      }),
      {},
    )
    const html = renderer.render()
    expect(html).toContain('width:240px')
    expect(html).toContain('height:240px')
  })

  it('size 最小为 64', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('qrcode', { size: 10 })],
      }),
      {},
    )
    const html = renderer.render()
    expect(html).toContain('width:64px')
  })

  it('默认 caption 使用绑定字段值', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('qrcode', { binding: 'code' })],
      }),
      { code: 'CAP-001' },
    )
    const html = renderer.render()
    expect(html).toContain('CAP-001')
  })
})

describe('LayoutRenderer - chart 组件', () => {
  it('渲染柱状图', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('chart', { chartType: 'bar', title: '销售', color: '#FF0000' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<svg')
    expect(html).toContain('销售')
    expect(html).toContain('<rect')
    expect(html).toContain('#FF0000')
  })

  it('渲染折线图', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('chart', { chartType: 'line' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<polyline')
  })

  it('渲染环形图', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('chart', { chartType: 'donut' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<circle')
  })

  it('width 限制在 180-960', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('chart', { width: 5000 })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('viewBox="0 0 960')
  })

  it('height 限制在 120-640', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('chart', { height: 5000 })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('viewBox="0 0 480 640"')
  })

  it('默认图表类型为 line', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('chart', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<polyline')
  })
})

// ============ 组件渲染 - 富文本与逻辑 ============

describe('LayoutRenderer - richtext 组件', () => {
  it('渲染富文本内容', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('richtext', { text: '<b>加粗</b>', align: 'center' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<b>加粗</b>')
    expect(html).toContain('text-align:center')
  })

  it('过滤 javascript: 协议', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('richtext', { text: '<a href="javascript:alert(1)">x</a>' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('javascript:alert')
  })

  it('过滤 expression()', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('richtext', {
            text: '<div style="background:expression(alert(1))">x</div>',
          }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('expression(')
  })

  it('过滤 @import', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('richtext', { text: '<style>@import url(evil.css)</style>' }),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('@import')
  })

  it('无效对齐方式使用默认 left', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('richtext', { text: 'x', align: 'invalid' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('text-align:left')
  })
})

describe('LayoutRenderer - condition 组件', () => {
  it('not-empty 操作符 - 有值时显示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'result', operator: 'not-empty' }, [
            makeComponent('text', { text: '有结果' }),
          ]),
        ],
      }),
      { result: '合格' },
    )
    const html = renderer.render()
    expect(html).toContain('有结果')
  })

  it('not-empty 操作符 - 无值时隐藏', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'result', operator: 'not-empty' }, [
            makeComponent('text', { text: '有结果' }),
          ]),
        ],
      }),
      { result: '' },
    )
    const html = renderer.render()
    expect(html).not.toContain('有结果')
  })

  it('empty 操作符 - 空值时显示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'remark', operator: 'empty' }, [
            makeComponent('text', { text: '无备注' }),
          ]),
        ],
      }),
      { remark: '' },
    )
    const html = renderer.render()
    expect(html).toContain('无备注')
  })

  it('eq 操作符 - 相等时显示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'status', operator: 'eq', value: 'pass' }, [
            makeComponent('text', { text: '通过' }),
          ]),
        ],
      }),
      { status: 'pass' },
    )
    const html = renderer.render()
    expect(html).toContain('通过')
  })

  it('ne 操作符 - 不相等时显示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'status', operator: 'ne', value: 'pass' }, [
            makeComponent('text', { text: '未通过' }),
          ]),
        ],
      }),
      { status: 'fail' },
    )
    const html = renderer.render()
    expect(html).toContain('未通过')
  })

  it('gt 操作符 - 大于时显示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'count', operator: 'gt', value: 5 }, [
            makeComponent('text', { text: '数量充足' }),
          ]),
        ],
      }),
      { count: 10 },
    )
    const html = renderer.render()
    expect(html).toContain('数量充足')
  })

  it('lt 操作符 - 小于时显示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'count', operator: 'lt', value: 5 }, [
            makeComponent('text', { text: '数量不足' }),
          ]),
        ],
      }),
      { count: 3 },
    )
    const html = renderer.render()
    expect(html).toContain('数量不足')
  })

  it('无 field 时默认显示', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', {}, [makeComponent('text', { text: '默认显示' })]),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('默认显示')
  })

  it('从 measurements 上下文读取值', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('condition', { field: 'size', operator: 'gt', value: 5 }, [
            makeComponent('text', { text: '大尺寸' }),
          ]),
        ],
      }),
      { measurements: { size: 10 } },
    )
    const html = renderer.render()
    expect(html).toContain('大尺寸')
  })
})

describe('LayoutRenderer - repeat 组件', () => {
  it('遍历数组渲染子组件', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('repeat', { field: 'items' }, [
            makeComponent('text', { text: 'item' }),
          ]),
        ],
      }),
      { measurements: { items: ['a', 'b', 'c'] } },
    )
    const html = renderer.render()
    // 子组件渲染 3 次
    const matches = html.match(/<p/g) || []
    expect(matches.length).toBe(3)
  })

  it('空数组不渲染', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('repeat', { field: 'items' }, [
            makeComponent('text', { text: 'item' }),
          ]),
        ],
      }),
      { measurements: { items: [] } },
    )
    const html = renderer.render()
    expect(html).not.toContain('item')
  })

  it('无字段时不渲染', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('repeat', {}, [makeComponent('text', { text: 'item' })]),
        ],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('item')
  })

  it('超过 100 项时只渲染前 100 项', () => {
    const items = Array.from({ length: 200 }, (_, i) => `item${i}`)
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [
          makeComponent('repeat', { field: 'items' }, [
            makeComponent('text', { text: 'x' }),
          ]),
        ],
      }),
      { measurements: { items } },
    )
    const html = renderer.render()
    const matches = html.match(/<p/g) || []
    expect(matches.length).toBe(100)
  })
})

// ============ 组件渲染 - 辅助类 ============

describe('LayoutRenderer - hr/spacer/footer 组件', () => {
  it('hr 渲染水平线', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('hr', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('<hr')
    expect(html).toContain('border-top:1px solid #e5e6eb')
  })

  it('spacer 渲染间隔', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('spacer', { height: '32px' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('height:32px')
  })

  it('spacer 默认高度 24px', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('spacer', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('height:24px')
  })

  it('footer 渲染页脚', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('footer', { company: '我公司' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('我公司')
  })

  it('footer 默认公司名', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('footer', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('智造全链路管控系统')
  })

  it('footer showTime=false 不显示时间', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('footer', { showTime: false })],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('生成时间')
  })

  it('footer 默认显示生成时间', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('footer', {})],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('生成时间')
  })
})

// ============ 组件渲染 - 边界情况 ============

describe('LayoutRenderer - 边界情况', () => {
  it('未知组件类型返回空字符串', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [makeComponent('unknown-type', { text: 'X' })],
      }),
    )
    const html = renderer.render()
    expect(html).not.toContain('X')
  })

  it('无 type 的组件返回空字符串', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [{ id: 'c1', index: 'n0', props: {}, children: [] } as any],
      }),
    )
    const html = renderer.render()
    // 不应崩溃，渲染为空
    expect(html).toContain('layout-container')
  })

  it('超过 maxDepth 的组件不渲染', () => {
    // 构造深度超过 10 的嵌套
    let comp: any = makeComponent('text', { text: 'deep' })
    for (let i = 0; i < 12; i++) {
      comp = makeComponent('section', {}, [comp])
    }
    const renderer = new LayoutRenderer(
      makeConfig({ components: [comp] }),
    )
    const html = renderer.render()
    expect(html).not.toContain('deep')
  })

  it('空组件列表不生成组件 HTML', () => {
    const renderer = new LayoutRenderer(makeConfig({ components: [] }))
    const html = renderer.render()
    expect(html).toContain('layout-container')
  })

  it('null 组件被安全跳过', () => {
    const renderer = new LayoutRenderer(
      makeConfig({
        components: [null as any, makeComponent('text', { text: 'ok' })],
      }),
    )
    const html = renderer.render()
    expect(html).toContain('ok')
  })
})

// ============ 便捷函数 ============

describe('renderLayoutToHTML', () => {
  it('返回完整 HTML 字符串', () => {
    const config = makeConfig({
      components: [makeComponent('text', { text: '便捷函数' })],
    })
    const html = renderLayoutToHTML(config, {})
    expect(html).toContain('layout-container')
    expect(html).toContain('便捷函数')
  })

  it('传入上下文', () => {
    const config = makeConfig({
      components: [makeComponent('meta-info', { fields: ['inspection_no'] })],
    })
    const html = renderLayoutToHTML(config, { inspection_no: 'TXT-001' })
    expect(html).toContain('TXT-001')
  })
})

describe('renderLayoutToDocument', () => {
  it('返回完整 HTML 文档', () => {
    const config = makeConfig({
      components: [makeComponent('text', { text: '文档内容' })],
    })
    const doc = renderLayoutToDocument(config, {})
    expect(doc).toContain('<!DOCTYPE html>')
    expect(doc).toContain('<html')
    expect(doc).toContain('</html>')
    expect(doc).toContain('文档内容')
  })

  it('包含 lang 属性', () => {
    const doc = renderLayoutToDocument(makeConfig(), {})
    expect(doc).toContain('lang="zh-CN"')
  })

  it('包含 viewport meta', () => {
    const doc = renderLayoutToDocument(makeConfig(), {})
    expect(doc).toContain('viewport')
  })

  it('包含 style 标签', () => {
    const doc = renderLayoutToDocument(makeConfig(), {})
    expect(doc).toContain('<style>')
    expect(doc).toContain('body{')
  })

  it('包含布局 CSS', () => {
    const config = makeConfig({
      gap: '12px',
      areas: [makeArea({ id: 'main', name: '主区' })],
    })
    const doc = renderLayoutToDocument(config, {})
    expect(doc).toContain('.layout-container')
    expect(doc).toContain('.layout-area[data-area="main"]')
  })
})
