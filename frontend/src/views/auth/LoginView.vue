<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useIntervalFn, usePreferredReducedMotion } from '@vueuse/core'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/services/api'
import { toast } from 'vue-sonner'
import { Loader2, Pause, Play } from 'lucide-vue-next'

const { t } = useI18n()

interface SSOProvider {
  provider: string
  name: string
}

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const showRecoveryHelp = ref(false)
const isLoading = ref(false)
const ssoProviders = ref<SSOProvider[]>([])

// SSO provider icons (using simple SVG paths)
const providerIcons: Record<string, string> = {
  google: 'M12.545,10.239v3.821h5.445c-0.712,2.315-2.647,3.972-5.445,3.972c-3.332,0-6.033-2.701-6.033-6.032s2.701-6.032,6.033-6.032c1.498,0,2.866,0.549,3.921,1.453l2.814-2.814C17.503,2.988,15.139,2,12.545,2C7.021,2,2.543,6.477,2.543,12s4.478,10,10.002,10c8.396,0,10.249-7.85,9.426-11.748L12.545,10.239z',
  microsoft: 'M11 11H3V3h8v8zm10 0h-8V3h8v8zM11 21H3v-8h8v8zm10 0h-8v-8h8v8z',
  github: 'M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z',
  facebook: 'M24 12.073c0-6.627-5.373-12-12-12s-12 5.373-12 12c0 5.99 4.388 10.954 10.125 11.854v-8.385H7.078v-3.47h3.047V9.43c0-3.007 1.792-4.669 4.533-4.669 1.312 0 2.686.235 2.686.235v2.953H15.83c-1.491 0-1.956.925-1.956 1.874v2.25h3.328l-.532 3.47h-2.796v8.385C19.612 23.027 24 18.062 24 12.073z',
  custom: 'M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8zm-1-13h2v6h-2zm0 8h2v2h-2z'
}

const slides = [
  ['everyConversation', 'oneWorkspace', 'wholeTeam'],
  ['reachCustomers', 'whereTheyAre'],
  ['builtForCompany', 'companyOnly']
]
const currentSlide = ref(0)
const previousSlide = ref(-1)
const reducedMotion = usePreferredReducedMotion()
const autoplay = ref(true)

function selectSlide(index: number) {
  if (index === currentSlide.value) return
  previousSlide.value = currentSlide.value
  currentSlide.value = index
}

const { pause, resume, isActive: isPlaying } = useIntervalFn(
  () => selectSlide((currentSlide.value + 1) % slides.length),
  4500,
  { immediate: false }
)

watch([autoplay, reducedMotion], ([enabled, motion]) => {
  if (enabled && motion !== 'reduce') {
    resume()
  } else {
    pause()
  }
}, { immediate: true })

function jumpToSlide(index: number) {
  selectSlide(index)
  if (isPlaying.value) resume()
}

onMounted(async () => {
  // Check for SSO error in query params
  const ssoError = route.query.sso_error as string
  if (ssoError) {
    toast.error(decodeURIComponent(ssoError))
    // Clear the error from URL
    router.replace({ query: { ...route.query, sso_error: undefined } })
  }

  // Fetch enabled SSO providers
  try {
    const response = await api.get('/auth/sso/providers')
    ssoProviders.value = response.data.data || []
  } catch {
    ssoProviders.value = []
  }
})

const handleLogin = async () => {
  if (isLoading.value) return

  isLoading.value = true

  try {
    await authStore.login(email.value.trim(), password.value)
    toast.success(t('auth.loginSuccess'))

    const redirect = route.query.redirect as string
    router.push(redirect || '/')
  } catch (error: any) {
    const message = error.response?.data?.message || t('auth.invalidCredentials')
    toast.error(message)
  } finally {
    isLoading.value = false
  }
}

const initiateSSO = (provider: string) => {
  const basePath = ((window as any).__BASE_PATH__ ?? '').replace(/\/$/, '')
  window.location.href = `${basePath}/api/auth/sso/${provider}/init`
}
</script>

<template>
  <main class="login-page">
    <section class="login-main" aria-labelledby="login-heading">
      <div class="login-content">
        <div class="login-brand">
          <span class="login-logo" aria-hidden="true"></span>
          <span>Codait One<sup>™</sup></span>
        </div>
        <h1 id="login-heading">{{ t('auth.codaitLogin.welcome') }}</h1>
        <p class="login-lead">{{ t('auth.codaitLogin.description') }}</p>

        <form @submit.prevent="handleLogin">
          <div class="login-field">
            <label for="email">{{ t('auth.codaitLogin.emailAddress') }}</label>
            <input
              id="email"
              v-model="email"
              name="email"
              type="email"
              autocomplete="email"
              :disabled="isLoading"
              required
            />
          </div>
          <div class="login-field">
            <label for="password">{{ t('auth.password') }}</label>
            <div class="login-password">
              <input
                id="password"
                v-model="password"
                name="password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="current-password"
                :disabled="isLoading"
                required
              />
              <button
                class="login-toggle"
                type="button"
                aria-controls="password"
                @click="showPassword = !showPassword"
              >
                {{ t(showPassword ? 'auth.codaitLogin.hide' : 'auth.codaitLogin.show') }}
              </button>
            </div>
          </div>
          <div class="login-recovery">
            <button
              class="login-link"
              type="button"
              aria-controls="recovery-help"
              :aria-expanded="showRecoveryHelp"
              @click="showRecoveryHelp = !showRecoveryHelp"
            >
              {{ t('auth.codaitLogin.forgotPassword') }}
            </button>
          </div>
          <p v-show="showRecoveryHelp" id="recovery-help" class="login-help">
            {{ t('auth.codaitLogin.recoveryHelp') }}
          </p>
          <button class="login-submit" type="submit" :disabled="isLoading">
            <Loader2 v-if="isLoading" class="h-4 w-4 motion-safe:animate-spin" aria-hidden="true" />
            {{ t(isLoading ? 'auth.codaitLogin.loggingIn' : 'auth.codaitLogin.logIn') }}
          </button>
        </form>

        <div v-if="ssoProviders.length" class="login-sso">
          <p>{{ t('auth.orContinueWith') }}</p>
          <button
            v-for="provider in ssoProviders"
            :key="provider.provider"
            class="login-provider"
            type="button"
            :disabled="isLoading"
            @click="initiateSSO(provider.provider)"
          >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path :d="providerIcons[provider.provider] || providerIcons.custom" />
            </svg>
            {{ provider.provider === 'google' ? t('auth.codaitLogin.googleLogin') : provider.name }}
          </button>
        </div>

        <p class="login-legal">{{ t('auth.codaitLogin.companyAccess') }}</p>
        <RouterLink class="login-invite" to="/register">
          {{ t('auth.codaitLogin.registerWithInvitation') }}
        </RouterLink>
      </div>
    </section>

    <aside class="login-highlights" :aria-label="t('auth.codaitLogin.highlights')">
      <div class="login-stage" :aria-live="isPlaying ? 'off' : 'polite'">
        <p
          v-for="(lines, index) in slides"
          :key="index"
          class="login-slide"
          :class="{ 'is-current': currentSlide === index, 'is-leaving': previousSlide === index }"
          :aria-hidden="currentSlide !== index"
        >
          <span v-for="(line, lineIndex) in lines" :key="line" :style="{ '--line': lineIndex }">
            {{ t(`auth.codaitLogin.${line}`) }}
          </span>
        </p>
      </div>
      <div class="login-dots" role="group" :aria-label="t('auth.codaitLogin.slides')">
        <button
          v-for="(_, index) in slides"
          :key="index"
          type="button"
          :aria-label="t('auth.codaitLogin.slide', { number: index + 1 })"
          :aria-current="currentSlide === index ? 'true' : undefined"
          @click="jumpToSlide(index)"
        ></button>
      </div>
      <button
        v-if="reducedMotion !== 'reduce'"
        class="login-playback"
        type="button"
        :aria-label="t(autoplay ? 'auth.codaitLogin.pause' : 'auth.codaitLogin.play')"
        @click="autoplay = !autoplay"
      >
        <Pause v-if="autoplay" :size="15" aria-hidden="true" />
        <Play v-else :size="15" aria-hidden="true" />
      </button>
    </aside>
  </main>
</template>

<style scoped>
.login-page {
  --login-bg: #fff;
  --login-text: #1d2327;
  --login-body: #101517;
  --login-muted: #646970;
  --login-line: #c9cbcd;
  --login-button: #0a4fc4;
  --login-button-hover: #083f9c;
  --login-button-text: #fff;
  --login-accent: #0a4fc4;
  --login-logo: #000;

  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr);
  gap: 24px;
  min-height: 100svh;
  padding: max(12px, env(safe-area-inset-top)) max(12px, env(safe-area-inset-right))
    max(12px, env(safe-area-inset-bottom)) max(12px, env(safe-area-inset-left));
  background: var(--login-bg);
  color: var(--login-text);
}

.dark .login-page {
  --login-bg: #101214;
  --login-text: #f0f2f4;
  --login-body: #e2e5e8;
  --login-muted: #9aa1a8;
  --login-line: #404447;
  --login-button: #3b82f6;
  --login-button-hover: #5b9bff;
  --login-button-text: #06122b;
  --login-accent: #77aaff;
  --login-logo: #f0f2f4;
  color-scheme: dark;
}

.login-main {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px clamp(24px, 6vw, 96px);
}

.login-content {
  width: 100%;
  max-width: 380px;
  text-align: center;
}

.login-brand {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 56px;
  color: var(--login-logo);
  font-size: 18px;
  font-weight: 700;
  letter-spacing: -.02em;
}

.login-brand sup {
  position: relative;
  top: .15em;
  margin-inline-start: 2px;
  font-size: .45em;
  font-weight: 500;
  vertical-align: top;
}

.login-logo {
  width: 28px;
  height: 28px;
  background: currentColor;
  mask: url('@/assets/codait-one-login.svg') center / contain no-repeat;
}

h1 {
  margin-bottom: 12px;
  font-size: clamp(24px, 2.4vw, 30px);
  font-weight: 500;
  letter-spacing: -.01em;
  line-height: 1.15;
}

.login-lead {
  margin-bottom: 40px;
  color: var(--login-body);
  font-size: 15px;
  line-height: 1.6;
}

.login-field {
  margin-bottom: 28px;
  text-align: start;
}

.login-field label {
  display: block;
  margin-bottom: 2px;
  color: var(--login-muted);
  font-size: 13px;
  font-weight: 500;
}

.login-field input {
  width: 100%;
  height: 42px;
  border-bottom: 1px solid var(--login-line);
  border-radius: 0;
  background: transparent;
  font-size: 16px;
}

.login-field input:focus {
  outline: none;
  border-bottom-color: var(--login-accent);
  box-shadow: 0 1px var(--login-accent);
}

.login-password {
  position: relative;
}

.login-password input {
  padding-inline-end: 76px;
}

.login-toggle {
  position: absolute;
  inset-inline-end: 0;
  bottom: 2px;
  height: 40px;
  padding-inline: 4px;
  border-radius: 4px;
  color: var(--login-accent);
  font-size: 15px;
  font-weight: 500;
}

.login-recovery {
  margin-bottom: 28px;
  text-align: end;
}

.login-link,
.login-invite {
  color: var(--login-accent);
  font-size: 13px;
  text-decoration: underline;
  text-underline-offset: 2px;
}

.login-link {
  min-height: 24px;
}

.login-help {
  margin: -16px 0 20px;
  color: var(--login-muted);
  font-size: 13px;
  text-align: end;
}

.login-submit,
.login-provider {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border-radius: 4px;
}

.login-submit {
  min-height: 44px;
  padding: 10px 16px;
  background: var(--login-button);
  color: var(--login-button-text);
  font-weight: 500;
}

.login-submit:hover:enabled {
  background: var(--login-button-hover);
}

.login-submit:disabled,
.login-provider:disabled {
  opacity: .7;
}

.login-content button:focus-visible,
.login-content a:focus-visible {
  outline: 2px solid var(--login-accent);
  outline-offset: 3px;
}

.login-sso {
  display: grid;
  gap: 8px;
  margin-top: 24px;
  color: var(--login-muted);
  font-size: 13px;
}

.login-provider {
  min-height: 40px;
  border: 1px solid var(--login-line);
  color: var(--login-text);
}

.login-provider:hover:enabled {
  background: color-mix(in srgb, var(--login-accent) 8%, var(--login-bg));
}

.login-legal {
  margin-top: 32px;
  color: var(--login-muted);
  font-size: 13px;
  line-height: 1.65;
}

.login-invite {
  display: inline-block;
  margin-top: 8px;
}

.login-highlights {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  padding-inline: clamp(24px, 3.4vw, 52px);
  overflow: hidden;
  border-radius: 22px;
  background:
    radial-gradient(120% 70% at 100% 0%, #1c6fd1, transparent 55%),
    radial-gradient(100% 60% at 0% 0%, #1a5f8f, transparent 55%),
    linear-gradient(180deg, #0b3a8a, #041f5c 55%, #021445);
}

.login-stage {
  display: grid;
  margin-block: 24px clamp(60px, 9vh, 100px);
}

.login-slide {
  grid-area: 1 / 1;
  color: #d6e6ff;
  font-size: clamp(34px, 4.6vw, 72px);
  font-weight: 400;
  letter-spacing: -.025em;
  line-height: 1.08;
}

.login-slide span {
  display: block;
  opacity: 0;
  transform: translateY(48px);
}

.login-slide.is-current span {
  opacity: 1;
  transform: none;
  transition: opacity .8s ease, transform .9s cubic-bezier(.2, .8, .2, 1);
  transition-delay: calc(var(--line) * .12s + .45s);
}

.login-slide.is-leaving span {
  transform: translateY(-48px);
  transition: opacity .3s ease, transform .4s ease;
}

.login-dots {
  position: absolute;
  bottom: 17px;
  left: 50%;
  display: flex;
  gap: 4px;
  align-items: center;
  transform: translateX(-50%);
}

.login-dots button {
  display: grid;
  min-width: 24px;
  height: 30px;
  place-items: center;
  padding-inline: 4px;
  border-radius: 99px;
}

.login-dots button::after {
  width: 9px;
  height: 9px;
  border-radius: inherit;
  background: rgb(255 255 255 / 42%);
  content: '';
  transition: width .4s ease, background .4s ease;
}

.login-dots button[aria-current='true']::after {
  width: 28px;
  background: #fff;
}

.login-playback {
  position: absolute;
  inset-inline-end: 24px;
  bottom: 17px;
  display: grid;
  width: 30px;
  height: 30px;
  place-items: center;
  border-radius: 4px;
  color: #d6e6ff;
}

.login-highlights button:focus-visible {
  outline: 2px solid #fff;
  outline-offset: 2px;
}

@media (prefers-reduced-motion: reduce) {
  .login-slide.is-current span,
  .login-slide.is-leaving span,
  .login-dots button::after {
    transition: none;
  }
}

@media (max-width: 820px) {
  .login-page {
    grid-template-columns: minmax(0, 1fr);
  }

  .login-main {
    padding: 48px 20px 24px;
  }

  .login-brand {
    margin-bottom: 36px;
  }

  .login-highlights {
    min-height: 280px;
  }

  .login-slide {
    font-size: 32px;
  }

  .login-stage {
    margin-bottom: 56px;
  }
}
</style>
