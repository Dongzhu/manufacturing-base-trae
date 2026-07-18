# 三级BOM系统设计与优化实施方案

## 背景与目标

### 现状分析
当前BOM系统已具备：
- 基础BOM模型（BOM、BOMItem、BOMSubsystem等）
- 多类型BOM支持（DBOM/EBOM/PBOM/MBOM/SBOM/工程BOM）
- 项目/批次/产品三级数据模型
- BOM表已有ProjectID、BatchID、ProductID字段（均为可选）
- BOM Studio编辑器（V3经典版 + V4组件化版）

### 核心问题
1. **Scope不明确**：BOM的ProjectID/BatchID/ProductID都是可选字段，无法明确区分BOM属于哪个层级
2. **缺乏层级管理**：没有项目级、批次级、产品级BOM的概念和管理界面
3. **无法组态关联**：三级BOM之间缺乏继承、覆盖、组装的关联机制

### 目标
构建清晰的三级BOM体系：
- **项目级BOM**：定义项目总体物料结构和配置
- **批次级BOM**：基于项目BOM，针对特定批次进行物料调整和覆盖
- **产品级BOM**：基于批次BOM，细化到具体产品的制造物料清单
- **组态关联**：支持三级BOM之间的继承、覆盖、引用组装

---

## 设计方案

### 1. 数据模型设计

#### 1.1 新增bom_scope字段（显式Scope标识）

**数据库迁移**：`database/migrations/000050_bom_scope_level.up.sql`

```sql
-- 为BOM表添加显式scope字段，明确标识BOM所属层级
ALTER TABLE boms
  ADD COLUMN bom_scope VARCHAR(20) NOT NULL DEFAULT 'product' AFTER bom_type,
  ADD INDEX idx_boms_scope (bom_scope);

-- bom_scope枚举值说明：
-- project(项目级BOM)：仅关联ProjectID，定义项目总体结构
-- batch(批次级BOM)：关联ProjectID+BatchID，继承项目BOM并可覆盖
-- product(产品级BOM)：关联ProjectID+BatchID+ProductID，继承批次BOM并可细化

-- 为现有BOM回填bom_scope（根据关联字段推断）
UPDATE boms 
SET bom_scope = CASE
  WHEN project_id IS NOT NULL AND batch_id IS NULL AND product_id IS NULL THEN 'project'
  WHEN project_id IS NOT NULL AND batch_id IS NOT NULL AND product_id IS NULL THEN 'batch'
  WHEN product_id IS NOT NULL THEN 'product'
  ELSE 'product' -- 默认值
END
WHERE bom_scope = 'product'; -- 仅更新默认值
```

**Go模型更新**：`backend-go/internal/model/extended.go`

```go
// BOM结构体新增字段
type BOM struct {
    // ... 现有字段 ...
    BomScope       string     `gorm:"size:20;not null;default:product;index" json:"bom_scope"` // project/batch/product
    // ... 其他字段 ...
}

// 新增常量定义
const (
    BOMScopeProject = "project" // 项目级BOM
    BOMScopeBatch   = "batch"   // 批次级BOM
    BOMScopeProduct = "product" // 产品级BOM
)
```

#### 1.2 新增BOM关联表（支持继承与覆盖）

**数据库迁移**：`database/migrations/000051_bom_relations.up.sql`

```sql
-- BOM继承关联表：记录BOM之间的继承关系
CREATE TABLE bom_inheritances (
    id VARCHAR(20) PRIMARY KEY,
    parent_bom_id VARCHAR(20) NOT NULL COMMENT '父BOM ID（被继承的BOM）',
    child_bom_id VARCHAR(20) NOT NULL COMMENT '子BOM ID（继承的BOM）',
    inheritance_type VARCHAR(20) NOT NULL DEFAULT 'full' COMMENT 'full(完全继承)/partial(部分继承)',
    override_rules JSON NULL COMMENT '覆盖规则：哪些字段允许子BOM覆盖父BOM',
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_parent_child (parent_bom_id, child_bom_id),
    INDEX idx_inh_parent (parent_bom_id),
    INDEX idx_inh_child (child_bom_id),
    CONSTRAINT fk_inh_parent FOREIGN KEY (parent_bom_id) REFERENCES boms(id) ON DELETE CASCADE,
    CONSTRAINT fk_inh_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- BOM引用组装表：记录BOM之间的组装关系（项目BOM由多个批次BOM组成）
CREATE TABLE bom_assemblies (
    id VARCHAR(20) PRIMARY KEY,
    assembly_bom_id VARCHAR(20) NOT NULL COMMENT '组装BOM ID（父级BOM）',
    component_bom_id VARCHAR(20) NOT NULL COMMENT '组件BOM ID（子级BOM）',
    quantity DECIMAL(12,3) NOT NULL DEFAULT 1 COMMENT '组件数量',
    sort_order INT DEFAULT 0 COMMENT '排序',
    remark VARCHAR(200) NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_assembly_component (assembly_bom_id, component_bom_id),
    INDEX idx_asm_assembly (assembly_bom_id),
    INDEX idx_asm_component (component_bom_id),
    CONSTRAINT fk_asm_assembly FOREIGN KEY (assembly_bom_id) REFERENCES boms(id) ON DELETE CASCADE,
    CONSTRAINT fk_asm_component FOREIGN KEY (component_bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- BOM覆盖项表：记录子BOM对父BOM物料行的覆盖
CREATE TABLE bom_overrides (
    id VARCHAR(20) PRIMARY KEY,
    child_bom_id VARCHAR(20) NOT NULL COMMENT '子BOM ID',
    parent_item_id VARCHAR(20) NOT NULL COMMENT '父BOM物料行ID',
    override_type VARCHAR(20) NOT NULL COMMENT 'replace(替换)/modify(修改)/delete(删除)',
    -- 替换/修改后的值
    new_material_id VARCHAR(20) NULL COMMENT '新物料ID（替换时）',
    new_quantity DECIMAL(12,3) NULL COMMENT '新数量',
    new_unit_price DECIMAL(12,2) NULL COMMENT '新单价',
    new_remark VARCHAR(200) NULL COMMENT '新备注',
    reason VARCHAR(200) NULL COMMENT '覆盖原因',
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    INDEX idx_ovr_child (child_bom_id),
    INDEX idx_ovr_parent_item (parent_item_id),
    CONSTRAINT fk_ovr_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE,
    CONSTRAINT fk_ovr_parent_item FOREIGN KEY (parent_item_id) REFERENCES bom_items(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Go模型新增**：`backend-go/internal/model/bom_relations.go`

```go
// BOM继承关系
type BOMInheritance struct {
    ID              ID        `gorm:"type:varchar(20);primaryKey" json:"id"`
    ParentBOMID     ID        `gorm:"type:varchar(20);not null;index" json:"parent_bom_id"`
    ParentBOM       *BOM      `gorm:"foreignKey:ParentBOMID" json:"parent_bom,omitempty"`
    ChildBOMID      ID        `gorm:"type:varchar(20);not null;index" json:"child_bom_id"`
    ChildBOM        *BOM      `gorm:"foreignKey:ChildBOMID" json:"child_bom,omitempty"`
    InheritanceType string    `gorm:"size:20;not null;default:full" json:"inheritance_type"`
    OverrideRules   []byte    `gorm:"type:json" json:"override_rules,omitempty"`
    CreatedAt       time.Time `json:"created_at"`
}

func (BOMInheritance) TableName() string { return "bom_inheritances" }

// BOM组装关系
type BOMAssembly struct {
    ID             ID        `gorm:"type:varchar(20);primaryKey" json:"id"`
    AssemblyBOMID  ID        `gorm:"type:varchar(20);not null;index" json:"assembly_bom_id"`
    AssemblyBOM    *BOM      `gorm:"foreignKey:AssemblyBOMID" json:"assembly_bom,omitempty"`
    ComponentBOMID ID        `gorm:"type:varchar(20);not null;index" json:"component_bom_id"`
    ComponentBOM   *BOM      `gorm:"foreignKey:ComponentBOMID" json:"component_bom,omitempty"`
    Quantity       float64   `gorm:"type:decimal(12,3);not null;default:1" json:"quantity"`
    SortOrder      int       `gorm:"default:0" json:"sort_order"`
    Remark         string    `json:"remark"`
    CreatedAt      time.Time `json:"created_at"`
}

func (BOMAssembly) TableName() string { return "bom_assemblies" }

// BOM覆盖项
type BOMOverride struct {
    ID             ID        `gorm:"type:varchar(20);primaryKey" json:"id"`
    ChildBOMID     ID        `gorm:"type:varchar(20);not null;index" json:"child_bom_id"`
    ChildBOM       *BOM      `gorm:"foreignKey:ChildBOMID" json:"child_bom,omitempty"`
    ParentItemID   ID        `gorm:"type:varchar(20);not null;index" json:"parent_item_id"`
    ParentItem     *BOMItem  `gorm:"foreignKey:ParentItemID" json:"parent_item,omitempty"`
    OverrideType   string    `gorm:"size:20;not null" json:"override_type"` // replace/modify/delete
    NewMaterialID  *ID       `gorm:"type:varchar(20)" json:"new_material_id,omitempty"`
    NewMaterial    *Material `gorm:"foreignKey:NewMaterialID" json:"new_material,omitempty"`
    NewQuantity    *float64  `gorm:"type:decimal(12,3)" json:"new_quantity,omitempty"`
    NewUnitPrice   *float64  `gorm:"type:decimal(12,2)" json:"new_unit_price,omitempty"`
    NewRemark      string    `json:"new_remark"`
    Reason         string    `json:"reason"`
    CreatedAt      time.Time `json:"created_at"`
}

func (BOMOverride) TableName() string { return "bom_overrides" }
```

### 2. 后端API设计

#### 2.1 新增BOM Scope管理API

**路由定义**：`backend-go/internal/api/router/router.go`

```go
// BOM Scope相关路由
bomScope := api.Group("/bom-scope")
{
    // 项目级BOM
    bomScope.GET("/project/:projectId", handler.ListProjectBOMs)
    bomScope.POST("/project/:projectId", handler.CreateProjectBOM)
    bomScope.GET("/project/:projectId/:bomId", handler.GetProjectBOM)
    bomScope.PUT("/project/:projectId/:bomId", handler.UpdateProjectBOM)
    bomScope.DELETE("/project/:projectId/:bomId", handler.DeleteProjectBOM)
    
    // 批次级BOM
    bomScope.GET("/batch/:batchId", handler.ListBatchBOMs)
    bomScope.POST("/batch/:batchId", handler.CreateBatchBOM)
    bomScope.GET("/batch/:batchId/:bomId", handler.GetBatchBOM)
    bomScope.PUT("/batch/:batchId/:bomId", handler.UpdateBatchBOM)
    bomScope.DELETE("/batch/:batchId/:bomId", handler.DeleteBatchBOM)
    
    // 产品级BOM（复用现有API，增加scope过滤）
    // GET /api/v1/products/:productId/boms 已存在
    
    // BOM继承与组装
    bomScope.POST("/inherit", handler.CreateBOMInheritance)
    bomScope.DELETE("/inherit/:id", handler.DeleteBOMInheritance)
    bomScope.GET("/inherit/children/:parentBomId", handler.ListChildBOMs)
    bomScope.GET("/inherit/parent/:childBomId", handler.GetParentBOM)
    
    bomScope.POST("/assemble", handler.CreateBOMAssembly)
    bomScope.DELETE("/assemble/:id", handler.DeleteBOMAssembly)
    bomScope.GET("/assemble/components/:assemblyBomId", handler.ListComponentBOMs)
    
    // BOM覆盖管理
    bomScope.POST("/override", handler.CreateBOMOverride)
    bomScope.PUT("/override/:id", handler.UpdateBOMOverride)
    bomScope.DELETE("/override/:id", handler.DeleteBOMOverride)
    bomScope.GET("/override/:bomId", handler.ListBOMOverrides)
    
    // BOM展开（合并继承+覆盖后的完整BOM）
    bomScope.GET("/expand/:bomId", handler.ExpandBOM)
}
```

**Handler实现**：`backend-go/internal/api/handler/bom_scope.go`

```go
// 创建项目级BOM
func (h *Handler) CreateProjectBOM(c *gin.Context) {
    projectID := c.Param("projectId")
    var input struct {
        BomNo       string `json:"bom_no" binding:"required"`
        Version     string `json:"version" binding:"required"`
        Remark      string `json:"remark"`
    }
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    bom, err := h.bomService.CreateProjectBOM(c, projectID, input.BomNo, input.Version, input.Remark)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, bom)
}

// 创建批次级BOM（继承项目BOM）
func (h *Handler) CreateBatchBOM(c *gin.Context) {
    batchID := c.Param("batchId")
    var input struct {
        ParentBOMID string `json:"parent_bom_id" binding:"required"` // 继承的项目BOM
        BomNo       string `json:"bom_no" binding:"required"`
        Version     string `json:"version" binding:"required"`
        Remark      string `json:"remark"`
    }
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    bom, err := h.bomService.CreateBatchBOM(c, batchID, input.ParentBOMID, input.BomNo, input.Version, input.Remark)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, bom)
}

// 展开BOM（合并继承+覆盖）
func (h *Handler) ExpandBOM(c *gin.Context) {
    bomID := c.Param("bomId")
    expanded, err := h.bomService.ExpandBOM(c, bomID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, expanded)
}
```

**Service实现**：`backend-go/internal/service/production/bom_scope.go`

```go
// 创建项目级BOM
func (s *Service) CreateProjectBOM(ctx context.Context, projectID, bomNo, version, remark string) (*model.BOM, error) {
    // 1. 验证项目存在
    project, err := s.getRepo().GetProject(ctx, projectID)
    if err != nil {
        return nil, fmt.Errorf("项目不存在: %w", err)
    }
    
    // 2. 创建BOM，设置scope=project
    bom := &model.BOM{
        ID:         model.NewID(),
        BomNo:      bomNo,
        BomScope:   model.BOMScopeProject,
        ProjectID:  &project.ID,
        Version:    version,
        Status:     "draft",
        Remark:     remark,
    }
    
    if err := s.getRepo().CreateBOM(ctx, bom); err != nil {
        return nil, err
    }
    
    return bom, nil
}

// 创建批次级BOM（继承项目BOM）
func (s *Service) CreateBatchBOM(ctx context.Context, batchID, parentBOMID, bomNo, version, remark string) (*model.BOM, error) {
    // 1. 验证批次存在
    batch, err := s.getRepo().GetBatch(ctx, batchID)
    if err != nil {
        return nil, fmt.Errorf("批次不存在: %w", err)
    }
    
    // 2. 验证父BOM存在且为项目级
    parentBOM, err := s.getRepo().GetBOM(ctx, parentBOMID)
    if err != nil {
        return nil, fmt.Errorf("父BOM不存在: %w", err)
    }
    if parentBOM.BomScope != model.BOMScopeProject {
        return nil, fmt.Errorf("父BOM必须是项目级BOM")
    }
    
    // 3. 创建批次级BOM
    bom := &model.BOM{
        ID:         model.NewID(),
        BomNo:      bomNo,
        BomScope:   model.BOMScopeBatch,
        ProjectID:  &batch.ProjectID,
        BatchID:    &batch.ID,
        Version:    version,
        Status:     "draft",
        Remark:     remark,
    }
    
    if err := s.getRepo().CreateBOM(ctx, bom); err != nil {
        return nil, err
    }
    
    // 4. 创建继承关系
    inheritance := &model.BOMInheritance{
        ID:              model.NewID(),
        ParentBOMID:     parentBOM.ID,
        ChildBOMID:      bom.ID,
        InheritanceType: "full",
    }
    if err := s.getRepo().CreateBOMInheritance(ctx, inheritance); err != nil {
        return nil, err
    }
    
    return bom, nil
}

// 展开BOM（合并继承+覆盖）
func (s *Service) ExpandBOM(ctx context.Context, bomID string) (*ExpandedBOM, error) {
    // 1. 获取BOM
    bom, err := s.getRepo().GetBOM(ctx, bomID)
    if err != nil {
        return nil, err
    }
    
    // 2. 递归获取所有父BOM的物料行
    allItems := make(map[string]*model.BOMItem)
    currentBOM := bom
    
    for {
        // 获取当前BOM的物料行
        items, err := s.getRepo().ListBOMItems(ctx, currentBOM.ID)
        if err != nil {
            return nil, err
        }
        
        // 合并物料行（子BOM覆盖父BOM）
        for _, item := range items {
            if _, exists := allItems[item.MaterialID.String()]; !exists {
                allItems[item.MaterialID.String()] = item
            }
        }
        
        // 查找父BOM
        parent, err := s.getRepo().GetParentBOM(ctx, currentBOM.ID)
        if err != nil || parent == nil {
            break
        }
        currentBOM = parent
    }
    
    // 3. 应用覆盖规则
    overrides, err := s.getRepo().ListBOMOverrides(ctx, bomID)
    if err != nil {
        return nil, err
    }
    
    for _, override := range overrides {
        item, exists := allItems[override.ParentItem.MaterialID.String()]
        if !exists {
            continue
        }
        
        switch override.OverrideType {
        case "replace":
            if override.NewMaterialID != nil {
                item.MaterialID = *override.NewMaterialID
            }
        case "modify":
            if override.NewQuantity != nil {
                item.Quantity = *override.NewQuantity
            }
            if override.NewUnitPrice != nil {
                item.UnitPrice = *override.NewUnitPrice
            }
        case "delete":
            delete(allItems, override.ParentItem.MaterialID.String())
        }
    }
    
    // 4. 返回展开后的BOM
    result := &ExpandedBOM{
        BOM:   bom,
        Items: make([]*model.BOMItem, 0, len(allItems)),
    }
    for _, item := range allItems {
        result.Items = append(result.Items, item)
    }
    
    return result, nil
}

type ExpandedBOM struct {
    BOM   *model.BOM      `json:"bom"`
    Items []*model.BOMItem `json:"items"`
}
```

### 3. 前端界面设计

#### 3.1 新增BOM Scope导航页面

**路由定义**：`frontend-vue/src/router/index.ts`

```typescript
// 三级BOM管理路由
{
    path: 'bom-management',
    name: 'bom-management',
    component: () => import('@/views/bom/BOMManagementView.vue'),
},
{
    path: 'bom-management/project/:projectId',
    name: 'bom-project',
    component: () => import('@/views/bom/ProjectBOMView.vue'),
},
{
    path: 'bom-management/batch/:batchId',
    name: 'bom-batch',
    component: () => import('@/views/bom/BatchBOMView.vue'),
},
{
    path: 'bom-management/product/:productId',
    name: 'bom-product',
    component: () => import('@/views/bom/ProductBOMView.vue'),
},
```

**BOM管理入口页面**：`frontend-vue/src/views/bom/BOMManagementView.vue`

```vue
<template>
  <div class="page">
    <header class="page-header">
      <h2>BOM管理中心</h2>
      <p class="subtitle">三级BOM体系：项目级 → 批次级 → 产品级</p>
    </header>
    
    <div class="scope-cards">
      <!-- 项目级BOM卡片 -->
      <div class="scope-card glass-card" @click="goToProjectBOM">
        <div class="scope-icon">🏗️</div>
        <h3>项目级BOM</h3>
        <p>定义项目总体物料结构和配置规则</p>
        <div class="scope-stats">
          <span>{{ projectBOMCount }} 个项目BOM</span>
        </div>
      </div>
      
      <!-- 批次级BOM卡片 -->
      <div class="scope-card glass-card" @click="goToBatchBOM">
        <div class="scope-icon">📦</div>
        <h3>批次级BOM</h3>
        <p>基于项目BOM，针对批次进行物料调整</p>
        <div class="scope-stats">
          <span>{{ batchBOMCount }} 个批次BOM</span>
        </div>
      </div>
      
      <!-- 产品级BOM卡片 -->
      <div class="scope-card glass-card" @click="goToProductBOM">
        <div class="scope-icon">🔧</div>
        <h3>产品级BOM</h3>
        <p>基于批次BOM，细化到具体产品的制造清单</p>
        <div class="scope-stats">
          <span>{{ productBOMCount }} 个产品BOM</span>
        </div>
      </div>
    </div>
    
    <!-- BOM关联关系图 -->
    <div class="relation-graph glass-card">
      <h3>BOM关联关系</h3>
      <BOMRelationGraph />
    </div>
  </div>
</template>
```

#### 3.2 项目级BOM管理页面

**页面**：`frontend-vue/src/views/bom/ProjectBOMView.vue`

```vue
<template>
  <div class="page">
    <header class="page-header">
      <h2>项目级BOM管理</h2>
      <p class="subtitle">定义项目总体物料结构和配置规则</p>
      <NButton type="primary" @click="createProjectBOM">新建项目BOM</NButton>
    </header>
    
    <!-- 项目选择器 -->
    <div class="filter-bar glass-card">
      <NSelect
        v-model:value="selectedProjectId"
        :options="projectOptions"
        placeholder="选择项目"
        @update:value="loadProjectBOMs"
      />
    </div>
    
    <!-- 项目BOM列表 -->
    <div class="glass-card table-wrap">
      <NDataTable
        :columns="columns"
        :data="projectBOMs"
        :loading="loading"
      />
    </div>
    
    <!-- BOM结构预览 -->
    <div v-if="selectedBOM" class="bom-preview glass-card">
      <h3>BOM结构预览</h3>
      <BOMTreePanel :bom-id="selectedBOM.id" />
    </div>
  </div>
</template>
```

#### 3.3 批次级BOM管理页面（支持继承与覆盖）

**页面**：`frontend-vue/src/views/bom/BatchBOMView.vue`

```vue
<template>
  <div class="page">
    <header class="page-header">
      <h2>批次级BOM管理</h2>
      <p class="subtitle">继承项目BOM，针对批次进行物料调整</p>
      <NButton type="primary" @click="createBatchBOM">新建批次BOM</NButton>
    </header>
    
    <!-- 批次选择器 -->
    <div class="filter-bar glass-card">
      <NSelect
        v-model:value="selectedBatchId"
        :options="batchOptions"
        placeholder="选择批次"
        @update:value="loadBatchBOMs"
      />
    </div>
    
    <!-- 批次BOM列表（显示继承关系） -->
    <div class="glass-card table-wrap">
      <NDataTable
        :columns="columns"
        :data="batchBOMs"
        :loading="loading"
      >
        <template #parentBOM="{ row }">
          <NTag type="info" @click="viewParentBOM(row.parent_bom_id)">
            {{ row.parent_bom_no }}
          </NTag>
        </template>
      </NDataTable>
    </div>
    
    <!-- BOM对比视图（父BOM vs 子BOM） -->
    <div v-if="selectedBOM" class="bom-compare glass-card">
      <h3>BOM继承与覆盖</h3>
      <BOMCompareView
        :parent-bom-id="selectedBOM.parent_bom_id"
        :child-bom-id="selectedBOM.id"
      />
    </div>
  </div>
</template>
```

#### 3.4 BOM Studio适配（Scope切换）

**更新BomStudioView.vue**：`frontend-vue/src/views/production/BomStudioView.vue`

```vue
<template>
  <div class="bom-studio-host" :style="hostStyle">
    <!-- Scope切换器（新增） -->
    <div class="scope-switcher">
      <span class="ss-label">Scope：</span>
      <NSelect
        v-model:value="currentScope"
        :options="scopeOptions"
        size="small"
        style="width: 150px"
        @update:value="switchScope"
      />
      <div class="ss-spacer"></div>
      <span v-if="dirty" class="dirty-indicator">●</span>
      <button class="vs-btn vs-back-btn" @click="goBack">← 返回列表</button>
    </div>
    
    <!-- 版本切换栏 -->
    <div class="version-switcher">
      <!-- 现有版本切换逻辑 -->
    </div>
    
    <iframe ref="frame" :key="iframeKey" :src="iframeSrc" ... />
  </div>
</template>

<script setup lang="ts">
const currentScope = ref<'project' | 'batch' | 'product'>('product')

const scopeOptions = [
  { label: '项目级', value: 'project' },
  { label: '批次级', value: 'batch' },
  { label: '产品级', value: 'product' },
]

function switchScope(scope: 'project' | 'batch' | 'product') {
  currentScope.value = scope
  // 通知iframe切换scope
  postToFrame({ type: 'bom-studio:scope', scope })
}

// iframe加载时发送scope
function onIframeLoad() {
  // ... 现有逻辑 ...
  postToFrame({ type: 'bom-studio:scope', scope: currentScope.value })
}
</script>
```

### 4. 实施计划

#### Phase 1：数据模型与迁移（1-2天）
- [ ] 创建数据库迁移文件 `000050_bom_scope_level.up.sql`
- [ ] 创建数据库迁移文件 `000051_bom_relations.up.sql`
- [ ] 更新Go模型 `extended.go` 和 `bom_relations.go`
- [ ] 执行数据库迁移并验证

#### Phase 2：后端API实现（2-3天）
- [ ] 实现BOM Scope管理Service `bom_scope.go`
- [ ] 实现BOM Scope管理Handler `bom_scope.go`
- [ ] 添加路由定义 `router.go`
- [ ] 实现BOM继承、组装、覆盖API
- [ ] 实现BOM展开API（合并继承+覆盖）
- [ ] 编写单元测试

#### Phase 3：前端界面开发（3-4天）
- [ ] 创建BOM管理中心入口页面 `BOMManagementView.vue`
- [ ] 创建项目级BOM管理页面 `ProjectBOMView.vue`
- [ ] 创建批次级BOM管理页面 `BatchBOMView.vue`
- [ ] 创建产品级BOM管理页面 `ProductBOMView.vue`
- [ ] 添加路由定义 `router/index.ts`
- [ ] 实现BOM对比组件 `BOMCompareView.vue`
- [ ] 实现BOM关联关系图组件 `BOMRelationGraph.vue`

#### Phase 4：BOM Studio适配（1-2天）
- [ ] 更新 `BomStudioView.vue` 添加Scope切换器
- [ ] 更新 `bom-studio-v3.html` 支持Scope参数
- [ ] 根据Scope动态调整可编辑字段和UI布局
- [ ] 测试不同Scope下的编辑功能

#### Phase 5：集成测试与优化（1-2天）
- [ ] 端到端测试：创建项目BOM → 继承为批次BOM → 覆盖物料 → 展开验证
- [ ] 性能优化：BOM展开算法优化（避免递归过深）
- [ ] UI/UX优化：根据用户反馈调整界面
- [ ] 文档更新：API文档、用户手册

### 5. 验证方案

#### 5.1 功能验证
1. **创建项目级BOM**：选择项目，创建BOM，添加物料行
2. **继承为批次BOM**：选择批次，基于项目BOM创建批次BOM，验证物料行继承
3. **覆盖物料**：在批次BOM中修改/替换/删除物料行，验证覆盖生效
4. **展开BOM**：调用展开API，验证合并后的完整BOM结构
5. **组装BOM**：创建项目BOM，关联多个批次BOM，验证组装关系

#### 5.2 界面验证
1. **BOM管理中心**：三级BOM卡片展示正确，点击跳转正常
2. **项目级BOM页面**：项目选择器正常，BOM列表展示正确
3. **批次级BOM页面**：批次选择器正常，继承关系展示正确，对比视图正常
4. **BOM Studio**：Scope切换正常，不同Scope下UI适配正确

#### 5.3 性能验证
1. **BOM展开性能**：测试1000+物料行的BOM展开时间 < 1秒
2. **递归深度**：测试5层继承关系的展开性能
3. **并发查询**：测试100并发查询BOM列表的响应时间

---

## 关键文件清单

### 后端
- `database/migrations/000050_bom_scope_level.up.sql` - Scope字段迁移
- `database/migrations/000051_bom_relations.up.sql` - 关联表迁移
- `backend-go/internal/model/extended.go` - BOM模型更新
- `backend-go/internal/model/bom_relations.go` - 关联模型新增
- `backend-go/internal/service/production/bom_scope.go` - Scope Service
- `backend-go/internal/api/handler/bom_scope.go` - Scope Handler
- `backend-go/internal/api/router/router.go` - 路由更新

### 前端
- `frontend-vue/src/views/bom/BOMManagementView.vue` - BOM管理中心
- `frontend-vue/src/views/bom/ProjectBOMView.vue` - 项目级BOM
- `frontend-vue/src/views/bom/BatchBOMView.vue` - 批次级BOM
- `frontend-vue/src/views/bom/ProductBOMView.vue` - 产品级BOM
- `frontend-vue/src/views/bom/components/BOMCompareView.vue` - BOM对比
- `frontend-vue/src/views/bom/components/BOMRelationGraph.vue` - 关联图
- `frontend-vue/src/views/production/BomStudioView.vue` - Studio适配
- `frontend-vue/src/router/index.ts` - 路由更新

---

## 风险与应对

### 风险1：数据迁移复杂性
**问题**：现有BOM数据需要回填bom_scope字段，可能影响现有功能  
**应对**：
- 迁移脚本提供回滚方案
- 先在测试环境验证
- 默认值设置为'product'，保持向后兼容

### 风险2：BOM展开性能
**问题**：多层继承+覆盖的BOM展开可能性能较差  
**应对**：
- 使用缓存机制缓存展开结果
- 限制继承深度（最多5层）
- 异步展开，前端显示加载状态

### 风险3：UI复杂度增加
**问题**：三级BOM管理界面可能过于复杂  
**应对**：
- 采用渐进式展示，默认只显示产品级
- 提供清晰的面包屑导航
- 添加引导教程

---

## 总结

本方案通过引入显式的`bom_scope`字段和BOM关联表，构建了清晰的三级BOM体系。采用"继承+覆盖"的关联模式，支持项目级→批次级→产品级的BOM演进。前端通过BOM管理中心统一入口，配合BOM Studio的Scope适配，提供完整的三级BOM管理能力。

实施周期预计7-10天，分5个阶段推进，每个阶段都有明确的交付物和验证标准。
