import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'
import fs from 'node:fs'
import path from 'node:path'

const apiProxyTarget =
  process.env.VITE_DEV_API_PROXY ||
  `http://localhost:${process.env.GO_SERVER_PORT || '8080'}`

// 插件：服务 BOM Studio 独立 HTML 文件（legacy 兜底，新版已 Vue 组件化）
// 修复：使用最早的中间件优先级，处理query string，正确结束响应
// 2026-07-10: 三个目录已归档至 bom-studio-v4/legacy/，仅 BomStudioEmbed 嵌入式编辑器使用
function serveBomStudio() {
  return {
    name: 'serve-bom-studio-legacy',
    configureServer(server: any) {
      const projectRoot = fileURLToPath(new URL('../', import.meta.url))
      // 使用一个标记来确保我们在Vite内置中间件之前执行
      server.middlewares.use((req: any, res: any, next: any) => {
        // 处理 BOM Studio 三个目录（已全部归档到 legacy/）
        const studioBases = [
          { prefix: '/bom-editor-v2/', dir: 'bom-editor-v2' },
          { prefix: '/bom-studio-v4/', dir: 'bom-studio-v4' },
          { prefix: '/bom-editor/', dir: 'bom-editor' },
        ]
        const matched = studioBases.find(b => req.url && req.url.startsWith(b.prefix))
        if (!matched) return next()

        // 去除query string和hash
        let urlPath = req.url.split('?')[0].split('#')[0]
        let filePath = urlPath.replace(new RegExp('^' + matched.prefix), '')
        if (!filePath || filePath.endsWith('/')) {
          // 默认 index.html；V4 归档在 legacy/
          if (matched.dir === 'bom-studio-v4') {
            filePath = 'legacy/bom-studio-v4.html.archived'
          } else {
            filePath = 'index.html'
          }
        }

        // 安全：防止路径遍历
        if (filePath.includes('..')) {
          res.statusCode = 403
          res.end('Forbidden')
          return
        }

        const fullPath = path.join(projectRoot, matched.dir, filePath)
        if (!fs.existsSync(fullPath) || !fs.statSync(fullPath).isFile()) {
          return next()
        }

        const ext = path.extname(fullPath).toLowerCase()
        const contentTypeMap: Record<string, string> = {
          '.html': 'text/html; charset=utf-8',
          '.js': 'application/javascript; charset=utf-8',
          '.css': 'text/css; charset=utf-8',
          '.json': 'application/json; charset=utf-8',
          '.png': 'image/png',
          '.jpg': 'image/jpeg',
          '.jpeg': 'image/jpeg',
          '.gif': 'image/gif',
          '.svg': 'image/svg+xml',
          '.ico': 'image/x-icon',
          '.woff': 'font/woff',
          '.woff2': 'font/woff2',
          '.ttf': 'font/ttf',
        }
        const contentType = contentTypeMap[ext] || 'application/octet-stream'
        res.setHeader('Content-Type', contentType)
        res.setHeader('Cache-Control', 'no-cache')

        const stream = fs.createReadStream(fullPath)
        stream.on('error', (err) => {
          console.error('[BOM Studio] File read error:', err)
          if (!res.headersSent) {
            res.statusCode = 500
            res.end('Internal Server Error')
          }
        })
        stream.pipe(res)
      })
    },
  }
}

export default defineConfig({
  plugins: [serveBomStudio(), vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
      '@manufacturing/shared': fileURLToPath(new URL('../packages/shared/src', import.meta.url)),
    },
  },
  server: {
    port: 15057,
    strictPort: false,
    proxy: {
      '/api': {
        target: apiProxyTarget,
        changeOrigin: true,
      },
      '/health': {
        target: apiProxyTarget,
        changeOrigin: true,
      },
      '/docs': {
        target: apiProxyTarget,
        changeOrigin: true,
      },
      '/openapi.yaml': {
        target: apiProxyTarget,
        changeOrigin: true,
      },
    },
  },
})
