import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Empty, Form, Input, InputNumber, Modal, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  listBOMs, listProducts, createBOM, type BOM, type Product,
} from '@shared/api/production'
import { listMaterials } from '@shared/api/purchase'
import { PageHeader, PageShell, GlassCard } from '@/components/PageLayout'

interface MaterialRow {
  material_id: string
  quantity: number
  unit: string
  scrap_rate: number
}

export default function BOMListView() {
  const navigate = useNavigate()
  const [products, setProducts] = useState<{ id: string; name: string }[]>([])
  const [selectedProduct, setSelectedProduct] = useState<string | null>(null)
  const [boms, setBoms] = useState<BOM[]>([])
  const [loading, setLoading] = useState(false)
  const [materials, setMaterials] = useState<{ value: string; label: string }[]>([])
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm()

  const loadBoms = useCallback(async (productId: string) => {
    setLoading(true)
    try {
      const res = await listBOMs(productId)
      setBoms(res.data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  // 单次 effect：并行加载 products + materials，然后选中第一个产品并加载 BOM
  // 修复原"loadProducts 设置 selectedProduct → useEffect 二次触发 loadBoms"瀑布
  const initOnceRef = useRef(false)
  useEffect(() => {
    if (initOnceRef.current) return
    initOnceRef.current = true
    void (async () => {
      try {
        // 并行：products + materials 字典
        const [prodRes, matRes] = await Promise.all([
          listProducts(),
          listMaterials({ page: 1, page_size: 200 }),
        ])
        const list = prodRes.data?.items ?? []
        setProducts(list)
        setMaterials(matRes.data.items.map((m) => ({ value: m.id, label: m.name })))
        if (list.length) {
          const first = list[0]
          setSelectedProduct(first.id)
          await loadBoms(first.id)
        }
      } catch (e) {
        message.error(e instanceof Error ? e.message : '初始化失败')
      }
    })()
  }, [loadBoms])

  const handleSelect = useCallback(async (productId: string) => {
    setSelectedProduct(productId)
    await loadBoms(productId)
  }, [loadBoms])

  const openCreate = useCallback(() => {
    form.resetFields()
    setOpen(true)
  }, [form])

  const submitForm = useCallback(async () => {
    if (!selectedProduct) {
      message.warning('请先选择产品')
      return
    }
    try {
      const values = await form.validateFields()
      const rows: MaterialRow[] = values.rows ?? []
      await createBOM({
        product_id: selectedProduct,
        version: values.version,
        is_active: false,
        items: rows.map((r) => ({
          material_id: r.material_id,
          quantity: r.quantity,
          unit: r.unit ?? 'pcs',
        })),
      })
      message.success('BOM 已创建')
      setOpen(false)
      await loadBoms(selectedProduct)
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(e instanceof Error ? e.message : '创建失败')
    }
  }, [form, selectedProduct, loadBoms])

  // 稳定 columns
  const columns = useMemo<ColumnsType<BOM>>(() => [
    { title: '产品', key: 'product', render: (_, r) => r.product_id },
    { title: '版本', dataIndex: 'version', width: 80 },
    {
      title: '状态', dataIndex: 'is_active', width: 100,
      render: (active: boolean) => (
        <Tag color={active ? 'success' : 'default'}>{active ? '生效' : '草稿'}</Tag>
      ),
    },
    { title: '组件数', key: 'count', width: 80, render: (_, r) => r.items?.length ?? 0 },
  ], [])

  return (
    <PageShell>
      <PageHeader
        title="物料清单 BOM"
        subtitle="按产品维护多版本物料清单，支持生效与废弃"
        extra={
          <Space wrap>
            <Select
              style={{ width: 220 }}
              placeholder="选择产品"
              value={selectedProduct ?? undefined}
              onChange={handleSelect}
              options={products.map((p) => ({ value: p.id, label: p.name }))}
            />
            <Button type="primary" onClick={openCreate} disabled={!selectedProduct}>新建 BOM</Button>
          </Space>
        }
      />
      <GlassCard>
        {boms.length === 0 ? (
          <Empty description={selectedProduct ? '该产品暂无 BOM' : '请选择产品'} />
        ) : (
          <Table rowKey="id" columns={columns} dataSource={boms} loading={loading} scroll={{ y: 480 }} pagination={false} />
        )}
      </GlassCard>
      <Modal title="新建 BOM" open={open} onCancel={() => setOpen(false)} onOk={submitForm} width={640} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="version" label="版本号" rules={[{ required: true }]}>
            <Input placeholder="如 V1.0" />
          </Form.Item>
          <Form.List name="rows">
            {(fields, { add, remove }) => (
              <>
                {fields.map((f) => (
                  <Space key={f.key} align="baseline" className="mb-8">
                    <Form.Item name={[f.name, 'material_id']} rules={[{ required: true }]}>
                      <Select options={materials} placeholder="物料" style={{ width: 200 }} />
                    </Form.Item>
                    <Form.Item name={[f.name, 'quantity']} rules={[{ required: true }]}>
                      <InputNumber placeholder="数量" min={0.001} />
                    </Form.Item>
                    <Form.Item name={[f.name, 'unit']} initialValue="pcs">
                      <Input placeholder="单位" style={{ width: 80 }} />
                    </Form.Item>
                    <Form.Item name={[f.name, 'scrap_rate']} initialValue={0}>
                      <InputNumber placeholder="损耗率" min={0} max={1} step={0.01} />
                    </Form.Item>
                    <Button onClick={() => remove(f.name)} danger>删除</Button>
                  </Space>
                ))}
                <Button type="dashed" onClick={() => add({ unit: 'pcs', scrap_rate: 0 })} block>+ 添加组件</Button>
              </>
            )}
          </Form.List>
        </Form>
      </Modal>
    </PageShell>
  )
}
