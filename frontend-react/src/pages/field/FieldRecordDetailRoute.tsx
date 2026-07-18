import { useOutletContext, useParams } from 'react-router-dom'
import { FieldRecordDetailView } from './FieldRecordDetailView'
import type { FieldModuleOutletContext } from './FieldRecordListRoute'

export function FieldRecordDetailRoute() {
  const { fieldModuleKey } = useOutletContext<FieldModuleOutletContext>()
  const { id = '' } = useParams()
  return <FieldRecordDetailView moduleKey={fieldModuleKey} recordId={id} />
}

export default FieldRecordDetailRoute
