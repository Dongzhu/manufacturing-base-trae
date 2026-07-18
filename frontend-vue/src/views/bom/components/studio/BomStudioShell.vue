<script setup lang="ts">
import { ref, computed, defineAsyncComponent, h } from 'vue'
import { NEmpty, NSpin, NIcon, NButton, NTooltip } from 'naive-ui'
import { useBomStudioStore, type BomScope, type BomViewMode, type ProjectBOMNode } from '@/stores/bomStudio'
import BomStudioToolbar from './BomStudioToolbar.vue'
import BomStudioLeftPanel from './BomStudioLeftPanel.vue'
import BomStudioRightPanel from './BomStudioRightPanel.vue'
import { useKeyboardShortcuts, type ShortcutGroup } from '@/composables/useKeyboardShortcuts'

const ShortcutsHelpModal = defineAsyncComponent(() => import('./components/ShortcutsHelpModal.vue'))
const BomDirectApprovalDialog = defineAsyncComponent(() => import('../BomDirectApprovalDialog.vue'))

const AsyncLoading = {
  render() {
    return h('div', { class: 'async-loading-wrap' }, [
      h(NSpin, { size: 'medium', style: 'margin-right:12px' }),
      '视图加载中...'
    ])
  }
}

const IconChevronLeft = () => h('svg', { viewBox: '0 0 24 24', width: 12, height: 12, fill: 'none', stroke: 'currentColor', 'stroke-width': 2.5, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '15 18 9 12 15 6' }),
])
const IconChevronRight = () => h('svg', { viewBox: '0 0 24 24', width: 12, height: 12, fill: 'none', stroke: 'currentColor', 'stroke-width': 2.5, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '9 18 15 12 9 6' }),
])

const RelationGraphView = defineAsyncComponent({
  loader: () => import('./views/RelationGraphView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const DecomposeView = defineAsyncComponent({
  loader: () => import('./views/DecomposeView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const TreeView = defineAsyncComponent({
  loader: () => import('./views/TreeView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const Canvas2DView = defineAsyncComponent({
  loader: () => import('./views/Canvas2DView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const ProcessRouteView = defineAsyncComponent({
  loader: () => import('./views/ProcessRouteView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const DiffView = defineAsyncComponent({
  loader: () => import('./views/DiffView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const View3DView = defineAsyncComponent({
  loader: () => import('./views/View3DView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const Explode3DView = defineAsyncComponent({
  loader: () => import('./views/Explode3DView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})
const ModelEditor3DView = defineAsyncComponent({
  loader: () => import('./views/ModelEditor3DView.vue'),
  loadingComponent: AsyncLoading,
  delay: 100,
})

withDefaults(defineProps<{
  mode?: 'fullscreen' | 'embed'
  showProjectSelector?: boolean
}>(), {
  mode: 'fullscreen',
  showProjectSelector: true,
})

const emit = defineEmits<{
  'select-bom': [bomId: string, level: BomScope]
  'decompose': [parentBom: ProjectBOMNode, targetLevel: 'batch' | 'product']
  'save': []
  'validate': []
  'undo': []
  'redo': []
  'back': []
}>()

const store = useBomStudioStore()

const leftPanelCollapsed = ref(false)
const rightPanelCollapsed = ref(false)

function toggleLeftPanel() { leftPanelCollapsed.value = !leftPanelCollapsed.value }
function toggleRightPanel() { rightPanelCollapsed.value = !rightPanelCollapsed.value }

function handleSelectBom(bomId: string, level: BomScope) {
  store.selectBOM(bomId, level)
  emit('select-bom', bomId, level)
}

function handleDecompose(parentBom: ProjectBOMNode, targetLevel: 'batch' | 'product') {
  emit('decompose', parentBom, targetLevel)
}

const bodyGridStyle = computed(() => {
  const leftW = leftPanelCollapsed.value ? '0px' : '280px'
  const rightW = rightPanelCollapsed.value ? '0px' : '320px'
  return { gridTemplateColumns: `${leftW} 1fr ${rightW}` }
})

const showShortcutsHelp = ref(false)

const viewKeys: BomViewMode[] = ['tree', 'canvas2d', 'relation', 'decompose', 'view3d', 'explode-3d', 'model-editor', 'process', 'diff']

const shortcutGroups = computed<ShortcutGroup[]>(() => {
  const viewSwitching = viewKeys.map((v, i) => ({
    key: String(i + 1),
    description: `切换到 ${v} 视图`,
    action: () => store.setViewMode(v),
  }))

  return [
    {
      name: '视图切换',
      shortcuts: viewSwitching,
    },
    {
      name: '操作',
      shortcuts: [
        {
          key: 'r',
          description: '刷新所有数据',
          action: () => store.reloadAllData(),
        },
        {
          key: 's',
          ctrl: true,
          description: '保存（emit save）',
          action: () => emit('save'),
          preventDefault: true,
        },
        {
          key: 'z',
          ctrl: true,
          description: '撤销',
          action: () => { store.undo(); emit('undo') },
          preventDefault: true,
        },
        {
          key: 'y',
          ctrl: true,
          description: '重做',
          action: () => { store.redo(); emit('redo') },
          preventDefault: true,
        },
        {
          key: 'f',
          description: '切换布局方向（关系图）',
          action: () => {
            const dirKey = 'relation-graph-layout-direction'
            const current = (localStorage.getItem(dirKey) || 'LR') as 'LR' | 'TB'
            const next = current === 'LR' ? 'TB' : 'LR'
            localStorage.setItem(dirKey, next)
            window.dispatchEvent(new CustomEvent('bom:toggle-relation-layout', { detail: next }))
          },
        },
        {
          key: 'Escape',
          description: '取消选择 / 关闭弹窗',
          action: () => {
            store.selectedNodeId = null
            store.crossViewSelectedNodeId = null
            store.selectedItemId = null
            store.crossViewSelectedItemId = null
            showShortcutsHelp.value = false
          },
        },
        {
          key: '/',
          description: '显示快捷键帮助',
          action: () => { showShortcutsHelp.value = !showShortcutsHelp.value },
        },
      ],
    },
    {
      name: '面板',
      shortcuts: [
        {
          key: '[',
          description: '展开/收起左侧面板',
          action: () => toggleLeftPanel(),
        },
        {
          key: ']',
          description: '展开/收起右侧面板',
          action: () => toggleRightPanel(),
        },
      ],
    },
  ]
})

useKeyboardShortcuts(() => shortcutGroups.value, {
  enabled: () => !showShortcutsHelp.value || true,
})
</script>

<template>
  <div class="bom-studio-shell" :class="[`mode-${mode}`, { 'left-collapsed': leftPanelCollapsed, 'right-collapsed': rightPanelCollapsed }]">
    <BomStudioToolbar
      :mode="mode"
      :show-project-selector="showProjectSelector"
      @save="emit('save')"
      @validate="emit('validate')"
      @undo="() => { store.undo(); emit('undo') }"
      @redo="() => { store.redo(); emit('redo') }"
      @back="emit('back')"
    />

    <div class="studio-body" :style="bodyGridStyle">
      <aside class="studio-left" :class="{ collapsed: leftPanelCollapsed }">
        <div class="panel-content">
          <BomStudioLeftPanel
            @select-bom="handleSelectBom"
            @decompose="handleDecompose"
          />
        </div>
        <button class="panel-toggle left-toggle" @click="toggleLeftPanel" :title="leftPanelCollapsed ? '展开左侧面板' : '收起左侧面板'">
          <NIcon :size="12"><IconChevronLeft v-if="!leftPanelCollapsed" /><IconChevronRight v-else /></NIcon>
        </button>
      </aside>

      <main class="studio-center canvas-area">
        <div class="view-floating-help">
          <NTooltip>
            <template #trigger>
              <NButton
                size="tiny"
                circle
                quaternary
                @click="showShortcutsHelp = true"
                title="键盘快捷键 (按 / 显示)"
              >
                <template #icon>
                  <span style="font-size: 13px; font-weight: 700;">?</span>
                </template>
              </NButton>
            </template>
            键盘快捷键（按 / 显示）
          </NTooltip>
        </div>
        <div class="view-container">
          <RelationGraphView v-if="store.viewMode === 'relation'" @select-bom="handleSelectBom" />
          <DecomposeView
            v-else-if="store.viewMode === 'decompose'"
            @decompose="handleDecompose"
          />
          <TreeView
            v-else-if="store.viewMode === 'tree'"
            @select-bom="handleSelectBom"
          />
          <Canvas2DView v-else-if="store.viewMode === 'canvas2d'" @select-bom="handleSelectBom" />
          <ProcessRouteView v-else-if="store.viewMode === 'process'" />
          <DiffView v-else-if="store.viewMode === 'diff'" />
          <View3DView v-else-if="store.viewMode === 'view3d'" />
          <Explode3DView v-else-if="store.viewMode === 'explode-3d'" />
          <ModelEditor3DView v-else-if="store.viewMode === 'model-editor'" />
          <div v-else class="canvas-placeholder">
            <NEmpty description="该视图模式暂未实现，请切换到其他视图" size="small" />
          </div>
        </div>
        <div v-if="store.isAnyLoading" class="loading-overlay">
          <NSpin size="large" />
        </div>
      </main>

      <aside class="studio-right" :class="{ collapsed: rightPanelCollapsed }">
        <div class="panel-content">
          <BomStudioRightPanel />
        </div>
        <button class="panel-toggle right-toggle" @click="toggleRightPanel" :title="rightPanelCollapsed ? '展开右侧面板' : '收起右侧面板'">
          <NIcon :size="12"><IconChevronRight v-if="!rightPanelCollapsed" /><IconChevronLeft v-else /></NIcon>
        </button>
      </aside>
    </div>

    <ShortcutsHelpModal v-model:show="showShortcutsHelp" :groups="shortcutGroups" />
    <BomDirectApprovalDialog />
  </div>
</template>

<style scoped>
.bom-studio-shell {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  min-height: 0;
  background: var(--color-bg-surface);
  overflow: hidden;
}

.studio-body {
  display: grid;
  grid-template-columns: 280px 1fr 320px;
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  transition: grid-template-columns 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
}

.studio-left {
  position: relative;
  background: var(--color-bg-elevated);
  overflow: hidden;
  min-width: 0;
  border-right: 1px solid var(--border-color);
  transition: border-color 0.25s ease;
}

.studio-left .panel-content {
  width: 280px;
  height: 100%;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.studio-left .panel-content > :deep(*) {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
}

.studio-left.collapsed {
  border-right-color: transparent;
}

.studio-left.collapsed .panel-content {
  opacity: 0;
  pointer-events: none;
}

.studio-center {
  position: relative;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.studio-center :deep(> *) {
  flex: 1 1 auto;
  min-height: 0;
  min-width: 0;
}

.studio-center.canvas-area {
  background: var(--color-bg-base);
  color: var(--text-primary);
}

.async-loading-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--text-secondary);
  font-size: 14px;
  background: var(--color-bg-base);
}

.studio-right {
  position: relative;
  background: var(--color-bg-elevated);
  overflow: hidden;
  min-width: 0;
  border-left: 1px solid var(--border-color);
  transition: border-color 0.25s ease;
}

.studio-right .panel-content {
  width: 320px;
  height: 100%;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.studio-right .panel-content > :deep(*) {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
}

.studio-right.collapsed {
  border-left-color: transparent;
}

.studio-right.collapsed .panel-content {
  opacity: 0;
  pointer-events: none;
}

.panel-toggle {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  z-index: 20;
  background: var(--color-bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-xs);
  width: 20px;
  height: 44px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  color: var(--text-secondary);
  box-shadow: var(--shadow-md);
  flex-shrink: 0;
  transition: all 0.2s ease;
}

.left-toggle {
  right: -10px;
}

.right-toggle {
  left: -10px;
}

.panel-toggle:hover {
  background: var(--color-primary);
  color: #fff;
  border-color: var(--color-primary);
}

.canvas-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  width: 100%;
  background: var(--color-bg-base);
  color: var(--text-secondary);
}

@media (max-width: 1280px) {
  .studio-body {
    grid-template-columns: 240px 1fr 280px;
  }
  .studio-left .panel-content {
    width: 240px;
  }
  .studio-right .panel-content {
    width: 280px;
  }
}

@media (max-width: 1024px) {
  .studio-body {
    grid-template-columns: 1fr;
  }
  .studio-left,
  .studio-right {
    position: absolute;
    top: 0;
    bottom: 0;
    width: 280px;
    z-index: 100;
    box-shadow: var(--shadow-lg);
    transition: transform 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  }
  .studio-left .panel-content,
  .studio-right .panel-content {
    width: 280px;
    opacity: 1;
    pointer-events: auto;
  }
  .studio-left {
    left: 0;
    transform: translateX(-100%);
    border-right: 1px solid var(--border-color);
  }
  .studio-left:not(.collapsed) {
    transform: translateX(0);
  }
  .studio-left.collapsed {
    transform: translateX(-100%);
    border-right-color: var(--border-color);
  }
  .studio-right {
    right: 0;
    transform: translateX(100%);
    border-left: 1px solid var(--border-color);
  }
  .studio-right:not(.collapsed) {
    transform: translateX(0);
  }
  .studio-right.collapsed {
    transform: translateX(100%);
    border-left-color: var(--border-color);
  }
  .left-toggle {
    right: -30px;
  }
  .right-toggle {
    left: -30px;
  }
  .studio-left.collapsed .left-toggle,
  .studio-right.collapsed .right-toggle {
    opacity: 1;
    pointer-events: auto;
  }
}

.view-container {
  width: 100%;
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  align-items: stretch;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.fade-enter-from {
  opacity: 0;
  transform: scale(0.98);
}

.fade-leave-to {
  opacity: 0;
  transform: scale(1.02);
}

.loading-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: var(--color-bg-base);
  opacity: 0.85;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
  pointer-events: none;
  transition: opacity 0.2s ease;
}

.view-floating-help {
  position: absolute;
  top: 8px;
  right: 8px;
  z-index: 50;
  display: flex;
  gap: 6px;
  align-items: center;
}
</style>
