/**
 * 仅修复 Vue 指令损坏：? v-model : xxx → v-model:xxx（安全版，不改换行）
 */
import fs from 'fs'
import path from 'path'

const SRC = path.resolve('src')

function walk(dir, out = []) {
  for (const name of fs.readdirSync(dir)) {
    const p = path.join(dir, name)
    if (fs.statSync(p).isDirectory()) {
      if (name !== 'node_modules') walk(p, out)
    } else if (/\.vue$/.test(name)) out.push(p)
  }
  return out
}

function fixContent(text) {
  let c = text
  c = c.replace(/\?\s*v-model\s*:\s*([\w-]+)/g, 'v-model:$1')
  c = c.replace(/\?\s*@([\w-]+)\s*:\s*([\w-]+)/g, '@$1:$2')
  c = c.replace(/\?\s*v-else\s*:\s*([\w-]+)/g, 'v-else :$1')
  c = c.replace(/(v-if="[^"]*")\s*\?\s*([\w-]+)=/g, '$1 $2=')
  c = c.replace(/\/NTag>/g, '</NTag>')
  c = c.replace(/\/NButton>/g, '</NButton>')
  c = c.replace(/\/span>/g, '</span>')
  // 未闭合 placeholder
  c = c.replace(/placeholder="([^"]*?)\s*\/>/g, 'placeholder="$1" />')
  c = c.replace(/label="([^"]*?)\s*required>/g, 'label="$1" required>')
  c = c.replace(/title="([^"]*?)\s*:style=/g, 'title="$1" :style=')
  return c
}

let changed = 0
for (const f of walk(SRC)) {
  const orig = fs.readFileSync(f, 'utf8')
  const fixed = fixContent(orig)
  if (fixed !== orig) {
    fs.writeFileSync(f, fixed, 'utf8')
    changed++
  }
}
console.log(`Safe directive fix: ${changed} vue files`)
