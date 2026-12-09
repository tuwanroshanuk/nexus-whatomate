<script setup lang="ts">
defineProps<{ compact?: boolean }>()
</script>

<template>
  <span class="codait-brand" :aria-label="compact ? 'Codait One' : undefined">
    <span class="codait-mark" aria-hidden="true"></span>
    <span v-if="!compact">Codait One<sup>™</sup></span>
  </span>
</template>

<style scoped>
.codait-brand {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  color: inherit;
  font-size: 1.23rem;
  font-weight: 700;
  letter-spacing: -.035em;
  line-height: 1.2;
  white-space: nowrap;
}

.codait-mark {
  width: 30px;
  height: 30px;
  flex: none;
  background: currentColor;
  mask: url('@/assets/codait-one.svg') center / contain no-repeat;
}

sup {
  position: relative;
  top: -.35em;
  margin-inline-start: 3px;
  font-size: .68em;
  font-weight: 600;
  letter-spacing: 0;
}
</style>
