/**
 * 还原 fix-vue-corruption.mjs 误伤：CRLF(\r\n) 被替换为 ?? 等
 */
import fs from 'fs'
import path from 'path'

const SRC = path.resolve('src')

const STMT_KEYWORDS = [
  'const', 'let', 'var', 'return', 'if', 'for', 'while', 'function', 'async',
  'export', 'import', 'watch', 'case', 'default', 'throw', 'try', 'switch',
  'class', 'interface', 'type', 'enum', 'break', 'continue', 'do', 'await',
  'onMounted', 'onUnmounted', 'computed', 'ref', 'reactive', 'defineProps',
  'defineEmits', 'withDefaults', 'provide', 'inject', 'nextTick',
]
const KW = STMT_KEYWORDS.join('|')

function walk(dir, out = []) {
  for (const name of fs.readdirSync(dir)) {
    const p = path.join(dir, name)
    if (fs.statSync(p).isDirectory()) {
      if (name !== 'node_modules') walk(p, out)
    } else if (/\.(vue|ts|tsx)$/.test(name)) out.push(p)
  }
  return out
}

function fixContent(text) {
  let c = text

  // 1. 注释行后的 ?? keyword → 换行
  c = c.replace(new RegExp(`(//[^\\n\\r]*) \\?\\? (${KW})`, 'g'), '$1\n$2')

  // 2. 语句间的 ?? keyword（非合法 nullish：左侧是 ) } ; 数字 标识符结束）
  c = c.replace(new RegExp(`([;)\\}]) \\?\\? (${KW})`, 'g'), '$1\n$2')
  c = c.replace(new RegExp(`(\\b\\d+) \\?\\? (${KW})`, 'g'), '$1\n$2')
  c = c.replace(new RegExp(`(\\b(?:true|false|null|undefined)) \\?\\? (${KW})`, 'g'), '$1\n$2')

  // 3. 类型/interface 字段间错误 ??
  c = c.replace(/(\?\:\s*[\w<>\[\]|'"\s,]+)\s+\?\?\s+(\w+\??)/g, '$1\n  $2')

  // 4. router 等特殊：undefined ?? return
  c = c.replace(
    /as string \| undefined \?\? return redirect/g,
    'as string | undefined\n    return redirect',
  )

  // 5. 三元运算符双空格：? x  : y → ? x : y
  c = c.replace(/\?\s+(\S+)\s{2}:/g, '? $1 :')
  c = c.replace(/:\s+(\S+)\s{2}([,;\)])/g, ': $1$2')

  // 6. 被破坏的字符串三元：'? '  : ' → '是' : '否'
  c = c.replace(/\?\s+'\s+:\s+'/g, "? '是' : '否'")
  c = c.replace(/\?\s+'\s+:\s+'-/g, "? '已配置' : '-'")
  c = c.replace(/\?\s+'\s+:\s+''/g, "? '✓' : ''")

  // 7. return 语句中的 ?? return（layoutRenderer 等）
  c = c.replace(/return ([^;\n]+) \?\? return /g, 'return $1\n  return ')

  // 8. const x = ... ?? const → 换行
  c = c.replace(new RegExp(`(= [^;\\n]+) \\?\\? (${KW})`, 'g'), '$1\n$2')

  // 9. 修复 gap = x ?? let → gap = x\nlet
  c = c.replace(new RegExp(`(\\|\\| [^;\\n]+) \\?\\? (${KW})`, 'g'), '$1\n$2')

  // 10. export const A = 99 ?? const B → 换行
  c = c.replace(new RegExp(`(export const \\w+ = \\d+) \\?\\? (${KW})`, 'g'), '$1\n$2')

  // 11. changed = true ?? return → changed = true\nreturn
  c = c.replace(/(\w+ = \w+) \?\? return /g, '$1\n      return ')

  // 12. 行内 if 双空格: if (ca) return 1  : -1
  c = c.replace(/return ([^;\n]+?)  : /g, 'return $1 : ')

  // 13. HTML style 中 display : flex → display:flex（仅 style 属性内）
  c = c.replace(/style="([^"]*)"/g, (_, s) => {
    const fixed = s.replace(/(\w+)\s+:\s+/g, '$1:')
    return `style="${fixed}"`
  })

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
    console.log('reverted:', path.relative(SRC, f))
  }
}
console.log(`\nDone. ${changed} files reverted.`)
