<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useDashboard } from '@/composables/dashboard'
import MetricTile from '@/components/MetricTile.vue'
import ConnectorTable from '@/components/ConnectorTable.vue'
import StatusPill from '@/components/StatusPill.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import NewConnectorDialog from '@/components/NewConnectorDialog.vue'
import { fmtBytes, fmtInt, fmtRate } from '@/lib/utils'

const router = useRouter()
const showNew = ref(false)

function onCreated(name: string) {
  showNew.value = false
  router.push(`/connectors/${name}`)
}

const { connectors, series, agg } = useDashboard()

const totIn = computed(() => sum((c) => c.rates.produced_per_sec))
const totOut = computed(() => sum((c) => c.rates.consumed_per_sec))
const totErr = computed(() => sum((c) => c.rates.errors_per_sec))
const maxLag = computed(() => Math.max(0, ...connectors.value.map((c) => c.metrics.lag_bytes)))

function sum(f: (c: (typeof connectors.value)[number]) => number): number {
  return connectors.value.reduce((acc, c) => acc + f(c), 0)
}

const running = computed(() => connectors.value.filter((c) => c.state === 'running').length)
const errored = computed(() => connectors.value.filter((c) => c.state === 'errored').length)
</script>

<template>
  <div>
    <div class="mb-4 flex items-center gap-3">
      <h1 class="text-2xl font-semibold tracking-tight">Overview</h1>
      <StatusPill v-if="running" state="running" />
      <span class="num text-sm text-muted-foreground">{{ running }} running</span>
      <span v-if="errored" class="num text-sm text-status-error">· {{ errored }} errored</span>
      <div class="flex-1" />
      <Button variant="primary" @click="showNew = true">+ Connector</Button>
    </div>

    <NewConnectorDialog v-if="showNew" @close="showNew = false" @created="onCreated" />

    <div class="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
      <MetricTile label="Throughput in" :value="fmtRate(totIn)" unit="msg/s" color="var(--metric-in)" :series="agg.in" />
      <MetricTile label="Throughput out" :value="fmtRate(totOut)" unit="msg/s" color="var(--metric-out)" :series="agg.out" />
      <MetricTile
        label="Max lag"
        :value="maxLag ? fmtBytes(maxLag) : '0'"
        color="var(--metric-lag)"
        value-class="text-status-lagging"
        :series="agg.lag"
      />
      <MetricTile
        label="Errors/s"
        :value="fmtRate(totErr)"
        color="var(--metric-err)"
        :series="agg.err"
      />
    </div>

    <Card>
      <div class="flex items-center gap-2.5 border-b border-border px-4 py-3">
        <h2 class="text-[15px] font-semibold">Connectors</h2>
        <div class="flex-1" />
        <span class="num text-xs text-muted-foreground">{{ fmtInt(connectors.length) }} total</span>
      </div>
      <ConnectorTable :connectors="connectors" :series="series" />
    </Card>
  </div>
</template>
