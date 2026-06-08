import type { AxiosRequestConfig } from 'axios'
import { api } from '../client'
import { unwrap, type Envelope } from '../envelope'

export interface AIQueryResult {
  question: string
  sql: string
  columns: string[]
  rows: Record<string, unknown>[]
  row_count: number
}

export const aiQueryApi = {
  ask: async (question: string, signal?: AbortSignal) => {
    const cfg: AxiosRequestConfig = { timeout: 30_000, ...(signal ? { signal } : {}) }
    const res = await api.post<Envelope<AIQueryResult>>('/ai-query', { question }, cfg)
    return unwrap(res.data)
  },
}
