import { useSyncExternalStore } from 'react'

const MEDIA_QUERY = '(prefers-reduced-motion: reduce)'

function subscribe(cb: () => void) {
  if (typeof window === 'undefined') return () => {}
  const mql = window.matchMedia(MEDIA_QUERY)
  mql.addEventListener('change', cb)
  return () => mql.removeEventListener('change', cb)
}

function getSnapshot(): boolean {
  if (typeof window === 'undefined') return false
  return window.matchMedia(MEDIA_QUERY).matches
}

export function usePrefersReducedMotion(): boolean {
  return useSyncExternalStore(
    subscribe,
    getSnapshot,
    () => false,
  )
}
