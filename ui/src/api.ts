import axios from 'axios'

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'

export function getAccessToken() {
  return localStorage.getItem('cloudpsi_access_token') || ''
}

export function getRefreshToken() {
  return localStorage.getItem('cloudpsi_refresh_token') || ''
}

export function setTokens(access: string, refresh: string) {
  localStorage.setItem('cloudpsi_access_token', access)
  localStorage.setItem('cloudpsi_refresh_token', refresh)
}

export function clearTokens() {
  localStorage.removeItem('cloudpsi_access_token')
  localStorage.removeItem('cloudpsi_refresh_token')
}

export const api = axios.create({
  baseURL: API_BASE,
  timeout: 10000,
})

api.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

export async function register(email: string, password: string, nickname: string) {
  const res = await api.post('/auth/register', { email, password, nickname })
  return res.data.data as {
    access_token: string
    refresh_token: string
    user: { id: string; email: string; nickname: string; role: string }
  }
}

export async function login(email: string, password: string) {
  const res = await api.post('/auth/login', { email, password })
  return res.data.data as {
    access_token: string
    refresh_token: string
    user: { id: string; email: string; nickname: string; role: string }
  }
}

export async function createConversation() {
  const res = await api.post('/conversations', {})
  return res.data.data as { conversation_id: string }
}

export async function sendMessage(conversationId: string, text: string) {
  const res = await api.post(`/conversations/${conversationId}/messages`, { text })
  return res.data.data as {
    reply: { type: string; text: string; options?: { id: string; label: string }[] }
    draft: any
  }
}

export async function commitConversation(conversationId: string) {
  const res = await api.post(`/conversations/${conversationId}/actions/commit`, {})
  return res.data.data as { result: { doc_no: string } }
}

export async function cancelConversation(conversationId: string) {
  const res = await api.post(`/conversations/${conversationId}/actions/cancel`, {})
  return res.data.data as Record<string, never>
}

export async function getInventory(keyword?: string) {
  const res = await api.get('/inventory', { params: { keyword: keyword || '' } })
  return res.data.data as {
    warehouse_id: string
    items: { warehouse_id: string; product_id: string; product_name: string; on_hand_qty: number }[]
  }
}
