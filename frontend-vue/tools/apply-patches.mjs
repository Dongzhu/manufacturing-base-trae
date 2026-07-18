import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const toolsDir = path.dirname(fileURLToPath(import.meta.url))
const viewsRoot = path.join(toolsDir, '..', 'src', 'views')

async function writeVue(rel, content) {
  const out = path.join(viewsRoot, rel)
  fs.writeFileSync(out, content, 'utf8')
  if (fs.readFileSync(out, 'utf8').includes('????')) throw new Error(`Bad: ${rel}`)
  console.log('OK', rel)
}

function targetPath(file) {
  const base = file.replace(/\.mjs$/, '')
  const idx = base.indexOf('-')
  return idx === -1 ? null : `${base.slice(0, idx)}/${base.slice(idx + 1)}.vue`
}

for (const file of fs.readdirSync(path.join(toolsDir, 'patches')).filter((f) => f.endsWith('.mjs'))) {
  const rel = targetPath(file)
  if (!rel) continue
  const mod = await import(pathToFileURL(path.join(toolsDir, 'patches', file)).href)
  await writeVue(rel, typeof mod.default === 'string' ? mod.default : mod.default)
}

const { files } = await import(pathToFileURL(path.join(toolsDir, 'fix-encoding-data.mjs')).href)
for (const [rel, content] of Object.entries(files)) await writeVue(rel, content)

for (const file of fs.readdirSync(path.join(toolsDir, 'chunks')).filter((f) => f.endsWith('.mjs'))) {
  const mod = await import(pathToFileURL(path.join(toolsDir, 'chunks', file)).href)
  for (const [rel, content] of Object.entries(mod.default)) await writeVue(rel, content)
}

console.log('Done')
