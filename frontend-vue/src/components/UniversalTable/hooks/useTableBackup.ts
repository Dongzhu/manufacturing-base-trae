/**
 * useTableBackup — dual-mode (backend snapshot + local JSON) backup/restore
 *
 * Modes:
 *  - 'backend': POST to /api/backup  (server-side snapshot)
 *  - 'local':   save to localStorage as JSON Blob
 *  - 'both':    try backend, fallback to local on failure
 *
 * Usage:
 *   const { backup, restore, lastBackupAt } = useTableBackup({
 *     mode: 'both',
 *     endpoint: '/api/tables/sales-order/backup',
 *     tableId: 'sales-order-list',
 *   })
 */
import { ref, computed } from 'vue'
import type { BackupConfig, BackupMode } from '@/types/universal-table'

// ---------------------------------------------------------------------------
// Local storage helpers
// ---------------------------------------------------------------------------

function localKey(tableId: string) {
  return `ut-backup-${tableId}`
}

function saveLocal(tableId: string, payload: object): string {
  const key = localKey(tableId)
  const ts = new Date().toISOString()
  const record = { ts, data: payload }
  const json = JSON.stringify(record)
  try {
    localStorage.setItem(key, json)
  } catch {
    // quota exceeded — try to drop old entries
    const keys = Object.keys(localStorage).filter(k => k.startsWith('ut-backup-'))
    if (keys.length > 10) {
      const oldest = keys.sort()[0]
      localStorage.removeItem(oldest)
      localStorage.setItem(key, json)
    }
  }
  return ts
}

function loadLocal(tableId: string): { ts: string; data: object } | null {
  try {
    const raw = localStorage.getItem(localKey(tableId))
    if (!raw) return null
    return JSON.parse(raw)
  } catch {
    return null
  }
}

function clearLocal(tableId: string) {
  localStorage.removeItem(localKey(tableId))
}

// ---------------------------------------------------------------------------
// useTableBackup
// ---------------------------------------------------------------------------

export interface UseTableBackupOptions {
  mode?: BackupMode
  endpoint?: string
  tableId: string
  /** Auto-backup before destructive operations */
  autoBackup?: boolean
}

export function useTableBackup<T extends Record<string, unknown> = Record<string, unknown>>(
  options: UseTableBackupOptions,
) {
  const {
    mode = 'both',
    tableId,
    autoBackup = true,
  } = options

  const isBackingUp = ref(false)
  const isRestoring = ref(false)
  const lastBackupAt = ref<string | null>(null)
  const backupError = ref<unknown>(null)

  // Load last backup timestamp from local
  const local = loadLocal(tableId)
  if (local) lastBackupAt.value = local.ts

  const hasLocalBackup = computed(() => !!local)

  // ---------------------------------------------------------------------------
  // Backend snapshot
  // ---------------------------------------------------------------------------

  async function backupBackend(rows: T[]): Promise<boolean> {
    if (!options.endpoint) return false
    try {
      const res = await fetch(options.endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ rows, tableId }),
      })
      return res.ok
    } catch {
      return false
    }
  }

  // ---------------------------------------------------------------------------
  // Core backup
  // ---------------------------------------------------------------------------

  async function backup(rows: T[]): Promise<{ success: boolean; ts: string | null }> {
    isBackingUp.value = true
    backupError.value = null
    try {
      let ts: string | null = null

      if (mode === 'backend' || mode === 'both') {
        const ok = await backupBackend(rows)
        if (ok) {
          ts = new Date().toISOString()
        } else if (mode === 'both') {
          ts = saveLocal(tableId, rows)
        }
      } else {
        ts = saveLocal(tableId, rows)
      }

      if (ts) lastBackupAt.value = ts
      return { success: true, ts }
    } catch (e) {
      backupError.value = e
      return { success: false, ts: null }
    } finally {
      isBackingUp.value = false
    }
  }

  // ---------------------------------------------------------------------------
  // Core restore
  // ---------------------------------------------------------------------------

  async function restore(): Promise<{ rows: T[]; source: 'backend' | 'local' | null }> {
    isRestoring.value = true
    try {
      // Try backend first
      if ((mode === 'backend' || mode === 'both') && options.endpoint) {
        try {
          const res = await fetch(`${options.endpoint}?tableId=${tableId}`, {
            method: 'GET',
          })
          if (res.ok) {
            const json = await res.json()
            return { rows: json.rows ?? [], source: 'backend' }
          }
        } catch {
          // fall through to local
        }
      }

      // Fallback to local
      if (mode === 'local' || mode === 'both') {
        const local = loadLocal(tableId)
        if (local) {
          return { rows: local.data as T[], source: 'local' }
        }
      }

      return { rows: [], source: null }
    } finally {
      isRestoring.value = false
    }
  }

  // ---------------------------------------------------------------------------
  // Clear
  // ---------------------------------------------------------------------------

  function clear() {
    clearLocal(tableId)
    lastBackupAt.value = null
  }

  return {
    backup,
    restore,
    clear,
    isBackingUp,
    isRestoring,
    lastBackupAt,
    backupError,
    hasLocalBackup,
  }
}
