import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), '..')
const src = path.join(root, 'src/views/finance/InvoiceListView.vue')
const dst = path.join(root, 'tools/patches/finance-InvoiceListView.mjs')
const content = fs.readFileSync(src, 'utf8')
fs.writeFileSync(dst, `export default ${JSON.stringify(content)}`)
console.log('finance patch written')
