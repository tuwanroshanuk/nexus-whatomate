<script setup lang="ts">
import { watch } from 'vue'
import ConfirmDialog from '@/components/shared/ConfirmDialog.vue'
import { confirmationDescription, finishConfirmation } from '@/composables/useConfirmation'
import { RouterView, useRoute } from 'vue-router'
import { Toaster } from 'vue-sonner'
import { TooltipProvider } from '@/components/ui/tooltip'
import { useColorMode } from '@/composables/useColorMode'

const route = useRoute()
watch(() => route.fullPath, () => finishConfirmation(false))

// Initialize color mode early
const { colorMode } = useColorMode()
</script>

<template>
  <TooltipProvider>
    <div class="min-h-screen bg-background font-sans antialiased">
      <RouterView />
      <ConfirmDialog :open="!!confirmationDescription" :title="$t('common.confirm')" :description="confirmationDescription" :confirm-label="$t('common.confirm')" :cancel-label="$t('common.cancel')" variant="destructive" @update:open="open => { if (!open) finishConfirmation(false) }" @confirm="finishConfirmation(true)" />
      <Toaster position="bottom-center" richColors :theme="colorMode" offset="24px" :toast-options="{ classes: { toast: 'codait-toast' } }" />
    </div>
  </TooltipProvider>
</template>
