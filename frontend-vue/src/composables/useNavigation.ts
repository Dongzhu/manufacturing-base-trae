import { ref } from 'vue'

import { getNavigationMenus, type NavigationMenuItem } from '@/api/config'

import { buildNavSections, type NavMenuItem, type NavSection } from '@/config/processFlow'



const loaded = ref(false)

const fromApi = ref(false)

const navSections = ref<NavSection[]>(buildNavSections())



function mapMenuItem(m: NavigationMenuItem): NavMenuItem {

  return {

    key: m.code,

    label: m.name,

    icon: m.icon,

    children: m.children?.filter((c) => c.isActive !== false).sort((a, b) => a.sortOrder - b.sortOrder).map(mapMenuItem),

  }

}



/** 将 DB 导航树转为侧栏 NavSection（智能层级合并模式） */

export function dbMenusToNavSections(menus: NavigationMenuItem[]): NavSection[] {

  const active = menus.filter((m) => m.isActive !== false).sort((a, b) => a.sortOrder - b.sortOrder)

  const sections: NavSection[] = []



  for (const m of active) {

    if (m.isGroup && m.children?.length) {

      const filteredChildren = m.children.filter((c) => c.isActive !== false).sort((a, b) => a.sortOrder - b.sortOrder)

      const mappedChildren = filteredChildren.map(mapMenuItem)

      if (mappedChildren.length === 1 && mappedChildren[0].label === m.name) {

        sections.push({

          type: 'item',

          key: mappedChildren[0].key,

          label: mappedChildren[0].label,

          icon: mappedChildren[0].icon,

        })

      } else {

        sections.push({

          type: 'group',

          key: m.code,

          label: m.name,

          icon: m.icon,

          children: mappedChildren,

        })

      }

    } else if (m.path || m.code === 'dashboard' || m.code === 'settings') {

      sections.push({ type: 'item', key: m.code, label: m.name, icon: m.icon })

    }

  }

  return sections

}



/**
 * 合并 DB 配置与工序驱动导航：
 * - 九步工序分组始终保留（核心业务 UX）
 * - DB 模块分组作为补充入口
 * - 支撑/系统分组优先 fallback，DB 可覆盖 dashboard/settings
 */

function mergeNavSections(dbSections: NavSection[], fallback: NavSection[]): NavSection[] {
  if (!dbSections.length) return fallback

  const dashFromDb = dbSections.find((s) => s.key === 'dashboard')
  const dashFallback = fallback.find((s) => s.key === 'dashboard')
  const dbModuleGroups = dbSections.filter((s) => s.type === 'group')

  const fallbackBusinessGroups = fallback.filter(
    (s) => s.type === 'group' && !['nav-group-support', 'nav-group-system'].includes(s.key),
  )
  const support = fallback.filter(
    (s) => s.key === 'nav-group-support' || s.key === 'nav-group-system' || s.type === 'divider',
  )

  const result: NavSection[] = [
    dashFromDb ?? dashFallback ?? { type: 'item', key: 'dashboard', label: '智能驾驶舱', icon: '🏠'},
    { type: 'divider', key: 'nav-div-merged-process' },
  ]

  const businessGroups = dbModuleGroups.length > 0 ? dbModuleGroups : fallbackBusinessGroups
  if (businessGroups.length) {
    result.push(...businessGroups)
  }

  result.push(...support.filter((s) => s.key !== 'dashboard'))

  return result
}



export function useNavigation() {
  async function load() {
    try {
      const menus = await getNavigationMenus()
      if (menus?.length) {
        const dbSections = dbMenusToNavSections(menus)
        navSections.value = mergeNavSections(dbSections, buildNavSections())
        fromApi.value = true
      }
    } catch {
      navSections.value = buildNavSections()
      fromApi.value = false
    } finally {
      loaded.value = true
    }
  }

  navSections.value = buildNavSections()
  loaded.value = true
return { navSections, loaded, fromApi, reload: load }
}


