<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  status: string
}>()

const badgeClass = computed(() => {
  switch (props.status) {
    case 'completed':
      return 'border-emerald-400/30 bg-emerald-400/10 text-emerald-200'
    case 'processing':
      return 'border-amber-400/30 bg-amber-400/10 text-amber-200'
    case 'failed':
      return 'border-rose-400/30 bg-rose-400/10 text-rose-200'
    default:
      return 'border-white/10 bg-white/5 text-slate-200'
  }
})
</script>

<template>
  <span class="inline-flex rounded-full border px-3 py-1 text-xs font-semibold capitalize" :class="badgeClass">
    {{ status }}
  </span>
</template>
