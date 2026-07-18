// assets/charts.js — BOM V6.1 优化方案图表
(function() {
  var style = getComputedStyle(document.documentElement);
  var accent  = style.getPropertyValue('--accent').trim();   // #b94f1f
  var accent2 = style.getPropertyValue('--accent2').trim();  // #2c5f3f
  var accent3 = style.getPropertyValue('--accent3').trim();  // #1e4a7a
  var warn    = style.getPropertyValue('--warn').trim();     // #c0820a
  var err     = style.getPropertyValue('--err').trim();      // #b1342a
  var ink     = style.getPropertyValue('--ink').trim();      // #1f1d18
  var muted   = style.getPropertyValue('--muted').trim();    // #6b675e
  var rule    = style.getPropertyValue('--rule').trim();     // #d9d4c5
  var bg2     = style.getPropertyValue('--bg2').trim();      // #ffffff
  var bg3     = style.getPropertyValue('--bg3').trim();      // #eeece4

  // ---- Chart: 五大设计决策的影响范围与权衡 (Radar) ----
  var chartDecisions = echarts.init(document.getElementById('chart-decisions'), null, { renderer: 'svg' });
  chartDecisions.setOption({
    animation: false,
    tooltip: { trigger: 'item', appendToBody: true },
    legend: {
      data: ['四级 BOM', '10 项目差异', '版本管理', '工艺关联', '替代料'],
      bottom: 0,
      textStyle: { color: muted, fontSize: 11 }
    },
    radar: {
      indicator: [
        { name: '实施成本', max: 100 },
        { name: '业务价值', max: 100 },
        { name: '可扩展性', max: 100 },
        { name: '数据迁移', max: 100 },
        { name: '前端改动', max: 100 }
      ],
      center: ['50%', '48%'],
      radius: '65%',
      splitArea: { areaStyle: { color: [bg2, bg3] } },
      axisName: { color: ink, fontSize: 11 }
    },
    series: [{
      type: 'radar',
      data: [
        { name: '四级 BOM',     value: [65, 90, 85, 70, 60], lineStyle: { color: accent },  areaStyle: { color: accent + '33' } },
        { name: '10 项目差异',  value: [50, 95, 80, 40, 75], lineStyle: { color: accent2 }, areaStyle: { color: accent2 + '33' } },
        { name: '版本管理',     value: [40, 75, 90, 50, 55], lineStyle: { color: accent3 }, areaStyle: { color: accent3 + '33' } },
        { name: '工艺关联',     value: [55, 70, 60, 45, 65], lineStyle: { color: warn },    areaStyle: { color: warn + '33' } },
        { name: '替代料',       value: [35, 65, 80, 30, 40], lineStyle: { color: err },     areaStyle: { color: err + '33' } }
      ]
    }]
  });
  window.addEventListener('resize', function() { chartDecisions.resize(); });

  // ---- Chart: BOM 验收矩阵 (Grouped Bar) ----
  var chartMatrix = echarts.init(document.getElementById('chart-matrix'), null, { renderer: 'svg' });
  chartMatrix.setOption({
    animation: false,
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' }, appendToBody: true },
    legend: { data: ['用例数', '通过率', '关键路径'], top: 0, textStyle: { color: muted, fontSize: 11 } },
    grid: { left: 60, right: 60, top: 50, bottom: 40 },
    xAxis: {
      type: 'category',
      data: ['业务流', '数据流', '逻辑流', '人性化', '迁移回归'],
      axisLine: { lineStyle: { color: rule } },
      axisLabel: { color: ink, fontSize: 12 }
    },
    yAxis: [
      { type: 'value', name: '用例数', position: 'left', axisLine: { lineStyle: { color: rule } }, axisLabel: { color: muted, fontSize: 10 }, splitLine: { lineStyle: { color: bg3 } } },
      { type: 'value', name: '通过率 %', position: 'right', max: 100, axisLine: { lineStyle: { color: rule } }, axisLabel: { color: muted, fontSize: 10 }, splitLine: { show: false } }
    ],
    series: [
      {
        name: '用例数', type: 'bar', yAxisIndex: 0, barWidth: 30,
        data: [6, 5, 5, 3, 4],
        itemStyle: { color: accent, borderRadius: [3, 3, 0, 0] },
        label: { show: true, position: 'top', color: ink, fontSize: 11 }
      },
      {
        name: '通过率', type: 'bar', yAxisIndex: 1, barWidth: 30,
        data: [100, 95, 90, 100, 100],
        itemStyle: { color: accent2, borderRadius: [3, 3, 0, 0] },
        label: { show: true, position: 'top', color: accent2, fontSize: 11, formatter: '{c}%' }
      },
      {
        name: '关键路径', type: 'line', yAxisIndex: 1,
        data: [4, 3, 2, 0, 1],
        symbol: 'circle', symbolSize: 9, lineStyle: { color: err, width: 2 },
        itemStyle: { color: err }
      }
    ]
  });
  window.addEventListener('resize', function() { chartMatrix.resize(); });

  // ---- Chart: 5 周排期甘特图 ----
  var chartGantt = echarts.init(document.getElementById('chart-gantt'), null, { renderer: 'svg' });
  var tasks = [
    { name: 'M1 数据库层 (3 迁移 SQL)', start: 0, end: 1, color: accent,  remark: '034/035/036 + 回填 BOM_NO' },
    { name: 'M2-A 后端 Service 层',     start: 1, end: 3, color: accent2, remark: '5 个核心方法 + 缓存策略' },
    { name: 'M2-B 后端 12 个新接口',    start: 2, end: 3, color: accent2, remark: 'GET /tree、/diff、/copy...' },
    { name: 'M3 前端 BomTreePanel 升级',start: 2, end: 4, color: accent3, remark: '通用化 + API 化' },
    { name: 'M3 前端新增 4 组件',       start: 3, end: 4, color: accent3, remark: 'Drawer / Diff / Template / Effect' },
    { name: '集成测试与 10 项目联调',   start: 3, end: 5, color: warn,    remark: '三流合一验收矩阵' },
    { name: 'UAT 与部署',               start: 4, end: 5, color: muted,   remark: '产品走查 + 文档交付' }
  ];
  var renderItem = function(params, api) {
    var cat = api.value(0);
    var start = api.coord([api.value(1), cat]);
    var end = api.coord([api.value(2), cat]);
    var height = api.size([0, 1])[1] * 0.55;
    var color = api.value(3);
    var rect = echarts.graphic.clipRectByRect({
      x: start[0], y: start[1] - height / 2,
      width: end[0] - start[0], height: height
    }, {
      x: params.coordSys.x, y: params.coordSys.y, width: params.coordSys.width, height: params.coordSys.height
    });
    return rect && {
      type: 'group',
      children: [{
        type: 'rect',
        transition: ['shape'], shape: rect, style: api.style({ fill: color, stroke: 'transparent' })
      }, {
        type: 'text',
        x: rect.x + 6, y: rect.y + height / 2 - 8,
        style: { text: api.value(4), fill: '#fff', fontSize: 10, fontWeight: 600 }
      }]
    };
  };
  chartGantt.setOption({
    animation: false,
    tooltip: {
      formatter: function(p) {
        var d = p.value;
        return '<b>' + d[0] + '</b><br/>' + d[4] + '<br/>第 ' + (d[1] + 1) + ' 周 ~ 第 ' + (d[2] + 1) + ' 周';
      },
      appendToBody: true
    },
    grid: { left: 180, right: 30, top: 30, bottom: 30, height: tasks.length * 38 },
    xAxis: {
      type: 'value', min: 0, max: 5, interval: 1,
      axisLine: { lineStyle: { color: rule } },
      axisLabel: { color: muted, fontSize: 11, formatter: '第 {value} 周' },
      splitLine: { lineStyle: { color: bg3 } }
    },
    yAxis: {
      type: 'category',
      data: tasks.map(function(t) { return t.name; }).reverse(),
      axisLine: { lineStyle: { color: rule } },
      axisLabel: { color: ink, fontSize: 11, fontWeight: 600 }
    },
    series: [{
      type: 'custom',
      renderItem: renderItem,
      encode: { x: [1, 2], y: 0 },
      data: tasks.map(function(t) { return [t.name, t.start, t.end, t.color, t.remark]; })
    }]
  });
  window.addEventListener('resize', function() { chartGantt.resize(); });
})();
