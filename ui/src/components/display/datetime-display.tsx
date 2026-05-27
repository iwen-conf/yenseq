import { useMemo } from 'react'

import { formatLocalDate, formatLocalDateTime, formatRelative, parseUTC } from '@/lib/format/datetime'
import { cn } from '@/lib/utils/cn'

export interface DateTimeDisplayProps {
  value: string | number | Date | null | undefined
  /** 展示模式：完整日期+时间、仅日期、相对时间 */
  mode?: 'datetime' | 'date' | 'relative'
  /** 模板覆盖（仅对 datetime/date 生效），date-fns 格式 */
  pattern?: string
  /** 同时把绝对时间挂在 title 上，配合相对时间使用 */
  withTooltip?: boolean
  className?: string
}

/** 时间展示控件。后端为 UTC，前端按浏览器时区显示。 */
export function DateTimeDisplay({
  value,
  mode = 'datetime',
  pattern,
  withTooltip = true,
  className,
}: DateTimeDisplayProps) {
  const parsed = useMemo(() => parseUTC(value), [value])
  const display = useMemo(() => {
    if (!parsed) return ''
    if (mode === 'date') return formatLocalDate(value)
    if (mode === 'relative') return formatRelative(value)
    return formatLocalDateTime(value, pattern)
  }, [mode, parsed, pattern, value])

  if (!display) {
    return (
      <span data-slot="datetime-display" data-empty className={cn('text-muted-foreground', className)}>
        —
      </span>
    )
  }

  const title =
    withTooltip && mode === 'relative' && parsed
      ? formatLocalDateTime(parsed, 'yyyy-MM-dd HH:mm:ss')
      : undefined

  return (
    <time
      data-slot="datetime-display"
      dateTime={parsed?.toISOString()}
      title={title}
      className={cn('tabular-nums text-sm', className)}
    >
      {display}
    </time>
  )
}
