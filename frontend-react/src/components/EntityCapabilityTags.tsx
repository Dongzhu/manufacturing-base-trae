import { Space, Tag } from 'antd'
import { capabilityTags, getEntityCapability, getFieldModuleCapability } from '@shared/config/entityCapabilities'

export function EntityCapabilityTags({ entityKey }: { entityKey: string }) {
  const cap = getEntityCapability(entityKey)
  const tags = cap ? capabilityTags(cap) : []
  if (!tags.length) return null
  return (
    <Space size={8} wrap className="capability-tags">
      {tags.map((tag) => (
        <Tag key={tag} bordered={false}>
          {tag}
        </Tag>
      ))}
    </Space>
  )
}

export function FieldModuleCapabilityTags({ moduleKey }: { moduleKey: string }) {
  const cap = getFieldModuleCapability(moduleKey)
  const tags = cap ? capabilityTags(cap) : []
  if (!tags.length) return null
  return (
    <Space size={8} wrap className="capability-tags">
      {tags.map((tag) => (
        <Tag key={tag} bordered={false}>
          {tag}
        </Tag>
      ))}
    </Space>
  )
}
