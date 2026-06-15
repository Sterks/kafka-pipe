import { onScopeDispose, ref } from 'vue'
import type { LogEntry } from '@/lib/types'

const CAP = 1000

// useLogs opens an SSE feed to /api/logs/stream (backlog replay + live tail).
// Pass connector to scope the feed to one connector. Level filtering is done
// client-side in the view so it can change without reconnecting.
export function useLogs(connector?: string) {
  const entries = ref<LogEntry[]>([])
  const connected = ref(false)

  let es: EventSource | null = null

  function url(): string {
    const p = new URLSearchParams()
    if (connector) p.set('connector', connector)
    const qs = p.toString()
    return `/api/logs/stream${qs ? `?${qs}` : ''}`
  }

  function connect() {
    if (typeof EventSource === 'undefined') return
    es = new EventSource(url())
    es.addEventListener('open', () => {
      connected.value = true
    })
    es.addEventListener('log', (ev) => {
      try {
        const e = JSON.parse((ev as MessageEvent).data) as LogEntry
        const next = entries.value.concat(e)
        entries.value = next.length > CAP ? next.slice(next.length - CAP) : next
      } catch {
        /* ignore malformed frame */
      }
    })
    es.addEventListener('error', () => {
      connected.value = false
    })
  }

  connect()
  onScopeDispose(() => es?.close())

  function clear() {
    entries.value = []
  }

  return { entries, connected, clear }
}
