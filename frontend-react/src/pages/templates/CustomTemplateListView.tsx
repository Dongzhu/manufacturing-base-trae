import { useCallback, useEffect, useMemo, useState } from 'react'
import { Button, Form, Input, Modal, Popconfirm, Select, Space, Table, Tabs, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  createCustomTemplate,
  deleteCustomTemplate,
  listCustomTemplates,
  renderTemplate,
  updateCustomTemplate,
  type CustomTemplate,
} from '@shared/api/templates'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'

const defaultHtml =
  '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.InspectionNo}} 检验报告</title></head><body><h1>质量检验报告</h1><p>单号：{{.InspectionNo}}</p></body></html>'

const entityOptions = [
  { label: '质检报告', value: 'quality_report' },
  { label: '采购单', value: 'purchase_order' },
  { label: '发货单', value: 'shipment' },
  { label: '验收报告', value: 'acceptance_report' },
]

export default function CustomTemplateListView() {
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<CustomTemplate[]>([])
  const [showEditor, setShowEditor] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [previewHtml, setPreviewHtml] = useState('')
  const [previewLoading, setPreviewLoading] = useState(false)
  const [form, setForm] = useState({
    template_code: '',
    template_name: '',
    entity_type: 'quality_report',
    template_type: 'html',
    content: defaultHtml,
    is_default: false,
  })

  const load = useCallback(async () => {
    setLoading(true)
    try {
      setData((await listCustomTemplates()).data)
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
      template_code: `RPT-${Date.now().toString(36).toUpperCase()}`,
      template_name: '',
      entity_type: 'quality_report',
      template_type: 'html',
      content: defaultHtml,
      is_default: false,
    })
    setPreviewHtml('')
    setShowEditor(true)
  }

  function openEdit(t: CustomTemplate) {
    setEditingId(t.id)
    setForm({
      template_code: t.template_code,
      template_name: t.template_name,
      entity_type: t.entity_type,
      template_type: t.template_type,
      content: t.content,
      is_default: t.is_default,
    })
    setPreviewHtml('')
    setShowEditor(true)
  }

  async function onPreview() {
    setPreviewLoading(true)
    try {
      setPreviewHtml(
        (
          await renderTemplate(form.entity_type, {
            InspectionNo: 'QC-2026-001',
            InspectionType: 'IQC',
            Result: '合格',
            ResultCode: 'pass',
            GeneratedAt: new Date().toLocaleString(),
            Measurements: { dimension: 10.01, appearance: '良好' },
          })
        ).data.html,
      )
    } catch (e) {
      message.error(e instanceof Error ? e.message : '预览失败')
    } finally {
      setPreviewLoading(false)
    }
  }

  async function submit() {
    if (!form.template_code || !form.template_name) {
      message.warning('编码和名称必填')
      return
    }
    try {
      if (editingId) await updateCustomTemplate(editingId, form)
      else await createCustomTemplate(form)
      message.success('已保存')
      setShowEditor(false)
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    }
  }

  async function handleDelete(id: string) {
    try {
      await deleteCustomTemplate(id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  const columns: ColumnsType<CustomTemplate> = useMemo(
    () => [
      { title: '编码', dataIndex: 'template_code', width: 120 },
      { title: '名称', dataIndex: 'template_name', minWidth: 160 },
      { title: '实体', dataIndex: 'entity_type', width: 120 },
      { title: '版本', dataIndex: 'version', width: 70 },
      { title: '默认', dataIndex: 'is_default', width: 70, render: (v: boolean) => (v ? '是' : '否') },
      {
        title: '操作',
        key: 'actions',
        width: 180,
        render: (_, r) => (
          <Space size="small">
            <Button type="link" onClick={() => openEdit(r)}>
              编辑
            </Button>
            <Popconfirm title="确认删除该模板？" onConfirm={() => handleDelete(r.id)}>
              <Button type="link" danger>
                删除
              </Button>
            </Popconfirm>
          </Space>
        ),
      },
    ],
    [],
  )

  return (
    <PageShell>
      <PageHeader
        title="报告模板"
        subtitle="网页模板 + 服务端模板语法 → 渲染版式报告"
        tags={<EntityCapabilityTags entityKey="quality_templates" />}
        extra={
          <Button type="primary" onClick={openCreate}>
            新建模板
          </Button>
        }
      />
      <GlassCard className="table-wrap">
        {!loading && !data.length ? (
          <EmptyHint
            title="暂无报告模板"
            description="创建网页模板用于质检/采购/发货/验收报告"
            action={
              <Button type="primary" onClick={openCreate}>
                新建模板
              </Button>
            }
          />
        ) : (
          <Table rowKey="id" columns={columns} dataSource={data} loading={loading} scroll={{ x: 720 }} />
        )}
      </GlassCard>
      <Modal
        title={editingId ? '编辑报告模板' : '新建报告模板'}
        open={showEditor}
        onCancel={() => setShowEditor(false)}
        onOk={submit}
        width={960}
        okText="保存"
      >
        <Form layout="vertical">
          <Space wrap>
            <Form.Item label="模板编码">
              <Input value={form.template_code} onChange={(e) => setForm({ ...form, template_code: e.target.value })} style={{ width: 180 }} />
            </Form.Item>
            <Form.Item label="模板名称">
              <Input value={form.template_name} onChange={(e) => setForm({ ...form, template_name: e.target.value })} style={{ width: 200 }} />
            </Form.Item>
            <Form.Item label="关联实体">
              <Select value={form.entity_type} options={entityOptions} onChange={(v) => setForm({ ...form, entity_type: v })} style={{ width: 160 }} />
            </Form.Item>
          </Space>
        </Form>
        <Tabs
          items={[
            {
              key: 'edit',
              label: '模板编辑',
              children: (
                <Input.TextArea
                  rows={16}
                  value={form.content}
                  placeholder="网页模板内容（支持模板变量）"
                  onChange={(e) => setForm({ ...form, content: e.target.value })}
                />
              ),
            },
            {
              key: 'preview',
              label: '实时预览',
              children: (
                <>
                  <Button loading={previewLoading} onClick={onPreview}>
                    渲染预览
                  </Button>
                  {previewHtml ? (
                    <iframe title="preview" className="preview-frame" srcDoc={previewHtml} style={{ width: '100%', height: 400, marginTop: 12, border: 'none' }} />
                  ) : (
                    <p className="hint text-hint">点击「渲染预览」查看模板效果</p>
                  )}
                </>
              ),
            },
          ]}
        />
      </Modal>
    </PageShell>
  )
}
