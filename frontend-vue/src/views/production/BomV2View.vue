<template>
  <div class="bom-v2-container">
    <!-- 顶部统计 + 操作栏 -->
    <div class="page-header">
      <div class="title-block">
        <span class="page-title">三级 BOM 管理系统</span>
        <NTag type="success" size="small" :bordered="false">V2 增强版</NTag>
      </div>
      <div class="stats">
        <div class="stat-card">
          <div class="stat-label">项目级 BOM</div>
          <div class="stat-value">{{ stats.project }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">批次级 BOM</div>
          <div class="stat-value">{{ stats.batch }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">产品级 BOM</div>
          <div class="stat-value">{{ stats.product }}</div>
        </div>
        <div class="stat-card warning">
          <div class="stat-label">待处理通知</div>
          <div class="stat-value">{{ stats.notifications }}</div>
        </div>
      </div>
    </div>

    <!-- 主体：左侧导航 + 右侧内容 -->
    <div class="main-grid">
      <aside class="side-nav">
        <NMenu
          :value="activeMenu"
          :options="menuOptions"
          :indent="18"
          @update:value="onMenuChange"
        />
      </aside>

      <main class="content-panel">
        <!-- 三级 BOM 列表 -->
        <section v-if="activeMenu === 'list'" class="section">
          <div class="section-toolbar">
            <NRadioGroup v-model:value="scopeFilter" size="small">
              <NRadioButton value="all">全部</NRadioButton>
              <NRadioButton value="project">项目级</NRadioButton>
              <NRadioButton value="batch">批次级</NRadioButton>
              <NRadioButton value="product">产品级</NRadioButton>
            </NRadioGroup>
            <NInput v-model:value="searchKeyword" placeholder="搜索 BOM 编号 / 备注" size="small" clearable style="width: 240px" />
            <NSelect v-model:value="selectedBomIdForIO" :options="bomOptions" placeholder="选 BOM 进行导入/导出" size="small" style="width: 240px" filterable clearable />
            <div style="flex: 1" />
            <NButton size="small" @click="loadAllBOMs">刷新</NButton>
            <NButton size="small" @click="showImport = true" :disabled="!ioBomId">导入 Excel</NButton>
            <NButton size="small" @click="exportBOM" :disabled="!selectedBomIdForIO">导出 Excel</NButton>
            <NButton size="small" type="primary" @click="showCreateModal = true">新建 BOM</NButton>
          </div>

          <NDataTable
            :columns="bomColumns"
            :data="filteredBOMs"
            :loading="loading"
            :pagination="pagination"
            :row-key="(row: any) => row.id"
            :row-props="getBomRowProps"
            size="small"
            :bordered="false"
            striped
          />
        </section>

        <!-- 批量操作 -->
        <section v-if="activeMenu === 'batch'" class="section">
          <div class="section-toolbar">
            <NSelect v-model:value="batchBomId" :options="bomOptions" placeholder="选择目标 BOM" size="small" style="width: 280px" filterable />
            <NButton size="small" type="primary" @click="loadCurrentItems" :disabled="!batchBomId">加载物料</NButton>
          </div>

          <div class="batch-toolbar">
            <NButton size="small" @click="addEmptyItem">+ 新增行</NButton>
            <NButton size="small" type="primary" :loading="batchSaving" :disabled="!batchItems.length" @click="saveBatch">批量保存 ({{ batchItems.length }})</NButton>
            <NButton size="small" type="warning" :disabled="selectedItemIds.length === 0" @click="deleteSelectedItems">删除选中 ({{ selectedItemIds.length }})</NButton>
            <NButton size="small" @click="generateBatch">生成 1000 条测试</NButton>
            <div style="flex: 1" />
            <NText depth="3" style="font-size: 12px">支持单次 1000+ 条记录批量处理</NText>
          </div>

          <NDataTable
            v-if="batchItems.length"
            :columns="batchColumns"
            :data="batchItems"
            :row-key="(row: any) => row._rowId"
            :checked-row-keys="selectedItemIds"
            @update:checked-row-keys="onSelectChange"
            :pagination="batchItems.length > 200 ? batchPagination : false"
            size="small"
            :max-height="500"
            virtual-scroll
            :max-item-height="36"
          />
          <NEmpty v-else description="请先选择目标 BOM 并加载物料" size="small" />
        </section>

        <!-- 校验中心 -->
        <section v-if="activeMenu === 'validate'" class="section">
          <div class="section-toolbar">
            <NSelect v-model:value="validateBomId" :options="bomOptions" placeholder="选择 BOM 进行校验" size="small" style="width: 320px" filterable />
            <NButton size="small" type="primary" @click="runValidation" :loading="validating">运行校验</NButton>
            <NButton size="small" @click="runConsistency" :disabled="!validateBomId">跨层级一致性</NButton>
            <NButton size="small" @click="loadOptimizations" :disabled="!validateBomId">优化建议</NButton>
          </div>

          <div v-if="validationResult" class="validation-result">
            <div class="summary-cards">
              <div class="sum-card error">
                <div class="num">{{ validationResult.summary.error }}</div>
                <div class="lbl">错误</div>
              </div>
              <div class="sum-card warning">
                <div class="num">{{ validationResult.summary.warning }}</div>
                <div class="lbl">警告</div>
              </div>
              <div class="sum-card info">
                <div class="num">{{ validationResult.summary.info }}</div>
                <div class="lbl">提示</div>
              </div>
            </div>
            <NDataTable
              :columns="issueColumns"
              :data="validationResult.issues"
              :row-key="(row: any) => row.code + row.entity_id"
              :row-props="getIssueRowProps"
              size="small"
              :max-height="400"
              striped
            />
          </div>

          <div v-if="optimizationResult" class="optimization-result">
            <h4 style="margin: 16px 0 8px">智能优化建议</h4>
            <NDataTable
              :columns="optimColumns"
              :data="optimizationResult.suggestions"
              :row-key="(row: any) => row.type + row.title"
              :row-props="getOptimRowProps"
              size="small"
              striped
            />
          </div>
        </section>

        <!-- 同步引擎 -->
        <section v-if="activeMenu === 'sync'" class="section">
          <div class="section-toolbar">
            <NButton size="small" type="primary" @click="showCreateSyncRule = true">新建同步规则</NButton>
            <NButton size="small" @click="loadSyncRules">刷新</NButton>
          </div>

          <NDataTable
            :columns="syncRuleColumns"
            :data="syncRules"
            :loading="loading"
            size="small"
            :row-key="(row: any) => row.id"
            :row-props="getSyncRowProps"
            striped
          />
        </section>

        <!-- 变更通知 -->
        <section v-if="activeMenu === 'notifications'" class="section">
          <div class="section-toolbar">
            <NRadioGroup v-model:value="notifStatus" size="small" @update:value="loadNotifications">
              <NRadioButton value="pending">待处理</NRadioButton>
              <NRadioButton value="acknowledged">已确认</NRadioButton>
              <NRadioButton value="">全部</NRadioButton>
            </NRadioGroup>
            <div style="flex: 1" />
            <NButton size="small" @click="loadNotifications">刷新</NButton>
          </div>

          <NDataTable
            :columns="notifColumns"
            :data="notifications"
            :loading="loading"
            size="small"
            :row-key="(row: any) => row.id"
            :row-props="getNotifRowProps"
            striped
          />
        </section>

        <!-- 组态模板 -->
        <section v-if="activeMenu === 'config'" class="section">
          <div class="section-toolbar">
            <NButton size="small" type="primary" @click="showCreateTemplate = true">新建组态模板</NButton>
            <NButton size="small" @click="loadTemplates">刷新</NButton>
          </div>

          <NDataTable
            :columns="templateColumns"
            :data="configTemplates"
            :loading="loading"
            size="small"
            :row-key="(row: any) => row.id"
            :row-props="getTemplateRowProps"
            striped
          />
        </section>

        <!-- 版本控制 -->
        <section v-if="activeMenu === 'version'" class="section">
          <div class="section-toolbar">
            <NSelect v-model:value="versionBomId" :options="bomOptions" placeholder="选择 BOM" size="small" style="width: 320px" filterable />
            <NButton size="small" type="primary" :disabled="!versionBomId" @click="loadVersions">加载版本</NButton>
            <NButton size="small" @click="showCreateSnapshot = true" :disabled="!versionBomId">创建快照</NButton>
            <div style="flex: 1" />
            <NText depth="3" style="font-size: 12px">支持版本对比 / 回滚 / 历史追溯</NText>
          </div>

          <div v-if="versionList.length" class="version-compare">
            <NSpace align="center">
              <NText>对比：</NText>
              <NSelect v-model:value="versionA" :options="versionOptions" :render-label="renderSelectLabel"placeholder="版本 A" size="small" style="width: 160px" />
              <NText>↔</NText>
              <NSelect v-model:value="versionB" :options="versionOptions" :render-label="renderSelectLabel"placeholder="版本 B" size="small" style="width: 160px" />
              <NButton size="small" type="primary" :disabled="!versionA || !versionB" :loading="versionDiffLoading" @click="runCompare">运行对比</NButton>
            </NSpace>
          </div>

          <NDataTable
            v-if="versionList.length"
            :columns="versionColumns"
            :data="versionList"
            :loading="versionLoading"
            size="small"
            :row-key="(row: any) => row.id"
            :row-props="getVersionRowProps"
            striped
          />
          <NEmpty v-else description="请先选择 BOM 加载版本" size="small" />

          <div v-if="versionDiff" class="version-diff">
            <h4 style="margin: 16px 0 8px">对比结果: {{ versionDiff.version_a }} → {{ versionDiff.version_b }}</h4>
            <div class="diff-stats">
              <NTag type="success" size="small" :bordered="false">新增 {{ versionDiff.stats.added }}</NTag>
              <NTag type="warning" size="small" :bordered="false">修改 {{ versionDiff.stats.updated }}</NTag>
              <NTag type="error" size="small" :bordered="false">删除 {{ versionDiff.stats.removed }}</NTag>
              <NTag size="small" :bordered="false">未变 {{ versionDiff.unchanged_count }}</NTag>
            </div>
            <NTabs type="line" animated size="small">
              <NTabPane name="added" :tab="`新增 (${versionDiff.added.length})`">
                <NDataTable :columns="diffColumns" :data="versionDiff.added" size="small" :row-key="(row: any) => row.id || row.material_id" :row-props="getDiffAddedRowProps" />
              </NTabPane>
              <NTabPane name="updated" :tab="`修改 (${versionDiff.updated.length})`">
                <NDataTable :columns="diffUpdatedColumns" :data="versionDiff.updated" size="small" :row-key="(row: any) => row.item_id" :row-props="getDiffUpdatedRowProps" />
              </NTabPane>
              <NTabPane name="removed" :tab="`删除 (${versionDiff.removed.length})`">
                <NDataTable :columns="diffColumns" :data="versionDiff.removed" size="small" :row-key="(row: any) => row.id || row.material_id" :row-props="getDiffRemovedRowProps" />
              </NTabPane>
            </NTabs>
          </div>
        </section>

        <!-- 替代件 -->
        <section v-if="activeMenu === 'substitute'" class="section">
          <div class="section-toolbar">
            <NSelect v-model:value="subBomId" :options="bomOptions" placeholder="选择 BOM 加载物料" size="small" style="width: 320px" filterable />
            <NButton size="small" type="primary" :disabled="!subBomId" @click="loadSubBomItems">加载物料</NButton>
            <NButton size="small" @click="showSuggest = true" :disabled="!subSelectedMaterial">智能推荐</NButton>
            <div style="flex: 1" />
            <NText depth="3" style="font-size: 12px">行内可展开替代件 / 支持智能推荐</NText>
          </div>

          <NDataTable
            v-if="subItems.length"
            :columns="subItemColumns"
            :data="subItems"
            size="small"
            :row-key="(row: any) => row.id"
            :expanded-row-keys="expandedItemIds"
            @update:expanded-row-keys="onSubExpand"
            :row-props="getSubItemRowProps"
            striped
          />
          <NEmpty v-else description="请先选择 BOM 加载物料" size="small" />
        </section>

        <!-- 优化建议 -->
        <section v-if="activeMenu === 'optimize'" class="section">
          <div class="section-toolbar">
            <NSelect v-model:value="optBomId" :options="bomOptions" placeholder="选择 BOM 加载优化建议" size="small" style="width: 320px" filterable />
            <NButton size="small" type="primary" :disabled="!optBomId" :loading="optLoading" @click="loadOptSuggestions">运行优化</NButton>
            <div style="flex: 1" />
            <NText depth="3" style="font-size: 12px">高/中/低 严重度建议，action=apply 可一键应用</NText>
          </div>

          <div v-if="optSuggestions.length" class="opt-grid">
            <NCard v-for="(s, i) in optSuggestions" :key="i" size="small" hoverable class="opt-card">
              <template #header>
                <NSpace align="center" :wrap="false">
                  <NTag :type="optSeverityType(s.severity)" size="small" :bordered="false">{{ s.severity }}</NTag>
                  <NText strong>{{ s.type }}</NText>
                </NSpace>
              </template>
              <div class="opt-body">
                <div class="opt-msg">{{ s.message }}</div>
                <div v-if="s.field" class="opt-field">
                  <span>字段：{{ s.field }}</span>
                </div>
                <div v-if="s.current_value !== undefined" class="opt-values">
                  <span class="opt-old">{{ formatOptVal(s.current_value) }}</span>
                  <span>→</span>
                  <span class="opt-new">{{ formatOptVal(s.suggested_value) }}</span>
                </div>
                <div class="opt-score">影响评分: {{ (s.impact_score ?? 0).toFixed(2) }}</div>
              </div>
              <template #action>
                <NButton
                  v-if="s.action === 'apply' && s.auto_applicable"
                  size="tiny"
                  type="primary"
                  @click="applyOptimization(s)"
                >应用</NButton>
                <NButton v-else-if="s.action === 'manual'" size="tiny" @click="message.info('需要人工处理')">人工处理</NButton>
                <NButton v-else size="tiny" @click="message.info('已忽略')">跳过</NButton>
              </template>
            </NCard>
          </div>
          <NEmpty v-else description="请先选择 BOM 加载优化建议" size="small" />
        </section>

        <!-- BOM 关系 -->
        <section v-if="activeMenu === 'relations'" class="section">
          <div class="section-toolbar">
            <NSelect v-model:value="relBomId" :options="bomOptions" placeholder="选择 BOM 加载关系" size="small" style="width: 320px" filterable />
            <NButton size="small" type="primary" :disabled="!relBomId" @click="loadRelations">加载关系</NButton>
            <div style="flex: 1" />
            <NText depth="3" style="font-size: 12px">继承 / 组装 / 覆盖 三类关联</NText>
          </div>

          <NTabs type="line" animated default-value="inheritance">
            <NTabPane name="inheritance" tab="继承">
              <NDataTable :columns="relInhColumns" :data="relInheritances" size="small" :row-key="(row: any) => row.id" :row-props="getRelInhRowProps" striped />
              <NEmpty v-if="!relInheritances.length" description="暂无继承关系" size="small" />
              <NButton size="small" type="primary" @click="showCreateInheritance = true" style="margin-top: 8px" :disabled="!relBomId">新建继承</NButton>
            </NTabPane>
            <NTabPane name="assembly" tab="组装">
              <NDataTable :columns="relAsmColumns" :data="relAssemblies" size="small" :row-key="(row: any) => row.id" :row-props="getRelAsmRowProps" striped />
              <NEmpty v-if="!relAssemblies.length" description="暂无组装关系" size="small" />
              <NButton size="small" type="primary" @click="showCreateAssembly = true" style="margin-top: 8px" :disabled="!relBomId">新建组装</NButton>
            </NTabPane>
            <NTabPane name="override" tab="覆盖">
              <NDataTable :columns="relOvrColumns" :data="relOverrides" size="small" :row-key="(row: any) => row.id" :row-props="getRelOvrRowProps" striped />
              <NEmpty v-if="!relOverrides.length" description="暂无覆盖关系" size="small" />
              <NButton size="small" type="primary" @click="showCreateOverride = true" style="margin-top: 8px" :disabled="!relBomId">新建覆盖</NButton>
            </NTabPane>
          </NTabs>
        </section>
      </main>
    </div>

    <!-- 新建 BOM 弹窗 -->
    <NModal v-model:show="showCreateModal" preset="card" title="新建三级 BOM" :style="{ width: modalWidth('standard') }">
      <NForm :model="newBom" label-placement="left" label-width="100">
        <NFormItem label="BOM 层级">
          <NSelect v-model:value="newBom.scope" :options="scopeOptions" :render-label="renderSelectLabel"/>
        </NFormItem>
        <NFormItem :label="newBom.scope === 'project' ? '项目' : newBom.scope === 'batch' ? '批次' : '产品'">
          <NSelect
            v-model:value="newBom.targetId"
            :options="newBom.scope === 'project' ? projectOptions : newBom.scope === 'batch' ? batchOptions : productOptions"
            filterable
          />
        </NFormItem>
        <NFormItem v-if="newBom.scope !== 'project'" label="父级 BOM">
          <NInput v-model:value="newBom.parentBomId" placeholder="可选，批次/产品级 BOM 继承父级" />
        </NFormItem>
        <NFormItem label="BOM 编号" required>
          <NInput v-model:value="newBom.bomNo" placeholder="例如: BOM-PJ-2026-001" />
        </NFormItem>
        <NFormItem label="版本" required>
          <NInput v-model:value="newBom.version" placeholder="例如: 1.0" />
        </NFormItem>
        <NFormItem label="备注">
          <NInput v-model:value="newBom.remark" type="textarea" :rows="2" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showCreateModal = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="createNewBom">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 新建同步规则弹窗 -->
    <NModal v-model:show="showCreateSyncRule" preset="card" title="新建跨层级同步规则" style="width: 540px">
      <NForm :model="newSyncRule" label-placement="left" label-width="100">
        <NFormItem label="源 BOM" required>
          <NSelect v-model:value="newSyncRule.sourceBOMId" :options="bomOptions" filterable />
        </NFormItem>
        <NFormItem label="目标 BOM" required>
          <NSelect v-model:value="newSyncRule.targetBOMId" :options="bomOptions" filterable />
        </NFormItem>
        <NFormItem label="同步方向">
          <NSelect v-model:value="newSyncRule.syncDirection" :options="directionOptions" />
        </NFormItem>
        <NFormItem label="同步策略">
          <NSelect v-model:value="newSyncRule.syncStrategy" :options="strategyOptions" :render-label="renderSelectLabel"/>
        </NFormItem>
        <NFormItem label="冲突解决">
          <NSelect v-model:value="newSyncRule.conflictRule" :options="conflictOptions" :render-label="renderSelectLabel"/>
        </NFormItem>
        <NFormItem label="自动通知">
          <NSwitch v-model:value="newSyncRule.autoNotify" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showCreateSyncRule = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitSyncRule">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 新建组态模板 -->
    <NModal v-model:show="showCreateTemplate" preset="card" title="新建组态模板" style="width: 540px">
      <NForm :model="newTemplate" label-placement="left" label-width="100">
        <NFormItem label="模板名称" required>
          <NInput v-model:value="newTemplate.name" />
        </NFormItem>
        <NFormItem label="模板编码" required>
          <NInput v-model:value="newTemplate.code" />
        </NFormItem>
        <NFormItem label="行业类型">
          <NInput v-model:value="newTemplate.industryType" />
        </NFormItem>
        <NFormItem label="适用层级">
          <NSelect v-model:value="newTemplate.scope" :options="scopeOptions" :render-label="renderSelectLabel"/>
        </NFormItem>
        <NFormItem label="标签">
          <NInput v-model:value="newTemplate.tags" />
        </NFormItem>
        <NFormItem label="描述">
          <NInput v-model:value="newTemplate.description" type="textarea" :rows="2" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showCreateTemplate = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitTemplate">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 创建快照 -->
    <NModal v-model:show="showCreateSnapshot" preset="card" title="创建版本快照" style="width: 480px">
      <NForm :model="newSnapshot" label-placement="left" label-width="100">
        <NFormItem label="变更说明" required>
          <NInput v-model:value="newSnapshot.changeNote" type="textarea" :rows="3" placeholder="如: 优化电机型号 / 调整螺栓规格 ..." />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showCreateSnapshot = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitSnapshot">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 新增替代件 -->
    <NModal v-model:show="showAddSubstitute" preset="card" title="新增替代件" style="width: 480px">
      <NForm :model="newSubstitute" label-placement="left" label-width="100">
        <NFormItem label="物料 ID" required>
          <NInput v-model:value="newSubstitute.materialId" placeholder="物料 UUID" />
        </NFormItem>
        <NFormItem label="优先级">
          <NInputNumber v-model:value="newSubstitute.priority" :min="0" :max="100" />
        </NFormItem>
        <NFormItem label="替换比例">
          <NInputNumber v-model:value="newSubstitute.ratio" :min="0" :max="1" :step="0.1" />
        </NFormItem>
        <NFormItem label="备注">
          <NInput v-model:value="newSubstitute.remark" type="textarea" :rows="2" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showAddSubstitute = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitAddSubstitute">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 智能推荐 -->
    <NModal v-model:show="showSuggest" preset="card" title="智能推荐替代件" :style="{ width: modalWidth('wide') }">
      <NSpace vertical>
        <NSpace align="center">
          <NText>物料：</NText>
          <NText code>{{ subSelectedMaterial }}</NText>
          <NText>需求量：</NText>
          <NInputNumber v-model:value="suggestQty" :min="0" size="small" style="width: 120px" />
          <NButton size="small" type="primary" :loading="suggestLoading" @click="runSuggestSubstitutes">重新推荐</NButton>
        </NSpace>
        <NDataTable
          v-if="subRecommendList.length"
          :columns="suggestColumns"
          :data="subRecommendList"
          size="small"
          :row-key="(row: any) => row.material_id"
          :row-props="getSuggestRowProps"
          striped
        />
        <NEmpty v-else description="暂无推荐" size="small" />
      </NSpace>
    </NModal>

    <!-- 导入 Excel -->
    <NModal v-model:show="showImport" preset="card" title="导入 BOM 物料 (Excel/CSV)" style="width: 540px">
      <NSpace vertical>
        <NSelect v-model:value="ioBomId" :options="bomOptions" placeholder="选择目标 BOM" filterable />
        <NUpload :custom-request="uploadBOMFile" accept=".xlsx,.xls,.csv" :show-file-list="true">
          <NUploadDragger>
            <div style="padding: 16px; text-align: center">
              <p>点击或拖拽文件到此处</p>
              <p style="font-size: 12px; color: #999">支持 .xlsx / .xls / .csv</p>
            </div>
          </NUploadDragger>
        </NUpload>
        <NText depth="3" style="font-size: 12px">表头建议: material_id, quantity, unit, position_no, is_key_part</NText>
      </NSpace>
    </NModal>

    <!-- 新建继承 -->
    <NModal v-model:show="showCreateInheritance" preset="card" title="新建继承关系" :style="{ width: modalWidth('narrow') }">
      <NForm :model="newInheritance" label-placement="left" label-width="100">
        <NFormItem label="父 BOM" required>
          <NSelect v-model:value="newInheritance.parentBomId" :options="bomOptions" filterable />
        </NFormItem>
        <NFormItem label="子 BOM" required>
          <NSelect v-model:value="newInheritance.childBomId" :options="bomOptions" filterable />
        </NFormItem>
        <NFormItem label="继承类型">
          <NInput v-model:value="newInheritance.inheritType" placeholder="如: full / partial" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showCreateInheritance = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitInheritance">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 新建组装 -->
    <NModal v-model:show="showCreateAssembly" preset="card" title="新建组装关系" style="width: 480px">
      <NForm :model="newAssembly" label-placement="left" label-width="100">
        <NFormItem label="组装 BOM" required>
          <NSelect v-model:value="newAssembly.assemblyBomId" :options="bomOptions" filterable />
        </NFormItem>
        <NFormItem label="组件 BOM" required>
          <NSelect v-model:value="newAssembly.componentBomId" :options="bomOptions" filterable />
        </NFormItem>
        <NFormItem label="数量">
          <NInputNumber v-model:value="newAssembly.quantity" :min="0" :precision="3" />
        </NFormItem>
        <NFormItem label="排序">
          <NInputNumber v-model:value="newAssembly.sortOrder" :min="0" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showCreateAssembly = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitAssembly">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 新建覆盖 -->
    <NModal v-model:show="showCreateOverride" preset="card" title="新建覆盖关系" style="width: 480px">
      <NForm :model="newOverride" label-placement="left" label-width="100">
        <NFormItem label="子 BOM" required>
          <NSelect v-model:value="newOverride.childBomId" :options="bomOptions" filterable />
        </NFormItem>
        <NFormItem label="父物料 ID" required>
          <NInput v-model:value="newOverride.parentItemId" />
        </NFormItem>
        <NFormItem label="覆盖类型">
          <NInput v-model:value="newOverride.overrideType" placeholder="如: replace / quantity / price" />
        </NFormItem>
        <NFormItem label="新物料 ID">
          <NInput v-model:value="newOverride.newMaterialId" />
        </NFormItem>
        <NFormItem label="新数量">
          <NInputNumber v-model:value="newOverride.newQuantity" :min="0" :precision="3" />
        </NFormItem>
        <NFormItem label="新单价">
          <NInputNumber v-model:value="newOverride.newUnitPrice" :min="0" :precision="2" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showCreateOverride = false">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitOverride">创建</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- ============ 悬浮信息卡 ============ -->
    <HoverInfoCard
      :visible="bomCardVisible && !!bomHovered"
      :style="bomCardStyle"
      class="bom-v2-list-hover"
      @mouseenter="bomCardEnter"
      @mouseleave="bomCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">{{ bomHovered?.bom_no }}</span>
        <NTag size="small" :type="scopeTagType(bomHovered?.bom_scope)" :bordered="false">
          {{ scopeLabel(bomHovered?.bom_scope) }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="bomHovered">
        <div>
          <dt>版本</dt>
          <dd>{{ bomHovered.version }}</dd>
        </div>
        <div>
          <dt>状态</dt>
          <dd>
            <NTag size="small" :type="bomHovered.status === 'active' ? 'success' : 'default'" :bordered="false">
              {{ bomHovered.status }}
            </NTag>
          </dd>
        </div>
        <div>
          <dt>是否激活</dt>
          <dd>{{ bomHovered.is_active ? '✓ 是' : '— 否' }}</dd>
        </div>
        <div v-if="bomHovered.product_id">
          <dt>产品ID</dt>
          <dd class="hover-info-card__code">{{ bomHovered.product_id }}</dd>
        </div>
        <div v-if="bomHovered.project_id">
          <dt>项目ID</dt>
          <dd class="hover-info-card__code">{{ bomHovered.project_id }}</dd>
        </div>
        <div v-if="bomHovered.batch_id">
          <dt>批次ID</dt>
          <dd class="hover-info-card__code">{{ bomHovered.batch_id }}</dd>
        </div>
        <div class="hover-info-card__full" v-if="bomHovered.remark">
          <dt>备注</dt>
          <dd>{{ bomHovered.remark }}</dd>
        </div>
        <div>
          <dt>创建时间</dt>
          <dd>{{ bomHovered.created_at }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="issueCardVisible && !!issueHovered"
      :style="issueCardStyle"
      class="bom-v2-issue-hover"
      @mouseenter="issueCardEnter"
      @mouseleave="issueCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">{{ issueHovered?.code }}</span>
        <NTag size="small" :type="issueHovered?.severity === 'error' ? 'error' : issueHovered?.severity === 'warning' ? 'warning' : 'info'" :bordered="false">
          {{ issueHovered?.severity }}
        </NTag>
      </template>
      <div class="hover-info-card__remark">{{ issueHovered?.message }}</div>
      <div class="hover-info-card__grid" v-if="issueHovered">
        <div>
          <dt>实体ID</dt>
          <dd class="hover-info-card__code">{{ issueHovered.entity_id }}</dd>
        </div>
        <div v-if="issueHovered.field">
          <dt>字段</dt>
          <dd>{{ issueHovered.field }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="optimCardVisible && !!optimHovered"
      :style="optimCardStyle"
      class="bom-v2-optim-hover"
      @mouseenter="optimCardEnter"
      @mouseleave="optimCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">{{ optimHovered?.type }}</span>
        <NTag size="small" :type="optimHovered?.severity === 'high' ? 'error' : optimHovered?.severity === 'medium' ? 'warning' : 'default'" :bordered="false">
          {{ optimHovered?.severity }}
        </NTag>
      </template>
      <div class="hover-info-card__remark">{{ optimHovered?.title }}</div>
      <div class="hover-info-card__grid" v-if="optimHovered">
        <div class="hover-info-card__full">
          <dt>影响</dt>
          <dd>{{ optimHovered.impact }}</dd>
        </div>
        <div v-if="optimHovered.est_savings">
          <dt>预估节省</dt>
          <dd>¥{{ optimHovered.est_savings.toFixed(2) }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="syncCardVisible && !!syncHovered"
      :style="syncCardStyle"
      class="bom-v2-sync-hover"
      @mouseenter="syncCardEnter"
      @mouseleave="syncCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">同步规则</span>
        <NTag size="small" :type="syncHovered?.is_active ? 'success' : 'default'" :bordered="false">
          {{ syncHovered?.is_active ? '启用' : '禁用' }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="syncHovered">
        <div>
          <dt>源 BOM</dt>
          <dd class="hover-info-card__code">{{ syncHovered.source_bom_id }}</dd>
        </div>
        <div>
          <dt>目标 BOM</dt>
          <dd class="hover-info-card__code">{{ syncHovered.target_bom_id }}</dd>
        </div>
        <div>
          <dt>方向</dt>
          <dd>{{ syncHovered.sync_direction }}</dd>
        </div>
        <div>
          <dt>策略</dt>
          <dd>{{ syncHovered.sync_strategy }}</dd>
        </div>
        <div>
          <dt>冲突解决</dt>
          <dd>{{ syncHovered.conflict_rule }}</dd>
        </div>
        <div v-if="syncHovered.last_sync_at">
          <dt>最近同步</dt>
          <dd>{{ syncHovered.last_sync_at }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="notifCardVisible && !!notifHovered"
      :style="notifCardStyle"
      class="bom-v2-notif-hover"
      @mouseenter="notifCardEnter"
      @mouseleave="notifCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">{{ notifHovered?.change_type }}</span>
        <NTag size="small" :type="notifHovered?.severity === 'critical' ? 'error' : notifHovered?.severity === 'warning' ? 'warning' : 'info'" :bordered="false">
          {{ notifHovered?.severity }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="notifHovered">
        <div>
          <dt>BOM</dt>
          <dd class="hover-info-card__code">{{ notifHovered.bom_id }}</dd>
        </div>
        <div>
          <dt>层级</dt>
          <dd>{{ notifHovered.bom_scope }}</dd>
        </div>
        <div>
          <dt>状态</dt>
          <dd>
            <NTag size="small" :type="notifHovered.status === 'pending' ? 'warning' : 'success'" :bordered="false">
              {{ notifHovered.status }}
            </NTag>
          </dd>
        </div>
        <div>
          <dt>创建时间</dt>
          <dd>{{ notifHovered.created_at }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="templateCardVisible && !!templateHovered"
      :style="templateCardStyle"
      class="bom-v2-template-hover"
      @mouseenter="templateCardEnter"
      @mouseleave="templateCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">{{ templateHovered?.name }}</span>
        <NTag size="small" :bordered="false">{{ templateHovered?.version }}</NTag>
      </template>
      <div class="hover-info-card__grid" v-if="templateHovered">
        <div>
          <dt>编码</dt>
          <dd class="hover-info-card__code">{{ templateHovered.code }}</dd>
        </div>
        <div>
          <dt>行业</dt>
          <dd>{{ templateHovered.industry_type }}</dd>
        </div>
        <div>
          <dt>层级</dt>
          <dd>{{ templateHovered.scope }}</dd>
        </div>
        <div>
          <dt>使用次数</dt>
          <dd>{{ templateHovered.usage_count }}</dd>
        </div>
        <div class="hover-info-card__full" v-if="templateHovered.tags">
          <dt>标签</dt>
          <dd>{{ templateHovered.tags }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="versionCardVisible && !!versionHovered"
      :style="versionCardStyle"
      class="bom-v2-version-hover"
      @mouseenter="versionCardEnter"
      @mouseleave="versionCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">版本 {{ versionHovered?.version }}</span>
      </template>
      <div class="hover-info-card__remark" v-if="versionHovered?.change_note">{{ versionHovered.change_note }}</div>
      <div class="hover-info-card__grid" v-if="versionHovered">
        <div v-if="versionHovered.change_summary">
          <dt>变更摘要</dt>
          <dd>+{{ versionHovered.change_summary.added }} ~{{ versionHovered.change_summary.updated }} -{{ versionHovered.change_summary.removed }}</dd>
        </div>
        <div>
          <dt>创建人</dt>
          <dd>{{ versionHovered.changed_by_name }}</dd>
        </div>
        <div>
          <dt>创建时间</dt>
          <dd>{{ versionHovered.created_at }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="subItemCardVisible && !!subItemHovered"
      :style="subItemCardStyle"
      class="bom-v2-subitem-hover"
      @mouseenter="subItemCardEnter"
      @mouseleave="subItemCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">物料信息</span>
      </template>
      <div class="hover-info-card__grid" v-if="subItemHovered">
        <div class="hover-info-card__full">
          <dt>物料 ID</dt>
          <dd class="hover-info-card__code">{{ subItemHovered.material_id }}</dd>
        </div>
        <div>
          <dt>数量</dt>
          <dd>{{ subItemHovered.quantity }} {{ subItemHovered.unit }}</dd>
        </div>
        <div>
          <dt>位置</dt>
          <dd>{{ subItemHovered.position_no || '—' }}</dd>
        </div>
        <div>
          <dt>关键件</dt>
          <dd>{{ subItemHovered.is_key_part ? '✓ 是' : '— 否' }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="suggestCardVisible && !!suggestHovered"
      :style="suggestCardStyle"
      class="bom-v2-suggest-hover"
      @mouseenter="suggestCardEnter"
      @mouseleave="suggestCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">{{ suggestHovered?.material_name }}</span>
        <NTag size="small" :type="(suggestHovered?.match_score ?? 0) >= 70 ? 'success' : (suggestHovered?.match_score ?? 0) >= 40 ? 'warning' : 'info'" :bordered="false">
          匹配度 {{ (suggestHovered?.match_score ?? 0).toFixed(0) }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="suggestHovered">
        <div>
          <dt>物料编码</dt>
          <dd class="hover-info-card__code">{{ suggestHovered.material_code }}</dd>
        </div>
        <div>
          <dt>单价</dt>
          <dd>¥{{ (suggestHovered.unit_price ?? 0).toFixed(2) }}</dd>
        </div>
        <div>
          <dt>可用库存</dt>
          <dd>{{ (suggestHovered.available_stock ?? 0).toFixed(0) }}</dd>
        </div>
        <div v-if="suggestHovered.spec">
          <dt>规格</dt>
          <dd>{{ suggestHovered.spec }}</dd>
        </div>
        <div class="hover-info-card__full" v-if="suggestHovered.reason">
          <dt>推荐原因</dt>
          <dd>{{ suggestHovered.reason }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="relInhCardVisible && !!relInhHovered"
      :style="relInhCardStyle"
      class="bom-v2-relinh-hover"
      @mouseenter="relInhCardEnter"
      @mouseleave="relInhCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">继承关系</span>
        <NTag size="small" :bordered="false">{{ relInhHovered?.inherit_type }}</NTag>
      </template>
      <div class="hover-info-card__grid" v-if="relInhHovered">
        <div class="hover-info-card__full">
          <dt>父 BOM</dt>
          <dd class="hover-info-card__code">{{ relInhHovered.parent_bom_id }}</dd>
        </div>
        <div class="hover-info-card__full">
          <dt>子 BOM</dt>
          <dd class="hover-info-card__code">{{ relInhHovered.child_bom_id }}</dd>
        </div>
        <div>
          <dt>创建时间</dt>
          <dd>{{ relInhHovered.created_at }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="relAsmCardVisible && !!relAsmHovered"
      :style="relAsmCardStyle"
      class="bom-v2-relasm-hover"
      @mouseenter="relAsmCardEnter"
      @mouseleave="relAsmCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">组装关系</span>
      </template>
      <div class="hover-info-card__grid" v-if="relAsmHovered">
        <div class="hover-info-card__full">
          <dt>组装 BOM</dt>
          <dd class="hover-info-card__code">{{ relAsmHovered.assembly_bom_id }}</dd>
        </div>
        <div class="hover-info-card__full">
          <dt>组件 BOM</dt>
          <dd class="hover-info-card__code">{{ relAsmHovered.component_bom_id }}</dd>
        </div>
        <div>
          <dt>数量</dt>
          <dd>{{ relAsmHovered.quantity }}</dd>
        </div>
        <div>
          <dt>排序</dt>
          <dd>{{ relAsmHovered.sort_order }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="relOvrCardVisible && !!relOvrHovered"
      :style="relOvrCardStyle"
      class="bom-v2-relover-hover"
      @mouseenter="relOvrCardEnter"
      @mouseleave="relOvrCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">覆盖关系</span>
        <NTag size="small" :bordered="false">{{ relOvrHovered?.override_type }}</NTag>
      </template>
      <div class="hover-info-card__grid" v-if="relOvrHovered">
        <div class="hover-info-card__full">
          <dt>子 BOM</dt>
          <dd class="hover-info-card__code">{{ relOvrHovered.child_bom_id }}</dd>
        </div>
        <div>
          <dt>父物料</dt>
          <dd class="hover-info-card__code">{{ relOvrHovered.parent_item_id }}</dd>
        </div>
        <div v-if="relOvrHovered.new_material_id">
          <dt>新物料</dt>
          <dd class="hover-info-card__code">{{ relOvrHovered.new_material_id }}</dd>
        </div>
        <div v-if="relOvrHovered.new_quantity !== undefined">
          <dt>新数量</dt>
          <dd>{{ relOvrHovered.new_quantity }}</dd>
        </div>
        <div v-if="relOvrHovered.new_unit_price !== undefined">
          <dt>新单价</dt>
          <dd>¥{{ (relOvrHovered.new_unit_price ?? 0).toFixed(2) }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="diffAddedCardVisible && !!diffAddedHovered"
      :style="diffAddedCardStyle"
      class="bom-v2-diffadded-hover"
      @mouseenter="diffAddedCardEnter"
      @mouseleave="diffAddedCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">新增物料</span>
        <NTag size="small" type="success" :bordered="false">+ 新增</NTag>
      </template>
      <div class="hover-info-card__grid" v-if="diffAddedHovered">
        <div class="hover-info-card__full">
          <dt>物料 ID</dt>
          <dd class="hover-info-card__code">{{ diffAddedHovered.material_id || diffAddedHovered.id }}</dd>
        </div>
        <div v-if="diffAddedHovered.material_code">
          <dt>编码</dt>
          <dd>{{ diffAddedHovered.material_code }}</dd>
        </div>
        <div v-if="diffAddedHovered.material_name">
          <dt>名称</dt>
          <dd>{{ diffAddedHovered.material_name }}</dd>
        </div>
        <div>
          <dt>数量</dt>
          <dd>{{ diffAddedHovered.quantity }} {{ diffAddedHovered.unit }}</dd>
        </div>
        <div v-if="diffAddedHovered.unit_price !== undefined">
          <dt>单价</dt>
          <dd>¥{{ (diffAddedHovered.unit_price ?? 0).toFixed(2) }}</dd>
        </div>
        <div v-if="diffAddedHovered.position_no">
          <dt>位置</dt>
          <dd>{{ diffAddedHovered.position_no }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="diffUpdatedCardVisible && !!diffUpdatedHovered"
      :style="diffUpdatedCardStyle"
      class="bom-v2-diffupdated-hover"
      @mouseenter="diffUpdatedCardEnter"
      @mouseleave="diffUpdatedCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">变更物料</span>
        <NTag size="small" type="warning" :bordered="false">~ 修改</NTag>
      </template>
      <div class="hover-info-card__grid" v-if="diffUpdatedHovered">
        <div class="hover-info-card__full">
          <dt>物料 ID</dt>
          <dd class="hover-info-card__code">{{ diffUpdatedHovered.material_id }}</dd>
        </div>
        <div v-if="diffUpdatedHovered.changed_fields">
          <dt>变更字段</dt>
          <dd>{{ (diffUpdatedHovered.changed_fields || []).join(', ') }}</dd>
        </div>
        <div v-if="diffUpdatedHovered.before?.quantity !== undefined">
          <dt>原数量</dt>
          <dd style="color: var(--error-color, #cf1322)">{{ diffUpdatedHovered.before.quantity }}</dd>
        </div>
        <div v-if="diffUpdatedHovered.after?.quantity !== undefined">
          <dt>新数量</dt>
          <dd style="color: var(--success-color, #00b42a)">{{ diffUpdatedHovered.after.quantity }}</dd>
        </div>
        <div v-if="diffUpdatedHovered.before?.unit_price !== undefined">
          <dt>原单价</dt>
          <dd style="color: var(--error-color, #cf1322)">¥{{ (diffUpdatedHovered.before.unit_price ?? 0).toFixed(2) }}</dd>
        </div>
        <div v-if="diffUpdatedHovered.after?.unit_price !== undefined">
          <dt>新单价</dt>
          <dd style="color: var(--success-color, #00b42a)">¥{{ (diffUpdatedHovered.after.unit_price ?? 0).toFixed(2) }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="diffRemovedCardVisible && !!diffRemovedHovered"
      :style="diffRemovedCardStyle"
      class="bom-v2-diffremoved-hover"
      @mouseenter="diffRemovedCardEnter"
      @mouseleave="diffRemovedCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">删除物料</span>
        <NTag size="small" type="error" :bordered="false">- 删除</NTag>
      </template>
      <div class="hover-info-card__grid" v-if="diffRemovedHovered">
        <div class="hover-info-card__full">
          <dt>物料 ID</dt>
          <dd class="hover-info-card__code">{{ diffRemovedHovered.material_id || diffRemovedHovered.id }}</dd>
        </div>
        <div v-if="diffRemovedHovered.material_code">
          <dt>编码</dt>
          <dd>{{ diffRemovedHovered.material_code }}</dd>
        </div>
        <div v-if="diffRemovedHovered.material_name">
          <dt>名称</dt>
          <dd>{{ diffRemovedHovered.material_name }}</dd>
        </div>
        <div>
          <dt>数量</dt>
          <dd>{{ diffRemovedHovered.quantity }} {{ diffRemovedHovered.unit }}</dd>
        </div>
        <div v-if="diffRemovedHovered.unit_price !== undefined">
          <dt>单价</dt>
          <dd>¥{{ (diffRemovedHovered.unit_price ?? 0).toFixed(2) }}</dd>
        </div>
        <div v-if="diffRemovedHovered.position_no">
          <dt>位置</dt>
          <dd>{{ diffRemovedHovered.position_no }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, h, onMounted, reactive } from 'vue'
import {
  NTag, NButton, NDataTable, NInput, NInputNumber, NSelect, NMenu, NRadioGroup, NRadioButton,
  NModal, NForm, NFormItem, NSwitch, NSpace, NEmpty, NText, NCard, NTabs, NTabPane, NPopconfirm, NUpload, NUploadDragger, useMessage
} from 'naive-ui'
import type { DataTableColumns, UploadCustomRequestOptions } from 'naive-ui'
import {
  listProductBOMs as _listProductBOMs, listProjectBOMs, createProjectBOM, createBatchBOM,
  batchCreateBOMItems, batchUpdateBOMItems, batchDeleteBOMItems,
  validateBOM, checkConsistency, suggestBOMOptimizations,
  listSyncRules, createSyncRule, executeSyncRule,
  listNotifications, acknowledgeNotification,
  listConfigTemplates, createConfigTemplate,
  listBOMVersions, createBOMSnapshot, compareBOMVersions, rollbackBOMVersion,
  listItemSubstitutes, addItemSubstitute, removeItemSubstitute, suggestSubstitutes,
  getBOMOptimizations,
  listBOMRelations,
  importBOMExcel, exportBOMExcelURL,
  type BOMLevelBOM, type ValidationResult, type OptimizationSuggestion,
  type BOMVersionInfo, type VersionDiff, type BOMItemSubstitute, type SubstituteSuggestion,
  type OptimizationSuggestionV31
} from '@/api/bomV2'
import { listProducts } from '@/api/production'
import { createDataColumn } from '@/composables/useTableConfig'
import { useSelectLabel } from '@/composables/useSafeLabel'
import { useResponsiveContainer } from '@/composables/useResponsiveContainer'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

const message = useMessage()
const activeMenu = ref('list')

// 统计
const stats = reactive({ project: 0, batch: 0, product: 0, notifications: 0 })
const scopeFilter = ref('all')
const searchKeyword = ref('')
const allBOMs = ref<BOMLevelBOM[]>([])
const loading = ref(false)
const pagination = { pageSize: 20 }

// 业务数据
const products = ref<{ id: string; name: string }[]>([])
const projects = ref<{ id: string; name: string }[]>([])
const batches = ref<{ id: string; name: string }[]>([])

const productOptions = computed(() => products.value.map(p => ({ label: `${p.name} (${p.id})`, value: p.id })))
const projectOptions = computed(() => projects.value.map(p => ({ label: `${p.name} (${p.id})`, value: p.id })))
const batchOptions = computed(() => batches.value.map(p => ({ label: `${p.name} (${p.id})`, value: p.id })))
const bomOptions = computed(() => allBOMs.value.map(b => ({ label: `[${scopeLabel(b.bom_scope)}] ${b.bom_no} v${b.version}`, value: b.id })))

// 公共 NSelect label 渲染：单行 ellipsis + title 兜底
const renderSelectLabel = useSelectLabel()

// 公共 Modal 宽度：响应式（移动端 96% / 桌面 standard 520px）
const { modalWidth } = useResponsiveContainer()

// ============ 悬浮信息卡 ============
const {
  hoveredItem: bomHovered,
  cardStyle: bomCardStyle,
  isVisible: bomCardVisible,
  getRowProps: getBomRowProps,
  handleCardEnter: bomCardEnter,
  handleCardLeave: bomCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-list-hover' })

const {
  hoveredItem: issueHovered,
  cardStyle: issueCardStyle,
  isVisible: issueCardVisible,
  getRowProps: getIssueRowProps,
  handleCardEnter: issueCardEnter,
  handleCardLeave: issueCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-issue-hover' })

const {
  hoveredItem: optimHovered,
  cardStyle: optimCardStyle,
  isVisible: optimCardVisible,
  getRowProps: getOptimRowProps,
  handleCardEnter: optimCardEnter,
  handleCardLeave: optimCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-optim-hover' })

const {
  hoveredItem: syncHovered,
  cardStyle: syncCardStyle,
  isVisible: syncCardVisible,
  getRowProps: getSyncRowProps,
  handleCardEnter: syncCardEnter,
  handleCardLeave: syncCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-sync-hover' })

const {
  hoveredItem: notifHovered,
  cardStyle: notifCardStyle,
  isVisible: notifCardVisible,
  getRowProps: getNotifRowProps,
  handleCardEnter: notifCardEnter,
  handleCardLeave: notifCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-notif-hover' })

const {
  hoveredItem: templateHovered,
  cardStyle: templateCardStyle,
  isVisible: templateCardVisible,
  getRowProps: getTemplateRowProps,
  handleCardEnter: templateCardEnter,
  handleCardLeave: templateCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-template-hover' })

const {
  hoveredItem: versionHovered,
  cardStyle: versionCardStyle,
  isVisible: versionCardVisible,
  getRowProps: getVersionRowProps,
  handleCardEnter: versionCardEnter,
  handleCardLeave: versionCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-version-hover' })

const {
  hoveredItem: subItemHovered,
  cardStyle: subItemCardStyle,
  isVisible: subItemCardVisible,
  getRowProps: getSubItemRowProps,
  handleCardEnter: subItemCardEnter,
  handleCardLeave: subItemCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-subitem-hover' })

const {
  hoveredItem: suggestHovered,
  cardStyle: suggestCardStyle,
  isVisible: suggestCardVisible,
  getRowProps: getSuggestRowProps,
  handleCardEnter: suggestCardEnter,
  handleCardLeave: suggestCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-suggest-hover' })

const {
  hoveredItem: relInhHovered,
  cardStyle: relInhCardStyle,
  isVisible: relInhCardVisible,
  getRowProps: getRelInhRowProps,
  handleCardEnter: relInhCardEnter,
  handleCardLeave: relInhCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-relinh-hover' })

const {
  hoveredItem: relAsmHovered,
  cardStyle: relAsmCardStyle,
  isVisible: relAsmCardVisible,
  getRowProps: getRelAsmRowProps,
  handleCardEnter: relAsmCardEnter,
  handleCardLeave: relAsmCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-relasm-hover' })

const {
  hoveredItem: relOvrHovered,
  cardStyle: relOvrCardStyle,
  isVisible: relOvrCardVisible,
  getRowProps: getRelOvrRowProps,
  handleCardEnter: relOvrCardEnter,
  handleCardLeave: relOvrCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-relover-hover' })

const {
  hoveredItem: diffAddedHovered,
  cardStyle: diffAddedCardStyle,
  isVisible: diffAddedCardVisible,
  getRowProps: getDiffAddedRowProps,
  handleCardEnter: diffAddedCardEnter,
  handleCardLeave: diffAddedCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-diffadded-hover' })

const {
  hoveredItem: diffUpdatedHovered,
  cardStyle: diffUpdatedCardStyle,
  isVisible: diffUpdatedCardVisible,
  getRowProps: getDiffUpdatedRowProps,
  handleCardEnter: diffUpdatedCardEnter,
  handleCardLeave: diffUpdatedCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-diffupdated-hover' })

const {
  hoveredItem: diffRemovedHovered,
  cardStyle: diffRemovedCardStyle,
  isVisible: diffRemovedCardVisible,
  getRowProps: getDiffRemovedRowProps,
  handleCardEnter: diffRemovedCardEnter,
  handleCardLeave: diffRemovedCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-v2-diffremoved-hover' })

function scopeLabel(scope: string) {
  if (scope === 'project') return '项目'
  if (scope === 'batch') return '批次'
  if (scope === 'product') return '产品'
  return scope
}

// 过滤
const filteredBOMs = computed(() => {
  let arr = allBOMs.value
  if (scopeFilter.value !== 'all') {
    arr = arr.filter(b => b.bom_scope === scopeFilter.value)
  }
  if (searchKeyword.value) {
    const k = searchKeyword.value.toLowerCase()
    arr = arr.filter(b => (b.bom_no || '').toLowerCase().includes(k) || (b.remark || '').toLowerCase().includes(k))
  }
  return arr
})

// 菜单
const menuOptions = [
  { label: '三级 BOM 列表', key: 'list' },
  { label: '批量操作', key: 'batch' },
  { label: '校验中心', key: 'validate' },
  { label: '版本控制', key: 'version' },
  { label: '替代件', key: 'substitute' },
  { label: '优化建议', key: 'optimize' },
  { label: '同步引擎', key: 'sync' },
  { label: '变更通知', key: 'notifications' },
  { label: '组态模板', key: 'config' },
  { label: 'BOM关系', key: 'relations' },
]
function onMenuChange(key: string) {
  activeMenu.value = key
}

// BOM 列表列
const bomColumns = computed<DataTableColumns<BOMLevelBOM>>(() => [
  createDataColumn<BOMLevelBOM>('bom_no', 'BOM 编号', { width: 160, fixed: 'left' }),
  createDataColumn<BOMLevelBOM>('bom_scope', '层级', {
    width: 90,
    render: (r) => h(NTag, { size: 'small', type: scopeTagType(r.bom_scope), bordered: false }, () => scopeLabel(r.bom_scope)),
  }),
  createDataColumn<BOMLevelBOM>('version', '版本', { width: 80 }),
  createDataColumn<BOMLevelBOM>('status', '状态', {
    width: 90,
    render: (r) => h(NTag, { size: 'small', type: r.status === 'active' ? 'success' : 'default', bordered: false }, () => r.status),
  }),
  createDataColumn<BOMLevelBOM>('is_active', '是否激活', { width: 80, render: (r) => r.is_active ? '✓' : '—' }),
  createDataColumn<BOMLevelBOM>('product_id', '产品ID', { width: 110 }),
  createDataColumn<BOMLevelBOM>('project_id', '项目ID', { width: 110 }),
  createDataColumn<BOMLevelBOM>('batch_id', '批次ID', { width: 110 }),
  createDataColumn<BOMLevelBOM>('remark', '备注', { minWidth: 160 }),
  createDataColumn<BOMLevelBOM>('created_at', '创建时间', { width: 170 }),
])
function scopeTagType(s: string) {
  if (s === 'project') return 'info' as const
  if (s === 'batch') return 'warning' as const
  if (s === 'product') return 'success' as const
  return 'default' as const
}

// 加载
async function loadAllBOMs() {
  loading.value = true
  try {
    const result: any[] = []
    if (projects.value.length) {
      for (const p of projects.value) {
        try {
          const res = await listProjectBOMs(p.id)
          if (res) result.push(...res)
        } catch {}
      }
    }
    allBOMs.value = result
    stats.project = result.filter(b => b.bom_scope === 'project').length
    stats.batch = result.filter(b => b.bom_scope === 'batch').length
    stats.product = result.filter(b => b.bom_scope === 'product').length
  } finally {
    loading.value = false
  }
}

async function loadProducts() {
  try {
    const res: any = await listProducts({ page: 1, page_size: 200 })
    const items = Array.isArray(res) ? res : (res?.items || [])
    products.value = items.map((p: any) => ({ id: p.id, name: p.name }))
  } catch (e) {
    console.error('加载产品失败', e)
  }
}

// 新建 BOM
const showCreateModal = ref(false)
const creating = ref(false)
const newBom = reactive({ scope: 'product' as 'project' | 'batch' | 'product', targetId: '', parentBomId: '', bomNo: '', version: '1.0', remark: '' })
const scopeOptions = [
  { label: '项目级 BOM', value: 'project' },
  { label: '批次级 BOM', value: 'batch' },
  { label: '产品级 BOM', value: 'product' },
]

async function createNewBom() {
  if (!newBom.targetId || !newBom.bomNo || !newBom.version) {
    message.warning('请填写完整')
    return
  }
  creating.value = true
  try {
    if (newBom.scope === 'project') {
      await createProjectBOM(newBom.targetId, { bom_no: newBom.bomNo, version: newBom.version, remark: newBom.remark })
    } else if (newBom.scope === 'batch') {
      await createBatchBOM(newBom.targetId, { parent_bom_id: newBom.parentBomId, bom_no: newBom.bomNo, version: newBom.version, remark: newBom.remark })
    }
    message.success('创建成功')
    showCreateModal.value = false
    await loadAllBOMs()
  } catch (e: any) {
    message.error('创建失败: ' + (e?.message || '未知错误'))
  } finally {
    creating.value = false
  }
}

// ============ 批量操作 ============
const batchBomId = ref<string | null>(null)
const batchItems = ref<any[]>([])
const batchSaving = ref(false)
const selectedItemIds = ref<string[]>([])
const batchPagination = { pageSize: 100, showSizePicker: true, pageSizes: [50, 100, 200, 500], showQuickJumper: true }

const batchColumns: DataTableColumns<any> = [
  { type: 'selection', width: 40 },
  { title: '物料ID', key: 'material_id', width: 130, render: (row) => h(NInput, { size: 'tiny', value: row.material_id, onUpdateValue: (v) => row.material_id = v }) },
  { title: '数量', key: 'quantity', width: 90, render: (row) => h(NInputNumber, { size: 'tiny', value: row.quantity, onUpdateValue: (v) => row.quantity = v, min: 0, precision: 3 }) },
  { title: '单位', key: 'unit', width: 70, render: (row) => h(NInput, { size: 'tiny', value: row.unit, onUpdateValue: (v) => row.unit = v }) },
  { title: '位置', key: 'position_no', width: 80, render: (row) => h(NInput, { size: 'tiny', value: row.position_no, onUpdateValue: (v) => row.position_no = v }) },
  { title: '关键件', key: 'is_key_part', width: 70, render: (row) => h(NSwitch, { size: 'small', value: row.is_key_part, onUpdateValue: (v) => row.is_key_part = v }) },
  { title: '单价', key: 'unit_price', width: 90, render: (row) => h(NInputNumber, { size: 'tiny', value: row.unit_price, onUpdateValue: (v) => row.unit_price = v, min: 0, precision: 2 }) },
  { title: '操作', key: 'action', width: 60, render: (_r, idx) => h(NButton, { size: 'tiny', type: 'error', text: true, onClick: () => batchItems.value.splice(idx, 1) }, () => '删除') },
]

function addEmptyItem() {
  batchItems.value.push({ _rowId: 'tmp-' + Date.now() + '-' + Math.random(), material_id: '', quantity: 1, unit: 'pcs', position_no: '', is_key_part: false, unit_price: 0 })
}

async function loadCurrentItems() {
  if (!batchBomId.value) return
  // 通过 batch API 获取不到现有物料，先用模板逻辑加载（生产中可改为专门的 list API）
  message.info('批量操作：开始编辑物料（暂为本地草稿）')
  batchItems.value = []
}

async function saveBatch() {
  if (!batchBomId.value) {
    message.warning('请先选择目标 BOM')
    return
  }
  batchSaving.value = true
  try {
    const res: any = await batchCreateBOMItems(batchBomId.value, batchItems.value.map(it => ({
      material_id: it.material_id,
      quantity: it.quantity,
      unit: it.unit,
      position_no: it.position_no,
      is_key_part: it.is_key_part,
    })))
    message.success(`批量创建成功: ${res?.success_count}/${res?.total_count}`)
    await loadAllBOMs()
  } catch (e: any) {
    message.error('批量创建失败: ' + (e?.message || '未知错误'))
  } finally {
    batchSaving.value = false
  }
}

async function deleteSelectedItems() {
  if (selectedItemIds.value.length === 0) return
  try {
    const res: any = await batchDeleteBOMItems(selectedItemIds.value)
    message.success(`删除成功: ${res?.success_count}/${res?.total_count}`)
    batchItems.value = batchItems.value.filter(it => !selectedItemIds.value.includes(it._rowId))
    selectedItemIds.value = []
  } catch (e: any) {
    message.error('删除失败')
  }
}

function generateBatch() {
  // 生成 1000 条测试数据
  batchItems.value = Array.from({ length: 1000 }, (_, i) => ({
    _rowId: 'gen-' + i,
    material_id: `MAT-${String(i + 1).padStart(4, '0')}`,
    quantity: 1 + (i % 9),
    unit: 'pcs',
    position_no: `P${i + 1}`,
    is_key_part: i % 17 === 0,
    unit_price: 10 + (i % 100),
  }))
  message.success('已生成 1000 条测试数据（将分 5 批 200 条保存）')
}

function onSelectChange(keys: Array<string | number>) {
  selectedItemIds.value = keys as string[]
}

// ============ 校验 ============
const validateBomId = ref<string | null>(null)
const validating = ref(false)
const validationResult = ref<ValidationResult | null>(null)
const optimizationResult = ref<{ suggestions: OptimizationSuggestion[]; total: number } | null>(null)

const issueColumns: DataTableColumns<any> = [
  { title: '严重度', key: 'severity', width: 90, render: (r) => h(NTag, { size: 'small', type: r.severity === 'error' ? 'error' : r.severity === 'warning' ? 'warning' : 'info', bordered: false }, () => r.severity) },
  { title: '代码', key: 'code', width: 100 },
  { title: '消息', key: 'message' },
  { title: '实体', key: 'entity_id', width: 130 },
  { title: '字段', key: 'field', width: 100 },
]

const optimColumns: DataTableColumns<OptimizationSuggestion> = [
  { title: '类型', key: 'type', width: 130 },
  { title: '级别', key: 'severity', width: 80, render: (r) => h(NTag, { size: 'small', type: r.severity === 'high' ? 'error' : r.severity === 'medium' ? 'warning' : 'default', bordered: false }, () => r.severity) },
  { title: '标题', key: 'title' },
  { title: '影响', key: 'impact', width: 200 },
  { title: '预估节省', key: 'est_savings', width: 110, render: (r) => r.est_savings ? `¥${r.est_savings.toFixed(2)}` : '—' },
]

async function runValidation() {
  if (!validateBomId.value) return
  validating.value = true
  try {
    const res: any = await validateBOM(validateBomId.value)
    validationResult.value = res
    message.success(`校验完成: ${res.summary.error} 错误 / ${res.summary.warning} 警告 / ${res.summary.info} 提示`)
  } catch (e: any) {
    message.error('校验失败')
  } finally {
    validating.value = false
  }
}

async function runConsistency() {
  if (!validateBomId.value) return
  try {
    const res: any = await checkConsistency(validateBomId.value)
    if (res?.issues?.length) {
      message.warning(`发现 ${res.issues.length} 个跨层级一致性问题`)
    } else {
      message.success('跨层级一致性检查通过')
    }
  } catch (e: any) {
    message.error('一致性检查失败')
  }
}

async function loadOptimizations() {
  if (!validateBomId.value) return
  try {
    const res: any = await suggestBOMOptimizations(validateBomId.value)
    optimizationResult.value = res
    message.success(`生成 ${res.total} 条优化建议`)
  } catch (e: any) {
    message.error('加载建议失败')
  }
}

// ============ 同步 ============
const showCreateSyncRule = ref(false)
const syncRules = ref<any[]>([])
const newSyncRule = reactive({ sourceBOMId: null as string | null, targetBOMId: null as string | null, syncDirection: 'downward' as 'upward' | 'downward' | 'bidirectional', syncStrategy: 'incremental' as 'full' | 'incremental' | 'manual', conflictRule: 'source_wins' as 'source_wins' | 'target_wins' | 'manual', autoNotify: true })
const directionOptions = [
  { label: '向下（项目→批次→产品）', value: 'downward' },
  { label: '向上（产品→批次→项目）', value: 'upward' },
  { label: '双向', value: 'bidirectional' },
]
const strategyOptions = [
  { label: '增量同步', value: 'incremental' },
  { label: '全量同步', value: 'full' },
  { label: '手动触发', value: 'manual' },
]
const conflictOptions = [
  { label: '源优先', value: 'source_wins' },
  { label: '目标优先', value: 'target_wins' },
  { label: '人工仲裁', value: 'manual' },
]

const syncRuleColumns: DataTableColumns<any> = [
  { title: '源 BOM', key: 'source_bom_id', width: 200 },
  { title: '目标 BOM', key: 'target_bom_id', width: 200 },
  { title: '方向', key: 'sync_direction', width: 130 },
  { title: '策略', key: 'sync_strategy', width: 110 },
  { title: '冲突解决', key: 'conflict_rule', width: 100 },
  { title: '状态', key: 'is_active', width: 80, render: (r) => r.is_active ? '启用' : '禁用' },
  { title: '最近同步', key: 'last_sync_at', width: 170 },
  {
    title: '操作', key: 'action', width: 100, fixed: 'right',
    render: (r) => h(NButton, { size: 'tiny', type: 'primary', onClick: () => runSync(r.id) }, () => '执行'),
  },
]

async function loadSyncRules() {
  try {
    const res: any = await listSyncRules()
    syncRules.value = res || []
  } catch {}
}

async function submitSyncRule() {
  if (!newSyncRule.sourceBOMId || !newSyncRule.targetBOMId) {
    message.warning('请选择源和目标 BOM')
    return
  }
  creating.value = true
  try {
    await createSyncRule({
      source_bom_id: newSyncRule.sourceBOMId,
      target_bom_id: newSyncRule.targetBOMId,
      sync_direction: newSyncRule.syncDirection,
      sync_strategy: newSyncRule.syncStrategy,
      conflict_rule: newSyncRule.conflictRule,
      auto_notify: newSyncRule.autoNotify,
      is_active: true,
    } as any)
    message.success('创建成功')
    showCreateSyncRule.value = false
    await loadSyncRules()
  } catch (e: any) {
    message.error('创建失败')
  } finally {
    creating.value = false
  }
}

async function runSync(ruleId: string) {
  try {
    const res: any = await executeSyncRule(ruleId)
    message.success(`同步完成: 新增 ${res.added_items?.length || 0}, 更新 ${res.updated_items?.length || 0}`)
    await loadAllBOMs()
  } catch (e: any) {
    message.error('同步失败')
  }
}

// ============ 通知 ============
const notifStatus = ref('pending')
const notifications = ref<any[]>([])

const notifColumns: DataTableColumns<any> = [
  { title: 'BOM', key: 'bom_id', width: 130 },
  { title: '层级', key: 'bom_scope', width: 80 },
  { title: '变更类型', key: 'change_type', width: 110 },
  { title: '严重度', key: 'severity', width: 90, render: (r) => h(NTag, { size: 'small', type: r.severity === 'critical' ? 'error' : r.severity === 'warning' ? 'warning' : 'info', bordered: false }, () => r.severity) },
  { title: '状态', key: 'status', width: 100 },
  { title: '创建时间', key: 'created_at', width: 170 },
  {
    title: '操作', key: 'action', width: 100, fixed: 'right',
    render: (r) => r.status === 'pending' ? h(NButton, { size: 'tiny', onClick: () => ackNotif(r.id) }, () => '确认') : '—',
  },
]

async function loadNotifications() {
  loading.value = true
  try {
    const res: any = await listNotifications({ status: notifStatus.value || undefined, page: 1, page_size: 50 })
    const items = Array.isArray(res) ? res : (res?.items || [])
    notifications.value = items
    if (notifStatus.value === 'pending') {
      stats.notifications = res?.total || items.length || 0
    }
  } finally {
    loading.value = false
  }
}

async function ackNotif(id: string) {
  await acknowledgeNotification(id)
  message.success('已确认')
  await loadNotifications()
}

// ============ 组态 ============
const showCreateTemplate = ref(false)
const configTemplates = ref<any[]>([])
const newTemplate = reactive({ name: '', code: '', industryType: 'manufacturing', scope: 'product' as string, tags: '', description: '' })

const templateColumns: DataTableColumns<any> = [
  { title: '名称', key: 'name' },
  { title: '编码', key: 'code', width: 150 },
  { title: '行业', key: 'industry_type', width: 110 },
  { title: '层级', key: 'scope', width: 90 },
  { title: '使用次数', key: 'usage_count', width: 100 },
  { title: '版本', key: 'version', width: 80 },
  { title: '标签', key: 'tags', ellipsis: { tooltip: true } },
]

async function loadTemplates() {
  try {
    const res: any = await listConfigTemplates()
    configTemplates.value = res || []
  } catch {}
}

async function submitTemplate() {
  if (!newTemplate.name || !newTemplate.code) {
    message.warning('请填写名称和编码')
    return
  }
  creating.value = true
  try {
    await createConfigTemplate({
      name: newTemplate.name,
      code: newTemplate.code,
      industry_type: newTemplate.industryType,
      scope: newTemplate.scope,
      tags: newTemplate.tags,
      description: newTemplate.description,
      is_active: true,
      version: '1.0',
      template_data: JSON.stringify({ items: [], subsystems: [] }),
    } as any)
    message.success('创建成功')
    showCreateTemplate.value = false
    await loadTemplates()
  } catch (e: any) {
    message.error('创建失败: ' + (e?.message || ''))
  } finally {
    creating.value = false
  }
}

// ============ 版本控制 ============
const versionBomId = ref<string | null>(null)
const versionList = ref<BOMVersionInfo[]>([])
const versionLoading = ref(false)
const versionA = ref<string | null>(null)
const versionB = ref<string | null>(null)
const versionDiff = ref<VersionDiff | null>(null)
const versionDiffLoading = ref(false)
const showCreateSnapshot = ref(false)
const newSnapshot = reactive({ changeNote: '' })
const expandedItemIds = ref<string[]>([])

const versionOptions = computed(() =>
  versionList.value.map((v) => ({ label: v.version + (v.change_note ? ` (${v.change_note.slice(0, 16)})` : ''), value: v.version }))
)

const versionColumns: DataTableColumns<BOMVersionInfo> = [
  { title: '版本号', key: 'version', width: 110 },
  { title: '变更说明', key: 'change_note', ellipsis: { tooltip: true } },
  {
    title: '变更摘要', key: 'change_summary', width: 220,
    render: (r) => r.change_summary
      ? `+${r.change_summary.added} ~${r.change_summary.updated} -${r.change_summary.removed}`
      : '—',
  },
  { title: '创建人', key: 'changed_by_name', width: 110 },
  { title: '创建时间', key: 'created_at', width: 170 },
  {
    title: '操作', key: 'action', width: 100, fixed: 'right',
    render: (r) => h(NPopconfirm, {
      onPositiveClick: () => doRollback(r.version),
      positiveText: '确认回滚',
      negativeText: '取消',
    }, {
      trigger: () => h(NButton, { size: 'tiny', type: 'warning' }, () => '回滚到此版本'),
      default: () => `确认回滚到版本 ${r.version}？当前数据将备份。`,
    }),
  },
]

const diffColumns: DataTableColumns<any> = [
  { title: '物料 ID', key: 'material_id', width: 130 },
  { title: '物料编码', key: 'material_code', width: 130 },
  { title: '物料名称', key: 'material_name', width: 160, ellipsis: { tooltip: true } },
  { title: '数量', key: 'quantity', width: 80 },
  { title: '单位', key: 'unit', width: 60 },
  { title: '单价', key: 'unit_price', width: 80, render: (r) => (r.unit_price ?? 0).toFixed(2) },
  { title: '位置', key: 'position_no', width: 80 },
]
const diffUpdatedColumns: DataTableColumns<any> = [
  { title: '物料 ID', key: 'material_id', width: 130 },
  { title: '变更字段', key: 'changed_fields', width: 200, render: (r) => (r.changed_fields || []).join(', ') },
  { title: '原数量', key: 'before', width: 80, render: (r) => r.before?.quantity },
  { title: '新数量', key: 'after', width: 80, render: (r) => r.after?.quantity },
  { title: '原单价', key: 'b_price', width: 80, render: (r) => (r.before?.unit_price ?? 0).toFixed(2) },
  { title: '新单价', key: 'a_price', width: 80, render: (r) => (r.after?.unit_price ?? 0).toFixed(2) },
]

async function loadVersions() {
  if (!versionBomId.value) return
  versionLoading.value = true
  try {
    const res: any = await listBOMVersions(versionBomId.value)
    versionList.value = res || []
    message.success(`已加载 ${versionList.value.length} 个版本`)
  } catch (e: any) {
    message.error('加载版本失败')
  } finally {
    versionLoading.value = false
  }
}

async function submitSnapshot() {
  if (!versionBomId.value || !newSnapshot.changeNote.trim()) {
    message.warning('请填写变更说明')
    return
  }
  creating.value = true
  try {
    await createBOMSnapshot(versionBomId.value, newSnapshot.changeNote.trim())
    message.success('快照已创建')
    showCreateSnapshot.value = false
    newSnapshot.changeNote = ''
    await loadVersions()
  } catch (e: any) {
    message.error('创建快照失败: ' + (e?.message || ''))
  } finally {
    creating.value = false
  }
}

async function runCompare() {
  if (!versionBomId.value || !versionA.value || !versionB.value) return
  versionDiffLoading.value = true
  try {
    const res: any = await compareBOMVersions(versionBomId.value, versionA.value, versionB.value)
    versionDiff.value = res
    message.success('对比完成')
  } catch (e: any) {
    message.error('对比失败: ' + (e?.message || ''))
  } finally {
    versionDiffLoading.value = false
  }
}

async function doRollback(targetVersion: string) {
  if (!versionBomId.value) return
  try {
    await rollbackBOMVersion(versionBomId.value, targetVersion, '用户主动回滚')
    message.success(`已回滚到版本 ${targetVersion}`)
    await loadVersions()
    await loadAllBOMs()
  } catch (e: any) {
    message.error('回滚失败: ' + (e?.message || ''))
  }
}

// ============ 替代件 ============
const subBomId = ref<string | null>(null)
const subItems = ref<any[]>([])
const subLoading = ref(false)
const subSubstitutes = reactive<Record<string, BOMItemSubstitute[]>>({})
const subSelectedMaterial = ref<string | null>(null)
const subRecommendList = ref<SubstituteSuggestion[]>([])
const suggestLoading = ref(false)
const suggestQty = ref(1)
const showAddSubstitute = ref(false)
const showSuggest = ref(false)
const currentSubItemId = ref<string | null>(null)
const newSubstitute = reactive({ materialId: '', priority: 50, ratio: 1.0, remark: '' })

const subItemColumns: DataTableColumns<any> = [
  { type: 'expand', width: 40, renderExpand: (row) => renderSubExpanding(row) },
  { title: '物料 ID', key: 'material_id', width: 160, ellipsis: { tooltip: true } },
  { title: '数量', key: 'quantity', width: 80 },
  { title: '单位', key: 'unit', width: 60 },
  { title: '位置', key: 'position_no', width: 80 },
  { title: '关键件', key: 'is_key_part', width: 70, render: (r) => (r.is_key_part ? '✓' : '—') },
  { title: '替代件数', key: 'substitute_count', width: 100, render: (r) => subSubstitutes[r.id]?.length ?? 0 },
  {
    title: '操作', key: 'action', width: 220, fixed: 'right',
    render: (r) => h(NSpace, { size: 'small' }, () => [
      h(NButton, { size: 'tiny', onClick: () => openAddSubstitute(r) }, () => '新增替代'),
      h(NButton, { size: 'tiny', onClick: () => openSuggest(r) }, () => '智能推荐'),
    ]),
  },
]

function renderSubExpanding(row: any) {
  const subs = subSubstitutes[row.id] || []
  if (subs.length === 0) {
    return h('div', { style: 'padding: 8px 16px; color: #999; font-size: 12px' }, '暂无替代件')
  }
  return h(NDataTable as any, {
    size: 'small',
    columns: subExpColumns,
    data: subs,
    rowKey: (r: any) => r.id,
  } as any)
}

const subExpColumns: DataTableColumns<BOMItemSubstitute> = [
  { title: '替代物料', key: 'material_id', width: 200, ellipsis: { tooltip: true } },
  { title: '优先级', key: 'priority', width: 80 },
  { title: '备注', key: 'remark', ellipsis: { tooltip: true } },
  { title: '创建时间', key: 'created_at', width: 170 },
  {
    title: '操作', key: 'action', width: 80, fixed: 'right',
    render: (r) => h(NPopconfirm, {
      onPositiveClick: () => doRemoveSubstitute(r.id),
      positiveText: '确认',
      negativeText: '取消',
    }, {
      trigger: () => h(NButton, { size: 'tiny', type: 'error', text: true }, () => '删除'),
      default: () => '确认删除该替代件？',
    }),
  },
]

function onSubExpand(keys: Array<string | number>) {
  expandedItemIds.value = keys as string[]
  for (const k of keys) {
    if (!subSubstitutes[k as string]) {
      void loadSubstitutesFor(k as string)
    }
  }
}

async function loadSubBomItems() {
  if (!subBomId.value) return
  subLoading.value = true
  try {
    const valRes: any = await validateBOM(subBomId.value)
    // validateBOM 仅返回 issues，items 暂通过单独的 listItems endpoint（如存在）
    if (valRes?.issues) {
      const ids = new Set<string>()
      for (const iss of valRes.issues) {
        if (iss.entity_type === 'BOMItem') ids.add(iss.entity_id)
      }
      // 用 ids 占位填充，更精确的实现应调用专门的 listBOMItems API
      subItems.value = Array.from(ids).map((id, i) => ({
        id,
        material_id: id,
        quantity: 1,
        unit: 'pcs',
        position_no: `P${i + 1}`,
        is_key_part: false,
      }))
      message.info(`已识别 ${subItems.value.length} 个物料行（请展开行查看替代件）`)
    } else {
      subItems.value = []
    }
  } catch (e: any) {
    message.error('加载物料失败')
    subItems.value = []
  } finally {
    subLoading.value = false
  }
}

async function loadSubstitutesFor(itemId: string) {
  try {
    const res: any = await listItemSubstitutes(itemId)
    subSubstitutes[itemId] = res || []
    expandedItemIds.value = [...expandedItemIds.value]
  } catch {
    subSubstitutes[itemId] = []
  }
}

function openAddSubstitute(row: any) {
  currentSubItemId.value = row.id
  subSelectedMaterial.value = row.material_id
  newSubstitute.materialId = ''
  newSubstitute.priority = 50
  newSubstitute.ratio = 1.0
  newSubstitute.remark = ''
  showAddSubstitute.value = true
}

function openSuggest(row: any) {
  currentSubItemId.value = row.id
  subSelectedMaterial.value = row.material_id
  suggestQty.value = row.quantity || 1
  showSuggest.value = true
  void runSuggestSubstitutes()
}

async function submitAddSubstitute() {
  if (!currentSubItemId.value || !newSubstitute.materialId.trim()) {
    message.warning('请填写物料 ID')
    return
  }
  creating.value = true
  try {
    await addItemSubstitute(currentSubItemId.value, {
      material_id: newSubstitute.materialId.trim(),
      priority: newSubstitute.priority,
      ratio: newSubstitute.ratio,
      remark: newSubstitute.remark,
    } as any)
    message.success('已添加替代件')
    showAddSubstitute.value = false
    if (currentSubItemId.value) await loadSubstitutesFor(currentSubItemId.value)
  } catch (e: any) {
    message.error('添加失败: ' + (e?.message || ''))
  } finally {
    creating.value = false
  }
}

async function doRemoveSubstitute(id: string) {
  try {
    await removeItemSubstitute(id)
    message.success('已删除')
    // 重新加载所有展开的替代件
    for (const k of expandedItemIds.value) {
      await loadSubstitutesFor(k)
    }
  } catch (e: any) {
    message.error('删除失败')
  }
}

async function runSuggestSubstitutes() {
  if (!subSelectedMaterial.value) return
  suggestLoading.value = true
  try {
    const res: any = await suggestSubstitutes(subSelectedMaterial.value, suggestQty.value)
    subRecommendList.value = res || []
  } catch (e: any) {
    message.error('推荐失败')
    subRecommendList.value = []
  } finally {
    suggestLoading.value = false
  }
}

const suggestColumns: DataTableColumns<SubstituteSuggestion> = [
  { title: '物料编码', key: 'material_code', width: 120 },
  { title: '名称', key: 'material_name', ellipsis: { tooltip: true } },
  { title: '规格', key: 'spec', width: 140, ellipsis: { tooltip: true } },
  { title: '单价', key: 'unit_price', width: 80, render: (r) => (r.unit_price ?? 0).toFixed(2) },
  { title: '可用库存', key: 'available_stock', width: 100, render: (r) => (r.available_stock ?? 0).toFixed(0) },
  {
    title: '匹配分', key: 'match_score', width: 100,
    render: (r) => h(NTag, { size: 'small', type: (r.match_score ?? 0) >= 70 ? 'success' : (r.match_score ?? 0) >= 40 ? 'warning' : 'info', bordered: false }, () => (r.match_score ?? 0).toFixed(0)),
  },
  { title: '原因', key: 'reason', ellipsis: { tooltip: true } },
]

// ============ 优化建议 ============
const optBomId = ref<string | null>(null)
const optSuggestions = ref<OptimizationSuggestionV31[]>([])
const optLoading = ref(false)

function optSeverityType(s: string): 'error' | 'warning' | 'info' | 'default' {
  if (s === 'high') return 'error'
  if (s === 'medium') return 'warning'
  if (s === 'low') return 'info'
  return 'default'
}
function formatOptVal(v: unknown): string {
  if (v === null || v === undefined) return '—'
  if (typeof v === 'object') return JSON.stringify(v)
  return String(v)
}

async function loadOptSuggestions() {
  if (!optBomId.value) return
  optLoading.value = true
  try {
    const res: any = await getBOMOptimizations(optBomId.value)
    optSuggestions.value = res?.suggestions || []
    message.success(`已生成 ${optSuggestions.value.length} 条建议`)
  } catch (e: any) {
    message.error('加载建议失败')
    optSuggestions.value = []
  } finally {
    optLoading.value = false
  }
}

async function applyOptimization(s: OptimizationSuggestionV31) {
  if (!optBomId.value) return
  try {
    // 通过 batchUpdateBOMItems 应用建议
    if (s.entity_type === 'BOMItem' && s.entity_id) {
      const updates: any = {}
      if (s.field === 'quantity' && typeof s.suggested_value === 'number') updates.quantity = s.suggested_value
      if (s.field === 'unit_price' && typeof s.suggested_value === 'number') updates.unit_price = s.suggested_value
      if (s.field === 'material_id' && typeof s.suggested_value === 'string') updates.material_id = s.suggested_value
      if (Object.keys(updates).length === 0) {
        message.info('该建议暂不支持自动应用')
        return
      }
      await batchUpdateBOMItems([{ id: s.entity_id, ...updates } as any])
      message.success('已应用建议')
      await loadOptSuggestions()
    } else {
      message.info('该建议类型暂不支持自动应用')
    }
  } catch (e: any) {
    message.error('应用失败: ' + (e?.message || ''))
  }
}

// ============ BOM 关系 ============
const relBomId = ref<string | null>(null)
const relInheritances = ref<any[]>([])
const relAssemblies = ref<any[]>([])
const relOverrides = ref<any[]>([])
const showCreateInheritance = ref(false)
const showCreateAssembly = ref(false)
const showCreateOverride = ref(false)
const newInheritance = reactive({ parentBomId: null as string | null, childBomId: null as string | null, inheritType: 'full' })
const newAssembly = reactive({ assemblyBomId: null as string | null, componentBomId: null as string | null, quantity: 1, sortOrder: 0 })
const newOverride = reactive({ childBomId: null as string | null, parentItemId: '', overrideType: 'replace', newMaterialId: '', newQuantity: 0, newUnitPrice: 0 })

const relInhColumns: DataTableColumns<any> = [
  { title: '父 BOM', key: 'parent_bom_id', ellipsis: { tooltip: true } },
  { title: '子 BOM', key: 'child_bom_id', ellipsis: { tooltip: true } },
  { title: '继承类型', key: 'inherit_type', width: 110 },
  { title: '创建时间', key: 'created_at', width: 170 },
]
const relAsmColumns: DataTableColumns<any> = [
  { title: '组装 BOM', key: 'assembly_bom_id', ellipsis: { tooltip: true } },
  { title: '组件 BOM', key: 'component_bom_id', ellipsis: { tooltip: true } },
  { title: '数量', key: 'quantity', width: 80 },
  { title: '排序', key: 'sort_order', width: 70 },
]
const relOvrColumns: DataTableColumns<any> = [
  { title: '子 BOM', key: 'child_bom_id', ellipsis: { tooltip: true } },
  { title: '父物料', key: 'parent_item_id', ellipsis: { tooltip: true } },
  { title: '类型', key: 'override_type', width: 110 },
  { title: '新物料', key: 'new_material_id', ellipsis: { tooltip: true } },
  { title: '新数量', key: 'new_quantity', width: 90 },
  { title: '新单价', key: 'new_unit_price', width: 90, render: (r) => (r.new_unit_price ?? 0).toFixed(2) },
]

async function loadRelations() {
  if (!relBomId.value) return
  try {
    const res: any = await listBOMRelations(relBomId.value)
    relInheritances.value = (res?.inheritances as any[]) || []
    relAssemblies.value = (res?.assemblies as any[]) || []
    relOverrides.value = (res?.overrides as any[]) || []
  } catch (e: any) {
    message.error('加载关系失败')
    relInheritances.value = []
    relAssemblies.value = []
    relOverrides.value = []
  }
}

async function submitInheritance() {
  if (!newInheritance.parentBomId || !newInheritance.childBomId) {
    message.warning('请选择父/子 BOM')
    return
  }
  creating.value = true
  try {
    const mod: any = await import('@/api/bomV2')
    if (typeof mod.createBOMInheritance === 'function') {
      await mod.createBOMInheritance({ parent_bom_id: newInheritance.parentBomId, child_bom_id: newInheritance.childBomId, inherit_type: newInheritance.inheritType })
      message.success('继承关系已创建')
      showCreateInheritance.value = false
      await loadRelations()
    } else {
      message.info('后端尚未提供 createBOMInheritance 接口')
    }
  } catch (e: any) {
    message.error('创建失败')
  } finally {
    creating.value = false
  }
}

async function submitAssembly() {
  if (!newAssembly.assemblyBomId || !newAssembly.componentBomId) {
    message.warning('请选择组装/组件 BOM')
    return
  }
  creating.value = true
  try {
    const mod: any = await import('@/api/bomV2')
    if (typeof mod.createBOMAssembly === 'function') {
      await mod.createBOMAssembly({ assembly_bom_id: newAssembly.assemblyBomId, component_bom_id: newAssembly.componentBomId, quantity: newAssembly.quantity, sort_order: newAssembly.sortOrder })
      message.success('组装关系已创建')
      showCreateAssembly.value = false
      await loadRelations()
    } else {
      message.info('后端尚未提供 createBOMAssembly 接口')
    }
  } catch (e: any) {
    message.error('创建失败')
  } finally {
    creating.value = false
  }
}

async function submitOverride() {
  if (!newOverride.childBomId || !newOverride.parentItemId) {
    message.warning('请填写子 BOM 和父物料')
    return
  }
  creating.value = true
  try {
    const mod: any = await import('@/api/bomV2')
    if (typeof mod.createBOMOverride === 'function') {
      await mod.createBOMOverride({
        child_bom_id: newOverride.childBomId,
        parent_item_id: newOverride.parentItemId,
        override_type: newOverride.overrideType,
        new_material_id: newOverride.newMaterialId,
        new_quantity: newOverride.newQuantity,
        new_unit_price: newOverride.newUnitPrice,
      } as any)
      message.success('覆盖关系已创建')
      showCreateOverride.value = false
      await loadRelations()
    } else {
      message.info('后端尚未提供 createBOMOverride 接口')
    }
  } catch (e: any) {
    message.error('创建失败')
  } finally {
    creating.value = false
  }
}

// ============ 导入/导出 ============
const ioBomId = ref<string | null>(null)
const showImport = ref(false)
const selectedBomIdForIO = ref<string | null>(null)

async function uploadBOMFile({ file, onFinish, onError }: UploadCustomRequestOptions) {
  if (!ioBomId.value) {
    message.warning('请先选择目标 BOM')
    onError()
    return
  }
  try {
    const res: any = await importBOMExcel(ioBomId.value, file.file as File)
    message.success(`导入成功: ${res?.success_count ?? 0}/${res?.total_count ?? 0}`)
    showImport.value = false
    onFinish()
    await loadAllBOMs()
  } catch (e: any) {
    message.error('导入失败: ' + (e?.message || ''))
    onError()
  }
}

function exportBOM() {
  if (!selectedBomIdForIO.value) {
    message.warning('请先选择 BOM')
    return
  }
  window.open(exportBOMExcelURL(selectedBomIdForIO.value), '_blank')
}

onMounted(async () => {
  await loadProducts()
  await loadAllBOMs()
  await loadNotifications()
  await loadSyncRules()
  await loadTemplates()
})
</script>

<style scoped>
.bom-v2-container {
  display: flex;
  flex-direction: column;
  gap: var(--space-md, 16px);
  padding: var(--space-md, 16px);
  min-height: 100%;
  background: var(--bg-1, #f5f7fa);
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-md, 16px) var(--space-lg, 20px);
  background: var(--bg-2, #fff);
  border-radius: var(--radius-md, 8px);
  border: 1px solid var(--border, #e5e7eb);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}

.title-block {
  display: flex;
  align-items: center;
  gap: var(--space-sm, 12px);
}

.page-title {
  font-size: 20px;
  font-weight: 700;
  background: linear-gradient(135deg, var(--primary-color, #165DFF), var(--primary-color-hover, #4f8cff));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.stats {
  display: flex;
  gap: var(--space-sm, 12px);
}

.stat-card {
  min-width: 110px;
  padding: var(--space-sm, 8px) var(--space-md, 16px);
  text-align: center;
  border-radius: var(--radius-md, 8px);
  border-left: 4px solid var(--primary-color, #165DFF);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  cursor: pointer;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.stat-card--primary {
  border-left-color: var(--primary-color, #165DFF);
}

.stat-card--warning {
  border-left-color: var(--warning-color, #F77234);
}

.stat-card--success {
  border-left-color: var(--success-color, #00B42A);
}

.stat-card--info {
  border-left-color: var(--info-color, #722ED1);
}

.stat-label {
  font-size: 12px;
  color: var(--text-secondary, #6b7280);
  margin-bottom: 4px;
}

.stat-value {
  font-size: 22px;
  font-weight: 700;
  color: var(--text-primary, #1f2937);
}

.main-grid {
  display: grid;
  grid-template-columns: 200px 1fr;
  gap: var(--space-sm, 12px);
  flex: 1;
  min-height: 600px;
}

.side-nav {
  background: var(--bg-2, #fff);
  border-radius: var(--radius-md, 8px);
  padding: var(--space-xs, 8px);
  border: 1px solid var(--border, #e5e7eb);
}

.content-panel {
  background: var(--bg-2, #fff);
  border-radius: var(--radius-md, 8px);
  padding: var(--space-md, 16px);
  border: 1px solid var(--border, #e5e7eb);
  overflow: auto;
}

.section {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm, 12px);
}

.section-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-xs, 8px);
  flex-wrap: wrap;
}

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-xs, 8px);
  padding: var(--space-xs, 8px) var(--space-sm, 12px);
  background: var(--primary-light, #f0f7ff);
  border-radius: var(--radius-sm, 6px);
  border: 1px solid var(--primary-border, #d6e4ff);
}

.validation-result {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm, 12px);
}

.summary-cards {
  display: flex;
  gap: var(--space-sm, 12px);
}

.sum-card {
  flex: 1;
  padding: var(--space-md, 16px);
  border-radius: var(--radius-md, 8px);
  text-align: center;
  border-left: 4px solid var(--border, #e5e7eb);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.sum-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.sum-card.error {
  border-left-color: var(--error-color, #cf1322);
  background: var(--error-light, #fff1f0);
  color: var(--error-color, #cf1322);
}

.sum-card.warning {
  border-left-color: var(--warning-color, #d46b08);
  background: var(--warning-light, #fff7e6);
  color: var(--warning-color, #d46b08);
}

.sum-card.info {
  border-left-color: var(--info-color, #096dd9);
  background: var(--info-light, #e6f7ff);
  color: var(--info-color, #096dd9);
}

.sum-card .num {
  font-size: 28px;
  font-weight: 800;
}

.sum-card .lbl {
  font-size: 12px;
  opacity: 0.85;
}

.version-compare {
  padding: var(--space-xs, 8px) var(--space-sm, 12px);
  background: var(--bg-1, #fafafa);
  border-radius: var(--radius-sm, 6px);
  border: 1px solid var(--border-light, #f0f0f0);
}

.version-diff {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm, 12px);
}

.diff-stats {
  display: flex;
  gap: var(--space-xs, 8px);
  margin-bottom: var(--space-xs, 8px);
}

.opt-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: var(--space-sm, 12px);
}

.opt-card {
  border: 1px solid var(--border, #e5e7eb);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.opt-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.opt-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 4px 0;
}

.opt-msg {
  font-size: 13px;
  line-height: 1.5;
  color: var(--text-primary, #374151);
}

.opt-field {
  font-size: 12px;
  color: var(--text-secondary, #6b7280);
}

.opt-values {
  display: flex;
  gap: 6px;
  align-items: center;
  font-family: monospace;
  font-size: 12px;
  padding: 6px 8px;
  background: var(--bg-1, #f9fafb);
  border-radius: var(--radius-xs, 4px);
}

.opt-old {
  color: var(--error-color, #cf1322);
  text-decoration: line-through;
}

.opt-new {
  color: var(--success-color, #00b42a);
  font-weight: 600;
}

.opt-score {
  font-size: 11px;
  color: var(--text-secondary, #6b7280);
}
</style>
