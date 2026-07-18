<script setup lang="ts">
/**
 * PropertyPanel.vue
 *
 * 增强版属性面板：支持布局区域属性编辑、组件属性编辑、样式预设应用、
 * 尺寸策略选择（固定值/百分比/按比例/自适应）、定位模式切换。
 */
import { computed } from 'vue'
import {
  NInput, NInputNumber, NSelect, NSpace, NDivider,
  NColorPicker, NTag, NRadioGroup, NRadioButton,
} from 'naive-ui'
import type { LayoutArea, SizeStrategy } from '@/utils/visualEditor/layout/types'
import type { LayoutComponent } from '@/api/quality'
import { LAYOUT_STYLE_PRESETS } from '@/utils/visualEditor/layout/templates'

const props = withDefaults(
  defineProps<{
    /** 当前选中的布局区域 */
    selectedArea?: LayoutArea | null
    /** 当前选中的组件 */
    selectedComponent?: LayoutComponent | null
    /** 布局方向 */
    direction?: string
  }>(),
  {
    selectedArea: null,
    selectedComponent: null,
    direction: 'column',
  },
)

const emit = defineEmits<{
  'update:selectedArea': [area: LayoutArea]
  'update:componentProp': [key: string, value: unknown]
  'applyStylePreset': [presetId: string]
  'changeDirection': [direction: string]
}>()

const sizeStrategies: { value: SizeStrategy; label: string }[] = [
  { value: 'fixed', label: '固定值'},
  { value: 'percentage', label: '百分比'},
  { value: 'fraction', label: '按比例'},
  { value: 'auto', label: '自适应'},
  { value: 'minmax', label: 'Minmax' },
]

const directionOptions = [
  { value: 'column', label: '纵向(上中下)' },
  { value: 'row', label: '横向(左中右)' },
  { value: 'grid', label: '网格布局' },
  { value: 'absolute', label: '自由定位' },
  { value: 'tabs', label: '标签页' },
]

const positionOptions = [
  { value: '', label: '默认'},
  { value: 'relative', label: '相对定位'},
  { value: 'absolute', label: '绝对定位'},
  { value: 'fixed', label: '固定定位'},
  { value: 'sticky', label: '粘性定位'},
]

const sizeLabelMap: Record<string, string> = {
  fixed: '像素(px)',
  percentage: '百分比(%)',
  fraction: '比例(fr)',
  auto: '自动',
  minmax: '最小-最大',
}

const areaBackground = computed({
  get: () => props.selectedArea?.background || '',
  set: (v) => {
    if (props.selectedArea) {
      emit('update:selectedArea', { ...props.selectedArea, background: v })
    }
  },
})

const areaPadding = computed({
  get: () => props.selectedArea?.padding || '',
  set: (v) => {
    if (props.selectedArea) {
      emit('update:selectedArea', { ...props.selectedArea, padding: v })
    }
  },
})

const areaBorder = computed({
  get: () => props.selectedArea?.border || '',
  set: (v) => {
    if (props.selectedArea) {
      emit('update:selectedArea', { ...props.selectedArea, border: v })
    }
  },
})

const areaBorderRadius = computed({
  get: () => props.selectedArea?.borderRadius || '',
  set: (v) => {
    if (props.selectedArea) {
      emit('update:selectedArea', { ...props.selectedArea, borderRadius: v })
    }
  },
})

function updateAreaWidth(value: string | number) {
  if (!props.selectedArea?.width) return
  emit('update:selectedArea', {
    ...props.selectedArea,
    width: { ...props.selectedArea.width, value },
  })
}

function updateAreaWidthStrategy(strategy: SizeStrategy) {
  if (!props.selectedArea) return
  const defaults: Record<string, string | number> = {
    fixed: 300,
    percentage: 50,
    fraction: 1,
    auto: '',
    minmax: '',
  }
  emit('update:selectedArea', {
    ...props.selectedArea,
    width: { strategy, value: defaults[strategy] || ''},
  })
}

function updateAreaHeight(value: string | number) {
  if (!props.selectedArea?.height) return
  emit('update:selectedArea', {
    ...props.selectedArea,
    height: { ...props.selectedArea.height, value },
  })
}

function updateAreaHeightStrategy(strategy: SizeStrategy) {
  if (!props.selectedArea) return
  const defaults: Record<string, string | number> = {
    fixed: 100,
    percentage: 50,
    fraction: 1,
    auto: '',
    minmax: '',
  }
  emit('update:selectedArea', {
    ...props.selectedArea,
    height: { strategy, value: defaults[strategy] || ''},
  })
}

function updatePosition(pos: string) {
  if (!props.selectedArea) return
  emit('update:selectedArea', {
    ...props.selectedArea,
    position: pos as LayoutArea['position'],
  })
}

function patchArea(patch: Partial<LayoutArea>) {
  if (!props.selectedArea) return
  emit('update:selectedArea', { ...props.selectedArea, ...patch })
}
</script>

<template>
  <div class="property-panel">
    <!-- 布局方向 -->
    <div class="property-section">
      <h4 class="section-title">布局方向</h4>
      <NRadioGroup
        :value="direction"
        size="small" @update:value="$emit('changeDirection', $event)"
      >
        <NSpace wrap :size="4">
          <NRadioButton v-for="opt in directionOptions" :key="opt.value"
            :value="opt.value"
            :label="opt.label"
          />
        </NSpace>
      </NRadioGroup>
    </div>

    <NDivider />

    <!-- 尺寸策略 -->
    <div v-if="selectedArea" class="property-section">
      <h4 class="section-title">区域尺寸</h4>

      <!-- 宽度 -->
      <div class="prop-row">
        <label class="prop-label">宽度</label>
        <div class="prop-controls">
          <NSelect
            :value="selectedArea.width?.strategy || 'auto'"
            :options="sizeStrategies"
            size="tiny" style="width: 100px" @update:value="(v) => updateAreaWidthStrategy(v as SizeStrategy)"
          />
          <template v-if="selectedArea.width?.strategy !== 'auto' && selectedArea.width?.strategy !== 'minmax'">
            <NInput
              :value="String(selectedArea.width?.value || '')"
              size="tiny" style="width: 80px"
              placeholder="值" @update:value="(v) => updateAreaWidth(v)"
            />
          </template>
          <span class="strategy-hint">{{ selectedArea.width?.strategy ? sizeLabelMap[selectedArea.width.strategy] : '' }}</span>
        </div>
      </div>

      <!-- 高度 -->
      <div class="prop-row">
        <label class="prop-label">高度</label>
        <div class="prop-controls">
          <NSelect
            :value="selectedArea.height?.strategy || 'auto'"
            :options="sizeStrategies"
            size="tiny" style="width: 100px" @update:value="(v) => updateAreaHeightStrategy(v as SizeStrategy)"
          />
          <template v-if="selectedArea.height?.strategy !== 'auto' && selectedArea.height?.strategy !== 'minmax'">
            <NInput
              :value="String(selectedArea.height?.value || '')"
              size="tiny" style="width: 80px"
              placeholder="值" @update:value="(v) => updateAreaHeight(v)"
            />
          </template>
          <span class="strategy-hint">{{ selectedArea.height?.strategy ? sizeLabelMap[selectedArea.height.strategy] : '' }}</span>
        </div>
      </div>

      <!-- 弹性 -->
      <div v-if="selectedArea.flex" class="prop-row">
        <label class="prop-label">弹性(flex)</label>
        <NInput
          :value="String(selectedArea.flex)"
          size="tiny" style="width: 80px" @update:value="(v) => patchArea({ flex: String(v) })"
        />
      </div>
    </div>

    <NDivider />

    <!-- 定位 -->
    <div v-if="selectedArea" class="property-section">
      <h4 class="section-title">定位模式</h4>
      <NRadioGroup
        :value="selectedArea.position || ''"
        size="small" @update:value="(v) => updatePosition(v as string)"
      >
        <NSpace wrap :size="4">
          <NRadioButton v-for="opt in positionOptions" :key="opt.value"
            :value="opt.value"
            :label="opt.label"
          />
        </NSpace>
      </NRadioGroup>

      <!-- 绝对定位参数 -->
      <template v-if="selectedArea.position === 'absolute' || selectedArea.position === 'fixed'">
        <div class="prop-row">
          <label class="prop-label">Top</label>
          <NInput :value="selectedArea.top || ''" size="tiny" style="width: 80px" placeholder="auto" @update:value="(v) => patchArea({ top: String(v) })" />
          <label class="prop-label">Left</label>
          <NInput :value="selectedArea.left || ''" size="tiny" style="width: 80px" placeholder="auto" @update:value="(v) => patchArea({ left: String(v) })" />
        </div>
        <div class="prop-row">
          <label class="prop-label">Bottom</label>
          <NInput :value="selectedArea.bottom || ''" size="tiny" style="width: 80px" placeholder="auto" @update:value="(v) => patchArea({ bottom: String(v) })" />
          <label class="prop-label">Z-Index</label>
          <NInputNumber :value="selectedArea.zIndex || 0" size="tiny" style="width: 80px" :min="0" :max="999" @update:value="(v) => patchArea({ zIndex: v || 0 })" />
        </div>
      </template>
    </div>

    <NDivider />

    <!-- 样式编辑 -->
    <div v-if="selectedArea" class="property-section">
      <h4 class="section-title">区域样式</h4>

      <div class="prop-row">
        <label class="prop-label">背景</label>
        <div class="prop-controls">
          <NColorPicker
            :value="areaBackground"
            size="small" style="width: 100px" @update:value="(v) => areaBackground = v"
          />
          <NInput
            :value="areaBackground"
            size="tiny" style="width: 100px"
            placeholder="背景色" @update:value="(v) => areaBackground = v"
          />
        </div>
      </div>

      <div class="prop-row">
        <label class="prop-label">内边距</label>
        <NInput :value="areaPadding" size="tiny" style="width: 140px" placeholder="16px" @update:value="(v) => areaPadding = v" />
      </div>

      <div class="prop-row">
        <label class="prop-label">边框</label>
        <NInput :value="areaBorder" size="tiny" style="width: 200px" placeholder="1px solid #e5e6eb" @update:value="(v) => areaBorder = v" />
      </div>

      <div class="prop-row">
        <label class="prop-label">圆角</label>
        <NInput :value="areaBorderRadius" size="tiny" style="width: 80px" placeholder="8px" @update:value="(v) => areaBorderRadius = v" />
      </div>
    </div>

    <NDivider />

    <!-- 样式预设 -->
    <div class="property-section">
      <h4 class="section-title">快速样式预设</h4>
      <div class="preset-grid">
        <button v-for="preset in LAYOUT_STYLE_PRESETS" :key="preset.id"
class="preset-chip" :style="{ background: preset.style.background || '#fff', border: preset.style.border || '1px solid transparent' }"
          :title="preset.description"
          @click="$emit('applyStylePreset', preset.id)"
        >
          {{ preset.name }}
        </button>
      </div>
    </div>

    <!-- 组件属性 -->
    <template v-if="selectedComponent">
      <NDivider />
      <div class="property-section">
        <h4 class="section-title">
          组件属性 <NTag size="tiny" :bordered="false">{{ selectedComponent.type }}</NTag>
        </h4>
        <div class="prop-row">
          <label class="prop-label">组件ID</label>
          <NInput
            :value="selectedComponent.id"
            size="tiny"
            disabled
            style="width: 160px"
          />
        </div>
        <div class="prop-row">
          <label class="prop-label">索引</label>
          <NInput
            :value="selectedComponent.index != null ? String(selectedComponent.index) : ''"
            size="tiny" style="width: 100px" @update:value="(v) => emit('update:componentProp', 'index', Number(v) || 0)"
          />
        </div>
        <div class="prop-row">
          <label class="prop-label">关联区域</label>
          <NInput
            :value="selectedComponent.area || ''"
            size="tiny" style="width: 120px"
            placeholder="area-id" @update:value="(v) => emit('update:componentProp', 'area', v)"
          />
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.property-panel {
  padding: 0;
  font-size: 13px;
}

.property-section {
  margin-bottom: 4px;
}

.section-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary, #94a3b8);
  margin: 0 0 8px;
  display: flex;
  align-items: center;
  gap: 8px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.prop-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.prop-label {
  font-size: 12px;
  color: var(--text-secondary, #94a3b8);
  min-width: 48px;
  flex-shrink: 0;
}

.prop-controls {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
}

.strategy-hint {
  font-size: 10px;
  color: #64748b;
  white-space: nowrap;
}

.preset-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.preset-chip {
  font-size: 11px;
  padding: 4px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
  color: var(--text-primary, #e2e8f0);
  border: 1px solid rgba(148, 163, 184, 0.2);
}

.preset-chip:hover {
  transform: scale(1.05);
  box-shadow: 0 2px 8px rgba(0,0,0,0.15);
}
</style>