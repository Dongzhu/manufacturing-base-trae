/** Reconcile stored work-scope against backend state */

import type { WorkScopeSnapshot } from './work-scope'

export async function reconcileWorkScope(
  stored: WorkScopeSnapshot
): Promise<WorkScopeSnapshot> {
  // In real mode this would call the backend to verify the project/batch still exists
  // and is in the expected stage. For now just return the stored scope as-is.
  return { ...stored }
}
