-- =====================================================================
-- 025_quality_preset_templates_seed.sql
-- 用途：预置检验模板种子数据（quality_templates 表）
-- 说明：
--   * 覆盖 IQC(来料) / IPQC(过程) / FQC(终检) / OQC(出货) 四类检验场景
--   * 所有模板均为系统预置：is_preset=1, category='preset'
--   * schema_definition 使用 {"fields":[...]} 格式，每个字段用 key/type/label/
--     required/min/max/options/unit 描述（后端校验逻辑以 f.Key 匹配测量值，
--     故字段必须使用 "key" 而非 "name"；type 支持 number/text/select/boolean/
--     date/textarea）
--   * layout_config / html_template 置为 NULL，留给用户后续自定义拖放布局与
--     HTML 源码模板
--   * 使用 INSERT ... ON DUPLICATE KEY UPDATE 保证可重复执行（以 template_code
--     唯一键判重），重复执行会刷新预置模板内容
-- 前置：迁移 000025_quality_template_enhance 已执行
-- =====================================================================

SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

-- =====================================================================
-- 一、IQC 来料检验模板（4 个）
-- =====================================================================

-- 1. 电子元器件来料检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IQC-ELEC-001', '电子元器件来料检验模板', 'IQC',
   '适用于电阻/电容/IC/二极管等电子元器件的来料检验，覆盖外观、电气性能、焊接性能及包装追溯等关键项目，确保上线元器件质量合格。',
   'preset',
   '{"fields":[{"key":"appearance","type":"boolean","label":"外观检查","required":false},{"key":"pin_coplanarity","type":"number","label":"引脚共面度","required":false,"min":0,"max":0.1,"unit":"mm"},{"key":"resistance","type":"number","label":"阻值测量","required":false,"unit":"Ω"},{"key":"withstand_voltage","type":"number","label":"耐压测试","required":false,"unit":"V"},{"key":"solderability","type":"select","label":"焊接性能","required":false,"options":["良好","一般","差"]},{"key":"package_integrity","type":"boolean","label":"包装完整性","required":false},{"key":"batch_trace_code","type":"text","label":"批次追溯码","required":true}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"电子元器件来料检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IQC · 日期 {{.InspectionDate}}","themeColor":"#165DFF"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#165DFF"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>电子元器件来料检验模板 · 检验报告</title>
<style>
:root{--c:#165DFF;--c-light:#165DFF15;--c-border:#165DFF40;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>电子元器件来料检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#165DFF">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>来料批次信息</h3>
  <table class="sub-table"><tbody>
    <tr><th>供应商</th><td>{{ .Supplier or "-" }}</td><th>到货数量</th><td>{{ .InQty or "-" }}</td></tr>
    <tr><th>批次号</th><td>{{ .Batch or "-" }}</td><th>生产日期</th><td>{{ .ProdDate or "-" }}</td></tr>
  </tbody></table>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '电子,元器件,IQC,来料', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 2. 金属材料来料检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IQC-METAL-001', '金属材料来料检验模板', 'IQC',
   '适用于钢材/铝材/铜材等金属原材料来料检验，覆盖外观表面、尺寸公差、硬度、化学成分及材质证明等，保障原材料符合加工与性能要求。',
   'preset',
   '{"fields":[{"key":"appearance_surface","type":"boolean","label":"外观表面","required":false},{"key":"dimension_tolerance","type":"number","label":"尺寸公差","required":false,"min":-0.1,"max":0.1,"unit":"mm"},{"key":"hardness_hrb","type":"number","label":"硬度HRB","required":false,"min":20,"max":100,"unit":"HRB"},{"key":"chemical_composition","type":"boolean","label":"化学成分合格","required":false},{"key":"material_certificate","type":"text","label":"材质证明","required":true},{"key":"straightness","type":"number","label":"直线度","required":false,"min":0,"max":0.5,"unit":"mm"}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"金属材料来料检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IQC · 日期 {{.InspectionDate}}","themeColor":"#165DFF"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#165DFF"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>金属材料来料检验模板 · 检验报告</title>
<style>
:root{--c:#165DFF;--c-light:#165DFF15;--c-border:#165DFF40;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>金属材料来料检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
<div class="watermark">DRAFT · IQC · 草稿</div>    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#165DFF">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>来料批次信息</h3>
  <table class="sub-table"><tbody>
    <tr><th>供应商</th><td>{{ .Supplier or "-" }}</td><th>到货数量</th><td>{{ .InQty or "-" }}</td></tr>
    <tr><th>批次号</th><td>{{ .Batch or "-" }}</td><th>生产日期</th><td>{{ .ProdDate or "-" }}</td></tr>
  </tbody></table>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '金属,材料,IQC,来料', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 3. 塑料件来料检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IQC-PLASTIC-001', '塑料件来料检验模板', 'IQC',
   '适用于注塑/挤出塑料件的来料检验，覆盖外观颜色、尺寸精度、壁厚均匀性、收缩变形及材质认证等，确保塑料件外观与尺寸达标。',
   'preset',
   '{"fields":[{"key":"appearance_color","type":"boolean","label":"外观颜色","required":false},{"key":"dimension_accuracy","type":"number","label":"尺寸精度","required":false,"unit":"mm"},{"key":"wall_thickness_uniformity","type":"number","label":"壁厚均匀性","required":false,"min":0.1,"max":5,"unit":"mm"},{"key":"shrinkage_deformation","type":"boolean","label":"收缩变形","required":false},{"key":"material_certification","type":"boolean","label":"材质认证","required":false},{"key":"batch_no","type":"text","label":"批次号","required":true}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"塑料件来料检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IQC · 日期 {{.InspectionDate}}","themeColor":"#165DFF"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#165DFF"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>塑料件来料检验模板 · 检验报告</title>
<style>
:root{--c:#165DFF;--c-light:#165DFF15;--c-border:#165DFF40;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>塑料件来料检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#165DFF">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>来料批次信息</h3>
  <table class="sub-table"><tbody>
    <tr><th>供应商</th><td>{{ .Supplier or "-" }}</td><th>到货数量</th><td>{{ .InQty or "-" }}</td></tr>
    <tr><th>批次号</th><td>{{ .Batch or "-" }}</td><th>生产日期</th><td>{{ .ProdDate or "-" }}</td></tr>
  </tbody></table>
</section><section class="panel">
  <h3>关键工序控制图（X-bar）</h3>
  <div class="chart-svg-wrap">
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 180" preserveAspectRatio="none" aria-label="control-chart">
      <defs>
        <linearGradient id="gctl" x1="0" x2="0" y1="0" y2="1">
          <stop offset="0%" stop-color="#165DFF" stop-opacity="0.25"/>
          <stop offset="100%" stop-color="#165DFF" stop-opacity="0"/>
        </linearGradient>
      </defs>
      <rect x="0" y="0" width="520" height="180" fill="url(#gctl)"/>
      <!-- 坐标轴 -->
      <line x1="40" y1="150" x2="510" y2="150" stroke="#888" stroke-width="1"/>
      <line x1="40" y1="20"  x2="40"  y2="150" stroke="#888" stroke-width="1"/>
      <!-- UCL / LCL / CL 三条参考线 -->
      <line x1="40" y1="40"  x2="510" y2="40"  stroke="#F53F3F" stroke-dasharray="4 3" stroke-width="1.2"/>
      <text x="6"  y="44" font-size="10" fill="#F53F3F">UCL</text>
      <line x1="40" y1="85"  x2="510" y2="85"  stroke="#165DFF" stroke-width="1.4"/>
      <text x="6"  y="89" font-size="10" fill="#165DFF">CL</text>
      <line x1="40" y1="130" x2="510" y2="130" stroke="#F7BA1E" stroke-dasharray="4 3" stroke-width="1.2"/>
      <text x="6"  y="134" font-size="10" fill="#F7BA1E">LCL</text>
      <!-- 10 个数据点（占位）；Go 模板渲染时可由后端传入真实数值 -->
      <polyline fill="none" stroke="#165DFF" stroke-width="2"
                points="60,90 110,78 160,95 210,82 260,88 310,92 360,75 410,96 460,80 510,86"/>
      <g fill="#165DFF">
        <circle cx="60"  cy="90" r="3"/><circle cx="110" cy="78" r="3"/><circle cx="160" cy="95" r="3"/>
        <circle cx="210" cy="82" r="3"/><circle cx="260" cy="88" r="3"/><circle cx="310" cy="92" r="3"/>
        <circle cx="360" cy="75" r="3"/><circle cx="410" cy="96" r="3"/><circle cx="460" cy="80" r="3"/>
        <circle cx="510" cy="86" r="3"/>
      </g>
    </svg>
  </div>
  <p class="hint">说明：控制图参考线可按工艺参数自定义；数据点占位由 Go 模板运行时替换。</p>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '塑料,注塑,IQC,来料', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 4. 包装材料来料检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IQC-PACKAGE-001', '包装材料来料检验模板', 'IQC',
   '适用于纸箱/泡棉/珍珠棉/标签等包装材料的来料检验，覆盖外观印刷、尺寸规格、材质厚度、抗压强度及环保标识等，保障包装质量与合规性。',
   'preset',
   '{"fields":[{"key":"appearance_printing","type":"boolean","label":"外观印刷","required":false},{"key":"dimension_spec","type":"number","label":"尺寸规格","required":false,"unit":"mm"},{"key":"material_thickness","type":"number","label":"材质厚度","required":false,"min":0.1,"max":5,"unit":"mm"},{"key":"compression_strength","type":"number","label":"抗压强度","required":false,"unit":"N"},{"key":"eco_label","type":"boolean","label":"环保标识","required":false},{"key":"supplier_batch","type":"text","label":"供应商批次","required":false}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"包装材料来料检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IQC · 日期 {{.InspectionDate}}","themeColor":"#165DFF"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#165DFF"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>包装材料来料检验模板 · 检验报告</title>
<style>
:root{--c:#165DFF;--c-light:#165DFF15;--c-border:#165DFF40;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>包装材料来料检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#165DFF">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>来料批次信息</h3>
  <table class="sub-table"><tbody>
    <tr><th>供应商</th><td>{{ .Supplier or "-" }}</td><th>到货数量</th><td>{{ .InQty or "-" }}</td></tr>
    <tr><th>批次号</th><td>{{ .Batch or "-" }}</td><th>生产日期</th><td>{{ .ProdDate or "-" }}</td></tr>
  </tbody></table>
</section><section class="panel panel-qr">
  <h3>追溯二维码</h3>
  <div class="qr-wrap">
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 21 21" shape-rendering="crispEdges"
         width="140" height="140" aria-label="qrcode" fill="#165DFF">
      <rect x="0" y="0" width="21" height="21" fill="#ffffff"/>
      <rect x="0" y="0" width="1" height="1"/><rect x="1" y="0" width="1" height="1"/><rect x="2" y="0" width="1" height="1"/><rect x="3" y="0" width="1" height="1"/><rect x="4" y="0" width="1" height="1"/><rect x="5" y="0" width="1" height="1"/><rect x="6" y="0" width="1" height="1"/><rect x="9" y="0" width="1" height="1"/><rect x="12" y="0" width="1" height="1"/><rect x="14" y="0" width="1" height="1"/><rect x="15" y="0" width="1" height="1"/><rect x="16" y="0" width="1" height="1"/><rect x="17" y="0" width="1" height="1"/><rect x="18" y="0" width="1" height="1"/><rect x="19" y="0" width="1" height="1"/><rect x="20" y="0" width="1" height="1"/>
      <rect x="0" y="1" width="1" height="1"/><rect x="6" y="1" width="1" height="1"/><rect x="7" y="1" width="1" height="1"/><rect x="10" y="1" width="1" height="1"/><rect x="13" y="1" width="1" height="1"/><rect x="14" y="1" width="1" height="1"/><rect x="20" y="1" width="1" height="1"/>
      <rect x="0" y="2" width="1" height="1"/><rect x="2" y="2" width="1" height="1"/><rect x="3" y="2" width="1" height="1"/><rect x="4" y="2" width="1" height="1"/><rect x="6" y="2" width="1" height="1"/><rect x="8" y="2" width="1" height="1"/><rect x="11" y="2" width="1" height="1"/><rect x="14" y="2" width="1" height="1"/><rect x="16" y="2" width="1" height="1"/><rect x="17" y="2" width="1" height="1"/><rect x="18" y="2" width="1" height="1"/><rect x="20" y="2" width="1" height="1"/>
      <rect x="0" y="3" width="1" height="1"/><rect x="2" y="3" width="1" height="1"/><rect x="3" y="3" width="1" height="1"/><rect x="4" y="3" width="1" height="1"/><rect x="6" y="3" width="1" height="1"/><rect x="9" y="3" width="1" height="1"/><rect x="12" y="3" width="1" height="1"/><rect x="14" y="3" width="1" height="1"/><rect x="16" y="3" width="1" height="1"/><rect x="17" y="3" width="1" height="1"/><rect x="18" y="3" width="1" height="1"/><rect x="20" y="3" width="1" height="1"/>
      <rect x="0" y="4" width="1" height="1"/><rect x="2" y="4" width="1" height="1"/><rect x="3" y="4" width="1" height="1"/><rect x="4" y="4" width="1" height="1"/><rect x="6" y="4" width="1" height="1"/><rect x="7" y="4" width="1" height="1"/><rect x="10" y="4" width="1" height="1"/><rect x="13" y="4" width="1" height="1"/><rect x="14" y="4" width="1" height="1"/><rect x="16" y="4" width="1" height="1"/><rect x="17" y="4" width="1" height="1"/><rect x="18" y="4" width="1" height="1"/><rect x="20" y="4" width="1" height="1"/>
      <rect x="0" y="5" width="1" height="1"/><rect x="6" y="5" width="1" height="1"/><rect x="8" y="5" width="1" height="1"/><rect x="11" y="5" width="1" height="1"/><rect x="14" y="5" width="1" height="1"/><rect x="20" y="5" width="1" height="1"/>
      <rect x="0" y="6" width="1" height="1"/><rect x="1" y="6" width="1" height="1"/><rect x="2" y="6" width="1" height="1"/><rect x="3" y="6" width="1" height="1"/><rect x="4" y="6" width="1" height="1"/><rect x="5" y="6" width="1" height="1"/><rect x="6" y="6" width="1" height="1"/><rect x="9" y="6" width="1" height="1"/><rect x="12" y="6" width="1" height="1"/><rect x="14" y="6" width="1" height="1"/><rect x="15" y="6" width="1" height="1"/><rect x="16" y="6" width="1" height="1"/><rect x="17" y="6" width="1" height="1"/><rect x="18" y="6" width="1" height="1"/><rect x="19" y="6" width="1" height="1"/><rect x="20" y="6" width="1" height="1"/>
      <rect x="1" y="7" width="1" height="1"/><rect x="4" y="7" width="1" height="1"/><rect x="7" y="7" width="1" height="1"/><rect x="10" y="7" width="1" height="1"/><rect x="13" y="7" width="1" height="1"/><rect x="16" y="7" width="1" height="1"/><rect x="19" y="7" width="1" height="1"/>
      <rect x="2" y="8" width="1" height="1"/><rect x="5" y="8" width="1" height="1"/><rect x="8" y="8" width="1" height="1"/><rect x="11" y="8" width="1" height="1"/><rect x="14" y="8" width="1" height="1"/><rect x="17" y="8" width="1" height="1"/><rect x="20" y="8" width="1" height="1"/>
      <rect x="0" y="9" width="1" height="1"/><rect x="3" y="9" width="1" height="1"/><rect x="6" y="9" width="1" height="1"/><rect x="9" y="9" width="1" height="1"/><rect x="12" y="9" width="1" height="1"/><rect x="15" y="9" width="1" height="1"/><rect x="18" y="9" width="1" height="1"/>
      <rect x="1" y="10" width="1" height="1"/><rect x="4" y="10" width="1" height="1"/><rect x="7" y="10" width="1" height="1"/><rect x="10" y="10" width="1" height="1"/><rect x="13" y="10" width="1" height="1"/><rect x="16" y="10" width="1" height="1"/><rect x="19" y="10" width="1" height="1"/>
      <rect x="2" y="11" width="1" height="1"/><rect x="5" y="11" width="1" height="1"/><rect x="8" y="11" width="1" height="1"/><rect x="11" y="11" width="1" height="1"/><rect x="14" y="11" width="1" height="1"/><rect x="17" y="11" width="1" height="1"/><rect x="20" y="11" width="1" height="1"/>
      <rect x="0" y="12" width="1" height="1"/><rect x="3" y="12" width="1" height="1"/><rect x="6" y="12" width="1" height="1"/><rect x="9" y="12" width="1" height="1"/><rect x="12" y="12" width="1" height="1"/><rect x="15" y="12" width="1" height="1"/><rect x="18" y="12" width="1" height="1"/>
      <rect x="1" y="13" width="1" height="1"/><rect x="4" y="13" width="1" height="1"/><rect x="7" y="13" width="1" height="1"/><rect x="10" y="13" width="1" height="1"/><rect x="13" y="13" width="1" height="1"/><rect x="16" y="13" width="1" height="1"/><rect x="19" y="13" width="1" height="1"/>
      <rect x="0" y="14" width="1" height="1"/><rect x="1" y="14" width="1" height="1"/><rect x="2" y="14" width="1" height="1"/><rect x="3" y="14" width="1" height="1"/><rect x="4" y="14" width="1" height="1"/><rect x="5" y="14" width="1" height="1"/><rect x="6" y="14" width="1" height="1"/><rect x="8" y="14" width="1" height="1"/><rect x="11" y="14" width="1" height="1"/><rect x="14" y="14" width="1" height="1"/><rect x="17" y="14" width="1" height="1"/><rect x="20" y="14" width="1" height="1"/>
      <rect x="0" y="15" width="1" height="1"/><rect x="6" y="15" width="1" height="1"/><rect x="9" y="15" width="1" height="1"/><rect x="12" y="15" width="1" height="1"/><rect x="15" y="15" width="1" height="1"/><rect x="18" y="15" width="1" height="1"/>
      <rect x="0" y="16" width="1" height="1"/><rect x="2" y="16" width="1" height="1"/><rect x="3" y="16" width="1" height="1"/><rect x="4" y="16" width="1" height="1"/><rect x="6" y="16" width="1" height="1"/><rect x="7" y="16" width="1" height="1"/><rect x="10" y="16" width="1" height="1"/><rect x="13" y="16" width="1" height="1"/><rect x="16" y="16" width="1" height="1"/><rect x="19" y="16" width="1" height="1"/>
      <rect x="0" y="17" width="1" height="1"/><rect x="2" y="17" width="1" height="1"/><rect x="3" y="17" width="1" height="1"/><rect x="4" y="17" width="1" height="1"/><rect x="6" y="17" width="1" height="1"/><rect x="8" y="17" width="1" height="1"/><rect x="11" y="17" width="1" height="1"/><rect x="14" y="17" width="1" height="1"/><rect x="17" y="17" width="1" height="1"/><rect x="20" y="17" width="1" height="1"/>
      <rect x="0" y="18" width="1" height="1"/><rect x="2" y="18" width="1" height="1"/><rect x="3" y="18" width="1" height="1"/><rect x="4" y="18" width="1" height="1"/><rect x="6" y="18" width="1" height="1"/><rect x="9" y="18" width="1" height="1"/><rect x="12" y="18" width="1" height="1"/><rect x="15" y="18" width="1" height="1"/><rect x="18" y="18" width="1" height="1"/>
      <rect x="0" y="19" width="1" height="1"/><rect x="6" y="19" width="1" height="1"/><rect x="7" y="19" width="1" height="1"/><rect x="10" y="19" width="1" height="1"/><rect x="13" y="19" width="1" height="1"/><rect x="16" y="19" width="1" height="1"/><rect x="19" y="19" width="1" height="1"/>
      <rect x="0" y="20" width="1" height="1"/><rect x="1" y="20" width="1" height="1"/><rect x="2" y="20" width="1" height="1"/><rect x="3" y="20" width="1" height="1"/><rect x="4" y="20" width="1" height="1"/><rect x="5" y="20" width="1" height="1"/><rect x="6" y="20" width="1" height="1"/><rect x="8" y="20" width="1" height="1"/><rect x="11" y="20" width="1" height="1"/><rect x="14" y="20" width="1" height="1"/><rect x="17" y="20" width="1" height="1"/><rect x="20" y="20" width="1" height="1"/>
    </svg>
    <div class="qr-meta">
      <p><strong>检验单号：</strong>{{ .InspectionNo }}</p>
      <p><strong>模板：</strong>{{ .TemplateName }}</p>
      <p><strong>生成时间：</strong>{{ .GeneratedAt }}</p>
      <p class="hint">扫描二维码可跳转检验记录详情页（占位 SVG，实际由后端生成真实 QR）。</p>
    </div>
  </div>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '包装,材料,IQC,来料', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- =====================================================================
-- 二、IPQC 过程检验模板（4 个）
-- =====================================================================

-- 5. PCB组装过程检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IPQC-PCBA-001', 'PCB组装过程检验模板', 'IPQC',
   '适用于SMT/PCBA组装过程巡检，覆盖焊点外观、元件极性、锡膏厚度、贴片偏移、AOI结果、炉温曲线及静电防护等，控制组装过程质量。',
   'preset',
   '{"fields":[{"key":"solder_joint_appearance","type":"boolean","label":"焊点外观","required":false},{"key":"component_polarity","type":"boolean","label":"元件极性","required":false},{"key":"solder_paste_thickness","type":"number","label":"锡膏厚度","required":false,"min":0.08,"max":0.2,"unit":"mm"},{"key":"placement_offset","type":"number","label":"贴片偏移","required":false,"min":0,"max":0.3,"unit":"mm"},{"key":"aoi_result","type":"select","label":"AOI检测结果","required":false,"options":["PASS","FAIL"]},{"key":"reflow_profile","type":"boolean","label":"炉温曲线","required":false},{"key":"esd_protection","type":"boolean","label":"静电防护","required":false}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"PCB组装过程检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IPQC · 日期 {{.InspectionDate}}","themeColor":"#00B42A"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#00B42A"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>PCB组装过程检验模板 · 检验报告</title>
<style>
:root{--c:#00B42A;--c-light:#00B42A15;--c-border:#00B42A40;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>PCB组装过程检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IPQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#00B42A">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>过程步骤记录</h3>
  <ol class="steps">
    <li>首件确认：<strong>{{ .FirstArticle or "N/A" }}</strong></li>
    <li>过程巡检（每 {{ .Interval or "2" }} 小时一次）</li>
    <li>异常反馈与处置：{{ .Disposition or "-" }}</li>
    <li>完工交接：{{ .Handover or "-" }}</li>
  </ol>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, 'PCBA,SMT,IPQC,过程', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 6. 机加工过程检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IPQC-MACHINING-001', '机加工过程检验模板', 'IPQC',
   '适用于CNC/车铣刨磨等机加工过程首件与巡检，覆盖首件尺寸、表面粗糙度、加工余量、刀具磨损及冷却液浓度等，保障加工精度与工艺稳定。',
   'preset',
   '{"fields":[{"key":"first_article_dimension","type":"number","label":"首件尺寸","required":false,"min":0,"max":500,"unit":"mm"},{"key":"surface_roughness","type":"number","label":"表面粗糙度","required":false,"min":0.4,"max":6.3,"unit":"μm"},{"key":"machining_allowance","type":"number","label":"加工余量","required":false,"min":0,"max":2,"unit":"mm"},{"key":"tool_wear","type":"select","label":"刀具磨损","required":false,"options":["正常","需更换"]},{"key":"coolant_concentration","type":"number","label":"冷却液浓度","required":false,"unit":"%"}]}','{"components":[{"id":"h1","type":"header","props":{"title":"机加工过程检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IPQC · 日期 {{.InspectionDate}}","themeColor":"#00B42A"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#00B42A"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}','<!DOCTYPE html><html lang="zh-CN"><head><meta charset="UTF-8"/><title>机加工过程检验模板 · 检验报告</title><style>:root{--c:#00B42A;--cl:#00B42A20;--cb:#00B42A55;}*{box-sizing:border-box;}body{font-family:-apple-system,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}.brand{background:var(--c);color:#fff;padding:18px 24px;}.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}.brand .sub{font-size:13px;opacity:.92;}.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}.body{padding:20px 24px 28px 24px;position:relative;}.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;background:var(--cl);border:1px solid var(--cb);border-radius:8px;margin-bottom:18px;}.meta div{font-size:13px;}.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}table.main{width:100%;border-collapse:collapse;font-size:13px;}table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}table.main th{background:var(--cl);color:#1d2129;font-weight:600;}table.main tr.ok td.value{color:#00732f;font-weight:600;}table.main tr.ng td.value{color:#cb2634;font-weight:600;}table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}.hint{color:#86909c;font-size:12px;margin-top:8px;}.steps{margin:0;padding-left:18px;font-size:13px;}.steps li{margin-bottom:6px;}.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}.chart-svg-wrap svg{width:100%;height:auto;display:block;}.qr-wrap{display:flex;gap:18px;align-items:center;}.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}.qr-meta{flex:1;font-size:13px;}.qr-meta p{margin:4px 0;}.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}.sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}.sig-cell .label{font-weight:600;color:#1d2129;}.sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}code{background:#fafbfc;padding:1px 6px;border-radius:4px;font-size:12px;color:#4e5969;}@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}</style></head><body><div class="wrap"><div class="brand"><span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span><h1>机加工过程检验模板 · 检验报告</h1><div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IPQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div></div><div class="body"><div class="watermark">DRAFT · IPQC · 草稿</div><div class="meta"><div><b>检验模板：</b>{{ .TemplateName }}</div><div><b>检验单号：</b>{{ .InspectionNo }}</div><div><b>类型：</b>{{ .InspectionType }}</div><div><b>检验日期：</b>{{ .InspectionDate }}</div><div><b>缺陷数：</b>{{ .DefectCount }}</div><div><b>状态：</b>{{ .Result }}</div><div><b>操作员：</b>{{ .Operator or "-" }}</div><div><b>批次：</b>{{ .Batch or "-" }}</div><div><b>备注：</b>{{ .Remark or "-" }}</div></div><section class="panel"><h3>测量数据（Measurements）</h3><table class="main"><thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead><tbody>{{ range .Fields }}<tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}"><td>{{ .Label }}</td><td><code>{{ .Key }}</code></td><td class="value">{{ .Value }}</td><td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td></tr>{{ end }}</tbody></table></section><section class="panel"><h3>关键项目数值（Bar Chart 占位）</h3><div class="chart-svg-wrap"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none"><rect x="0" y="0" width="520" height="120" fill="#fafbfc"/><line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/><g fill="#00B42A"><rect x="30"  y="70" width="50" height="35" rx="2"/><rect x="110" y="55" width="50" height="50" rx="2"/><rect x="190" y="30" width="50" height="75" rx="2"/><rect x="270" y="80" width="50" height="25" rx="2"/><rect x="350" y="40" width="50" height="65" rx="2"/><rect x="430" y="62" width="50" height="43" rx="2"/></g><g font-size="10" fill="#4e5969" text-anchor="middle"><text x="55" y="116">P1</text><text x="135" y="116">P2</text><text x="215" y="116">P3</text><text x="295" y="116">P4</text><text x="375" y="116">P5</text><text x="455" y="116">P6</text></g></svg></div><p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p></section><section class="panel"><h3>过程步骤记录</h3><ol class="steps"><li>首件确认：<strong>{{ .FirstArticle or "N/A" }}</strong></li><li>过程巡检（每 {{ .Interval or "2" }} 小时一次）</li><li>异常反馈与处置：{{ .Disposition or "-" }}</li><li>完工交接：{{ .Handover or "-" }}</li></ol></section><section class="panel"><h3>备注</h3><div class="remark">{{ .Remark }}</div></section><div class="signature"><div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div><div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div><div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div></div><div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div></div></div></body></html>', 0, 1, 1, '机加工,CNC,IPQC,过程', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 7. 焊接过程检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IPQC-WELDING-001', '焊接过程检验模板', 'IPQC',
   '适用于弧焊/点焊/气体保护焊等焊接过程巡检，覆盖焊缝外观、焊缝宽度与高度、气孔缺陷、焊接电流及预热温度等，控制焊接质量与工艺参数。',
   'preset',
   '{"fields":[{"key":"weld_appearance","type":"boolean","label":"焊缝外观","required":false},{"key":"weld_width","type":"number","label":"焊缝宽度","required":false,"min":2,"max":8,"unit":"mm"},{"key":"weld_height","type":"number","label":"焊缝高度","required":false,"min":0,"max":3,"unit":"mm"},{"key":"porosity_defect","type":"select","label":"气孔缺陷","required":false,"options":["无","少量","超标"]},{"key":"welding_current","type":"number","label":"焊接电流","required":false,"unit":"A"},{"key":"preheat_temperature","type":"number","label":"预热温度","required":false,"unit":"℃"}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"焊接过程检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IPQC · 日期 {{.InspectionDate}}","themeColor":"#00B42A"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#00B42A"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>焊接过程检验模板 · 检验报告</title>
<style>
:root{--c:#00B42A;--c-light:#00B42A15;--c-border:#00B42A40;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>焊接过程检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IPQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#00B42A">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>过程步骤记录</h3>
  <ol class="steps">
    <li>首件确认：<strong>{{ .FirstArticle or "N/A" }}</strong></li>
    <li>过程巡检（每 {{ .Interval or "2" }} 小时一次）</li>
    <li>异常反馈与处置：{{ .Disposition or "-" }}</li>
    <li>完工交接：{{ .Handover or "-" }}</li>
  </ol>
</section><section class="panel">
  <h3>关键工序控制图（X-bar）</h3>
  <div class="chart-svg-wrap">
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 180" preserveAspectRatio="none" aria-label="control-chart">
      <defs>
        <linearGradient id="gctl" x1="0" x2="0" y1="0" y2="1">
          <stop offset="0%" stop-color="#00B42A" stop-opacity="0.25"/>
          <stop offset="100%" stop-color="#00B42A" stop-opacity="0"/>
        </linearGradient>
      </defs>
      <rect x="0" y="0" width="520" height="180" fill="url(#gctl)"/>
      <!-- 坐标轴 -->
      <line x1="40" y1="150" x2="510" y2="150" stroke="#888" stroke-width="1"/>
      <line x1="40" y1="20"  x2="40"  y2="150" stroke="#888" stroke-width="1"/>
      <!-- UCL / LCL / CL 三条参考线 -->
      <line x1="40" y1="40"  x2="510" y2="40"  stroke="#F53F3F" stroke-dasharray="4 3" stroke-width="1.2"/>
      <text x="6"  y="44" font-size="10" fill="#F53F3F">UCL</text>
      <line x1="40" y1="85"  x2="510" y2="85"  stroke="#00B42A" stroke-width="1.4"/>
      <text x="6"  y="89" font-size="10" fill="#00B42A">CL</text>
      <line x1="40" y1="130" x2="510" y2="130" stroke="#F7BA1E" stroke-dasharray="4 3" stroke-width="1.2"/>
      <text x="6"  y="134" font-size="10" fill="#F7BA1E">LCL</text>
      <!-- 10 个数据点（占位）；Go 模板渲染时可由后端传入真实数值 -->
      <polyline fill="none" stroke="#00B42A" stroke-width="2"
                points="60,90 110,78 160,95 210,82 260,88 310,92 360,75 410,96 460,80 510,86"/>
      <g fill="#00B42A">
        <circle cx="60"  cy="90" r="3"/><circle cx="110" cy="78" r="3"/><circle cx="160" cy="95" r="3"/>
        <circle cx="210" cy="82" r="3"/><circle cx="260" cy="88" r="3"/><circle cx="310" cy="92" r="3"/>
        <circle cx="360" cy="75" r="3"/><circle cx="410" cy="96" r="3"/><circle cx="460" cy="80" r="3"/>
        <circle cx="510" cy="86" r="3"/>
      </g>
    </svg>
  </div>
  <p class="hint">说明：控制图参考线可按工艺参数自定义；数据点占位由 Go 模板运行时替换。</p>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '焊接,IPQC,过程', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 8. 涂装过程检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'IPQC-COATING-001', '涂装过程检验模板', 'IPQC',
   '适用于喷涂/电泳/烤漆等涂装过程巡检，覆盖涂层外观、膜厚、色差、附着力、干燥时间及温湿度环境等，确保涂层质量与工艺环境达标。',
   'preset',
   '{"fields":[{"key":"coating_appearance","type":"boolean","label":"涂层外观","required":false},{"key":"film_thickness","type":"number","label":"膜厚","required":false,"min":20,"max":120,"unit":"μm"},{"key":"color_difference_de","type":"number","label":"色差ΔE","required":false,"min":0,"max":3,"unit":"ΔE"},{"key":"adhesion","type":"select","label":"附着力","required":false,"options":["0级","1级","2级","3级","4级","5级"]},{"key":"drying_time","type":"number","label":"干燥时间","required":false,"unit":"min"},{"key":"ambient_temperature","type":"number","label":"环境温度","required":false,"unit":"℃"},{"key":"ambient_humidity","type":"number","label":"环境湿度","required":false,"unit":"%"}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"涂装过程检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 IPQC · 日期 {{.InspectionDate}}","themeColor":"#00B42A"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#00B42A"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>涂装过程检验模板 · 检验报告</title>
<style>
:root{--c:#00B42A;--c-light:#00B42A15;--c-border:#00B42A40;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>涂装过程检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：IPQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#00B42A">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>过程步骤记录</h3>
  <ol class="steps">
    <li>首件确认：<strong>{{ .FirstArticle or "N/A" }}</strong></li>
    <li>过程巡检（每 {{ .Interval or "2" }} 小时一次）</li>
    <li>异常反馈与处置：{{ .Disposition or "-" }}</li>
    <li>完工交接：{{ .Handover or "-" }}</li>
  </ol>
</section><section class="panel panel-qr">
  <h3>追溯二维码</h3>
  <div class="qr-wrap">
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 21 21" shape-rendering="crispEdges"
         width="140" height="140" aria-label="qrcode" fill="#00B42A">
      <rect x="0" y="0" width="21" height="21" fill="#ffffff"/>
      <rect x="0" y="0" width="1" height="1"/><rect x="1" y="0" width="1" height="1"/><rect x="2" y="0" width="1" height="1"/><rect x="3" y="0" width="1" height="1"/><rect x="4" y="0" width="1" height="1"/><rect x="5" y="0" width="1" height="1"/><rect x="6" y="0" width="1" height="1"/><rect x="9" y="0" width="1" height="1"/><rect x="12" y="0" width="1" height="1"/><rect x="14" y="0" width="1" height="1"/><rect x="15" y="0" width="1" height="1"/><rect x="16" y="0" width="1" height="1"/><rect x="17" y="0" width="1" height="1"/><rect x="18" y="0" width="1" height="1"/><rect x="19" y="0" width="1" height="1"/><rect x="20" y="0" width="1" height="1"/>
      <rect x="0" y="1" width="1" height="1"/><rect x="6" y="1" width="1" height="1"/><rect x="7" y="1" width="1" height="1"/><rect x="10" y="1" width="1" height="1"/><rect x="13" y="1" width="1" height="1"/><rect x="14" y="1" width="1" height="1"/><rect x="20" y="1" width="1" height="1"/>
      <rect x="0" y="2" width="1" height="1"/><rect x="2" y="2" width="1" height="1"/><rect x="3" y="2" width="1" height="1"/><rect x="4" y="2" width="1" height="1"/><rect x="6" y="2" width="1" height="1"/><rect x="8" y="2" width="1" height="1"/><rect x="11" y="2" width="1" height="1"/><rect x="14" y="2" width="1" height="1"/><rect x="16" y="2" width="1" height="1"/><rect x="17" y="2" width="1" height="1"/><rect x="18" y="2" width="1" height="1"/><rect x="20" y="2" width="1" height="1"/>
      <rect x="0" y="3" width="1" height="1"/><rect x="2" y="3" width="1" height="1"/><rect x="3" y="3" width="1" height="1"/><rect x="4" y="3" width="1" height="1"/><rect x="6" y="3" width="1" height="1"/><rect x="9" y="3" width="1" height="1"/><rect x="12" y="3" width="1" height="1"/><rect x="14" y="3" width="1" height="1"/><rect x="16" y="3" width="1" height="1"/><rect x="17" y="3" width="1" height="1"/><rect x="18" y="3" width="1" height="1"/><rect x="20" y="3" width="1" height="1"/>
      <rect x="0" y="4" width="1" height="1"/><rect x="2" y="4" width="1" height="1"/><rect x="3" y="4" width="1" height="1"/><rect x="4" y="4" width="1" height="1"/><rect x="6" y="4" width="1" height="1"/><rect x="7" y="4" width="1" height="1"/><rect x="10" y="4" width="1" height="1"/><rect x="13" y="4" width="1" height="1"/><rect x="14" y="4" width="1" height="1"/><rect x="16" y="4" width="1" height="1"/><rect x="17" y="4" width="1" height="1"/><rect x="18" y="4" width="1" height="1"/><rect x="20" y="4" width="1" height="1"/>
      <rect x="0" y="5" width="1" height="1"/><rect x="6" y="5" width="1" height="1"/><rect x="8" y="5" width="1" height="1"/><rect x="11" y="5" width="1" height="1"/><rect x="14" y="5" width="1" height="1"/><rect x="20" y="5" width="1" height="1"/>
      <rect x="0" y="6" width="1" height="1"/><rect x="1" y="6" width="1" height="1"/><rect x="2" y="6" width="1" height="1"/><rect x="3" y="6" width="1" height="1"/><rect x="4" y="6" width="1" height="1"/><rect x="5" y="6" width="1" height="1"/><rect x="6" y="6" width="1" height="1"/><rect x="9" y="6" width="1" height="1"/><rect x="12" y="6" width="1" height="1"/><rect x="14" y="6" width="1" height="1"/><rect x="15" y="6" width="1" height="1"/><rect x="16" y="6" width="1" height="1"/><rect x="17" y="6" width="1" height="1"/><rect x="18" y="6" width="1" height="1"/><rect x="19" y="6" width="1" height="1"/><rect x="20" y="6" width="1" height="1"/>
      <rect x="1" y="7" width="1" height="1"/><rect x="4" y="7" width="1" height="1"/><rect x="7" y="7" width="1" height="1"/><rect x="10" y="7" width="1" height="1"/><rect x="13" y="7" width="1" height="1"/><rect x="16" y="7" width="1" height="1"/><rect x="19" y="7" width="1" height="1"/>
      <rect x="2" y="8" width="1" height="1"/><rect x="5" y="8" width="1" height="1"/><rect x="8" y="8" width="1" height="1"/><rect x="11" y="8" width="1" height="1"/><rect x="14" y="8" width="1" height="1"/><rect x="17" y="8" width="1" height="1"/><rect x="20" y="8" width="1" height="1"/>
      <rect x="0" y="9" width="1" height="1"/><rect x="3" y="9" width="1" height="1"/><rect x="6" y="9" width="1" height="1"/><rect x="9" y="9" width="1" height="1"/><rect x="12" y="9" width="1" height="1"/><rect x="15" y="9" width="1" height="1"/><rect x="18" y="9" width="1" height="1"/>
      <rect x="1" y="10" width="1" height="1"/><rect x="4" y="10" width="1" height="1"/><rect x="7" y="10" width="1" height="1"/><rect x="10" y="10" width="1" height="1"/><rect x="13" y="10" width="1" height="1"/><rect x="16" y="10" width="1" height="1"/><rect x="19" y="10" width="1" height="1"/>
      <rect x="2" y="11" width="1" height="1"/><rect x="5" y="11" width="1" height="1"/><rect x="8" y="11" width="1" height="1"/><rect x="11" y="11" width="1" height="1"/><rect x="14" y="11" width="1" height="1"/><rect x="17" y="11" width="1" height="1"/><rect x="20" y="11" width="1" height="1"/>
      <rect x="0" y="12" width="1" height="1"/><rect x="3" y="12" width="1" height="1"/><rect x="6" y="12" width="1" height="1"/><rect x="9" y="12" width="1" height="1"/><rect x="12" y="12" width="1" height="1"/><rect x="15" y="12" width="1" height="1"/><rect x="18" y="12" width="1" height="1"/>
      <rect x="1" y="13" width="1" height="1"/><rect x="4" y="13" width="1" height="1"/><rect x="7" y="13" width="1" height="1"/><rect x="10" y="13" width="1" height="1"/><rect x="13" y="13" width="1" height="1"/><rect x="16" y="13" width="1" height="1"/><rect x="19" y="13" width="1" height="1"/>
      <rect x="0" y="14" width="1" height="1"/><rect x="1" y="14" width="1" height="1"/><rect x="2" y="14" width="1" height="1"/><rect x="3" y="14" width="1" height="1"/><rect x="4" y="14" width="1" height="1"/><rect x="5" y="14" width="1" height="1"/><rect x="6" y="14" width="1" height="1"/><rect x="8" y="14" width="1" height="1"/><rect x="11" y="14" width="1" height="1"/><rect x="14" y="14" width="1" height="1"/><rect x="17" y="14" width="1" height="1"/><rect x="20" y="14" width="1" height="1"/>
      <rect x="0" y="15" width="1" height="1"/><rect x="6" y="15" width="1" height="1"/><rect x="9" y="15" width="1" height="1"/><rect x="12" y="15" width="1" height="1"/><rect x="15" y="15" width="1" height="1"/><rect x="18" y="15" width="1" height="1"/>
      <rect x="0" y="16" width="1" height="1"/><rect x="2" y="16" width="1" height="1"/><rect x="3" y="16" width="1" height="1"/><rect x="4" y="16" width="1" height="1"/><rect x="6" y="16" width="1" height="1"/><rect x="7" y="16" width="1" height="1"/><rect x="10" y="16" width="1" height="1"/><rect x="13" y="16" width="1" height="1"/><rect x="16" y="16" width="1" height="1"/><rect x="19" y="16" width="1" height="1"/>
      <rect x="0" y="17" width="1" height="1"/><rect x="2" y="17" width="1" height="1"/><rect x="3" y="17" width="1" height="1"/><rect x="4" y="17" width="1" height="1"/><rect x="6" y="17" width="1" height="1"/><rect x="8" y="17" width="1" height="1"/><rect x="11" y="17" width="1" height="1"/><rect x="14" y="17" width="1" height="1"/><rect x="17" y="17" width="1" height="1"/><rect x="20" y="17" width="1" height="1"/>
      <rect x="0" y="18" width="1" height="1"/><rect x="2" y="18" width="1" height="1"/><rect x="3" y="18" width="1" height="1"/><rect x="4" y="18" width="1" height="1"/><rect x="6" y="18" width="1" height="1"/><rect x="9" y="18" width="1" height="1"/><rect x="12" y="18" width="1" height="1"/><rect x="15" y="18" width="1" height="1"/><rect x="18" y="18" width="1" height="1"/>
      <rect x="0" y="19" width="1" height="1"/><rect x="6" y="19" width="1" height="1"/><rect x="7" y="19" width="1" height="1"/><rect x="10" y="19" width="1" height="1"/><rect x="13" y="19" width="1" height="1"/><rect x="16" y="19" width="1" height="1"/><rect x="19" y="19" width="1" height="1"/>
      <rect x="0" y="20" width="1" height="1"/><rect x="1" y="20" width="1" height="1"/><rect x="2" y="20" width="1" height="1"/><rect x="3" y="20" width="1" height="1"/><rect x="4" y="20" width="1" height="1"/><rect x="5" y="20" width="1" height="1"/><rect x="6" y="20" width="1" height="1"/><rect x="8" y="20" width="1" height="1"/><rect x="11" y="20" width="1" height="1"/><rect x="14" y="20" width="1" height="1"/><rect x="17" y="20" width="1" height="1"/><rect x="20" y="20" width="1" height="1"/>
    </svg>
    <div class="qr-meta">
      <p><strong>检验单号：</strong>{{ .InspectionNo }}</p>
      <p><strong>模板：</strong>{{ .TemplateName }}</p>
      <p><strong>生成时间：</strong>{{ .GeneratedAt }}</p>
      <p class="hint">扫描二维码可跳转检验记录详情页（占位 SVG，实际由后端生成真实 QR）。</p>
    </div>
  </div>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '涂装,喷涂,IPQC,过程', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- =====================================================================
-- 三、FQC 成品终检模板（3 个）
-- =====================================================================

-- 9. 电子产品终检模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'FQC-ELEC-001', '电子产品终检模板', 'FQC',
   '适用于电子类成品的最终检验，覆盖外观、功能、通电、绝缘耐压、电磁兼容及包装等，并强制录入序列号扫码以实现成品追溯。',
   'preset',
   '{"fields":[{"key":"appearance_check","type":"boolean","label":"外观检查","required":false},{"key":"function_test","type":"boolean","label":"功能测试","required":false},{"key":"power_on_test","type":"boolean","label":"通电测试","required":false},{"key":"insulation_resistance","type":"number","label":"绝缘电阻","required":false,"min":2,"max":1000,"unit":"MΩ"},{"key":"withstand_voltage","type":"number","label":"耐压测试","required":false,"unit":"V"},{"key":"emc","type":"boolean","label":"电磁兼容","required":false},{"key":"serial_no_scan","type":"text","label":"序列号扫码","required":true},{"key":"package_check","type":"boolean","label":"包装检查","required":false}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"电子产品终检模板","subtitle":"单号 {{.InspectionNo}} · 类型 FQC · 日期 {{.InspectionDate}}","themeColor":"#722ED1"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#722ED1"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>电子产品终检模板 · 检验报告</title>
<style>
:root{--c:#722ED1;--c-light:#722ED115;--c-border:#722ED140;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>电子产品终检模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：FQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#722ED1">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>成品外观与条码信息</h3>
  <table class="sub-table"><tbody>
    <tr><th>成品序列号</th><td>{{ .SerialNo or "-" }}</td><th>铭牌信息</th><td>{{ .Nameplate or "-" }}</td></tr>
    <tr><th>外观等级</th><td>{{ .Appearance or "-" }}</td><th>包装检查</th><td>{{ .Package or "-" }}</td></tr>
  </tbody></table>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '电子,成品,FQC,终检', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 10. 机械产品终检模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'FQC-MECH-001', '机械产品终检模板', 'FQC',
   '适用于机械类成品的最终检验，覆盖外观、装配尺寸、运动灵活性、密封性、噪音、负载及铭牌信息等，确保机械产品装配与性能达标。',
   'preset',
   '{"fields":[{"key":"appearance_check","type":"boolean","label":"外观检查","required":false},{"key":"assembly_dimension","type":"number","label":"装配尺寸","required":false,"unit":"mm"},{"key":"motion_smoothness","type":"boolean","label":"运动灵活性","required":false},{"key":"sealing_test","type":"boolean","label":"密封性测试","required":false},{"key":"noise_level","type":"number","label":"噪音水平","required":false,"min":0,"max":85,"unit":"dB"},{"key":"load_test","type":"boolean","label":"负载测试","required":false},{"key":"nameplate_info","type":"text","label":"铭牌信息","required":true}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"机械产品终检模板","subtitle":"单号 {{.InspectionNo}} · 类型 FQC · 日期 {{.InspectionDate}}","themeColor":"#722ED1"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#722ED1"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>机械产品终检模板 · 检验报告</title>
<style>
:root{--c:#722ED1;--c-light:#722ED115;--c-border:#722ED140;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>机械产品终检模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：FQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
<div class="watermark">DRAFT · FQC · 草稿</div>    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#722ED1">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>成品外观与条码信息</h3>
  <table class="sub-table"><tbody>
    <tr><th>成品序列号</th><td>{{ .SerialNo or "-" }}</td><th>铭牌信息</th><td>{{ .Nameplate or "-" }}</td></tr>
    <tr><th>外观等级</th><td>{{ .Appearance or "-" }}</td><th>包装检查</th><td>{{ .Package or "-" }}</td></tr>
  </tbody></table>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '机械,成品,FQC,终检', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 11. 成品终检通用模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'FQC-GENERIC-001', '成品终检通用模板', 'FQC',
   '适用于各类成品的通用终检模板，覆盖外观、功能、尺寸、性能、安全及包装等通用检验项目，并记录检验员与检验日期，可作为快速建表的基线模板。',
   'preset',
   '{"fields":[{"key":"appearance_check","type":"boolean","label":"外观检查","required":false},{"key":"function_test","type":"boolean","label":"功能测试","required":false},{"key":"dimension_measurement","type":"number","label":"尺寸测量","required":false},{"key":"performance_test","type":"boolean","label":"性能测试","required":false},{"key":"safety_check","type":"boolean","label":"安全检查","required":false},{"key":"package_check","type":"boolean","label":"包装检查","required":false},{"key":"inspector","type":"text","label":"检验员","required":true},{"key":"inspection_date","type":"date","label":"检验日期","required":false}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"成品终检通用模板","subtitle":"单号 {{.InspectionNo}} · 类型 FQC · 日期 {{.InspectionDate}}","themeColor":"#722ED1"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#722ED1"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>成品终检通用模板 · 检验报告</title>
<style>
:root{--c:#722ED1;--c-light:#722ED115;--c-border:#722ED140;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>成品终检通用模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：FQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#722ED1">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>成品外观与条码信息</h3>
  <table class="sub-table"><tbody>
    <tr><th>成品序列号</th><td>{{ .SerialNo or "-" }}</td><th>铭牌信息</th><td>{{ .Nameplate or "-" }}</td></tr>
    <tr><th>外观等级</th><td>{{ .Appearance or "-" }}</td><th>包装检查</th><td>{{ .Package or "-" }}</td></tr>
  </tbody></table>
</section><section class="panel">
  <h3>关键工序控制图（X-bar）</h3>
  <div class="chart-svg-wrap">
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 180" preserveAspectRatio="none" aria-label="control-chart">
      <defs>
        <linearGradient id="gctl" x1="0" x2="0" y1="0" y2="1">
          <stop offset="0%" stop-color="#722ED1" stop-opacity="0.25"/>
          <stop offset="100%" stop-color="#722ED1" stop-opacity="0"/>
        </linearGradient>
      </defs>
      <rect x="0" y="0" width="520" height="180" fill="url(#gctl)"/>
      <!-- 坐标轴 -->
      <line x1="40" y1="150" x2="510" y2="150" stroke="#888" stroke-width="1"/>
      <line x1="40" y1="20"  x2="40"  y2="150" stroke="#888" stroke-width="1"/>
      <!-- UCL / LCL / CL 三条参考线 -->
      <line x1="40" y1="40"  x2="510" y2="40"  stroke="#F53F3F" stroke-dasharray="4 3" stroke-width="1.2"/>
      <text x="6"  y="44" font-size="10" fill="#F53F3F">UCL</text>
      <line x1="40" y1="85"  x2="510" y2="85"  stroke="#722ED1" stroke-width="1.4"/>
      <text x="6"  y="89" font-size="10" fill="#722ED1">CL</text>
      <line x1="40" y1="130" x2="510" y2="130" stroke="#F7BA1E" stroke-dasharray="4 3" stroke-width="1.2"/>
      <text x="6"  y="134" font-size="10" fill="#F7BA1E">LCL</text>
      <!-- 10 个数据点（占位）；Go 模板渲染时可由后端传入真实数值 -->
      <polyline fill="none" stroke="#722ED1" stroke-width="2"
                points="60,90 110,78 160,95 210,82 260,88 310,92 360,75 410,96 460,80 510,86"/>
      <g fill="#722ED1">
        <circle cx="60"  cy="90" r="3"/><circle cx="110" cy="78" r="3"/><circle cx="160" cy="95" r="3"/>
        <circle cx="210" cy="82" r="3"/><circle cx="260" cy="88" r="3"/><circle cx="310" cy="92" r="3"/>
        <circle cx="360" cy="75" r="3"/><circle cx="410" cy="96" r="3"/><circle cx="460" cy="80" r="3"/>
        <circle cx="510" cy="86" r="3"/>
      </g>
    </svg>
  </div>
  <p class="hint">说明：控制图参考线可按工艺参数自定义；数据点占位由 Go 模板运行时替换。</p>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '通用,成品,FQC,终检', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- =====================================================================
-- 四、OQC 出货检验模板（2 个）
-- =====================================================================

-- 12. 出货检验通用模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'OQC-SHIP-001', '出货检验通用模板', 'OQC',
   '适用于成品出货前的通用检验，覆盖产品外观、数量核对、包装完整性、标签信息、随附文件及存储条件等，并强制记录发货日期，确保出货合规。',
   'preset',
   '{"fields":[{"key":"product_appearance","type":"boolean","label":"产品外观","required":false},{"key":"quantity_check","type":"boolean","label":"数量核对","required":false},{"key":"package_integrity","type":"boolean","label":"包装完整性","required":false},{"key":"label_info","type":"boolean","label":"标签信息","required":false},{"key":"attached_documents","type":"boolean","label":"随附文件","required":false},{"key":"storage_condition","type":"select","label":"存储条件","required":false,"options":["合格","不合格"]},{"key":"ship_date","type":"date","label":"发货日期","required":true}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"出货检验通用模板","subtitle":"单号 {{.InspectionNo}} · 类型 OQC · 日期 {{.InspectionDate}}","themeColor":"#FF7D00"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#FF7D00"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>出货检验通用模板 · 检验报告</title>
<style>
:root{--c:#FF7D00;--c-light:#FF7D0015;--c-border:#FF7D0040;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>出货检验通用模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：OQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#FF7D00">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>装箱单 / 外箱标签</h3>
  <table class="sub-table"><tbody>
    <tr><th>订单号</th><td>{{ .OrderNo or "-" }}</td><th>外箱数量</th><td>{{ .Cartons or "-" }}</td></tr>
    <tr><th>随附文件</th><td>{{ .Attached or "-" }}</td><th>发货日期</th><td>{{ .ShipDate or "-" }}</td></tr>
    <tr><th>外箱标签</th><td colspan="3">{{ .LabelInfo or "-" }}</td></tr>
  </tbody></table>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '通用,出货,OQC', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- 13. 包装出货检验模板
INSERT INTO quality_templates
  (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version, created_at, updated_at)
VALUES
  (UUID(), 'OQC-PACK-001', '包装出货检验模板', 'OQC',
   '适用于出货包装的专项检验，覆盖外箱外观、内衬完整性、防潮措施、标识清晰、堆码测试、跌落测试及包装规格等，保障运输过程包装可靠性。',
   'preset',
   '{"fields":[{"key":"carton_appearance","type":"boolean","label":"外箱外观","required":false},{"key":"liner_integrity","type":"boolean","label":"内衬完整性","required":false},{"key":"moisture_proof","type":"boolean","label":"防潮措施","required":false},{"key":"label_clarity","type":"boolean","label":"标识清晰","required":false},{"key":"stacking_test","type":"boolean","label":"堆码测试","required":false},{"key":"drop_test","type":"select","label":"跌落测试","required":false,"options":["合格","不合格"]},{"key":"package_spec","type":"number","label":"包装规格","required":false,"unit":"mm"}]}',
   '{"components":[{"id":"h1","type":"header","props":{"title":"包装出货检验模板","subtitle":"单号 {{.InspectionNo}} · 类型 OQC · 日期 {{.InspectionDate}}","themeColor":"#FF7D00"}},{"id":"g1","type":"meta_grid","props":{"cells":[["检验模板","{{.TemplateName}}"],["检验单号","{{.InspectionNo}}"],["类型","{{.InspectionType}}"],["日期","{{.InspectionDate}}"],["缺陷数","{{.DefectCount}}"],["状态","{{.Result}}"]]}},{"id":"t1","type":"measurements_table","props":{"title":"测量数据"}},{"id":"c1","type":"chart","props":{"title":"关键项目数值","chartType":"bar","seriesKey":"Measurements","color":"#FF7D00"}},{"id":"s1","type":"section","props":{"title":"备注","text":"{{.Remark}}"}},{"id":"sig1","type":"signature","props":{"title":"签章区","labels":["质检员","审核","批准"]}},{"id":"f1","type":"footer","props":{"text":"自动生成 · {{.GeneratedAt}}"}}]}', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"/>
<title>包装出货检验模板 · 检验报告</title>
<style>
:root{--c:#FF7D00;--c-light:#FF7D0015;--c-border:#FF7D0040;}
*{box-sizing:border-box;}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
     color:#1d2129;background:#f7f8fa;margin:0;padding:24px;line-height:1.6;}
.wrap{max-width:960px;margin:0 auto;background:#fff;border:1px solid #e5e6eb;border-radius:10px;
      overflow:hidden;box-shadow:0 2px 10px rgba(0,0,0,.04);}
.brand{background:var(--c);color:#fff;padding:18px 24px;}
.brand h1{margin:0 0 4px 0;font-size:22px;font-weight:600;}
.brand .sub{font-size:13px;opacity:.92;}
.brand .pass-badge{float:right;background:rgba(255,255,255,.18);padding:4px 10px;border-radius:12px;font-size:12px;}
.body{padding:20px 24px 28px 24px;position:relative;}
.meta{display:grid;grid-template-columns:repeat(3,1fr);gap:10px 16px;padding:14px 16px;
      background:var(--c-light);border:1px solid var(--c-border);border-radius:8px;margin-bottom:18px;}
.meta div{font-size:13px;}
.meta div b{display:inline-block;min-width:70px;color:#4e5969;font-weight:600;}
.panel{border:1px solid #e5e6eb;border-radius:8px;padding:14px 16px;margin-bottom:16px;}
.panel h3{margin:0 0 10px 0;font-size:15px;color:var(--c);border-left:4px solid var(--c);padding-left:8px;}
table.main{width:100%;border-collapse:collapse;font-size:13px;}
table.main th,table.main td{border:1px solid #e5e6eb;padding:8px 10px;text-align:left;}
table.main th{background:var(--c-light);color:#1d2129;font-weight:600;}
table.main tr.num td:first-child{color:#4e5969;}
table.main tr.ok td.value{color:#00732f;font-weight:600;}
table.main tr.ng td.value{color:#cb2634;font-weight:600;}
table.sub-table{width:100%;border-collapse:collapse;font-size:13px;}
table.sub-table th,table.sub-table td{border:1px solid #e5e6eb;padding:6px 10px;}
table.sub-table th{background:#fafbfc;color:#4e5969;font-weight:600;width:25%;}
.hint{color:#86909c;font-size:12px;margin-top:8px;}
.steps{margin:0;padding-left:18px;font-size:13px;color:#1d2129;}
.steps li{margin-bottom:6px;}
.chart-svg-wrap{border:1px dashed #e5e6eb;border-radius:6px;padding:6px;background:#fafbfc;}
.chart-svg-wrap svg{width:100%;height:auto;display:block;}
.qr-wrap{display:flex;gap:18px;align-items:center;}
.qr-wrap svg{border:1px solid #e5e6eb;border-radius:4px;background:#fff;}
.qr-meta{flex:1;font-size:13px;}
.qr-meta p{margin:4px 0;}
.remark{background:#fafbfc;border-left:4px solid var(--c);padding:10px 14px;border-radius:4px;
        font-size:13px;color:#4e5969;min-height:48px;white-space:pre-wrap;}
.signature{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:12px;}
.signature .sig-cell{border:1px dashed #c9cdd4;border-radius:6px;padding:14px;text-align:center;color:#4e5969;font-size:13px;}
.signature .sig-cell .label{font-weight:600;color:#1d2129;}
.signature .sig-cell .line{border-top:1px solid #4e5969;margin:40px auto 6px;width:60%;}
.footer{margin-top:16px;font-size:12px;color:#86909c;text-align:center;padding:10px;border-top:1px solid #e5e6eb;}
.watermark{position:absolute;top:40%;left:50%;transform:translate(-50%,-50%) rotate(-22deg);
           font-size:120px;font-weight:800;color:#f53f3f;opacity:.08;letter-spacing:8px;pointer-events:none;}
@media print{body{background:#fff;padding:0;}.wrap{box-shadow:none;border:0;}}
</style>
</head>
<body>
<div class="wrap">
  <div class="brand">
    <span class="pass-badge">{{ if .Pass }}PASS · 合格{{ else }}FAIL · 不合格{{ end }}</span>
    <h1>包装出货检验模板 · 检验报告</h1>
    <div class="sub">检验单号：{{ .InspectionNo }} &nbsp;|&nbsp; 类型：OQC &nbsp;|&nbsp; 日期：{{ .InspectionDate }}</div>
  </div>
  <div class="body">
<div class="watermark">DRAFT · OQC · 草稿</div>    <div class="meta">
      <div><b>检验模板：</b>{{ .TemplateName }}</div>
      <div><b>检验单号：</b>{{ .InspectionNo }}</div>
      <div><b>类型：</b>{{ .InspectionType }}</div>
      <div><b>检验日期：</b>{{ .InspectionDate }}</div>
      <div><b>缺陷数：</b>{{ .DefectCount }}</div>
      <div><b>状态：</b>{{ .Result }}</div>
      <div><b>操作员：</b>{{ .Operator or "-" }}</div>
      <div><b>批次：</b>{{ .Batch or "-" }}</div>
      <div><b>备注：</b>{{ .Remark or "-" }}</div>
    </div>

    <section class="panel">
      <h3>测量数据（Measurements）</h3>
      <table class="main">
        <thead><tr><th style="width:26%">字段</th><th style="width:20%">键名</th><th style="width:34%">测量值</th><th style="width:20%">判定</th></tr></thead>
        <tbody>
{{ range .Fields }}
          <tr class="{{ if .Pass }}ok{{ else }}ng{{ end }}">
            <td>{{ .Label }}</td>
            <td><code>{{ .Key }}</code></td>
            <td class="value">{{ .Value }}</td>
            <td>{{ if .Pass }}合格{{ else }}不合格{{ end }}</td>
          </tr>
{{ end }}
        </tbody>
      </table>
    </section>

    <section class="panel">
      <h3>关键项目数值（Bar Chart 占位）</h3>
      <div class="chart-svg-wrap">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 120" preserveAspectRatio="none" aria-label="bar-chart">
          <rect x="0" y="0" width="520" height="120" fill="#fafbfc"/>
          <line x1="0" y1="105" x2="520" y2="105" stroke="#c9cdd4"/>
          <g fill="#FF7D00">
            <rect x="30"  y="70" width="50" height="35" rx="2"/>
            <rect x="110" y="55" width="50" height="50" rx="2"/>
            <rect x="190" y="30" width="50" height="75" rx="2"/>
            <rect x="270" y="80" width="50" height="25" rx="2"/>
            <rect x="350" y="40" width="50" height="65" rx="2"/>
            <rect x="430" y="62" width="50" height="43" rx="2"/>
          </g>
          <g font-size="10" fill="#4e5969" text-anchor="middle">
            <text x="55"  y="116">P1</text>
            <text x="135" y="116">P2</text>
            <text x="215" y="116">P3</text>
            <text x="295" y="116">P4</text>
            <text x="375" y="116">P5</text>
            <text x="455" y="116">P6</text>
          </g>
        </svg>
      </div>
      <p class="hint">图表占位：真实数据将由 Go 模板渲染时根据 Measurements 填充生成。</p>
    </section>

<section class="panel">
  <h3>装箱单 / 外箱标签</h3>
  <table class="sub-table"><tbody>
    <tr><th>订单号</th><td>{{ .OrderNo or "-" }}</td><th>外箱数量</th><td>{{ .Cartons or "-" }}</td></tr>
    <tr><th>随附文件</th><td>{{ .Attached or "-" }}</td><th>发货日期</th><td>{{ .ShipDate or "-" }}</td></tr>
    <tr><th>外箱标签</th><td colspan="3">{{ .LabelInfo or "-" }}</td></tr>
  </tbody></table>
</section>
    <section class="panel">
      <h3>备注</h3>
      <div class="remark">{{ .Remark }}</div>
    </section>

    <div class="signature">
      <div class="sig-cell"><div class="label">质检员</div><div class="line"></div>日期：{{ .InspectionDate }}</div>
      <div class="sig-cell"><div class="label">审  核</div><div class="line"></div>日期：____________</div>
      <div class="sig-cell"><div class="label">批  准</div><div class="line"></div>日期：____________</div>
    </div>

    <div class="footer">本报告由制造质量管理系统自动生成 · {{ .GeneratedAt }} · 仅供参考</div>
  </div>
</div>
</body>
</html>', 0, 1, 1, '包装,出货,OQC', 1, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  template_name    = VALUES(template_name),
  template_type    = VALUES(template_type),
  description      = VALUES(description),
  category         = VALUES(category),
  schema_definition= VALUES(schema_definition),
  layout_config    = VALUES(layout_config),
  html_template    = VALUES(html_template),
  is_preset        = VALUES(is_preset),
  is_active        = VALUES(is_active),
  tags             = VALUES(tags),
  version          = VALUES(version),
  updated_at       = NOW(3);

-- =====================================================================
-- 完成：共预置 13 个检验模板（IQC 4 + IPQC 4 + FQC 3 + OQC 2）
-- =====================================================================
