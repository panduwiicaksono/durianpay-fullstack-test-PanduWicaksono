import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import axios from 'axios'

import { setAccessToken } from '../services/api'
import { loginRequest, type LoginPayload } from '../services/auth.service'

const STORAGE_KEY = 'payment-dashboard-auth'

interface AuthSession {
  email: string
  role: string
  token: string
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<AuthSession | null>(null)
  const isSubmitting = ref(false)
  const errorMessage = ref('')
  const isLoggedIn = computed(() => Boolean(user.value?.token))

  function hydrate() {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) {
      setAccessToken(null)
      return
    }

    try {
      user.value = JSON.parse(raw) as AuthSession
      setAccessToken(user.value.token)
    } catch {
      localStorage.removeItem(STORAGE_KEY)
      user.value = null
      setAccessToken(null)
    }
  }

  async function login(payload: LoginPayload) {
    isSubmitting.value = true
    errorMessage.value = ''

    try {
      const response = await loginRequest(payload)
      if (!response.email || !response.role || !response.token) {
        throw new Error('Incomplete auth response from backend')
      }

      user.value = {
        email: response.email,
        role: response.role,
        token: response.token,
      }

      localStorage.setItem(STORAGE_KEY, JSON.stringify(user.value))
      setAccessToken(response.token)
    } catch (error) {
      logout()

      if (axios.isAxiosError(error)) {
        if (!error.response) {
          errorMessage.value = 'Cannot reach backend API. Check frontend URL, backend URL, and CORS.'
        } else {
          errorMessage.value = error.response?.data?.message ?? 'Login failed'
        }
      } else if (error instanceof Error) {
        errorMessage.value = error.message
      } else {
        errorMessage.value = 'Login failed'
      }

      throw error
    } finally {
      isSubmitting.value = false
    }
  }

  function logout() {
    user.value = null
    errorMessage.value = ''
    localStorage.removeItem(STORAGE_KEY)
    setAccessToken(null)
  }

  return {
    user,
    isSubmitting,
    errorMessage,
    isLoggedIn,
    hydrate,
    login,
    logout,
  }
})
