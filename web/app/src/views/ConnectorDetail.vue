<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useDashboard } from '@/composables/dashboard'
import { useLogs } from '@/composables/logs'
import { api } from '@/lib/api'
import type { PatchResult } from '@/lib/types'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import StatusPill from '@/components/StatusPill.vue'
import Sparkline from '@/components/Sparkline.vue'
import LogFeed from '@/components/LogFeed.vue'
import ConfigDiff from '@/components/ConfigDiff.vue'
import { fmtBytes, fmtInt, fmtLsn, fmtRate, fmtUptime } from '@/lib/utils'
import { lineDiff, diffStats } from '@/lib/diff'
import { readBatch, writeBatch } from '@/lib/batch'
import { ArrowLeft, ScrollText } from 'lucide-vue-next'

const props = defineProps<{ name: string }>()
const router = useRouter()
const { connectors, series, chunks } = useDashboard()
const { entries: logEntries } = useLogs(props.name)

const conn = computed(() => connectors.value.find((c) => c.name === props.name))
const spark = computed(() => series.value[props.name] ?? [])

const isCh = computed(() => conn.value?.class === 'ch.Sink')
const isPg = computed(() => conn.value?.class === 'pg.Source')
const isS3 = computed(() => conn.value?.class === 's3.Sink')

// Replication-slot retained WAL thresholds (mirror max_slot_wal_keep_size=1GB).
const SLOT_WARN = 512 * 1024 * 1024
const SLOT_DANGER = 1024 * 1024 * 1024
const slotBytes = computed(() => m.value?.slot_wal_bytes ?? 0)
const slotLevel = computed(() =>
  slotBytes.value >= SLOT_DANGER ? 'danger' : slotBytes.value >= SLOT_WARN ? 'warn' : 'ok',
)
const slotPct = computed(() => Math.min(100, (slotBytes.value / SLOT_DANGER) * 100))
const chunkSeries = computed(() => chunks.value[props.name] ?? [])
const maxChunk = computed(() => Math.max(1, ...chunkSeries.value))
const avgChunk = computed(() => {
  const nonZero = chunkSeries.value.filter((v) => v > 0)
  if (!nonZero.length) return 0
  return nonZero.reduce((a, b) => a + b, 0) / nonZero.length
})

const configText = ref('')
const originalConfig = ref('')
const configLoaded = ref(false)
const configView = ref<'edit' | 'diff'>('edit')
const busy = ref(false)
const notice = ref<{ kind: 'ok' | 'warn' | 'err'; text: string } | null>(null)

const dirty = computed(() => configText.value !== originalConfig.value)
const changeCount = computed(() => diffStats(lineDiff(originalConfig.value, configText.value)))

function revert() {
  configText.value = originalConfig.value
  notice.value = null
}

onMounted(async () => {
  try {
    configText.value = await api.config(props.name)
    originalConfig.value = configText.value
  } catch (e) {
    notice.value = { kind: 'err', text: api.errorMessage(e) }
  } finally {
    configLoaded.value = true
  }
})

const confirmDel = ref(false)
async function del() {
  if (!confirmDel.value) {
    confirmDel.value = true
    return
  }
  busy.value = true
  try {
    await api.remove(props.name)
    router.push('/')
  } catch (e) {
    notice.value = { kind: 'err', text: api.errorMessage(e) }
    busy.value = false
    confirmDel.value = false
  }
}

async function lifecycle(action: 'start' | 'stop' | 'restart') {
  busy.value = true
  notice.value = null
  try {
    await api.lifecycle(props.name, action)
    notice.value = { kind: 'ok', text: `${action} ok` }
  } catch (e) {
    notice.value = { kind: 'err', text: api.errorMessage(e) }
  } finally {
    busy.value = false
  }
}

function describe(r: PatchResult): { kind: 'ok' | 'warn' | 'err'; text: string } {
  if (r.error) return { kind: 'err', text: r.error }
  if (r.applied === false) return { kind: 'warn', text: r.reason ?? 'no changes' }
  return { kind: 'ok', text: `applied (${(r.changed ?? []).join(', ')}) via ${r.applied_via}` }
}

async function apply(force = false) {
  busy.value = true
  notice.value = null
  try {
    const r = await api.patchConfig(props.name, configText.value, force)
    if (r.structural_keys?.length && !force) {
      notice.value = {
        kind: 'warn',
        text: `structural change requires restart: ${r.structural_keys.join(', ')}`,
      }
      return
    }
    notice.value = describe(r)
    if (r.applied) {
      originalConfig.value = configText.value // new baseline; diff clears
      configView.value = 'edit'
    }
  } catch (e) {
    notice.value = { kind: 'err', text: api.errorMessage(e) }
  } finally {
    busy.value = false
  }
}

// Batch settings knob — kept in sync with the YAML editor, applied as a live change.
const batchSize = ref<number | null>(null)
const batchTimeout = ref('')
const hasBatch = computed(() => batchSize.value !== null)

watch(
  configText,
  (yaml) => {
    const b = readBatch(yaml)
    if (b) {
      batchSize.value = b.size
      batchTimeout.value = b.timeout
    } else {
      batchSize.value = null
    }
  },
  { immediate: true },
)

async function applyBatch() {
  if (batchSize.value === null) return
  const next = writeBatch(configText.value, batchSize.value, batchTimeout.value)
  if (!next) {
    notice.value = { kind: 'err', text: 'no kafka.batch block in config' }
    return
  }
  configText.value = next
  await apply(false)
}

const needsRestart = computed(() => notice.value?.kind === 'warn' && notice.value.text.startsWith('structural'))
const m = computed(() => conn.value?.metrics)
const r = computed(() => conn.value?.rates)
</script>

<template>
  <div>
    <div class="mb-4 flex items-center gap-3">
      <Button variant="ghost" size="icon" @click="router.push('/')"><ArrowLeft class="h-4 w-4" /></Button>
      <h1 class="text-2xl font-semibold tracking-tight">{{ name }}</h1>
      <StatusPill v-if="conn" :state="conn.state" />
      <span v-if="conn" class="num text-sm text-muted-foreground">{{ conn.class }}</span>
      <div class="flex-1" />
      <Button @click="router.push(`/logs?connector=${name}`)"><ScrollText class="h-4 w-4" /> Logs</Button>
      <Button :disabled="busy" @click="lifecycle('start')">Start</Button>
      <Button :disabled="busy" @click="lifecycle('stop')">Stop</Button>
      <Button variant="primary" :disabled="busy" @click="lifecycle('restart')">Restart</Button>
      <Button variant="danger" :disabled="busy" @click="del">{{ confirmDel ? 'Confirm delete?' : 'Delete' }}</Button>
    </div>

    <div v-if="conn?.error" class="mb-4 rounded-md border border-status-error/40 bg-status-error/10 px-4 py-2.5 text-sm text-status-error">
      {{ conn.error }}
    </div>

    <div class="mb-4 grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
      <Card class="px-4 py-3"><div class="caps-label">Uptime</div><div class="num metric-sm">{{ m ? fmtUptime(m.uptime_ns) : '—' }}</div></Card>
      <Card class="px-4 py-3"><div class="caps-label">Produced/s</div><div class="num metric-sm">{{ r ? fmtRate(r.produced_per_sec) : '—' }}</div></Card>
      <Card class="px-4 py-3"><div class="caps-label">Consumed/s</div><div class="num metric-sm">{{ r ? fmtRate(r.consumed_per_sec) : '—' }}</div></Card>
      <Card class="px-4 py-3"><div class="caps-label">Lag</div><div class="num metric-sm text-status-lagging">{{ m && m.lag_bytes ? fmtBytes(m.lag_bytes) : '0' }}</div></Card>
      <Card class="px-4 py-3"><div class="caps-label">LSN</div><div class="num metric-sm text-[15px]">{{ m ? fmtLsn(m.lsn) : '—' }}</div></Card>
      <Card class="px-4 py-3"><div class="caps-label">Errors</div><div class="num metric-sm">{{ m ? fmtInt(m.errors) : '—' }}<span class="ml-1 text-xs text-muted-foreground">· {{ m ? m.reconnects : 0 }} rec</span></div></Card>
    </div>

    <!-- Replication slot (pg.Source): retained WAL — the disk-fill / crash risk -->
    <Card v-if="isPg" class="mb-4">
      <div class="flex items-center gap-2 border-b border-border px-4 py-3">
        <div class="text-[15px] font-semibold">Replication slot</div>
        <span class="num text-xs text-muted-foreground">удержанный WAL · риск переполнения диска</span>
        <div class="flex-1" />
        <span
          class="rounded-full px-2 py-0.5 text-xs font-semibold"
          :class="{
            'bg-status-running/15 text-status-running': slotLevel === 'ok',
            'bg-status-lagging/15 text-status-lagging': slotLevel === 'warn',
            'bg-status-error/15 text-status-error': slotLevel === 'danger',
          }"
        >
          {{ slotLevel === 'ok' ? 'healthy' : slotLevel === 'warn' ? 'growing' : 'critical' }}
        </span>
      </div>
      <div class="p-4">
        <div class="flex items-end justify-between">
          <div>
            <div class="caps-label">Retained WAL</div>
            <div
              class="num mt-1 text-[28px] font-semibold leading-none"
              :class="{
                'text-status-lagging': slotLevel === 'warn',
                'text-status-error': slotLevel === 'danger',
              }"
            >
              {{ fmtBytes(slotBytes) }}
            </div>
          </div>
          <div class="text-right text-xs text-muted-foreground">
            cap 1 GB · slot invalidated past it<br />(Postgres protected from crash)
          </div>
        </div>
        <div class="mt-3 h-2 w-full overflow-hidden rounded-full bg-background">
          <div
            class="h-full rounded-full transition-all"
            :class="{
              'bg-status-running': slotLevel === 'ok',
              'bg-status-lagging': slotLevel === 'warn',
              'bg-status-error': slotLevel === 'danger',
            }"
            :style="{ width: `${slotPct}%` }"
          />
        </div>
        <p v-if="slotLevel !== 'ok'" class="mt-2 text-xs text-status-lagging">
          Слот отстаёт — потребитель не успевает. Проверь скорость pg.Source / Kafka.
        </p>
      </div>
    </Card>

    <!-- ClickHouse delivery (ch.Sink only): how much data we shipped, in chunks -->
    <Card v-if="isCh" class="mb-4">
      <div class="flex items-center gap-2 border-b border-border px-4 py-3">
        <div class="text-[15px] font-semibold">ClickHouse delivery</div>
        <span class="num text-xs text-muted-foreground">отправлено в CH по чанкам</span>
      </div>
      <div class="grid grid-cols-2 gap-4 p-4 md:grid-cols-4">
        <div>
          <div class="caps-label">Rows → ClickHouse</div>
          <div class="num mt-1 text-[28px] font-semibold leading-none text-metric-out">{{ fmtInt(m?.consumed ?? 0) }}</div>
          <Sparkline class="mt-2" :values="spark" color="var(--metric-out)" :width="160" :height="30" />
        </div>
        <div>
          <div class="caps-label">Chunks sent</div>
          <div class="num mt-1 text-[28px] font-semibold leading-none">{{ fmtInt(m?.batches ?? 0) }}</div>
          <div class="mt-2 text-xs text-muted-foreground">avg ~{{ fmtInt(avgChunk) }} rows</div>
        </div>
        <div>
          <div class="caps-label">Last chunk</div>
          <div class="num mt-1 text-[28px] font-semibold leading-none">{{ fmtInt(m?.batch_size ?? 0) }}</div>
          <div class="mt-2 text-xs text-muted-foreground">rows / flush</div>
        </div>
        <div>
          <div class="caps-label">Recent chunks</div>
          <div class="mt-2 flex h-[44px] items-end gap-[3px]">
            <div
              v-for="(c, i) in chunkSeries"
              :key="i"
              class="flex-1 rounded-sm bg-metric-out/70"
              :style="{ height: `${Math.max(2, (c / maxChunk) * 44)}px` }"
              :title="`${c} rows`"
            />
          </div>
        </div>
      </div>
    </Card>

    <!-- S3 archive (s3.Sink only): what we persisted, in objects -->
    <Card v-if="isS3" class="mb-4">
      <div class="flex items-center gap-2 border-b border-border px-4 py-3">
        <div class="text-[15px] font-semibold">S3 archive</div>
        <span class="num text-xs text-muted-foreground">сохранено в S3 (gzip-объекты)</span>
      </div>
      <div class="grid grid-cols-2 gap-4 p-4 md:grid-cols-4">
        <div>
          <div class="caps-label">Rows archived</div>
          <div class="num mt-1 text-[28px] font-semibold leading-none text-metric-out">{{ fmtInt(m?.consumed ?? 0) }}</div>
          <Sparkline class="mt-2" :values="spark" color="var(--metric-out)" :width="160" :height="30" />
        </div>
        <div>
          <div class="caps-label">Objects uploaded</div>
          <div class="num mt-1 text-[28px] font-semibold leading-none">{{ fmtInt(m?.batches ?? 0) }}</div>
          <div class="mt-2 text-xs text-muted-foreground">avg ~{{ fmtInt(avgChunk) }} rows</div>
        </div>
        <div>
          <div class="caps-label">Last object</div>
          <div class="num mt-1 text-[28px] font-semibold leading-none">{{ fmtInt(m?.batch_size ?? 0) }}</div>
          <div class="mt-2 text-xs text-muted-foreground">rows / object</div>
        </div>
        <div>
          <div class="caps-label">Recent objects</div>
          <div class="mt-2 flex h-[44px] items-end gap-[3px]">
            <div
              v-for="(c, i) in chunkSeries"
              :key="i"
              class="flex-1 rounded-sm bg-metric-out/70"
              :style="{ height: `${Math.max(2, (c / maxChunk) * 44)}px` }"
              :title="`${c} rows`"
            />
          </div>
        </div>
      </div>
      <p v-if="(m?.consumed ?? 0) === 0" class="border-t border-border px-4 py-2.5 text-xs text-muted-foreground">
        Пока ничего не сохранено. Если данные идут в Postgres — проверь логи коннектора и доступность MinIO/бакета.
      </p>
    </Card>

    <!-- Batch settings: size/timeout knob (live hot-reload) -->
    <Card v-if="hasBatch" class="mb-4">
      <div class="flex items-center gap-2 border-b border-border px-4 py-3">
        <div class="text-[15px] font-semibold">Batch settings</div>
        <span class="rounded-full bg-primary/15 px-1.5 py-0.5 text-[10px] font-semibold text-primary">⚡ live</span>
        <span class="num text-xs text-muted-foreground">размер чанка отправки</span>
      </div>
      <div class="flex flex-wrap items-end gap-5 p-4">
        <div>
          <div class="caps-label mb-1">Batch size</div>
          <input
            v-model.number="batchSize"
            type="number"
            min="1"
            class="num h-9 w-40 rounded-sm border border-border bg-background px-3 text-[14px] focus:border-ring focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
          <div class="mt-1 text-xs text-muted-foreground">строк / чанк</div>
        </div>
        <div>
          <div class="caps-label mb-1">Batch timeout</div>
          <input
            v-model="batchTimeout"
            type="text"
            placeholder="1s"
            class="num h-9 w-40 rounded-sm border border-border bg-background px-3 text-[14px] focus:border-ring focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
          <div class="mt-1 text-xs text-muted-foreground">макс. ожидание (e.g. 1s, 500ms)</div>
        </div>
        <Button variant="primary" :disabled="busy || !configLoaded" @click="applyBatch">Apply</Button>
      </div>
    </Card>

    <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <!-- Offsets -->
      <Card>
        <div class="border-b border-border px-4 py-3 text-[15px] font-semibold">Consumer offsets</div>
        <div class="p-4">
          <div v-if="!m?.offsets" class="text-sm text-muted-foreground">No offsets reported</div>
          <div v-for="(parts, topic) in m?.offsets ?? {}" :key="topic" class="mb-3 last:mb-0">
            <div class="num mb-1.5 text-xs text-muted-foreground">{{ topic }}</div>
            <div class="grid grid-cols-4 gap-1.5 sm:grid-cols-6">
              <div v-for="(off, p) in parts" :key="p" class="rounded-sm border border-border bg-background px-2 py-1.5">
                <div class="text-[10px] text-muted-foreground">p{{ p }}</div>
                <div class="num text-[13px] font-medium">{{ fmtInt(off) }}</div>
              </div>
            </div>
          </div>
        </div>
      </Card>

      <!-- Config editor -->
      <Card>
        <div class="flex items-center gap-2 border-b border-border px-4 py-3">
          <div class="text-[15px] font-semibold">Config</div>
          <div class="ml-1 flex gap-0.5 rounded-sm bg-background p-0.5">
            <button
              class="rounded-[3px] px-2 py-0.5 text-xs font-medium transition-colors"
              :class="configView === 'edit' ? 'bg-card text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
              @click="configView = 'edit'"
            >
              Edit
            </button>
            <button
              class="flex items-center gap-1 rounded-[3px] px-2 py-0.5 text-xs font-medium transition-colors"
              :class="configView === 'diff' ? 'bg-card text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
              @click="configView = 'diff'"
            >
              Diff
              <span v-if="dirty" class="num text-[10px]">
                <span class="text-status-running">+{{ changeCount.added }}</span
                ><span class="ml-0.5 text-status-error">-{{ changeCount.removed }}</span>
              </span>
            </button>
          </div>
          <span v-if="dirty" class="num text-xs text-status-lagging">• unsaved</span>
          <div class="flex-1" />
          <Button v-if="dirty" variant="ghost" size="sm" :disabled="busy" @click="revert">Revert</Button>
          <Button v-if="needsRestart" variant="danger" size="sm" :disabled="busy" @click="apply(true)">Apply + restart</Button>
          <Button variant="primary" size="sm" :disabled="busy || !configLoaded || !dirty" @click="apply(false)">Apply</Button>
        </div>
        <div class="p-4">
          <textarea
            v-show="configView === 'edit'"
            v-model="configText"
            spellcheck="false"
            class="num h-[260px] w-full resize-y rounded-sm border border-border bg-background p-3 text-[13px] leading-relaxed text-foreground focus:border-ring focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
          <ConfigDiff
            v-if="configView === 'diff'"
            :original="originalConfig"
            :edited="configText"
            height="260px"
          />
          <div
            v-if="notice"
            class="mt-2.5 rounded-sm px-3 py-2 text-[13px]"
            :class="{
              'bg-status-running/10 text-status-running': notice.kind === 'ok',
              'bg-status-lagging/10 text-status-lagging': notice.kind === 'warn',
              'bg-status-error/10 text-status-error': notice.kind === 'err',
            }"
          >
            {{ notice.text }}
          </div>
          <p class="mt-2 text-xs text-muted-foreground">
            ⚡ live: kafka:batch:*, routes, pg:skip.delete · 🔒 structural (url/slot/tables) требует Apply + restart
          </p>
        </div>
      </Card>
    </div>

    <!-- Per-connector live log tail -->
    <div class="mt-4">
      <div class="mb-2 flex items-center gap-2">
        <h2 class="text-[15px] font-semibold">Logs</h2>
        <span class="num text-xs text-muted-foreground">live · {{ name }}</span>
      </div>
      <LogFeed :entries="logEntries" height="300px" />
    </div>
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
.metric-sm {
  margin-top: 6px;
  font-size: 20px;
  font-weight: 600;
  line-height: 1.1;
}
</style>
