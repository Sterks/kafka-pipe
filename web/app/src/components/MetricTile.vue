<script setup lang="ts">
import Card from '@/components/ui/Card.vue'
import Sparkline from '@/components/Sparkline.vue'

defineProps<{
  label: string
  value: string
  unit?: string
  color?: string
  series: number[]
  valueClass?: string
}>()
</script>

<template>
  <Card class="relative overflow-hidden px-4 py-3.5">
    <div class="text-[11px] font-semibold uppercase tracking-[0.08em] text-muted-foreground">
      {{ label }}
    </div>
    <div class="num mt-2 text-[28px] font-semibold leading-none tracking-tight" :class="valueClass">
      {{ value }}<span v-if="unit" class="ml-1 text-sm text-muted-foreground">{{ unit }}</span>
    </div>
    <Sparkline
      class="absolute bottom-2.5 right-2.5 opacity-90"
      :values="series"
      :color="color ?? 'var(--metric-in)'"
      :width="84"
      :height="34"
    />
  </Card>
</template>
