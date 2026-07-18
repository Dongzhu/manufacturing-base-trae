<script setup lang="ts">
import ProjectScopeTreeSelect from '@/components/ProjectScopeTreeSelect.vue'
import { NTag } from 'naive-ui'
import { useWorkScope } from '@/composables/useWorkScope'

const { isScoped, label } = useWorkScope()
</script>

<template>
  <div class="list-scope-bar">
    <ProjectScopeTreeSelect variant="compact" :auto-scope="true" :width="380" />
    <NTag v-if="isScoped" type="info" size="small" :bordered="false" class="scope-tag">
      {{ label }}
    </NTag>
  </div>
</template>

<style scoped>
.list-scope-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.scope-tag {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
