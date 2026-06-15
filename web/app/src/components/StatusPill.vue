<script setup lang="ts">
import { computed } from 'vue'
import type { State } from '@/lib/types'

const props = defineProps<{ state: State }>()

const styles: Record<State, { bg: string; fg: string; pulse: boolean }> = {
  running: { bg: 'bg-status-running/15', fg: 'text-status-running', pulse: true },
  starting: { bg: 'bg-status-starting/15', fg: 'text-status-starting', pulse: true },
  errored: { bg: 'bg-status-error/15', fg: 'text-status-error', pulse: false },
  stopped: { bg: 'bg-status-paused/15', fg: 'text-status-paused', pulse: false },
  pending: { bg: 'bg-status-paused/15', fg: 'text-status-paused', pulse: false },
}
const s = computed(() => styles[props.state])
</script>

<template>
  <span
    class="inline-flex h-[22px] items-center gap-1.5 rounded-full px-2.5 text-xs font-semibold leading-none"
    :class="[s.bg, s.fg]"
  >
    <span
      class="h-[7px] w-[7px] rounded-full bg-current"
      :class="{ 'animate-status-pulse': s.pulse }"
    />
    {{ state }}
  </span>
</template>
