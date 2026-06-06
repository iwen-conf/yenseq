import { expect, type Page } from '@playwright/test'
import type { AdminConsolePermissionMatrix, PermissionProfile, User } from '../../src/types/api'

const AUTH_STORE_KEY = 'cloudpsi:auth'
const MOCK_TOKEN_TTL_MS = 60 * 60 * 1000

const fullPermissionProfile: PermissionProfile = {
  review_documents: true,
  create_documents: true,
  submit_documents: true,
  create_purchase_documents: true,
  create_sales_documents: true,
  create_inventory_documents: true,
  submit_purchase_documents: true,
  submit_sales_documents: true,
  submit_inventory_documents: true,
  create_purchase_inbound: true,
  submit_purchase_inbound: true,
  create_purchase_return: true,
  submit_purchase_return: true,
  create_sales_outbound: true,
  submit_sales_outbound: true,
  create_sales_return: true,
  submit_sales_return: true,
  create_stock_count: true,
  submit_stock_count: true,
  create_stock_adjust: true,
  submit_stock_adjust: true,
  edit_purchase_price: true,
  edit_sales_price: true,
  review_purchase_inbound: true,
  cancel_purchase_inbound: true,
  review_purchase_return: true,
  cancel_purchase_return: true,
  review_sales_outbound: true,
  cancel_sales_outbound: true,
  review_sales_return: true,
  cancel_sales_return: true,
  review_stock_count: true,
  cancel_stock_count: true,
  review_stock_adjust: true,
  cancel_stock_adjust: true,
  manage_master_data: true,
  export_reports: true,
  cancel_documents: true,
  view_settlement: true,
  manage_settlement: true,
  view_audit: true,
  manage_users: true,
}

const roleNames = [
  'owner',
  'admin',
  'buyer',
  'seller',
  'warehouse_clerk',
  'auditor',
  'store_clerk',
  'store_manager',
  'product_lead',
  'operations_lead',
  'supply_chain_lead',
] as const

const fullPermissionMatrix = Object.fromEntries(
  roleNames.map((role) => [role, fullPermissionProfile]),
) as AdminConsolePermissionMatrix

export async function mockAuthenticatedUser(page: Page, initialUser: Partial<User> = {}) {
  let currentUser = buildMockUser(initialUser)

  await page.addInitScript(
    ({ key, ttlMs }) => {
      localStorage.setItem(
        key,
        JSON.stringify({
          state: {
            accessToken: 'mock-token',
            refreshToken: 'mock-refresh-token',
            accessTokenExpires: Date.now() + ttlMs,
          },
          version: 0,
        }),
      )
    },
    { key: AUTH_STORE_KEY, ttlMs: MOCK_TOKEN_TTL_MS },
  )

  await page.route(/\/api\/v1\/me(?:\?|$)/, async (route) => {
    await route.fulfill({
      json: {
        success: true,
        code: 'OK',
        data: currentUser,
      },
    })
  })

  await page.route(/\/api\/v1\/admin-console(?:\?|$)/, async (route) => {
    await route.fulfill({
      json: {
        success: true,
        code: 'OK',
        data: {
          permissions: fullPermissionMatrix,
          alerts: {
            low_stock_enabled: true,
            pending_review_enabled: true,
            settlement_overdue_enabled: true,
            settlement_overdue_grace_days: 7,
          },
          updated_by: 'e2e',
          updated_at: '2026-06-01T00:00:00Z',
        },
      },
    })
  })

  await page.route(/\/api\/v1\/sync\/events(?:\?|$)/, async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'text/event-stream',
      body: ': connected\n\n',
    })
  })

  await page.route(/\/api\/v1\/notifications\/unread-count(?:\?|$)/, async (route) => {
    await route.fulfill({
      json: {
        success: true,
        code: 'OK',
        data: { count: 0 },
      },
    })
  })

  await page.route(/\/api\/v1\/shipments(?:\?|$)/, async (route) => {
    await route.fulfill({
      json: {
        success: true,
        code: 'OK',
        data: { items: [], total: 0 },
      },
    })
  })

  await page.route(/\/api\/v1\/workflow\/instances\/[^/]+\/[^/]+\/tasks(?:\?|$)/, async (route) => {
    await route.fulfill({
      json: {
        success: true,
        code: 'OK',
        data: { items: [], total: 0 },
      },
    })
  })

  return {
    setUser(nextUser: Partial<User>) {
      currentUser = buildMockUser(nextUser)
    },
  }
}

export async function getPersistedAccessToken(page: Page) {
  const token = await page.evaluate((key) => {
    const raw = localStorage.getItem(key)
    if (!raw) return ''
    try {
      return JSON.parse(raw)?.state?.accessToken ?? ''
    } catch {
      return ''
    }
  }, AUTH_STORE_KEY)
  expect(token).not.toBe('')
  return token
}

function buildMockUser(overrides: Partial<User>): User {
  const role = overrides.role ?? 'owner'
  const id = overrides.id ?? `mock-${role}`
  return {
    id,
    status: overrides.status ?? 'active',
    email: overrides.email ?? `${id}@example.test`,
    nickname: overrides.nickname ?? id,
    role,
    auth_provider: overrides.auth_provider,
    oidc_subject: overrides.oidc_subject,
    created_at: overrides.created_at ?? '2026-06-01T00:00:00Z',
  }
}
