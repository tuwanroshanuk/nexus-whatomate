<script setup lang="ts">
import { cn } from '@/lib/utils'

const props = defineProps<{
  class?: string
}>()
</script>

<template>
  <div
    :class="cn(
      'rounded-2xl border border-border bg-card text-card-foreground shadow-[var(--surface-shadow)]',
      props.class
    )"
  >
    <slot />
  </div>
</template>
