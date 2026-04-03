<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'

import LoginCard from '../components/LoginCard.vue'
import { useAuth } from '../composables/useAuth'

const router = useRouter()
const route = useRoute()
const { authStore, login } = useAuth()
const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || 'http://127.0.0.1:8080'

async function handleLogin(payload: { email: string; password: string }) {
  try {
    await login(payload)
    const redirectTarget = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
    await router.push(redirectTarget)
  } catch {
    // The store already exposes the error for the form.
  }
}
</script>

<template>
  <main class="flex min-h-screen items-center px-4 py-10 sm:px-6 lg:px-8">
    <div class="mx-auto grid w-full max-w-6xl gap-6 lg:grid-cols-[1.1fr_0.9fr]">
      <section class="rounded-[2rem] border border-white/10 bg-slate-950/55 p-8 shadow-2xl shadow-cyan-950/25 backdrop-blur">
        <p class="text-sm uppercase tracking-[0.35em] text-cyan-300/80">Login</p>
        <h1 class="mt-4 max-w-xl text-4xl font-semibold tracking-tight text-white sm:text-5xl">
          Masuk untuk membuka dashboard pembayaran.
        </h1>
        <p class="mt-4 max-w-2xl text-base leading-7 text-slate-300">
          Form login ini menyimpan JWT dan role user ke localStorage melalui Pinia store, lalu redirect ke dashboard.
        </p>

        <div class="mt-8 grid gap-3 text-sm text-slate-300 sm:grid-cols-2">
          <div class="rounded-2xl border border-white/10 bg-white/5 p-4">
            <p class="font-medium text-white">Account CS</p>
            <p class="mt-2">Email: <span class="text-cyan-200">cs@test.com</span></p>
            <p>Password: <span class="text-cyan-200">password</span></p>
          </div>
          <div class="rounded-2xl border border-white/10 bg-white/5 p-4">
            <p class="font-medium text-white">Account Operation</p>
            <p class="mt-2">Email: <span class="text-cyan-200">operation@test.com</span></p>
            <p>Password: <span class="text-cyan-200">password</span></p>
          </div>
        </div>

        <p class="mt-6 text-sm text-slate-400">Backend API: {{ apiBaseUrl }}</p>
      </section>

      <LoginCard
        :is-loading="authStore.isSubmitting"
        :error-message="authStore.errorMessage"
        @login="handleLogin"
      />
    </div>
  </main>
</template>
