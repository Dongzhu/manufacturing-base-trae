<script setup lang="ts">
import { NCard, NButton, NTag } from 'naive-ui'

const docLinks = [
  { 
    title: '自研文档门户', 
    desc: 'Go 版 API 文档中心首页，包含完整的接口分类与搜索功能', 
    href: '/docs',
    tag: '推荐'
  },
  { 
    title: '自研 Swagger 通道', 
    desc: '优先使用的增强版 Swagger 渲染入口，支持在线调试', 
    href: '/docs/swagger',
    tag: '默认'
  },
  { 
    title: '官方 Swagger 兜底', 
    desc: '本地官方 swagger-ui-dist 资源兜底，确保文档始终可用', 
    href: '/docs/swagger-official' 
  },
  { 
    title: 'OpenAPI YAML', 
    desc: 'contracts/openapi.yaml 原始契约文件，可用于代码生成', 
    href: '/openapi.yaml' 
  },
  { 
    title: '健康检查', 
    desc: '文档服务、契约统计与官方资源状态监控', 
    href: '/docs/health' 
  },
]

const openDoc = (href: string) => {
  window.open(href, '_blank', 'noopener,noreferrer')
}
</script>

<template>
  <div class="api-help-page">
    <section class="api-help-hero">
      <div>
        <p class="eyebrow">API 帮助中心</p>
        <h1>Swagger 文档、SDK 示例与最佳实践</h1>
        <p class="summary">
          已集成 Go 版 Swagger 文档服务：自研通道优先、官方 Swagger UI 兜底、OpenAPI 契约单一事实源。
          点击下方链接可在新窗口中打开文档进行调试与查看。
        </p>
      </div>
      <div class="hero-actions">
        <NButton type="primary" size="large" @click="openDoc('/docs/swagger')">
          打开 Swagger 文档
        </NButton>
        <NButton secondary size="large" @click="openDoc('/docs')">
          访问文档门户
        </NButton>
      </div>
    </section>

    <section class="doc-grid">
      <NCard
        v-for="item in docLinks"
        :key="item.href"
        class="doc-card"
        hoverable
        @click="openDoc(item.href)"
      >
        <div class="doc-card-header">
          <h3>{{ item.title }}</h3>
          <NTag v-if="item.tag" type="primary" size="small">{{ item.tag }}</NTag>
        </div>
        <p class="doc-card-desc">{{ item.desc }}</p>
        <div class="doc-card-action">
          <NButton type="primary" ghost size="small">
            在新窗口打开 →
          </NButton>
        </div>
      </NCard>
    </section>
  </div>
</template>

<style scoped>
.api-help-page {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.api-help-hero {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 24px;
  padding: 32px;
  border-radius: 16px;
  background: linear-gradient(135deg, rgba(37, 99, 235, 0.12), rgba(14, 165, 233, 0.06)), rgba(255, 255, 255, 0.94);
  border: 1px solid rgba(148, 163, 184, 0.28);
  box-shadow: 0 12px 28px rgba(15, 23, 42, 0.08);
}

.eyebrow {
  margin: 0 0 8px;
  color: #2563eb;
  font-weight: 700;
  letter-spacing: 0.08em;
  font-size: 13px;
  text-transform: uppercase;
}

h1 {
  margin: 0;
  font-size: 28px;
  color: #0f172a;
}

.summary {
  max-width: 780px;
  color: #64748b;
  line-height: 1.8;
  margin: 12px 0 0 0;
}

.hero-actions {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 12px;
  min-width: 200px;
  flex-shrink: 0;
}

.doc-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.doc-card {
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.doc-card:hover {
  transform: translateY(-4px);
}

.doc-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.doc-card-header h3 {
  margin: 0;
  font-size: 16px;
  color: #0f172a;
}

.doc-card-desc {
  margin: 0 0 16px 0;
  color: #64748b;
  font-size: 14px;
  line-height: 1.6;
}

.doc-card-action {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 768px) {
  .api-help-hero {
    flex-direction: column;
    align-items: stretch;
    padding: 24px;
  }

  .hero-actions {
    flex-direction: row;
    min-width: unset;
  }

  .hero-actions > * {
    flex: 1;
  }

  h1 {
    font-size: 22px;
  }

  .doc-grid {
    grid-template-columns: 1fr;
  }
}
</style>
