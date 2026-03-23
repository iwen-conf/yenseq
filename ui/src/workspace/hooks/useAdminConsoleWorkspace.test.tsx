import { render } from '@solidjs/testing-library'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const adminConsoleApiMocks = vi.hoisted(() => ({
  getAdminConsoleSettings: vi.fn(),
  getErrorMessage: vi.fn(),
  updateAdminConsoleSettings: vi.fn(),
}))

vi.mock('../../api', () => ({
  getAdminConsoleSettings: adminConsoleApiMocks.getAdminConsoleSettings,
  getErrorMessage: adminConsoleApiMocks.getErrorMessage,
  updateAdminConsoleSettings: adminConsoleApiMocks.updateAdminConsoleSettings,
}))

import { defaultAdminConsoleSettings, useAdminConsoleWorkspace } from './useAdminConsoleWorkspace'

describe('useAdminConsoleWorkspace', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    adminConsoleApiMocks.getErrorMessage.mockImplementation((error: unknown, fallback = '请求失败') =>
      error instanceof Error ? error.message : fallback,
    )
  })

  it('loads console settings', async () => {
    const settings = defaultAdminConsoleSettings()
    settings.alerts.settlement_overdue_grace_days = 3
    adminConsoleApiMocks.getAdminConsoleSettings.mockResolvedValue(settings)

    let workspace!: ReturnType<typeof useAdminConsoleWorkspace>
    render(() => {
      workspace = useAdminConsoleWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        setPageNotice: vi.fn(),
      })
      return null
    })

    await workspace.loadAdminConsoleSettings()
    expect(workspace.consoleSettings().alerts.settlement_overdue_grace_days).toBe(3)
    expect(workspace.consoleDraft().alerts.settlement_overdue_grace_days).toBe(3)
  })

  it('updates draft and saves settings', async () => {
    const saved = defaultAdminConsoleSettings()
    saved.permissions.auditor.export_reports = false
    saved.permissions.admin.cancel_documents = false
    saved.permissions.warehouse_clerk.create_stock_count = false
    saved.permissions.seller.edit_sales_price = false
    adminConsoleApiMocks.updateAdminConsoleSettings.mockResolvedValue(saved)

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    const setPageNotice = vi.fn()
    let workspace!: ReturnType<typeof useAdminConsoleWorkspace>
    render(() => {
      workspace = useAdminConsoleWorkspace({
        setPageBusy,
        setPageError,
        setPageNotice,
      })
      return null
    })

    workspace.updatePermission('auditor', 'export_reports', false)
    workspace.updatePermission('admin', 'cancel_documents', false)
    workspace.updatePermission('warehouse_clerk', 'create_stock_count', false)
    workspace.updatePermission('seller', 'edit_sales_price', false)
    workspace.updateAlert('settlement_overdue_grace_days', 5)
    await workspace.saveAdminConsoleSettings()

    expect(adminConsoleApiMocks.updateAdminConsoleSettings).toHaveBeenCalledWith(expect.objectContaining({
      alerts: expect.objectContaining({ settlement_overdue_grace_days: 5 }),
      permissions: expect.objectContaining({
        admin: expect.objectContaining({ cancel_documents: false }),
        warehouse_clerk: expect.objectContaining({ create_stock_count: false }),
        auditor: expect.objectContaining({ export_reports: false }),
        seller: expect.objectContaining({ edit_sales_price: false }),
      }),
    }))
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageNotice).toHaveBeenCalledWith('控制台配置已保存')
    expect(setPageError).not.toHaveBeenCalled()
  })
})
