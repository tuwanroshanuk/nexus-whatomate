<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { toast } from 'vue-sonner'
import { Loader2 } from 'lucide-vue-next'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const fullName = ref('')
const email = ref('')
const password = ref('')
const confirmPassword = ref('')
const isLoading = ref(false)

const organizationId = computed(() => typeof route.query.org === 'string' ? route.query.org.trim() : '')

const handleRegister = async () => {
  if (!organizationId.value) {
    toast.error(t('auth.invitationRequired'))
    return
  }

  if (!fullName.value || !email.value || !password.value) {
    toast.error(t('auth.fillAllFields'))
    return
  }

  if (password.value !== confirmPassword.value) {
    toast.error(t('auth.passwordsMismatch'))
    return
  }

  if (password.value.length < 8) {
    toast.error(t('auth.passwordTooShort'))
    return
  }

  isLoading.value = true

  try {
    await authStore.register({
      full_name: fullName.value,
      email: email.value,
      password: password.value,
      organization_id: organizationId.value
    })
    toast.success(t('auth.registrationSuccess'))
    router.push('/')
  } catch (error: any) {
    const message = error.response?.data?.message || t('auth.registrationFailed')
    toast.error(message)
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <AuthLayout heading-id="register-heading" panel-label="Codait One">
    <h1 id="register-heading" class="text-[2rem] font-semibold tracking-tight">
      {{ $t(organizationId ? 'auth.createAccount' : 'auth.codaitLogin.invitationTitle') }}
    </h1>
    <p class="mt-2 text-muted-foreground">
      {{ $t(organizationId ? 'auth.createAccountDesc' : 'auth.invitationRequired') }}
    </p>
    <form v-if="organizationId" class="mt-8 space-y-4 text-start" @submit.prevent="handleRegister">
      <div class="space-y-2">
        <Label for="fullName">{{ $t('auth.fullName') }}</Label>
        <Input
          id="fullName"
          v-model="fullName"
          type="text"
          :placeholder="$t('auth.fullNamePlaceholder')"
          required
          :disabled="isLoading"
          autocomplete="name"
        />
      </div>
      <div class="space-y-2">
        <Label for="email">{{ $t('common.email') }}</Label>
        <Input
          id="email"
          v-model="email"
          type="email"
          :placeholder="$t('auth.emailPlaceholder')"
          required
          :disabled="isLoading"
          autocomplete="email"
        />
      </div>
      <div class="space-y-2">
        <Label for="password">{{ $t('auth.password') }}</Label>
        <Input
          id="password"
          v-model="password"
          type="password"
          :placeholder="$t('auth.passwordMinLength')"
          required
          :disabled="isLoading"
          autocomplete="new-password"
        />
      </div>
      <div class="space-y-2">
        <Label for="confirmPassword">{{ $t('auth.confirmPassword') }}</Label>
        <Input
          id="confirmPassword"
          v-model="confirmPassword"
          type="password"
          :placeholder="$t('auth.confirmPasswordPlaceholder')"
          required
          :disabled="isLoading"
          autocomplete="new-password"
        />
      </div>
      <Button type="submit" class="w-full" :disabled="isLoading">
        <Loader2 v-if="isLoading" class="h-4 w-4 motion-safe:animate-spin" aria-hidden="true" />
        {{ $t('auth.createAccountBtn') }}
      </Button>
    </form>
    <Button as-child variant="outline" class="mt-5 w-full">
      <RouterLink to="/login">{{ $t('auth.signIn') }}</RouterLink>
    </Button>
    <template #panel>
      <p class="mb-16 text-[clamp(2rem,4.5vw,4.5rem)] leading-[1.08] tracking-tight">
        {{ $t('auth.codaitLogin.oneWorkspace') }}<br />
        {{ $t('auth.codaitLogin.wholeTeam') }}
      </p>
    </template>
  </AuthLayout>
</template>
