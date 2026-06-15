<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{ values: number[]; color?: string; width?: number; height?: number }>(),
  { color: 'var(--metric-in)', width: 80, height: 22 },
)

const path = computed(() => {
  const v = props.values
  if (v.length < 2) return ''
  const min = Math.min(...v)
  const max = Math.max(...v)
  const range = max - min || 1
  return v
    .map((val, i) => {
      const x = (i / (v.length - 1)) * props.width
      const y = props.height - ((val - min) / range) * props.height
      return `${i ? 'L' : 'M'}${x.toFixed(1)},${y.toFixed(1)}`
    })
    .join(' ')
})
</script>

<template>
  <svg :viewBox="`0 0 ${width} ${height}`" preserveAspectRatio="none" :style="{ width: `${width}px`, height: `${height}px` }">
    <path :d="path" fill="none" :stroke="color" stroke-width="1.5" />
  </svg>
</template>
