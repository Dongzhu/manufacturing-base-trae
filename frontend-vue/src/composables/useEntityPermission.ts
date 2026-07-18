import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { canEditEntity, canEditCapability as checkCap, canPerformWorkflowAction as checkWorkflow, canApproveCapability as checkApprove, resolveEntityEditRoute } from '@/config/entityLinks'

/** 基于角色、权限码与实体能力矩阵判断编辑权限 */
export function useEntityPermission() {
  const auth = useAuthStore()
  const roles = computed(() => auth.user?.roles ?? [])
  const permissions = computed(() => auth.user?.permissions ?? [])

  function canEdit(entityType: string, sourceType?: string): boolean {
    return canEditEntity(entityType, sourceType, roles.value, permissions.value)
  }

  function canEditCapability(capKey: string): boolean {
    return checkCap(capKey, roles.value, permissions.value)
  }

  function canWorkflowAction(capKey: string, action: string): boolean {
    return checkWorkflow(capKey, action, roles.value, permissions.value)
  }

  function canApprove(capKey: string): boolean {
    return checkApprove(capKey, roles.value, permissions.value)
  }

  function editRoute(entityType: string, sourceType?: string) {
    return resolveEntityEditRoute(entityType, sourceType)
  }

  return { roles, permissions, canEdit, canEditCapability, canWorkflowAction, canApprove, editRoute }
}
