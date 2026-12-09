<script setup lang="ts">
import CodaitBrand from '@/components/layout/CodaitBrand.vue'
import { Button } from '@/components/ui/button'
import { Home, ArrowLeft } from 'lucide-vue-next'
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-background p-4">
    <div class="w-full max-w-md rounded-[22px] border border-border bg-card p-8 text-center">
      <CodaitBrand />
      <h1 class="mt-7 text-6xl font-bold tracking-tight text-primary">404</h1>
      <h2 class="text-2xl font-semibold mt-4">{{ $t('notFound.title') }}</h2>
      <p class="text-muted-foreground mt-2 max-w-md">
        {{ $t('notFound.description') }}
      </p>
      <div class="flex items-center justify-center gap-4 mt-8">
        <Button variant="outline" @click="$router.back()">
          <ArrowLeft class="h-4 w-4 mr-2" />
          {{ $t('notFound.goBack') }}
        </Button>
        <Button as-child>
          <RouterLink to="/">
            <Home class="h-4 w-4 mr-2" />
            {{ $t('notFound.goHome') }}
          </RouterLink>
        </Button>
      </div>
    </div>
  </div>
</template>
