<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/services/api'
import { toast } from 'vue-sonner'
import { Loader2, ArrowRight } from 'lucide-vue-next'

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
  <AuthLayout heading-id="login-heading" :panel-label="t('auth.codaitLogin.highlights')">
    <div class="login-content">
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
          <ArrowRight v-if="!isLoading" aria-hidden="true" />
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
    <template #panel>
      <p>{{ t('auth.codaitLogin.statement') }}</p>
    </template>
  </AuthLayout>
</template>

<style scoped>
.login-lead { margin:14px 0 32px; font-size:clamp(16px,1.22vw,21px); line-height:1.45; max-width:36ch; }
.login-field + .login-field { margin-top: 24px; }
.login-field label { font-size:15px; font-weight:500; }
.login-password { position:relative; }
.login-password input { padding-inline-end:70px; }
.login-toggle { position:absolute; inset-inline-end:0; bottom:0; min-height:42px; }
.login-recovery { text-align:end; margin-top:12px; }
.login-link,.login-toggle,.login-invite { color:#0738f9; font-weight:500; font-size:14px; }
.login-link:hover,.login-toggle:hover,.login-invite:hover { text-decoration:underline; }
.login-help { background:#d9e9ff; padding:12px; margin-top:12px; }
.login-submit,.login-provider { display:flex; align-items:center; gap:12px; width:100%; padding:14px 20px; }
.login-submit { justify-content:space-between; margin-top:26px; }
.login-submit svg { transition:transform 340ms var(--settle); }
.login-submit:hover svg { transform:translateX(4px); }
.login-provider { justify-content:center; border:1px solid #596386; margin-top:10px; }
.login-provider:hover { background:#d9e9ff; }
.login-sso { text-align:center; margin-top:20px; }
.login-legal { margin:22px 0 5px; font-size:14px; color:#596386; line-height:1.45; }
button:disabled { opacity:.65; cursor:wait; }
</style>
