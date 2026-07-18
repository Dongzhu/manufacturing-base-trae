import { useOutletContext } from 'react-router-dom'
import { FieldRecordListView } from './FieldRecordListView'

export type FieldModuleOutletContext = {
  fieldModuleKey: string
}

export function FieldRecordListRoute() {
  const { fieldModuleKey } = useOutletContext<FieldModuleOutletContext>()
  return <FieldRecordListView moduleKey={fieldModuleKey} />
}

export default FieldRecordListRoute
