/**
 * layout/templates.ts
 *
 * 布局模板预设系统
 * 提供30+种预定义布局模板，支持一键应用
 */

import type { LayoutTemplate, LayoutTemplateType } from './types'

// ============ 基础布局 ============

const headerMainFooter: LayoutTemplate = {
  type: 'header-main-footer',
  name: '上中下布局',
  description: '经典的 Header + Main + Footer 三行布局，适用于标准报告',
  icon: '⬆⬜⬇',
  category: 'basic',
  direction: 'column',
  areas: [
    {
      id: 'header',
      name: '页眉区',
      height: { strategy: 'fixed', value: '80px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px 24px',
    },
    {
      id: 'main',
      name: '内容区',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
    {
      id: 'footer',
      name: '页脚区',
      height: { strategy: 'fixed', value: '50px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '12px 24px',
    },
  ],
  gridTemplateRows: 'auto 1fr auto',
  gap: '0',
  background: '#ffffff',
}

const sidebarMain: LayoutTemplate = {
  type: 'sidebar-main',
  name: '左中右布局(左栏)',
  description: '左侧边栏 + 主内容区，适用于导航+内容场景',
  icon: '⬛⬜',
  category: 'basic',
  direction: 'row',
  areas: [
    {
      id: 'sidebar',
      name: '侧边栏',
      width: { strategy: 'fixed', value: '260px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
      overflow: 'auto',
    },
    {
      id: 'main',
      name: '主内容区',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '260px 1fr',
  gap: '0',
  background: '#ffffff',
}

const mainSidebar: LayoutTemplate = {
  type: 'main-sidebar',
  name: '左中右布局(右栏)',
  description: '主内容区 + 右侧边栏，适用于内容+辅助信息场景',
  icon: '⬜⬛',
  category: 'basic',
  direction: 'row',
  areas: [
    {
      id: 'main',
      name: '主内容区',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
    {
      id: 'sidebar',
      name: '侧边栏',
      width: { strategy: 'fixed', value: '260px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '1fr 260px',
  gap: '0',
  background: '#ffffff',
}

const sidebarMainSidebar: LayoutTemplate = {
  type: 'sidebar-main-sidebar',
  name: '左中右布局(双侧)',
  description: '双侧边栏 + 主内容区，适用于复杂数据展示',
  icon: '⬛⬜⬛',
  category: 'basic',
  direction: 'row',
  areas: [
    {
      id: 'left-sidebar',
      name: '左侧边栏',
      width: { strategy: 'fixed', value: '220px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
      overflow: 'auto',
    },
    {
      id: 'main',
      name: '主内容区',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
    {
      id: 'right-sidebar',
      name: '右侧边栏',
      width: { strategy: 'fixed', value: '220px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '220px 1fr 220px',
  gap: '0',
  background: '#ffffff',
}

const headerSidebarMain: LayoutTemplate = {
  type: 'header-sidebar-main',
  name: '上-左右布局',
  description: '顶部导航 + 左侧边栏 + 主内容区，经典管理后台布局',
  icon: '⬆\n⬛⬜',
  category: 'basic',
  direction: 'grid',
  areas: [
    {
      id: 'header',
      name: '顶部导航',
      gridArea: 'header',
      height: { strategy: 'fixed', value: '64px' },
      background: '#165DFF',
      color: '#ffffff',
      padding: '0 24px',
    },
    {
      id: 'sidebar',
      name: '侧边栏',
      gridArea: 'sidebar',
      width: { strategy: 'fixed', value: '240px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
      overflow: 'auto',
    },
    {
      id: 'main',
      name: '主内容区',
      gridArea: 'main',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '240px 1fr',
  gridTemplateRows: '64px 1fr',
  gridTemplateAreas: '"header header" "sidebar main"',
  gap: '0',
  background: '#ffffff',
}

const headerMainSidebar: LayoutTemplate = {
  type: 'header-main-sidebar',
  name: '上-左右布局(右栏)',
  description: '顶部导航 + 主内容区 + 右侧边栏',
  icon: '⬆\n⬜⬛',
  category: 'basic',
  direction: 'grid',
  areas: [
    {
      id: 'header',
      name: '顶部导航',
      gridArea: 'header',
      height: { strategy: 'fixed', value: '64px' },
      background: '#165DFF',
      color: '#ffffff',
      padding: '0 24px',
    },
    {
      id: 'main',
      name: '主内容区',
      gridArea: 'main',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
    {
      id: 'sidebar',
      name: '侧边栏',
      gridArea: 'sidebar',
      width: { strategy: 'fixed', value: '240px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '1fr 240px',
  gridTemplateRows: '64px 1fr',
  gridTemplateAreas: '"header header" "main sidebar"',
  gap: '0',
  background: '#ffffff',
}

// ============ 按比例拆分布局 ============

const split1_2: LayoutTemplate = {
  type: 'split-1-2',
  name: '1:2 比例拆分',
  description: '左侧占1/3，右侧占2/3，适用于图文混排',
  icon: '▏▋',
  category: 'split',
  direction: 'row',
  areas: [
    {
      id: 'left',
      name: '左侧区',
      flex: '1',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
    {
      id: 'right',
      name: '右侧区',
      flex: '2',
      background: '#f7f8fa',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '1fr 2fr',
  gap: '16px',
  padding: '16px',
  background: '#ffffff',
}

const split1_3: LayoutTemplate = {
  type: 'split-1-3',
  name: '1:3 比例拆分',
  description: '左侧占1/4，右侧占3/4，适用于侧边信息+主内容',
  icon: '▏▊',
  category: 'split',
  direction: 'row',
  areas: [
    {
      id: 'left',
      name: '左侧区',
      flex: '1',
      background: '#f7f8fa',
      padding: '20px',
      overflow: 'auto',
    },
    {
      id: 'right',
      name: '右侧区',
      flex: '3',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '1fr 3fr',
  gap: '16px',
  padding: '16px',
  background: '#ffffff',
}

const split2_3: LayoutTemplate = {
  type: 'split-2-3',
  name: '2:3 比例拆分',
  description: '左右比例2:3，平衡的信息展示',
  icon: '▌▊',
  category: 'split',
  direction: 'row',
  areas: [
    {
      id: 'left',
      name: '左侧区',
      flex: '2',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
    {
      id: 'right',
      name: '右侧区',
      flex: '3',
      background: '#f7f8fa',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '2fr 3fr',
  gap: '16px',
  padding: '16px',
  background: '#ffffff',
}

const splitGolden: LayoutTemplate = {
  type: 'split-golden',
  name: '黄金比例拆分',
  description: '基于黄金比例(1:1.618)的美学布局',
  icon: '◬',
  category: 'split',
  direction: 'row',
  areas: [
    {
      id: 'left',
      name: '左侧区',
      width: { strategy: 'percentage', value: '38.2%'},
      background: '#f7f8fa',
      padding: '20px',
      overflow: 'auto',
    },
    {
      id: 'right',
      name: '右侧区',
      flex: '1',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '38.2% 61.8%',
  gap: '16px',
  padding: '16px',
  background: '#ffffff',
}

const splitEqual2: LayoutTemplate = {
  type: 'split-equal-2',
  name: '两等分',
  description: '左右均等分配，适用于对比展示',
  icon: '◫',
  category: 'split',
  direction: 'row',
  areas: [
    {
      id: 'left',
      name: '左侧区',
      flex: '1',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
    {
      id: 'right',
      name: '右侧区',
      flex: '1',
      background: '#f7f8fa',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '1fr 1fr',
  gap: '16px',
  padding: '16px',
  background: '#ffffff',
}

const splitEqual3: LayoutTemplate = {
  type: 'split-equal-3',
  name: '三等分',
  description: '三列均等分配，适用于并列信息',
  icon: '▕▕▕',
  category: 'split',
  direction: 'row',
  areas: [
    {
      id: 'col1',
      name: '第一列',
      flex: '1',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
    {
      id: 'col2',
      name: '第二列',
      flex: '1',
      background: '#f7f8fa',
      padding: '20px',
      overflow: 'auto',
    },
    {
      id: 'col3',
      name: '第三列',
      flex: '1',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '1fr 1fr 1fr',
  gap: '16px',
  padding: '16px',
  background: '#ffffff',
}

const splitEqual4: LayoutTemplate = {
  type: 'split-equal-4',
  name: '四等分',
  description: '四列均等分配，适用于多维度数据',
  icon: '▕▕▕▕',
  category: 'split',
  direction: 'row',
  areas: [
    {
      id: 'col1',
      name: '第一列',
      flex: '1',
      background: '#ffffff',
      padding: '16px',
      overflow: 'auto',
    },
    {
      id: 'col2',
      name: '第二列',
      flex: '1',
      background: '#f7f8fa',
      padding: '16px',
      overflow: 'auto',
    },
    {
      id: 'col3',
      name: '第三列',
      flex: '1',
      background: '#ffffff',
      padding: '16px',
      overflow: 'auto',
    },
    {
      id: 'col4',
      name: '第四列',
      flex: '1',
      background: '#f7f8fa',
      padding: '16px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '1fr 1fr 1fr 1fr',
  gap: '12px',
  padding: '16px',
  background: '#ffffff',
}

// ============ 网格布局 ============

const grid2x2: LayoutTemplate = {
  type: 'grid-2x2',
  name: '2x2 网格',
  description: '两行两列网格布局，适用于仪表盘',
  icon: '⊞',
  category: 'grid',
  direction: 'grid',
  areas: [
    {
      id: 'cell-1',
      name: '左上',
      gridArea: 'cell1',
      background: '#ffffff',
      padding: '20px',
      border: '1px solid #e5e6eb',
      borderRadius: '8px',
    },
    {
      id: 'cell-2',
      name: '右上',
      gridArea: 'cell2',
      background: '#ffffff',
      padding: '20px',
      border: '1px solid #e5e6eb',
      borderRadius: '8px',
    },
    {
      id: 'cell-3',
      name: '左下',
      gridArea: 'cell3',
      background: '#ffffff',
      padding: '20px',
      border: '1px solid #e5e6eb',
      borderRadius: '8px',
    },
    {
      id: 'cell-4',
      name: '右下',
      gridArea: 'cell4',
      background: '#ffffff',
      padding: '20px',
      border: '1px solid #e5e6eb',
      borderRadius: '8px',
    },
  ],
  gridTemplateColumns: '1fr 1fr',
  gridTemplateRows: '1fr 1fr',
  gridTemplateAreas: '"cell1 cell2" "cell3 cell4"',
  gap: '16px',
  padding: '16px',
  background: '#f7f8fa',
}

const grid3x2: LayoutTemplate = {
  type: 'grid-3x2',
  name: '3x2 网格',
  description: '三列两行网格，适用于多卡片展示',
  icon: '⊞⊞',
  category: 'grid',
  direction: 'grid',
  areas: [
    { id: 'c1', name: '卡片1', gridArea: 'c1', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'c2', name: '卡片2', gridArea: 'c2', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'c3', name: '卡片3', gridArea: 'c3', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'c4', name: '卡片4', gridArea: 'c4', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'c5', name: '卡片5', gridArea: 'c5', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'c6', name: '卡片6', gridArea: 'c6', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
  ],
  gridTemplateColumns: '1fr 1fr 1fr',
  gridTemplateRows: '1fr 1fr',
  gridTemplateAreas: '"c1 c2 c3" "c4 c5 c6"',
  gap: '16px',
  padding: '16px',
  background: '#f7f8fa',
}

const grid4x2: LayoutTemplate = {
  type: 'grid-4x2',
  name: '4x2 网格',
  description: '四列两行网格，适用于KPI仪表盘',
  icon: '⊞⊞⊞',
  category: 'grid',
  direction: 'grid',
  areas: [
    { id: 'k1', name: '指标1', gridArea: 'k1', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'k2', name: '指标2', gridArea: 'k2', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'k3', name: '指标3', gridArea: 'k3', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'k4', name: '指标4', gridArea: 'k4', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'k5', name: '指标5', gridArea: 'k5', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'k6', name: '指标6', gridArea: 'k6', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'k7', name: '指标7', gridArea: 'k7', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'k8', name: '指标8', gridArea: 'k8', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
  ],
  gridTemplateColumns: '1fr 1fr 1fr 1fr',
  gridTemplateRows: '1fr 1fr',
  gridTemplateAreas: '"k1 k2 k3 k4" "k5 k6 k7 k8"',
  gap: '12px',
  padding: '16px',
  background: '#f7f8fa',
}

// ============ 标签页布局 ============

const tabsHorizontal: LayoutTemplate = {
  type: 'tabs-horizontal',
  name: '水平标签页',
  description: '顶部标签页切换，适用于分类内容',
  icon: '▤',
  category: 'tabs',
  direction: 'tabs',
  areas: [
    {
      id: 'tab-content',
      name: '标签内容区',
      flex: '1',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gap: '0',
  padding: '16px',
  background: '#ffffff',
}

const tabsVertical: LayoutTemplate = {
  type: 'tabs-vertical',
  name: '垂直标签页',
  description: '左侧标签页切换，适用于多步骤表单',
  icon: '▥',
  category: 'tabs',
  direction: 'tabs',
  areas: [
    {
      id: 'tab-nav',
      name: '标签导航',
      width: { strategy: 'fixed', value: '180px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
    },
    {
      id: 'tab-content',
      name: '标签内容区',
      flex: '1',
      background: '#ffffff',
      padding: '20px',
      overflow: 'auto',
    },
  ],
  gridTemplateColumns: '180px 1fr',
  gap: '0',
  padding: '0',
  background: '#ffffff',
}

// ============ 自由布局 ============

const absoluteFree: LayoutTemplate = {
  type: 'absolute-free',
  name: '绝对定位自由布局',
  description: '完全自由的绝对定位布局，适用于海报、证书',
  icon: '◈',
  category: 'free',
  direction: 'absolute',
  areas: [
    {
      id: 'canvas',
      name: '画布',
      position: 'relative',
      width: { strategy: 'fixed', value: '100%'},
      height: { strategy: 'fixed', value: '600px' },
      background: '#ffffff',
      border: '1px dashed #c0c4cc',
      overflow: 'hidden',
    },
  ],
  gap: '0',
  padding: '16px',
  background: '#f7f8fa',
}

// ============ 特殊布局 ============

const holyGrail: LayoutTemplate = {
  type: 'holy-grail',
  name: '圣杯布局',
  description: '经典圣杯布局：头+左中右+脚，中间自适应',
  icon: '⛪',
  category: 'basic',
  direction: 'grid',
  areas: [
    {
      id: 'header',
      name: '页眉',
      gridArea: 'header',
      height: { strategy: 'fixed', value: '60px' },
      background: '#165DFF',
      color: '#ffffff',
      padding: '0 24px',
    },
    {
      id: 'left',
      name: '左侧栏',
      gridArea: 'left',
      width: { strategy: 'fixed', value: '200px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
    },
    {
      id: 'main',
      name: '主内容',
      gridArea: 'main',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
    {
      id: 'right',
      name: '右侧栏',
      gridArea: 'right',
      width: { strategy: 'fixed', value: '200px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '16px',
    },
    {
      id: 'footer',
      name: '页脚',
      gridArea: 'footer',
      height: { strategy: 'fixed', value: '50px' },
      background: '#f7f8fa',
      border: '1px solid #e5e6eb',
      padding: '12px 24px',
    },
  ],
  gridTemplateColumns: '200px 1fr 200px',
  gridTemplateRows: '60px 1fr 50px',
  gridTemplateAreas: '"header header header" "left main right" "footer footer footer"',
  gap: '0',
  background: '#ffffff',
}

const fShaped: LayoutTemplate = {
  type: 'f-shaped',
  name: 'F型布局',
  description: '模拟用户阅读热区的F型布局，适用于文档报告',
  icon: 'F',
  category: 'report',
  direction: 'column',
  areas: [
    {
      id: 'header',
      name: '标题区',
      height: { strategy: 'fixed', value: '100px' },
      background: '#ffffff',
      padding: '24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'summary',
      name: '摘要区',
      height: { strategy: 'fixed', value: '80px' },
      background: '#f7f8fa',
      padding: '16px 24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'content',
      name: '内容区',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
  ],
  gridTemplateRows: 'auto auto 1fr',
  gap: '0',
  background: '#ffffff',
}

const tShaped: LayoutTemplate = {
  type: 't-shaped',
  name: 'T型布局',
  description: '顶部标题+下方内容，适用于学术报告',
  icon: 'T',
  category: 'report',
  direction: 'column',
  areas: [
    {
      id: 'header',
      name: '标题区',
      height: { strategy: 'fixed', value: '120px' },
      background: '#ffffff',
      padding: '24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'main',
      name: '主内容',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
  ],
  gridTemplateRows: 'auto 1fr',
  gap: '0',
  background: '#ffffff',
}

// ============ 报告专用布局 ============

const reportStandard: LayoutTemplate = {
  type: 'report-standard',
  name: '标准报告布局',
  description: '标准质量检验报告布局：页眉+元信息+数据+签章+页脚',
  icon: '📄',
  category: 'report',
  direction: 'column',
  areas: [
    {
      id: 'header',
      name: '报告页眉',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#ffffff',
      padding: '24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'meta',
      name: '元信息区',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#f7f8fa',
      padding: '16px 24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'content',
      name: '检验内容',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
    {
      id: 'signature',
      name: '签章区',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#ffffff',
      padding: '24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'footer',
      name: '页脚',
      height: { strategy: 'fixed', value: '40px' },
      background: '#f7f8fa',
      padding: '8px 24px',
      border: '1px solid #e5e6eb',
    },
  ],
  gridTemplateRows: 'auto auto 1fr auto auto',
  gap: '0',
  background: '#ffffff',
}

const reportCompact: LayoutTemplate = {
  type: 'report-compact',
  name: '紧凑报告布局',
  description: '紧凑版报告，减少留白，适用于数据密集场景',
  icon: '📋',
  category: 'report',
  direction: 'column',
  areas: [
    {
      id: 'header',
      name: '页眉',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#ffffff',
      padding: '12px 16px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'content',
      name: '内容',
      flex: '1',
      background: '#ffffff',
      padding: '16px',
      overflow: 'auto',
    },
    {
      id: 'footer',
      name: '页脚',
      height: { strategy: 'fixed', value: '32px' },
      background: '#f7f8fa',
      padding: '6px 16px',
      border: '1px solid #e5e6eb',
    },
  ],
  gridTemplateRows: 'auto 1fr auto',
  gap: '8px',
  padding: '8px',
  background: '#ffffff',
}

const reportDetailed: LayoutTemplate = {
  type: 'report-detailed',
  name: '详细报告布局',
  description: '详细版报告，含多分区、标签页、图表区',
  icon: '📑',
  category: 'report',
  direction: 'column',
  areas: [
    {
      id: 'header',
      name: '报告页眉',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#ffffff',
      padding: '24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'overview',
      name: '概览区',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#f7f8fa',
      padding: '16px 24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'tabs',
      name: '标签内容',
      flex: '1',
      background: '#ffffff',
      padding: '24px',
      overflow: 'auto',
    },
    {
      id: 'charts',
      name: '图表区',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#ffffff',
      padding: '24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'signature',
      name: '签章区',
      height: { strategy: 'fixed', value: 'auto' },
      background: '#ffffff',
      padding: '24px',
      border: '1px solid #e5e6eb',
    },
    {
      id: 'footer',
      name: '页脚',
      height: { strategy: 'fixed', value: '40px' },
      background: '#f7f8fa',
      padding: '8px 24px',
      border: '1px solid #e5e6eb',
    },
  ],
  gridTemplateRows: 'auto auto 1fr auto auto auto',
  gap: '0',
  background: '#ffffff',
}

// ============ 仪表盘布局 ============

const dashboard: LayoutTemplate = {
  type: 'dashboard',
  name: '仪表盘布局',
  description: '多卡片仪表盘，含KPI、图表、趋势',
  icon: '📊',
  category: 'dashboard',
  direction: 'grid',
  areas: [
    { id: 'kpi1', name: 'KPI-1', gridArea: 'kpi1', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'kpi2', name: 'KPI-2', gridArea: 'kpi2', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'kpi3', name: 'KPI-3', gridArea: 'kpi3', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'kpi4', name: 'KPI-4', gridArea: 'kpi4', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'chart1', name: '图表-1', gridArea: 'chart1', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'chart2', name: '图表-2', gridArea: 'chart2', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'table', name: '数据表', gridArea: 'table', background: '#ffffff', padding: '16px', border: '1px solid #e5e6eb', borderRadius: '8px' },
  ],
  gridTemplateColumns: '1fr 1fr 1fr 1fr',
  gridTemplateRows: 'auto auto 1fr',
  gridTemplateAreas: '"kpi1 kpi2 kpi3 kpi4" "chart1 chart1 chart2 chart2" "table table table table"',
  gap: '16px',
  padding: '16px',
  background: '#f7f8fa',
}

const cardGrid: LayoutTemplate = {
  type: 'card-grid',
  name: '卡片网格',
  description: '响应式卡片网格，自动换行',
  icon: '🃏',
  category: 'grid',
  direction: 'grid',
  areas: [
    { id: 'card1', name: '卡片1', gridArea: 'card1', background: '#ffffff', padding: '20px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'card2', name: '卡片2', gridArea: 'card2', background: '#ffffff', padding: '20px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'card3', name: '卡片3', gridArea: 'card3', background: '#ffffff', padding: '20px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'card4', name: '卡片4', gridArea: 'card4', background: '#ffffff', padding: '20px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'card5', name: '卡片5', gridArea: 'card5', background: '#ffffff', padding: '20px', border: '1px solid #e5e6eb', borderRadius: '8px' },
    { id: 'card6', name: '卡片6', gridArea: 'card6', background: '#ffffff', padding: '20px', border: '1px solid #e5e6eb', borderRadius: '8px' },
  ],
  gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
  gridTemplateRows: 'auto',
  gap: '16px',
  padding: '16px',
  background: '#f7f8fa',
}

// ============ 模板注册表 ============

export const LAYOUT_TEMPLATES: LayoutTemplate[] = [
  // 基础布局
  headerMainFooter,
  sidebarMain,
  mainSidebar,
  sidebarMainSidebar,
  headerSidebarMain,
  headerMainSidebar,
  holyGrail,
  // 比例拆分
  split1_2,
  split1_3,
  split2_3,
  splitGolden,
  splitEqual2,
  splitEqual3,
  splitEqual4,
  // 网格
  grid2x2,
  grid3x2,
  grid4x2,
  cardGrid,
  // 标签页
  tabsHorizontal,
  tabsVertical,
  // 自由
  absoluteFree,
  // 特殊
  fShaped,
  tShaped,
  // 报告
  reportStandard,
  reportCompact,
  reportDetailed,
  // 仪表盘
  dashboard,
]

// ============ 模板查询 ============

export function getTemplateByType(type: LayoutTemplateType): LayoutTemplate | undefined {
  return LAYOUT_TEMPLATES.find((t) => t.type === type)
}

export function getTemplatesByCategory(category: LayoutTemplate['category']): LayoutTemplate[] {
  return LAYOUT_TEMPLATES.filter((t) => t.category === category)
}

export function getAllTemplateCategories(): { key: LayoutTemplate['category']; name: string; icon: string }[] {
  return [
    { key: 'basic', name: '基础布局', icon: '⬜'},
    { key: 'split', name: '比例拆分', icon: '◫'},
    { key: 'grid', name: '网格布局', icon: '⊞'},
    { key: 'tabs', name: '标签页', icon: '▤'},
    { key: 'free', name: '自由布局', icon: '◈'},
    { key: 'report', name: '报告模板', icon: '📄'},
    { key: 'dashboard', name: '仪表盘', icon: '📊'},
  ]
}

// ============ 模板应用 ============

export function applyTemplate(type: LayoutTemplateType): LayoutTemplate {
  const template = getTemplateByType(type)
  if (!template) {
    throw new Error(`未知布局模板: ${type}`)
  }
  // 返回深拷贝，避免修改原始模板
  return JSON.parse(JSON.stringify(template))
}

// ============ 响应式断点预设 ============

export const DEFAULT_BREAKPOINTS = [
  {
    name: 'mobile',
    maxWidth: 576,
    columns: 1,
    gap: '8px',
    padding: '8px',
    fontSize: '14px',
  },
  {
    name: 'tablet',
    minWidth: 577,
    maxWidth: 1024,
    columns: 2,
    gap: '12px',
    padding: '16px',
    fontSize: '14px',
  },
  {
    name: 'desktop',
    minWidth: 1025,
    columns: 4,
    gap: '16px',
    padding: '24px',
    fontSize: '14px',
  },
]

// ============ 布局样式预设 ============

export const LAYOUT_STYLE_PRESETS = [
  {
    id: 'default',
    name: '默认',
    description: '白色背景，简洁边框',
    category: 'container' as const,
    preview: '#ffffff',
    style: {
      background: '#ffffff',
      border: '1px solid #e5e6eb',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'card',
    name: '卡片',
    description: '白色背景，阴影效果',
    category: 'container' as const,
    preview: '#ffffff',
    style: {
      background: '#ffffff',
      border: '1px solid #e5e6eb',
      borderRadius: '8px',
      padding: '16px',
      boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
    },
  },
  {
    id: 'accent',
    name: '强调',
    description: '蓝色左边框，浅蓝背景',
    category: 'container' as const,
    preview: '#e8f3ff',
    style: {
      background: '#e8f3ff',
      border: '1px solid #165DFF',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'warning',
    name: '警示',
    description: '橙色边框，浅橙背景',
    category: 'container' as const,
    preview: '#fff7e8',
    style: {
      background: '#fff7e8',
      border: '1px solid #FF7D00',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'success',
    name: '合格',
    description: '绿色边框，浅绿背景',
    category: 'container' as const,
    preview: '#e8ffea',
    style: {
      background: '#e8ffea',
      border: '1px solid #00B42A',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'danger',
    name: '不合格',
    description: '红色边框，浅红背景',
    category: 'container' as const,
    preview: '#ffece8',
    style: {
      background: '#ffece8',
      border: '1px solid #F53F3F',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'minimal',
    name: '极简',
    description: '无边框，灰色背景',
    category: 'container' as const,
    preview: '#f7f8fa',
    style: {
      background: '#f7f8fa',
      borderRadius: '4px',
      padding: '12px',
    },
  },
  {
    id: 'highlight',
    name: '高亮',
    description: '蓝色背景，白色文字',
    category: 'container' as const,
    preview: '#165DFF',
    style: {
      background: '#165DFF',
      color: '#ffffff',
      borderRadius: '8px',
      padding: '16px',
      fontWeight: '500',
    },
  },
]
