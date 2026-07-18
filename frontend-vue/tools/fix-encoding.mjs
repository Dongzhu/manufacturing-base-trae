import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { files } from './fix-encoding-data.mjs'

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'views')

for (const [rel, content] of Object.entries(files)) {
  const file = path.join(root, rel)
  fs.writeFileSync(file, content, { encoding: 'utf8' })
  const check = fs.readFileSync(file, 'utf8')
  if (check.includes('????')) {
    throw new Error(`Verification failed for ${rel}`)
  }
  console.log('OK', rel)
}

console.log(`Done: ${Object.keys(files).length} files`)
