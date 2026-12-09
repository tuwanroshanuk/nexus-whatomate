<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpRight, Phone, PhoneMissed, PhoneForwarded, Users, Contact, Workflow } from 'lucide-vue-next'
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
const outboundShare = computed(() => overview.value ? ratio(overview.value.outgoing, overview.value.outgoing + overview.value.incoming) : 0)
const systemShare = computed(() => overview.value ? ratio(overview.value.outgoing - overview.value.sent_by_agents, overview.value.outgoing) : 0)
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
      <div class="split-pills">
        <span class="split-out" :style="{ flexGrow: outboundShare }" :title="t('workspace.overview.outgoing') + ' · ' + n(overview.outgoing)">
          <span class="sr-only">{{ t('workspace.overview.outgoing') }}</span>{{ formatRatio(outboundShare) }}
        </span>
        <span class="split-in" :style="{ flexGrow: 1 - outboundShare }" :title="t('workspace.overview.incoming') + ' · ' + n(overview.incoming)">
          <span class="sr-only">{{ t('workspace.overview.incoming') }}</span>{{ formatRatio(ratio(overview.incoming, overview.outgoing + overview.incoming)) }}
        </span>
      </div>
      <div class="flex items-center justify-between gap-2">
        <span>{{ t('workspace.overview.systemShare') }}</span><strong>{{ formatRatio(systemShare) }}</strong>
      </div>
      <progress class="overview-progress mt-2" :value="systemShare" max="1" :aria-label="t('workspace.overview.systemShare')" />
      <div class="split-legend">
        <div><p class="overview-label">{{ t('workspace.overview.agentMessages') }}</p><strong>{{ n(overview.sent_by_agents) }}</strong></div>
        <div><p class="overview-label">{{ t('workspace.overview.automatedMessages') }}</p><strong>{{ n(overview.outgoing - overview.sent_by_agents) }}</strong></div>
      </div>
    </section>

    <section class="overview-card">
      <h2>{{ t('workspace.overview.pending') }}</h2>
      <div class="pending-summary">
        <p class="overview-number">{{ n(overview.unread_conversations) }}</p>
        <span class="overview-tag">{{ t('workspace.overview.unread') }}</span>
      </div>
      <div class="overview-dots" aria-hidden="true">
        <i v-for="dot in 56" :key="dot" :class="{ filled: dot <= Math.round((overview.conversations ? 1 - pendingRatio : 0) * 56) }"></i>
      </div>
      <div class="overview-label flex justify-between gap-2">
        <span>{{ t('workspace.overview.readShare', { share: formatRatio(overview.conversations ? 1 - pendingRatio : 0) }) }}</span>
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
      <div class="overview-card-heading">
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
      <ul class="overview-rows usage-rows">
        <li v-for="row in usageRows" :key="row.key">
          <span class="overview-row-icon"><component :is="row.icon" class="size-4" aria-hidden="true" /></span>
          <span>{{ t('workspace.overview.' + row.key) }}</span>
          <strong>{{ n(row.count) }}</strong>
          <progress class="overview-progress" :value="row.count" :max="Math.max(1, ...usageRows.map(item => item.count))" :aria-label="t('workspace.overview.' + row.key)" />
        </li>
      </ul>
    </section>
  </div>
</template>


<style scoped>
.overview-grid { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 20px; max-width: 1180px; }
.overview-card { min-width: 0; border: 1px solid hsl(var(--border)); border-radius: 22px; padding: 28px; background: hsl(var(--card)); font-size: 13px; animation: list-in .45s ease-out both; }
.overview-card h2 { font-size: 13px; font-weight: 700; margin-bottom: 20px; }
.overview-card-heading { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; }
.overview-hero { display: flex; flex-direction: column; min-height: 260px; background: #0a4fc4; border-color: #0a4fc4; color: white; }
.overview-number { font-size: 28px; font-weight: 700; line-height: 1.1; letter-spacing: -.03em; font-variant-numeric: tabular-nums; }
.overview-hero-footer { display: flex; justify-content: space-between; align-items: center; margin-top: 28px; border-top: 1px solid rgb(255 255 255 / .35); padding-top: 16px; }
.overview-hero-footer strong { font-size: 20px; }
.overview-go { display: grid; place-items: center; width: 40px; height: 40px; border-radius: 50%; align-self: start; margin-top: auto; border: 1px solid rgb(255 255 255 / .4); color: white; background: rgb(255 255 255 / .2); }
.overview-go:hover { background: rgb(255 255 255 / .3); }
.split-pills { display: flex; gap: 8px; margin-bottom: 30px; }
.split-pills > span { display: flex; align-items: center; flex-basis: 0; min-width: 60px; height: 46px; padding: 0 14px; border-radius: 12px; font-size: 14px; font-weight: 700; }
.split-out { color: #244778; background: #bcd0f7; }
.split-in { color: #49658e; background: #e8f0fd; }
.split-legend { display: flex; gap: 24px; margin-top: 26px; }
.split-legend > div { border-inline-start: 3px solid hsl(var(--primary)); padding-inline-start: 12px; }
.split-legend > div + div { border-color: #8fb4ee; }
.split-legend strong { font-size: 15px; font-weight: 600; }
.overview-progress { display: block; width: 100%; height: 7px; appearance: none; border: 0; border-radius: 99px; background: hsl(var(--secondary)); overflow: hidden; }
.overview-progress::-webkit-progress-bar { background: hsl(var(--secondary)); }
.overview-progress::-webkit-progress-value { background: hsl(var(--primary)); border-radius: inherit; }
.overview-progress::-moz-progress-bar { background: hsl(var(--primary)); border-radius: inherit; }
.overview-tag { display: inline-block; margin-top: 14px; padding: 5px 14px; border-radius: 99px; background: hsl(var(--secondary)); font-size: 12.5px; }
.overview-label { color: hsl(var(--muted-foreground)); font-size: 12px; }
.overview-dots + .overview-label { font-size: 13px; }
.overview-dots { display: grid; grid-template-columns: repeat(14,1fr); gap: 8px; margin: 26px 0 16px; }
.overview-dots i { aspect-ratio: 1; border-radius: 50%; background: hsl(var(--border)); }
.overview-dots .filled { background: hsl(var(--primary)); }
.overview-rows li { display: flex; align-items: center; gap: 12px; padding: 16px 0; border-top: 1px solid hsl(var(--border)); }
.overview-rows li:first-child { border: 0; padding-top: 4px; }
.overview-rows strong { margin-inline-start: auto; font-weight: 600; }
.overview-row-icon { display: grid; place-items: center; width: 32px; height: 32px; flex: none; border-radius: 9px; color: hsl(var(--link)); background: hsl(var(--secondary)); }
.usage-rows li { display: grid; grid-template-columns: 32px 1fr auto; gap: 0 12px; }
.usage-rows .overview-row-icon { grid-row: span 2; }
.usage-rows progress { grid-column: 2 / -1; margin-top: 6px; }
.overview-link { color: hsl(var(--link)); }
.overview-link:hover { text-decoration: underline; }
@media (max-width:1100px) { .overview-grid { grid-template-columns: repeat(2,minmax(0,1fr)); } }
@media (max-width:820px) { .overview-card { padding: 22px; } }
@media (max-width:700px) { .overview-grid { grid-template-columns: minmax(0,1fr); } .overview-hero { min-height: 220px; } .overview-number { font-size: 26px; } }
</style>
