<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useDashboard, DESTINATIONS } from '@/composables/dashboard'
import Card from '@/components/ui/Card.vue'
import StatusPill from '@/components/StatusPill.vue'
import Sparkline from '@/components/Sparkline.vue'
import { fmtInt, fmtRate } from '@/lib/utils'

const { flows, flowConns, connected } = useDashboard()
const router = useRouter()

const active = ref(DESTINATIONS[0].key)
const dest = computed(() => DESTINATIONS.find((d) => d.key === active.value) ?? DESTINATIONS[0])
const rows = computed(() => flows.value[active.value] ?? [])
const conns = computed(() => flowConns.value[active.value] ?? [])
const isSource = computed(() => dest.value.side === 'produced')

function rowsForTab(key: string): number {
  return (flows.value[key] ?? []).length
}

const totals = computed(() => {
  let rate = 0
  let delivered = 0
  let backlog = 0
  for (const r of rows.value) {
    rate += r.outRate
    delivered += r.consumed
    backlog += Math.max(0, r.produced - r.consumed)
  }
  return { rate, delivered, backlog }
})
</script>

<template>
  <div>
    <div class="mb-4 flex items-center gap-3">
      <h1 class="text-2xl font-semibold tracking-tight">Data flows</h1>
      <div class="flex-1" />
      <span
        class="inline-flex h-7 items-center gap-2 rounded-full border border-border px-2.5 text-xs"
        :class="connected ? 'text-status-running' : 'text-muted-foreground'"
      >
        <span class="h-[7px] w-[7px] rounded-full" :class="connected ? 'animate-status-pulse bg-status-running' : 'bg-status-paused'" />
        {{ connected ? 'live' : 'polling' }}
      </span>
    </div>

    <!-- Pipeline tabs -->
    <div class="mb-4 flex flex-wrap gap-1 border-b border-border">
      <button
        v-for="d in DESTINATIONS"
        :key="d.key"
        class="flex items-center gap-2 border-b-2 px-3.5 py-2 text-[13px] font-medium transition-colors"
        :class="active === d.key
          ? 'border-primary text-foreground'
          : 'border-transparent text-muted-foreground hover:text-foreground'"
        @click="active = d.key"
      >
        {{ d.label }}
        <span
          v-if="(flowConns[d.key]?.length ?? 0) === 0"
          class="rounded-full bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
        >n/a</span>
        <span v-else class="num rounded-full bg-primary/15 px-1.5 py-0.5 text-[10px] text-primary">{{ rowsForTab(d.key) }}</span>
      </button>
    </div>

    <!-- No connector for this destination -->
    <Card v-if="conns.length === 0" class="px-5 py-8 text-center">
      <div class="text-[15px] font-semibold">{{ dest.label }} — коннектор не настроен</div>
      <p class="mx-auto mt-2 max-w-xl text-sm text-muted-foreground">
        Нет активного коннектора класса <span class="num">{{ dest.classes.join(' / ') }}</span>.
        Добавь конфиг этого класса в <span class="num">deploy/connectors/</span> и перезапусти стек — вкладка наполнится данными автоматически.
      </p>
    </Card>

    <template v-else>
      <!-- Connectors for this destination -->
      <div class="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
        <Card
          v-for="c in conns"
          :key="c.name"
          class="cursor-pointer px-4 py-3 transition-colors hover:bg-accent"
          @click="router.push(`/connectors/${c.name}`)"
        >
          <div class="flex items-center gap-2">
            <span class="font-medium">{{ c.name }}</span>
            <StatusPill :state="c.state" />
            <div class="flex-1" />
            <span class="num text-xs text-muted-foreground">{{ c.class }}</span>
          </div>
          <div class="mt-2 flex gap-5 text-xs text-muted-foreground">
            <span>rows/s <span class="num text-foreground">{{ fmtRate(isSource ? c.rates.produced_per_sec : c.rates.consumed_per_sec) }}</span></span>
            <span>total <span class="num text-foreground">{{ fmtInt(isSource ? c.metrics.produced : c.metrics.consumed) }}</span></span>
            <span>errors <span class="num text-foreground">{{ fmtInt(c.metrics.errors) }}</span></span>
          </div>
        </Card>
      </div>

      <!-- Summary -->
      <div class="mb-4 grid grid-cols-3 gap-3">
        <Card class="px-4 py-3"><div class="caps-label">Rows/s</div><div class="num mt-1 text-[24px] font-semibold text-metric-out">{{ fmtRate(totals.rate) }}</div></Card>
        <Card class="px-4 py-3"><div class="caps-label">Delivered</div><div class="num mt-1 text-[24px] font-semibold">{{ fmtInt(totals.delivered) }}</div></Card>
        <Card class="px-4 py-3"><div class="caps-label">Backlog</div><div class="num mt-1 text-[24px] font-semibold" :class="totals.backlog > 10000 ? 'text-status-lagging' : ''">{{ fmtInt(totals.backlog) }}</div></Card>
      </div>

      <!-- Per-table grid -->
      <Card>
        <div class="flex items-center gap-2 border-b border-border px-4 py-3">
          <h2 class="text-[15px] font-semibold">Per-table</h2>
          <span v-if="!isSource" class="num text-xs text-muted-foreground">backlog = ушло в Kafka − доставлено</span>
        </div>
        <table class="w-full border-collapse">
          <thead>
            <tr class="text-[11px] uppercase tracking-[0.06em] text-muted-foreground">
              <th class="border-b border-border px-4 py-2 text-left font-semibold">Table</th>
              <th class="border-b border-border px-3 py-2 text-right font-semibold">rows/s</th>
              <th class="border-b border-border px-3 py-2 text-right font-semibold">delivered</th>
              <th v-if="!isSource" class="border-b border-border px-3 py-2 text-right font-semibold">backlog</th>
              <th class="w-[90px] border-b border-border px-3 py-2 text-left font-semibold">trend</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r.topic" class="transition-colors hover:bg-accent">
              <td class="border-b border-border/50 px-4 py-2">
                <div class="font-medium">{{ r.table }}</div>
                <div class="num text-[11px] text-muted-foreground">{{ r.topic }}</div>
              </td>
              <td class="num border-b border-border/50 px-3 py-2 text-right text-metric-out">{{ fmtRate(r.outRate) }}</td>
              <td class="num border-b border-border/50 px-3 py-2 text-right">{{ fmtInt(r.consumed) }}</td>
              <td
                v-if="!isSource"
                class="num border-b border-border/50 px-3 py-2 text-right"
                :class="Math.max(0, r.produced - r.consumed) > 5000 ? 'text-status-lagging' : 'text-muted-foreground'"
              >
                {{ fmtInt(Math.max(0, r.produced - r.consumed)) }}
              </td>
              <td class="border-b border-border/50 px-3 py-2">
                <Sparkline :values="r.series" color="var(--metric-out)" :width="80" :height="22" />
              </td>
            </tr>
            <tr v-if="rows.length === 0">
              <td :colspan="isSource ? 4 : 5" class="px-4 py-10 text-center text-sm text-muted-foreground">
                Пока нет потока. Идут ли записи в Postgres и работает ли коннектор?
              </td>
            </tr>
          </tbody>
        </table>
      </Card>
    </template>
  </div>
</template>

<style scoped>
.caps-label {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--muted-foreground);
}
</style>
