<script setup lang="ts">
import { computed } from 'vue'
import { getNavIcon } from '@/config/navIcons'

const props = withDefaults(
  defineProps<{
    name: string
    size?: number
    strokeWidth?: number
  }>(),
  {
    size: 20,
    strokeWidth: 1.75,
  },
)

const Icon = computed(() => getNavIcon(props.name))
</script>

<template>
  <component
    :is="Icon"
    v-if="Icon"
    class="nav-svg-icon"
    :size="size"
    :stroke-width="strokeWidth"
    aria-hidden="true"
  />
</template>

<style scoped>
.nav-svg-icon {
  display: block;
  flex-shrink: 0;
}
</style>
