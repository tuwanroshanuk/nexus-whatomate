<script setup lang="ts">
import { ref } from 'vue'
import { FileUp } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { api } from '@/services/api'
import { getErrorMessage } from '@/lib/api-utils'
import { readTrello, prepareImport } from './trello'
import type { Directory, Board } from './planner'
defineProps<{ directory: Directory }>()
const emit = defineEmits<{ done: [Board]; working: [boolean] }>()
const preview = ref<ReturnType<typeof readTrello>>()
const mapping = ref(new Map<string, string>())
const error = ref('')
const busy = ref(false)
let request = 0
async function select(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  const version = ++request
  preview.value = undefined
  error.value = ''
  mapping.value.clear()
  if (!file) return
  try {
    if (file.size > 40 * 1024 * 1024) throw Error('Choose a Trello JSON file under 40 MB.')
    const data = await file.text()
    if (version === request) preview.value = readTrello(data)
  } catch (e) {
    error.value =
      e instanceof SyntaxError ? 'Invalid JSON. Choose a Trello board export.' : (e as Error).message
  }
}
async function submit() {
  if (!preview.value || busy.value) return
  busy.value = true
  emit('working', true)
  error.value = ''
  try {
    const body = prepareImport(preview.value, mapping.value)
    const { data } = await api.post('/boards/import', body)
    emit('done', data.data)
  } catch (e) {
    error.value = getErrorMessage(e, 'Could not import this board. Check the export and try again.')
  } finally {
    busy.value = false
    emit('working', false)
  }
}
</script>
<template>
  <form class="space-y-4 text-sm" @submit.prevent="submit">
    <label class="block cursor-pointer border border-dashed border-primary rounded-lg p-5 bg-muted">
      <FileUp class="size-5 text-primary mb-2" />Trello board export
      <input
        type="file"
        accept=".json,application/json"
        class="block w-full mt-3"
        :disabled="busy"
        @change="select"
      />
    </label>
    <p class="text-sm text-muted-foreground">
      Import active lists, cards, descriptions, labels and due dates to a new private board. Attachments,
      comments and checklists stay in Trello.
    </p>
    <template v-if="preview">
      <label class="block"
        >Board name<input
          class="block mt-1 w-full rounded-md border p-2 bg-card"
          v-model="preview.name"
          maxlength="90"
          required
      /></label>
      <strong class="block"
        >{{ preview.lists.length }} lists · {{ preview.total }} cards · {{ preview.skipped }} skipped</strong
      >
      <ul class="max-h-36 overflow-auto divide-y border rounded-md">
        <li v-for="(l, i) in preview.lists" :key="i" class="flex justify-between gap-3 p-2">
          <span class="truncate">{{ l.name }}</span
          >{{ l.cards.length }}
        </li>
      </ul>
      <p v-if="preview.extra.length" class="text-xs text-muted-foreground">
        Extra columns for automation · {{ preview.extra.join(', ') }}
      </p>
      <div v-if="preview.members.length" class="space-y-2">
        <strong>Match Trello members</strong>
        <label v-for="m in preview.members" :key="m.id" class="grid grid-cols-2 items-center gap-3"
          ><span class="truncate">{{ m.name }}</span>
          <select
            class="border rounded-md p-2 bg-card"
            :value="mapping.get(m.id) || ''"
            @change="mapping.set(m.id, ($event.target as HTMLSelectElement).value)"
          >
            <option value="">Unassigned</option>
            <option v-for="u in directory.members" :key="u.id" :value="u.id">{{ u.name }}</option>
          </select></label
        >
        <p class="text-xs text-muted-foreground">
          Matching a person assigns their cards. Share the board separately to give access.
        </p>
      </div>
      <Button class="w-full" :disabled="busy || !preview.name.trim()">{{
        busy ? 'Importing…' : 'Import private board'
      }}</Button>
    </template>
    <p v-if="error" role="alert" class="text-destructive">{{ error }}</p>
  </form>
</template>
