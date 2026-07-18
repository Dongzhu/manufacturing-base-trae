import { Form, Input, InputNumber, Select } from 'antd'
import type { SchemaField } from '@shared/api/quality'

interface DynamicSchemaFormProps {
  schema: { fields?: SchemaField[] } | null
  value: Record<string, unknown>
  onChange: (value: Record<string, unknown>) => void
  disabled?: boolean
}

export function DynamicSchemaForm({ schema, value, onChange, disabled }: DynamicSchemaFormProps) {
  const fields = schema?.fields ?? []

  function update(key: string, val: unknown) {
    onChange({ ...value, [key]: val })
  }

  return (
    <Form layout="vertical" disabled={disabled}>
      {fields.map((field) => (
        <Form.Item key={field.key} label={field.label ?? field.key} required={field.required}>
          {field.type === 'number' ? (
            <InputNumber
              value={(value[field.key] as number) ?? null}
              min={field.min}
              max={field.max}
              step={0.01}
              style={{ width: '100%' }}
              onChange={(v) => update(field.key, v)}
            />
          ) : field.options?.length ? (
            <Select
              value={(value[field.key] as string) ?? undefined}
              options={field.options.map((o) => ({ label: o, value: o }))}
              onChange={(v) => update(field.key, v)}
            />
          ) : (
            <Input value={String(value[field.key] ?? '')} onChange={(e) => update(field.key, e.target.value)} />
          )}
        </Form.Item>
      ))}
    </Form>
  )
}
