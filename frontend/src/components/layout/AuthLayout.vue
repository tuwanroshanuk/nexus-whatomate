<script setup lang="ts">
import CodaitBrand from './CodaitBrand.vue'

defineProps<{ headingId: string; panelLabel: string }>()
</script>

<template>
  <main class="auth-layout">
    <section class="auth-main" :aria-labelledby="headingId">
      <div class="auth-content">
        <div class="auth-brand"><CodaitBrand /></div>
        <slot />
      </div>
    </section>
    <aside class="auth-panel" :aria-label="panelLabel">
      <slot name="panel" />
    </aside>
  </main>
</template>

<style scoped>
.auth-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr);
  gap: 24px;
  min-height: 100svh;
  padding: max(12px, env(safe-area-inset-top)) max(12px, env(safe-area-inset-right))
    max(12px, env(safe-area-inset-bottom)) max(12px, env(safe-area-inset-left));
  background: hsl(var(--background));
  color: hsl(var(--foreground));
}

.auth-main {
  display: grid;
  place-items: center;
  padding: 40px clamp(24px, 6vw, 96px);
}

.auth-content {
  width: 100%;
  max-width: 380px;
  text-align: center;
}

.auth-brand {
  display: flex;
  justify-content: center;
  margin-bottom: 48px;
}

.auth-panel {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  padding-inline: clamp(24px, 3.4vw, 52px);
  overflow: hidden;
  border-radius: 22px;
  color: #d6e6ff;
  background:
    radial-gradient(120% 70% at 100% 0%, #1c6fd1, transparent 55%),
    radial-gradient(100% 60% at 0% 0%, #1a5f8f, transparent 55%),
    linear-gradient(180deg, #0b3a8a, #041f5c 55%, #021445);
}

@media (max-width: 820px) {
  .auth-layout { grid-template-columns: minmax(0, 1fr); }
  .auth-main { padding: 48px 20px 24px; }
  .auth-brand { margin-bottom: 36px; }
  .auth-panel { min-height: 280px; }
}
</style>
