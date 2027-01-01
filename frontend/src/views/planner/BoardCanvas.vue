<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowUpRight, CalendarPlus, Clock3, MoreHorizontal, Plus, Users } from 'lucide-vue-next'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { getInitials } from '@/lib/utils'
import { dayLabel, timeLabel, type Card, type Column, type Directory } from './planner'
const props = defineProps<{
  cards: Card[]
  columns: Column[]
  write: boolean
  owner: boolean
  directory: Directory
  overdue: (c: Card) => boolean
}>()
const emit = defineEmits<{
  move: [Card, string]
  column: [string, Column?]
  edit: [Card]
  add: [string]
  book: [string]
}>()
const lanes = ref<HTMLElement>()
watch(
  () => props.columns.length,
  (length, previous) => {
    if (previous && length === previous + 1 && props.owner) {
      lanes.value?.querySelector('.lane:last-of-type')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    }
  },
  { flush: 'post' },
)
const drag = ref<Card>()
const target = ref('')
const groups = computed(() => {
  const byStage = new Map<string, Card[]>()
  for (const c of props.cards) {
    const row = byStage.get(c.stage) || []
    row.push(c)
    byStage.set(c.stage, row)
  }
  return props.columns.map((c, i) => ({
    ...c,
    cards: byStage.get(c.id) || [],
    color: colors[i % colors.length],
  }))
})
const colors = ['#1755ed', '#8a43b9', '#c46014', '#1858a8', '#b03566', '#202b70', '#7846c7']
function people(c: Card) {
  return props.directory.members.filter((m) => c.details?.members?.includes(m.id))
}
function teams(c: Card) {
  return props.directory.teams.filter((m) => c.details?.teams?.includes(m.id))
}
function drop(stage: string) {
  if (drag.value) emit('move', drag.value, stage)
  resetDrag()
}
function resetDrag() {
  target.value = ''
  drag.value = undefined
}
</script>
<template>
  <div ref="lanes" class="kanban">
    <section
      v-for="(stage, i) in groups"
      :key="stage.id"
      class="lane"
      :class="{ 'drop-zone': target === stage.id && drag }"
      :style="{ '--lane': stage.color }"
      @dragover.prevent="target = stage.id"
      @drop.prevent="drop(stage.id)"
    >
      <header>
        <span class="dot" />
        <h2 class="truncate" :title="stage.label">{{ stage.label }}</h2>
        <span class="count">{{ stage.cards.length }}</span>
        <button
          v-if="write"
          type="button"
          :aria-label="'Add task to ' + stage.label"
          @click="emit('add', stage.id)"
        >
          <Plus />
        </button>
        <DropdownMenu v-if="owner && write">
          <DropdownMenuTrigger :aria-label="stage.label + ' column options'"
            ><MoreHorizontal
          /></DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem @click="emit('column', 'rename', stage)">Rename column</DropdownMenuItem>
            <DropdownMenuItem v-if="i > 0" @click="emit('column', 'left', stage)">Move left</DropdownMenuItem>
            <DropdownMenuItem v-if="i < groups.length - 1" @click="emit('column', 'right', stage)"
              >Move right</DropdownMenuItem
            >
            <DropdownMenuItem
              v-if="columns.length > 1"
              class="text-destructive"
              @click="emit('column', 'delete', stage)"
              >Delete column</DropdownMenuItem
            >
          </DropdownMenuContent>
        </DropdownMenu>
      </header>
      <TransitionGroup tag="div" name="ticket" class="stack">
        <article
          v-for="card in stage.cards"
          :key="card.id"
          class="task"
          :draggable="write"
          :class="{ dragging: drag?.id === card.id }"
          @dragstart="drag = card"
          @dragend="resetDrag"
        >
          <div v-if="card.details?.labels?.length" class="flex flex-wrap gap-1 mb-2">
            <span v-for="l in card.details.labels" :key="l" class="tag">{{ l }}</span>
          </div>
          <div class="flex items-start gap-2 justify-between">
            <button class="task-name" :disabled="!write || card.foreign" @click="emit('edit', card)">
              {{ card.customer || card.title || 'Shared card #' + card.id.slice(0, 6) }}
            </button>
            <RouterLink v-if="card.contact_id" :to="'/chat/' + card.contact_id" aria-label="Open conversation"
              ><ArrowUpRight class="size-4 text-primary"
            /></RouterLink>
          </div>
          <p v-if="card.foreign" class="summary">Shared from another workspace</p>
          <p v-else-if="(card.customer && card.title) || card.details?.notes" class="summary">
            {{ (card.customer && card.title) || card.details?.notes }}
          </p>
          <div
            v-if="card.due_at"
            class="flex items-center gap-1 text-xs mt-2"
            :class="overdue(card) ? 'text-destructive' : 'text-muted-foreground'"
          >
            <Clock3 class="size-3" />{{ dayLabel(card.due_at) }} · {{ timeLabel(card.due_at) }}
          </div>
          <div class="flex flex-wrap gap-1 mt-2" v-if="teams(card).length">
            <span v-for="team in teams(card)" :key="team.id" class="team"
              ><Users class="size-3" />{{ team.name }}</span
            >
          </div>
          <footer v-if="write || people(card).length">
            <div class="faces">
              <span
                v-for="(p, n) in people(card).slice(0, 4)"
                :key="p.id"
                :style="{ background: colors[n % colors.length] }"
                :title="p.name"
                :aria-label="p.name"
                >{{ getInitials(p.name) }}</span
              >
              <small v-if="people(card).length > 4">+{{ people(card).length - 4 }}</small>
            </div>
            <button
              v-if="write && card.contact_id"
              @click="emit('book', card.contact_id)"
              aria-label="Book a slot"
              title="Book a slot"
            >
              <CalendarPlus class="size-4" />
            </button>
            <select
              v-if="write"
              aria-label="Move to status"
              :value="card.stage"
              @change="emit('move', card, ($event.target as HTMLSelectElement).value)"
            >
              <option v-for="s in columns" :key="s.id" :value="s.id">{{ s.label }}</option>
            </select>
          </footer>
        </article>
      </TransitionGroup>
      <button v-if="write" class="lane-add" @click="emit('add', stage.id)">
        <Plus class="size-4" />Add card
      </button>
      <p v-else-if="!stage.cards.length" class="text-center text-xs p-3">No cards</p>
    </section>
    <button class="new-lane" v-if="write && owner" @click="emit('column', 'add')">
      <Plus class="size-4" />Add column
    </button>
  </div>
</template>
<style scoped>
.kanban {
  display: flex;
  gap: 16px;
  padding: 20px clamp(16px, 2.2vw, 34px);
  overflow: auto;
  min-height: 0;
  flex: 1;
  scroll-snap-type: x proximity;
  align-items: flex-start;
}
.lane,
.new-lane {
  width: min(286px, 82vw);
  flex: none;
  scroll-snap-align: start;
  scroll-margin: 18px;
  background: hsl(var(--muted));
  border-radius: 12px;
  max-height: 100%;
  padding: 10px;
  display: flex;
  flex-direction: column;
  border: 1px solid transparent;
  transition:
    background 0.2s,
    border-color 0.2s;
}
.lane.drop-zone {
  border-color: var(--lane);
  background: hsl(var(--secondary));
}
.lane header,
.task footer,
.lane-add,
.new-lane,
.team,
.faces {
  display: flex;
  align-items: center;
  gap: 8px;
}
.lane header {
  padding: 2px 3px 9px 5px;
}
.lane header button {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  flex-shrink: 0;
  border-radius: 5px;
  color: hsl(var(--muted-foreground));
}
.lane header button:hover,
.lane-add:hover,
.new-lane:hover {
  background: hsl(var(--secondary));
  color: hsl(var(--primary));
}
.lane header svg {
  width: 16px;
  height: 16px;
}
.lane h2 {
  font-size: 14px;
  font-weight: 650;
  letter-spacing: -0.02em;
}
.dot {
  width: 9px;
  height: 9px;
  flex: none;
  border-radius: 50%;
  background: var(--lane);
}
.count {
  font-size: 12px;
  color: hsl(var(--muted-foreground));
  margin-right: auto;
}
.stack {
  overflow-y: auto;
  min-height: 0;
  display: grid;
  gap: 9px;
  scrollbar-width: thin;
}
.task {
  min-width: 0;
  border: 1px solid hsl(var(--border));
  padding: 14px;
  background: hsl(var(--card));
  border-radius: 9px;
  box-shadow: 0 1px 2px #0825550a;
  transition:
    transform 180ms ease,
    box-shadow 180ms ease,
    border-color 180ms;
}
.task[draggable='true'] {
  cursor: grab;
}
.task:hover {
  border-color: var(--lane);
  box-shadow: 0 4px 12px #0625720b;
}
.task-name {
  font-weight: 600;
  font-size: 14px;
  line-height: 1.4;
  text-align: left;
  overflow-wrap: anywhere;
}
.task-name:enabled:hover {
  color: hsl(var(--primary));
}
.task.dragging {
  opacity: 0.46;
}
.task footer {
  margin-top: 12px;
  gap: 5px;
  color: hsl(var(--muted-foreground));
}
footer select {
  max-width: 109px;
  font-size: 12px;
  padding: 4px;
  background: hsl(var(--muted));
  border-radius: 4px;
  cursor: pointer;
}
.faces {
  margin-right: auto;
  padding-left: 5px;
  gap: 0;
}
.faces span {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  font-size: 10px;
  font-weight: 600;
  border: 1.5px solid white;
  color: white;
  margin-left: -5px;
}
.tag,
.team {
  padding: 3px 7px;
  border-radius: 5px;
  font-size: 11px;
  background: hsl(var(--secondary));
  color: hsl(var(--primary));
  overflow-wrap: anywhere;
}
.team {
  gap: 4px;
  background: hsl(var(--muted));
  color: hsl(var(--muted-foreground));
}
.summary {
  font-size: 13px;
  color: hsl(var(--muted-foreground));
  margin-top: 6px;
  overflow-wrap: anywhere;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
}
.new-lane,
.lane-add {
  font-size: 13px;
  font-weight: 550;
  flex-direction: row;
  padding: 10px;
  color: hsl(var(--muted-foreground));
  border-radius: 8px;
}
.lane-add {
  padding-bottom: 6px;
  margin-top: 3px;
}
.ticket-enter-active,
.ticket-move {
  transition:
    transform 0.23s ease-out,
    opacity 0.2s;
}
.ticket-enter-from {
  transform: translateY(8px);
  opacity: 0;
}
</style>
