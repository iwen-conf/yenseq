import { expect, test } from '@playwright/test'

// Shared setup matching other specs
const ownerEmail = 'owner_a@cloudpsi.local'
const ownerPassword = 'password123'
const ownerNickname = 'Owner A'

async function ensureOwner(page: import('@playwright/test').Page) {
  await page.goto('/')
  if (await page.getByRole('button', { name: '通知' }).isVisible() || await page.getByRole('button', { name: 'admin' }).isVisible() || await page.getByRole('button', { name: 'E2E' }).isVisible()) {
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

test.describe('Shipment actions and timeline', () => {
  test.beforeEach(async ({ page }) => {
    // Mock SSE to avoid test hangs
    await page.route('**/api/v1/sync/events', async (route) => {
      await route.fulfill({ status: 200, contentType: 'text/event-stream', body: ': connected\n\n' })
    })
  })

  test('OrderRequest happy path: allocating -> shipped -> received', async ({ page }) => {
    await ensureOwner(page)

    // 1. Mock OrderRequest detail
    await page.route('**/api/v1/order-requests/OR-1', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            id: 'OR-1',
            no: 'OR2024001',
            store_id: 'StoreA',
            status: 'allocating',
            items: []
          }
        })
      })
    })

    // Mock initial shipment (allocating)
    await page.route('**/api/v1/shipments?limit=500', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            items: [
              {
                id: 'SH-1',
                biz_type: 'order_request',
                biz_id: 'OR-1',
                to_store_id: 'StoreA',
                status: 'allocating',
                allocated_by: 'system'
              }
            ]
          }
        })
      })
    })

    await page.goto('/supply-chain/order-requests/OR-1')
    
    // Timeline should show 配货中
    await expect(page.getByText('配货中').first()).toBeVisible()
    
    // Action should show 配货确认 and 立即发货
    const btnAllocate = page.getByRole('button', { name: '配货确认' })
    const btnShip = page.getByRole('button', { name: '立即发货' })
    await expect(btnAllocate).toBeVisible()
    await expect(btnShip).toBeVisible()

    // 2. Click Ship
    await page.route('**/api/v1/shipments/SH-1/ship', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { id: 'SH-1', status: 'shipped' }
        })
      })
    })
    
    await btnShip.click()
    await page.getByRole('button', { name: '确认发货', exact: true }).click()
    await expect(page.getByText('发货成功')).toBeVisible()

    // Mock updated shipment (shipped)
    await page.route('**/api/v1/shipments?limit=500', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            items: [
              {
                id: 'SH-1',
                biz_type: 'order_request',
                biz_id: 'OR-1',
                to_store_id: 'StoreA',
                status: 'shipped',
                shipped_by: 'tester'
              }
            ]
          }
        })
      })
    })
    
    // Trigger refetch mock manually for test simplicity by navigating again
    await page.goto('/supply-chain/order-requests/OR-1')

    // Timeline should show 已发货
    await expect(page.getByText('已发货')).toBeVisible()
    const btnReceive = page.getByRole('button', { name: '确认收货' })
    await expect(btnReceive).toBeVisible()

    // 3. Click Receive
    await page.route('**/api/v1/shipments/SH-1/receive', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { id: 'SH-1', status: 'received' }
        })
      })
    })

    await btnReceive.click()
    await page.getByRole('button', { name: '确认收货', exact: true }).click()
    await expect(page.getByText('收货成功')).toBeVisible()
  })

  test('StoreTransfer variant shows timeline', async ({ page }) => {
    await ensureOwner(page)

    await page.route('**/api/v1/store-transfers/ST-1', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            id: 'ST-1',
            no: 'ST2024001',
            from_store_id: 'StoreA',
            to_store_id: 'StoreB',
            status: 'fulfilled',
            items: []
          }
        })
      })
    })

    // Mock shipment (received)
    await page.route('**/api/v1/shipments?limit=500', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            items: [
              {
                id: 'SH-2',
                biz_type: 'store_transfer',
                biz_id: 'ST-1',
                from_store_id: 'StoreA',
                to_store_id: 'StoreB',
                status: 'received',
                received_by: 'clerk1'
              }
            ]
          }
        })
      })
    })

    await page.goto('/supply-chain/store-transfers/ST-1')
    
    // Actions hidden because status is received
    await expect(page.getByRole('button', { name: '立即发货' })).not.toBeVisible()
    await expect(page.getByRole('button', { name: '确认收货' })).not.toBeVisible()

    // Timeline shows 已收货
    await expect(page.getByText('已收货')).toBeVisible()
    await expect(page.getByText('操作人: clerk1')).toBeVisible()
  })

  test('Gating: non to_store member gets FORBIDDEN on receive', async ({ page }) => {
    await ensureOwner(page)

    await page.route('**/api/v1/order-requests/OR-2', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { id: 'OR-2', no: 'OR2024002', status: 'shipped' }
        })
      })
    })

    await page.route('**/api/v1/shipments?limit=500', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            items: [{ id: 'SH-3', biz_type: 'order_request', biz_id: 'OR-2', status: 'shipped' }]
          }
        })
      })
    })

    await page.goto('/supply-chain/order-requests/OR-2')
    
    // Try to receive
    await page.route('**/api/v1/shipments/SH-3/receive', async route => {
      await route.fulfill({
        status: 403,
        contentType: 'application/json',
        body: JSON.stringify({ code: 'FORBIDDEN', message: '当前账号没有执行该操作的权限' })
      })
    })

    await page.getByRole('button', { name: '确认收货' }).click()
    await page.getByRole('button', { name: '确认收货', exact: true }).click()

    await expect(page.getByText('当前账号没有执行该操作的权限')).toBeVisible()
  })
})
