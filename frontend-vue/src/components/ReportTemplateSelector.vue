<script setup lang="ts">
/**
 * ReportTemplateSelector - 报告模板选择器组件 * 支持选择模板类型并生成报告，增强模板管理、预览功能 */
import { computed, ref } from 'vue'
import { NSelect, NButton, NSpace, NIcon, NTooltip, NDescriptions, NDescriptionsItem, NText, NModal, useMessage } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { ReportTemplateSelectorProps, ReportTemplateConfig, ButtonSize } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<ReportTemplateSelectorProps>(), {
  generateLabel: '生成报告',
  previewLabel: '预览',
  showTemplateInfo: false,
  allowCustom: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string | null]
  preview: [templateId: string]
  generate: [templateId: string]
}>()

const { isMobile } = useBreakpoints()
const message = useMessage()

const showInfoModal = ref(false)
const selectedTemplateInfo = ref<ReportTemplateConfig | null>(null)

/** 当前选中的模板*/
const selectedTemplate = computed({
  get: () => props.modelValue ?? null,
  set: (val) => emit('update:modelValue', val),
})

/** 下拉选项 */
const options = computed<SelectOption[]>(() =>
  props.templates.map(t => ({
    label: t.name,
    value: t.id,
    disabled: false,
  })),
)

/** 选中的模板详情*/
const currentTemplate = computed<ReportTemplateConfig | null>(() =>
  props.templates.find(t => t.id === selectedTemplate.value) ?? null
)

/** 响应式尺寸*/
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

/** 处理预览 */
function handlePreview() {
  if (!selectedTemplate.value) {
    message.warning('请先选择报告模板')
    return
  }
  emit('preview', selectedTemplate.value)
}

/** 处理生成 */
function handleGenerate() {
  if (!selectedTemplate.value) {
    message.warning('请先选择报告模板')
    return
  }
  emit('generate', selectedTemplate.value)
}

/** 显示模板详情 */
function showTemplateDetail() {
  if (!currentTemplate.value) {
    message.warning('请先选择模板')
    return
  }
  selectedTemplateInfo.value = currentTemplate.value
  showInfoModal.value = true
}
</script>

<template>
  <NSpace :wrap="!isMobile" :vertical="isMobile" align="center" :size="isMobile ? 'small' : 'medium'">
    <!-- 模板选择要-->
    <NSelect v-model:value="selectedTemplate"
      :options="options" placeholder="选择报告模板" :disabled="disabled"
      :style="{ minWidth: isMobile ? '100%': '180px' }"
      clearable
    />

    <!-- 模板详情按钮 -->
    <NTooltip v-if="showTemplateInfo && currentTemplate">
      <template #trigger>
        <NButton ghost :size="adaptiveSize"
          :disabled="disabled"
          @click="showTemplateDetail"
        >
          <template #icon>
            <NIcon>
              <span>详情</span>
            </NIcon>
          </template>
        </NButton>
      </template>
      查看模板详情
    </NTooltip>

    <!-- 预览按钮 -->
    <NButton v-if="previewLabel" :disabled="disabled || !selectedTemplate"
      :loading="loading"
      :size="adaptiveSize"
      @click="handlePreview"
    >
      <template #icon>
        <NIcon v-if="currentTemplate?.icon">
          <span>{{ currentTemplate.icon }}</span>
        </NIcon>
      </template>
      {{ previewLabel }}
    </NButton>

    <!-- 生成按钮 -->
    <NButton
      type="primary" :disabled="disabled || !selectedTemplate"
      :loading="loading"
      :size="adaptiveSize"
      @click="handleGenerate"
    >
      <template #icon>
        <NIcon v-if="currentTemplate?.icon">
          <span>{{ currentTemplate.icon }}</span>
        </NIcon>
      </template>
      {{ generateLabel }}
    </NButton>

    <!-- 自定义模板按照-->
    <NButton
      v-if="allowCustom" ghost :size="adaptiveSize"
      :disabled="disabled"
    >
      自定义模板
    </NButton>
  </NSpace>

  <!-- 模板详情弹窗 -->
  <NModal v-model:show="showInfoModal"
    preset="card" title="模板详情" :style="{ maxWidth: isMobile ? '100%': '480px' }"
  >
    <NDescriptions label-placement="left" :column="isMobile ? 1 : 2">
      <NDescriptionsItem label="模板名称">
        {{ selectedTemplateInfo?.name }}
      </NDescriptionsItem>
      <NDescriptionsItem label="模板类型">
        {{ selectedTemplateInfo?.type }}
      </NDescriptionsItem>
      <NDescriptionsItem label="模板ID">
        {{ selectedTemplateInfo?.id }}
      </NDescriptionsItem>
      <NDescriptionsItem label="默认模板">
        <NText :type="selectedTemplateInfo?.isDefault ? 'success' : 'default'">
          {{ selectedTemplateInfo?.isDefault ? '是' : '否' }}
        </NText>
      </NDescriptionsItem>
    </NDescriptions>
    <NText v-if="selectedTemplateInfo?.description" depth="3" style="margin-top: 12px">
      {{ selectedTemplateInfo.description }}
    </NText>
  </NModal>
</template>

<style scoped>
/* 移动端触摸目标优先*/
.n-button {
  min-height: var(--touch-target-min, 44px);
}

@media (max-width: 767px) {
  .n-space {
    width: 100%;
  }
  
  .n-select {
    width: 100%;
  }
}
</style>