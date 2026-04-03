import api from './api'

export interface PaymentItem {
  id: string
  merchant: string
  status: string
  amount: string
  created_at: string
}

interface PaymentListResponse {
  payments?: PaymentItem[]
}

export async function listPayments(params: { status?: string }) {
  const { data } = await api.get<PaymentListResponse>('/dashboard/v1/payments', {
    params,
  })

  return data.payments ?? []
}
