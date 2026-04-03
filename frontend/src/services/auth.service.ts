import api from './api'

export interface LoginPayload {
  email: string
  password: string
}

export interface AuthResponse {
  email?: string
  role?: string
  token?: string
}

export async function loginRequest(payload: LoginPayload) {
  const { data } = await api.post<AuthResponse>('/dashboard/v1/auth/login', payload)
  return data
}
