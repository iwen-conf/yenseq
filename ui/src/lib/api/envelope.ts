import axios from 'axios'

export interface EnvelopeError {
  type?: string
  code: string
  message: string
  details?: unknown
}

export interface Envelope<T> {
  success: boolean
  code: string
  message?: string
  data: T
  error?: EnvelopeError
  trace_id?: string
}

/** 把 `{success,data}` 包套剥离，返回裸 `data`。 */
export function unwrap<T>(payload: Envelope<T>): T {
  return payload.data
}

/** 提取可读错误信息；不可识别时返回 fallback。 */
export function getErrorMessage(err: unknown, fallback = '请求失败，请稍后重试'): string {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as Partial<Envelope<unknown>> | undefined
    const msg = data?.error?.message || data?.message || err.message
    if (msg) return polish(msg, fallback)
  }
  if (err instanceof Error) return polish(err.message, fallback)
  return fallback
}

export function getErrorCode(err: unknown): string {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as Partial<Envelope<unknown>> | undefined
    return data?.error?.code ?? data?.code ?? ''
  }
  return ''
}

export function getErrorStatus(err: unknown): number {
  if (axios.isAxiosError(err)) return err.response?.status ?? 0
  return 0
}

function polish(msg: string, fallback: string): string {
  if (!msg) return fallback
  if (/idempotency-key/i.test(msg)) return '系统忙了一下，请稍后再试'
  if (/network error/i.test(msg)) return '网络不太稳定，请检查后再试'
  if (/timeout/i.test(msg)) return '请求等待太久了，请稍后再试'
  return msg
}
