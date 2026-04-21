/**
 * 金额以后端整数分 `cents` 为单一事实来源。
 * 展示以人民币、千分位、两位小数为准。
 */

const RMB_FORMATTER = new Intl.NumberFormat('zh-CN', {
  style: 'currency',
  currency: 'CNY',
  currencyDisplay: 'symbol',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

const DECIMAL_FORMATTER = new Intl.NumberFormat('zh-CN', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

export function fromCents(cents: number | null | undefined): number {
  if (cents === null || cents === undefined || Number.isNaN(cents)) return 0
  return Math.round(cents) / 100
}

export function toCents(yuan: number | string | null | undefined): number {
  if (yuan === null || yuan === undefined || yuan === '') return 0
  const n = typeof yuan === 'string' ? Number(yuan) : yuan
  if (!Number.isFinite(n)) return 0
  return Math.round(n * 100)
}

export function formatCNY(cents: number | null | undefined): string {
  return RMB_FORMATTER.format(fromCents(cents))
}

export function formatDecimal(cents: number | null | undefined): string {
  return DECIMAL_FORMATTER.format(fromCents(cents))
}

/** 仅做数字校验，不展示；用于输入控件。 */
export function isValidYuanInput(value: string): boolean {
  if (value === '') return true
  return /^-?(\d+)(\.\d{0,2})?$/.test(value)
}
