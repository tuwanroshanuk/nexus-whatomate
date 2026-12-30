<script setup lang="ts">
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  CalendarDays,
  Columns3,
  Plus,
  Users,
  Clock3,
  ArrowUpRight,
  ChevronLeft,
  ChevronRight,
  Search,
  GripVertical,
  RefreshCw,
} from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores/auth'
import type { Contact } from '@/stores/contacts'
import { api, contactsService } from '@/services/api'
import { getErrorMessage } from '@/lib/api-utils'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import CustomerPicker from './CustomerPicker.vue'
import {
  stages,
  atDay,
  dateKey,
  dayLabel,
  timeLabel,
  type Board,
  type BoardDetails,
  type Card,
  type Slot,
} from './planner'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const write = computed(() => auth.hasPermission('chat', 'write'))
const boards = ref<Board[]>([])
const org = ref('')
const board = ref('')
const details = ref<BoardDetails>()
const slots = ref<Slot[]>([])
const tab = ref<'board' | 'calendar'>('board')
const search = ref('')
const busy = ref(false)
const loading = ref(true)
const error = ref('')
const dialog = ref('')
const selected = ref<Contact | null>(null)
const draft = ref({ title: '', stage: 'new', due: '' })
const slot = ref<Slot>()
const name = ref('')
const recipient = ref('')
const workspace = ref('')
const agent = ref('')
const drag = ref<Card>()
const day = ref(atDay(new Date(), 0))
const zone = Intl.DateTimeFormat().resolvedOptions().timeZone
const week = computed(() =>
  Array.from({ length: 7 }, (_, i) => atDay(day.value, i - ((day.value.getDay() + 6) % 7))),
)
const start = ref('')
const count = ref(4)
const minutes = ref(30)
const overdueOnly = ref(false)
const today = ref(Date.now())
const cards = computed(() => details.value?.cards || [])
const overdue = (c: Card) =>
  !!c.due_at && new Date(c.due_at).getTime() < today.value && !['won', 'lost'].includes(c.stage)
const filtered = computed(() =>
  cards.value.filter(
    (c) =>
      (!overdueOnly.value || overdue(c)) &&
      [c.customer, c.title, c.id.slice(0, 6)]
        .join(' ')
        .toLowerCase()
        .includes(search.value.toLowerCase().trim()),
  ),
)
const days = computed(() =>
  week.value.map((date) => {
    const items = slots.value.filter(
      (s) => (!agent.value || s.agent_id === agent.value) && dateKey(new Date(s.starts_at)) === dateKey(date),
    )
    return { date, items, free: items.filter(available).length }
  }),
)
const agents = computed(() => Array.from(new Map(slots.value.map((s) => [s.agent_id, s.agent]))))
const currentDay = computed(() => days.value.find((d) => dateKey(d.date) === dateKey(day.value)))
const storageKey = computed(() => `board:${org.value}:${auth.user?.id}`)
const heading = computed(
  () =>
    ({
      create: 'New board',
      share: 'Share board',
      card: 'Customer status',
      publish: 'Publish availability',
      confirm: 'Confirm appointment',
    })[dialog.value] || '',
)
function available(s: Slot) {
  return s.status === 'open' && Date.parse(s.starts_at) > today.value
}
function dateTimeLocal(d: Date) {
  return dateKey(d) + 'T' + d.toTimeString().slice(0, 5)
}
function newCard() {
  selected.value = null
  editCard()
}
function confirmSlot(item: Slot) {
  slot.value = item
  dialog.value = 'confirm'
}
function editCard() {
  const c = cards.value.find((c) => c.contact_id === selected.value?.id && !!selected.value)
  draft.value = {
    title: c?.title || '',
    stage: c?.stage || 'new',
    due: c?.due_at ? dateTimeLocal(new Date(c.due_at)) : '',
  }
  dialog.value = 'card'
}
watch(selected, () => {
  if (dialog.value === 'card') editCard()
})
function showSlots() {
  dialog.value = ''
  tab.value = 'calendar'
}
function publish() {
  const d = atDay(day.value, 0)
  d.setHours(9)
  start.value = dateTimeLocal(
    +d > Date.now() ? d : new Date(Math.ceil((Date.now() + 60000) / 1800000) * 1800000),
  )
  dialog.value = 'publish'
}
let generation = 0
async function refresh() {
  if (!board.value) return
  const request = ++generation
  today.value = Date.now()
  try {
    const path = '/boards/' + board.value
    const [a, b] = await Promise.all([
      api.get(path),
      api.get(path + '/calendar', { params: { from: week.value[0].toISOString() } }),
    ])
    if (request !== generation) return
    details.value = a.data.data
    slots.value = b.data.data.slots || []
    if (agent.value && !agents.value.some(([id]) => id === agent.value)) agent.value = ''
    error.value = ''
  } catch (e) {
    if (request !== generation) return
    details.value = undefined
    slots.value = []
    dialog.value = ''
    error.value = getErrorMessage(e, 'Board unavailable. Check your access.')
  }
}
async function switchBoard(id: string) {
  if (board.value && id !== board.value) selected.value = null
  board.value = id
  details.value = undefined
  slots.value = []
  search.value = ''
  overdueOnly.value = false
  localStorage.setItem(storageKey.value, id)
  await refresh()
}
async function load() {
  loading.value = true
  try {
    const { data } = await api.get('/boards')
    boards.value = data.data.boards || []
    org.value = data.data.workspace_id
    const saved = localStorage.getItem(storageKey.value)
    error.value = ''
    await switchBoard(boards.value.find((x) => x.id === saved)?.id || boards.value[0]?.id || '')
    if (typeof route.query.customer === 'string' && write.value) {
      selected.value = (await contactsService.get(route.query.customer)).data.data
      if (board.value && details.value) editCard()
      await router.replace({ path: '/boards' })
    }
  } catch (e) {
    error.value = getErrorMessage(e, 'Could not open planner.')
  } finally {
    loading.value = false
  }
}
let interval: number
onMounted(() => {
  void load()
  interval = window.setInterval(() => {
    if (!document.hidden && !busy.value && !dialog.value) void refresh()
  }, 15000)
})
onBeforeUnmount(() => {
  clearInterval(interval)
  generation++
})
watch(
  () => dateKey(week.value[0]),
  () => void refresh(),
)
async function save(fn: () => Promise<unknown>, success: string, keepOpen = false) {
  if (busy.value) return
  busy.value = true
  try {
    await fn()
    if (!keepOpen) dialog.value = ''
    await refresh()
    toast.success(success)
  } catch (e) {
    toast.error(getErrorMessage(e, 'Unable to save. Please try again.'))
    await refresh()
  } finally {
    busy.value = false
  }
}
async function create() {
  await save(async () => {
    const { data } = await api.post('/boards', { name: name.value })
    boards.value.push(data.data)
    name.value = ''
    await switchBoard(data.data.id)
  }, 'Board created')
  if (!dialog.value && selected.value) editCard()
}
function share(revoke?: string) {
  const grant = revoke
    ? { revoke }
    : workspace.value
      ? { workspace_id: workspace.value }
      : { email: recipient.value.trim() }
  void save(
    async () => {
      await api.put(`/boards/${board.value}/shares`, grant)
      recipient.value = ''
      workspace.value = ''
    },
    revoke ? 'Access removed' : 'Board shared',
    true,
  )
}
function updateCard() {
  if (!selected.value) return
  const fields = {
    contact_id: selected.value.id,
    title: draft.value.title,
    stage: draft.value.stage,
    due_at: draft.value.due ? new Date(draft.value.due).toISOString() : null,
  }
  void save(() => api.put(`/boards/${board.value}/cards`, fields), 'Customer status saved')
}
function move(card: Card | undefined, stage: string) {
  drag.value = undefined
  if (!card || stage === card.stage || !write.value) return
  void save(() => api.put(`/boards/${board.value}/cards`, { card_id: card.id, stage }), 'Status updated')
}
async function openCustomer(id: string, book = false) {
  try {
    selected.value = (await contactsService.get(id)).data.data
    if (book) showSlots()
    else editCard()
  } catch {
    toast.error('Customer unavailable')
    await refresh()
  }
}
async function publishSlots() {
  const date = new Date(start.value)
  await save(async () => {
    await api.post('/appointments', {
      starts_at: date.toISOString(),
      count: count.value,
      minutes: minutes.value,
      zone,
    })
    day.value = atDay(date, 0)
    agent.value = ''
  }, 'Slots published')
}
function act(s: Slot, action: string) {
  if (
    action === 'cancel' &&
    !window.confirm('Cancel this appointment and release the slot? Inform the customer separately.')
  )
    return
  if (
    action === 'retry' &&
    !window.confirm('Check chat first to avoid a duplicate. Send this confirmation again?')
  )
    return
  const fields = {
    action,
    board_id: board.value,
    contact_id: action === 'confirm' ? selected.value?.id : undefined,
  }
  void save(
    async () => {
      await api.put('/appointments/' + s.id, fields)
      if (action === 'confirm') selected.value = null
    },
    action === 'confirm' ? 'Booked. Confirmation queued.' : 'Calendar updated',
  )
}
</script>

<template>
  <section class="planner flex h-full min-h-0 flex-col">
    <header class="border-b bg-background px-5 pb-5 pt-6 md:px-8">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div class="flex flex-wrap items-center gap-4">
          <h1 class="text-4xl">{{ tab === 'board' ? 'Boards' : 'Calendar' }}</h1>
          <select
            v-if="boards.length"
            aria-label="Active board"
            :value="board"
            class="max-w-56"
            @change="switchBoard(($event.target as HTMLSelectElement).value)"
          >
            <option v-for="b in boards" :key="b.id" :value="b.id">{{ b.name }}</option>
          </select>
          <button v-if="write && boards.length" class="link" @click="dialog = 'create'">
            <Plus class="size-4" />New board
          </button>
        </div>
        <div v-if="details" class="flex flex-wrap gap-2">
          <Button variant="ghost" size="icon" aria-label="Refresh" @click="refresh"
            ><RefreshCw class="size-4"
          /></Button>
          <Button v-if="details.owner && write" variant="outline" @click="dialog = 'share'"
            ><Users class="size-4 mr-2" />Share</Button
          >
          <Button
            v-if="write && tab === 'board'"
            @click="newCard"
            ><Plus class="mr-1 size-4" />Add customer</Button
          >
          <Button v-if="write && tab === 'calendar'" @click="publish"
            ><Plus class="mr-1 size-4" />Add slots</Button
          >
        </div>
      </div>
      <div v-if="details" class="mt-5 flex flex-wrap items-center gap-4">
        <div class="flex rounded-full bg-muted p-1">
          <button class="pill" :aria-pressed="tab === 'board'" @click="tab = 'board'">
            <Columns3 class="size-4" />Kanban
          </button>
          <button class="pill" :aria-pressed="tab === 'calendar'" @click="showSlots">
            <CalendarDays class="size-4" />Calendar
          </button>
        </div>
        <template v-if="tab === 'board'">
          <label class="flex items-center gap-2 border-b p-2 text-sm"
            ><Search class="size-4" /><input
              v-model="search"
              type="search"
              aria-label="Find a card"
              placeholder="Search cards"
              class="bg-transparent"
          /></label>
          <button class="pill border" :aria-pressed="overdueOnly" @click="overdueOnly = !overdueOnly">
            <Clock3 class="size-4" />Overdue · {{ cards.filter(overdue).length }}
          </button>
        </template>
        <template v-else>
          <select v-model="agent" aria-label="Filter by agent">
            <option value="">All agents</option>
            <option v-for="[id, label] of agents" :key="id" :value="id">{{ label }}</option>
          </select>
          <span class="text-xs text-muted-foreground">{{ zone }} · Your local time</span>
        </template>
      </div>
    </header>
    <div v-if="error" role="alert" class="p-8">
      {{ error }} <button class="link" @click="load">Reload boards</button>
    </div>
    <p v-else-if="loading" class="p-8">Loading boards…</p>
    <div v-else-if="!boards.length" class="m-auto max-w-lg p-8 text-center">
      <Columns3 class="mx-auto mb-5 size-10 text-primary" />
      <h2 class="text-3xl">Track customers from first reply to booking</h2>
      <p class="my-4 text-sm text-muted-foreground">
        A board starts private. Add your customers, publish appointment slots and share when your team is
        ready.
      </p>
      <Button v-if="write" @click="dialog = 'create'">Create a board</Button>
    </div>
    <div v-else-if="details && tab === 'board'" class="flex min-h-0 flex-1 gap-4 overflow-x-auto p-5 md:px-8">
      <section
        v-for="stage in stages"
        :key="stage.id"
        class="flex w-64 shrink-0 flex-col border-t-[3px] bg-muted/60 p-3"
        :style="{ borderColor: stage.color }"
        @dragover.prevent
        @drop.prevent="move(drag, stage.id)"
      >
        <div class="mb-4 flex items-center justify-between">
          <h2 class="text-xl">{{ stage.label }}</h2>
          <span class="rounded-full bg-background px-2 text-xs">{{
            filtered.filter((c) => c.stage === stage.id).length
          }}</span>
        </div>
        <div class="min-h-0 space-y-3 overflow-y-auto">
          <article
            v-for="card in filtered.filter((c) => c.stage === stage.id)"
            :key="card.id"
            :draggable="write"
            class="space-y-3 border bg-background p-3 shadow-sm"
            @dragstart="drag = card"
            @dragend="drag = undefined"
          >
            <div class="flex items-start gap-1 break-words text-sm font-semibold">
              <GripVertical v-if="write" class="mt-0.5 size-4 shrink-0 cursor-grab text-muted-foreground" />
              <span class="min-w-0">{{
                card.customer || card.title || 'Shared card #' + card.id.slice(0, 6)
              }}</span>
              <RouterLink
                v-if="card.contact_id"
                class="ml-auto"
                :to="'/chat/' + card.contact_id"
                aria-label="Open conversation"
                ><ArrowUpRight class="size-4"
              /></RouterLink>
            </div>
            <p v-if="card.foreign" class="text-xs text-muted-foreground">Shared from another workspace</p>
            <p v-else-if="card.title" class="break-words text-sm">{{ card.title }}</p>
            <p
              v-if="card.due_at"
              class="flex items-center gap-1 text-xs"
              :class="overdue(card) ? 'text-destructive' : 'text-muted-foreground'"
            >
              <Clock3 class="size-3" />{{ dayLabel(card.due_at) }} · {{ timeLabel(card.due_at) }}
            </p>
            <select
              v-if="write"
              aria-label="Move to status"
              class="w-full"
              :value="card.stage"
              @change="move(card, ($event.target as HTMLSelectElement).value)"
            >
              <option v-for="s in stages" :key="s.id" :value="s.id">{{ s.label }}</option>
            </select>
            <div v-if="write && card.contact_id" class="flex justify-between">
              <button class="link" @click="openCustomer(card.contact_id)">Edit</button>
              <button class="link" @click="openCustomer(card.contact_id, true)">Book a slot</button>
            </div>
          </article>
          <p
            v-if="!filtered.some((c) => c.stage === stage.id)"
            class="border border-dashed p-5 text-center text-xs text-muted-foreground"
          >
            No cards
          </p>
        </div>
      </section>
    </div>
    <div v-else-if="details" class="min-h-0 flex-1 overflow-auto p-4 md:px-8">
      <div
        v-if="selected"
        class="mb-4 flex flex-wrap items-center justify-between gap-3 border bg-background p-4 text-sm"
      >
        <span
          >Booking for <strong>{{ selected.profile_name || selected.phone_number }}</strong></span
        >
        <button class="link" @click="selected = null">Clear selection</button>
      </div>
      <div class="mb-4 flex flex-wrap items-center gap-3">
        <Button variant="outline" size="icon" aria-label="Previous week" @click="day = atDay(day, -7)"
          ><ChevronLeft class="size-4"
        /></Button>
        <h2 class="text-2xl">{{ day.toLocaleDateString([], { month: 'long', year: 'numeric' }) }}</h2>
        <Button variant="outline" size="icon" aria-label="Next week" @click="day = atDay(day, 7)"
          ><ChevronRight class="size-4"
        /></Button>
        <button class="link" @click="day = atDay(new Date(), 0)">Today</button>
      </div>
      <div class="grid grid-cols-7 border-l">
        <button
          v-for="d in days"
          :key="dateKey(d.date)"
          class="space-y-1 border-y border-r bg-background px-1 py-4 text-center hover:bg-muted"
          :class="{ chosen: dateKey(day) === dateKey(d.date) }"
          @click="day = d.date"
        >
          <div class="text-xs">{{ d.date.toLocaleDateString([], { weekday: 'short' }) }}</div>
          <div class="text-xl font-semibold">{{ d.date.getDate() }}</div>
          <div class="text-[11px]">{{ d.free }} <span class="hidden sm:inline">free</span></div>
        </button>
      </div>
      <div class="mt-5 divide-y border bg-background">
        <p v-if="!currentDay?.items.length" class="p-8 text-center text-sm text-muted-foreground">
          No slots on this day. {{ write ? 'Use Add slots to publish your availability.' : '' }}
        </p>
        <article
          v-for="s in currentDay?.items"
          :key="s.id"
          class="flex flex-wrap items-center gap-4 p-4 text-sm"
        >
          <div class="w-44">
            <strong>{{ timeLabel(s.starts_at) }} – {{ timeLabel(s.ends_at) }}</strong>
            <p class="text-xs text-muted-foreground">{{ s.agent }}</p>
          </div>
          <div class="min-w-32 flex-1">
            <RouterLink v-if="s.contact_id" :to="'/chat/' + s.contact_id" class="link"
              >{{ s.customer }} <ArrowUpRight class="size-4"
            /></RouterLink>
            <div class="capitalize">
              {{ s.status === 'open' && !available(s) ? 'Expired' : s.status }}
              {{ s.notification ? ' · WhatsApp ' + s.notification : '' }}
            </div>
            <p v-if="s.failure" class="mt-1 text-xs text-destructive">{{ s.failure }}</p>
          </div>
          <div v-if="write" class="flex flex-wrap items-center gap-3">
            <button
              v-if="s.status === 'open' && s.agent_id === auth.user?.id"
              class="link"
              @click="act(s, 'remove')"
            >
              Remove
            </button>
            <Button
              v-if="available(s)"
              :disabled="busy"
              @click="confirmSlot(s)"
              >Book</Button
            >
            <template v-if="s.status === 'confirmed' && s.notification !== 'sending'">
              <button v-if="s.notification === 'failed'" class="link" @click="act(s, 'retry')">
                Retry message
              </button>
              <button class="link" @click="act(s, 'complete')">Complete</button>
              <button class="link" @click="act(s, 'missed')">No-show</button>
              <button class="text-destructive" @click="act(s, 'cancel')">Cancel</button>
            </template>
          </div>
        </article>
      </div>
    </div>
    <Dialog
      :open="!!dialog"
      @update:open="
        (open) => {
          if (!open) dialog = ''
        }
      "
    >
      <DialogContent class="max-h-[90dvh] overflow-y-auto">
        <DialogHeader
          ><DialogTitle>{{ heading }}</DialogTitle
          ><DialogDescription>{{
            boards.find((b) => b.id === board)?.name || 'Workspace planner'
          }}</DialogDescription></DialogHeader
        >
        <form v-if="dialog === 'create'" class="editor" @submit.prevent="create">
          <label
            >Board name<input v-model.trim="name" required maxlength="90" placeholder="Customer pipeline"
          /></label>
          <Button :disabled="busy || !name">Create private board</Button>
        </form>
        <form v-if="dialog === 'share'" class="editor" @submit.prevent="share()">
          <p>
            Members can move cards if they can write in Chat. Other workspaces see shared titles and statuses
            only. Keep personal details out of shared titles.
          </p>
          <label
            >Share with<select v-model="workspace">
              <option value="">One workspace member</option>
              <option :value="org">This entire workspace</option>
              <option v-for="w in details?.workspaces" :key="w.id" :value="w.id">{{ w.name }}</option>
            </select></label
          >
          <label v-if="!workspace"
            >Member email<input v-model.trim="recipient" type="email" required
          /></label>
          <Button :disabled="busy">Grant access</Button>
          <div v-for="s in details?.shares" :key="s.id" class="flex justify-between border-t pt-3">
            {{ s.label }}<button type="button" class="text-destructive" @click="share(s.id)">Revoke</button>
          </div>
        </form>
        <form v-if="dialog === 'card'" class="editor" @submit.prevent="updateCard">
          <CustomerPicker v-model="selected" />
          <label
            >Customer status<select v-model="draft.stage">
              <option v-for="s in stages" :key="s.id" :value="s.id">{{ s.label }}</option>
            </select></label
          >
          <label
            >Shared title (optional)<input
              v-model="draft.title"
              maxlength="100"
              placeholder="e.g. Product consultation"
          /></label>
          <p>Anyone sharing this board can see the title. Leave out customer details.</p>
          <label>Follow-up date and time<input v-model="draft.due" type="datetime-local" /></label>
          <Button :disabled="busy || !selected">Save status</Button>
          <Button type="button" variant="outline" :disabled="!selected || selected.blocked" @click="showSlots"
            >View slots and book instead</Button
          >
        </form>
        <form v-if="dialog === 'publish'" class="editor" @submit.prevent="publishSlots">
          <p>
            Publish consecutive slots for {{ auth.user?.full_name }} in this workspace. All boards share
            availability.
          </p>
          <label
            >First slot · {{ zone
            }}<input v-model="start" type="datetime-local" required :min="dateTimeLocal(new Date())"
          /></label>
          <label
            >Duration in minutes<input v-model.number="minutes" type="number" min="10" max="180" required
          /></label>
          <label
            >Number of slots<input v-model.number="count" type="number" min="1" max="16" required
          /></label>
          <Button :disabled="busy">Publish slots</Button>
        </form>
        <form v-if="dialog === 'confirm' && slot" class="editor" @submit.prevent="act(slot, 'confirm')">
          <div class="border-l-4 border-primary bg-muted p-4">
            <strong
              >{{ dayLabel(slot.starts_at) }} · {{ timeLabel(slot.starts_at) }} –
              {{ timeLabel(slot.ends_at) }}</strong
            ><br />{{ slot.agent }} · {{ zone }}
          </div>
          <CustomerPicker v-model="selected" />
          <p>
            This books the slot, moves the customer to Booked and queues a WhatsApp confirmation. Outside the
            24-hour window an approved appointment_confirmation template is required.
          </p>
          <Button :disabled="busy || !selected || selected.blocked">Confirm and send</Button>
        </form>
      </DialogContent>
    </Dialog>
  </section>
</template>

<style scoped>
.planner select,
.editor input,
.editor select {
  padding: 0.55rem 0.75rem;
  border: 1px solid hsl(var(--border));
  background: hsl(var(--background));
  font-size: 0.85rem;
}
.editor {
  display: grid;
  gap: 1rem;
  font-size: 0.88rem;
}
.editor label {
  display: grid;
  gap: 0.375rem;
  font-weight: 500;
  min-width: 0;
}
.editor p {
  font-size: 0.8rem;
  line-height: 1.55;
  color: hsl(var(--muted-foreground));
}
.editor input,
.editor select {
  width: 100%;
  min-width: 0;
}
.link,
.pill {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.83rem;
  font-weight: 500;
}
.link {
  color: hsl(var(--primary));
}
.link:hover {
  text-decoration: underline;
}
.pill {
  padding: 0.45rem 0.85rem;
  border-radius: 99px;
}
.pill[aria-pressed='true'],
.chosen,
.chosen:hover {
  background: #073bfc;
  color: #fff;
}
</style>
