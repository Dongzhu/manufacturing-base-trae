<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  NDrawer, NDrawerContent, NDescriptions, NDescriptionsItem, NTag, NSpace,
  NButton, NInputNumber, NInput, NSelect, NSwitch, NDivider
} from 'naive-ui'
import type { BOMItem } from '@/api/production'
import BomProcessTag from './BomProcessTag.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

const { isMobile } = useBreakpoints()

const props = defineProps<{
  item: BOMItem | null
  subsystemOptions: { label: string; value: string }[]
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'save', data: Partial<BOMItem>): void
}>()

const quantity = ref(props.item?.quantity ?? 1)
const scrapRate = ref(props.item?.scrap_rate ?? 0)
const positionNo = ref(props.item?.position_no ?? '')
const isKeyPart = ref(props.item?.is_key_part ?? false)
const selectedSubsystem = ref(props.item?.subsystem_id ?? null)

watch(() => props.item, (newItem) => {
  if (newItem) {
    quantity.value = newItem.quantity ?? 1
    scrapRate.value = newItem.scrap_rate ?? 0
    positionNo.value = newItem.position_no ?? ''
    isKeyPart.value = newItem.is_key_part ?? false
    selectedSubsystem.value = newItem.subsystem_id ?? null
  }
}, { immediate: true })

const materialName = computed(() => props.item?.material?.name ?? '')
const materialCode = computed(() => props.item?.material?.code ?? '')
const materialSpec = computed(() => props.item?.material?.spec ?? '')

function handleSave() {
  emit('save', {
    id: props.item?.id,
    quantity: quantity.value,
    scrap_rate: scrapRate.value,
    position_no: positionNo.value,
    is_key_part: isKeyPart.value,
    subsystem_id: selectedSubsystem.value ?? undefined,
  })
  emit('update:show', false)
}
</script>

<template>
  <NDrawer :show="show" :width="isMobile ? '100%': 480" @update:show="emit('update:show', $event)" placement="right">
    <NDrawerContent title="BOM 行项目详情" closable class="bom-item-drawer">
      <template v-if="item">
        <div class="drawer-content">
          <div class="material-info-section">
            <NDescriptions bordered :column="2" label-placement="left" size="small" class="material-descriptions">
              <NDescriptionsItem label="物料编码" class="desc-item">
                <code class="code-text">{{ materialCode }}</code>
              </NDescriptionsItem>
              <NDescriptionsItem label="物料名称" class="desc-item">
                <strong>{{ materialName }}</strong>
              </NDescriptionsItem>
              <NDescriptionsItem label="规格型号" :span="2" class="desc-item">
                {{ materialSpec || '—'}}
              </NDescriptionsItem>
              <NDescriptionsItem label="计量单位" class="desc-item">
                <NTag type="info" size="small" :bordered="false">{{ item.unit }}</NTag>
              </NDescriptionsItem>
              <NDescriptionsItem label="层级" class="desc-item">
                <NTag size="small" :bordered="false" :type="item.level === 1 ? 'success' :item.level === 2 ? 'info' :item.level === 3 ? 'warning' : 'default'">
                  L{{ item.level }}
                </NTag>
              </NDescriptionsItem>
            </NDescriptions>
          </div>

          <NDivider content="工序归属" class="section-divider" />
          
          <div class="process-section">
            <div class="process-tag-row">
              <BomProcessTag :process-stage="item.process_stage" :sub-process="item.sub_process" />
              <span v-if="item.subsystem" class="subsystem-label">{{ item.subsystem }}</span>
            </div>
            <div class="process-flow">
              <span class="flow-label">工序流转：</span>
              <NSpace :size="4" class="flow-path">
                <span class="flow-node">采购</span>
                <span class="flow-arrow">→</span>
                <span class="flow-node">来料检验</span>
                <span class="flow-arrow">→</span>
                <BomProcessTag :process-stage="item.process_stage" :sub-process="item.sub_process" size="tiny" />
                <span class="flow-arrow">→</span>
                <span class="flow-node">验收上线</span>
              </NSpace>
            </div>
          </div>

          <NDivider content="编辑参数" class="section-divider" />
          
          <div class="edit-section">
            <NSpace vertical :size="16" class="edit-form">
              <div class="form-row">
                <label class="form-label">用量</label>
                <NSpace align="center" :size="8" class="form-field">
                  <NInputNumber v-model:value="quantity" 
                    :min="0.001" 
                    :step="0.001" 
                    size="small" style="width: 140px"
                  />
                  <span class="field-unit">{{ item.unit }}</span>
                </NSpace>
              </div>

              <div class="form-row">
                <label class="form-label">损耗率</label>
                <NSpace align="center" :size="8" class="form-field">
                  <NInputNumber v-model:value="scrapRate" 
                    :min="0" 
                    :max="100" 
                    :step="0.1"
                    size="small" style="width: 140px"
                  />
                  <span class="field-unit">%</span>
                </NSpace>
              </div>

              <div class="form-row">
                <label class="form-label">安装位号</label>
                <NInput v-model:value="positionNo" 
                  size="small" 
                  placeholder="如 P01~P05" style="flex:1; max-width: 220px"
                />
              </div>

              <div class="form-row">
                <label class="form-label">关键件</label>
                <NSpace align="center" :size="12" class="form-field">
                  <NSwitch v-model:value="isKeyPart" />
                  <NTag v-if="isKeyPart" type="error" size="small" :bordered="false">关键件</NTag>
                </NSpace>
              </div>

              <div class="form-row">
                <label class="form-label">子系统</label>
                <NSelect v-model:value="selectedSubsystem" 
                  :options="subsystemOptions" 
                  size="small" style="flex:1; max-width: 220px"
                  placeholder="选择子系统" 
                  clearable 
                />
              </div>
            </NSpace>
          </div>

          <div class="calculated-section" v-if="scrapRate > 0">
            <NDivider content="计算结果" class="section-divider" />
            <div class="calculated-row">
              <span class="calculated-label">考虑损耗后的需求量</span>
              <span class="calculated-value">
                {{ (quantity * (1 + scrapRate / 100)).toFixed(2) }} {{ item.unit }}
              </span>
            </div>
          </div>
        </div>
      </template>

      <template #footer>
        <NSpace v-if="item" justify="end" class="footer-actions">
          <NButton size="small" @click="emit('update:show', false)">取消</NButton>
          <NButton type="primary" size="small" @click="handleSave">保存</NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped>
.bom-item-drawer {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.drawer-content {
  flex: 1;
  overflow-y: auto;
  padding-bottom: var(--space-md);
}

.material-info-section {
  margin-bottom: var(--space-md);
}

.material-descriptions {
  font-size: var(--font-size-sm);
}

.desc-item {
  padding: 8px 12px;
}

.code-text {
  font-family: var(--font-mono, monospace);
  font-size: var(--font-size-sm);
  color: var(--color-primary);
}

.section-divider {
  margin: var(--space-md) 0;
}

.section-divider :deep(.n-divider__content) {
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--text-secondary);
}

.process-section {
  padding: var(--space-sm);
  background: rgba(255, 255, 255, 0.03);
  border-radius: var(--radius-md);
  margin-bottom: var(--space-md);
}

.process-tag-row {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  margin-bottom: var(--space-xs);
}

.subsystem-label {
  font-size: 0.85rem;
  color: var(--text-secondary);
}

.process-flow {
  font-size: 0.78rem;
  color: var(--text-secondary);
}

.flow-label {
  margin-right: 4px;
}

.flow-path {
  flex-wrap: wrap;
}

.flow-node {
  padding: 2px 8px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: var(--radius-sm);
  font-size: 0.75rem;
}

.flow-arrow {
  color: var(--text-secondary);
}

.edit-section {
  margin-bottom: var(--space-md);
}

.edit-form {
  padding: 0 var(--space-xs);
}

.form-row {
  display: flex;
  align-items: center;
  gap: var(--space-md);
}

.form-label {
  width: 70px;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  flex-shrink: 0;
}

.form-field {
  flex: 1;
  min-width: 0;
}

.field-unit {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.calculated-section {
  padding: var(--space-sm);
  background: rgba(99, 226, 183, 0.08);
  border: 1px solid rgba(99, 226, 183, 0.2);
  border-radius: var(--radius-md);
}

.calculated-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.calculated-label {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.calculated-value {
  font-weight: 600;
  color: var(--color-primary);
}

.footer-actions {
  padding-top: var(--space-sm);
  border-top: 1px solid var(--glass-border);
}

@media (max-width: 767px) {
  .form-row {
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-xs);
  }
  
  .form-label {
    width: auto;
  }
  
  .form-field {
    width: 100%;
  }
  
  .process-flow {
    flex-wrap: wrap;
  }
  
  .flow-path {
    flex-wrap: wrap;
  }
}
</style>
