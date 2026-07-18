// ESLint flat config — 制造业基座前端
// 使用 @nolebind/eslint-config 或手动配置。这里采用手动配置以保持最小依赖。
import js from '@eslint/js'
import tseslint from 'typescript-eslint'
import vue from 'eslint-plugin-vue'
import vueParser from 'vue-eslint-parser'

export default tseslint.config(
  // ─── 基础 ───
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...vue.configs['flat/recommended'],

  // ─── 全局忽略 ───
  {
    ignores: [
      'dist/**',
      'node_modules/**',
      'coverage/**',
      'playwright-report/**',
      'e2e/**',
      '*.config.*',
    ],
  },

  // ─── Vue SFC ───
  {
    files: ['src/**/*.vue', 'src/**/*.ts', 'src/**/*.tsx'],
    languageOptions: {
      parser: vueParser,
      parserOptions: {
        parser: tseslint.parser,
        ecmaVersion: 2022,
        sourceType: 'module',
        extraFileExtensions: ['.vue'],
      },
      globals: {
        window: 'readonly',
        document: 'readonly',
        navigator: 'readonly',
        console: 'readonly',
        setTimeout: 'readonly',
        clearTimeout: 'readonly',
        setInterval: 'readonly',
        clearInterval: 'readonly',
        fetch: 'readonly',
        URL: 'readonly',
        FormData: 'readonly',
        Blob: 'readonly',
        File: 'readonly',
        localStorage: 'readonly',
        sessionStorage: 'readonly',
        location: 'readonly',
        history: 'readonly',
        HTMLElement: 'readonly',
        Event: 'readonly',
        FileReader: 'readonly',
        crypto: 'readonly',
        process: 'readonly',
        import: 'readonly',
      },
    },
    rules: {
      // ── TypeScript 规则（宽松，避免与 vue-tsc 重复报错）──
      '@typescript-eslint/no-explicit-any': 'off', // 项目大量使用 any，先关闭
      '@typescript-eslint/no-unused-vars': ['warn', {
        argsIgnorePattern: '^_',
        varsIgnorePattern: '^_',
        caughtErrorsIgnorePattern: '^_',
      }],
      '@typescript-eslint/consistent-type-imports': 'off', // 项目混用风格，不强制
      '@typescript-eslint/no-non-null-assertion': 'off', // 项目大量使用 !

      // ── Vue 规则 ──
      'vue/multi-word-component-names': 'off', // 允许单词组件名（如 Dashboard.vue）
      'vue/no-v-html': 'off', // 业务需要 v-html 渲染富文本
      'vue/require-default-prop': 'off', // TS 类型已约束
      'vue/attribute-hyphenation': 'off', // 项目混用驼峰和短横线
      'vue/v-on-event-hyphenation': 'off',
      'vue/component-tags-order': ['error', { order: ['script', 'template', 'style'] }],

      // ── 通用规则 ──
      'no-console': ['warn', { allow: ['warn', 'error'] }],
      'no-debugger': 'error',
      'no-unused-vars': 'off', // 交给 @typescript-eslint
      'prefer-const': 'warn',
      'no-var': 'error',
      'no-empty': 'warn',
    },
  },

  // ─── 测试文件 ───
  {
    files: ['src/**/*.test.ts', 'src/**/*.spec.ts'],
    languageOptions: {
      globals: {
        describe: 'readonly',
        it: 'readonly',
        test: 'readonly',
        expect: 'readonly',
        beforeEach: 'readonly',
        afterEach: 'readonly',
        beforeAll: 'readonly',
        afterAll: 'readonly',
        vi: 'readonly',
      },
    },
    rules: {
      'no-console': 'off',
      '@typescript-eslint/no-unused-vars': 'off',
    },
  },
)
