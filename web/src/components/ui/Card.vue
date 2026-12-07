<template>
  <div :class="cn('rounded-xl border border-slate-200 bg-white text-slate-900 shadow-xs', props.class)">
    <slot />
  </div>
</template>

<script setup>
import { cn } from '../../lib/utils'

const props = defineProps({
  class: { type: String, default: '' }
})
</script>
