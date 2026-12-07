<template>
  <span :class="cn(badgeVariants({ variant }), props.class)">
    <slot />
  </span>
</template>

<script setup>
import { cva } from 'class-variance-authority'
import { cn } from '../../lib/utils'

const badgeVariants = cva(
  'inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold uppercase transition-colors',
  {
    variants: {
      variant: {
        default: 'border-blue-200 bg-blue-50 text-blue-700',
        success: 'border-emerald-200 bg-emerald-50 text-emerald-700',
        secondary: 'border-slate-200 bg-slate-100 text-slate-600'
      }
    },
    defaultVariants: {
      variant: 'default'
    }
  }
)

const props = defineProps({
  variant: { type: String, default: 'default' },
  class: { type: String, default: '' }
})
</script>
