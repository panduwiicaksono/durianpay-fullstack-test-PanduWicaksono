import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://127.0.0.1:8080',
  headers: {
    'Content-Type': 'application/json',
  },
})

let accessToken = ''

export function setAccessToken(token: string | null) {
  accessToken = token ?? ''
}

api.interceptors.request.use((config) => {
  if (accessToken) {
    config.headers.Authorization = `Bearer ${accessToken}`
  }

  return config
})

export default api
