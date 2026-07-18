import { onMounted, onUnmounted } from 'vue'
import { useBomStudioStore, type DataChangeType, type DataChangeEvent } from '@/stores/bomStudio'

export interface DataSyncOptions {
  listenerId: string
  onProjectSwitch?: (event: DataChangeEvent) => void
  onBatchSwitch?: (event: DataChangeEvent) => void
  onProductSwitch?: (event: DataChangeEvent) => void
  onBomSelect?: (event: DataChangeEvent) => void
  onItemTreeUpdate?: (event: DataChangeEvent) => void
  onDataRefresh?: (event: DataChangeEvent) => void
  onScopeChange?: (event: DataChangeEvent) => void
  onViewChange?: (event: DataChangeEvent) => void
  on3DStateChange?: (event: DataChangeEvent) => void
}



type HandlerKey = Exclude<keyof DataSyncOptions, 'listenerId'>

const handlerMapTyped: Record<DataChangeType, HandlerKey> = {
  'project-switch': 'onProjectSwitch',
  'batch-switch': 'onBatchSwitch',
  'product-switch': 'onProductSwitch',
  'bom-select': 'onBomSelect',
  'item-tree-update': 'onItemTreeUpdate',
  'tree-refresh': 'onItemTreeUpdate',
  'scope-change': 'onScopeChange',
  'view-change': 'onViewChange',
  'data-refresh': 'onDataRefresh',
  'search-complete': 'onDataRefresh',
  'undo-redo': 'onItemTreeUpdate',
  'bom-update': 'onDataRefresh',
  '3d-state-change': 'on3DStateChange',
}

export function useBomDataSync(options: DataSyncOptions) {
  const store = useBomStudioStore()
  const { listenerId, ...handlers } = options

  const enabledTypes = Object.entries(handlerMapTyped).filter(
    ([, key]) => (handlers as Record<string, unknown>)[key] !== undefined
  ).map(([type]) => type as DataChangeType)

  function handleEvent(event: DataChangeEvent) {
    const handlerKey = handlerMapTyped[event.type]
    const handler = handlers[handlerKey]
    if (handler) {
      try {
        handler(event)
      } catch (e) {
        console.error(`[useBomDataSync] Handler for ${event.type} failed:`, e)
      }
    }
  }

  onMounted(() => {
    store.onDataChange(listenerId, handleEvent, enabledTypes)
  })

  onUnmounted(() => {
    store.offDataChange(listenerId)
  })

  return {
    store,
    unsubscribe: () => store.offDataChange(listenerId),
    refreshCurrentBOM: () => store.reloadCurrentBOM(),
    refreshAllData: () => store.reloadAllData(),
  }
}

export function useAutoRefreshBomData(listenerId: string, refreshFn: () => void | Promise<void>) {
  return useBomDataSync({
    listenerId,
    onItemTreeUpdate: refreshFn,
    onDataRefresh: refreshFn,
    onProjectSwitch: refreshFn,
    onBatchSwitch: refreshFn,
    onProductSwitch: refreshFn,
  })
}