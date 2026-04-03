import { storeToRefs } from 'pinia'

import { useAuthStore } from '../store/auth'

export function useAuth() {
  const authStore = useAuthStore()
  const { isLoggedIn } = storeToRefs(authStore)

  return {
    authStore,
    isLoggedIn,
    login: authStore.login,
    logout: authStore.logout,
  }
}
