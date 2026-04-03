<script setup lang="ts">
defineProps<{
  label: string
  value: number
  tone?: 'neutral' | 'success' | 'danger'
  isLoading?: boolean
}>()

const toneClass = {
  neutral: 'border-cyan-400/20 bg-cyan-400/10 text-cyan-100',
  success: 'border-emerald-400/20 bg-emerald-400/10 text-emerald-100',
  danger: 'border-rose-400/20 bg-rose-400/10 text-rose-100',
}
</script>

<template>
  <article class="rounded-[1.5rem] border p-5 shadow-lg shadow-slate-950/20" :class="toneClass[tone ?? 'neutral']">
    <p class="text-sm uppercase tracking-[0.28em] opacity-75">{{ label }}</p>
    <div class="mt-4 flex items-end justify-between gap-3">
      <p v-if="isLoading" class="text-3xl font-semibold">...</p>
      <p v-else class="text-3xl font-semibold">{{ value }}</p>
      <span class="rounded-full border border-white/10 bg-white/10 px-3 py-1 text-xs text-white/80">live</span>
    </div>
  </article>
</template>
