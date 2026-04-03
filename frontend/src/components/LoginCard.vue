<script setup lang="ts">
import { reactive } from 'vue'

defineProps<{
  isLoading: boolean
  errorMessage?: string
}>()

const emit = defineEmits<{
  login: [payload: { email: string; password: string }]
}>()

const form = reactive({
  email: 'cs@test.com',
  password: 'password',
})

function submit() {
  emit('login', { email: form.email, password: form.password })
}
</script>

<template>
  <aside class="rounded-[1.75rem] border border-white/10 bg-white/5 p-5 shadow-lg shadow-cyan-950/20">
    <div class="mb-4 flex items-center justify-between">
      <div>
        <p class="text-sm uppercase tracking-[0.3em] text-cyan-300/80">Authentication</p>
        <h2 class="mt-2 text-2xl font-semibold text-white">Access Dashboard</h2>
      </div>
      <div class="rounded-full border border-white/10 px-3 py-1 text-xs text-slate-300">Guest</div>
    </div>

    <form class="space-y-4" @submit.prevent="submit">
      <label class="block space-y-2">
        <span class="text-sm text-slate-300">Email</span>
        <input
          v-model="form.email"
          type="email"
          autocomplete="username"
          class="w-full rounded-2xl border border-white/10 bg-slate-900/80 px-4 py-3 text-sm text-white outline-none placeholder:text-slate-500 focus:border-cyan-400"
          placeholder="cs@test.com"
        />
      </label>

      <label class="block space-y-2">
        <span class="text-sm text-slate-300">Password</span>
        <input
          v-model="form.password"
          type="password"
          autocomplete="current-password"
          class="w-full rounded-2xl border border-white/10 bg-slate-900/80 px-4 py-3 text-sm text-white outline-none placeholder:text-slate-500 focus:border-cyan-400"
          placeholder="password"
        />
      </label>

      <p v-if="errorMessage" class="rounded-2xl border border-rose-400/20 bg-rose-400/10 px-4 py-3 text-sm text-rose-200">
        {{ errorMessage }}
      </p>

      <button
        type="submit"
        :disabled="isLoading"
        class="w-full rounded-2xl bg-cyan-400 px-4 py-3 text-sm font-semibold text-slate-950 transition hover:bg-cyan-300 disabled:cursor-not-allowed disabled:opacity-60"
      >
        {{ isLoading ? 'Signing in...' : 'Sign in' }}
      </button>
    </form>
  </aside>
</template>
