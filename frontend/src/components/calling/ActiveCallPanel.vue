<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCallingStore } from '@/stores/calling'
import { callTransfersService } from '@/services/api'
import { Button } from '@/components/ui/button'
import { Phone, PhoneOff, PhoneIncoming, Mic, MicOff, ArrowRightLeft, Pause, Play, Loader2 } from 'lucide-vue-next'
import CallTransferPicker from '@/components/calling/CallTransferPicker.vue'
import { toast } from 'vue-sonner'

const { t } = useI18n()
const store = useCallingStore()
const acceptingId = ref<string | null>(null)
const decliningId = ref<string | null>(null)
const showTransferPicker = ref(false)
watch(() => store.isOnCall, isOnCall => { if (!isOnCall) showTransferPicker.value = false })

const formattedDuration = computed(() => {
  const m = Math.floor(store.callDuration / 60)
  const s = store.callDuration % 60
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
})

const displayName = computed(() => {
  if (store.isOutgoingCall) {
    return store.outgoingContactName || store.outgoingContactPhone || t('workspace.call.unknown')
  }
  if (store.activeTransfer) {
    return store.activeTransfer.contact?.profile_name || store.activeTransfer.caller_phone || t('workspace.call.unknown')
  }
  // Show first waiting transfer if not on call yet
  if (store.waitingTransfers.length > 0) {
    const transfer = store.waitingTransfers[0]
    return transfer.contact?.profile_name || transfer.caller_phone || t('workspace.call.unknown')
  }
  return t('workspace.call.unknown')
})

const statusText = computed(() => {
  if (store.isOutgoingCall) {
    switch (store.outgoingCallStatus) {
      case 'initiating': return `${t('outgoingCalls.initiating')}...`
      case 'ringing': return `${t('outgoingCalls.ringing')}...`
      case 'answered': return t('outgoingCalls.answered')
      default: return ''
    }
  }
  if (store.isOnCall && store.isOnHold) {
    return t('calling.onHold')
  }
  if (store.isOnCall) {
    return t('callTransfers.callConnected')
  }
  if (store.waitingTransfers.length > 0) {
    return t('callTransfers.incomingTransfer')
  }
  return ''
})

const showPanel = computed(() => store.isOnCall || store.waitingTransfers.length > 0)

// The first waiting transfer (for single-panel accept button)
const firstWaiting = computed(() => store.waitingTransfers[0] ?? null)

async function handleAccept(id: string) {
  acceptingId.value = id
  try {
    await store.acceptTransfer(id)
    toast.success(t('callTransfers.callConnected'))
  } catch (err: any) {
    const serverMsg = err.response?.data?.message || err.message || ''
    toast.error(t('callTransfers.acceptFailed'), {
      description: serverMsg
    })
  } finally {
    acceptingId.value = null
  }
}

async function handleDecline(id: string) {
  decliningId.value = id
  try {
    await callTransfersService.decline(id)
    // Remove this agent's ringing surface immediately. The backend records
    // this agent as tried and advances the same IVR/team transfer to the next
    // eligible member without terminating the caller's WhatsApp leg.
    store.waitingTransfers = store.waitingTransfers.filter(transfer => transfer.id !== id)
    toast.success(t('workspace.call.declined'), { description: t('workspace.call.routing') })
  } catch (err: any) {
    const serverMsg = err.response?.data?.error?.message || err.response?.data?.message || err.message || ''
    toast.error(t('workspace.call.declineFailed'), { description: serverMsg })
  } finally {
    decliningId.value = null
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="call-panel">
      <section v-if="showPanel" class="call-panel" :aria-label="statusText">
        <div class="call-panel-summary">
          <div class="call-panel-icon" :class="{ 'call-panel-ringing': !store.isOnCall }">
            <Phone v-if="store.isOnCall" class="size-5" aria-hidden="true" />
            <PhoneIncoming v-else class="size-5" aria-hidden="true" />
          </div>
          <div class="min-w-0 flex-1" aria-live="polite">
            <p class="text-xs font-semibold text-white/85">{{ statusText }}</p>
            <h2 class="truncate text-lg font-semibold tracking-tight">{{ displayName }}</h2>
          </div>
          <span v-if="store.isOnCall" class="rounded-full bg-white/15 px-3 py-1 font-mono text-sm">{{ formattedDuration }}</span>
        </div>

        <div v-if="store.isOnCall" class="flex flex-wrap justify-end gap-2 p-3">
          <Button
            size="icon" variant="outline"
            :aria-label="t(store.isMuted ? 'calling.unmute' : 'calling.mute')"
            :aria-pressed="store.isMuted"
            @click="store.toggleMute()"
          >
            <MicOff v-if="store.isMuted" aria-hidden="true" />
            <Mic v-else aria-hidden="true" />
          </Button>
          <Button
            size="icon" variant="outline"
            :aria-label="t(store.isOnHold ? 'calling.resume' : 'calling.hold')"
            @click="store.isOnHold ? store.resumeCall() : store.holdCall()"
          >
            <Play v-if="store.isOnHold" aria-hidden="true" />
            <Pause v-else aria-hidden="true" />
          </Button>
          <Button size="icon" variant="outline" :aria-label="t('callTransfers.transfer')" @click="showTransferPicker = true">
            <ArrowRightLeft aria-hidden="true" />
          </Button>
          <Button variant="destructive" @click="store.endCall()">
            <PhoneOff aria-hidden="true" /> {{ t('calling.hangup') }}
          </Button>
        </div>

        <div v-else-if="firstWaiting" class="grid grid-cols-2 gap-2 p-3">
          <Button
            variant="outline"
            :disabled="!!acceptingId || !!decliningId"
            @click="handleDecline(firstWaiting.id)"
          >
            <Loader2 v-if="decliningId" class="motion-safe:animate-spin" aria-hidden="true" />
            <PhoneOff v-else aria-hidden="true" /> {{ t('workspace.call.decline') }}
          </Button>
          <Button
            :disabled="!!acceptingId || !!decliningId"
            @click="handleAccept(firstWaiting.id)"
          >
            <Loader2 v-if="acceptingId" class="motion-safe:animate-spin" aria-hidden="true" />
            <Phone v-else aria-hidden="true" /> {{ t('workspace.call.answer') }}
          </Button>
        </div>
      </section>
    </Transition>
    <CallTransferPicker v-if="showTransferPicker && store.isOnCall" @close="showTransferPicker = false" />
  </Teleport>
</template>

<style scoped>
.call-panel {
  position: fixed;
  z-index: 50;
  inset-inline-end: max(12px, env(safe-area-inset-right));
  bottom: max(12px, env(safe-area-inset-bottom));
  width: min(360px, calc(100% - 24px));
  border: 1px solid hsl(var(--border));
  border-radius: 22px;
  background: hsl(var(--popover));
  color: hsl(var(--popover-foreground));
  box-shadow: 0 12px 42px rgb(9 27 66 / .24);
}
.call-panel-summary {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 22px;
  border-bottom: 1px solid hsl(var(--border));
  border-radius: 21px 21px 0 0;
  background: #0a4fc4;
  color: white;
}
.call-panel-icon {
  display: grid;
  flex: none;
  width: 42px;
  height: 42px;
  place-items: center;
  border-radius: 50%;
  background: rgb(255 255 255 / .18);
  color: white;
}
.call-panel-ringing { animation: call-ring 1.8s ease-out infinite; }
.call-panel-enter-active, .call-panel-leave-active { transition: opacity .2s, transform .2s; }
.call-panel-enter-from, .call-panel-leave-to { opacity: 0; transform: translateY(10px); }
@keyframes call-ring {
  from { box-shadow: 0 0 0 0 hsl(var(--primary) / .35); }
  to { box-shadow: 0 0 0 9px hsl(var(--primary) / 0); }
}
</style>
