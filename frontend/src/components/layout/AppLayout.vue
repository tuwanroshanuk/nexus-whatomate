<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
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
import ActiveCallPanel from '@/components/calling/ActiveCallPanel.vue'
import { ScrollToTop } from '@/components/shared'
import { navigationSections, type NavSection } from './navigation'

useI18n() // Enable $t() in template

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const sidebarCollapsed = ref(false)
const desktop = useMediaQuery('(min-width: 768px)')
const isCollapsed = computed(() => desktop.value && sidebarCollapsed.value)
const isMobileMenuOpen = ref(false)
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
      if (item.childPermissions && item.permission && !authStore.hasPermission(item.permission, 'read') && filteredChildren?.length) {
        effectivePath = filteredChildren[0].path
      }

      const originalPath = item.path
      const isActive = originalPath === '/'
        ? route.name === 'dashboard'
        : originalPath === '/chat'
          ? route.name === 'chat' || route.name === 'chat-conversation'
          : route.path.startsWith(originalPath)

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
      items: filterItems(section.items)
    }))
    .filter(section => section.items.length > 0)
})

const handleLogout = async () => {
  await authStore.logout()
  router.push('/login')
}
</script>

<template>
  <div class="workspace-shell flex h-dvh bg-background" @keydown.esc="isMobileMenuOpen = false">
    <a href="#main-content" class="skip-link">{{ $t('nav.skipToMain') }}</a>
    <header class="workspace-mobile-header">
      <RouterLink to="/" class="text-foreground"><CodaitBrand /></RouterLink>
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
        <Button
          variant="ghost"
          size="icon-sm"
          class="workspace-sidebar-toggle hidden md:inline-flex"
          :aria-label="isCollapsed ? $t('nav.expandSidebar') : $t('nav.collapseSidebar')"
          :aria-expanded="!isCollapsed"
          @click="sidebarCollapsed = !sidebarCollapsed"
        >
          <ChevronRight v-if="isCollapsed" />
          <ChevronLeft v-else />
        </Button>
      </div>

      <OrganizationSwitcher :collapsed="isCollapsed" />

      <ScrollArea orientation="vertical" class="min-h-0 flex-1">
        <nav class="workspace-navigation" :aria-label="$t('workspace.navigation')">
          <section v-for="section in navSections" :key="section.label" class="workspace-nav-group">
            <h2 v-if="section.label && !isCollapsed" class="workspace-nav-label">{{ $t(section.label) }}</h2>
            <div v-for="item in section.items" :key="item.path">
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
      <UserMenu :collapsed="isCollapsed" @logout="handleLogout" />
    </aside>

    <main id="main-content" class="workspace-main min-w-0 flex-1 overflow-hidden bg-background" :inert="isMobileMenuOpen">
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
