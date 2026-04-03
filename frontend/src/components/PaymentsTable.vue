<script setup lang="ts">
import StatusBadge from './StatusBadge.vue'
import type { PaymentItem } from '../services/payment.service'

const props = defineProps<{
  payments: PaymentItem[]
  isLoading: boolean
  isLoggedIn: boolean
  hasLoaded?: boolean
  accessMode?: 'operation' | 'cs'
}>()

const emit = defineEmits<{
  review: [payment: PaymentItem]
}>()

function currency(value: string) {
  const amount = Number(value)
  if (Number.isNaN(amount)) {
    return value
  }

  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(amount)
}

function formatDate(value: string) {
  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(new Date(value))
}
</script>

<template>
  <div class="overflow-hidden rounded-[1.75rem] border border-white/10 bg-slate-950/70">
    <div v-if="!isLoggedIn" class="px-6 py-12 text-center text-sm text-slate-400">
      Login dulu untuk mengambil data payments dari backend.
    </div>

    <div v-else-if="isLoading" class="px-6 py-12 text-center text-sm text-slate-400">
      Mengambil data pembayaran dari API...
    </div>

    <div v-else-if="!hasLoaded" class="px-6 py-12 text-center text-sm text-slate-400">
      Dashboard siap memuat data. Gunakan tombol refresh jika perlu mengambil ulang data.
    </div>

    <div v-else-if="payments.length === 0" class="px-6 py-12 text-center text-sm text-slate-400">
      Belum ada payment yang cocok dengan filter saat ini.
    </div>

    <div v-else class="overflow-x-auto">
      <table class="min-w-full divide-y divide-white/10 text-left text-sm">
        <thead class="bg-white/5 text-slate-300">
          <tr>
            <th class="px-6 py-4 font-medium">Payment ID</th>
            <th class="px-6 py-4 font-medium">Merchant Name</th>
            <th class="px-6 py-4 font-medium">Date</th>
            <th class="px-6 py-4 font-medium">Amount</th>
            <th class="px-6 py-4 font-medium">Status</th>
            <th class="px-6 py-4 font-medium">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-white/5">
          <tr v-for="payment in payments" :key="payment.id" class="transition hover:bg-white/5">
            <td class="px-6 py-4 text-slate-200">#{{ payment.id }}</td>
            <td class="px-6 py-4 text-slate-200">{{ payment.merchant }}</td>
            <td class="px-6 py-4 text-slate-400">{{ formatDate(payment.created_at) }}</td>
            <td class="px-6 py-4 text-slate-200">{{ currency(payment.amount) }}</td>
            <td class="px-6 py-4"><StatusBadge :status="payment.status" /></td>
            <td class="px-6 py-4">
              <button
                v-if="props.accessMode === 'operation'"
                type="button"
                class="rounded-full border border-cyan-300/30 bg-cyan-300/10 px-4 py-2 text-xs font-semibold text-cyan-100 transition hover:bg-cyan-300/20"
                @click="emit('review', payment)"
              >
                Review
              </button>
              <button
                v-else
                type="button"
                disabled
                title="Read-only access"
                class="cursor-not-allowed rounded-full border border-white/10 bg-white/5 px-4 py-2 text-xs font-semibold text-slate-500"
              >
                Review
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
