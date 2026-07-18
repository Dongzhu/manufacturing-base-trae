<script setup lang="ts">
import { ref, onMounted, computed, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NForm,
  NFormItem,
  NInput,
  NSelect,
  NButton,
  NSpace,
  NDataTable,
  NPopconfirm,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import {
  createProject,
  getProject,
  updateProject,
  listProjects,
  addProjectRelation,
  deleteProjectRelation,
} from '@/api/project'
import type { Project, ProjectRelation, ProjectRelationType } from '@/domain/project-batch'
import { FLOW_LINES, type FlowLineId } from '@/config/processFlow'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const isEdit = computed(() => !!route.params.id)
const loading = ref(false)

const form = ref({
  code: '',
  name: '',
  customer: '',
  flow_line_id: 'standard' as FlowLineId,
  remark: '',
  parent_project_id: null as string | null,
})

const allProjects = ref<Project[]>([])
const relations = ref<ProjectRelation[]>([])
const pendingRelations = ref<Array<{ target_project_id: string; relation_type: ProjectRelationType; remark: string }>>([])

const newRelation = ref({
  target_project_id: null as string | null,
  relation_type: 'related' as ProjectRelationType,
  remark: '',
})

const flowOptions = FLOW_LINES.map((f) => ({ label: f.name, value: f.id }))

const relationTypeOptions = [
  { label: '关联', value: 'related' },
  { label: '子项目', value: 'child' },
  { label: '交叉引用', value: 'cross' },
  { label: '拆分来源', value: 'split_from' },
]

const relationTypeLabel: Record<string, string> = {
  related: '关联',
  child: '子项目',
  cross: '交叉',
  split_from: '拆分来源',
}

const parentOptions = computed(() =>
  allProjects.value
    .filter((p) => p.id !== String(route.params.id))
    .map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id })),
)

const targetOptions = computed(() =>
  allProjects.value
    .filter((p) => p.id !== String(route.params.id))
    .map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id })),
)

const displayRelations = computed(() => {
  if (isEdit.value) return relations.value
  return pendingRelations.value.map((r, i) => ({
    id: `pending-${i}`,
    source_project_id: '',
    target_project_id: r.target_project_id,
    relation_type: r.relation_type,
    remark: r.remark,
    target_project: allProjects.value.find((p) => p.id === r.target_project_id),
  })) as ProjectRelation[]
})

const relationColumns: DataTableColumns<ProjectRelation> = [
  {
    title: '关联项目',
    key: 'target',
    render: (r) => {
      const t = r.target_project
      return t ? `${t.code} · ${t.name}` : r.target_project_id
    },
  },
  {
    title: '关系类型',
    key: 'relation_type',
    width: 100,
    render: (r) => relationTypeLabel[r.relation_type] ?? r.relation_type,
  },
  { title: '备注', key: 'remark', ellipsis: { tooltip: true } },
  {
    title: '操作',
    key: 'actions',
    width: 80,
    render: (r) =>
      h(NPopconfirm, { onPositiveClick: () => removeRelation(r) }, {
        trigger: () => h(NButton, { quaternary: true, type: 'error', size: 'small' }, () => '移除'),
        default: () => '确认移除该关联？',
      }),
  },
]

async function loadProjects() {
  try {
    allProjects.value = (await listProjects({ page_size: 200 })).items
  } catch {
    /* ignore */
  }
}

onMounted(async () => {
  await loadProjects()
  if (!isEdit.value) return
  loading.value = true
  try {
    const res = await getProject(String(route.params.id))
    const p = res
    form.value = {
      code: p.code,
      name: p.name,
      customer: p.customer,
      flow_line_id: p.flow_line_id,
      remark: p.remark ?? '',
      parent_project_id: p.parent_project_id ?? null,
    }
    relations.value = p.relations ?? []
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
})

function addRelation() {
  if (!newRelation.value.target_project_id) {
    message.warning('请选择关联项目')
    return
  }
  const dup = displayRelations.value.some(
    (r) => r.target_project_id === newRelation.value.target_project_id && r.relation_type === newRelation.value.relation_type,
  )
  if (dup) {
    message.warning('相同类型的关联已存在')
    return
  }
  if (isEdit.value) {
    void addRelationApi()
    return
  }
  pendingRelations.value.push({
    target_project_id: newRelation.value.target_project_id,
    relation_type: newRelation.value.relation_type,
    remark: newRelation.value.remark,
  })
  newRelation.value = { target_project_id: null, relation_type: 'related', remark: '' }
}

async function addRelationApi() {
  try {
    const res = await addProjectRelation(String(route.params.id), {
      target_project_id: newRelation.value.target_project_id!,
      relation_type: newRelation.value.relation_type,
      remark: newRelation.value.remark,
    })
    relations.value = [res, ...relations.value]
    newRelation.value = { target_project_id: null, relation_type: 'related', remark: '' }
    message.success('关联已添加')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '添加失败')
  }
}

async function removeRelation(r: ProjectRelation) {
  if (!isEdit.value) {
    const idx = pendingRelations.value.findIndex(
      (p) => p.target_project_id === r.target_project_id && p.relation_type === r.relation_type,
    )
    if (idx >= 0) pendingRelations.value.splice(idx, 1)
    return
  }
  try {
    await deleteProjectRelation(String(route.params.id), r.id)
    relations.value = relations.value.filter((x) => x.id !== r.id)
    message.success('关联已移除')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '移除失败')
  }
}

async function submit() {
  if (!form.value.code || !form.value.name || !form.value.customer) {
    message.warning('请填写必填项')
    return
  }
  loading.value = true
  try {
    if (isEdit.value) {
      const body: Parameters<typeof updateProject>[1] = {
        name: form.value.name,
        customer: form.value.customer,
        flow_line_id: form.value.flow_line_id,
        remark: form.value.remark,
      }
      if (form.value.parent_project_id) {
        body.parent_project_id = form.value.parent_project_id
      } else {
        body.clear_parent = true
      }
      await updateProject(String(route.params.id), body)
      message.success('项目已更新')
      router.push({ name: 'project-detail', params: { id: route.params.id } })
    } else {
      const res = await createProject({
        code: form.value.code,
        name: form.value.name,
        customer: form.value.customer,
        flow_line_id: form.value.flow_line_id,
        remark: form.value.remark,
        parent_project_id: form.value.parent_project_id,
      })
      for (const rel of pendingRelations.value) {
        await addProjectRelation(res.id, rel)
      }
      message.success('项目已创建')
      router.push({ name: 'project-detail', params: { id: res.id } })
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
        <h2>{{ isEdit ? '编辑项目' : '新建项目' }}</h2>
        <p class="subtitle">可配置父项目层级与跨项目关联，便于子项目、分项目及交叉引用场景</p>
      </div>
    </header>

    <div class="glass-card form-card form-card--narrow">
      <NForm label-placement="top" :disabled="loading">
        <NFormItem label="项目编号" required>
          <NInput v-model:value="form.code" :disabled="isEdit" placeholder="PRJ-2026-XX01" />
        </NFormItem>
        <NFormItem label="项目名称" required>
          <NInput v-model:value="form.name" placeholder="客户项目名称" />
        </NFormItem>
        <NFormItem label="客户" required>
          <NInput v-model:value="form.customer" />
        </NFormItem>
        <NFormItem label="父项目（子项目 / 分项目）">
          <NSelect
            v-model:value="form.parent_project_id"
            :options="parentOptions"
            filterable
            clearable
            placeholder="无则作为独立根项目"
          />
        </NFormItem>
        <NFormItem label="默认主线流程">
          <NSelect v-model:value="form.flow_line_id" :options="flowOptions" />
        </NFormItem>
        <NFormItem label="备注">
          <NInput v-model:value="form.remark" type="textarea" :rows="3" />
        </NFormItem>

        <div class="relations-section">
          <h3 class="section-title">项目关联</h3>
          <p class="section-hint">配置交叉引用、拆分来源等关联关系，将在项目树中展示</p>
          <NSpace wrap class="relation-add" :size="12">
            <NSelect
              v-model:value="newRelation.target_project_id"
              :options="targetOptions"
              filterable
              clearable
              placeholder="选择关联项目"
              style="min-width: 220px"
            />
            <NSelect
              v-model:value="newRelation.relation_type"
              :options="relationTypeOptions"
              style="min-width: 140px"
            />
            <NInput v-model:value="newRelation.remark" placeholder="备注（可选）" style="min-width: 160px" />
            <NButton @click="addRelation">添加关联</NButton>
          </NSpace>
          <NDataTable
            v-if="displayRelations.length"
            :columns="relationColumns"
            :data="displayRelations"
            size="small"
            style="margin-top: 12px"
          />
        </div>

        <NSpace style="margin-top: 16px">
          <NButton type="primary" :loading="loading" @click="submit">保存</NButton>
          <NButton @click="router.back()">取消</NButton>
        </NSpace>
      </NForm>
    </div>
  </div>
</template>

<style scoped>
.relations-section {
  margin-top: 8px;
  padding-top: 16px;
  border-top: 1px solid var(--border-color, rgba(255, 255, 255, 0.08));
}

.section-title {
  margin: 0 0 4px;
  font-size: var(--font-size-base);
  font-weight: 600;
}

.section-hint {
  margin: 0 0 12px;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.relation-add {
  align-items: center;
}
</style>
