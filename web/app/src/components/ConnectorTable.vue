<script setup lang="ts">
import { useRouter } from 'vue-router'
import type { ConnectorView } from '@/lib/types'
import StatusPill from '@/components/StatusPill.vue'
import Sparkline from '@/components/Sparkline.vue'
import { fmtBytes, fmtRate } from '@/lib/utils'

defineProps<{ connectors: ConnectorView[]; series: Record<string, number[]> }>()
const router = useRouter()

function sparkColor(cls: string): string {
  if (cls.startsWith('pg.')) return 'var(--metric-in)'
  return 'var(--metric-out)'
}
</script>

<template>
  <table class="w-full border-collapse">
    <thead>
      <tr class="text-[11px] uppercase tracking-[0.06em] text-muted-foreground">
        <th class="border-b border-border px-3 py-2 text-left font-semibold">Name</th>
        <th class="border-b border-border px-3 py-2 text-left font-semibold">Status</th>
        <th class="border-b border-border px-3 py-2 text-right font-semibold">Lag</th>
        <th class="border-b border-border px-3 py-2 text-right font-semibold">msg/s</th>
        <th class="w-[90px] border-b border-border px-3 py-2 text-left font-semibold">Trend</th>
      </tr>
    </thead>
    <tbody>
      <tr
        v-for="c in connectors"
        :key="c.name"
        class="cursor-pointer transition-colors hover:bg-accent"
        @click="router.push(`/connectors/${c.name}`)"
      >
        <td class="border-b border-border/50 px-3 py-2">
          <div class="font-medium">{{ c.name }}</div>
          <div class="num text-[11px] text-muted-foreground">{{ c.class }}</div>
        </td>
        <td class="border-b border-border/50 px-3 py-2">
          <StatusPill :state="c.state" />
        </td>
        <td class="num border-b border-border/50 px-3 py-2 text-right">
          {{ c.metrics.lag_bytes ? fmtBytes(c.metrics.lag_bytes) : '—' }}
        </td>
        <td class="num border-b border-border/50 px-3 py-2 text-right">
          {{ fmtRate(c.rates.produced_per_sec + c.rates.consumed_per_sec) }}
        </td>
        <td class="border-b border-border/50 px-3 py-2">
          <Sparkline :values="series[c.name] ?? []" :color="sparkColor(c.class)" :width="80" :height="22" />
        </td>
      </tr>
      <tr v-if="connectors.length === 0">
        <td colspan="5" class="px-3 py-8 text-center text-sm text-muted-foreground">No connectors</td>
      </tr>
    </tbody>
  </table>
</template>
