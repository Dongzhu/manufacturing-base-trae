import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { fileURLToPath, URL } from 'node:url'

/**
 * Vite 配置
 * - alias 收敛：仅保留 `@` 与 `@shared/*`；移除 `@manufacturing/shared` 重复源
 * - manualChunks：antd/icons/dayjs/swr/react/react-dom/react-router 独立 vendor
 *   - 让路由级 React.lazy 真正减小首屏；共享 vendor 长期缓存
 * - server.proxy：本地开发代理后端
 */
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
      '@shared': fileURLToPath(new URL('../packages/shared/src', import.meta.url)),
    },
  },
  server: {
    port: 15058,
    proxy: {
      '/api': {
        target: 'http://localhost:15055',
        changeOrigin: true,
      },
      '/health': {
        target: 'http://localhost:15055',
        changeOrigin: true,
      },
    },
  },
  build: {
    target: 'es2020',
    sourcemap: false,
    cssCodeSplit: true,
    chunkSizeWarningLimit: 800,
    rollupOptions: {
      output: {
        // 长期缓存友好的 vendor 切分
        manualChunks: {
          'vendor-react': ['react', 'react-dom', 'react-router-dom'],
          'vendor-swr': ['swr'],
          'vendor-zustand': ['zustand'],
          'vendor-dayjs': ['dayjs'],
          'vendor-antd': ['antd', '@ant-design/icons'],
        },
        // 路由级 chunk 命名，便于按需分析
        chunkFileNames: (chunk) => {
          if (chunk.name?.startsWith('vendor-')) return `${chunk.name}-[hash].js`
          return `pages/[name]-[hash].js`
        },
      },
    },
  },
})
