<script setup lang="ts">
/**
 * ReportLayoutEditor - 报告布局区块编辑器
 * 用于选择和排序报告模板的布局区块
 */
import { computed, watch } from 'vue'
import { NButton, NCheckbox, NTag, NCard, NIcon } from 'naive-ui'
import {
  CONTRACT_LAYOUT_BLOCKS,
  compileContractLayout,
  defaultLayoutIdsForEntity,
  isContractLayoutEntity,
  type LayoutBlock,
} from '@/config/contractLayoutBlocks'

const props = withDefaults(defineProps<{
  value?: string[]
  entityType?: string
  readonly?: boolean
}>(), {
  value: () => [],
  entityType: 'contract',
  readonly: false,
})

const emit = defineEmits<{
  'update:value': [blockIds: string[]]
  compiled: [html: string, blocks: LayoutBlock[]]
}>()

const selectedIds = computed<string[]>({
  get: () => props.value ?? [],
  set: (ids) => emit('update:value', ids),
})

const availableBlocks = computed(() => CONTRACT_LAYOUT_BLOCKS)

const selectedBlocks = computed(() => {
  const ids = new Set(selectedIds.value)
  return CONTRACT_LAYOUT_BLOCKS.filter(b => ids.has(b.id))
})

function isBlockSelected(blockId: string): boolean {
  return selectedIds.value.includes(blockId)
}

function toggleBlock(blockId: string) {
  if (props.readonly) return
  const required = CONTRACT_LAYOUT_BLOCKS.find(b => b.id === blockId)?.required
  if (required) return

  const ids = [...selectedIds.value]
  const idx = ids.indexOf(blockId)
  if (idx >= 0) {
    ids.splice(idx, 1)
  } else {
    const block = CONTRACT_LAYOUT_BLOCKS.find(b => b.id === blockId)
    if (block) {
      const blockOrder = CONTRACT_LAYOUT_BLOCKS.findIndex(b => b.id === blockId)
      let targetIdx = ids.length
      for (let i = 0; i < ids.length; i++) {
        const curBlock = CONTRACT_LAYOUT_BLOCKS.find(b => b.id === ids[i])
        if (curBlock) {
          const curOrder = CONTRACT_LAYOUT_BLOCKS.findIndex(b => b.id === curBlock.id)
          if (curOrder > blockOrder) {
            targetIdx = i
            break
          }
        }
      }
      ids.splice(targetIdx, 0, blockId)
    }
  }
  selectedIds.value = ids
  triggerCompile(ids)
}

function moveBlock(blockId: string, direction: 'up' | 'down') {
  if (props.readonly) return
  const ids = [...selectedIds.value]
  const idx = ids.indexOf(blockId)
  if (idx < 0) return
  const targetIdx = direction === 'up' ? idx - 1 : idx + 1
  if (targetIdx < 0 || targetIdx >= ids.length) return
  const block = CONTRACT_LAYOUT_BLOCKS.find(b => b.id === blockId)
  const neighbor = CONTRACT_LAYOUT_BLOCKS.find(b => b.id === ids[targetIdx])
  if (block?.required && neighbor?.required) return
  ;[ids[idx], ids[targetIdx]] = [ids[targetIdx], ids[idx]]
  selectedIds.value = ids
  triggerCompile(ids)
}

function resetToDefault() {
  if (props.readonly) return
  const defaults = defaultLayoutIdsForEntity(props.entityType)
  selectedIds.value = [...defaults]
  triggerCompile(defaults)
}

function triggerCompile(ids: string[]) {
  const mapping: Record<string, boolean | string> = {}
  ids.forEach(id => { mapping[id] = true })
  const blocks = compileContractLayout(mapping)
  const html = blocks.map(b => {
    const typeLabels: Record<string, string> = {
      text: '文本区块',
      table: '表格区块',
      image: '图片区块',
      signature: '签章区块',
      divider: '分隔线',
      section: '章节',
    }
    return `<div class="layout-block layout-block--${b.type}" style="border:1px dashed #e5e6eb;border-radius:8px;padding:16px;margin:8px 0;background:#f7f8fa;">
  <div style="font-weight:600;color:#4e5969;margin-bottom:8px;">${b.label} <span style="font-weight:400;font-size:12px;color:#86909c;">[${typeLabels[b.type] || b.type}]</span></div>
  <div style="color:#86909c;font-size:13px;">此区块内容将在报告生成时自动填充</div>
</div>`
  }).join('\n')
  emit('compiled', html, blocks)
}

function getBlockTypeIcon(type: string): string {
  const icons: Record<string, string> = {
    text: '📝',
    table: '📊',
    image: '🖼️',
    signature: '✍️',
    divider: '➖',
    section: '📑',
  }
  return icons[type] || '📦'
}

watch(() => props.entityType, (entityType) => {
  if (!isContractLayoutEntity(entityType)) return
  if (selectedIds.value.length === 0) {
    const defaults = defaultLayoutIdsForEntity(entityType)
    selectedIds.value = [...defaults]
    triggerCompile(defaults)
  }
}, { immediate: true })

watch(() => props.value, (val) => {
  if (val && val.length > 0) {
    triggerCompile(val)
  }
}, { immediate: true })
</script>

<template>
  <div class="report-layout-editor">
    <div class="editor-panels">
      <NCard size="small" class="panel-blocks" title="可用区块">
        <div class="block-list">
          <div
            v-for="block in availableBlocks"
            :key="block.id"
            class="block-item"
            :class="{ 'block-item--selected': isBlockSelected(block.id), 'block-item--required': block.required, 'block-item--disabled': readonly }"
            @click="toggleBlock(block.id)"
          >
            <NCheckbox
              :checked="isBlockSelected(block.id)"
              :disabled="block.required || readonly"
              @update:checked="toggleBlock(block.id)"
              @click.stop
            />
            <span class="block-icon">{{ getBlockTypeIcon(block.type) }}</span>
            <span class="block-label">{{ block.label }}</span>
            <NTag v-if="block.required" size="small" type="info" :bordered="false">必选</NTag>
          </div>
        </div>
        <template #footer>
          <NButton size="small" quaternary :disabled="readonly" @click="resetToDefault">
            重置为默认布局
          </NButton>
        </template>
      </NCard>

      <NCard size="small" class="panel-preview" title="报告预览">
        <div v-if="selectedBlocks.length === 0" class="empty-hint">
          请从左侧选择要包含的区块
        </div>
        <div v-else class="preview-canvas">
          <div
            v-for="(block, idx) in selectedBlocks"
            :key="block.id"
            class="preview-block"
          >
            <div class="preview-block-header">
              <span class="preview-block-icon">{{ getBlockTypeIcon(block.type) }}</span>
              <span class="preview-block-label">{{ block.label }}</span>
              <div v-if="!readonly && !block.required" class="preview-block-actions">
                <NButton
                  size="tiny"
                  quaternary
                  circle
                  :disabled="idx === 0"
                  @click="moveBlock(block.id, 'up')"
                >
                  <NIcon size="14">↑</NIcon>
                </NButton>
                <NButton
                  size="tiny"
                  quaternary
                  circle
                  :disabled="idx === selectedBlocks.length - 1"
                  @click="moveBlock(block.id, 'down')"
                >
                  <NIcon size="14">↓</NIcon>
                </NButton>
              </div>
            </div>
            <div class="preview-block-body">
              <div v-if="block.type === 'section'" class="placeholder-section">[章节内容]</div>
              <div v-else-if="block.type === 'table'" class="placeholder-table">
                <table>
                  <thead><tr><th>字段</th><th>值</th></tr></thead>
                  <tbody><tr><td>示例字段</td><td>示例值</td></tr></tbody>
                </table>
              </div>
              <div v-else-if="block.type === 'signature'" class="placeholder-signature">[ 签章位置 ]</div>
              <div v-else class="placeholder-text">[文本内容将在生成时自动填充]</div>
            </div>
          </div>
        </div>
      </NCard>
    </div>
  </div>
</template>

<style scoped>
.report-layout-editor {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.editor-panels {
  display: grid;
  grid-template-columns: 280px 1fr;
  gap: 16px;
  min-height: 400px;
}

.panel-blocks :deep(.n-card__content) {
  padding: 8px;
}

.panel-preview :deep(.n-card__content) {
  padding: 12px;
}

.block-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.block-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s ease;
  border: 1px solid transparent;
}

.block-item:hover {
  background: #f2f3f5;
}

.block-item--selected {
  background: #e8f3ff;
  border-color: #4080ff;
}

.block-item--required {
  opacity: 0.8;
  cursor: default;
}

.block-item--required:hover {
  background: #f7f8fa;
}

.block-item--disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.block-icon {
  font-size: 16px;
}

.block-label {
  flex: 1;
  font-size: 14px;
  color: #1d2129;
}

.empty-hint {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 300px;
  color: #86909c;
  font-size: 14px;
}

.preview-canvas {
  background: #fff;
  border: 1px solid #e5e6eb;
  border-radius: 8px;
  padding: 16px;
  min-height: 340px;
}

.preview-block {
  margin-bottom: 12px;
}

.preview-block:last-child {
  margin-bottom: 0;
}

.preview-block-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #f7f8fa;
  border: 1px solid #e5e6eb;
  border-bottom: none;
  border-radius: 8px 8px 0 0;
}

.preview-block-icon {
  font-size: 14px;
}

.preview-block-label {
  flex: 1;
  font-weight: 600;
  font-size: 13px;
  color: #4e5969;
}

.preview-block-actions {
  display: flex;
  gap: 2px;
}

.preview-block-body {
  border: 1px solid #e5e6eb;
  border-radius: 0 0 8px 8px;
  padding: 20px;
  background: #fff;
  min-height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.placeholder-section {
  width: 100%;
  text-align: center;
  padding: 16px;
  color: #86909c;
  font-weight: 600;
}

.placeholder-text {
  color: #c9cdd4;
  font-size: 13px;
}

.placeholder-signature {
  color: #c9cdd4;
  font-size: 13px;
  padding: 24px 32px;
  border: 1px dashed #c9cdd4;
  border-radius: 4px;
}

.placeholder-table {
  width: 100%;
}

.placeholder-table table {
  width: 100%;
  border-collapse: collapse;
}

.placeholder-table td,
.placeholder-table th {
  border: 1px solid #e5e6eb;
  padding: 8px 12px;
  text-align: left;
  font-size: 13px;
  color: #86909c;
}

.placeholder-table th {
  background: #f7f8fa;
  font-weight: 600;
}

@media (max-width: 768px) {
  .editor-panels {
    grid-template-columns: 1fr;
  }
}
</style>
