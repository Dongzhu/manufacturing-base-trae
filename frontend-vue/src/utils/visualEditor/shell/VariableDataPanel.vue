<script setup lang="ts">
/**
 * shell/VariableDataPanel.vue
 *
 * 模板变量数据面板：
 *   - 维护一组键值对：{ company: '示例科技', author: '张三', ... }
 *   - 支持增删改查、批量预览
 *   - 通过 emit('apply', data) 向上传递（供编辑器消费）
 *
 * 外部使用：
 *   <VariableDataPanel v-model:open="showVars" v-model:data="varData" @apply="applyVars" />
 */
import { computed, ref } from 'vue'

type VarDict = Record<string, any>

const props = defineProps<{
  open: boolean
  data: VarDict
  suggested?: { key: string; label: string; placeholder?: string; group?: string }[]
}>()

const emit = defineEmits<{
  'update:open': [v: boolean]
  'update:data': [v: VarDict]
  apply: [v: VarDict]
}>()

const newKey = ref('')
const newVal = ref('')
const nestedExample = '{"user":{"name":"..."}}'

// 展示为数组形式
const entries = computed<{ key: string; value: string }[]>(() => {
  const dict = props.data || {}
  const keys = Object.keys(dict)
  // 将 suggested 中的 keys 也补充进来
  const suggested = props.suggested || []
  suggested.forEach((s) => {
    if (!(s.key in dict)) keys.push(s.key)
  })
  return keys.map((k) => ({ key: k, value: dict[k] ?? ''}))
})

const labelOf = (key: string) => {
  const s = (props.suggested || []).find((x) => x.key === key)
  return s?.label || key
}

function updateValue(key: string, v: string) {
  const next: VarDict = { ...(props.data || {}) }
  next[key] = v
  emit('update:data', next)
}

function removeKey(key: string) {
  const next: VarDict = { ...(props.data || {}) }
  delete next[key]
  emit('update:data', next)
}

function addOne() {
  const k = newKey.value.trim()
  if (!k) return
const next : VarDict = { ...(props.data || {}), [k]: newVal.value || ''}
  emit('update:data', next)
  newKey.value = ''
  newVal.value = ''
}

function applyAll() {
  emit('apply', props.data || {})
}

function importVars() {
  const input = prompt('请粘贴 JSON 对象，例如 {"company":"示例科技","author":"张三"}')
  if (!input) return
  try {
    const obj = JSON.parse(input)
    if (typeof obj === 'object' && obj) {
      emit('update:data', obj)
    } else alert('请粘贴合法的 JSON 对象')
  } catch (e: any) {
    alert('解析失败：' + e.message)
  }
}

function exportVars() {
  const str = JSON.stringify(props.data || {}, null, 2)
  const blob = new Blob([str], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'template-variables.json'
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 500)
}
</script>

<template>
  <div v-if="open" class="varmodal-overlay" @click.self="emit('update:open', false)">
    <div class="varmodal">
      <div class="varmodal-header">
        <div class="varmodal-title">🧪 模板变量</div>
        <div class="varmodal-tools">
          <button @click="importVars">📥 导入 JSON</button>
          <button @click="exportVars">📤 导出 JSON</button>
          <button @click="emit('update:open', false)">✕</button>
        </div>
      </div>
      <div class="varmodal-body">
        <p class="varmodal-intro">
          模板内 <code v-text="'{{company}}'"></code> / <code v-text="'{{author}}'"></code> 等占位符会自动替换为下方数据。编辑后点击 <b>应用至模板</b>，即可在画布中看到实时效果。
        </p>

        <table class="vartable">
          <thead>
            <tr>
              <th style="width: 40%">变量名（key）</th>
              <th>值</th>
              <th style="width: 60px;">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="e in entries" :key="e.key">
              <td>
                <div class="var-key">
                  <code v-text="'{{' + e.key + '}}'"></code>
                  <span class="var-label">{{ labelOf(e.key) }}</span>
                </div>
              </td>
              <td>
                <input
type="text" :value="e.value" @input="(ev: any) => updateValue(e.key, ev.target.value)"
                  :placeholder="props.suggested?.find((s) => s.key === e.key)?.placeholder || ''"
                />
              </td>
              <td>
                <button class="danger" @click="removeKey(e.key)">删除</button>
              </td>
            </tr>
            <tr v-if="!entries.length">
              <td colspan="3" style="text-align:center; padding: 24px 0; color: #94a3b8;">暂无变量，请在下方新增或导入 JSON</td>
            </tr>
          </tbody>
          <tfoot>
            <tr>
              <td>
                <input
                  v-model="newKey"
                  placeholder="变量名（如 projectName）"
                />
              </td>
              <td>
                <input v-model="newVal" placeholder="值" />
              </td>
              <td>
                <button @click="addOne">➕ 添加</button>
              </td>
            </tr>
          </tfoot>
        </table>
      </div>

      <div class="varmodal-footer">
        <div class="hint">* 支持嵌套：<code v-text="'{{user.name}}'"></code> → <code v-text="nestedExample"></code></div>
        <button class="primary" @click="applyAll">应用至模板</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.varmodal-overlay {
  position: fixed; inset: 0; background: rgba(15, 23, 42, 0.5);
  z-index: 1001; display: flex; align-items: center; justify-content: center;
  backdrop-filter: blur(6px);
}
.varmodal {
  width: min(680px, 92vw);
  max-height: 82vh;
  background: #fff; border-radius: 12px;
  box-shadow: 0 24px 64px rgba(15, 23, 42, 0.3);
  display: flex; flex-direction: column; overflow: hidden;
}
.varmodal-header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 14px 20px; border-bottom: 1px solid #e2e8f0; background: #f8fafc;
}
.varmodal-title { font-size: 16px; font-weight: 700; color: #0f172a; }
.varmodal-tools { display: flex; gap: 6px; }
.varmodal-tools button {
  padding: 5px 10px; border-radius: 5px; border: 1px solid #cbd5e1;
  background: #fff; color: #334155; cursor: pointer; font-size: 12px;
}
.varmodal-tools button:hover { background: #eff6ff; color: #1e40af; border-color: #bfdbfe; }

.varmodal-body { padding: 16px 20px; overflow-y: auto; flex: 1; }
.varmodal-intro { color: #475569; font-size: 12.5px; line-height: 1.6; margin: 0 0 14px; }
.varmodal-intro code { background: #f1f5f9; padding: 1px 6px; border-radius: 4px; color: #1e40af; font-size: 11.5px; }

.vartable {
  width: 100%; border-collapse: separate; border-spacing: 0;
  border: 1px solid #e2e8f0; border-radius: 8px; overflow: hidden;
  font-size: 13px;
}
.vartable th {
  background: #f8fafc; color: #334155; font-weight: 600;
  padding: 10px 12px; text-align: left; border-bottom: 1px solid #e2e8f0;
}
.vartable td { padding: 6px 8px; border-bottom: 1px solid #f1f5f9; vertical-align: middle; }
.vartable tfoot td { background: #f8fafc; border-top: 1px solid #e2e8f0; }
.vartable input[type="text"] {
  width: 100%; padding: 6px 10px; border: 1px solid #cbd5e1;
  border-radius: 5px; font-size: 12.5px; outline: none;
}
.vartable input[type="text"]:focus { border-color: #1e40af; }

.var-key { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.var-key code {
  background: #ecfdf5; color: #065f46; padding: 2px 6px;
  border-radius: 4px; font-family: 'JetBrains Mono', monospace; font-size: 12px;
  font-weight: 600;
}
.var-label { color: #94a3b8; font-size: 11.5px; }

.vartable .danger {
  padding: 4px 8px; border-radius: 4px; font-size: 11.5px;
  border: 1px solid #fecaca; color: #b91c1c; background: #fef2f2; cursor: pointer;
}
.vartable .danger:hover { background: #fee2e2; }
.vartable tfoot button {
  padding: 5px 10px; border-radius: 5px; font-size: 12px;
  border: 1px solid #1e40af; color: #1e40af; background: #eff6ff; cursor: pointer;
}
.vartable tfoot button:hover { background: #1e40af; color: #fff; }

.varmodal-footer {
  display: flex; align-items: center; justify-content: space-between; gap: 12px;
  padding: 12px 20px; border-top: 1px solid #e2e8f0; background: #f8fafc;
}
.varmodal-footer .hint { color: #64748b; font-size: 11.5px; }
.varmodal-footer .hint code { background: #fff; border: 1px solid #e2e8f0; padding: 1px 6px; border-radius: 4px; color: #1e40af; font-size: 11px; }
.varmodal-footer .primary {
  padding: 8px 18px; border-radius: 6px; background: #1e40af; color: #fff;
  border: none; cursor: pointer; font-size: 13px; font-weight: 600;
}
.varmodal-footer .primary:hover { background: #1d4ed8; }
</style>
