<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpRight, ArrowDownLeft, Phone, PhoneMissed, PhoneForwarded, Users, Contact, Workflow } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

const props = defineProps<{ from: string; to: string }>()
const { t, n } = useI18n()
const auth = useAuthStore()

interface Overview {
  outgoing: number
  incoming: number
  sent: number
  delivered: number
  sent_by_agents: number
  failed: number
  contacts: number
  conversations: number
  unread_conversations: number
  unassigned_conversations: number
  pending_templates: number | null
  answered_calls: number
  missed_calls: number
  transferred_calls: number
  workspace_members: number
  chatbot_flows: number
}

const overview = ref<Overview | null>(null)
const loading = ref(true)
const refresh = ref(0)
const canChat = computed(() => auth.hasPermission('chat', 'read'))

watch(() => [props.from, props.to, refresh.value] as const, async ([from, to], _, onCleanup) => {
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  overview.value = null
  loading.value = true
  try {
    const response = await api.get<{ data: Overview }>('/analytics/dashboard', {
      params: { from, to, overview: 1 },
      signal: controller.signal
    })
    if (!controller.signal.aborted) overview.value = response.data.data
  } catch {
    // The inline error state offers a retry for the current date range.
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}, { immediate: true })

const ratio = (value: number, total: number) => total > 0 ? value / total : 0
const formatRatio = (value: number) => n(value, { style: 'percent', maximumFractionDigits: 1 })
const pendingRatio = computed(() => overview.value ? ratio(overview.value.unread_conversations, overview.value.conversations) : 0)
const agentRatio = computed(() => overview.value ? ratio(overview.value.sent_by_agents, overview.value.outgoing) : 0)
const usageRows = computed(() => [
  { key: 'contacts', count: overview.value?.contacts ?? 0, icon: Contact },
  { key: 'members', count: overview.value?.workspace_members ?? 0, icon: Users },
  { key: 'flows', count: overview.value?.chatbot_flows ?? 0, icon: Workflow }
])
const callRows = computed(() => [
  { key: 'answered', count: overview.value?.answered_calls ?? 0, icon: Phone },
  { key: 'missed', count: overview.value?.missed_calls ?? 0, icon: PhoneMissed },
  { key: 'transferred', count: overview.value?.transferred_calls ?? 0, icon: PhoneForwarded }
])
</script>

<template>
  <div v-if="loading" class="overview-grid" aria-busy="true" :aria-label="t('common.loading')">
    <Skeleton v-for="card in 6" :key="card" class="min-h-[220px] rounded-[20px]" />
  </div>
  <div v-else-if="!overview" class="overview-card flex flex-wrap items-center justify-between gap-3" role="status">
    <p>{{ t('workspace.overview.loadError') }}</p>
    <Button variant="outline" @click="refresh++">{{ t('workspace.overview.retry') }}</Button>
  </div>
  <div v-else class="overview-grid">
    <section class="overview-card overview-hero">
      <h2>{{ t('workspace.overview.sent') }}</h2>
      <p class="overview-number">{{ n(overview.sent) }}</p>
      <div class="overview-hero-footer">
        <span>{{ t('workspace.overview.deliveryRate') }}</span>
        <strong>{{ overview.sent ? formatRatio(ratio(overview.delivered, overview.sent)) : '—' }}</strong>
      </div>
      <RouterLink v-if="canChat" to="/chat" class="overview-go" :aria-label="t('nav.chat')">
        <ArrowUpRight :size="19" aria-hidden="true" />
      </RouterLink>
    </section>

    <section class="overview-card">
      <h2>{{ t('workspace.overview.messageSplit') }}</h2>
      <div class="my-5 grid gap-2 sm:grid-cols-2">
        <div class="overview-pill">
          <ArrowUpRight class="size-4" aria-hidden="true" />
          <span>{{ t('workspace.overview.outgoing') }}</span><strong>{{ n(overview.outgoing) }}</strong>
        </div>
        <div class="overview-pill overview-pill-muted">
          <ArrowDownLeft class="size-4" aria-hidden="true" />
          <span>{{ t('workspace.overview.incoming') }}</span><strong>{{ n(overview.incoming) }}</strong>
        </div>
      </div>
      <div class="flex items-center justify-between gap-2">
        <span>{{ t('workspace.overview.agentShare') }}</span><strong>{{ formatRatio(agentRatio) }}</strong>
      </div>
      <progress class="overview-progress mt-2" :value="agentRatio" max="1" :aria-label="t('workspace.overview.agentShare')" />
      <div class="mt-5 grid grid-cols-2 gap-2">
        <div><p class="overview-label">{{ t('workspace.overview.agentMessages') }}</p><strong>{{ n(overview.sent_by_agents) }}</strong></div>
        <div><p class="overview-label">{{ t('workspace.overview.automatedMessages') }}</p><strong>{{ n(overview.outgoing - overview.sent_by_agents) }}</strong></div>
      </div>
    </section>

    <section class="overview-card">
      <h2>{{ t('workspace.overview.pending') }}</h2>
      <div class="flex flex-wrap items-center gap-3">
        <p class="overview-number">{{ n(overview.unread_conversations) }}</p>
        <span class="overview-tag">{{ t('workspace.overview.unread') }}</span>
      </div>
      <div class="overview-dots" aria-hidden="true">
        <i v-for="dot in 56" :key="dot" :class="{ filled: dot <= Math.round(pendingRatio * 56) }"></i>
      </div>
      <div class="overview-label flex justify-between gap-2">
        <span>{{ t('workspace.overview.unreadShare', { share: formatRatio(pendingRatio) }) }}</span>
        <span>{{ t('workspace.overview.conversationCount', { count: n(overview.conversations) }) }}</span>
      </div>
    </section>

    <section class="overview-card">
      <h2>{{ t('workspace.overview.callActivity') }}</h2>
      <ul class="overview-rows">
        <li v-for="row in callRows" :key="row.key">
          <span class="overview-row-icon"><component :is="row.icon" class="size-4" aria-hidden="true" /></span>
          <span>{{ t('workspace.overview.' + row.key) }}</span>
          <strong>{{ n(row.count) }}</strong>
        </li>
      </ul>
    </section>

    <section class="overview-card">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2>{{ t('workspace.overview.review') }}</h2>
        <RouterLink v-if="canChat" to="/chat?view=unassigned" class="overview-link">{{ t('workspace.overview.openQueue') }}</RouterLink>
      </div>
      <ul class="overview-rows">
        <li><span>{{ t('workspace.overview.unassigned') }}</span><strong>{{ n(overview.unassigned_conversations) }}</strong></li>
        <li v-if="overview.pending_templates !== null">
          <RouterLink to="/templates" class="overview-link">{{ t('workspace.overview.approvals') }}</RouterLink>
          <strong>{{ n(overview.pending_templates) }}</strong>
        </li>
        <li><span>{{ t('workspace.overview.failed') }}</span><strong>{{ n(overview.failed) }}</strong></li>
      </ul>
    </section>

    <section class="overview-card">
      <h2>{{ t('workspace.overview.glance') }}</h2>
      <ul class="overview-rows">
        <li v-for="row in usageRows" :key="row.key">
          <span class="overview-row-icon"><component :is="row.icon" class="size-4" aria-hidden="true" /></span>
          <span>{{ t('workspace.overview.' + row.key) }}</span>
          <strong>{{ n(row.count) }}</strong>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.overview-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}

.overview-card {
  position: relative;
  min-width: 0;
  padding: clamp(18px, 2vw, 26px);
  border: 1px solid hsl(var(--border));
  border-radius: 20px;
  background: hsl(var(--card));
  box-shadow: var(--surface-shadow);
  animation: list-in 240ms ease-out both;
}

.overview-card h2 { font-size: 1rem; font-weight: 650; }
.overview-hero {
  display: flex;
  flex-direction: column;
  min-height: 225px;
  border-color: transparent;
  color: white;
  background: radial-gradient(ellipse at top right, #3077e5, transparent 65%), #0a4fc4;
}
.overview-number {
  margin-block: 12px;
  font-size: clamp(2.1rem, 3.1vw, 3.25rem);
  font-weight: 650;
  letter-spacing: -.05em;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}
.overview-hero-footer {
  display: flex;
  align-items: center;
  gap: 12px;
  border-top: 1px solid rgb(255 255 255 / .28);
  margin-top: auto;
  padding-top: 14px;
  padding-inline-end: 42px;
}
.overview-go {
  position: absolute;
  inset-inline-end: 18px;
  bottom: 16px;
  display: grid;
  width: 36px;
  aspect-ratio: 1;
  place-items: center;
  border-radius: 50%;
  color: white;
  background: rgb(255 255 255 / .18);
  transition: background 150ms ease;
}
.overview-go:hover { background: rgb(255 255 255 / .33); }
.overview-pill {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  padding: 6px 9px;
  border-radius: 9px;
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  font-size: .85rem;
}
.overview-pill-muted, .overview-tag, .overview-row-icon {
  background: hsl(var(--muted));
  color: hsl(var(--link));
}
.overview-pill strong, .overview-rows strong { margin-inline-start: auto; font-variant-numeric: tabular-nums; }
.overview-tag { padding: 4px 10px; border-radius: 99px; font-size: .8rem; }
.overview-progress {
  width: 100%;
  height: 6px;
  accent-color: hsl(var(--primary));
  appearance: none;
  border: 0;
  border-radius: 99px;
  background: hsl(var(--muted));
}
.overview-progress::-webkit-progress-bar { border-radius: 99px; background: hsl(var(--muted)); }
.overview-progress::-webkit-progress-value { border-radius: 99px; background: hsl(var(--primary)); }
.overview-progress::-moz-progress-bar { border-radius: 99px; background: hsl(var(--primary)); }
.overview-label { color: hsl(var(--muted-foreground)); font-size: .85rem; }
.overview-dots { display: grid; grid-template-columns: repeat(14, 1fr); gap: clamp(3px, .65vw, 8px); margin-block: 12px; }
.overview-dots i { aspect-ratio: 1; max-width: 12px; border-radius: 50%; background: hsl(var(--border)); }
.overview-dots .filled { background: hsl(var(--primary)); }
.overview-rows { margin-top: 10px; }
.overview-rows li { display: flex; align-items: center; gap: 10px; min-height: 45px; border-bottom: 1px solid hsl(var(--border)); }
.overview-rows li:last-child { border-bottom: 0; }
.overview-row-icon { display: grid; width: 31px; height: 31px; flex: none; place-items: center; border-radius: 10px; }
.overview-link { color: hsl(var(--link)); }
.overview-link:hover { text-decoration: underline; }
@media (max-width: 1120px) {
  .overview-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 640px) {
  .overview-grid { grid-template-columns: minmax(0, 1fr); }
}
</style>
