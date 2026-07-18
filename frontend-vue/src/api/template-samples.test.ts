import { describe, it, expect, vi, beforeEach } from 'vitest'

const { getMock, postMock, putMock, deleteMock } = vi.hoisted(() => ({
  getMock: vi.fn(),
  postMock: vi.fn(),
  putMock: vi.fn(),
  deleteMock: vi.fn(),
}))

vi.mock('./request', () => ({
  default: {
    get: getMock,
    post: postMock,
    put: putMock,
    delete: deleteMock,
  },
}))

import {
  FIELD_TYPES,
  DATA_SOURCE_TYPES,
  listTemplateSamples,
  getTemplateSample,
  createTemplateSample,
  updateTemplateSample,
  microAdjustTemplateSample,
  deleteTemplateSample,
  cloneTemplateSample,
  publishTemplateSample,
  archiveTemplateSample,
  listSampleFields,
  addSampleField,
  updateSampleField,
  deleteSampleField,
  listTemplateDataSources,
  getTemplateDataSource,
  createTemplateDataSource,
  updateTemplateDataSource,
  deleteTemplateDataSource,
  previewTemplateDataSource,
  listSampleBindings,
  resolveSampleBindings,
  previewSample,
  listSampleRevisions,
  getSampleRevision,
  rollbackSample,
} from './template-samples'

describe('api/template-samples.ts', () => {
  beforeEach(() => {
    getMock.mockReset()
    postMock.mockReset()
    putMock.mockReset()
    deleteMock.mockReset()
  })

  describe('常量', () => {
    it('FIELD_TYPES 包含 8 种字段类型', () => {
      expect(FIELD_TYPES).toHaveLength(8)
      const values = FIELD_TYPES.map((f) => f.value)
      expect(values).toContain('string')
      expect(values).toContain('number')
      expect(values).toContain('date')
      expect(values).toContain('datetime')
      expect(values).toContain('bool')
      expect(values).toContain('enum')
      expect(values).toContain('formula')
      expect(values).toContain('aggregate')
    })

    it('FIELD_TYPES 每项有 label 和 value', () => {
      FIELD_TYPES.forEach((f) => {
        expect(f.label).toBeTruthy()
        expect(f.value).toBeTruthy()
      })
    })

    it('DATA_SOURCE_TYPES 包含 5 种数据源类型', () => {
      expect(DATA_SOURCE_TYPES).toHaveLength(5)
      const values = DATA_SOURCE_TYPES.map((d) => d.value)
      expect(values).toContain('constant')
      expect(values).toContain('db_table')
      expect(values).toContain('db_query')
      expect(values).toContain('aggregate')
      expect(values).toContain('api')
    })

    it('DATA_SOURCE_TYPES 每项有 label/value/description', () => {
      DATA_SOURCE_TYPES.forEach((d) => {
        expect(d.label).toBeTruthy()
        expect(d.value).toBeTruthy()
        expect(d.description).toBeTruthy()
      })
    })
  })

  describe('样例 API', () => {
    it('listTemplateSamples 调用 GET /template-samples', async () => {
      getMock.mockResolvedValue({ data: [{ id: 's1' }], total: 1 })
      const result = await listTemplateSamples({ page: 1 })
      expect(getMock).toHaveBeenCalledWith('/template-samples', { params: { page: 1 } })
      expect(result.items).toHaveLength(1)
      expect(result.total).toBe(1)
    })

    it('listTemplateSamples 支持 list 字段', async () => {
      getMock.mockResolvedValue({ list: [{ id: 's1' }, { id: 's2' }], total: 2 })
      const result = await listTemplateSamples()
      expect(result.items).toHaveLength(2)
    })

    it('listTemplateSamples 支持 items 字段', async () => {
      getMock.mockResolvedValue({ items: [{ id: 's1' }], total: 1 })
      const result = await listTemplateSamples()
      expect(result.items).toHaveLength(1)
    })

    it('listTemplateSamples 空数据返回空数组', async () => {
      getMock.mockResolvedValue({ total: 0 })
      const result = await listTemplateSamples()
      expect(result.items).toEqual([])
      expect(result.total).toBe(0)
    })

    it('listTemplateSamples 无 total 时用 items.length', async () => {
      getMock.mockResolvedValue({ data: [{ id: 's1' }] })
      const result = await listTemplateSamples()
      expect(result.total).toBe(1)
    })

    it('getTemplateSample 调用 GET /template-samples/:id', async () => {
      getMock.mockResolvedValue({ id: 's1' })
      await getTemplateSample('s1')
      expect(getMock).toHaveBeenCalledWith('/template-samples/s1')
    })

    it('createTemplateSample 调用 POST /template-samples', async () => {
      postMock.mockResolvedValue({ id: 's1' })
      await createTemplateSample({ template_id: 't1', sample_code: 'SC-001', sample_name: '测试' })
      expect(postMock).toHaveBeenCalledWith('/template-samples', {
        template_id: 't1', sample_code: 'SC-001', sample_name: '测试',
      })
    })

    it('updateTemplateSample 调用 PUT /template-samples/:id', async () => {
      putMock.mockResolvedValue({ id: 's1' })
      await updateTemplateSample('s1', { template_id: 't1', sample_code: 'SC-001', sample_name: '更新' })
      expect(putMock).toHaveBeenCalledWith('/template-samples/s1', {
        template_id: 't1', sample_code: 'SC-001', sample_name: '更新',
      })
    })

    it('microAdjustTemplateSample 调用 POST /template-samples/:id/micro-adjust', async () => {
      postMock.mockResolvedValue({ id: 's1' })
      await microAdjustTemplateSample('s1', { content_override: '<p>test</p>' })
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/micro-adjust', {
        content_override: '<p>test</p>',
      })
    })

    it('deleteTemplateSample 调用 DELETE /template-samples/:id', async () => {
      deleteMock.mockResolvedValue({ ok: true })
      await deleteTemplateSample('s1')
      expect(deleteMock).toHaveBeenCalledWith('/template-samples/s1')
    })

    it('cloneTemplateSample 调用 POST /template-samples/:id/clone', async () => {
      postMock.mockResolvedValue({ id: 's2' })
      await cloneTemplateSample('s1', { sample_code: 'SC-002', sample_name: '克隆' })
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/clone', {
        sample_code: 'SC-002', sample_name: '克隆',
      })
    })

    it('publishTemplateSample 调用 POST /template-samples/:id/publish', async () => {
      postMock.mockResolvedValue({ id: 's1', status: 'active' })
      await publishTemplateSample('s1')
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/publish')
    })

    it('archiveTemplateSample 调用 POST /template-samples/:id/archive', async () => {
      postMock.mockResolvedValue({ id: 's1', status: 'archived' })
      await archiveTemplateSample('s1')
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/archive')
    })
  })

  describe('字段 API', () => {
    it('listSampleFields 调用 GET /template-samples/:id/fields', async () => {
      getMock.mockResolvedValue([{ id: 'f1' }])
      await listSampleFields('s1')
      expect(getMock).toHaveBeenCalledWith('/template-samples/s1/fields')
    })

    it('addSampleField 调用 POST /template-samples/:id/fields', async () => {
      postMock.mockResolvedValue({ id: 'f1' })
      await addSampleField('s1', { field_key: 'k1', field_label: '标签', field_type: 'string' })
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/fields', {
        field_key: 'k1', field_label: '标签', field_type: 'string',
      })
    })

    it('updateSampleField 调用 PUT /template-samples/:id/fields/:fieldId', async () => {
      putMock.mockResolvedValue({ id: 'f1' })
      await updateSampleField('s1', 'f1', { field_key: 'k1', field_label: '更新', field_type: 'number' })
      expect(putMock).toHaveBeenCalledWith('/template-samples/s1/fields/f1', {
        field_key: 'k1', field_label: '更新', field_type: 'number',
      })
    })

    it('deleteSampleField 调用 DELETE /template-samples/:id/fields/:fieldId', async () => {
      deleteMock.mockResolvedValue({ ok: true })
      await deleteSampleField('s1', 'f1')
      expect(deleteMock).toHaveBeenCalledWith('/template-samples/s1/fields/f1')
    })
  })

  describe('数据源 API', () => {
    it('listTemplateDataSources 调用 GET /template-data-sources', async () => {
      getMock.mockResolvedValue([{ id: 'ds1' }])
      await listTemplateDataSources({ page: 1 })
      expect(getMock).toHaveBeenCalledWith('/template-data-sources', { params: { page: 1 } })
    })

    it('getTemplateDataSource 调用 GET /template-data-sources/:id', async () => {
      getMock.mockResolvedValue({ id: 'ds1' })
      await getTemplateDataSource('ds1')
      expect(getMock).toHaveBeenCalledWith('/template-data-sources/ds1')
    })

    it('createTemplateDataSource 调用 POST /template-data-sources', async () => {
      postMock.mockResolvedValue({ id: 'ds1' })
      await createTemplateDataSource({
        source_code: 'DS-001', source_name: '数据源', source_type: 'db_table', config: {},
      })
      expect(postMock).toHaveBeenCalledWith('/template-data-sources', {
        source_code: 'DS-001', source_name: '数据源', source_type: 'db_table', config: {},
      })
    })

    it('updateTemplateDataSource 调用 PUT /template-data-sources/:id', async () => {
      putMock.mockResolvedValue({ id: 'ds1' })
      await updateTemplateDataSource('ds1', {
        source_code: 'DS-001', source_name: '更新', source_type: 'api', config: {},
      })
      expect(putMock).toHaveBeenCalledWith('/template-data-sources/ds1', {
        source_code: 'DS-001', source_name: '更新', source_type: 'api', config: {},
      })
    })

    it('deleteTemplateDataSource 调用 DELETE /template-data-sources/:id', async () => {
      deleteMock.mockResolvedValue({ ok: true })
      await deleteTemplateDataSource('ds1')
      expect(deleteMock).toHaveBeenCalledWith('/template-data-sources/ds1')
    })

    it('previewTemplateDataSource 调用 POST /template-data-sources/:id/preview', async () => {
      postMock.mockResolvedValue({ data: [], rows_count: 0, duration_ms: 10 })
      await previewTemplateDataSource('ds1', { param: 'value' })
      expect(postMock).toHaveBeenCalledWith('/template-data-sources/ds1/preview', { params: { param: 'value' } })
    })

    it('previewTemplateDataSource 无参数默认空对象', async () => {
      postMock.mockResolvedValue({ data: [], rows_count: 0, duration_ms: 10 })
      await previewTemplateDataSource('ds1')
      expect(postMock).toHaveBeenCalledWith('/template-data-sources/ds1/preview', { params: {} })
    })
  })

  describe('绑定 API', () => {
    it('listSampleBindings 调用 GET /template-samples/:id/bindings', async () => {
      getMock.mockResolvedValue([{ id: 'b1' }])
      await listSampleBindings('s1')
      expect(getMock).toHaveBeenCalledWith('/template-samples/s1/bindings')
    })

    it('resolveSampleBindings 调用 POST /template-samples/:id/resolve', async () => {
      postMock.mockResolvedValue({ values: {}, duration_ms: 10 })
      await resolveSampleBindings('s1', { param: 'value' })
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/resolve', { param: 'value' })
    })

    it('resolveSampleBindings 无参数默认空对象', async () => {
      postMock.mockResolvedValue({ values: {}, duration_ms: 10 })
      await resolveSampleBindings('s1')
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/resolve', {})
    })
  })

  describe('预览 API', () => {
    it('previewSample 调用 POST /template-samples/:id/preview', async () => {
      postMock.mockResolvedValue({ html: '<p>test</p>', resolved: {}, duration_ms: 10 })
      await previewSample('s1', { param: 'value' })
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/preview', { param: 'value' })
    })

    it('previewSample 无参数默认空对象', async () => {
      postMock.mockResolvedValue({ html: '<p>test</p>', resolved: {}, duration_ms: 10 })
      await previewSample('s1')
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/preview', {})
    })
  })

  describe('修订 API', () => {
    it('listSampleRevisions 调用 GET /template-samples/:id/revisions', async () => {
      getMock.mockResolvedValue([{ id: 'r1', revision: 1 }])
      await listSampleRevisions('s1')
      expect(getMock).toHaveBeenCalledWith('/template-samples/s1/revisions')
    })

    it('getSampleRevision 调用 GET /template-samples/:id/revisions/:revision', async () => {
      getMock.mockResolvedValue({ id: 'r1', revision: 1 })
      await getSampleRevision('s1', 1)
      expect(getMock).toHaveBeenCalledWith('/template-samples/s1/revisions/1')
    })

    it('rollbackSample 调用 POST /template-samples/:id/revisions/:revision/rollback', async () => {
      postMock.mockResolvedValue({ id: 's1', version: 2 })
      await rollbackSample('s1', 1)
      expect(postMock).toHaveBeenCalledWith('/template-samples/s1/revisions/1/rollback')
    })
  })
})
