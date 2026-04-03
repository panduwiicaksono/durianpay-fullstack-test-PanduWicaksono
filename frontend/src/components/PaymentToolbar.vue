<script setup lang="ts">
const status = defineModel<string>('status', { default: '' })

defineProps<{
  disabled?: boolean
}>()

const emit = defineEmits<{
  refresh: []
}>()

const statusOptions = [
  { label: 'All statuses', value: '' },
  { label: 'Completed', value: 'completed' },
  { label: 'Processing', value: 'processing' },
  { label: 'Failed', value: 'failed' },
]
</script>

<template>
  <div class="flex flex-col gap-4 rounded-[1.5rem] border border-white/10 bg-white/5 p-4 md:flex-row md:items-end md:justify-between">
    <div class="flex flex-col gap-3">
      <div class="flex flex-wrap gap-2">
        <button
          v-for="option in statusOptions"
          :key="option.value"
          type="button"
          :disabled="disabled"
          class="rounded-full border px-4 py-2 text-sm transition disabled:cursor-not-allowed disabled:opacity-60"
          :class="status === option.value
            ? 'border-cyan-300 bg-cyan-300 text-slate-950'
            : 'border-white/10 bg-white/5 text-slate-300 hover:bg-white/10'"
          @click="status = option.value"
        >
          {{ option.label }}
        </button>
      </div>

      <label class="block min-w-[220px] space-y-2 md:hidden">
        <span class="text-sm text-slate-300">Filter by status</span>
        <select
          v-model="status"
          :disabled="disabled"
          class="w-full rounded-2xl border border-white/10 bg-slate-900/80 px-4 py-3 text-sm text-white outline-none focus:border-cyan-400 disabled:cursor-not-allowed disabled:opacity-60"
        >
          <option v-for="option in statusOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
      </label>
    </div>

    <label class="hidden min-w-[220px] space-y-2 md:block">
      <span class="text-sm text-slate-300">Filter by status</span>
      <select
        v-model="status"
        :disabled="disabled"
        class="w-full rounded-2xl border border-white/10 bg-slate-900/80 px-4 py-3 text-sm text-white outline-none focus:border-cyan-400 disabled:cursor-not-allowed disabled:opacity-60"
      >
        <option v-for="option in statusOptions" :key="option.value" :value="option.value">
          {{ option.label }}
        </option>
      </select>
    </label>

    <button
      type="button"
      :disabled="disabled"
      class="rounded-2xl border border-cyan-400/40 bg-cyan-400/10 px-4 py-3 text-sm font-medium text-cyan-100 transition hover:bg-cyan-400/20 disabled:cursor-not-allowed disabled:opacity-60"
      @click="emit('refresh')"
    >
      Refresh payments
    </button>
  </div>
</template>
