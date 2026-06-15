<script setup lang="ts">
import { computed } from 'vue'
import { lineDiff, diffStats } from '@/lib/diff'

const props = withDefaults(defineProps<{ original: string; edited: string; height?: string }>(), {
  height: '260px',
})

const lines = computed(() => lineDiff(props.original, props.edited))
const stats = computed(() => diffStats(lines.value))
const hasChanges = computed(() => stats.value.added > 0 || stats.value.removed > 0)

function sign(t: string): string {
  return t === 'add' ? '+' : t === 'del' ? '-' : ' '
}
</script>

<template>
  <div class="overflow-hidden rounded-sm border border-border bg-background">
    <div class="flex items-center gap-3 border-b border-border px-3 py-1.5 text-xs">
      <span v-if="hasChanges" class="num">
        <span class="text-status-running">+{{ stats.added }}</span>
        <span class="ml-1.5 text-status-error">-{{ stats.removed }}</span>
      </span>
      <span v-else class="text-muted-foreground">No changes</span>
    </div>
    <div class="overflow-auto font-mono text-[13px] leading-relaxed" :style="{ height }">
      <div
        v-for="(l, i) in lines"
        :key="i"
        class="flex whitespace-pre px-2"
        :class="{
          'bg-status-running/10': l.type === 'add',
          'bg-status-error/10': l.type === 'del',
        }"
      >
        <span class="w-8 shrink-0 select-none text-right text-muted-foreground/60">{{ l.oldNo ?? '' }}</span>
        <span class="w-8 shrink-0 select-none text-right text-muted-foreground/60">{{ l.newNo ?? '' }}</span>
        <span
          class="w-4 shrink-0 select-none text-center"
          :class="{
            'text-status-running': l.type === 'add',
            'text-status-error': l.type === 'del',
            'text-muted-foreground/40': l.type === 'context',
          }"
          >{{ sign(l.type) }}</span
        >
        <span
          :class="{
            'text-status-running': l.type === 'add',
            'text-status-error': l.type === 'del',
            'text-secondary-foreground': l.type === 'context',
          }"
          >{{ l.text }}</span
        >
      </div>
    </div>
  </div>
</template>
