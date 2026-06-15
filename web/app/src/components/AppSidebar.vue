<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useDashboard } from '@/composables/dashboard'
import { Activity, Database, Boxes, ScrollText, Table2 } from 'lucide-vue-next'

const { connectors } = useDashboard()
const route = useRoute()

const counts = computed(() => {
  const by: Record<string, number> = {}
  for (const c of connectors.value) by[c.class] = (by[c.class] ?? 0) + 1
  return by
})
const isOverview = computed(() => route.path === '/')
const isTables = computed(() => route.path === '/tables')
const isLogs = computed(() => route.path === '/logs')
</script>

<template>
  <aside class="flex w-[248px] shrink-0 flex-col gap-0.5 border-r border-sidebar-border bg-sidebar p-2">
    <div class="px-3 pb-1.5 pt-1 text-[11px] font-semibold uppercase tracking-[0.08em] text-muted-foreground">
      Обзор
    </div>
    <RouterLink
      to="/"
      class="flex items-center gap-2.5 rounded-md px-3 py-2 text-[13px]"
      :class="isOverview ? 'bg-primary/15 font-semibold text-primary' : 'text-sidebar-foreground hover:bg-sidebar-accent hover:text-foreground'"
    >
      <Activity class="h-4 w-4" /> Overview
    </RouterLink>
    <RouterLink
      to="/tables"
      class="flex items-center gap-2.5 rounded-md px-3 py-2 text-[13px]"
      :class="isTables ? 'bg-primary/15 font-semibold text-primary' : 'text-sidebar-foreground hover:bg-sidebar-accent hover:text-foreground'"
    >
      <Table2 class="h-4 w-4" /> Flows
    </RouterLink>

    <div class="px-3 pb-1.5 pt-3 text-[11px] font-semibold uppercase tracking-[0.08em] text-muted-foreground">
      Коннекторы
    </div>
    <div
      v-for="(n, cls) in counts"
      :key="cls"
      class="flex items-center gap-2.5 rounded-md px-3 py-2 text-[13px] text-sidebar-foreground"
    >
      <Database v-if="String(cls).startsWith('pg')" class="h-4 w-4" />
      <Boxes v-else class="h-4 w-4" />
      <span>{{ cls }}</span>
      <span class="num ml-auto text-[11px] text-muted-foreground">{{ n }}</span>
    </div>

    <div class="px-3 pb-1.5 pt-3 text-[11px] font-semibold uppercase tracking-[0.08em] text-muted-foreground">
      Система
    </div>
    <RouterLink
      to="/logs"
      class="flex items-center gap-2.5 rounded-md px-3 py-2 text-[13px]"
      :class="isLogs ? 'bg-primary/15 font-semibold text-primary' : 'text-sidebar-foreground hover:bg-sidebar-accent hover:text-foreground'"
    >
      <ScrollText class="h-4 w-4" /> Logs
    </RouterLink>
  </aside>
</template>
