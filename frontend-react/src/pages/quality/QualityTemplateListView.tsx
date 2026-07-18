import { useCallback, useEffect, useMemo, useState } from 'react'
import { Button, Form, Input, Modal, Popconfirm, Select, Space, Table, Tabs, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  createQualityTemplate,
  deleteQualityTemplate,
  listTemplates,
  updateQualityTemplate,
  type QualityTemplate,
  type SchemaField,
} from '@shared/api/quality'
import { formatInspectionType } from '@shared/config/displayLabels'
import { DynamicSchemaForm } from '@/components/DynamicSchemaForm'
import { SchemaFieldEditor } from '@/components/SchemaFieldEditor'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'

function parseFields(tpl?: QualityTemplate): SchemaField[] {
  if (!tpl?.schema_definition) return []
  const def = typeof tpl.schema_definition === 'object' ? tpl.schema_definition : JSON.parse(tpl.schema_definition as string)
  return def?.fields ?? []
}

export default function QualityTemplateListView() {
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<QualityTemplate[]>([])
  const [showEditor, setShowEditor] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [previewValues, setPreviewValues] = useState<Record<string, unknown>>({})
  const [form, setForm] = useState({
    template_code: '',
    template_name: '',
    template_type: 'IQC',
    fields: [] as SchemaField[],
  })

  const load = useCallback(async () => {
    setLoading(true)
    try {
      setData((await listTemplates()).data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  function openCreate() {
    setEditingId(null)
    setForm({
      template_code: '',
      template_name: '',
      template_type: 'IQC',
      fields: [
        { key: 'dimension', type: 'number', label: '尺寸公差(mm)', required: true, min: 9.8, max: 10.2 },
        { key: 'appearance', type: 'select', label: '外观', required: true, options: ['良好', '有瑕疵'] },
      ],
    })
    setPreviewValues({})
    setShowEditor(true)
  }

  function openEdit(t: QualityTemplate) {
    setEditingId(t.id)
    setForm({
      template_code: t.template_code,
      template_name: t.template_name,
      template_type: t.template_type,
      fields: parseFields(t),
    })
    setPreviewValues({})
    setShowEditor(true)
  }

  async function handleDelete(t: QualityTemplate) {
    try {
      await deleteQualityTemplate(t.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  async function submit() {
    if (!form.template_code || !form.template_name) {
      message.warning('编码和名称必填')
      return
    }
    if (!form.fields.length) {
      message.warning('请至少添加一个检验字段')
      return
    }
    const payload = {
      template_code: form.template_code,
      template_name: form.template_name,
      template_type: form.template_type,
      is_default: false,
      schema_definition: { fields: form.fields },
    }
    try {
      if (editingId) await updateQualityTemplate(editingId, payload)
      else await createQualityTemplate(payload)
      message.success('已保存')
      setShowEditor(false)
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    }
  }

  const columns: ColumnsType<QualityTemplate> = useMemo(
    () => [
      { title: '编码', dataIndex: 'template_code', width: 120 },
      { title: '名称', dataIndex: 'template_name', minWidth: 160 },
      { title: '类型', dataIndex: 'template_type', width: 100, render: (v: string) => formatInspectionType(v) },
      {
        title: '字段数',
        key: 'fields',
        width: 80,
        render: (_, r) => {
          const def = typeof r.schema_definition === 'object' ? r.schema_definition : null
          return def?.fields?.length ?? 0
        },
      },
      { title: '默认', dataIndex: 'is_default', width: 70, render: (v: boolean) => (v ? '是' : '否') },
      {
        title: '操作',
        key: 'actions',
        width: 160,
        render: (_, r) => (
          <Space size={4}>
            <Button type="link" onClick={() => openEdit(r)}>
              编辑
            </Button>
            {!r.is_default && (
              <Popconfirm title="确认删除该检验模板？" onConfirm={() => handleDelete(r)}>
                <Button type="link" danger>
                  删除
                </Button>
              </Popconfirm>
            )}
          </Space>
        ),
      },
    ],
    [],
  )

  return (
    <PageShell>
      <PageHeader
        title="检验模板"
        subtitle="字段定义 → 字段编辑 → 驱动动态检验表单"
        extra={
          <Button type="primary" onClick={openCreate}>
            新建模板
          </Button>
        }
      />
      <GlassCard className="table-wrap">
        {!loading && !data.length ? (
          <EmptyHint title="暂无检验模板" description="创建 Schema 模板后可用于 IQC/IPQC 等检验" action={<Button onClick={openCreate}>新建模板</Button>} />
        ) : (
          <Table rowKey="id" columns={columns} dataSource={data} loading={loading} scroll={{ x: 680 }} />
        )}
      </GlassCard>
      <Modal
        title={editingId ? '编辑检验模板' : '新建检验模板'}
        open={showEditor}
        onCancel={() => setShowEditor(false)}
        onOk={submit}
        width={720}
        okText="保存"
      >
        <Form layout="vertical">
          <Form.Item label="模板编码">
            <Input value={form.template_code} onChange={(e) => setForm({ ...form, template_code: e.target.value })} />
          </Form.Item>
          <Form.Item label="模板名称">
            <Input value={form.template_name} onChange={(e) => setForm({ ...form, template_name: e.target.value })} />
          </Form.Item>
          <Form.Item label="检验类型">
            <Select
              value={form.template_type}
              options={['IQC', 'IPQC', 'FQC', 'OQC'].map((v) => ({ label: v, value: v }))}
              onChange={(v) => setForm({ ...form, template_type: v })}
            />
          </Form.Item>
        </Form>
        <Tabs
          items={[
            {
              key: 'fields',
              label: '字段定义',
              children: <SchemaFieldEditor fields={form.fields} onChange={(fields) => setForm({ ...form, fields })} />,
            },
            {
              key: 'preview',
              label: '表单预览',
              children: <DynamicSchemaForm schema={{ fields: form.fields }} value={previewValues} onChange={setPreviewValues} />,
            },
          ]}
        />
      </Modal>
    </PageShell>
  )
}
