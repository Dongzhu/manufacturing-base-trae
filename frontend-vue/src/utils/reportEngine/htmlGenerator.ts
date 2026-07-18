import type { ReportContext, StyleConfig, GenerateResult, WebGeneration, ReportTable } from './types'
import { DESIGN_TOKENS, formatValue } from './designSystem'
function sanitizeHtml(html: string): string {
  return html?.replace(/<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>/gi, '')
    .replace(/on\w+\s*=\s*"[^"]*"/gi, '')
    .replace(/on\w+\s*=\s*'[^']*'/gi, '')
    .replace(/javascript:/gi, '')
    .replace(/vbscript:/gi, '')
    .replace(/expression\s*\(/gi, '')
}

function escapeHtml(text: unknown): string {
  const s = text == null ? '': String(text)
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;').replace(/'/g, '&#39;')
}

export function generateWeb2HTML(context: ReportContext, style: StyleConfig): string {
  const fields = Object.entries(context.fields)
    .map(([key, value]) => `
      <tr>
        <td class="field-label">${escapeHtml(key.replace(/_/g, ''))}</td>
        <td class="field-value">${escapeHtml(formatValue(value))}</td>
      </tr>`).join('')

  const tables = (context.tables || []).map(table => renderTableHTML(table, 'web2')).join('')

  const signatures = (context.signatures || []).map(sig => `
    <div class="signature-block">
      <div class="sig-label">${escapeHtml(sig.label)}</div>
      <div class="sig-name">${escapeHtml(sig.name || '_______________')}</div>
      <div class="sig-role">${escapeHtml(sig.role || '')}</div>
      <div class="sig-date">${escapeHtml(sig.date || '')}</div>
    </div>`).join('')

  return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>${escapeHtml(context.title)}</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: ${style.fontFamily};
      color: ${style.textColor};
      background: ${style.backgroundColor};
      line-height: ${DESIGN_TOKENS.font.lineHeights.normal};
      padding: 24px;
      max-width: 900px;
      margin: 0 auto;
    }
    .report-header {
      text-align: center;
      margin-bottom: 32px;
      padding-bottom: 20px;
      border-bottom: 3px solid ${style.primaryColor};
      background: linear-gradient(180deg, rgba(${style.primaryColor},0.05) 0%, transparent 100%);
      padding-top: 8px;
    }
    .report-title {
      font-size: ${style.titleFontSize}px;
      color: ${style.primaryColor};
      font-weight: ${DESIGN_TOKENS.font.weights.extrabold};
      margin-bottom: 12px;
      letter-spacing: 1px;
    }
    .report-meta {
      font-size: ${style.bodyFontSize - 2}px;
      color: ${DESIGN_TOKENS.colors.neutral[400]};
    }
    .section { margin-bottom: 32px; }
    .section-title {
      font-size: ${style.bodyFontSize + 4}px;
      color: ${style.primaryColor};
      margin-bottom: 16px;
      padding-left: 12px;
      border-left: 4px solid ${style.primaryColor};
      font-weight: ${DESIGN_TOKENS.font.weights.bold};
    }
    .info-table { width: 100%; border-collapse: collapse; }
    .info-table td {
      padding: 10px 14px;
      border: 1px solid ${style.borderColor};
    }
    .field-label {
      background: ${DESIGN_TOKENS.colors.neutral[50]};
      font-weight: ${DESIGN_TOKENS.font.weights.semibold};
      width: 35%;
      color: ${DESIGN_TOKENS.colors.neutral[500]};
    }
    .data-table { width: 100%; border-collapse: collapse; margin-bottom: 16px; }
    .data-table th {
      background: ${style.primaryColor};
      color: #fff;
      padding: 12px 14px;
      text-align: left;
      font-size: ${style.bodyFontSize - 1}px;
      font-weight: ${DESIGN_TOKENS.font.weights.semibold};
    }
    .data-table td {
      padding: 10px 14px;
      border: 1px solid ${style.borderColor};
      font-size: ${style.bodyFontSize - 1}px;
    }
    .data-table tr:nth-child(even) td { background: ${DESIGN_TOKENS.colors.neutral[50]}; }
    .signatures {
      display: flex;
      justify-content: space-around;
      margin-top: 48px;
      gap: 24px;
      padding-top: 24px;
      border-top: 1px solid ${style.borderColor};
    }
    .signature-block { text-align: center; min-width: 160px; }
    .sig-label { font-size: ${style.bodyFontSize - 1}px; color: ${DESIGN_TOKENS.colors.neutral[400]}; margin-bottom: 12px; }
    .sig-name { font-size: ${style.bodyFontSize}px; font-weight: ${DESIGN_TOKENS.font.weights.bold}; margin-bottom: 4px; }
    .sig-role { font-size: ${style.bodyFontSize - 2}px; color: ${DESIGN_TOKENS.colors.neutral[400]}; }
    .sig-date { font-size: ${style.bodyFontSize - 2}px; color: ${DESIGN_TOKENS.colors.neutral[400]}; }
    @media print {
      body { padding: 0; max-width: none; }
      @page { margin: 12mm; }
    }
  </style>
</head>
<body>
  <div class="report-header">
    <div class="report-title">${escapeHtml(context.title)}</div>
    <div class="report-meta">
      报告编号: ${escapeHtml(context.reportNo || '-')} | 生成时间: ${escapeHtml(context.generatedAt)} | 生成人: ${escapeHtml(context.generatedBy || '系统')}
    </div>
  </div>
  <div class="section">
    <div class="section-title">基本信息</div>
    <table class="info-table">${fields}</table>
  </div>
  ${tables}
  ${signatures ? `<div class="signatures">${signatures}</div>` : ''}
</body>
</html>`
}

export function generateWeb3HTML(context: ReportContext, style: StyleConfig): string {
  const fields = Object.entries(context.fields)
    .map(([key, value]) => `
        <div class="info-card" style="animation-delay: ${Math.random() * 0.3}s">
          <div class="info-card-label">${escapeHtml(key.replace(/_/g, ''))}</div>
          <div class="info-card-value">${escapeHtml(formatValue(value))}</div>
        </div>`).join('')

  const tables = (context.tables || []).map(table => renderTableHTML(table, 'web3')).join('')

  const signatures = (context.signatures || []).map(sig => `
      <div class="signature-card">
        <div class="sig-label">${escapeHtml(sig.label)}</div>
        <div class="sig-line"></div>
        <div class="sig-name">${escapeHtml(sig.name || '')}</div>
        <div class="sig-meta">${escapeHtml(sig.role || '')} ${sig.date ? '· ' + escapeHtml(sig.date) : ''}</div>
      </div>`).join('')

  return `<!DOCTYPE html>
<html lang="zh-CN" data-theme="light">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>${escapeHtml(context.title)}</title>
  <style>
    :root {
      --primary: ${style.primaryColor};
      --secondary: ${style.secondaryColor};
      --text: ${style.textColor};
      --bg: ${style.backgroundColor};
      --border: ${style.borderColor};
      --font: ${style.fontFamily};
      --title-size: ${style.titleFontSize}px;
      --body-size: ${style.bodyFontSize}px;
      --radius: ${DESIGN_TOKENS.border.radius.lg}px;
      --shadow: ${DESIGN_TOKENS.shadow.md};
      --shadow-hover: ${DESIGN_TOKENS.shadow.lg};
      --transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    }
    [data-theme="dark"] {
      --text: #e5eaf3;
      --bg: #101418;
      --border: #2a323d;
      --shadow: 0 4px 24px rgba(0,0,0,0.3);
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: var(--font);
      color: var(--text);
      background: var(--bg);
      line-height: ${DESIGN_TOKENS.font.lineHeights.normal};
      padding: 32px 24px;
      transition: var(--transition);
    }
    .report-container { max-width: 1000px; margin: 0 auto; }
    .report-header {
      text-align: center;
      margin-bottom: 48px;
      position: relative;
    }
    .report-header::after {
      content: '';
      position: absolute;
      bottom: -16px;
      left: 50%;
      transform: translateX(-50%);
      width: 100px;
      height: 4px;
      background: linear-gradient(90deg, transparent, var(--primary), transparent);
      border-radius: 2px;
    }
    .report-title {
      font-size: var(--title-size);
      color: var(--primary);
      font-weight: ${DESIGN_TOKENS.font.weights.extrabold};
      letter-spacing: -0.5px;
      margin-bottom: 12px;
    }
    .report-meta {
      font-size: calc(var(--body-size) - 2px);
      opacity: 0.6;
      display: flex;
      justify-content: center;
      gap: 20px;
      flex-wrap: wrap;
    }
    .theme-toggle {
      position: fixed;
      top: 20px;
      right: 20px;
      width: 44px;
      height: 44px;
      border-radius: 50%;
      border: 2px solid var(--border);
      background: var(--bg);
      color: var(--text);
      cursor: pointer;
      font-size: 20px;
      display: flex;
      align-items: center;
      justify-content: center;
      transition: var(--transition);
      box-shadow: var(--shadow);
      z-index: 100;
    }
    .theme-toggle:hover { transform: scale(1.1); box-shadow: var(--shadow-hover); }
    .section { margin-bottom: 48px; animation: fadeInUp 0.5s ease-out; }
    .section-title {
      font-size: calc(var(--body-size) + 4px);
      color: var(--primary);
      margin-bottom: 24px;
      font-weight: ${DESIGN_TOKENS.font.weights.bold};
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .section-title::before {
      content: '';
      width: 6px;
      height: 24px;
      background: linear-gradient(180deg, var(--primary), var(--secondary));
      border-radius: 3px;
    }
    .info-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
      gap: 16px;
    }
    .info-card {
      background: var(--bg);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 20px;
      box-shadow: var(--shadow);
      transition: var(--transition);
      animation: fadeInUp 0.4s ease-out backwards;
    }
    .info-card:hover {
      transform: translateY(-2px);
      box-shadow: var(--shadow-hover);
      border-color: var(--primary);
    }
    .info-card-label {
      font-size: calc(var(--body-size) - 2px);
      opacity: 0.6;
      margin-bottom: 6px;
      text-transform: uppercase;
      letter-spacing: 0.5px;
    }
    .info-card-value {
      font-size: var(--body-size);
      font-weight: ${DESIGN_TOKENS.font.weights.semibold};
    }
    .data-table-wrapper {
      overflow-x: auto;
      border-radius: var(--radius);
      box-shadow: var(--shadow);
      border: 1px solid var(--border);
    }
    .data-table {
      width: 100%;
      border-collapse: collapse;
    }
    .data-table th {
      background: var(--primary);
      color: #fff;
      padding: 14px 18px;
      text-align: left;
      font-size: calc(var(--body-size) - 1px);
      font-weight: ${DESIGN_TOKENS.font.weights.semibold};
      position: sticky;
      top: 0;
    }
    .data-table td {
      padding: 12px 18px;
      border-bottom: 1px solid var(--border);
      font-size: calc(var(--body-size) - 1px);
    }
    .data-table tbody tr:hover { background: color-mix(in srgb, var(--primary) 5%, transparent); }
    .data-table tbody tr:nth-child(even) { background: color-mix(in srgb, var(--text) 3%, transparent); }
    .signatures {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
      gap: 24px;
      margin-top: 48px;
    }
    .signature-card {
      text-align: center;
      padding: 24px;
      border: 1px solid var(--border);
      border-radius: var(--radius);
      background: var(--bg);
      box-shadow: var(--shadow);
    }
    .sig-label { font-size: calc(var(--body-size) - 1px); opacity: 0.6; margin-bottom: 16px; }
    .sig-line { height: 2px; background: linear-gradient(90deg, transparent, var(--primary), transparent); margin-bottom: 12px; }
    .sig-name { font-size: var(--body-size); font-weight: ${DESIGN_TOKENS.font.weights.semibold}; margin-bottom: 4px; }
    .sig-meta { font-size: calc(var(--body-size) - 2px); opacity: 0.6; }
    @keyframes fadeInUp {
      from { opacity: 0; transform: translateY(20px); }
      to { opacity: 1; transform: translateY(0); }
    }
    @media (max-width: 768px) {
      .info-grid { grid-template-columns: 1fr; }
      .report-title { font-size: calc(var(--title-size) * 0.85); }
    }
    @media print {
      .theme-toggle { display: none; }
      body { padding: 0; }
      @page { margin: 12mm; }
    }
  </style>
</head>
<body>
  <button class="theme-toggle" onclick="document.documentElement.dataset.theme = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark'" aria-label="切换主题">🌓</button>
  <div class="report-container">
    <header class="report-header">
      <h1 class="report-title">${escapeHtml(context.title)}</h1>
      <div class="report-meta">
        <span>报告编号: ${escapeHtml(context.reportNo || '-')}</span>
        <span>生成时间: ${escapeHtml(context.generatedAt)}</span>
        <span>生成人: ${escapeHtml(context.generatedBy || '系统')}</span>
      </div>
    </header>
    <section class="section">
      <h2 class="section-title">基本信息</h2>
      <div class="info-grid">${fields}</div>
    </section>
    ${tables}
    ${signatures ? `<section class="section"><h2 class="section-title">审批签名</h2><div class="signatures">${signatures}</div></section>` : ''}
  </div>
</body>
</html>`
}

export function generateWeb4HTML(context: ReportContext, style: StyleConfig): string {
  const fields = Object.entries(context.fields)
    .map(([key, value], idx) => `
        <div class="info-card-3d" data-tilt style="animation-delay: ${idx * 0.05}s">
          <div class="card-glow"></div>
          <div class="info-card-label">${escapeHtml(key.replace(/_/g, ''))}</div>
          <div class="info-card-value">${escapeHtml(formatValue(value))}</div>
        </div>`).join('')

  const tables = (context.tables || []).map((table, idx) => renderTableHTML(table, 'web4', idx)).join('')

  const signatures = (context.signatures || []).map(sig => `
      <div class="signature-card-glass">
        <div class="sig-label">${escapeHtml(sig.label)}</div>
        <div class="sig-line"></div>
        <div class="sig-name">${escapeHtml(sig.name || '')}</div>
        <div class="sig-meta">${escapeHtml(sig.role || '')} ${sig.date ? '· ' + escapeHtml(sig.date) : ''}</div>
      </div>`).join('')

  const chartData = (context.tables && context.tables[0])
    ? JSON.stringify(context.tables[0].rows.slice(0, 10).map((row, i) => ({
        label: String(Object.values(row)[0] || `项目${i + 1}`),
        value: Number(Object.values(row).find(v => typeof v === 'number') || 0),
      })))
    : '[]'

  return `<!DOCTYPE html>
<html lang="zh-CN" data-theme="light">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta name="theme-color" content="${style.primaryColor}">
  <meta name="description" content="${escapeHtml(context.title)} - 智造全链路管控系统">
  <title>${escapeHtml(context.title)}</title>
  <style>
    :root {
      --primary: ${style.primaryColor};
      --secondary: ${style.secondaryColor};
      --text: ${style.textColor};
      --text-inverse: #ffffff;
      --bg: ${style.backgroundColor};
      --bg-glass: rgba(255, 255, 255, 0.7);
      --border: ${style.borderColor};
      --font: ${style.fontFamily};
      --title-size: ${style.titleFontSize}px;
      --body-size: ${style.bodyFontSize}px;
      --radius: ${DESIGN_TOKENS.border.radius.xl}px;
      --radius-sm: ${DESIGN_TOKENS.border.radius.md}px;
      --shadow: ${DESIGN_TOKENS.shadow.lg};
      --shadow-glow: ${DESIGN_TOKENS.shadow.glow};
      --transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
      --gradient: linear-gradient(135deg, var(--primary), var(--secondary));
      --glass-blur: blur(20px);
    }
    [data-theme="dark"] {
      --text: #e5eaf3;
      --bg: #0a0e14;
      --bg-glass: rgba(30, 41, 59, 0.7);
      --border: rgba(255,255,255,0.1);
      --shadow: 0 8px 32px rgba(0,0,0,0.4);
      --shadow-glow: 0 0 40px rgba(22, 93, 255, 0.3);
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    html { scroll-behavior: smooth; }
    body {
      font-family: var(--font);
      color: var(--text);
      background: var(--bg);
      line-height: ${DESIGN_TOKENS.font.lineHeights.normal};
      overflow-x: hidden;
      transition: var(--transition);
    }
    .bg-decoration {
      position: fixed;
      top: 0; left: 0; right: 0; bottom: 0;
      z-index: -1;
      overflow: hidden;
      pointer-events: none;
    }
    .bg-blob {
      position: absolute;
      border-radius: 50%;
      filter: blur(80px);
      opacity: 0.3;
      animation: float 20s ease-in-out infinite;
    }
    .bg-blob:nth-child(1) {
      width: 500px; height: 500px;
      background: var(--primary);
      top: -100px; left: -100px;
    }
    .bg-blob:nth-child(2) {
      width: 400px; height: 400px;
      background: var(--secondary);
      bottom: -100px; right: -100px;
      animation-delay: -10s;
    }
    @keyframes float {
      0%, 100% { transform: translate(0, 0) scale(1); }
      33% { transform: translate(50px, -30px) scale(1.1); }
      66% { transform: translate(-30px, 50px) scale(0.9); }
    }
    .report-container {
      max-width: 1100px;
      margin: 0 auto;
      padding: 48px 24px;
    }
    .hero {
      text-align: center;
      margin-bottom: 64px;
      perspective: 1000px;
    }
    .hero-title {
      font-size: calc(var(--title-size) * 1.4);
      font-weight: ${DESIGN_TOKENS.font.weights.extrabold};
      background: var(--gradient);
      -webkit-background-clip: text;
      background-clip: text;
      -webkit-text-fill-color: transparent;
      letter-spacing: -1px;
      margin-bottom: 16px;
      transform-style: preserve-3d;
      animation: titleReveal 1s cubic-bezier(0.4, 0, 0.2, 1);
    }
    @keyframes titleReveal {
      from { opacity: 0; transform: translateZ(-100px) rotateX(-20deg); }
      to { opacity: 1; transform: translateZ(0) rotateX(0); }
    }
    .hero-meta {
      display: flex;
      justify-content: center;
      gap: 28px;
      flex-wrap: wrap;
      font-size: calc(var(--body-size) - 2px);
      opacity: 0.7;
    }
    .hero-meta-item {
      display: flex;
      align-items: center;
      gap: 8px;
      padding: 8px 20px;
      background: var(--bg-glass);
      backdrop-filter: var(--glass-blur);
      border: 1px solid var(--border);
      border-radius: 100px;
      transition: var(--transition);
    }
    .hero-meta-item:hover {
      border-color: var(--primary);
      box-shadow: var(--shadow);
    }
    .theme-toggle {
      position: fixed;
      top: 24px;
      right: 24px;
      width: 48px;
      height: 48px;
      border-radius: 50%;
      border: 1px solid var(--border);
      background: var(--bg-glass);
      backdrop-filter: var(--glass-blur);
      color: var(--text);
      cursor: pointer;
      font-size: 22px;
      display: flex;
      align-items: center;
      justify-content: center;
      transition: var(--transition);
      box-shadow: var(--shadow);
      z-index: 1000;
    }
    .theme-toggle:hover { transform: rotate(180deg) scale(1.1); }
    .reveal {
      opacity: 0;
      transform: translateY(40px);
      transition: opacity 0.8s ease, transform 0.8s ease;
    }
    .reveal.visible {
      opacity: 1;
      transform: translateY(0);
    }
    .section { margin-bottom: 64px; }
    .section-title {
      font-size: calc(var(--body-size) + 6px);
      font-weight: ${DESIGN_TOKENS.font.weights.extrabold};
      margin-bottom: 32px;
      display: flex;
      align-items: center;
      gap: 14px;
    }
    .section-title::before {
      content: '';
      width: 8px;
      height: 32px;
      background: var(--gradient);
      border-radius: 4px;
      box-shadow: var(--shadow-glow);
    }
    .info-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
      gap: 20px;
    }
    .info-card-3d {
      position: relative;
      background: var(--bg-glass);
      backdrop-filter: var(--glass-blur);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 28px;
      box-shadow: var(--shadow);
      transition: var(--transition);
      transform-style: preserve-3d;
      overflow: hidden;
      animation: cardEntrance 0.6s cubic-bezier(0.4, 0, 0.2, 1) backwards;
    }
    @keyframes cardEntrance {
      from { opacity: 0; transform: translateY(30px) scale(0.95); }
      to { opacity: 1; transform: translateY(0) scale(1); }
    }
    .info-card-3d:hover {
      transform: translateY(-4px) rotateX(2deg) rotateY(-2deg);
      box-shadow: var(--shadow), var(--shadow-glow);
      border-color: var(--primary);
    }
    .card-glow {
      position: absolute;
      top: 0; left: 0; right: 0;
      height: 3px;
      background: var(--gradient);
      opacity: 0;
      transition: opacity 0.3s;
    }
    .info-card-3d:hover .card-glow { opacity: 1; }
    .info-card-label {
      font-size: calc(var(--body-size) - 2px);
      opacity: 0.6;
      margin-bottom: 10px;
      text-transform: uppercase;
      letter-spacing: 1px;
    }
    .info-card-value {
      font-size: calc(var(--body-size) + 2px);
      font-weight: ${DESIGN_TOKENS.font.weights.bold};
    }
    .table-wrapper {
      border-radius: var(--radius);
      overflow: hidden;
      box-shadow: var(--shadow);
      border: 1px solid var(--border);
      background: var(--bg-glass);
      backdrop-filter: var(--glass-blur);
    }
    .table-search {
      padding: 18px 24px;
      border-bottom: 1px solid var(--border);
    }
    .table-search input {
      width: 100%;
      padding: 12px 20px;
      border: 1px solid var(--border);
      border-radius: var(--radius-sm);
      background: var(--bg);
      color: var(--text);
      font-size: var(--body-size);
      outline: none;
      transition: var(--transition);
    }
    .table-search input:focus {
      border-color: var(--primary);
      box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 15%, transparent);
    }
    .data-table {
      width: 100%;
      border-collapse: collapse;
    }
    .data-table th {
      background: var(--gradient);
      color: var(--text-inverse);
      padding: 16px 24px;
      text-align: left;
      font-size: calc(var(--body-size) - 1px);
      font-weight: ${DESIGN_TOKENS.font.weights.bold};
      cursor: pointer;
      user-select: none;
      transition: var(--transition);
      position: sticky;
      top: 0;
    }
    .data-table th:hover { filter: brightness(1.1); }
    .data-table th::after { content: ' ⇅'; opacity: 0.5; font-size: 10px; }
    .data-table td {
      padding: 14px 24px;
      border-bottom: 1px solid var(--border);
      font-size: calc(var(--body-size) - 1px);
      transition: var(--transition);
    }
    .data-table tbody tr:hover {
      background: color-mix(in srgb, var(--primary) 8%, transparent);
      transform: scale(1.01);
    }
    .data-table tbody tr:nth-child(even) { background: color-mix(in srgb, var(--text) 3%, transparent); }
    .chart-container {
      margin: 32px 0;
      padding: 28px;
      background: var(--bg-glass);
      backdrop-filter: var(--glass-blur);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      box-shadow: var(--shadow);
    }
    .chart-title {
      font-size: var(--body-size);
      font-weight: ${DESIGN_TOKENS.font.weights.bold};
      margin-bottom: 20px;
    }
    .chart-bars {
      display: flex;
      align-items: flex-end;
      gap: 10px;
      height: 220px;
      padding: 20px 0;
    }
    .chart-bar {
      flex: 1;
      background: var(--gradient);
      border-radius: 4px 4px 0 0;
      min-height: 4px;
      transition: var(--transition);
      position: relative;
      cursor: pointer;
    }
    .chart-bar:hover {
      transform: scaleY(1.05);
      filter: brightness(1.2);
    }
    .chart-bar::after {
      content: attr(data-value);
      position: absolute;
      top: -28px;
      left: 50%;
      transform: translateX(-50%);
      font-size: 11px;
      font-weight: ${DESIGN_TOKENS.font.weights.semibold};
      opacity: 0;
      transition: opacity 0.3s;
      white-space: nowrap;
    }
    .chart-bar:hover::after { opacity: 1; }
    .chart-label {
      text-align: center;
      font-size: 10px;
      margin-top: 10px;
      opacity: 0.7;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .signatures {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
      gap: 32px;
      margin-top: 56px;
    }
    .signature-card-glass {
      text-align: center;
      padding: 32px 24px;
      background: var(--bg-glass);
      backdrop-filter: var(--glass-blur);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      box-shadow: var(--shadow);
      transition: var(--transition);
    }
    .signature-card-glass:hover {
      transform: translateY(-4px);
      box-shadow: var(--shadow), var(--shadow-glow);
    }
    .sig-label { font-size: calc(var(--body-size) - 1px); opacity: 0.6; margin-bottom: 20px; }
    .sig-line { height: 2px; background: var(--gradient); margin-bottom: 14px; border-radius: 1px; }
    .sig-name { font-size: var(--body-size); font-weight: ${DESIGN_TOKENS.font.weights.bold}; margin-bottom: 6px; }
    .sig-meta { font-size: calc(var(--body-size) - 2px); opacity: 0.6; }
    .back-to-top {
      position: fixed;
      bottom: 32px;
      right: 32px;
      width: 48px;
      height: 48px;
      border-radius: 50%;
      background: var(--gradient);
      color: var(--text-inverse);
      border: none;
      cursor: pointer;
      font-size: 20px;
      display: flex;
      align-items: center;
      justify-content: center;
      box-shadow: var(--shadow);
      opacity: 0;
      transform: translateY(20px);
      transition: var(--transition);
      z-index: 999;
    }
    .back-to-top.visible { opacity: 1; transform: translateY(0); }
    .back-to-top:hover { transform: scale(1.1); }
    @media (max-width: 768px) {
      .info-grid { grid-template-columns: 1fr; }
      .hero-title { font-size: calc(var(--title-size) * 1.15); }
      .chart-bars { height: 160px; }
      .hero-meta { gap: 12px; }
    }
    @media print {
      .theme-toggle, .back-to-top, .bg-decoration, .table-search { display: none !important; }
      body { background: white; }
      .info-card-3d, .table-wrapper, .chart-container, .signature-card-glass {
        backdrop-filter: none;
        box-shadow: none;
        border: 1px solid #ddd;
      }
      @page { margin: 12mm; }
    }
  </style>
</head>
<body>
  <div class="bg-decoration">
    <div class="bg-blob"></div>
    <div class="bg-blob"></div>
  </div>
  <button class="theme-toggle" onclick="toggleTheme()" aria-label="切换主题">🌓</button>
  <div class="report-container">
    <header class="hero">
      <h1 class="hero-title">${escapeHtml(context.title)}</h1>
      <div class="hero-meta">
        <div class="hero-meta-item">📋 ${escapeHtml(context.reportNo || '-')}</div>
        <div class="hero-meta-item">🕐 ${escapeHtml(context.generatedAt)}</div>
        <div class="hero-meta-item">👤 ${escapeHtml(context.generatedBy || '系统')}</div>
      </div>
    </header>
    <section class="section reveal">
      <h2 class="section-title">基本信息</h2>
      <div class="info-grid">${fields}</div>
    </section>
    ${tables}
    ${chartData !== '[]' ? `
    <section class="section reveal">
      <h2 class="section-title">数据可视化</h2>
      <div class="chart-container">
        <div class="chart-title">数据趋势分析</div>
        <div class="chart-bars" id="chartBars"></div>
      </div>
    </section>` : ''}
    ${signatures ? `<section class="section reveal"><h2 class="section-title">审批签名</h2><div class="signatures">${signatures}</div></section>` : ''}
  </div>
  <button class="back-to-top" onclick="scrollToTop()" aria-label="返回顶部">↑</button>
  <script>
    function toggleTheme() {
      const html = document.documentElement;
      html.dataset.theme = html.dataset.theme === 'dark' ? 'light' : 'dark';
    }
    function scrollToTop() { window.scrollTo({ top: 0, behavior: 'smooth' }); }
    const observer = new IntersectionObserver((entries) => {
      entries.forEach(e => { if (e.isIntersecting) e.target.classList.add('visible'); });
    }, { threshold: 0.1 });
    document.querySelectorAll('.reveal').forEach(el => observer.observe(el));
    window.addEventListener('scroll', () => {
      const btn = document.querySelector('.back-to-top');
      btn.classList.toggle('visible', window.scrollY > 300);
    });
    document.querySelectorAll('[data-tilt]').forEach(card => {
      card.addEventListener('mousemove', (e) => {
        const rect = card.getBoundingClientRect();
        const x = e.clientX - rect.left;
        const y = e.clientY - rect.top;
        const cx = rect.width / 2;
        const cy = rect.height / 2;
        const rx = (y - cy) / cy * -5;
        const ry = (x - cx) / cx * 5;
        card.style.transform = 'perspective(1000px) rotateX(' + rx + 'deg) rotateY(' + ry + 'deg) translateY(-4px)';
      });
      card.addEventListener('mouseleave', () => { card.style.transform = ''; });
    });
    const chartData = ${chartData};
    if (chartData.length > 0) {
      const container = document.getElementById('chartBars');
      const maxVal = Math.max(...chartData.map(d => Math.abs(d.value))) || 1;
      chartData.forEach(d => {
        const bar = document.createElement('div');
        bar.className = 'chart-bar';
        bar.style.height = (Math.abs(d.value) / maxVal * 100) + '%';
        bar.setAttribute('data-value', d.value);
        bar.title = d.label + ': ' + d.value;
        const label = document.createElement('div');
        label.className = 'chart-label';
        label.textContent = d.label;
        bar.appendChild(label);
        container.appendChild(bar);
      });
    }
    document.querySelectorAll('.table-search input').forEach((input) => {
      input.addEventListener('input', (e) => {
        const term = e.target.value.toLowerCase();
        const table = input.closest('.table-wrapper').querySelector('table');
        table.querySelectorAll('tbody tr').forEach(row => {
          row.style.display = row.textContent.toLowerCase().includes(term) ? '': 'none';
        });
      });
    });
    document.querySelectorAll('.data-table th').forEach(th => {
      th.addEventListener('click', () => {
        const table = th.closest('table');
        const tbody = table.querySelector('tbody');
        const rows = Array.from(tbody.querySelectorAll('tr'));
        const colIdx = Array.from(th.parentNode.children).indexOf(th);
        const ascending = th.dataset.sort !== 'asc';
        th.dataset.sort = ascending ? 'asc' : 'desc';
        rows.sort((a, b) => {
          const aVal = a.cells[colIdx]?.textContent || '';
          const bVal = b.cells[colIdx]?.textContent || '';
          const aNum = parseFloat(aVal);
          const bNum = parseFloat(bVal);
          if (!isNaN(aNum) && !isNaN(bNum)) {
            return ascending ? aNum - bNum : bNum - aNum;
          }
          return ascending ? aVal.localeCompare(bVal) : bVal.localeCompare(aVal);
        });
        rows.forEach(r => tbody.appendChild(r));
      });
    });
  </script>
</body>
</html>`
}

function renderTableHTML(table: ReportTable, gen: WebGeneration, idx = 0): string {
  const headers = table.columns.map(col => `<th>${escapeHtml(col.label)}</th>`).join('')
  const rows = table.rows.map((row) => {
    const cells = table.columns.map(col => {
      const val = formatValue(row[col.key], col.format)
      return `<td>${escapeHtml(val)}</td>`
    }).join('')
    return `<tr>${cells}</tr>`
  }).join('')

  const summaryRow = table.summary
    ? `<tr class="summary-row">${table.columns.map(col => {
        const val = table.summary![col.key]
        return val != null ? `<td><strong>${escapeHtml(formatValue(val, col.format))}</strong></td>` : '<td></td>'}).join('')}</tr>`
     : ''

  if (gen === 'web4') {
    return `
    <section class="section reveal">
      <h2 class="section-title">${escapeHtml(table.title || '数据明细')}</h2>
      <div class="table-wrapper">
        <div class="table-search"><input type="text" placeholder="搜索..." /></div>
        <table class="data-table" id="table-${idx}">
          <thead><tr>${headers}</tr></thead>
          <tbody>${rows}${summaryRow}</tbody>
        </table>
      </div>
    </section>`
  }

  if (gen === 'web3') {
    return `
    <section class="section">
      <h2 class="section-title">${escapeHtml(table.title || '数据明细')}</h2>
      <div class="data-table-wrapper">
        <table class="data-table">
          <thead><tr>${headers}</tr></thead>
          <tbody>${rows}${summaryRow}</tbody>
        </table>
      </div>
    </section>`
  }

  return `
  <div class="section">
    <div class="section-title">${escapeHtml(table.title || '数据明细')}</div>
    <table class="data-table">
      <thead><tr>${headers}</tr></thead>
      <tbody>${rows}${summaryRow}</tbody>
    </table>
  </div>`
}

export function generateHTML(
  context: ReportContext,
  style: StyleConfig,
  generation: WebGeneration = 'web3',
  customHTML?: string,
  customCSS?: string,
): string {
  if (customHTML) {
    const sanitized = sanitizeHtml(customHTML)
    const css = customCSS ? `<style>${sanitizeHtml(customCSS)}</style>`  : ''
    return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>${escapeHtml(context.title)}</title>
  ${css}
</head>
<body>
  ${sanitized}
</body>
</html>`
  }

  switch (generation) {
    case 'web4': return generateWeb4HTML(context, style)
    case 'web3': return generateWeb3HTML(context, style)
    default: return generateWeb2HTML(context, style)
  }
}

export function generateHTMLFile(
  context: ReportContext,
  filename: string,
  style: StyleConfig,
  generation: WebGeneration = 'web3',
  customHTML?: string,
  customCSS?: string,
): GenerateResult {
  const html = generateHTML(context, style, generation, customHTML, customCSS)
  const blob = new Blob([html], { type: 'text/html;charset=utf-8' })
  return {
    blob,
    filename: filename.endsWith('.html') ? filename : filename + '.html',
    mimeType: 'text/html',
    format: 'html',
    size: blob.size,
  }
}

export function downloadHTML(result: GenerateResult): void {
  const url = URL.createObjectURL(result.blob)
  const a = document.createElement('a')
  a.href = url
  a.download = result.filename
  a.click()
  URL.revokeObjectURL(url)
}