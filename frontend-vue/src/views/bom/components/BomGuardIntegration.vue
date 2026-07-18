<script setup lang="ts">
// BOM 安全机制集成条:把 BomGuardToolbar + 所有 dialog 集中管理,便于 3 个 BOM 视图复用
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import BomGuardToolbar from './BomGuardToolbar.vue'
import BomGuardSessionDialog from './BomGuardSessionDialog.vue'
import BomApprovalDialog from './BomApprovalDialog.vue'
import BomStagingReportDialog from './BomStagingReportDialog.vue'
import { useBomGuardStore } from '@/stores/bomGuardStore'
import type { BomScope } from '@/types/bom-guard'

const props = defineProps<{
  bomId: string
  bomScope: BomScope
}>()

defineEmits<{
  // 当编辑被守卫时由父组件触发,以便将改动应用到沙箱
  'commit-edit': [{ op: 'create' | 'update' | 'delete'; entity_type: string; entity_id?: string; new_value?: Record<string, unknown> }]
}>()

const store = useBomGuardStore()
const router = useRouter()

const showSession = ref(false)
const showApproval = ref(false)
const showStaging = ref(false)

// 当父组件切换 BOM 时,如果当前有活动会话且 bomId 不匹配,询问用户是否重置
watch(() => props.bomId, (newId) => {
  if (store.currentSession && store.currentSession.bom_id !== newId) {
    // 自动重置(简化流程)
    store.reset()
  }
})

function gotoApprovalCenter() {
  router.push('/bom/approval-center')
}
</script>

<template>
  <div class="bom-guard-integration">
    <BomGuardToolbar
      @open-session="showSession = true"
      @submit-approval="showApproval = true"
      @view-staging="showStaging = true"
      @goto-approval-center="gotoApprovalCenter"
    />

    <BomGuardSessionDialog
      v-model:show="showSession"
      @opened="(_) => { /* session opened, store 已经更新 */ }"
    />

    <BomApprovalDialog
      v-model:show="showApproval"
    />

    <BomStagingReportDialog
      v-model:show="showStaging"
    />
  </div>
</template>

<style scoped>
.bom-guard-integration {
  margin-bottom: 0;
}
</style>
