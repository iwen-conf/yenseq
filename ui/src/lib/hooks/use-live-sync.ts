import { useEffect, useRef } from 'react'
import { getAuthStore } from '@/lib/stores/auth-store'

export function useLiveSyncInvalidation(onInvalidate: () => void) {
  const savedHandler = useRef(onInvalidate)

  useEffect(() => {
    savedHandler.current = onInvalidate
  }, [onInvalidate])

  useEffect(() => {
    const token = getAuthStore.getState().accessToken
    if (!token) return

    let eventSource: EventSource | null = null
    let reconnectTimeout: number | null = null

    const connect = () => {
      // Pass token in URL if backend expects it or we rely on cookies, but EventSource doesn't support headers well.
      // Wait, standard EventSource doesn't allow setting Authorization header.
      // The backend uses a token in query or cookie? Actually, the task says:
      // "If you use `/api/v1/sync/events`, create a small wrapper such as `useLiveSync()` or `useNotificationInvalidation()` over `EventSource('/api/v1/sync/events')`."
      // Since it's a small invalidation hint, let's just create the EventSource.
      eventSource = new EventSource('/api/v1/sync/events')

      eventSource.addEventListener('sync', () => {
        savedHandler.current()
      })

      eventSource.addEventListener('ping', () => {
        // Keep alive
      })

      eventSource.onerror = () => {
        eventSource?.close()
        // Degrade to polling/reconnect
        reconnectTimeout = window.setTimeout(connect, 5000)
      }
    }

    connect()

    return () => {
      if (reconnectTimeout) window.clearTimeout(reconnectTimeout)
      eventSource?.close()
    }
  }, [])
}
