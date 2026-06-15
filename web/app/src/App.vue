<script setup lang="ts">
import { computed } from 'vue'
import AppSidebar from '@/components/AppSidebar.vue'
import { useDashboard } from '@/composables/dashboard'

const { connected } = useDashboard()

function toggleTheme() {
  const el = document.documentElement
  el.classList.toggle('dark')
}
const live = computed(() => connected.value)
</script>

<template>
  <div class="grid min-h-screen grid-rows-[52px_1fr]">
    <header class="col-span-2 flex items-center gap-4 border-b border-border bg-card px-4">
      <div class="flex items-center gap-2.5 font-bold tracking-tight">
        <div class="h-[22px] w-[22px] rounded-[5px] bg-gradient-to-br from-primary to-metric-out" />
        kafka-pipe <span class="font-medium text-muted-foreground">control room</span>
      </div>
      <div class="flex-1" />
      <span
        class="inline-flex h-7 items-center gap-2 rounded-full border border-border bg-background px-2.5 text-xs"
        :class="live ? 'text-status-running' : 'text-muted-foreground'"
      >
        <span
          class="h-[7px] w-[7px] rounded-full"
          :class="live ? 'animate-status-pulse bg-status-running' : 'bg-status-paused'"
        />
        {{ live ? 'live · SSE' : 'polling' }}
      </span>
      <button
        class="flex h-7 w-7 items-center justify-center rounded-sm border border-border text-muted-foreground hover:text-foreground"
        title="Toggle theme"
        @click="toggleTheme"
      >
        ☾
      </button>
    </header>

    <div class="grid grid-cols-[248px_1fr] overflow-hidden">
      <AppSidebar />
      <main class="overflow-auto px-6 py-5">
        <RouterView :key="$route.fullPath" />
      </main>
    </div>
  </div>
</template>
