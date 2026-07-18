import { computed } from 'vue'
import type { BOMItemTreeNode } from '@/stores/bomStudio'

export interface MaterialStat {
  code: string
  name: string
  spec: string
  totalQuantity: number
  occurrenceCount: number
  totalLeadTime: number
  maxLeadTime: number
  avgScrapRate: number
  makeOrBuy: string
  unit: string
  isKeyPart: boolean
  isCritical: boolean
}

export interface BOMRecommendation {
  type: 'duplicate' | 'long_lead_time' | 'high_scrap_rate' | 'low_stock_critical' | 'common_pattern' | 'subsystem_imbalance' | 'empty_subsystem'
  severity: 'info' | 'warning' | 'error'
  title: string
  description: string
  targetCode?: string
  targetName?: string
  suggestion?: string
  data?: Record<string, any>
}

export function useBomRecommendations(tree: () => BOMItemTreeNode | null | undefined) {
  const stats = computed(() => collectStats(tree()))

  const recommendations = computed<BOMRecommendation[]>(() => {
    const t = tree()
    if (!t) return []
    const recs: BOMRecommendation[] = []
    const allStats = stats.value

    const duplicateCodes = Object.values(allStats).filter(s => s.occurrenceCount > 1)
    if (duplicateCodes.length > 0) {
      for (const dup of duplicateCodes.slice(0, 5)) {
        recs.push({
          type: 'duplicate',
          severity: 'info',
          title: `物料 ${dup.code} 重复出现 ${dup.occurrenceCount} 次`,
          description: `共使用 ${dup.totalQuantity} ${dup.unit}，制作方式：${dup.makeOrBuy === 'make' ? '自制' : (dup.makeOrBuy === 'buy' ? '外购' : '—')}`,
          targetCode: dup.code,
          targetName: dup.name,
          suggestion: '可考虑在子级 BOM 中通过父项引用复用，减少维护成本',
          data: { count: dup.occurrenceCount, qty: dup.totalQuantity },
        })
      }
    }

    const sortedByLeadTime = Object.values(allStats).sort((a, b) => b.maxLeadTime - a.maxLeadTime)
    const top3Lead = sortedByLeadTime.filter(s => s.maxLeadTime > 14).slice(0, 3)
    if (top3Lead.length) {
      for (const item of top3Lead) {
        recs.push({
          type: 'long_lead_time',
          severity: item.maxLeadTime > 21 ? 'warning' : 'info',
          title: `物料 ${item.code} 提前期较长（${item.maxLeadTime} 天）`,
          description: `${item.name} · ${item.makeOrBuy === 'make' ? '自制件' : '外购件'} · 提前期 ${item.maxLeadTime} 天`,
          targetCode: item.code,
          targetName: item.name,
          suggestion: item.makeOrBuy === 'buy' ? '建议提前下单或寻找备选供应商以缩短采购周期' : '建议优化排产计划或增加在制品缓冲',
          data: { leadTime: item.maxLeadTime, makeOrBuy: item.makeOrBuy },
        })
      }
    }

    const highScrapItems = Object.values(allStats).filter(s => s.avgScrapRate > 0.03)
    if (highScrapItems.length > 0) {
      for (const item of highScrapItems.slice(0, 3)) {
        recs.push({
          type: 'high_scrap_rate',
          severity: item.avgScrapRate > 0.05 ? 'warning' : 'info',
          title: `物料 ${item.code} 损耗率偏高（${(item.avgScrapRate * 100).toFixed(1)}%）`,
          description: `${item.name} · 工艺损耗率 ${(item.avgScrapRate * 100).toFixed(1)}%`,
          targetCode: item.code,
          targetName: item.name,
          suggestion: '建议评估工艺方案是否需要优化，或考虑替代工艺/材料以降低损耗',
          data: { scrapRate: item.avgScrapRate },
        })
      }
    }

    const criticalNoKey = Object.values(allStats).filter(s => s.isCritical && s.occurrenceCount === 1)
    if (criticalNoKey.length > 0) {
      for (const item of criticalNoKey.slice(0, 3)) {
        recs.push({
          type: 'low_stock_critical',
          severity: 'warning',
          title: `重要物料 ${item.code} 仅出现 1 次`,
          description: `${item.name} · ${item.makeOrBuy === 'make' ? '自制件' : '外购件'} · 提前期 ${item.maxLeadTime} 天`,
          targetCode: item.code,
          targetName: item.name,
          suggestion: '建议检查备货策略或增加备选供应商',
          data: { code: item.code, leadTime: item.maxLeadTime },
        })
      }
    }

    if (t.children?.length) {
      const subsystems = t.children.filter(c => c.node_type === 'subsystem')
      if (subsystems.length > 1) {
        const sizes = subsystems.map(s => countNodes(s))
        const max = Math.max(...sizes)
        const min = Math.min(...sizes)
        if (max > 0 && min > 0 && max / min > 3) {
          const largest = subsystems[sizes.indexOf(max)]
          const smallest = subsystems[sizes.indexOf(min)]
          recs.push({
            type: 'subsystem_imbalance',
            severity: 'info',
            title: `子系统规模不均衡（${sizes.sort((a, b) => a - b).join(' / ')} 项）`,
            description: `${largest.name || largest.code}（${max} 项）vs ${smallest.name || smallest.code}（${min} 项）`,
            suggestion: '考虑拆分最大子系统或合并最小子系统，以获得更好的均衡性',
            data: { subsystems: subsystems.map((s, i) => ({ name: s.name || s.code, count: sizes[i] })) },
          })
        }
      }
    }

    if (t.children?.length) {
      const emptySubsystems = t.children.filter(c => c.node_type === 'subsystem' && (!c.children || c.children.length === 0))
      if (emptySubsystems.length > 0) {
        for (const emp of emptySubsystems.slice(0, 3)) {
          recs.push({
            type: 'empty_subsystem',
            severity: 'warning',
            title: `空子系统：${emp.name || emp.code}`,
            description: `该子系统未包含任何物料项`,
            targetCode: emp.code,
            targetName: emp.name,
            suggestion: '建议补充物料或移除该空子系统',
            data: { id: emp.id },
          })
        }
      }
    }

    return recs
  })

  const materialSummary = computed(() => {
    const allStats = Object.values(stats.value)
    return {
      totalMaterials: allStats.length,
      keyMaterials: allStats.filter(s => s.isKeyPart).length,
      criticalMaterials: allStats.filter(s => s.isCritical).length,
      avgLeadTime: allStats.length > 0 ? Math.round(allStats.reduce((sum, s) => sum + s.maxLeadTime, 0) / allStats.length) : 0,
    }
  })

  return {
    stats,
    recommendations,
    materialSummary,
  }
}

function countNodes(node: BOMItemTreeNode): number {
  let count = 1
  for (const child of node.children || []) {
    count += countNodes(child)
  }
  return count
}

function collectStats(root: BOMItemTreeNode | null | undefined): Record<string, MaterialStat> {
  const map: Record<string, MaterialStat> = {}
  if (!root) return map

  function walk(node: BOMItemTreeNode) {
    if (node.node_type === 'root' || node.node_type === 'subsystem') {
      if (node.children?.length) {
        for (const c of node.children) walk(c)
      }
      return
    }
    const key = node.code || node.id
    if (!key) return
    if (!map[key]) {
      map[key] = {
        code: node.code || '',
        name: node.name || '',
        spec: node.spec || '',
        totalQuantity: 0,
        occurrenceCount: 0,
        totalLeadTime: 0,
        maxLeadTime: node.lead_time_days || 0,
        avgScrapRate: 0,
        makeOrBuy: node.make_or_buy || '',
        unit: node.unit || '件',
        isKeyPart: !!node.is_key_part,
        isCritical: !!node.is_critical,
      }
    }
    map[key].totalQuantity += (node.quantity || 0)
    map[key].occurrenceCount += 1
    map[key].totalLeadTime += (node.lead_time_days || 0) * (node.quantity || 1)
    map[key].maxLeadTime = Math.max(map[key].maxLeadTime, node.lead_time_days || 0)
    if (node.scrap_rate !== undefined) {
      const prev = map[key].avgScrapRate
      const count = map[key].occurrenceCount
      map[key].avgScrapRate = (prev * (count - 1) + node.scrap_rate) / count
    }
    if (node.children?.length) {
      for (const c of node.children) walk(c)
    }
  }

  walk(root)
  return map
}
