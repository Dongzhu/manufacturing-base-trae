import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
      '@manufacturing/shared': fileURLToPath(new URL('../packages/shared/src', import.meta.url)),
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test-utils/setup.ts'],
    include: ['src/**/*.test.ts'],
    pool: 'forks',
    isolate: true,
    // demo adapter / docno-flow / store 等测试用真实 setTimeout 模拟重试，需较长超时
    testTimeout: 30000,
    hookTimeout: 30000,
    environmentMatchGlobs: [
      ['src/api/**/*.test.ts', 'node'],
      ['src/utils/**/*.test.ts', 'node'],
      ['src/domain/**/*.test.ts', 'node'],
      ['src/config/**/*.test.ts', 'node'],
    ],
    coverage: {
      // 使用 istanbul 而非 v8：v8 无法把 Vue SFC 编译产物正确 remap 回 .vue 源码，
      // 导致所有 .vue 文件覆盖率被错误报告为 0%（"1 函数 1 分支 0 覆盖"经典症状）。
      // istanbul 在 transform 阶段插桩，能正确处理 Vue SFC 的 source map。
      provider: 'istanbul',
      reporter: ['text-summary', 'json-summary', 'html'],
      reportsDirectory: './coverage',
      include: ['src/**/*.{ts,vue}'],
      exclude: [
        'src/**/*.test.ts',
        'src/api/demo/**',
        'src/types/**',
        'src/test-utils/**',
        'src/main.ts',
        'src/vite-env.d.ts',
        // visualEditor 模块因编码损坏暂时禁用（见 VisualEditorView.vue 注释），
        // editors/ 与 shell/ 链路已断裂（editors→EditorShell→TemplateEditorBridge 无消费方），
        // 暂不删除以备恢复，但从覆盖率统计中排除以避免污染指标。
        'src/utils/visualEditor/editors/**',
        'src/utils/visualEditor/shell/**',
        'src/components/TemplateEditorBridge.vue',
        // visualEditor/core 下经核查为死代码的文件（仅被 TemplateEditorBridge 引用，而后者无消费方）
        'src/utils/visualEditor/core/store.ts',
        'src/utils/visualEditor/core/schemas.ts',
        'src/utils/visualEditor/core/plugins.ts',
        'src/utils/visualEditor/core/keymap.ts',
        'src/utils/visualEditor/core/serialize.ts',
        'src/utils/visualEditor/core/templates.ts',
        'src/utils/visualEditor/core/template-presets.ts',
        'src/utils/visualEditor/core/presetTemplates.ts',
        'src/utils/visualEditor/core/registry.ts',
        'src/utils/visualEditor/core/reportExport.ts',
        // advanced-customization 仅被自身测试文件引用，无生产消费方（同上死代码）
        'src/utils/visualEditor/core/advanced-customization.ts',
      ],
      reportOnFailure: true,
      // 覆盖率地板：P10 覆盖率冲刺后达成 80%+ lines 目标
      // 从 istanbul 初始基线 37.65% lines 提升到 80%+（5556 tests，257 文件）
      // thresholds 设为目标值，CI 强制维持 80%+ lines 不回退
      thresholds: {
        lines: 80,
        statements: 77,
        functions: 68,
        branches: 70,
      },
    },
  },
})
