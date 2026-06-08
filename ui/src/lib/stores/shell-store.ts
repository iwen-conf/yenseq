import { create } from 'zustand'
import { persist } from 'zustand/middleware'

export type ThemeMode = 'light' | 'dark' | 'system'

export interface ShellState {
  sidebarCollapsed: boolean
  theme: ThemeMode
  commandOpen: boolean
  notificationDrawerOpen: boolean
  toggleSidebar: () => void
  setSidebarCollapsed: (collapsed: boolean) => void
  setTheme: (theme: ThemeMode) => void
  setCommandOpen: (open: boolean) => void
  setNotificationDrawerOpen: (open: boolean) => void
}

export const useShellStore = create<ShellState>()(
  persist(
    (set) => ({
      sidebarCollapsed: false,
      theme: 'system',
      commandOpen: false,
      notificationDrawerOpen: false,
      toggleSidebar: () => set((s) => {
        const sidebarCollapsed = !s.sidebarCollapsed
        return {
          sidebarCollapsed,
          notificationDrawerOpen: sidebarCollapsed ? s.notificationDrawerOpen : false,
        }
      }),
      setSidebarCollapsed: (sidebarCollapsed) => set((s) => ({
        sidebarCollapsed,
        notificationDrawerOpen: sidebarCollapsed ? s.notificationDrawerOpen : false,
      })),
      setTheme: (theme) => set({ theme }),
      setCommandOpen: (commandOpen) => set({ commandOpen }),
      setNotificationDrawerOpen: (notificationDrawerOpen) => set((s) => ({
        notificationDrawerOpen,
        sidebarCollapsed: notificationDrawerOpen ? true : s.sidebarCollapsed,
      })),
    }),
    {
      name: 'cloudpsi:shell',
      partialize: (s) => ({ sidebarCollapsed: s.sidebarCollapsed, theme: s.theme }),
    },
  ),
)
