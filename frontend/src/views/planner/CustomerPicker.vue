<script setup lang="ts">
import { ref, watch } from 'vue'
import { contactsService } from '@/services/api'
import type { Contact } from '@/stores/contacts'

const contact = defineModel<Contact | null>({ required: true })
const search = ref('')
const results = ref<Contact[]>([])
const state = ref('')
watch(
  [search, contact],
  ([term, selected], _, clean) => {
    if (selected) return
    state.value = 'Searching…'
    results.value = []
    let stale = false
    const timeout = window.setTimeout(async () => {
      try {
        const { data } = await contactsService.list({ search: term.trim(), limit: 15 })
        if (stale) return
        results.value = data.data.contacts || []
        state.value = results.value.length ? '' : 'No visible contacts match.'
      } catch {
        if (!stale) state.value = 'Could not load contacts.'
      }
    }, 220)
    clean(() => {
      stale = true
      clearTimeout(timeout)
    })
  },
  { immediate: true },
)
</script>

<template>
  <div>
    <span class="text-sm font-medium">Customer</span>
    <div v-if="contact" class="mt-2 flex items-center justify-between gap-2 border p-3 text-sm">
      <span>{{ contact.profile_name || contact.phone_number }} {{ contact.blocked ? '· Blocked' : '' }}</span>
      <button type="button" class="text-primary" @click="contact = null">Change</button>
    </div>
    <template v-else>
      <input
        v-model="search"
        class="mt-1 w-full border bg-background p-2 text-sm"
        type="search"
        aria-label="Find customer"
        placeholder="Search by name or number"
      />
      <div class="max-h-36 overflow-auto border-x border-b text-sm">
        <p v-if="state" class="p-2 text-muted-foreground">{{ state }}</p>
        <button
          v-for="item in results"
          :key="item.id"
          type="button"
          class="flex w-full justify-between gap-2 p-2 text-left hover:bg-muted"
          @click="contact = item"
        >
          <span>{{ item.profile_name || item.phone_number }}</span>
          <small class="text-muted-foreground">{{
            item.blocked ? 'Blocked' : item.profile_name ? item.phone_number : ''
          }}</small>
        </button>
      </div>
    </template>
  </div>
</template>
