<script setup lang="ts">
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '@/lib/utils'

const button = cva(
  'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-sm text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50',
  {
    variants: {
      variant: {
        default: 'border border-border bg-card text-foreground hover:border-primary hover:bg-accent',
        primary: 'bg-primary text-primary-foreground font-semibold hover:opacity-90',
        ghost: 'text-muted-foreground hover:bg-accent hover:text-foreground',
        danger: 'border border-status-error/40 text-status-error hover:bg-status-error/10',
      },
      size: {
        default: 'h-8 px-3.5',
        sm: 'h-7 px-2.5 text-xs',
        icon: 'h-8 w-8',
      },
    },
    defaultVariants: { variant: 'default', size: 'default' },
  },
)

type Props = {
  variant?: VariantProps<typeof button>['variant']
  size?: VariantProps<typeof button>['size']
  class?: string
  disabled?: boolean
}
const props = defineProps<Props>()
</script>

<template>
  <button :class="cn(button({ variant: props.variant, size: props.size }), props.class)" :disabled="props.disabled">
    <slot />
  </button>
</template>
