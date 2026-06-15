export type State = 'pending' | 'starting' | 'running' | 'stopped' | 'errored'

export interface Snapshot {
  produced: number
  consumed: number
  errors: number
  reconnects: number
  lsn: number
  lag_bytes: number
  slot_wal_bytes: number
  batch_size: number
  batches: number
  uptime_ns: number
  offsets: Record<string, Record<string, number>> | null
  topics: Record<string, TopicStat> | null
}

export interface TopicStat {
  produced: number
  consumed: number
}

// TableFlow aggregates one source table's pipeline across connectors.
export interface TableFlow {
  topic: string
  table: string
  produced: number // total rows pg.Source produced
  consumed: number // total rows ch.Sink wrote to ClickHouse
  inRate: number // rows/s into Kafka
  outRate: number // rows/s into ClickHouse
  series: number[] // recent in-rate for sparkline
}

export interface LogEntry {
  seq: number
  time: string
  level: string
  message: string
  connector?: string
  fields?: Record<string, unknown>
}

export interface Rates {
  produced_per_sec: number
  consumed_per_sec: number
  errors_per_sec: number
}

export interface ConnectorView {
  name: string
  class: string
  state: State
  error?: string
  restarts: number
  metrics: Snapshot
  rates: Rates
}

export interface Template {
  class: string
  label: string
  description: string
  yaml: string
}

export interface PatchResult {
  applied: boolean
  reason?: string
  changed?: string[]
  structural?: string[]
  applied_via?: string
  error?: string
  structural_keys?: string[]
  hint?: string
}
