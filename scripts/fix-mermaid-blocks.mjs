import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(__dirname, '..');
const targetDir = path.join(root, 'docs', '架构设计');
const extraFiles = [path.join(targetDir, 'README.md')];

function fixMermaidCode(code) {
  return code
    .replace(/<br\s*\/?>/gi, '\\n')
    .replace(/\u2014/g, '-')
    .replace(/\s*\u00b7\s*/g, ' / ')
    .replace(/\u2192/g, '->')
    .replace(/ ,  /g, ' / ')
    .replace(/\?(\s*"\})/g, '$1');
}

function fixFile(filePath) {
  const original = fs.readFileSync(filePath, 'utf8');
  const fixed = original.replace(/^```mermaid\r?\n([\s\S]*?)\r?\n```/gm, (block, code) => {
    const next = fixMermaidCode(code);
    if (next === code) return block;
    return '```mermaid\n' + next + '\n```';
  });
  if (fixed !== original) {
    fs.writeFileSync(filePath, fixed, 'utf8');
    return true;
  }
  return false;
}

const files = fs.readdirSync(targetDir).filter((f) => f.endsWith('.md'));
const allFiles = [...new Set([...files.map((f) => path.join(targetDir, f)), ...extraFiles])];
let changed = 0;
for (const full of allFiles) {
  if (!fs.existsSync(full)) continue;
  if (fixFile(full)) {
    changed++;
    console.log('fixed:', path.relative(root, full));
  }
}

console.log(`done, ${changed} file(s) updated`);
