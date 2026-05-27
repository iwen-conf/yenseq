import type { CSSProperties } from 'react'

import { formatCNY, formatDecimal } from '@/lib/format/cents'
import { cn } from '@/lib/utils/cn'

export interface AmountDisplayProps {
  /** 金额，整数分（fen） */
  value: number | null | undefined
  /** 是否显示 ¥ 符号 */
  showSymbol?: boolean
  /** 负数处理：默认正向显示，allowNegative 时保留符号；hideNegative 时按 0 展示 */
  negativeBehavior?: 'allow' | 'absolute' | 'hide-zero'
  /** 强调（行内大数字），例如总计金额 */
  emphasis?: boolean
  className?: string
  style?: CSSProperties
}

/** 金额展示控件。 */
export function AmountDisplay({
  value,
  showSymbol = true,
  negativeBehavior = 'allow',
  emphasis = false,
  className,
  style,
}: AmountDisplayProps) {
  const raw = value ?? 0
  const normalized =
    negativeBehavior === 'absolute'
      ? Math.abs(raw)
      : negativeBehavior === 'hide-zero' && raw < 0
        ? 0
        : raw
  const formatted = showSymbol ? formatCNY(normalized) : formatDecimal(normalized)
  const isNegative = raw < 0 && negativeBehavior === 'allow'

  return (
    <span
      data-slot="amount-display"
      data-negative={isNegative || undefined}
      className={cn(
        'tabular-nums',
        emphasis ? 'text-base font-medium' : 'text-sm',
        isNegative && 'text-destructive',
        className,
      )}
      style={style}
    >
      {formatted}
    </span>
  )
}
