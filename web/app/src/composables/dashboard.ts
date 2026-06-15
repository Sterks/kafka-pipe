import { ref, shallowRef } from 'vue'
import type { ConnectorView, TableFlow } from '@/lib/types'
import { api } from '@/lib/api'

// Single app-wide dashboard source: one SSE connection feeds reactive connector
// state plus rolling time-series for sparklines. Shared across all views.

const CAP = 40

const connectors = shallowRef<ConnectorView[]>([])
const connected = ref(false)
const series = ref<Record<string, number[]>>({})
// Recent chunk sizes per connector (ch.Sink flush size each frame) for the
// "chunks" timeline on the connector detail view.
const chunks = ref<Record<string, number[]>>({})
const agg = ref<{ in: number[]; out: number[]; lag: number[]; err: number[] }>({
  in: [],
  out: [],
  lag: [],
  err: [],
})

function push(arr: number[] | undefined, v: number): number[] {
  const next = (arr ?? []).concat(v)
  return next.length > CAP ? next.slice(next.length - CAP) : next
}

function tableName(topic: string): string {
  return topic.replace(/^cdc\./, '')
}

// Destinations = pipeline tabs. `side` picks which per-topic counter to read.
// Extend this list (+ a matching connector class) to add a new "Postgres → X" tab.
export interface Destination {
  key: string
  label: string
  classes: string[]
  side: 'produced' | 'consumed'
}
export const DESTINATIONS: Destination[] = [
  { key: 'kafka', label: 'Postgres → Kafka', classes: ['pg.Source'], side: 'produced' },
  { key: 'clickhouse', label: 'Postgres → ClickHouse', classes: ['ch.Sink'], side: 'consumed' },
  { key: 's3', label: 'Postgres → S3', classes: ['s3.Sink'], side: 'consumed' },
  { key: 'greenplum', label: 'Postgres → Greenplum', classes: ['gp.Sink', 'greenplum.Sink'], side: 'consumed' },
]

// Per-destination per-table flow + the connectors backing each destination.
const flows = ref<Record<string, TableFlow[]>>({})
const flowConns = ref<Record<string, ConnectorView[]>>({})
const flowPrev: Record<string, number> = {} // "dest|topic" -> last cumulative
const flowSeries: Record<string, number[]> = {} // "dest|topic" -> deliver-rate history

// SSE frames arrive ~1/s, so per-frame delta ≈ rows/s.
function ingestFlows(list: ConnectorView[]) {
  // Source-of-truth volume per topic = what pg.Source produced to Kafka.
  const srcProduced: Record<string, number> = {}
  for (const c of list) {
    if (c.class !== 'pg.Source' || !c.metrics.topics) continue
    for (const [topic, st] of Object.entries(c.metrics.topics)) {
      srcProduced[topic] = (srcProduced[topic] ?? 0) + st.produced
    }
  }

  const nextFlows: Record<string, TableFlow[]> = {}
  const nextConns: Record<string, ConnectorView[]> = {}
  for (const d of DESTINATIONS) {
    const conns = list.filter((c) => d.classes.includes(c.class))
    nextConns[d.key] = conns

    const delivered: Record<string, number> = {}
    for (const c of conns) {
      if (!c.metrics.topics) continue
      for (const [topic, st] of Object.entries(c.metrics.topics)) {
        delivered[topic] = (delivered[topic] ?? 0) + (d.side === 'produced' ? st.produced : st.consumed)
      }
    }

    const rows: TableFlow[] = []
    for (const [topic, total] of Object.entries(delivered)) {
      const k = `${d.key}|${topic}`
      const prev = flowPrev[k]
      const rate = prev !== undefined ? Math.max(0, total - prev) : 0
      flowPrev[k] = total
      flowSeries[k] = push(flowSeries[k], rate)
      const produced = srcProduced[topic] ?? total
      rows.push({
        topic,
        table: tableName(topic),
        produced,
        consumed: total,
        inRate: 0,
        outRate: rate,
        series: flowSeries[k],
      })
    }
    rows.sort((a, b) => a.table.localeCompare(b.table))
    nextFlows[d.key] = rows
  }
  flows.value = nextFlows
  flowConns.value = nextConns
}

function ingest(list: ConnectorView[]) {
  const pc: Record<string, number[]> = { ...series.value }
  const ck: Record<string, number[]> = { ...chunks.value }
  let totIn = 0
  let totOut = 0
  let maxLag = 0
  let totErr = 0
  for (const c of list) {
    const mps = c.rates.produced_per_sec + c.rates.consumed_per_sec
    pc[c.name] = push(pc[c.name], mps)
    ck[c.name] = push(ck[c.name], c.metrics.batch_size)
    totIn += c.rates.produced_per_sec
    totOut += c.rates.consumed_per_sec
    totErr += c.rates.errors_per_sec
    maxLag = Math.max(maxLag, c.metrics.lag_bytes)
  }
  ingestFlows(list)
  connectors.value = list
  series.value = pc
  chunks.value = ck
  agg.value = {
    in: push(agg.value.in, totIn),
    out: push(agg.value.out, totOut),
    lag: push(agg.value.lag, maxLag),
    err: push(agg.value.err, totErr),
  }
}

let started = false
let pollTimer: number | null = null

function startPolling() {
  if (pollTimer !== null) return
  const tick = async () => {
    try {
      ingest(await api.list())
    } catch {
      /* keep last good state */
    }
  }
  void tick()
  pollTimer = window.setInterval(tick, 2000)
}

function stopPolling() {
  if (pollTimer !== null) {
    window.clearInterval(pollTimer)
    pollTimer = null
  }
}

function start() {
  if (started) return
  started = true

  if (typeof EventSource === 'undefined') {
    startPolling()
    return
  }
  const es = new EventSource('/api/stream')
  es.addEventListener('open', () => {
    connected.value = true
    stopPolling()
  })
  es.addEventListener('metrics', (ev) => {
    try {
      ingest(JSON.parse((ev as MessageEvent).data) as ConnectorView[])
    } catch {
      /* ignore malformed frame */
    }
  })
  es.addEventListener('error', () => {
    connected.value = false
    startPolling()
  })
}

export function useDashboard() {
  start()
  return { connectors, connected, series, chunks, agg, flows, flowConns }
}
