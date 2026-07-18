import { Alert, Button } from 'antd'
import { useWorkContextStore } from '@/stores/workContext'

export function WorkContextBar() {
  const { isScoped, bannerText, stageHint, enterGlobal } = useWorkContextStore()
  if (!isScoped) return null
  return (
    <Alert
      type="info"
      showIcon
      message={bannerText}
      description={stageHint()}
      action={
        <Button size="small" onClick={enterGlobal}>
          退出隔离视图
        </Button>
      }
      style={{ marginBottom: 16 }}
    />
  )
}

export function ListScopeBar() {
  const { isScoped, label } = useWorkContextStore()
  if (!isScoped) return null
  return (
    <Alert type="warning" showIcon message={`列表已按工作上下文过滤：${label}`} style={{ marginBottom: 12 }} />
  )
}
