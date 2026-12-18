<script setup lang="ts">
import { ArrowUpRight } from 'lucide-vue-next'
import CodaitBrand from './CodaitBrand.vue'
defineProps<{ headingId: string; panelLabel: string }>()
</script>

<template>
  <main class="auth-layout">
    <header class="auth-brand"><CodaitBrand /></header>
    <section class="auth-main" :aria-labelledby="headingId">
      <div class="auth-content"><slot /></div>
    </section>
    <aside class="auth-panel" :aria-label="panelLabel">
      <slot name="panel" />
    </aside>
    <footer class="auth-footer"><a href="https://codait.uk/">Codait Digital <ArrowUpRight class="inline size-4" aria-hidden="true" /></a></footer>
  </main>
</template>

<style scoped>
.auth-layout {
  --foreground: 231 68% 13%;
  --primary: 228 95% 50%;
  --primary-foreground: 0 0% 100%;
  --muted-foreground: 227 20% 43%;
  --card: 0 0% 100%;
  --ring: 228 95% 50%;
  color-scheme: light;
  display: grid;
  grid-template-columns: 17fr 2.5fr 11fr 1.5fr;
  grid-template-rows: auto 1fr auto;
  min-height: 100svh;
  color: #321667;
  background: linear-gradient(90deg, #d9e9ff 31.25%, #eadcff 31.25%);
}
.auth-brand,.auth-footer { grid-column: 1/-1; padding: clamp(24px, 3.125vw, 64px) 6.25vw; }
.auth-brand { display:flex; align-items:center; }
.auth-brand :deep(.codait-brand) { font-size: 22px; letter-spacing: -.045em; }
.auth-main {
  align-self:center;
  margin-inline-start:6.25vw;
  background:#fff;
  color:#0b1239;
  padding: clamp(38px, 4.5vw, 90px) clamp(32px, 6.25vw, 124px);
  animation: account-in 570ms var(--settle) both;
}
.auth-content { max-width: 540px; margin: auto; }
.auth-content :deep(h1) { font: 400 clamp(42px, 4vw, 72px)/1.1 var(--display); letter-spacing:-.035em; }
.auth-content :deep(input) {
  background: white;
  border: 0;
  border-radius:0;
  border-bottom: 1px solid #596386;
  width:100%;
  color:#0b1239;
  padding-inline:0;
  height:43px;
  font-size:17px;
  outline:none;
}
.auth-content :deep(input:focus) { border-color:#0738f9;box-shadow:0 1px #0738f9; }
.auth-content :deep(button[type=submit]) {
  color:white;
  background:#0738f9;
  font-size:17px;
  font-weight:500;
  border-radius:0;
  min-height:54px;
  transition:background .25s var(--settle);
}
.auth-content :deep(button[type=submit]:hover) { background:#092db0; }
.auth-panel {
  grid-column:3;
  align-self:center;
  color:#3a196e;
  font:400 clamp(60px, 7.2vw, 155px)/1.055 var(--display);
  letter-spacing:-.036em;
  animation: account-in 650ms 80ms var(--settle) both;
}
.auth-panel :deep(p) { width:120%; transform:scaleX(.83333); transform-origin:left; }
.auth-footer { font-size:15px; font-weight:500; }
.auth-footer a:hover { text-decoration:underline; }
@keyframes account-in { from { opacity:0; transform:translateY(22px); } }
@media(max-width:960px) {
  .auth-layout { grid-template-columns: 53fr 5fr 39fr 3fr; background:linear-gradient(90deg,#d9e9ff 40%,#eadcff 40%); }
  .auth-main { margin-inline-start:4vw; padding:36px; }
}
@media(max-width:760px) {
  .auth-layout { grid-template-columns: minmax(0,1fr); padding:0 5.3vw; }
  .auth-brand,.auth-footer { padding:28px 0; }
  .auth-main { margin:0; padding:clamp(24px,7vw,52px); }
  .auth-panel { grid-column:1; font-size:clamp(42px,12vw,70px); padding:36px 0 8px; }
  .auth-panel :deep(p) { transform:none; width:100%; }
}
</style>
