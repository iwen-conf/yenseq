import { useEffect, useRef } from 'react'
import { buildApiURL } from '@/lib/api/client'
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
      eventSource = new EventSource(buildApiURL('/sync/events', { access_token: token }))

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
