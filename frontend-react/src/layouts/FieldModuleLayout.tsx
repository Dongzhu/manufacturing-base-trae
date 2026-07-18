import { Outlet } from 'react-router-dom'
import type { FieldModuleOutletContext } from '@/pages/field/FieldRecordListRoute'

export function FieldModuleLayout({ fieldModuleKey }: { fieldModuleKey: string }) {
  return <Outlet context={{ fieldModuleKey } satisfies FieldModuleOutletContext} />
}
