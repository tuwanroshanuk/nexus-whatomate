<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useMediaQuery, useStorage } from '@vueuse/core'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Menu,
  X
} from 'lucide-vue-next'
import { wsService } from '@/services/websocket'
import { authService } from '@/services/api'
import CodaitBrand from './CodaitBrand.vue'
import OrganizationSwitcher from './OrganizationSwitcher.vue'
import UserMenu from './UserMenu.vue'
import WorkspaceToolbar from './WorkspaceToolbar.vue'
import '@/assets/workspace.css'
import ActiveCallPanel from '@/components/calling/ActiveCallPanel.vue'
import { ScrollToTop } from '@/components/shared'
import { navigationSections, type NavSection } from './navigation'

useI18n() // Enable $t() in template

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const sidebarCollapsed = useStorage('codait-sidebar-collapsed', false)
const desktop = useMediaQuery('(min-width: 1121px)')
const isCollapsed = computed(() => desktop.value && sidebarCollapsed.value)
const smallScreen = useMediaQuery('(max-width: 820px)')
const isThread = computed(() => smallScreen.value && route.name === 'chat-conversation' && !!route.params.contactId)
const isMobileMenuOpen = ref(false)
const hasToolbar = computed(() => desktop.value && route.name !== 'chat-conversation' && route.name !== 'chat')
watch(() => route.path, () => { isMobileMenuOpen.value = false })
watch(desktop, (isDesktop) => { if (isDesktop) isMobileMenuOpen.value = false })

// Refresh user data and connect WebSocket on mount
onMounted(() => {
  if (authStore.isAuthenticated) {
    // Fetch fresh permissions in background (non-destructive — interceptor handles 401)
    authStore.refreshUserData()

    wsService.connect(async () => {
      try {
        const resp = await authService.getWSToken()
        return resp.data.data.token
      } catch {
        return null
      }
    })
  }
})

function filterItems(items: NavSection['items']) {
  return items
    .filter(item => {
      if (item.childPermissions) {
        return item.childPermissions.some(p => authStore.hasPermission(p, 'read'))
      }
      return !item.permission || authStore.hasPermission(item.permission, 'read')
    })
    .map(item => {
      const filteredChildren = item.children?.filter(
        child => !child.permission || authStore.hasPermission(child.permission, 'read')
      )

      let effectivePath = item.path
      if (item.path !== '/settings' && item.childPermissions && item.permission && !authStore.hasPermission(item.permission, 'read') && filteredChildren?.length) {
        effectivePath = filteredChildren[0].path
      }

      const originalPath = item.path
      const isActive = originalPath === '/'
        ? route.name === 'dashboard'
        : originalPath === '/chat'
          ? route.name === 'chat' || route.name === 'chat-conversation'
          : route.path.startsWith(originalPath) && !(originalPath === '/settings' && route.path.startsWith('/settings/contacts'))

      return {
        ...item,
        path: effectivePath,
        active: isActive,
        children: filteredChildren
      }
    })
}

// Filter navigation sections based on user permissions
const navSections = computed(() => {
  return navigationSections
    .map(section => ({
      ...section,
      pinBottom: section.pinBottom,
      items: filterItems(section.items)
    }))
    .filter(section => section.items.length > 0)
})

const folded = useStorage<string[]>('one-folded-sections', [])
function toggleSection(label: string) {
  folded.value = folded.value.includes(label)
    ? folded.value.filter(key => key !== label)
    : [...folded.value, label]
}
watch(() => route.path, () => {
  const current = navSections.value.find(group => group.items.some(item => item.active))
  if (current && folded.value.includes(current.label)) toggleSection(current.label)
})

const handleLogout = async () => {
  await authStore.logout()
  router.push('/login')
}
</script>

<template>
  <div class="workspace-shell flex h-dvh bg-background" @keydown.esc="isMobileMenuOpen = false">
    <a href="#main-content" class="skip-link">{{ $t('nav.skipToMain') }}</a>
    <header v-if="!isMobileMenuOpen && !isThread" class="workspace-mobile-header">
      <Button
        variant="ghost"
        size="icon"
        :aria-label="isMobileMenuOpen ? $t('workspace.closeNavigation') : $t('workspace.openNavigation')"
        :aria-expanded="isMobileMenuOpen"
        aria-controls="workspace-navigation"
        @click="isMobileMenuOpen = !isMobileMenuOpen"
      >
        <X v-if="isMobileMenuOpen" />
        <Menu v-else />
      </Button>
      <RouterLink class="workspace-brand-link" to="/"><CodaitBrand /></RouterLink>
    </header>
    <Transition name="workspace-overlay">
      <div v-if="isMobileMenuOpen" class="workspace-overlay" @click="isMobileMenuOpen = false" />
    </Transition>

    <aside
      id="workspace-navigation"
      class="workspace-sidebar"
      :class="{ 'is-open': isMobileMenuOpen, 'is-collapsed': isCollapsed }"
      :inert="!desktop && !isMobileMenuOpen"
    >
      <div class="workspace-sidebar-heading">
        <RouterLink to="/" class="workspace-brand-link" @click="isMobileMenuOpen = false">
          <CodaitBrand :compact="isCollapsed" />
        </RouterLink>
        <button v-if="!desktop" type="button" class="grid size-9 place-items-center rounded-full hover:bg-white/15" :aria-label="$t('workspace.closeNavigation')" @click="isMobileMenuOpen = false"><X class="size-5" /></button>

      </div>

      <OrganizationSwitcher :collapsed="isCollapsed" />

      <ScrollArea orientation="vertical" class="min-h-0 flex-1">
        <nav class="workspace-navigation" :aria-label="$t('workspace.navigation')">
          <section v-for="section in navSections.filter(group => !group.pinBottom)" :key="section.label" class="workspace-nav-group">
            <button v-if="section.label && !isCollapsed" class="workspace-nav-label" :aria-expanded="!folded.includes(section.label)" @click="toggleSection(section.label)">
              {{ $t(section.label) }}<ChevronDown class="size-3.5" :class="folded.includes(section.label) && '-rotate-90'" />
            </button>
            <div v-for="item in section.items" v-show="isCollapsed || !folded.includes(section.label)" :key="item.path">
              <RouterLink
                :to="item.path"
                class="workspace-nav-link"
                :data-active="item.active"
                :aria-current="route.path === item.path ? 'page' : undefined"
                :title="isCollapsed ? $t(item.name) : undefined"
                @click="isMobileMenuOpen = false"
              >
                <component :is="item.icon" class="size-[17px] shrink-0" aria-hidden="true" />
                <span :class="isCollapsed && 'sr-only'">{{ $t(item.name) }}</span>
              </RouterLink>
              <div v-if="item.active && item.children?.length && !isCollapsed" class="workspace-nav-children">
                <RouterLink
                  v-for="child in item.children.filter(child => child.path !== item.path)"
                  :key="child.path"
                  :to="child.path"
                  class="workspace-nav-link"
                  :data-active="route.path === child.path || route.path.startsWith(child.path + '/')"
                  :aria-current="route.path === child.path ? 'page' : undefined"
                >
                  <component :is="child.icon" class="size-4 shrink-0" aria-hidden="true" />
                  <span>{{ $t(child.name) }}</span>
                </RouterLink>
              </div>
            </div>
          </section>
        </nav>
      </ScrollArea>
      <nav class="workspace-account" :aria-label="$t('userMenu.myAccount')">
        <button v-if="desktop" type="button" class="workspace-nav-link fold-sidebar w-full" :aria-expanded="!isCollapsed" :aria-label="isCollapsed ? $t('nav.expandSidebar') : $t('nav.collapseSidebar')" @click="sidebarCollapsed = !sidebarCollapsed">
          <component :is="isCollapsed ? ChevronRight : ChevronLeft" class="size-[18px]" />
          <span v-if="!isCollapsed">{{ isCollapsed ? $t('workspace.expand') : $t('workspace.collapse') }}</span>
        </button>
        <template v-for="section in navSections.filter(group => group.pinBottom)" :key="section.label">
          <RouterLink v-for="item in section.items" :key="item.path" :to="item.path" @click="isMobileMenuOpen = false" class="workspace-nav-link" :data-active="item.active" :aria-label="$t(item.name)">
            <component :is="item.icon" class="size-[18px]" />
            <span v-if="!isCollapsed">{{ $t(item.name) }}</span>
          </RouterLink>
        </template>
      </nav>
      <UserMenu v-if="!hasToolbar" :collapsed="isCollapsed" @logout="handleLogout" />
    </aside>

    <main id="main-content" :class="{ 'is-thread': isThread, 'settings-area': route.path.startsWith('/settings') }" class="workspace-main flex flex-col min-w-0 flex-1 overflow-hidden bg-background" :inert="isMobileMenuOpen">
      <WorkspaceToolbar v-if="hasToolbar" :sections="navSections" @logout="handleLogout" />
      <RouterLink v-if="route.path.startsWith('/settings/')" to="/settings" class="settings-return">
        <ChevronLeft class="size-4" /> All settings
      </RouterLink>
      <RouterView v-slot="{ Component, route: viewRoute }">
        <Transition name="page" mode="out-in">
          <component :is="Component" :key="viewRoute.meta.stableKey ? String(viewRoute.name) : viewRoute.path" />
        </Transition>
      </RouterView>
      <ScrollToTop />
    </main>
    <ActiveCallPanel />
  </div>
</template>
