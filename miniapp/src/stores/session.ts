import { create } from 'zustand'
import * as storage from '@/utils/storage'

interface SessionState { user: any; scope: any; activeRole: string; hydrate: () => void; setSession: (payload: { user?: any; scope?: any; activeRole?: string }) => void; clear: () => void }
export const useSessionStore = create<SessionState>((set) => ({
  user: storage.getUser(),
  scope: storage.getScope(),
  activeRole: storage.get(storage.keys.activeRole, ''),
  hydrate: () => set({ user: storage.getUser(), scope: storage.getScope(), activeRole: storage.get(storage.keys.activeRole, '') }),
  setSession: (payload) => set((state) => ({ user: payload.user ?? state.user, scope: payload.scope ?? state.scope, activeRole: payload.activeRole ?? state.activeRole })),
  clear: () => set({ user: null, scope: null, activeRole: '' }),
}))
