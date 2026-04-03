<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

import PaymentDetailModal from '../components/PaymentDetailModal.vue'
import PaymentToolbar from '../components/PaymentToolbar.vue'
import PaymentsTable from '../components/PaymentsTable.vue'
import SummaryWidget from '../components/SummaryWidget.vue'
import { useAuth } from '../composables/useAuth'
import { usePayments } from '../composables/usePayments'
import type { PaymentItem } from '../services/payment.service'

const router = useRouter()
const { authStore, logout } = useAuth()
const { filters, isLoading, hasLoaded, errorMessage, payments, paymentCountLabel, loadPayments, summary } = usePayments()
const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || 'http://127.0.0.1:8080'
const selectedPayment = ref<PaymentItem | null>(null)

const welcomeLabel = computed(() => {
  if (!authStore.user) {
    return 'No active session'
  }

  return `Signed in as ${authStore.user.email} (${authStore.user.role})`
})

const accessMode = computed<'operation' | 'cs'>(() => {
  return authStore.user?.role === 'operation' ? 'operation' : 'cs'
})

async function handleLogout() {
  logout()
  await router.push('/login')
}

function handleReview(payment: PaymentItem) {
  if (accessMode.value !== 'operation') {
    return
  }
  selectedPayment.value = payment
}
</script>

<template>
  <main class="min-h-screen px-4 py-8 text-slate-100 sm:px-6 lg:px-8">
    <div class="mx-auto flex w-full max-w-7xl flex-col gap-6">
      <section class="overflow-hidden rounded-[2rem] border border-white/10 bg-slate-950/60 shadow-2xl shadow-cyan-950/30 backdrop-blur">
        <div class="grid gap-8 px-6 py-8 lg:grid-cols-[1.2fr_0.8fr] lg:px-8">
          <div class="space-y-5">
            <p class="text-sm uppercase tracking-[0.35em] text-cyan-300/80">Payment Ops Console</p>
            <h1 class="max-w-2xl text-4xl font-semibold tracking-tight text-white sm:text-5xl">
              Dashboard utama payment monitoring.
            </h1>
            <p class="max-w-2xl text-base leading-7 text-slate-300">
              Route ini diproteksi token JWT. Jika token hilang, user akan dikembalikan ke halaman login.
            </p>
            <div class="flex flex-wrap items-center gap-3 text-sm text-slate-300">
              <span class="rounded-full border border-cyan-400/30 bg-cyan-400/10 px-3 py-1">API {{ apiBaseUrl }}</span>
              <span class="rounded-full border border-emerald-400/30 bg-emerald-400/10 px-3 py-1">{{ welcomeLabel }}</span>
              <span class="rounded-full border border-white/10 bg-white/5 px-3 py-1">{{ paymentCountLabel }}</span>
            </div>
          </div>

          <aside class="rounded-[1.75rem] border border-white/10 bg-white/5 p-5 shadow-lg shadow-cyan-950/20">
            <div class="mb-4 flex items-center justify-between">
              <div>
                <p class="text-sm uppercase tracking-[0.3em] text-cyan-300/80">Session</p>
                <h2 class="mt-2 text-2xl font-semibold text-white">Authenticated</h2>
              </div>
              <div class="rounded-full border border-emerald-400/20 bg-emerald-400/10 px-3 py-1 text-xs text-emerald-100">
                {{ authStore.user?.role }}
              </div>
            </div>

            <div class="rounded-2xl border border-emerald-400/20 bg-emerald-400/10 p-4 text-sm text-emerald-100">
              <p class="font-medium">Session aktif</p>
              <p class="mt-1 text-emerald-100/80">{{ authStore.user?.email }} | role {{ authStore.user?.role }}</p>
            </div>

            <button
              type="button"
              class="mt-4 w-full rounded-2xl bg-white px-4 py-3 text-sm font-semibold text-slate-950 transition hover:bg-cyan-200"
              @click="handleLogout"
            >
              Logout
            </button>
          </aside>
        </div>
      </section>

      <section class="grid gap-4 md:grid-cols-3">
        <SummaryWidget
          label="Total Transactions"
          :value="summary.total"
          tone="neutral"
          :is-loading="isLoading && !hasLoaded"
        />
        <SummaryWidget
          label="Successful"
          :value="summary.success"
          tone="success"
          :is-loading="isLoading && !hasLoaded"
        />
        <SummaryWidget
          label="Failed"
          :value="summary.failed"
          tone="danger"
          :is-loading="isLoading && !hasLoaded"
        />
      </section>

      <section class="rounded-[2rem] border border-white/10 bg-slate-950/50 p-6 shadow-xl shadow-slate-950/30 backdrop-blur">
        <div class="mb-5 flex flex-col gap-2 md:flex-row md:items-end md:justify-between">
          <div>
            <h2 class="text-2xl font-semibold text-white">Payments</h2>
            <p class="text-sm text-slate-400">
              Filter data pembayaran berdasarkan status untuk mempermudah review operasional.
            </p>
          </div>
          <p class="text-sm text-slate-500">
            <span v-if="isLoading">Syncing latest data...</span>
            <span v-else-if="hasLoaded">Data loaded from API.</span>
            <span v-else>Waiting for initial fetch.</span>
          </p>
        </div>

        <PaymentToolbar
          v-model:status="filters.status"
          :disabled="isLoading"
          @refresh="loadPayments"
        />

        <p v-if="errorMessage" class="mt-4 rounded-2xl border border-rose-400/20 bg-rose-400/10 px-4 py-3 text-sm text-rose-200">
          {{ errorMessage }}
        </p>

        <PaymentsTable
          class="mt-6"
          :payments="payments"
          :is-loading="isLoading"
          :has-loaded="hasLoaded"
          :is-logged-in="true"
          :access-mode="accessMode"
          @review="handleReview"
        />
      </section>
    </div>

    <PaymentDetailModal
      :payment="selectedPayment"
      @close="selectedPayment = null"
    />
  </main>
</template>
