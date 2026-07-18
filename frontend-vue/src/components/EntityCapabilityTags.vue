<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { NTag, NSpace } from 'naive-ui'
import { capabilityTags } from '@/config/entityCapabilities'
import { useCapabilitiesStore } from '@/stores/capabilities'

const props = defineProps<{
  entityKey: string
}>()

const capStore = useCapabilitiesStore()

onMounted(() => {
  void capStore.bootstrap()
})

const tags = computed(() => {
  const cap = capStore.resolve(props.entityKey)
  return cap ? capabilityTags(cap) : []
})
</script>

<template>
  <NSpace v-if="tags.length" class="capability-tags" :size="8">
    <NTag v-for="tag in tags" :key="tag" :bordered="false">{{ tag }}</NTag>
  </NSpace>
</template>
