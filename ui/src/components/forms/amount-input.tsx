import {
  forwardRef,
  useCallback,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
  type ChangeEvent,
  type FocusEvent,
  type InputHTMLAttributes,
} from 'react'

import { fromCents, isValidYuanInput, toCents } from '@/lib/format/cents'
import { cn } from '@/lib/utils/cn'

export interface AmountInputProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, 'onChange' | 'value' | 'type'> {
  /** 整数分。null/undefined 表示空 */
  value?: number | null
  /** 受控变更：返回整数分；空输入返回 null */
  onChange?: (cents: number | null) => void
  /** 允许负数（如调整单红冲） */
  allowNegative?: boolean
  /** 失焦后是否补齐到两位小数 */
  formatOnBlur?: boolean
}

function formatYuan(cents: number | null | undefined): string {
  if (cents === null || cents === undefined) return ''
  return fromCents(cents).toFixed(2)
}

/**
 * 金额输入控件。统一以 `_cents` 为单一事实来源；
 * 组件外永远拿到整数分，提交前不必再走 toCents。
 */
export const AmountInput = forwardRef<HTMLInputElement, AmountInputProps>(function AmountInput(
  { className, value, onChange, allowNegative = false, formatOnBlur = true, onBlur, ...rest },
  ref,
) {
  const innerRef = useRef<HTMLInputElement | null>(null)
  useImperativeHandle(ref, () => innerRef.current as HTMLInputElement)
  const [draft, setDraft] = useState<string>(() => formatYuan(value))
  const lastEmittedRef = useRef<number | null>(value ?? null)

  useEffect(() => {
    const next = value ?? null
    if (lastEmittedRef.current !== next) {
      lastEmittedRef.current = next
      setDraft(formatYuan(value))
    }
  }, [value])

  const emit = useCallback(
    (cents: number | null) => {
      lastEmittedRef.current = cents
      onChange?.(cents)
    },
    [onChange],
  )

  const handleChange = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      const raw = event.target.value.trim()
      if (raw === '') {
        setDraft('')
        emit(null)
        return
      }
      if (!allowNegative && raw.startsWith('-')) return
      if (raw === '-') {
        setDraft('-')
        return
      }
      if (!isValidYuanInput(raw)) return
      setDraft(raw)
      const numeric = Number(raw)
      if (!Number.isFinite(numeric)) return
      const cents = toCents(numeric)
      emit(allowNegative ? cents : Math.max(0, cents))
    },
    [allowNegative, emit],
  )

  const handleBlur = useCallback(
    (event: FocusEvent<HTMLInputElement>) => {
      if (formatOnBlur) {
        if (draft === '' || draft === '-') {
          // 空保持空
        } else {
          const numeric = Number(draft)
          if (Number.isFinite(numeric)) {
            const normalized = numeric.toFixed(2)
            setDraft(normalized)
            emit(allowNegative ? toCents(numeric) : Math.max(0, toCents(numeric)))
          }
        }
      }
      onBlur?.(event)
    },
    [allowNegative, draft, emit, formatOnBlur, onBlur],
  )

  return (
    <input
      ref={innerRef}
      type="text"
      inputMode="decimal"
      data-slot="amount-input"
      value={draft}
      onChange={handleChange}
      onBlur={handleBlur}
      className={cn(
        'h-9 w-full min-w-0 rounded-md border border-input bg-transparent px-3 py-1 text-base shadow-xs outline-none transition-[color,box-shadow] selection:bg-primary selection:text-primary-foreground placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50 md:text-sm',
        'focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50',
        'aria-invalid:border-destructive aria-invalid:ring-destructive/20',
        'tabular-nums text-right',
        className,
      )}
      {...rest}
    />
  )
})
