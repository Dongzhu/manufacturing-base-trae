(function () {
  'use strict';
  var style = getComputedStyle(document.documentElement);
  var accent = style.getPropertyValue('--accent').trim();
  var accent2 = style.getPropertyValue('--accent2').trim();
  var ink = style.getPropertyValue('--ink').trim();
  var muted = style.getPropertyValue('--muted').trim();
  var rule = style.getPropertyValue('--rule').trim();
  var bg2 = style.getPropertyValue('--bg2').trim();
  var bad = style.getPropertyValue('--bad').trim();
  var warn = style.getPropertyValue('--warn').trim();
  var good = style.getPropertyValue('--good').trim();

  // ============================================================
  // Chart 1: 风险分布饼图(按技术栈)
  // ============================================================
  var riskData = [
    { name: '后端 Go (14)',     value: 14, itemStyle: { color: '#FF8A3D' } },
    { name: '后端 Python (5)',  value: 5,  itemStyle: { color: '#F87171' } },
    { name: '前端 (5)',         value: 5,  itemStyle: { color: '#4DA3FF' } },
    { name: '数据库 / SQL (9)', value: 9,  itemStyle: { color: '#FBBF24' } }
  ];
  var chartRisk = echarts.init(document.getElementById('chart-risk'), null, { renderer: 'svg' });
  chartRisk.setOption({
    backgroundColor: 'transparent',
    animation: false,
    tooltip: { trigger: 'item', appendToBody: true,
      formatter: function (p) { return p.name + '<br/>风险点: <b>' + p.value + '</b> (' + p.percent + '%)'; }
    },
    legend: { bottom: 0, textStyle: { color: muted, fontSize: 11 }, itemWidth: 10, itemHeight: 10 },
    series: [{
      type: 'pie',
      radius: ['45%', '72%'],
      center: ['50%', '45%'],
      avoidLabelOverlap: true,
      itemStyle: { borderColor: bg2, borderWidth: 2 },
      label: { color: ink, fontSize: 12, formatter: '{b}\n{c}' },
      labelLine: { lineStyle: { color: rule } },
      data: riskData
    }]
  });
  window.addEventListener('resize', function () { chartRisk.resize(); });

  // ============================================================
  // Chart 2: 整改前后影响面对比
  // ============================================================
  var beforeData = [3, 4, 5, 3]; // P0
  var afterData  = [0, 1, 0, 0]; // P0
  var p1Before   = [3, 2, 0, 4];
  var p1After    = [1, 1, 0, 1];

  var chartFix = echarts.init(document.getElementById('chart-fix'), null, { renderer: 'svg' });
  chartFix.setOption({
    backgroundColor: 'transparent',
    animation: false,
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' }, appendToBody: true },
    legend: { data: ['P0 整改前', 'P0 整改后', 'P1 整改前', 'P1 整改后'], textStyle: { color: muted, fontSize: 11 }, bottom: 0 },
    grid: { top: 36, right: 16, bottom: 56, left: 40 },
    xAxis: {
      type: 'category',
      data: ['后端 Go', '后端 Python', '前端', '数据库/SQL'],
      axisLabel: { color: ink, fontSize: 11 },
      axisLine: { lineStyle: { color: rule } }
    },
    yAxis: {
      type: 'value',
      name: '风险点数',
      nameTextStyle: { color: muted, fontSize: 11 },
      axisLabel: { color: muted },
      splitLine: { lineStyle: { color: rule, type: 'dashed' } }
    },
    series: [
      { name: 'P0 整改前', type: 'bar', stack: 'before', data: beforeData, itemStyle: { color: bad }, barWidth: 12 },
      { name: 'P0 整改后', type: 'bar', stack: 'after',  data: afterData,  itemStyle: { color: good }, barWidth: 12 },
      { name: 'P1 整改前', type: 'bar', stack: 'before', data: p1Before,   itemStyle: { color: warn }, barWidth: 12 },
      { name: 'P1 整改后', type: 'bar', stack: 'after',  data: p1After,    itemStyle: { color: accent2 }, barWidth: 12 }
    ]
  });
  window.addEventListener('resize', function () { chartFix.resize(); });
})();
