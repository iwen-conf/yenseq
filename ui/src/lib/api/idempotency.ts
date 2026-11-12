import type { InternalAxiosRequestConfig } from 'axios'

/**
 * 会触发库存/账目变更的 POST 接口，必须携带 Idempotency-Key。
 * 列表走白名单，避免误伤只读接口。
 */
export const IDEMPOTENT_POST_PATTERNS: readonly RegExp[] = [
  /\/purchase-inbounds$/,
  /\/purchase-inbounds\/[^/]+\/(submit|approve|cancel)$/,
  /\/purchase-returns\/[^/]+\/(submit|approve|cancel)$/,
  /\/sales-outbounds\/[^/]+\/(submit|approve|cancel)$/,
  /\/sales-returns\/[^/]+\/(submit|approve|cancel)$/,
  /\/stock-counts\/[^/]+\/(submit|approve|cancel)$/,
  /\/stock-adjusts\/[^/]+\/(submit|approve|cancel)$/,
  /\/settlements\/(receivables|payables)\/[^/]+\/(receipts|payments)$/,
  /\/conversations\/[^/]+\/actions\/commit$/,
]

export function shouldInjectIdempotency(config: InternalAxiosRequestConfig): boolean {
  const method = config.method?.toLowerCase()
  if (method !== 'post') return false
  const url = config.url ?? ''
  return IDEMPOTENT_POST_PATTERNS.some((re) => re.test(url))
}

export function ensureIdempotencyKey(config: InternalAxiosRequestConfig): void {
  if (!shouldInjectIdempotency(config)) return
  const headers = config.headers
  if (!headers) return
  if (!headers.get || !headers.set) return
  if (!headers.get('Idempotency-Key')) {
    headers.set('Idempotency-Key', crypto.randomUUID())
  }
}
