import { defineStore, acceptHMRUpdate } from 'pinia'
import { ref } from 'vue'
import { listEntityCapabilities } from '@/api/capabilities'
import { ENTITY_CAPABILITIES, getEntityCapability, type EntityCapability } from '@/config/entityCapabilities'

export const useCapabilitiesStore = defineStore('capabilities', () => {
  const ready = ref(false)
  const remote = ref<Record<string, EntityCapability>>({})

  async function bootstrap() {
    if (ready.value) return
    try {
      const res = await listEntityCapabilities()
      remote.value = Object.fromEntries(res.map((c) => [c.key, c]))
    } catch {
      remote.value = {}
    } finally {
      ready.value = true
    }
  }

  function resolve(key: string): EntityCapability | undefined {
    return remote.value[key] ?? getEntityCapability(key)
  }

  function all(): EntityCapability[] {
    if (Object.keys(remote.value).length) return Object.values(remote.value)
    return ENTITY_CAPABILITIES
  }

  return { ready, remote, bootstrap, resolve, all }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useCapabilitiesStore, import.meta.hot))
}
