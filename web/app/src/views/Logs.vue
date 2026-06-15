<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useLogs } from '@/composables/logs'
import LogFeed from '@/components/LogFeed.vue'

const route = useRoute()
const connector = computed(() => (route.query.connector as string) || undefined)

// Re-mount the feed when the connector filter changes (key on route).
const { entries, connected } = useLogs(connector.value)
</script>

<template>
  <div>
    <div class="mb-4 flex items-center gap-3">
      <h1 class="text-2xl font-semibold tracking-tight">Logs</h1>
      <span v-if="connector" class="num text-sm text-muted-foreground">· {{ connector }}</span>
      <div class="flex-1" />
      <span
        class="inline-flex h-7 items-center gap-2 rounded-full border border-border px-2.5 text-xs"
        :class="connected ? 'text-status-running' : 'text-muted-foreground'"
      >
        <span class="h-[7px] w-[7px] rounded-full" :class="connected ? 'animate-status-pulse bg-status-running' : 'bg-status-paused'" />
        {{ connected ? 'streaming' : 'connecting' }}
      </span>
    </div>
    <LogFeed :entries="entries" height="calc(100vh - 170px)" />
  </div>
</template>
