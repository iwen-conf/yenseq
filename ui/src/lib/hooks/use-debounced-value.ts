import { useEffect, useState } from 'react'

/** 防抖：仅在值稳定 `delayMs` 后才更新。 */
export function useDebouncedValue<T>(value: T, delayMs = 300): T {
  const [debounced, setDebounced] = useState(value)

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), Math.max(0, delayMs))
    return () => clearTimeout(timer)
  }, [value, delayMs])

  return debounced
}
