import { computed, reactive, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import axios from 'axios'

import { listPayments, type PaymentItem } from '../services/payment.service'
import { useAuthStore } from '../store/auth'

export function usePayments() {
  const authStore = useAuthStore()
  const { isLoggedIn } = storeToRefs(authStore)
  const filters = reactive({
    status: '',
  })

  const payments = ref<PaymentItem[]>([])
  const isLoading = ref(false)
  const errorMessage = ref('')
  const hasLoaded = ref(false)

  async function loadPayments() {
    if (!isLoggedIn.value) {
      payments.value = []
      errorMessage.value = ''
      hasLoaded.value = false
      return
    }

    isLoading.value = true
    errorMessage.value = ''

    try {
      payments.value = await listPayments({
        status: filters.status || undefined,
      })
      hasLoaded.value = true
    } catch (error) {
      if (axios.isAxiosError(error)) {
        errorMessage.value = error.response?.data?.message ?? 'Failed to load payments from API'
      } else {
        errorMessage.value = error instanceof Error ? error.message : 'Failed to load payments from API'
      }
    } finally {
      isLoading.value = false
    }
  }

  watch(
    () => filters.status,
    () => {
      void loadPayments()
    }
  )

  watch(
    isLoggedIn,
    (loggedIn) => {
      if (loggedIn) {
        void loadPayments()
        return
      }

      payments.value = []
    },
    { immediate: true }
  )

  const paymentCountLabel = computed(() => `${payments.value.length} payments loaded`)
  const summary = computed(() => {
    const total = payments.value.length
    const success = payments.value.filter((payment) => payment.status === 'completed').length
    const failed = payments.value.filter((payment) => payment.status === 'failed').length

    return { total, success, failed }
  })

  return {
    filters,
    payments,
    isLoading,
    hasLoaded,
    errorMessage,
    loadPayments,
    paymentCountLabel,
    summary,
  }
}
