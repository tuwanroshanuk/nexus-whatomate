<script setup lang="ts">
import { ref, computed } from 'vue'
import { Check, Plus } from 'lucide-vue-next'
import type { Choice } from './planner'
const ids = defineModel<string[]>({ required: true })
const props = defineProps<{ items: Choice[]; label: string }>()
const search = ref('')
const filtered = computed(() =>
  props.items.filter((p) => p.name.toLowerCase().includes(search.value.toLowerCase())),
)
function toggle(id: string) {
  ids.value = ids.value.includes(id) ? ids.value.filter((k) => k !== id) : [...ids.value, id]
}
</script>
<template>
  <fieldset v-if="items.length || ids.length" class="min-w-0">
    <legend class="mb-2 font-medium">{{ label }} · {{ ids.length }}</legend>
    <input
      v-if="items.length > 8"
      type="search"
      :aria-label="'Find ' + label"
      v-model="search"
      placeholder="Filter by name"
      class="mb-2 w-full rounded-md border p-2 bg-card"
    />
    <div class="flex flex-wrap gap-1.5 max-h-32 overflow-auto p-0.5">
      <button
        v-for="u in filtered"
        :key="u.id"
        type="button"
        :aria-pressed="ids.includes(u.id)"
        @click="toggle(u.id)"
        class="inline-flex items-center gap-1 rounded-full border px-2.5 py-1 text-xs hover:border-primary aria-pressed:bg-primary aria-pressed:text-white"
      >
        <Check v-if="ids.includes(u.id)" class="size-3" /><Plus v-else class="size-3" />{{ u.name }}
      </button>
      <button
        v-for="id in ids.filter((x) => !items.some((i) => i.id === x))"
        :key="id"
        type="button"
        class="rounded-full border px-2 py-1 text-xs"
        @click="toggle(id)"
      >
        Unavailable · Remove
      </button>
    </div>
  </fieldset>
</template>
