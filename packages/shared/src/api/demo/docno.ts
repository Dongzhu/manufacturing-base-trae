/** 演示模式单号：前缀 + yyyyMMdd + 4位当日序号（与后端 docno.Sequential 一致） */

export type DemoSetting = { key: string; value: string }

export function getSettingPrefix(settings: DemoSetting[] | undefined, key: string, fallback: string) {
  return settings?.find((x) => x.key === key)?.value?.trim() || fallback
}

export function nextDocNo(prefix: string, numbers: string[]) {
  const date = new Date().toISOString().slice(0, 10).replace(/-/g, '')
  const head = prefix + date
  const count = numbers.filter((no) => no.startsWith(head)).length + 1
  return `${head}${String(count).padStart(4, '0')}`
}

export function contractTypePrefix(contractType: string, settings?: DemoSetting[]) {
  const mapped: Record<string, string> = {
    purchase: 'PC',
    sales: 'SC',
    service: 'SV',
    installation: 'IN',
    acceptance: 'AC',
    framework: 'FW',
    finance: 'FC',
  }
  return mapped[contractType] ?? getSettingPrefix(settings, 'numbering.co_prefix', 'CT')
}

export function inventoryTxPrefix(txType: string) {
  if (txType === 'receipt') return 'IN'
  if (txType === 'issue') return 'OUT'
  return 'TXN'
}
