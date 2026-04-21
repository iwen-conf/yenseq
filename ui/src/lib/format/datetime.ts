import { format, formatDistanceToNowStrict, parseISO } from 'date-fns'
import { zhCN } from 'date-fns/locale'

/** 后端给的是 RFC3339 UTC；前端按浏览器时区展示。 */
export function parseUTC(input: string | number | Date | null | undefined): Date | null {
  if (!input) return null
  if (input instanceof Date) return input
  if (typeof input === 'number') return new Date(input)
  try {
    return parseISO(input)
  } catch {
    return null
  }
}

export function formatLocalDateTime(input: string | number | Date | null | undefined, pattern = 'yyyy-MM-dd HH:mm'): string {
  const d = parseUTC(input)
  if (!d) return ''
  return format(d, pattern)
}

export function formatLocalDate(input: string | number | Date | null | undefined): string {
  return formatLocalDateTime(input, 'yyyy-MM-dd')
}

export function formatRelative(input: string | number | Date | null | undefined): string {
  const d = parseUTC(input)
  if (!d) return ''
  return formatDistanceToNowStrict(d, { addSuffix: true, locale: zhCN })
}

/** 表单提交前把本地 Date 转成 RFC3339 UTC 字符串。 */
export function toRFC3339(input: Date | null | undefined): string | null {
  if (!input) return null
  return input.toISOString()
}
