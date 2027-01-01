<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { onClickOutside, useEventListener } from '@vueuse/core'
import { Search, Bell, LayoutGrid, CalendarDays } from 'lucide-vue-next'
import type { NavSection, NavItem } from './navigation'
import UserMenu from './UserMenu.vue'
const props = defineProps<{ sections: NavSection[] }>()
defineEmits<{ logout: [] }>()
const { t } = useI18n()
const router = useRouter()
const query = ref('')
const root = ref<HTMLElement>()
const field = ref<HTMLInputElement>()
const show = ref(false)
const index = ref(0)
const choices = computed(() => {
  const destinations = new Map<string, NavItem>()
  for (const section of props.sections)
    for (const item of section.items) {
      destinations.set(item.path, item)
      for (const sub of item.children || []) destinations.set(sub.path, sub)
    }
  if (destinations.has('/boards'))
    destinations.set('/boards?tab=calendar', {
      name: 'Calendar',
      path: '/boards?tab=calendar',
      icon: CalendarDays,
    })
  return destinations
})
const label = (item: NavItem) => (item.name === 'Calendar' ? item.name : t(item.name))
const results = computed(() =>
  Array.from(choices.value.values()).filter((item) =>
    (label(item) + ' ' + item.path).toLowerCase().includes(query.value.trim().toLowerCase()),
  ),
)
function onInput() {
  index.value = 0
  show.value = true
}
function choose(i: number) {
  index.value = i
  enter()
}
function close() {
  show.value = false
  query.value = ''
  index.value = 0
  field.value?.blur()
}
onClickOutside(root, close)
function reveal() {
  show.value = true
  field.value?.focus()
}
useEventListener(window, 'keydown', (e) => {
  if (e.key.toLowerCase() === 'k' && (e.ctrlKey || e.metaKey) && !document.querySelector('[role=dialog]')) {
    e.preventDefault()
    reveal()
  }
})
function step(by: number) {
  if (!results.value.length) return
  index.value = (index.value + by + results.value.length) % results.value.length
  document.getElementById('jump-' + index.value)?.scrollIntoView({ block: 'nearest' })
}
function enter() {
  const d = results.value[index.value]
  if (d) {
    close()
    void router.push(d.path)
  }
}
</script>
<template>
  <header class="workspace-bar" @keydown.esc="close">
    <div
      ref="root"
      class="jump"
      @focusout="
        (e) => {
          if (e.relatedTarget && !root?.contains(e.relatedTarget as Node)) close()
        }
      "
    >
      <Search class="size-[18px]" />
      <input
        ref="field"
        v-model="query"
        type="search"
        role="combobox"
        aria-autocomplete="list"
        aria-label="Search workspace pages"
        placeholder="Search workspace pages"
        :aria-expanded="show"
        aria-controls="jump-list"
        :aria-activedescendant="show && results.length ? 'jump-' + index : undefined"
        @focus="show = true"
        @click="show = true"
        @input="onInput"
        @keydown.down.prevent="step(1)"
        @keydown.up.prevent="step(-1)"
        @keydown.enter.prevent="enter"
      />
      <kbd>Ctrl K</kbd>
      <Transition name="jump"
        ><div v-if="show" id="jump-list" role="listbox">
          <button
            v-for="(item, i) in results"
            :id="'jump-' + i"
            :key="item.path"
            type="button"
            tabindex="-1"
            role="option"
            :aria-selected="index === i"
            @mousemove="index = i"
            @mousedown.prevent
            @click="choose(i)"
          >
            <component :is="item.icon" class="size-4" /> {{ label(item) }}
            <span v-if="item.path.startsWith('/settings/')" class="ml-auto text-xs text-muted-foreground">{{
              t('nav.settings')
            }}</span>
          </button>
          <p v-if="!results.length" class="p-3 text-sm">No matching pages</p>
        </div></Transition
      >
    </div>
    <nav class="flex items-center gap-2" aria-label="Workspace shortcuts">
      <RouterLink
        v-if="choices.has('/settings')"
        class="icon"
        to="/settings"
        title="Workspace settings"
        aria-label="Workspace settings"
        ><LayoutGrid
      /></RouterLink>
      <RouterLink
        v-if="choices.has('/chat')"
        class="icon"
        to="/chat?view=unread"
        aria-label="Unread conversations"
        title="Unread conversations"
        ><Bell
      /></RouterLink>
      <UserMenu collapsed @logout="$emit('logout')" />
    </nav>
  </header>
</template>
<style scoped>
.workspace-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 10px clamp(18px, 2.4vw, 36px);
  background: hsl(var(--card));
  border-bottom: 1px solid hsl(var(--border));
  flex: none;
}
.jump {
  display: flex;
  align-items: center;
  gap: 12px;
  position: relative;
  border: 1px solid hsl(var(--input));
  color: hsl(var(--muted-foreground));
  border-radius: 8px;
  padding: 0 13px;
  width: min(740px, 76%);
  height: 40px;
}
.jump:focus-within {
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 3px hsl(var(--primary) / 0.09);
}
.jump input {
  flex: 1;
  color: hsl(var(--foreground));
  background: transparent;
  outline: none;
  font-size: 14px;
  min-width: 0;
}
.jump kbd {
  border-radius: 4px;
  background: hsl(var(--muted));
  padding: 3px 6px;
  font: 12px system-ui;
}
#jump-list {
  position: absolute;
  top: calc(100% + 7px);
  left: 0;
  right: 0;
  z-index: 60;
  border: 1px solid hsl(var(--border));
  padding: 6px;
  background: hsl(var(--card));
  border-radius: 10px;
  max-height: min(56vh, 440px);
  overflow-y: auto;
  box-shadow: 0 14px 40px #041c481f;
}
#jump-list button,
.icon {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  color: hsl(var(--foreground));
  border-radius: 6px;
  font-size: 14px;
  padding: 9px 12px;
}
#jump-list button[aria-selected='true'],
.icon:hover {
  color: hsl(var(--primary));
  background: hsl(var(--muted));
}
.icon {
  width: 36px;
  height: 36px;
  padding: 8px;
}
.jump-enter-active,
.jump-leave-active {
  transition:
    opacity 0.16s,
    transform 0.2s var(--settle);
}
.jump-enter-from,
.jump-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}
.workspace-bar :deep(.workspace-profile) {
  padding: 0;
}
.workspace-bar :deep(.workspace-profile button) {
  padding: 0 0 0 6px;
}
.workspace-bar :deep(.profile-initials) {
  background: #ffe79b;
  color: #101e49;
}
</style>
