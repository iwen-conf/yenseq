import { createSignal } from 'solid-js'

import {
  getAdminConsoleSettings,
  getErrorMessage,
  updateAdminConsoleSettings,
  type AdminConsoleAlertPolicy,
  type AdminConsoleSettings,
} from '../../api'

type UseAdminConsoleWorkspaceOptions = {
  setPageBusy: (value: boolean) => void
  setPageError: (value: string) => void
  setPageNotice?: (value: string) => void
}

export const adminConsoleRoles = ['owner', 'admin', 'buyer', 'seller', 'warehouse_clerk', 'auditor'] as const
export type AdminConsoleRoleKey = (typeof adminConsoleRoles)[number]
export const adminConsolePermissionKeys = [
  'review_documents',
  'manage_master_data',
  'export_reports',
  'view_settlement',
  'manage_settlement',
  'view_audit',
  'manage_users',
] as const
export type AdminConsolePermissionKey = (typeof adminConsolePermissionKeys)[number]

export function defaultAdminConsoleSettings(): AdminConsoleSettings {
  return {
    permissions: {
      owner: {
        review_documents: true,
        manage_master_data: true,
        export_reports: true,
        view_settlement: true,
        manage_settlement: true,
        view_audit: true,
        manage_users: true,
      },
      admin: {
        review_documents: true,
        manage_master_data: true,
        export_reports: true,
        view_settlement: true,
        manage_settlement: true,
        view_audit: true,
        manage_users: true,
      },
      buyer: {
        review_documents: false,
        manage_master_data: true,
        export_reports: false,
        view_settlement: false,
        manage_settlement: false,
        view_audit: false,
        manage_users: false,
      },
      seller: {
        review_documents: false,
        manage_master_data: true,
        export_reports: false,
        view_settlement: false,
        manage_settlement: false,
        view_audit: false,
        manage_users: false,
      },
      warehouse_clerk: {
        review_documents: false,
        manage_master_data: false,
        export_reports: false,
        view_settlement: false,
        manage_settlement: false,
        view_audit: false,
        manage_users: false,
      },
      auditor: {
        review_documents: false,
        manage_master_data: false,
        export_reports: true,
        view_settlement: true,
        manage_settlement: false,
        view_audit: true,
        manage_users: false,
      },
    },
    alerts: {
      low_stock_enabled: true,
      pending_review_enabled: true,
      settlement_overdue_enabled: true,
      settlement_overdue_grace_days: 0,
    },
    updated_by: '',
    updated_at: '',
  }
}

export function useAdminConsoleWorkspace(options: UseAdminConsoleWorkspaceOptions) {
  const [consoleSettings, setConsoleSettings] = createSignal<AdminConsoleSettings>(defaultAdminConsoleSettings())
  const [consoleDraft, setConsoleDraft] = createSignal<AdminConsoleSettings>(defaultAdminConsoleSettings())

  async function loadAdminConsoleSettings() {
    const settings = await getAdminConsoleSettings()
    setConsoleSettings(settings)
    setConsoleDraft(cloneAdminConsoleSettings(settings))
  }

  function updatePermission(role: AdminConsoleRoleKey, key: AdminConsolePermissionKey, value: boolean) {
    setConsoleDraft((current) => ({
      ...current,
      permissions: {
        ...current.permissions,
        [role]: {
          ...current.permissions[role],
          [key]: value,
        },
      },
    }))
  }

  function updateAlert<K extends keyof AdminConsoleAlertPolicy>(key: K, value: AdminConsoleAlertPolicy[K]) {
    setConsoleDraft((current) => ({
      ...current,
      alerts: {
        ...current.alerts,
        [key]: value,
      },
    }))
  }

  function resetAdminConsoleDraft() {
    setConsoleDraft(cloneAdminConsoleSettings(consoleSettings()))
  }

  async function saveAdminConsoleSettings() {
    options.setPageBusy(true)
    try {
      const saved = await updateAdminConsoleSettings(consoleDraft())
      setConsoleSettings(saved)
      setConsoleDraft(cloneAdminConsoleSettings(saved))
      options.setPageNotice?.('控制台配置已保存')
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法保存控制台配置'))
    } finally {
      options.setPageBusy(false)
    }
  }

  return {
    consoleSettings,
    consoleDraft,
    loadAdminConsoleSettings,
    updatePermission,
    updateAlert,
    resetAdminConsoleDraft,
    saveAdminConsoleSettings,
  }
}

function cloneAdminConsoleSettings(settings: AdminConsoleSettings) {
  return JSON.parse(JSON.stringify(settings)) as AdminConsoleSettings
}
