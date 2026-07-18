import fs from 'node:fs'
import path from 'node:path'

const root = path.resolve('src')

function walk(dir, out = []) {
  for (const name of fs.readdirSync(dir)) {
    const full = path.join(dir, name)
    const stat = fs.statSync(full)
    if (stat.isDirectory()) walk(full, out)
    else if (/\.(ts|tsx|vue|js|mjs)$/.test(name)) out.push(full)
  }
  return out
}

function fixContent(content, filePath) {
  let next = content
  const isVue = filePath.endsWith('.vue')

  // Merged statements
  next = next.replace(
    / \?\? (const|let|export|function|import|async|class|interface|type|enum|if|return)\b/g,
    '\n$1',
  )

  // Index signature corruption
  next = next.replace(/ \? \[key : string\]/g, '\n  [key: string]')

  // Switch case corruption
  next = next.replace(/break \? case '([^']+)'\s*:\s*case '([^']+)':/g, "break\n    case '$1':\n    case '$2':")
  next = next.replace(/break \? case '([^']+)'\s*:/g, "break\n    case '$1':")
  next = next.replace(/break \? default\s*:/g, 'break\n    default:')
  next = next.replace(/return ([^\n?]+?) \? case '([^']+)'\s*:\s*return /g, "return $1\n    case '$2':\n      return ")
  next = next.replace(/return ([^\n?]+?) \? case '([^']+)'\s*:\s*\/\//g, "return $1\n    case '$2':\n      //")
  next = next.replace(/: ([^\n?]+?) \? case '([^']+)'\s*:\s*return /g, ":\n        $1\n    case '$2':\n      return ")
  next = next.replace(/ \? case '([^']+)'\s*:\s*return /g, "\n    case '$1':\n      return ")
  next = next.replace(/ \? case '([^']+)'\s*:\s*\/\//g, "\n    case '$1':\n      //")

  // Array/object entries merged with comments
  next = next.replace(/ \? \{ id:/g, '\n  { id:')

  // Broken percentage/unit strings
  next = next.replace(/\(%'\)'/g, "(%)'")
  next = next.replace(/\(([^']+)'\)'/g, '($1)\'')
  next = next.replace(/口'\)'/g, "口)'")
  // Multiline strings missing closing quote before next property
  next = next.replace(/(\w+: )'([^'\n]+),\r?\n(\s+\w+:)/g, "$1'$2',\r\n$3")
  // Restore ternary operator merged with object literal
  next = next.replace(/(project: project|batch: batch)\r?\n\s*\r?\n\s*\{ id:/g, '$1\r\n      ? { id:')

  // Interface members missing indentation
  next = next.replace(/^var_options\?:/gm, '  var_options?:')
  next = next.replace(/^import_consumption_tax\?:/gm, '  import_consumption_tax?:')
  next = next.replace(/^export\?: boolean/gm, '  export?: boolean')
  next = next.replace(/^import\?: boolean/gm, '  import?: boolean')
  next = next.replace(/^const flowProgress =/gm, '  const flowProgress =')
  next = next.replace(/^  entity_type: string$/gm, '    entity_type: string')
  next = next.replace(/^  doc_no: string$/gm, '    doc_no: string')
  next = next.replace(/^  action: string$/gm, '    action: string')
  next = next.replace(/^  status: string$/gm, '    status: string')
  next = next.replace(/^  stage\?: string$/gm, '    stage?: string')
  next = next.replace(/^  correlation_id\?: string$/gm, '    correlation_id?: string')
  next = next.replace(/^  occurred_at: string$/gm, '    occurred_at: string')
  next = next.replace(/^  order_no: string$/gm, '    order_no: string')

  // Duplicate scope property in dashboard summary
  next = next.replace(
    /scope: scope\.project_id \|\| scope\.batch_id \|\| scope\.correlation_id\n\s*scope: undefined,/g,
    'scope: scope.project_id || scope.batch_id || scope.correlation_id ? scope : undefined,',
  )

  // Spurious spaces around colons
  next = next.replace(/T10 : 00:00Z/g, 'T10:00:00Z')
  next = next.replace(/display : flex/g, 'display:flex')
  next = next.replace(/format : (\w+)/g, 'format:$1')
  next = next.replace(/system : admin/g, 'system:admin')
  next = next.replace(/data : image\//g, 'data:image/')
  next = next.replace(/border : /g, 'border:')
  next = next.replace(/gap : /g, 'gap:')
  next = next.replace(/ \?  : /g, ' : ')

  // Missing ? in ternary expressions
  next = next.replace(/(===|!==) ('(?:[^'\\]|\\.)*') ([\w.]+) :/g, '$1 $2 ? $3 :')
  next = next.replace(/!== '\/login' (\w+) :/g, "!== '/login' ? $1 :")
  next = next.replace(/=== 'all' undefined :/g, "=== 'all' ? undefined :")
  next = next.replace(/=== 'bar' bars :/g, "=== 'bar' ? bars :")
  next = next.replace(/=== 'donut' donut :/g, "=== 'donut' ? donut :")
  next = next.replace(/=== 'css' setCss :/g, "=== 'css' ? setCss :")
  next = next.replace(/=== 'css' cssTextarea\.value :/g, "=== 'css' ? cssTextarea.value :")
  next = next.replace(/=== 'css' props\.css :/g, "=== 'css' ? props.css :")
  next = next.replace(/=== 'js' setJs :/g, "=== 'js' ? setJs :")
  next = next.replace(/=== 'js' jsTextarea\.value :/g, "=== 'js' ? jsTextarea.value :")
  next = next.replace(/=== 'js' props\.js :/g, "=== 'js' ? props.js :")
  next = next.replace(/=== 'number' ([\w.]+) :/g, "=== 'number' ? $1 :")
  next = next.replace(/=== 'object' ([\w.]+) :/g, "=== 'object' ? $1 :")
  next = next.replace(/=== 'string' ([\w.]+) :/g, "=== 'string' ? $1 :")
  next = next.replace(/=== 'project' ([\w.]+) :/g, "=== 'project' ? $1 :")
  next = next.replace(/=== 'correlation' id :/g, "=== 'correlation' ? id :")
  next = next.replace(/'不合格' default :/g, "'不合格'\n      default:")
  next = next.replace(/pattern \|\| '@' default :/g, "pattern || '@'\n      default:")
  next = next.replace(/typeof ([\w.]+) === 'number' ([\w.]+) :/g, "typeof $1 === 'number' ? $2 :")
  next = next.replace(/typeof ([\w.]+) === 'string' ([\w.]+) :/g, "typeof $1 === 'string' ? $2 :")
  next = next.replace(/typeof ([\w.]+) === 'object' ([\w.]+) :/g, "typeof $1 === 'object' ? $2 :")
  next = next.replace(/typeof v === 'number' v :/g, "typeof v === 'number' ? v :")
  next = next.replace(/typeof insp\.measurements === 'object' insp\.measurements :/g, "typeof insp.measurements === 'object' ? insp.measurements :")
  next = next.replace(/typeof val === 'number' val :/g, "typeof val === 'number' ? val :")
  next = next.replace(/typeof field\.min === 'number' field\.min :/g, "typeof field.min === 'number' ? field.min :")
  next = next.replace(/typeof newProductId === 'string' newProductId :/g, "typeof newProductId === 'string' ? newProductId :")
  next = next.replace(/typeof data\.module_type === 'string' data\.module_type :/g, "typeof data.module_type === 'string' ? data.module_type :")
  next = next.replace(/typeof data\.id === 'string' data\.id :/g, "typeof data.id === 'string' ? data.id :")
  next = next.replace(/typeof template\.layout_config === 'string' template\.layout_config :/g, "typeof template.layout_config === 'string' ? template.layout_config :")
  next = next.replace(/!== '链路起点' node\.label :/g, "!== '链路起点' ? node.label :")
  next = next.replace(/!== 'TraceID' && node\.label !== '链路起点' node\.label :/g, "!== 'TraceID' && node.label !== '链路起点' ? node.label :")
  if (isVue) {
    next = next.replace(/" \? (?=[@:a-z])/g, '" ')
    next = next.replace(/' \? (?=[@:a-z])/g, "' ")
    next = next.replace(/ : ([a-z@])/g, ' :$1')
    next = next.replace(/:v-/g, 'v-')
  }
  // defineEmits overloads merged
  next = next.replace(/\): void \? \(e:/g, '): void\n  (e:')
  next = next.replace(/演示数据 \? \* 文档依据/g, '演示数据\n * 文档依据')
  next = next.replace(/V6\.0 \? \* 包含/g, 'V6.0\n * 包含')

  return next
}

let changed = 0
for (const file of walk(root)) {
  const original = fs.readFileSync(file, 'utf8')
  const fixed = fixContent(original, file)
  if (fixed !== original) {
    fs.writeFileSync(file, fixed, 'utf8')
    changed++
  }
}

console.log(`Fixed ${changed} files`)
