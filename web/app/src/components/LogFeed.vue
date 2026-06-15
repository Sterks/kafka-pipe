<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import type { LogEntry } from '@/lib/types'

const props = withDefaults(defineProps<{ entries: LogEntry[]; height?: string }>(), {
  height: '420px',
})

const LEVELS = ['all', 'info', 'warn', 'error'] as const
type Level = (typeof LEVELS)[number]
const level = ref<Level>('all')
const query = ref('')
const autoscroll = ref(true)
const scroller = ref<HTMLElement | null>(null)

const rank: Record<string, number> = { trace: 0, debug: 1, info: 2, warn: 3, error: 4, fatal: 5, panic: 6 }

const filtered = computed(() => {
  const min = level.value === 'all' ? -1 : rank[level.value]
  const q = query.value.trim().toLowerCase()
  return props.entries.filter((e) => {
    if (min >= 0 && (rank[e.level] ?? 2) < min) return false
    if (q && !(`${e.message} ${e.connector ?? ''}`.toLowerCase().includes(q))) return false
    return true
  })
})

watch(
  () => props.entries.length,
  async () => {
    if (!autoscroll.value) return
    await nextTick()
    const el = scroller.value
    if (el) el.scrollTop = el.scrollHeight
  },
)

function levelClass(l: string): string {
  if (l === 'error' || l === 'fatal' || l === 'panic') return 'text-status-error'
  if (l === 'warn') return 'text-status-lagging'
  if (l === 'debug' || l === 'trace') return 'text-muted-foreground'
  return 'text-metric-out'
}

function shortTime(t: string): string {
  // ISO -> HH:MM:SS
  const i = t.indexOf('T')
  return i >= 0 ? t.slice(i + 1, i + 9) : t.slice(0, 8)
}

function fieldsText(e: LogEntry): string {
  if (!e.fields) return ''
  return Object.entries(e.fields)
    .filter(([k]) => k !== 'version' && k !== 'v')
    .map(([k, v]) => `${k}=${typeof v === 'object' ? JSON.stringify(v) : v}`)
    .join(' ')
}
</script>

<template>
  <div class="flex flex-col rounded-md border border-border bg-card">
    <div class="flex flex-wrap items-center gap-2 border-b border-border px-3 py-2">
      <div class="flex gap-1">
        <button
          v-for="l in LEVELS"
          :key="l"
          class="rounded-sm px-2 py-1 text-xs font-medium capitalize transition-colors"
          :class="level === l ? 'bg-primary/15 text-primary' : 'text-muted-foreground hover:bg-accent'"
          @click="level = l"
        >
          {{ l }}
        </button>
      </div>
      <input
        v-model="query"
        placeholder="filter…"
        class="h-7 flex-1 rounded-sm border border-border bg-background px-2 text-xs focus:border-ring focus:outline-none"
      />
      <label class="flex select-none items-center gap-1.5 text-xs text-muted-foreground">
        <input v-model="autoscroll" type="checkbox" class="accent-primary" /> tail
      </label>
      <span class="num text-xs text-muted-foreground">{{ filtered.length }}</span>
    </div>

    <div ref="scroller" class="overflow-auto font-mono text-xs" :style="{ height }">
      <div
        v-for="e in filtered"
        :key="e.seq"
        class="flex gap-2.5 border-b border-border/40 px-3 py-1 hover:bg-accent/40"
      >
        <span class="shrink-0 text-muted-foreground">{{ shortTime(e.time) }}</span>
        <span class="w-10 shrink-0 font-semibold uppercase" :class="levelClass(e.level)">{{ e.level }}</span>
        <span v-if="e.connector" class="shrink-0 text-foreground" style="min-width: 110px">{{ e.connector }}</span>
        <span class="text-secondary-foreground">{{ e.message }}</span>
        <span class="truncate text-muted-foreground">{{ fieldsText(e) }}</span>
      </div>
      <div v-if="filtered.length === 0" class="px-3 py-8 text-center text-muted-foreground">
        No log entries
      </div>
    </div>
  </div>
</template>
