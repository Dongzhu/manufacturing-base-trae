import { Button, Card, Form, Input, InputNumber, Select, Space } from 'antd'
import type { SchemaField } from '@shared/api/quality'

interface SchemaFieldEditorProps {
  fields: SchemaField[]
  onChange: (fields: SchemaField[]) => void
}

const typeOptions = [
  { label: '数字', value: 'number' },
  { label: '文本', value: 'text' },
  { label: '选项', value: 'select' },
]

export function SchemaFieldEditor({ fields, onChange }: SchemaFieldEditorProps) {
  function update(idx: number, patch: Partial<SchemaField>) {
    onChange(fields.map((f, i) => (i === idx ? { ...f, ...patch } : f)))
  }

  function addField() {
    onChange([...fields, { key: `field_${fields.length + 1}`, type: 'text', label: '新字段', required: false }])
  }

  function removeField(idx: number) {
    onChange(fields.filter((_, i) => i !== idx))
  }

  function moveField(idx: number, dir: -1 | 1) {
    const target = idx + dir
    if (target < 0 || target >= fields.length) return
    const next = [...fields]
    ;[next[idx], next[target]] = [next[target], next[idx]]
    onChange(next)
  }

  return (
    <div className="schema-editor">
      {fields.map((field, idx) => (
        <Card key={idx} size="small" className="glass-card" style={{ marginBottom: 12 }}>
          <Space wrap align="start">
            <Form.Item label="标识">
              <Input value={field.key} onChange={(e) => update(idx, { key: e.target.value })} style={{ width: 120 }} />
            </Form.Item>
            <Form.Item label="标签">
              <Input value={field.label ?? ''} onChange={(e) => update(idx, { label: e.target.value })} style={{ width: 140 }} />
            </Form.Item>
            <Form.Item label="类型">
              <Select value={field.type} options={typeOptions} onChange={(v) => update(idx, { type: v })} style={{ width: 100 }} />
            </Form.Item>
            {field.type === 'number' && (
              <>
                <Form.Item label="最小值">
                  <InputNumber value={field.min ?? null} step={0.01} onChange={(v) => update(idx, { min: v ?? undefined })} />
                </Form.Item>
                <Form.Item label="最大值">
                  <InputNumber value={field.max ?? null} step={0.01} onChange={(v) => update(idx, { max: v ?? undefined })} />
                </Form.Item>
              </>
            )}
            {field.type === 'select' && (
              <Form.Item label="选项（逗号分隔）">
                <Input
                  value={(field.options ?? []).join(', ')}
                  placeholder="合格, 不合格"
                  onChange={(e) =>
                    update(idx, {
                      options: e.target.value
                        .split(/[,，]/)
                        .map((s) => s.trim())
                        .filter(Boolean),
                    })
                  }
                  style={{ width: 200 }}
                />
              </Form.Item>
            )}
          </Space>
          <Space>
            <Button disabled={idx === 0} onClick={() => moveField(idx, -1)}>
              上移
            </Button>
            <Button disabled={idx === fields.length - 1} onClick={() => moveField(idx, 1)}>
              下移
            </Button>
            <Button danger type="link" onClick={() => removeField(idx)}>
              删除
            </Button>
          </Space>
        </Card>
      ))}
      <Button block type="dashed" onClick={addField}>
        + 添加字段
      </Button>
    </div>
  )
}
