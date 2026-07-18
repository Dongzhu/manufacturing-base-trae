/**
 * Restore ? and ?? removed by a bad batch replace in Vue/TS sources.
 */
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src')

function walk(dir, out = []) {
  for (const name of fs.readdirSync(dir)) {
    const p = path.join(dir, name)
    const st = fs.statSync(p)
    if (st.isDirectory()) walk(p, out)
    else if (/\.(vue|ts|tsx)$/.test(name)) out.push(p)
  }
  return out
}

function fix(content) {
  let s = content

  const replacements = [
    [/instanceof Error  e\.message/g, 'instanceof Error ? e.message'],
    [/\.items  \[\]/g, '.items ?? []'],
    [/\.total  0\b/g, '.total ?? 0'],
    [/\.amount  0\b/g, '.amount ?? 0'],
    [/total_amount  0\b/g, 'total_amount ?? 0'],
    [/tax_amount  0\b/g, 'tax_amount ?? 0'],
    [/confidence  0\b/g, 'confidence ?? 0'],
    [/isMobile  '95%'/g, "isMobile ? '95%'"],
    [/statusFilter\.value  \{/g, 'statusFilter.value ? {'],
    [/r\.issue_date  r\.issue_date/g, 'r.issue_date ? r.issue_date'],
    [/r\.due_date  r\.due_date/g, 'r.due_date ? r.due_date'],
    [/r\.created_at  r\.created_at/g, 'r.created_at ? r.created_at'],
    [/r\.created_at  new Date/g, 'r.created_at ? new Date'],
    [/item\.created_at  new Date/g, 'item.created_at ? new Date'],
    [/row\.receipt_date  new Date/g, 'row.receipt_date ? new Date'],
    [/\.toFixed\(2\)  '-'/g, ".toFixed(2) : '-'"],
    [/r\.invoice_kind \? \(INVOICE_KIND_LABELS\[r\.invoice_kind\]  r\.invoice_kind\)/g, 'r.invoice_kind ? (INVOICE_KIND_LABELS[r.invoice_kind] ?? r.invoice_kind)'],
    [/r\.invoice_kind  \(INVOICE/g, 'r.invoice_kind ? (INVOICE'],
    [/\.toFixed\(2\) : '-'/g, ".toFixed(2) : '-'"], // revert bad fix - use formatMoney instead manually
    [/kindMap\[r\.invoice_kind\]  r\.invoice_kind/g, 'kindMap[r.invoice_kind] ?? r.invoice_kind'],
    [/r\.tax_amount  formatAmount/g, 'r.tax_amount ? formatAmount'],
    [/r\.currency  'CNY'/g, "r.currency ?? 'CNY'"],
    [/INVOICE_STATUS\[r\.status\]  \{/g, 'INVOICE_STATUS[r.status] ?? {'],
    [/INVOICE_STATUS\[r\.status\]\.label  r\.status/g, 'INVOICE_STATUS[r.status]?.label ?? r.status'],
    [/r\.customer\.name  r\.buyer_name  '-'/g, "r.customer?.name ?? r.buyer_name ?? '-'"],
    [/r\.customer\.name  '-'/g, "r.customer?.name ?? '-'"],
    [/props\.fundType  'goods'/g, "props.fundType ?? 'goods'"],
    [/props\.fundType  \[\] :/g, 'props.fundType ? [] :'],
    [/props\.direction === 'receivable'  'var/g, "props.direction === 'receivable' ? 'var"],
    [/props\.direction === 'receivable'  '\+'/g, "props.direction === 'receivable' ? '+'"],
    [/PAYMENT_METHOD_LABELS\[r\.payment_method\]  r\.payment_method/g, 'PAYMENT_METHOD_LABELS[r.payment_method] ?? r.payment_method'],
    [/CASH_RECEIPT_STATUS_LABELS\[r\.status\]  \{/g, 'CASH_RECEIPT_STATUS_LABELS[r.status] ?? {'],
    [/\(b\.type  'default'\)/g, "(b.type ?? 'default')"],
    [/\)  \[\]/g, ') ?? []'],
    [/invRes\.items  \[\]/g, 'invRes.items ?? []'],
    [/payRes\.items  \[\]/g, 'payRes.items ?? []'],
    [/invItems = invRes\.items  \[\]/g, 'invItems = invRes.items ?? []'],
    [/payItems = payRes\.items  \[\]/g, 'payItems = payRes.items ?? []'],
    [/allData\.value = invRes\.items  \[\]/g, 'allData.value = invRes.items ?? []'],
    [/data\.value = res\.items  \[\]/g, 'data.value = res.items ?? []'],
    [/r\.issue_date  '-'/g, "r.issue_date ?? '-'"],
    [/r\.created_at  '-'/g, "r.created_at ?? '-'"],
    [/r\.issue_date\.slice\(0, 10\)  '-'/g, "r.issue_date?.slice(0, 10) ?? '-'"],
    [/r\.due_date\.slice\(0, 10\)  '-'/g, "r.due_date?.slice(0, 10) ?? '-'"],
    [/r\.created_at\.slice\(0, 16\)  '-'/g, "r.created_at?.slice(0, 16) ?? '-'"],
  ]

  for (const [re, rep] of replacements) {
    s = s.replace(re, rep)
  }

  // Ternary before h(NButton / h(NPopconfirm after condition on previous line
  s = s.replace(
    /(=== '[^']+'\))\n(\s+)h\((NButton|NPopconfirm)/g,
    "$1\n$2? h($3",
  )
  s = s.replace(
    /(=== '[^']+')\n(\s+)h\((NButton|NPopconfirm)/g,
    "$1\n$2? h($3",
  )

  // typeof ... === 'number'\n         new Date
  s = s.replace(
    /(typeof formData\.value\.receipt_date === 'number')\n(\s+)new Date/g,
    "$1\n$2? new Date",
  )

  // b.action === 'edit'\n             h(NButton
  s = s.replace(
    /(b\.action === 'edit')\n(\s+)h\(NButton/g,
    "$1\n$2? h(NButton",
  )

  return s
}

let changed = 0
for (const file of walk(root)) {
  const before = fs.readFileSync(file, 'utf8')
  const after = fix(before)
  if (after !== before) {
    fs.writeFileSync(file, after, 'utf8')
    changed++
    console.log('fixed:', path.relative(root, file))
  }
}
console.log(`Done. ${changed} files updated.`)
