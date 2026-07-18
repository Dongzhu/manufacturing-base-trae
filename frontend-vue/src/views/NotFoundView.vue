<script setup lang="ts">
import { useRouter } from 'vue-router'
import { NButton, NSpace } from 'naive-ui'

const router = useRouter()

function goHome() {
  router.push({ name: 'dashboard' })
}

function goBack() {
  router.back()
}
</script>

<template>
  <div class="not-found">
    <div class="not-found-content">
      <h1 class="error-code">404</h1>
      <p class="error-message">页面未找到</p>
      <p class="error-hint">您访问的页面不存在或已被移除</p>
      <NSpace justify="center" :size="12" style="margin-top: 24px">
        <NButton type="primary" @click="goHome">返回首页</NButton>
        <NButton @click="goBack">返回上一页</NButton>
      </NSpace>
    </div>
  </div>
</template>

<style scoped>
.not-found {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  background: var(--bg-base, #0f172a);
}

.not-found-content {
  text-align: center;
  padding: 48px;
}

.error-code {
  font-size: 96px;
  font-weight: 700;
  color: var(--color-primary, #38bdf8);
  margin: 0 0 16px;
  line-height: 1;
}

.error-message {
  font-size: 24px;
  font-weight: 600;
  color: var(--text-primary, #e2e8f0);
  margin: 0 0 8px;
}

.error-hint {
  font-size: 14px;
  color: var(--text-secondary, #94a3b8);
  margin: 0;
}
</style>
