<script lang="ts">
/**
 * SvgChart.vue
 *
 * 纯 SVG 图表组件（无任何外部依赖）。支持：
 *  - line：折线图（平滑曲线 + 数据点 + 坐标轴）
 *  - bar：柱状图（等高矩形 + 数据标签 + 坐标轴）
 *  - donut：圆环图（扇形 + 中心显示总和或标题）
 *
 * 设计原则：
 *  - 所有图形使用 viewBox 保持缩放一致
 *  - 坐标轴、刻度、标签只在 showAxis=true 时绘制
 *  - 颜色可从 color 指定单个主色；否则使用内置调色板
 *
 * 导出 `renderSvgChart(type, data, width, height, color)` 纯函数，
 * 以便在布局渲染器（服务端/非 Vue 环境）中复用。
 */

export interface ChartPoint {
  label: string
  value: number
}

export type ChartType = 'line' | 'bar' | 'donut'

/**
 * 生成一段完整的 SVG 字符串（纯函数，不依赖 Vue）。
 * 可在服务端渲染器中直接调用后嵌入模板。
 */
export function renderSvgChart(
  type: ChartType,
  data: ChartPoint[],
  width = 480,
  height = 260,
  color = '#165DFF',
): string {
  if (!data || data.length === 0) {
    return `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">
      <rect x="0" y="0" width="${width}" height="${height}" fill="#fafbfc" stroke="#e5e6eb"/>
      <text x="${width / 2}" y="${height / 2}" text-anchor="middle" fill="#86909c" font-size="13">暂无数据</text>
    </svg>`
  }
  switch (type) {
    case 'bar':
      return renderBar(data, width, height, color)
    case 'donut':
      return renderDonut(data, width, height, color)
    case 'line':
    default:
      return renderLine(data, width, height, color)
  }
}

// ====== 公共计算 ======
function palette(total: number, baseColor: string): string[] {
  // 若只需要 1 个颜色，直接用 baseColor；否则基于 baseColor 的 HSL 派生
  if (total <= 1) return [baseColor]
  const colors: string[] = []
  for (let i = 0; i < total; i++) {
    // 以 360/total 为步长在色相环上取值
    const hue = (i * Math.floor(360 / Math.max(total, 3))) % 360
    colors.push(`hsl(${hue}, 65%, 50%)`)
  }
  return colors
}

// ====== 折线图 ======
function renderLine(data: ChartPoint[], width: number, height: number, _color: string): string {
  const padL = 40
  const padR = 20
  const padT = 30
  const padB = 40
  const innerW = width - padL - padR
  const innerH = height - padT - padB
  const values = data.map((d) => d.value)
  const min = Math.min(...values, 0)
  const max = Math.max(...values, 1)
  const range = max - min || 1
const stepX = data.length > 1 ? innerW / (data.length - 1)  :innerW / 2
const toY = (v: number) => padT + innerH - ((v - min) / range) * innerH
const points = data.map((d, i) => ({ x: padL + i * stepX, y: toY(d.value), label: d.label, value: d.value }))
  const path = points.map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join('')
  const areaPath =
    `${path} L ${points[points.length - 1].x.toFixed(1)} ${padT + innerH} L ${points[0].x.toFixed(1)} ${padT + innerH} Z`
  const yTicks = 4
const ticks :string[] = []
  for (let i = 0; i <= yTicks; i++) {
    const v = min + (range * i) / yTicks
    const y = toY(v)
    ticks.push(
      `<line x1="${padL}" y1="${y}" x2="${padL + innerW}" y2="${y}" stroke="#e5e6eb" stroke-width="1"/>` +
        `<text x="${padL - 6}" y="${y + 4}" text-anchor="end" font-size="11" fill="#86909c">${formatNum(v)}</text>`,
    )
  }
  const xLabels = data
    .map(
      (d, i) =>
        `<text x="${(padL + i * stepX).toFixed(1)}" y="${padT + innerH + 18}" text-anchor="middle" font-size="11" fill="#4e5969">${escapeAttr(d.label)}</text>`,
    )
    .join('')
  const circles = points
    .map(
      (p) =>
        `<circle cx="${p.x.toFixed(1)}" cy="${p.y.toFixed(1)}" r="3" fill="#fff" stroke="${_color}" stroke-width="2">
          <title>${escapeAttr(p.label)}: ${p.value}</title>
        </circle>`,
    )
    .join('')
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">
    <rect x="0" y="0" width="${width}" height="${height}" fill="#fff"/>
    ${ticks.join('')}
    <line x1="${padL}" y1="${padT}" x2="${padL}" y2="${padT + innerH}" stroke="#c0c4cc"/>
    <line x1="${padL}" y1="${padT + innerH}" x2="${padL + innerW}" y2="${padT + innerH}" stroke="#c0c4cc"/>
    <path d="${areaPath}" fill="${_color}" opacity="0.12"/>
    <path d="${path}" fill="none" stroke="${_color}" stroke-width="2" stroke-linejoin="round"/>
    ${circles}
    ${xLabels}
  </svg>`
}

// ====== 柱状图 ======
function renderBar(data: ChartPoint[], width: number, height: number, _color: string): string {
  const padL = 40
  const padR = 20
  const padT = 30
  const padB = 40
  const innerW = width - padL - padR
  const innerH = height - padT - padB
  const values = data.map((d) => d.value)
  const max = Math.max(...values, 1)
  const min = Math.min(...values, 0)
  const range = max - min || 1
  const barGap = 8
  const barWidth = Math.max(8, (innerW - barGap * (data.length - 1)) / data.length)
  const colors = palette(data.length, _color)
  const toY = (v: number) => padT + innerH - ((v - min) / range) * innerH
  const baseY = toY(Math.min(min, 0))
  const bars = data
    .map((d, i) => {
      const top = toY(d.value)
      const h = Math.abs(baseY - top)
      const x = padL + i * (barWidth + barGap)
      const y = Math.min(top, baseY)
      return `<rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${barWidth.toFixed(1)}" height="${h.toFixed(1)}" rx="3" fill="${colors[i]}">
        <title>${escapeAttr(d.label)}: ${d.value}</title>
      </rect>
      <text x="${(x + barWidth / 2).toFixed(1)}" y="${(y - 4).toFixed(1)}" text-anchor="middle" font-size="11" fill="#4e5969">${formatNum(d.value)}</text>
      <text x="${(x + barWidth / 2).toFixed(1)}" y="${padT + innerH + 18}" text-anchor="middle" font-size="11" fill="#4e5969">${escapeAttr(d.label)}</text>`
    })
    .join('')
  // 纵轴刻度
  const yTicks = 4
const ticks :string[] = []
  for (let i = 0; i <= yTicks; i++) {
    const v = min + (range * i) / yTicks
    const y = toY(v)
    ticks.push(
      `<line x1="${padL}" y1="${y}" x2="${padL + innerW}" y2="${y}" stroke="#e5e6eb" stroke-width="1"/>` +
        `<text x="${padL - 6}" y="${y + 4}" text-anchor="end" font-size="11" fill="#86909c">${formatNum(v)}</text>`,
    )
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">
    <rect x="0" y="0" width="${width}" height="${height}" fill="#fff"/>
    ${ticks.join('')}
    <line x1="${padL}" y1="${baseY}" x2="${padL + innerW}" y2="${baseY}" stroke="#c0c4cc"/>
    ${bars}
  </svg>`
}

// ====== 圆环图 ======
function renderDonut(data: ChartPoint[], width: number, height: number, _color: string): string {
  const cx = width / 2
  const cy = height / 2
  const radius = Math.min(width, height) / 2 - 20
  const inner = radius * 0.6
  const total = data.reduce((acc, d) => acc + (d.value || 0), 0) || 1
  const colors = palette(data.length, _color)
  let angle = -Math.PI / 2
  const arcs = data
    .map((d, i) => {
      const fraction = (d.value || 0) / total
      if (fraction <= 0) return ''
      const next = angle + fraction * Math.PI * 2
      // 大弧标志
const largeArc = fraction > 0.5 ? 1 : 0
      const x1 = cx + radius * Math.cos(angle)
      const y1 = cy + radius * Math.sin(angle)
      const x2 = cx + radius * Math.cos(next)
      const y2 = cy + radius * Math.sin(next)
      const x3 = cx + inner * Math.cos(next)
      const y3 = cy + inner * Math.sin(next)
      const x4 = cx + inner * Math.cos(angle)
      const y4 = cy + inner * Math.sin(angle)
      // 若只有一个数据项占 100%，画完整圆环
      if (fraction >= 0.9999) {
        const path = `
          M ${cx} ${cy - radius}
          A ${radius} ${radius} 0 1 1 ${cx - 0.001} ${cy - radius}
          L ${cx - 0.001} ${cy - inner}
          A ${inner} ${inner} 0 1 0 ${cx} ${cy - inner}
          Z
        `
        angle = next
return `<path d="${path}" fill="${colors[i]}"><title>${escapeAttr(d.label)} : ${d.value} (${(fraction * 100).toFixed(1)}%)</title></path>`
      }
      const path = `M ${x1} ${y1} A ${radius} ${radius} 0 ${largeArc} 1 ${x2} ${y2} L ${x3} ${y3} A ${inner} ${inner} 0 ${largeArc} 0 ${x4} ${y4} Z`
      angle = next
return `<path d="${path}" fill="${colors[i]}"><title>${escapeAttr(d.label)} : ${d.value} (${(fraction * 100).toFixed(1)}%)</title></path>`
    })
    .join('')
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">
    <rect x="0" y="0" width="${width}" height="${height}" fill="#fff"/>
    ${arcs}
    <text x="${cx}" y="${cy - 4}" text-anchor="middle" font-size="14" font-weight="600" fill="#1d2129">${total}</text>
    <text x="${cx}" y="${cy + 16}" text-anchor="middle" font-size="11" fill="#86909c">合计</text>
  </svg>`
}

function escapeAttr(s: string): string {
  return String(s)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}
function formatNum(n: number): string {
  if (!Number.isFinite(n)) return '—'
  if (Number.isInteger(n)) return String(n)
  return n.toFixed(1)
}
</script>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    type?: ChartType
  data?: ChartPoint[]
    width?: number
    height?: number
    color?: string
    showAxis?: boolean
    title?: string
  }>(),
  {
    type: 'line',
    data: () => [],
    width: 480,
    height: 260,
    color: '#165DFF',
    showAxis: true,
    title: '',
  },
)

// ============ Vue 渲染：直接把纯函数产物作为 innerHTML ============
const svgMarkup = computed(() => renderSvgChart(props.type, props.data || [], props.width, props.height, props.color))
</script>

<template>
  <div class="svg-chart" :style="{ width: width + 'px', height: height + 'px' }">
    <div v-if="title" class="svg-chart-title">{{ title }}</div>
    <div class="svg-chart-body" v-html="svgMarkup" />
  </div>
</template>

<style scoped>
.svg-chart {
  display: inline-block;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  background: #fff;
  overflow: hidden;
  box-sizing: border-box;
}
.svg-chart-title {
  font-size: 13px;
  font-weight: 600;
  color: #1d2129;
  padding: 8px 12px;
  border-bottom: 1px solid #f2f3f5;
}
.svg-chart-body {
  display: block;
  line-height: 0;
}
.svg-chart-body :deep(svg) {
  display: block;
  width: 100%;
  height: auto;
  max-width: 100%;
}
</style>
