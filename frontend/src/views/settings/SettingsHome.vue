<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpRight, Search } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { navigationSections } from '@/components/layout/navigation'

const { t } = useI18n()
const auth = useAuthStore()
const search = ref('')
const groups = [
  { title: 'Workspace', paths: ['general', 'accounts', 'chatbot'] },
  { title: 'People and access', paths: ['users', 'teams', 'roles', 'sso'] },
  { title: 'Customer tools', paths: ['contacts', 'tags', 'canned-responses'] },
  { title: 'Integrations and activity', paths: ['api-keys', 'webhooks', 'custom-actions', 'audit-logs'] },
]
const pages = navigationSections.flatMap((s) => s.items).find((i) => i.path === '/settings')?.children || []
const visible = computed(() =>
  groups
    .map((group) => ({
      ...group,
      pages: pages.filter(
        (p) =>
          group.paths.includes(p.path.split('/').pop() || '') &&
          (!p.permission || auth.hasPermission(p.permission, 'read')) &&
          t(p.name).toLocaleLowerCase().includes(search.value.trim().toLocaleLowerCase()),
      ),
    }))
    .filter((g) => g.pages.length),
)
</script>

<template>
  <div class="h-full overflow-auto">
    <div class="mx-auto max-w-6xl px-5 py-8 md:px-12 md:py-12">
      <header class="flex flex-wrap items-end justify-between gap-6 border-b pb-7">
        <div>
          <h1 class="text-5xl">{{ t('nav.settings') }}</h1>
          <p class="mt-2 text-sm text-muted-foreground">
            Manage this workspace, its members and connected services.
          </p>
        </div>
        <label class="flex w-full items-center gap-3 border bg-background px-4 py-3 md:max-w-sm">
          <Search class="size-4 text-muted-foreground" />
          <input
            v-model="search"
            type="search"
            aria-label="Find a setting"
            placeholder="Find a setting"
            class="w-full bg-transparent text-sm"
          />
        </label>
      </header>
      <section v-for="group in visible" :key="group.title" class="mt-8">
        <h2 class="mb-3 text-xl">{{ group.title }}</h2>
        <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          <RouterLink
            v-for="page in group.pages"
            :key="page.path"
            :to="page.path"
            class="group flex items-center gap-4 border bg-background p-5 text-sm font-medium hover:border-primary focus-visible:ring-2 focus-visible:ring-primary"
          >
            <component :is="page.icon" class="size-5 text-primary" />
            {{ t(page.name) }}
            <ArrowUpRight class="ml-auto size-4 text-muted-foreground group-hover:text-primary" />
          </RouterLink>
        </div>
      </section>
      <p v-if="!visible.length" class="py-10 text-muted-foreground">
        No matching settings are available for your role.
      </p>
    </div>
  </div>
</template>
