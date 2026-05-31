import { useState, useEffect } from 'react'
import { useAuthStore } from '@/lib/stores/auth-store'

export function useDraftAutoSave<T>(docType: string, tempId: string, initialData: T) {
  const userId = useAuthStore((s) => s.me?.id) || 'unknown'
  const key = `draft_${userId}_${docType}_${tempId}`

  // Load immediately but we keep a ref to know if it came from storage
  const [data, setData] = useState<T>(() => {
    try {
      const stored = localStorage.getItem(key)
      if (stored) return JSON.parse(stored) as T
    } catch {
      // ignore
    }
    return initialData
  })
  
  const [hasDraft, setHasDraft] = useState(() => !!localStorage.getItem(key))

  useEffect(() => {
    localStorage.setItem(key, JSON.stringify(data))
  }, [key, data])

  const clearDraft = () => {
    localStorage.removeItem(key)
    setHasDraft(false)
  }

  const discardDraftAndReset = () => {
    localStorage.removeItem(key)
    setData(initialData)
    setHasDraft(false)
  }

  return { data, setData, hasDraft, clearDraft, discardDraftAndReset }
}
