<template>
  <input
    :type="type"
    :value="modelValue"
    @input="$emit('update:modelValue', type === 'number' ? Number($event.target.value) : $event.target.value)"
    :class="cn('flex h-10 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm ring-offset-white placeholder:text-slate-400 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500 disabled:cursor-not-allowed disabled:opacity-50', props.class)"
  />
</template>

<script setup>
import { cn } from '../../lib/utils'

const props = defineProps({
  modelValue: { type: [String, Number], default: '' },
  type: { type: String, default: 'text' },
  class: { type: String, default: '' }
})
defineEmits(['update:modelValue'])
</script>
