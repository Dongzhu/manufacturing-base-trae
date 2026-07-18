/**
 * contractVersioning.test.ts
 *
 * 测试合同版本管理：createVersion/getVersions/restoreVersion/compareVersions/
 * recordChange/getChanges/deleteVersion/formatVersion/getVersionNumber。
 */
import { describe, it, expect } from 'vitest'
import {
  createVersion,
  getVersions,
  getVersion,
  restoreVersion,
  compareVersions,
  recordChange,
  getChanges,
  getChangesByVersion,
  deleteVersion,
  formatVersion,
  getVersionNumber,
} from './contractVersioning'

describe('contractVersioning.ts', () => {
  describe('createVersion() & getVersions()', () => {
    it('createVersion 返回 VersionInfo 对象', () => {
      const v = createVersion('tpl-1', '初版', '创建', '{"a":1}', 'user1')
      expect(v).toBeDefined()
      expect(typeof v.id).toBe('string')
      expect(v.id.length).toBeGreaterThan(0)
      expect(v.title).toBe('初版')
      expect(v.description).toBe('创建')
      expect(v.snapshot).toBe('{"a":1}')
      expect(v.createdBy).toBe('user1')
      expect(typeof v.createdAt).toBe('string')
      expect(v.version).toBe('V01')
    })

    it('getVersions 对未创建的 templateId 返回空数组', () => {
      expect(getVersions('not-exist')).toEqual([])
    })

    it('createVersion 后 getVersions 返回包含该版本', () => {
      const v = createVersion('tpl-2', 'V1', 'desc', '{"x":1}', 'u')
      const list = getVersions('tpl-2')
      expect(list).toHaveLength(1)
      expect(list[0].id).toBe(v.id)
    })

    it('多次 createVersion 版本号递增 V01/V02/V03', () => {
      const v1 = createVersion('tpl-3', 'V1', '', '{}', 'u')
      const v2 = createVersion('tpl-3', 'V2', '', '{}', 'u')
      const v3 = createVersion('tpl-3', 'V3', '', '{}', 'u')
      expect(v1.version).toBe('V01')
      expect(v2.version).toBe('V02')
      expect(v3.version).toBe('V03')
      expect(getVersions('tpl-3')).toHaveLength(3)
    })

    it('新版本插入到数组开头（unshift）', () => {
      createVersion('tpl-4', 'V1', '', '{}', 'u')
      const v2 = createVersion('tpl-4', 'V2', '', '{}', 'u')
      const list = getVersions('tpl-4')
      expect(list[0].id).toBe(v2.id)
    })

    it('不同 templateId 的版本互不影响', () => {
      createVersion('tpl-a', 'A1', '', '{}', 'u')
      createVersion('tpl-b', 'B1', '', '{}', 'u')
      expect(getVersions('tpl-a')).toHaveLength(1)
      expect(getVersions('tpl-b')).toHaveLength(1)
    })
  })

  describe('getVersion()', () => {
    it('返回指定版本', () => {
      const v = createVersion('tpl-gv', 'V1', '', '{"a":1}', 'u')
      const found = getVersion('tpl-gv', v.id)
      expect(found).toBeDefined()
      expect(found!.id).toBe(v.id)
    })

    it('版本不存在时返回 undefined', () => {
      createVersion('tpl-gv2', 'V1', '', '{}', 'u')
      expect(getVersion('tpl-gv2', 'non-existent')).toBeUndefined()
    })

    it('templateId 不存在时返回 undefined', () => {
      expect(getVersion('not-exist', 'any')).toBeUndefined()
    })
  })

  describe('restoreVersion()', () => {
    it('返回版本的 snapshot', () => {
      const v = createVersion('tpl-rv', 'V1', '', '{"data":"snapshot"}', 'u')
      expect(restoreVersion('tpl-rv', v.id)).toBe('{"data":"snapshot"}')
    })

    it('版本不存在时返回 null', () => {
      createVersion('tpl-rv2', 'V1', '', '{}', 'u')
      expect(restoreVersion('tpl-rv2', 'non-existent')).toBeNull()
    })

    it('templateId 不存在时返回 null', () => {
      expect(restoreVersion('not-exist', 'any')).toBeNull()
    })
  })

  describe('compareVersions()', () => {
    it('两个相同 snapshot 返回空 diff', () => {
      const v1 = createVersion('tpl-cmp', 'V1', '', '{"a":1,"b":2}', 'u')
      const v2 = createVersion('tpl-cmp', 'V2', '', '{"a":1,"b":2}', 'u')
      const diff = compareVersions('tpl-cmp', v1.id, v2.id)
      expect(diff.added).toEqual([])
      expect(diff.removed).toEqual([])
      expect(diff.modified).toEqual([])
    })

    it('新增字段被识别为 added', () => {
      const v1 = createVersion('tpl-cmp2', 'V1', '', '{"a":1}', 'u')
      const v2 = createVersion('tpl-cmp2', 'V2', '', '{"a":1,"b":2}', 'u')
      const diff = compareVersions('tpl-cmp2', v1.id, v2.id)
      expect(diff.added).toHaveLength(1)
      expect(diff.added[0].path).toBe('b')
      expect(diff.added[0].value).toBe(2)
    })

    it('删除字段被识别为 removed', () => {
      const v1 = createVersion('tpl-cmp3', 'V1', '', '{"a":1,"b":2}', 'u')
      const v2 = createVersion('tpl-cmp3', 'V2', '', '{"a":1}', 'u')
      const diff = compareVersions('tpl-cmp3', v1.id, v2.id)
      expect(diff.removed).toHaveLength(1)
      expect(diff.removed[0].path).toBe('b')
      expect(diff.removed[0].value).toBe(2)
    })

    it('修改字段被识别为 modified', () => {
      const v1 = createVersion('tpl-cmp4', 'V1', '', '{"a":1}', 'u')
      const v2 = createVersion('tpl-cmp4', 'V2', '', '{"a":2}', 'u')
      const diff = compareVersions('tpl-cmp4', v1.id, v2.id)
      expect(diff.modified).toHaveLength(1)
      expect(diff.modified[0].path).toBe('a')
      expect(diff.modified[0].oldValue).toBe(1)
      expect(diff.modified[0].newValue).toBe(2)
    })

    it('嵌套对象的修改被递归比较', () => {
      const v1 = createVersion('tpl-cmp5', 'V1', '', '{"obj":{"x":1,"y":2}}', 'u')
      const v2 = createVersion('tpl-cmp5', 'V2', '', '{"obj":{"x":3,"y":2,"z":4}}', 'u')
      const diff = compareVersions('tpl-cmp5', v1.id, v2.id)
      expect(diff.modified).toHaveLength(1)
      expect(diff.modified[0].path).toBe('obj.x')
      expect(diff.added).toHaveLength(1)
      expect(diff.added[0].path).toBe('obj.z')
    })

    it('版本不存在时返回空 diff', () => {
      const v1 = createVersion('tpl-cmp6', 'V1', '', '{"a":1}', 'u')
      const diff = compareVersions('tpl-cmp6', v1.id, 'non-existent')
      expect(diff.added).toEqual([])
      expect(diff.removed).toEqual([])
      expect(diff.modified).toEqual([])
    })

    it('两个版本都不存在时返回空 diff', () => {
      expect(compareVersions('not-exist', 'a', 'b')).toEqual({ added: [], removed: [], modified: [] })
    })
  })

  describe('recordChange() & getChanges()', () => {
    it('recordChange 返回 ChangeRecord', () => {
      const v = createVersion('tpl-rc', 'V1', '', '{}', 'u')
      const change = recordChange('tpl-rc', 'title', '旧', '新', 'user1', v.id)
      expect(change).toBeDefined()
      expect(change.field).toBe('title')
      expect(change.oldValue).toBe('旧')
      expect(change.newValue).toBe('新')
      expect(change.changedBy).toBe('user1')
      expect(change.versionId).toBe(v.id)
      expect(typeof change.id).toBe('string')
      expect(typeof change.changedAt).toBe('string')
    })

    it('getChanges 对未记录的 templateId 返回空数组', () => {
      expect(getChanges('not-exist')).toEqual([])
    })

    it('recordChange 后 getChanges 返回包含该变更', () => {
      const v = createVersion('tpl-rc2', 'V1', '', '{}', 'u')
      const change = recordChange('tpl-rc2', 'field1', null, 'value1', 'u', v.id)
      expect(getChanges('tpl-rc2')).toHaveLength(1)
      expect(getChanges('tpl-rc2')[0].id).toBe(change.id)
    })

    it('多次 recordChange 新变更插入到开头', () => {
      const v = createVersion('tpl-rc3', 'V1', '', '{}', 'u')
      const c1 = recordChange('tpl-rc3', 'f1', '', 'v1', 'u', v.id)
      const c2 = recordChange('tpl-rc3', 'f2', '', 'v2', 'u', v.id)
      const list = getChanges('tpl-rc3')
      expect(list).toHaveLength(2)
      expect(list[0].id).toBe(c2.id)
      expect(list[1].id).toBe(c1.id)
    })
  })

  describe('getChangesByVersion()', () => {
    it('返回指定版本的变更', () => {
      const v1 = createVersion('tpl-rcbv', 'V1', '', '{}', 'u')
      const v2 = createVersion('tpl-rcbv', 'V2', '', '{}', 'u')
      recordChange('tpl-rcbv', 'f1', '', 'v1', 'u', v1.id)
      recordChange('tpl-rcbv', 'f2', '', 'v2', 'u', v2.id)
      recordChange('tpl-rcbv', 'f3', '', 'v3', 'u', v2.id)
      const v1Changes = getChangesByVersion('tpl-rcbv', v1.id)
      const v2Changes = getChangesByVersion('tpl-rcbv', v2.id)
      expect(v1Changes).toHaveLength(1)
      expect(v2Changes).toHaveLength(2)
    })

    it('版本无变更时返回空数组', () => {
      const v = createVersion('tpl-rcbv2', 'V1', '', '{}', 'u')
      expect(getChangesByVersion('tpl-rcbv2', v.id)).toEqual([])
    })

    it('templateId 不存在时返回空数组', () => {
      expect(getChangesByVersion('not-exist', 'any')).toEqual([])
    })
  })

  describe('deleteVersion()', () => {
    it('删除存在的版本返回 true', () => {
      const v = createVersion('tpl-dv', 'V1', '', '{}', 'u')
      expect(deleteVersion('tpl-dv', v.id)).toBe(true)
      expect(getVersions('tpl-dv')).toHaveLength(0)
    })

    it('删除不存在的版本返回 false', () => {
      createVersion('tpl-dv2', 'V1', '', '{}', 'u')
      expect(deleteVersion('tpl-dv2', 'non-existent')).toBe(false)
    })

    it('templateId 不存在时返回 false', () => {
      expect(deleteVersion('not-exist', 'any')).toBe(false)
    })

    it('删除后其他版本保留', () => {
      const v1 = createVersion('tpl-dv3', 'V1', '', '{}', 'u')
      const v2 = createVersion('tpl-dv3', 'V2', '', '{}', 'u')
      const v3 = createVersion('tpl-dv3', 'V3', '', '{}', 'u')
      expect(deleteVersion('tpl-dv3', v2.id)).toBe(true)
      const list = getVersions('tpl-dv3')
      expect(list).toHaveLength(2)
      const ids = list.map((v) => v.id)
      expect(ids).toContain(v1.id)
      expect(ids).toContain(v3.id)
      expect(ids).not.toContain(v2.id)
    })
  })

  describe('formatVersion()', () => {
    it('直接返回输入字符串', () => {
      expect(formatVersion('V01')).toBe('V01')
      expect(formatVersion('V2.0')).toBe('V2.0')
      expect(formatVersion('any-string')).toBe('any-string')
    })

    it('空字符串返回空字符串', () => {
      expect(formatVersion('')).toBe('')
    })
  })

  describe('getVersionNumber()', () => {
    it('解析 V01 返回 1', () => {
      expect(getVersionNumber('V01')).toBe(1)
    })

    it('解析 V02 返回 2', () => {
      expect(getVersionNumber('V02')).toBe(2)
    })

    it('解析 V10 返回 10', () => {
      expect(getVersionNumber('V10')).toBe(10)
    })

    it('不匹配的格式返回 0', () => {
      expect(getVersionNumber('abc')).toBe(0)
    })

    it('空字符串返回 0', () => {
      expect(getVersionNumber('')).toBe(0)
    })

    it('V 后面无数字返回 0', () => {
      expect(getVersionNumber('Vabc')).toBe(0)
    })
  })
})
