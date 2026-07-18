/**
 * 修复编码损坏：? v-model : xxx → v-model:xxx 等
 */
import fs from 'fs'
import path from 'path'

const SRC = path.resolve('src')

function walk(dir, out = []) {
  for (const name of fs.readdirSync(dir)) {
    const p = path.join(dir, name)
    const st = fs.statSync(p)
    if (st.isDirectory()) {
      if (name !== 'node_modules') walk(p, out)
    } else if (/\.(vue|ts|tsx)$/.test(name)) {
      out.push(p)
    }
  }
  return out
}

function fixContent(text) {
  let c = text

  // v-model / @event directive corruption
  c = c.replace(/\?\s*v-model\s*:\s*([\w-]+)/g, 'v-model:$1')
  c = c.replace(/\?\s*@([\w-]+)\s*:\s*([\w-]+)/g, '@$1:$2')

  // v-else :attr
  c = c.replace(/\?\s*v-else\s*:\s*([\w-]+)/g, 'v-else :$1')

  // v-if ... ? attr= (corrupted bound attrs after v-if)
  c = c.replace(/(v-if="[^"]*")\s*\?\s*([\w-]+)=/g, '$1 $2=')

  // standalone ? attr= at tag start (not v-model already fixed)
  c = c.replace(/(<[^>]*?)\?\s*([\w-]+)=/g, (m, before, attr) => {
    if (before.endsWith('v-else ') || before.includes('v-model:')) return m
    // common boolean/bound attrs
    const bound = ['columns', 'data', 'loading', 'striped', 'placeholder', 'preset', 'title', 'min', 'entity-type', 'entity-id', 'options', 'key', 'type', 'show', 'html', 'open', 'data', 'page', 'page-size', 'pageSize']
    if (bound.includes(attr) || attr.includes('-')) {
      return `${before}:${attr}=`
    }
    return m
  })

  // style="width : 120px" → style="width: 120px"
  c = c.replace(/width\s*:\s*(\d+px)/g, 'width: $1')

  // Unclosed attribute strings in template (placeholder/label/title/action-label/description)
  const unclosedPatterns = [
    [/placeholder="([^"]*?)\s*\/>/g, 'placeholder="$1" />'],
    [/label="([^"]*?)\s*required>/g, 'label="$1" required>'],
    [/title="([^"]*?)\s*:style=/g, 'title="$1" :style='],
    [/action-label="([^"]*?)\s*@action=/g, 'action-label="$1" @action='],
    [/description="([^"]*?)\s*action-label=/g, 'description="$1" action-label='],
    [/title="([^"]*?)\s*description=/g, 'title="$1" description='],
  ]
  for (const [re, rep] of unclosedPatterns) {
    c = c.replace(re, rep)
  }

  // Script: nullish coalescing `a  b` → `a ?? b` (double space, common tokens)
  c = c.replace(/(\w+(?:\.\w+)*)\s{2}(\[\]|''|""|\w+(?:\.\w+)*)/g, (m, a, b) => {
    if (a === 'return' || a === 'const' || a === 'let') return m
    return `${a} ?? ${b}`
  })

  // Ternary: `x  'a' : 'b'` → `x ? 'a' : 'b'`
  c = c.replace(/(\)|\w|\])\s{2}('(?:[^'\\]|\\.)*')\s*:/g, '$1 ? $2 :')
  c = c.replace(/(\w)\s{2}('(?:[^'\\]|\\.)*')\s*:/g, '$1 ? $2 :')

  // Broken NTag closing: `/NTag>` → `</NTag>`
  c = c.replace(/\/NTag>/g, '</NTag>')
  c = c.replace(/\/NButton>/g, '</NButton>')
  c = c.replace(/\/span>/g, '</span>')

  // Broken label attrs: label="xxx style= → label="xxx" style=
  c = c.replace(/label="([^"]*?)\s+(required\s+style=)/g, 'label="$1" $2')
  c = c.replace(/label="([^"]*?)\s+style=/g, 'label="$1" style=')

  return c
}

const files = walk(SRC)
let changed = 0
for (const f of files) {
  const orig = fs.readFileSync(f, 'utf8')
  const fixed = fixContent(orig)
  if (fixed !== orig) {
    fs.writeFileSync(f, fixed, 'utf8')
    changed++
    console.log('fixed:', path.relative(SRC, f))
  }
}
console.log(`\nDone. ${changed} files updated.`)
