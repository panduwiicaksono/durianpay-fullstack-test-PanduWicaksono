<script setup lang="ts">
import type { PaymentItem } from '../services/payment.service'

defineProps<{
  payment: PaymentItem | null
}>()

const emit = defineEmits<{
  close: []
}>()
</script>

<template>
  <teleport to="body">
    <div
      v-if="payment"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/75 px-4 py-8 backdrop-blur-sm"
      @click.self="emit('close')"
    >
      <div class="w-full max-w-3xl rounded-[1.75rem] border border-white/10 bg-slate-950 p-6 shadow-2xl shadow-cyan-950/30">
        <div class="flex items-start justify-between gap-4">
          <div>
            <p class="text-sm uppercase tracking-[0.35em] text-cyan-300/80">Payment Review</p>
            <h3 class="mt-2 text-2xl font-semibold text-white">Payment JSON Detail</h3>
          </div>
          <button
            type="button"
            class="rounded-full border border-white/10 bg-white/5 px-3 py-2 text-sm text-slate-300 transition hover:bg-white/10"
            @click="emit('close')"
          >
            Close
          </button>
        </div>

        <div class="mt-6 rounded-[1.5rem] border border-white/10 bg-slate-900/80 p-4">
          <pre class="overflow-x-auto whitespace-pre-wrap break-all text-sm leading-6 text-cyan-100">{{ JSON.stringify(payment, null, 2) }}</pre>
        </div>
      </div>
    </div>
  </teleport>
</template>
