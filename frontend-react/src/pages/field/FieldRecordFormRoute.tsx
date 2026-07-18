import { useLocation, useOutletContext, useParams } from 'react-router-dom'
import { FieldRecordFormView } from './FieldRecordFormView'
import type { FieldModuleOutletContext } from './FieldRecordListRoute'

export function FieldRecordFormRoute() {
  const { fieldModuleKey } = useOutletContext<FieldModuleOutletContext>()
  const { id } = useParams()
  const location = useLocation()
  const isEdit = location.pathname.endsWith('/edit')
  return <FieldRecordFormView moduleKey={fieldModuleKey} recordId={id} isEdit={isEdit} />
}

export default FieldRecordFormRoute
