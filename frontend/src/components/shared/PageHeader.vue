<script setup lang="ts">
import { Button } from '@/components/ui/button'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'
import { ArrowLeft } from 'lucide-vue-next'
import type { Component } from 'vue'

defineProps<{
  title: string
  description?: string
  subtitle?: string
  icon?: Component
  iconGradient?: string
  backLink?: string
  breadcrumbs?: Array<{ label: string; href?: string }>
}>()
</script>

<template>
  <header class="inner-header">
    <div class="flex flex-wrap items-center gap-y-3 gap-x-2">
      <Button v-if="backLink" as-child variant="ghost" size="icon" class="mr-3">
        <RouterLink :to="backLink" :aria-label="$t('workspace.back')">
          <ArrowLeft class="h-5 w-5" />
        </RouterLink>
      </Button>
      <div
        v-if="icon"
        class="inner-header-icon"
      >
        <component :is="icon" class="size-[18px]" />
      </div>
      <div class="min-w-[12rem] flex-1">
        <h1 class="text-[22px] leading-[1.2] font-bold tracking-tight text-foreground">{{ title }}</h1>
        <template v-if="breadcrumbs?.length">
          <Breadcrumb>
            <BreadcrumbList>
              <template v-for="(crumb, index) in breadcrumbs" :key="index">
                <BreadcrumbItem>
                  <BreadcrumbLink v-if="crumb.href" :href="crumb.href">
                    {{ crumb.label }}
                  </BreadcrumbLink>
                  <BreadcrumbPage v-else>{{ crumb.label }}</BreadcrumbPage>
                </BreadcrumbItem>
                <BreadcrumbSeparator v-if="index < breadcrumbs.length - 1" />
              </template>
            </BreadcrumbList>
          </Breadcrumb>
        </template>
        <p v-else-if="description || subtitle" class="mt-[2px] text-[13px] text-muted-foreground">
          {{ description || subtitle }}
        </p>
      </div>
      <slot name="actions" />
    </div>
  </header>
</template>
