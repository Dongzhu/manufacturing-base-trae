<script setup lang="ts">
import { NButton, NSpace, NIcon } from 'naive-ui'
import { h } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const IconClipboard = () => h('svg', { viewBox: '0 0 24 24', width: 72, height: 72, fill: 'none', stroke: 'url(#clipGrad)', 'stroke-width': 1.5, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('defs', [
    h('linearGradient', { id: 'clipGrad', x1: '0%', y1: '0%', x2: '100%', y2: '100%' }, [
      h('stop', { offset: '0%', 'stop-color': '#818cf8' }),
      h('stop', { offset: '100%', 'stop-color': '#6366f1' }),
    ]),
  ]),
  h('path', { d: 'M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2' }),
  h('rect', { x: '8', y: '2', width: '8', height: '4', rx: '1', ry: '1' }),
  h('path', { d: 'M9 12h6M9 16h6M9 8h2', 'stroke-width': '2' }),
])

const IconPlus = () => h('svg', { viewBox: '0 0 24 24', width: 18, height: 18, fill: 'none', stroke: 'currentColor', 'stroke-width': 2.5, 'stroke-linecap': 'round' }, [
  h('line', { x1: '12', y1: '5', x2: '12', y2: '19' }),
  h('line', { x1: '5', y1: '12', x2: '19', y2: '12' }),
])

const IconFolderOpen = () => h('svg', { viewBox: '0 0 24 24', width: 18, height: 18, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M6 14l1.5-4.5A2 2 0 0 1 9.4 8H20l-1.5 6a2 2 0 0 1-1.9 1.5H8a2 2 0 0 1-2-1.5z' }),
  h('path', { d: 'M2 14h2M4 14V6a2 2 0 0 1 2-2h4l2 3h7a2 2 0 0 1 2 2v5' }),
])

function onCreateNewProject() {
  router.push('/projects')
}

function onGoToBOMList() {
  router.push({ name: 'production-boms' })
}
</script>

<template>
  <div class="empty-state">
    <div class="empty-card">
      <div class="icon-wrap">
        <NIcon :size="72" class="main-icon"><IconClipboard /></NIcon>
      </div>
      <h2>暂无 BOM 数据</h2>
      <p class="subtitle">请先创建项目和BOM数据，开始您的BOM管理工作</p>

      <NSpace vertical size="large" class="actions">
        <NButton type="primary" size="large" @click="onCreateNewProject" class="primary-btn">
          <template #icon><NIcon :size="16"><IconPlus /></NIcon></template>
          创建新项目
        </NButton>
        <NButton size="large" @click="onGoToBOMList" class="secondary-btn">
          <template #icon><NIcon :size="16"><IconFolderOpen /></NIcon></template>
          查看 BOM 列表
        </NButton>
      </NSpace>

      <div class="info-section">
        <h4>BOM 管理说明</h4>
        <ul class="guide-list">
          <li><strong>项目级 BOM</strong>：项目整体物料清单，定义项目标准配置</li>
          <li><strong>批次级 BOM</strong>：基于项目级BOM，针对具体生产批次拆解</li>
          <li><strong>产品级 BOM</strong>：基于批次级BOM，针对具体产品的精细物料清单</li>
          <li><strong>数据安全</strong>：所有写操作需验证二层防篡改密码，确保数据安全</li>
        </ul>
      </div>
    </div>
  </div>
</template>

<style scoped>
.empty-state {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: linear-gradient(135deg, #f8fafc 0%, #e0e7ff 100%);
}
.empty-card {
  background: #fff;
  border-radius: 20px;
  box-shadow: 0 20px 60px rgba(15, 23, 42, 0.1);
  padding: 48px;
  max-width: 520px;
  width: 100%;
  text-align: center;
}
.icon-wrap {
  width: 120px;
  height: 120px;
  margin: 0 auto 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, rgba(99,102,241,0.1) 0%, rgba(129,140,248,0.15) 100%);
  border-radius: 28px;
}
h2 {
  font-size: 24px;
  color: #1e293b;
  margin: 0 0 12px;
  font-weight: 700;
}
.subtitle {
  color: #64748b;
  font-size: 14px;
  line-height: 1.6;
  margin: 0 0 32px;
}
.actions {
  margin-bottom: 24px;
}
.primary-btn {
  min-width: 240px;
  height: 48px;
  font-size: 15px;
  font-weight: 600;
  border-radius: 12px;
  background: linear-gradient(135deg, #6366f1 0%, #4f46e5 100%);
  box-shadow: 0 4px 14px rgba(99,102,241,0.35);
  transition: all 0.25s ease;
}
.primary-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(99,102,241,0.45);
}
.secondary-btn {
  min-width: 240px;
  height: 44px;
  font-size: 14px;
  font-weight: 500;
  border-radius: 10px;
  border: 1.5px solid #e2e8f0;
  color: #475569;
  transition: all 0.2s;
}
.secondary-btn:hover {
  border-color: #6366f1;
  color: #6366f1;
  background: rgba(99,102,241,0.04);
}
.info-section {
  background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%);
  border-radius: 12px;
  padding: 20px;
  text-align: left;
  margin-top: 8px;
  border: 1px solid #e2e8f0;
}
.info-section h4 {
  font-size: 13px;
  color: #1e293b;
  margin: 0 0 14px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.guide-list {
  list-style: none;
  padding: 0;
  margin: 0;
  font-size: 13px;
  color: #475569;
}
.guide-list li {
  padding: 6px 0;
  line-height: 1.7;
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
.guide-list li::before {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: linear-gradient(135deg, #818cf8, #6366f1);
  flex-shrink: 0;
  margin-top: 8px;
}
.guide-list strong {
  color: #4f46e5;
  font-weight: 600;
}
</style>
