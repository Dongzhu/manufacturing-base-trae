const PATH_PREFIX: Record<string, string> = {
  'delivery-receipts': '/logistics/receipts',
  installations: '/field/installations',
  acceptances: '/field/acceptances',
  assets: '/assets',
}

export function fieldModulePaths(moduleKey: string) {
  const base = PATH_PREFIX[moduleKey]
  if (!base) throw new Error(`未知现场模块: ${moduleKey}`)
  return {
    list: base,
    create: `${base}/create`,
    detail: (id: string) => `${base}/${id}`,
    edit: (id: string) => `${base}/${id}/edit`,
  }
}
