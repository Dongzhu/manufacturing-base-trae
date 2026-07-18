export interface VersionInfo {
  id: string
  version: string
  title: string
  description: string
  createdAt: string
  createdBy: string
  snapshot: string
}

export interface ChangeRecord {
  id: string
  field: string
  oldValue: string | null
  newValue: string | null
  changedAt: string
  changedBy: string
  versionId: string
}

export interface DiffResult {
  added: Array<{ path: string; value: any }>
  removed: Array<{ path: string; value: any }>
  modified: Array<{ path: string; oldValue: any; newValue: any }>
}

const versions: Map<string, VersionInfo[]> = new Map()
const changes: Map<string, ChangeRecord[]> = new Map()

function generateId(): string {
  return `v${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
}

export function createVersion(
  templateId: string,
  title: string,
  description: string,
  snapshot: string,
  createdBy: string,): VersionInfo {
  const version: VersionInfo = {
    id: generateId(),
    version: `V${(getVersions(templateId).length + 1).toString().padStart(2, '0')}`,
    title,
    description,
    createdAt: new Date().toISOString(),
    createdBy,
    snapshot,
  }

  if (!versions.has(templateId)) {
    versions.set(templateId, [])
  }
  versions.get(templateId)!.unshift(version)
  return version
}

export function getVersions(templateId: string): VersionInfo[] {
  return versions.get(templateId) || []
}

export function getVersion(templateId: string, versionId: string): VersionInfo | undefined {
  return getVersions(templateId).find((v) => v.id === versionId)
}

export function restoreVersion(templateId: string, versionId: string): string | null {
  const version = getVersion(templateId, versionId)
  return version?.snapshot || null
}

export function compareVersions(
  templateId: string,
  versionId1: string,
  versionId2: string,): DiffResult {
  const v1 = getVersion(templateId, versionId1)
  const v2 = getVersion(templateId, versionId2)

  if (!v1 || !v2) {
    return { added: [], removed: [], modified: [] }
  }

  const obj1 = JSON.parse(v1.snapshot)
  const obj2 = JSON.parse(v2.snapshot)

  return diffObjects(obj1, obj2, '')
}

function diffObjects(
  obj1: any,
  obj2: any,
  prefix: string): DiffResult {
  const result: DiffResult = { added: [], removed: [], modified: [] }
  const allKeys = new Set([...Object.keys(obj1), ...Object.keys(obj2)])

  for (const key of allKeys) {
    const path = prefix ? `${prefix}.${key}` : key

    if (!(key in obj1)) {
      result.added.push({ path, value: obj2[key] })
    } else if (!(key in obj2)) {
      result.removed.push({ path, value: obj1[key] })
    } else if (obj1[key] !== obj2[key]) {
      if (
        typeof obj1[key] === 'object' &&
        typeof obj2[key] === 'object' &&
        obj1[key] !== null &&
        obj2[key] !== null
      ) {
        const nested = diffObjects(obj1[key], obj2[key], path)
        result.added.push(...nested.added)
        result.removed.push(...nested.removed)
        result.modified.push(...nested.modified)
      } else {
        result.modified.push({ path, oldValue: obj1[key], newValue: obj2[key] })
      }
    }
  }

  return result
}

export function recordChange(
  templateId: string,
  field: string,
  oldValue: string | null,
  newValue: string | null,
  changedBy: string,
  versionId: string,): ChangeRecord {
  const change: ChangeRecord = {
    id: generateId(),
    field,
    oldValue,
    newValue,
    changedAt: new Date().toISOString(),
    changedBy,
    versionId,
  }

  if (!changes.has(templateId)) {
    changes.set(templateId, [])
  }
  changes.get(templateId)!.unshift(change)
  return change
}

export function getChanges(templateId: string): ChangeRecord[] {
  return changes.get(templateId) || []
}

export function getChangesByVersion(templateId: string, versionId: string): ChangeRecord[] {
  return getChanges(templateId).filter((c) => c.versionId === versionId)
}

export function deleteVersion(templateId: string, versionId: string): boolean {
  const templateVersions = versions.get(templateId)
  if (!templateVersions) return false

  const index = templateVersions.findIndex((v) => v.id === versionId)
  if (index === -1) return false

  templateVersions.splice(index, 1)
  return true
}

export function formatVersion(version: string): string {
  return version
}

export function getVersionNumber(version: string): number {
  const match = version.match(/V(\d+)/)
  return match ? parseInt(match[1], 10) : 0
}