import { expect, test } from '@playwright/test'

const ownerEmail = 'owner_a@cloudpsi.local'
const ownerPassword = 'password123'
const ownerNickname = 'Owner A'

async function ensureOwner(page: import('@playwright/test').Page) {
  await page.goto('/')
  if (await page.getByRole('button', { name: '通知' }).isVisible()) {
    return
  }

  await page.getByLabel('邮箱').fill(ownerEmail)
  await page.getByLabel('密码').fill(ownerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  try {
    await expect(page.getByRole('button', { name: '通知' })).toBeVisible({ timeout: 5000 })
  } catch {
    await page.goto('/')
    await page.getByRole('link', { name: '去注册' }).click()
    await page.getByLabel('邮箱').fill(ownerEmail)
    await page.getByLabel('密码').fill(ownerPassword)
    await page.getByLabel('昵称').fill(ownerNickname)
    await page.getByRole('button', { name: '注册并进入' }).click()
    await expect(page.getByRole('button', { name: '通知' })).toBeVisible()
  }
}

test.describe('Notification Bell and Drawer', () => {
  test.beforeEach(async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('cloudpsi:shell', JSON.stringify({ state: { sidebarCollapsed: false, theme: 'system' }, version: 0 }))
    })

    await page.route('**/api/v1/sync/events', async (route) => {
      // Mock SSE with empty stream
      await route.fulfill({
        status: 200,
        contentType: 'text/event-stream',
        body: ': connected\n\n'
      })
    })

    await ensureOwner(page)
  })

  test('should render bell and cap unread count at 99+', async ({ page }) => {
    await page.route('**/api/v1/notifications/unread-count', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ data: { count: 150 } })
      })
    })

    await page.reload()
    const bellBtn = page.getByRole('button', { name: '通知' })
    await expect(bellBtn).toBeVisible()
    await expect(bellBtn.locator('span')).toHaveText('99+')
  })

  test('should navigate to resolver target when clicked', async ({ page }) => {
    await page.route('**/api/v1/notifications/unread-count', async route => {
      await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: { count: 1 } }) })
    })
    await page.route('**/api/v1/notifications?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            items: [
              {
                source_type: 'workflow',
                source_id: 'W-1',
                title: '请审批订货单',
                summary: '单号 OR-123 需要您审批',
                biz_ref: { type: 'OrderRequest', id: 'OR-123' },
                actor: { user_id: 'u1', name: '系统' },
                occurred_at: new Date().toISOString(),
                read: false,
                dismissed: false
              }
            ]
          }
        })
      })
    })

    await page.route('**/api/v1/notifications/workflow/W-1/read', async route => {
      await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ success: true, data: {} }) })
    })

    await page.reload()
    await page.getByRole('button', { name: '通知' }).click()
    
    // The drawer should open
    await expect(page.getByRole('dialog')).toBeVisible()
    
    // Click the notification item
    await page.getByText('请审批订货单').click()

    // Should navigate to OrderRequest detail page
    await expect(page).toHaveURL(/\/supply-chain\/order-requests\/OR-123/)
  })

  test('should collapse main sidebar when notification drawer opens', async ({ page }) => {
    await page.route('**/api/v1/notifications/unread-count', async route => {
      await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: { count: 0 } }) })
    })
    await page.route('**/api/v1/notifications?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ data: { items: [] } })
      })
    })

    await page.reload()
    const sidebar = page.locator('aside[data-collapsed]').first()
    await expect(sidebar).toHaveAttribute('data-collapsed', 'false')

    await page.getByRole('button', { name: '通知' }).click()

    await expect(page.getByRole('dialog')).toBeVisible()
    await expect(sidebar).toHaveAttribute('data-collapsed', 'true')
  })

  test('should show fallback toast for unresolved biz_ref', async ({ page }) => {
    await page.route('**/api/v1/notifications/unread-count', async route => {
      await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: { count: 1 } }) })
    })
    await page.route('**/api/v1/notifications?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            items: [
              {
                source_type: 'freight',
                source_id: 'F-1',
                title: '运费已超期',
                summary: '测试未解析业务类型',
                biz_ref: { type: 'FreightRecord', id: 'FR-999' },
                actor: { user_id: 'u1', name: '系统' },
                occurred_at: new Date().toISOString(),
                read: false,
                dismissed: false
              }
            ]
          }
        })
      })
    })

    await page.route('**/api/v1/notifications/freight/F-1/read', async route => {
      await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ success: true, data: {} }) })
    })

    await page.reload()
    await page.getByRole('button', { name: '通知' }).click()
    
    await expect(page.getByRole('dialog')).toBeVisible()
    
    // Click the notification item
    await page.getByText('运费已超期').click()

    // Should show toast
    await expect(page.getByText('尚未实现该通知目标页面')).toBeVisible()
  })
})
